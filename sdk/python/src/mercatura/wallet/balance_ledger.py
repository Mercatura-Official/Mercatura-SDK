# SPDX-License-Identifier: MIT
"""Exact atomic current-output aggregates; historical turnover is not SQL SUM."""
import re
from mercatura.errors import WalletError

COLUMNS=('confirmed','unconfirmed','immature','unknown','conflicted','reserved','reserved_confirmed')


def totals(db):
    row=db.execute('SELECT '+','.join(COLUMNS)+',revision FROM wallet_balance_totals WHERE singleton=1').fetchone()
    if row is None:raise WalletError(6007)
    result={}
    for key,value in zip(COLUMNS,row[:-1]):
        if type(value) is not str or re.fullmatch('0|[1-9][0-9]{0,63}',value) is None:raise WalletError(6008)
        result[key]=int(value)
    if type(row[-1]) is not int or row[-1]<0:raise WalletError(6008)
    if result['reserved_confirmed']>result['confirmed'] or result['reserved_confirmed']>result['reserved']:raise WalletError(6008)
    result['revision']=row[-1];return result


def contributions(bucket,reserved,units):
    result={key:0 for key in COLUMNS}
    if bucket!='SPENT':
        result[bucket.lower()]=units
        if reserved:
            result['reserved']=units
            if bucket=='CONFIRMED':result['reserved_confirmed']=units
    return result


def refresh_output_bucket(db,sequence):
    row=db.execute('SELECT amount,state,height,coinbase,txid,vout FROM wallet_outputs WHERE sequence=?',(sequence,)).fetchone()
    if row is None:raise WalletError(6008)
    units,state,height,coinbase,txid,vout=row
    tip=db.execute('SELECT height FROM wallet_sync WHERE singleton=1').fetchone()
    if tip is None:raise WalletError(6008)
    if state=='CONFIRMED':
        bucket='UNKNOWN' if height is None or height>tip[0] else 'IMMATURE' if coinbase and tip[0]-height+1<101 else 'CONFIRMED'
    else:bucket=state
    reserved=int(db.execute('SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND active=1',(sequence,)).fetchone() is not None or db.execute('SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1',(txid,vout)).fetchone() is not None)
    old=db.execute('SELECT bucket,reserved,units FROM wallet_output_buckets WHERE output_sequence=?',(sequence,)).fetchone()
    if old==(bucket,reserved,units):return
    previous={key:0 for key in COLUMNS} if old is None else contributions(*old)
    current=contributions(bucket,reserved,units);values=totals(db)
    updated=[values[key]+current[key]-previous[key] for key in COLUMNS]
    if any(value<0 or len(str(value))>64 for value in updated):raise WalletError(6008)
    db.execute('UPDATE wallet_balance_totals SET '+','.join(key+'=?' for key in COLUMNS)+',revision=revision+1 WHERE singleton=1',tuple(str(v) for v in updated))
    db.execute('INSERT INTO wallet_output_buckets VALUES(?,?,?,?) ON CONFLICT(output_sequence) DO UPDATE SET bucket=excluded.bucket,reserved=excluded.reserved,units=excluded.units',(sequence,bucket,reserved,units))
