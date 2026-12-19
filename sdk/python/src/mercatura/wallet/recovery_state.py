# SPDX-License-Identifier: MIT
"""Durable recovery readiness, independent of authentication and chain connectivity."""
from mercatura.errors import WalletError
from .checkpoint_integrity import verify
from .storage import _decode

RECOVERY='__sdk6_recovery'
PHASES=('RECONCILIATION_REQUIRED','PREPARING_SCAN','SCANNING','OFFLINE_CUSTODY_READY','COMPLETE')


def recovery_state(db):
    row=db.execute("SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor END,revision FROM wallet_checkpoints WHERE name=?",(RECOVERY,)).fetchone()
    if row is None:
        if db.execute('SELECT 1 FROM wallet_cursor_integrity WHERE name=?',(RECOVERY,)).fetchone():raise WalletError(6008)
        return None
    verify(db,RECOVERY,row[0],row[1]);value=_decode(row[0],16384)
    if set(value)!={'category','phase','freshness','provenance','address_after','address_target','issuance_evidence','financial_evidence'} or value['phase'] not in PHASES or value['freshness'] not in ('UNKNOWN','VERIFIED_EXTERNAL') or any(type(value[k]) is not int or not 0<=value[k]<2**63 for k in ('address_after','address_target')) or value['address_after']>value['address_target']:raise WalletError(6008)
    if value['category'] not in ('FULL_ENCRYPTED_WALLET','WATCH_ONLY','MASTER_SEED','PRIVATE_CHILD_KEY','MERCAWEAVE_RECORDS') or type(value['provenance']) is not dict:raise WalletError(6008)
    for name in ('issuance_evidence','financial_evidence'):
        proof=value[name]
        if proof is not None:
            try:
                if type(proof) is not str or len(proof)!=64 or bytes.fromhex(proof).hex()!=proof:raise ValueError()
            except ValueError:raise WalletError(6008) from None
    if value['phase'] in ('COMPLETE','OFFLINE_CUSTODY_READY') and (value['freshness']!='VERIFIED_EXTERNAL' or value['issuance_evidence'] is None or value['financial_evidence'] is None):raise WalletError(6008)
    return value


def recovery_held(db):
    value=recovery_state(db)
    return value is not None and value['phase']!='COMPLETE'


def require_issuance(db):
    value=recovery_state(db)
    if value is not None and value['phase'] not in ('COMPLETE','OFFLINE_CUSTODY_READY'):raise WalletError(6007)


def initialize_recovery(database,category,provenance):
    from .sync import _save
    from .storage import WalletStateStore
    with database._atomic() as db:
        target=db.execute('SELECT COALESCE(MAX(sequence),0) FROM wallet_addresses').fetchone()[0]
        _save(db,RECOVERY,dict(category=category,phase='RECONCILIATION_REQUIRED',freshness='UNKNOWN',provenance=provenance,address_after=0,address_target=target,issuance_evidence=None,financial_evidence=None))
        _save(db,'__sdk6_recover_verify',dict(stage='accounts',account_after=-1,operation_after=0))
        db.execute("UPDATE wallet_sync SET state='UNSYNCED',revision=revision+1 WHERE singleton=1")
        WalletStateStore._audit(db,'RECOVERY_INITIALIZED',dict(category=category),None)
