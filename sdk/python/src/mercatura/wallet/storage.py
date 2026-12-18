# SPDX-License-Identifier: MIT
"""Durable wallet state primitives. Chain/signature verification belongs to controllers.

No method here broadcasts, signs, infers absence or authorizes a financial request.
Private transition primitives are used only after the later wallet controller gates.
"""
from dataclasses import dataclass,field
import hashlib
import json
import re
import uuid
from mercatura.amounts import Amount,MAX_MONEY
from mercatura.blockchain.utxo import OutPoint
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent_store import WalletDatabase
from .balance_ledger import refresh_output_bucket
from .keys import coordinate,operation_id

I64=9223372036854775807


def identifier(value):
    if type(value) is not str or re.fullmatch('[0-9a-f]{64}',value) is None:raise ValidationError(4001)
    return value


def _json(value,maximum):
    if type(value) is not dict:raise ValidationError(4001)
    budget=maximum
    def check(item,depth=0):
        nonlocal budget
        budget-=1
        if budget<0:raise ValidationError(4001)
        if depth>16:raise ValidationError(4001)
        if item is None or type(item) in (bool,int,str):
            if type(item) is str:
                budget-=len(item)+2
                if budget<0:raise ValidationError(4001)
            if type(item) is int and abs(item)>2**256-1:raise ValidationError(4001)
            return
        if type(item) is list:
            if len(item)>4096:raise ValidationError(4001)
            for child in item:check(child,depth+1)
            return
        if type(item) is dict:
            if len(item)>4096 or any(type(k) is not str or len(k)>128 for k in item):raise ValidationError(4001)
            for key,child in item.items():
                budget-=len(key)+2
                if budget<0:raise ValidationError(4001)
                check(child,depth+1)
            return
        raise ValidationError(4001)
    check(value)
    pieces=[];size=0
    for piece in json.JSONEncoder(sort_keys=True,separators=(',',':'),ensure_ascii=True).iterencode(value):
        size+=len(piece)
        if size>maximum:raise ValidationError(4001)
        pieces.append(piece)
    return ''.join(pieces).encode('ascii')


def _decode(value,maximum):
    try:
        if type(value) is not bytes or len(value)>maximum:raise ValueError()
        parsed=json.loads(value)
        if _json(parsed,maximum)!=value:raise ValueError()
        return parsed
    except (ValueError,UnicodeError,ValidationError):raise WalletError(6008) from None


@dataclass(frozen=True)
class OutputObservation:
    outpoint: OutPoint
    amount: Amount
    address_sequence: int
    state: str
    height: int|None=None
    block_hash: str|None=None
    coinbase: bool=False
    spending_txid: str|None=None

    def __post_init__(self):
        if type(self.outpoint) is not OutPoint or type(self.amount) is not Amount:raise ValidationError(4001)
        coordinate(self.address_sequence,I64)
        if self.address_sequence==0 or self.state not in ('UNCONFIRMED','CONFIRMED','SPENT','CONFLICTED','UNKNOWN') or type(self.coinbase) is not bool:raise ValidationError(4001)
        if self.height is None:
            if self.block_hash is not None or self.state=='CONFIRMED' or self.coinbase:raise ValidationError(4001)
        else:coordinate(self.height,I64);identifier(self.block_hash)
        if self.spending_txid is not None:identifier(self.spending_txid)
        if self.state=='SPENT' and self.spending_txid is None:raise ValidationError(4001)


@dataclass(frozen=True)
class StoredOutput:
    sequence: int
    observation: OutputObservation
    version: int


@dataclass(frozen=True)
class StoredOperation:
    sequence: int
    operation: str
    kind: str
    approval: dict=field(repr=False)
    fingerprint: str
    state: str
    claim: str|None
    version: int


_OUTPUT_COLUMNS='sequence,txid,vout,amount,address_sequence,state,height,block_hash,coinbase,spending_txid,version'
_OPERATION_COLUMNS="sequence,operation,kind,CASE WHEN typeof(approval)='blob' AND length(approval)<=32768 THEN approval ELSE NULL END,fingerprint,state,claim,version"


class WalletStateStore:
    def __init__(self,database):
        if type(database) is not WalletDatabase:raise ValidationError(4001)
        self.database=database

    def _page(self,after,limit):
        coordinate(after,I64)
        limit=self.database.storage_policy.page_size if limit is None else limit
        if type(limit) is not int or not 1<=limit<=self.database.storage_policy.maximum_page_size:raise ValidationError(4001)
        return limit

    @staticmethod
    def _output(row):
        if row is None:return None
        try:
            sequence,txid,vout,amount,address,state,height,block_hash,coinbase,spent,version=row
            coordinate(sequence,I64);coordinate(version,I64)
            if sequence==0 or coinbase not in (0,1):raise ValueError()
            return StoredOutput(sequence,OutputObservation(OutPoint(txid,vout),Amount(amount),address,state,height,block_hash,bool(coinbase),spent),version)
        except (ValueError,TypeError,ValidationError):raise WalletError(6008) from None

    def _operation(self,row):
        if row is None:return None
        sequence,operation,kind,approval,fingerprint,state,claim,version=row
        try:
            coordinate(sequence,I64);coordinate(version,I64);operation_id(operation);identifier(fingerprint)
            if sequence==0 or kind not in ('PAYMENT','PSBT') or state not in ('APPROVED','RESERVED','CONSTRUCTED','SIGNED','EXTERNAL_SIGNING','SUBMITTING','AMBIGUOUS','SUBMITTED','CONFIRMED','CONFLICTED','CANCELLED','RECONCILIATION'):raise ValueError()
            if claim is not None and (str(uuid.UUID(claim))!=claim or uuid.UUID(claim).version!=4):raise ValueError()
            decoded=_decode(approval,32768)
            expected=hashlib.sha256(self.database.identity.wallet_id.encode('ascii')+self.database.identity.network.genesis_bytes+kind.encode('ascii')+approval).hexdigest()
            if expected!=fingerprint:raise WalletError(6008)
            return StoredOperation(sequence,operation,kind,decoded,fingerprint,state,claim,version)
        except (ValueError,TypeError,AttributeError,ValidationError):raise WalletError(6008) from None

    @staticmethod
    def _audit(db,kind,data,operation=None):
        db.execute('INSERT INTO wallet_audit(operation_sequence,kind,data) VALUES(?,?,?)',(operation,kind,_json(data,4096)))

    def observe_output(self,observation,*,expected_version=None):
        if type(observation) is not OutputObservation:raise ValidationError(4001)
        if expected_version is not None:coordinate(expected_version,I64-1)
        v=observation
        with self.database._atomic() as db:return self._observe_output_sql(db,observation,expected_version=expected_version)

    def _observe_output_sql(self,db,observation,*,expected_version=None):
        v=observation
        old=self._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(v.outpoint.txid,v.outpoint.index)).fetchone())
        if old is None:
            if expected_version is not None:raise WalletError(6011)
            db.execute('INSERT INTO wallet_outputs(txid,vout,amount,address_sequence,state,height,block_hash,coinbase,spending_txid,version) VALUES(?,?,?,?,?,?,?,?,?,0)',(v.outpoint.txid,v.outpoint.index,v.amount.units,v.address_sequence,v.state,v.height,v.block_hash,int(v.coinbase),v.spending_txid))
        else:
            if (old.observation.outpoint,old.observation.amount,old.observation.address_sequence,old.observation.coinbase)!=(v.outpoint,v.amount,v.address_sequence,v.coinbase):raise WalletError(6011)
            if old.observation==v:return old
            if expected_version is None or old.version!=expected_version:raise WalletError(6011)
            db.execute('UPDATE wallet_outputs SET state=?,height=?,block_hash=?,spending_txid=?,version=version+1 WHERE sequence=? AND version=?',(v.state,v.height,v.block_hash,v.spending_txid,old.sequence,expected_version))
        new=self._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(v.outpoint.txid,v.outpoint.index)).fetchone())
        db.execute("UPDATE wallet_sync SET state=CASE WHEN state='READY' THEN 'SCANNING' ELSE state END,revision=revision+1 WHERE singleton=1")
        refresh_output_bucket(db,new.sequence)
        self._audit(db,'OUTPUT_OBSERVED',dict(txid=v.outpoint.txid,vout=v.outpoint.index,version=new.version,state=v.state,height=v.height,block_hash=v.block_hash,spending_txid=v.spending_txid))
        return new

    def output(self,outpoint):
        if type(outpoint) is not OutPoint:raise ValidationError(4001)
        with self.database._atomic(write=False) as db:
            return self._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE txid=? AND vout=?',(outpoint.txid,outpoint.index)).fetchone())

    def output_page(self,*,after=0,limit=None,state=None):
        limit=self._page(after,limit)
        if state is not None and state not in ('UNCONFIRMED','CONFIRMED','SPENT','CONFLICTED','UNKNOWN'):raise ValidationError(4001)
        with self.database._atomic(write=False) as db:
            rows=db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE '+('state=? AND ' if state else '')+'sequence>? ORDER BY sequence LIMIT ?',((state,) if state else ())+(after,limit))
            return tuple(self._output(row) for row in rows)

    def record_operation(self,operation,kind,approval):
        """Persist immutable intent only; this method grants no signing authority."""
        operation_id(operation)
        if kind not in ('PAYMENT','PSBT'):raise ValidationError(4001)
        data=_json(approval,32768)
        fingerprint=hashlib.sha256(self.database.identity.wallet_id.encode('ascii')+self.database.identity.network.genesis_bytes+kind.encode('ascii')+data).hexdigest()
        with self.database._atomic() as db:
            old=db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone()
            if old:
                record=self._operation(old)
                if record.fingerprint!=fingerprint or record.kind!=kind:raise WalletError(6011)
                return record
            db.execute("INSERT INTO wallet_operations(operation,kind,approval,fingerprint,state,version) VALUES(?,?,?,?,'APPROVED',0)",(operation,kind,data,fingerprint))
            record=self._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone());self._audit(db,'OPERATION_RECORDED',dict(fingerprint=fingerprint),record.sequence);return record

    def operation(self,operation):
        operation_id(operation)
        with self.database._atomic(write=False) as db:return self._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())

    def operation_page(self,*,after=0,limit=None):
        limit=self._page(after,limit)
        with self.database._atomic(write=False) as db:return tuple(self._operation(row) for row in db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE sequence>? ORDER BY sequence LIMIT ?',(after,limit)))

    def _claim_once(self,operation,*,expected_version):
        coordinate(expected_version,I64-1);operation_id(operation);claim=str(uuid.uuid4())
        with self.database._atomic() as db:
            changed=db.execute("UPDATE wallet_operations SET claim=?,version=version+1 WHERE operation=? AND version=? AND claim IS NULL AND state IN ('APPROVED','RESERVED')",(claim,operation,expected_version)).rowcount
            if changed!=1:raise WalletError(6011)
            row=db.execute('SELECT sequence FROM wallet_operations WHERE operation=?',(operation,)).fetchone()
            self._audit(db,'OPERATION_CLAIMED',{},row[0])
            return claim

    def _reserve_inputs(self,operation,outputs,*,generation,claim=None,expected_sync_revision=None):
        if type(outputs) is not tuple or not 1<=len(outputs)<=self.database.storage_policy.mutation_batch or any(type(o) is not StoredOutput for o in outputs):raise ValidationError(4001)
        if len({o.sequence for o in outputs})!=len(outputs):raise FinancialSafetyError(8005)
        operation_id(operation)
        if expected_sync_revision is not None:coordinate(expected_sync_revision,I64-1)
        with self.database._atomic() as db:
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            sync=db.execute('SELECT state,height FROM wallet_sync WHERE singleton=1').fetchone()
            if sync is None or sync[0]!='READY' or db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():raise WalletError(6007)
            if expected_sync_revision is not None and db.execute('SELECT revision FROM wallet_sync WHERE singleton=1').fetchone()!=(expected_sync_revision,):raise WalletError(6011)
            op=self._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.state!='APPROVED' or op.claim is not None and op.claim!=claim:raise WalletError(6011)
            for output in outputs:
                current=self._output(db.execute('SELECT '+_OUTPUT_COLUMNS+' FROM wallet_outputs WHERE sequence=?',(output.sequence,)).fetchone())
                if current!=output or current.observation.state!='CONFIRMED' or current.observation.height is None or current.observation.height>sync[1]:raise WalletError(6007)
                if current.observation.coinbase and sync[1]-current.observation.height+1<101:raise WalletError(6007)
                if db.execute('SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1',(current.observation.outpoint.txid,current.observation.outpoint.index)).fetchone():raise WalletError(6007)
                db.execute('INSERT INTO wallet_reservations(output_sequence,operation_sequence,active) VALUES(?,?,1)',(output.sequence,op.sequence))
                refresh_output_bucket(db,output.sequence)
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1')
            db.execute("UPDATE wallet_operations SET state='RESERVED',version=version+1 WHERE sequence=?",(op.sequence,));self._audit(db,'INPUTS_RESERVED',dict(count=len(outputs)),op.sequence)

    def _persist_signed(self,operation,txid,raw,*,claim=None,signing_owner=None,expected_generation=None,expected_outputs=None,external_psbt=False,require_chain_ready=True,psbt_artifact=None):
        """Storage-only evidence primitive; signing controller verifies content first."""
        operation_id(operation);identifier(txid)
        if type(raw) is not bytes or not 1<=len(raw)<=self.database.storage_policy.maximum_transaction_bytes:raise ValidationError(4001)
        digest=hashlib.sha256(raw).hexdigest()
        if psbt_artifact is not None and (not external_psbt or type(psbt_artifact) is not bytes or not 5<=len(psbt_artifact)<=8388608):raise ValidationError(4001)
        if expected_outputs is not None and (type(expected_outputs) is not tuple or len(expected_outputs)>self.database.storage_policy.mutation_batch):raise ValidationError(4001)
        with self.database._atomic() as db:
            op=self._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.claim is not None and op.claim!=claim:raise WalletError(6011)
            prior=db.execute('SELECT txid,sha256 FROM wallet_signed_evidence WHERE operation_sequence=?',(op.sequence,)).fetchone()
            if prior:
                if prior!=(txid,digest):raise WalletError(6011)
                if signing_owner is not None and db.execute('SELECT owner,phase FROM wallet_signing_claims WHERE operation_sequence=?',(op.sequence,)).fetchone()!=(signing_owner,'SIGNED'):raise WalletError(6008)
                return op.state=='RECONCILIATION'
            if signing_owner is not None:
                if op.state!='EXTERNAL_SIGNING' or db.execute('SELECT owner,phase FROM wallet_signing_claims WHERE operation_sequence=?',(op.sequence,)).fetchone()!=(signing_owner,'STARTED'):raise WalletError(6011)
            elif external_psbt:
                if op.kind!='PSBT' or op.state!='EXTERNAL_SIGNING' or db.execute('SELECT 1 FROM wallet_psbt_operations WHERE operation_sequence=? AND (exported=1 OR sign_started=1)',(op.sequence,)).fetchone() is None:raise WalletError(6011)
            elif op.state not in ('RESERVED','CONSTRUCTED'):raise WalletError(6011)
            quarantine=False
            if expected_generation is not None:
                quarantine=db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(expected_generation,)
                quarantine=quarantine or require_chain_ready and db.execute('SELECT state FROM wallet_sync WHERE singleton=1').fetchone()!=('READY',)
                quarantine=quarantine or db.execute("SELECT 1 FROM wallet_operations WHERE sequence!=? AND state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED') LIMIT 1",(op.sequence,)).fetchone() is not None
            if expected_outputs is not None:
                for sequence,version in expected_outputs:
                    quarantine=quarantine or db.execute("SELECT o.version,o.state FROM wallet_outputs o JOIN wallet_reservations r ON r.output_sequence=o.sequence WHERE o.sequence=? AND r.operation_sequence=? AND r.active=1",(sequence,op.sequence)).fetchone()!=(version,'CONFIRMED')
            if psbt_artifact is not None:db.execute("INSERT INTO wallet_psbt_artifacts(operation_sequence,kind,payload,sha256) VALUES(?,'SIGNED',?,?)",(op.sequence,psbt_artifact,hashlib.sha256(psbt_artifact).hexdigest()))
            db.execute('INSERT INTO wallet_signed_evidence VALUES(?,?,?,?)',(op.sequence,txid,raw,digest))
            db.execute('UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?',('RECONCILIATION' if quarantine else 'SIGNED',op.sequence));self._audit(db,'SIGNED_EVIDENCE_PERSISTED',dict(txid=txid,sha256=digest,quarantined=quarantine),op.sequence)
            if signing_owner is not None:db.execute("UPDATE wallet_signing_claims SET phase='SIGNED' WHERE operation_sequence=?",(op.sequence,))
            return quarantine

    def signed_evidence(self,operation):
        operation_id(operation)
        with self.database._atomic(write=False) as db:
            row=db.execute("SELECT e.txid,CASE WHEN typeof(e.raw)='blob' AND length(e.raw) BETWEEN 1 AND 8388608 THEN e.raw ELSE NULL END,e.sha256 FROM wallet_signed_evidence e JOIN wallet_operations o ON o.sequence=e.operation_sequence WHERE o.operation=?",(operation,)).fetchone()
            if row is None:return None
            if row[1] is None or hashlib.sha256(row[1]).hexdigest()!=row[2]:raise WalletError(6008)
            identifier(row[0]);return row

    def _cancel_unsigned(self,operation,*,claim=None):
        operation_id(operation)
        with self.database._atomic() as db:
            op=self._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.claim is not None and op.claim!=claim or op.state not in ('APPROVED','RESERVED','CONSTRUCTED') or db.execute('SELECT 1 FROM wallet_signed_evidence WHERE operation_sequence=?',(op.sequence,)).fetchone():raise WalletError(6011)
            reserved=tuple(r[0] for r in db.execute('SELECT output_sequence FROM wallet_reservations WHERE operation_sequence=? AND active=1 LIMIT 16385',(op.sequence,)))
            if len(reserved)>16384:raise WalletError(6008)
            db.execute("UPDATE wallet_operations SET state='CANCELLED',version=version+1 WHERE sequence=?",(op.sequence,));db.execute('UPDATE wallet_reservations SET active=0 WHERE operation_sequence=? AND active=1',(op.sequence,))
            for sequence in reserved:refresh_output_bucket(db,sequence)
            db.execute('UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1');self._audit(db,'UNSIGNED_OPERATION_CANCELLED',{},op.sequence)

    def observe_transaction(self,txid,state,*,height=None,block_hash=None,fee=None,expected_version=None):
        identifier(txid)
        if state not in ('UNCONFIRMED','CONFIRMED','CONFLICTED','UNKNOWN'):raise ValidationError(4001)
        if height is None:
            if block_hash is not None or state=='CONFIRMED':raise ValidationError(4001)
        else:coordinate(height,I64);identifier(block_hash)
        if fee is not None and type(fee) is not Amount:raise ValidationError(4001)
        if expected_version is not None:coordinate(expected_version,I64-1)
        values=(state,height,block_hash,None if fee is None else fee.units)
        with self.database._atomic() as db:return self._observe_transaction_sql(db,txid,state,height=height,block_hash=block_hash,fee=fee,expected_version=expected_version)

    def _observe_transaction_sql(self,db,txid,state,*,height=None,block_hash=None,fee=None,expected_version=None):
        values=(state,height,block_hash,None if fee is None else fee.units)
        prior=db.execute('SELECT sequence,state,height,block_hash,fee,version FROM wallet_history WHERE txid=?',(txid,)).fetchone()
        if prior:
            if prior[1:5]==values:return prior[0],prior[5]
            if prior[5]!=expected_version:raise WalletError(6011)
            db.execute('UPDATE wallet_history SET state=?,height=?,block_hash=?,fee=?,version=version+1 WHERE sequence=?',(*values,prior[0]))
        else:
            if expected_version is not None:raise WalletError(6011)
            db.execute('INSERT INTO wallet_history(txid,state,height,block_hash,fee,version) VALUES(?,?,?,?,?,0)',(txid,*values))
        db.execute("UPDATE wallet_sync SET state=CASE WHEN state='READY' THEN 'SCANNING' ELSE state END,revision=revision+1 WHERE singleton=1")
        record=db.execute('SELECT sequence,version FROM wallet_history WHERE txid=?',(txid,)).fetchone()
        self._audit(db,'TRANSACTION_OBSERVED',dict(txid=txid,state=state,height=height,block_hash=block_hash,fee=None if fee is None else fee.units,version=record[1]))
        return record

    def history_page(self,*,after=0,limit=None):
        limit=self._page(after,limit)
        with self.database._atomic(write=False) as db:
            rows=db.execute('SELECT sequence,txid,state,height,block_hash,fee,version FROM wallet_history WHERE sequence>? ORDER BY sequence LIMIT ?',(after,limit))
            result=[]
            for row in rows:
                sequence,txid,state,height,block_hash,fee,version=row
                identifier(txid);coordinate(sequence,I64);coordinate(version,I64)
                if fee is not None:Amount(fee)
                if state not in ('UNCONFIRMED','CONFIRMED','CONFLICTED','UNKNOWN'):raise WalletError(6008)
                result.append(dict(sequence=sequence,txid=txid,state=state,height=height,block_hash=block_hash,fee=fee,version=version))
            return tuple(result)

    def save_checkpoint(self,name,cursor,*,expected_revision=None,complete=False):
        operation_id(name)
        if name.startswith('__sdk6_'):raise ValidationError(4001)
        data=_json(cursor,16384)
        if type(complete) is not bool:raise ValidationError(4001)
        if expected_revision is not None:coordinate(expected_revision,I64-1)
        with self.database._atomic() as db:
            old=db.execute('SELECT revision FROM wallet_checkpoints WHERE name=?',(name,)).fetchone()
            if old is None:
                if expected_revision is not None:raise WalletError(6011)
                revision=0;db.execute('INSERT INTO wallet_checkpoints VALUES(?,?,?,0)',(name,data,int(complete)))
            else:
                if old!=(expected_revision,):raise WalletError(6011)
                revision=expected_revision+1;db.execute('UPDATE wallet_checkpoints SET cursor=?,complete=?,revision=? WHERE name=?',(data,int(complete),revision,name))
            return revision

    def checkpoint(self,name):
        operation_id(name)
        with self.database._atomic(write=False) as db:
            row=db.execute("SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,complete,revision FROM wallet_checkpoints WHERE name=?",(name,)).fetchone()
            if row is None:return None
            coordinate(row[2],I64);return dict(cursor=_decode(row[0],16384),complete=bool(row[1]),revision=row[2])

    def audit_page(self,*,after=0,limit=None):
        limit=self._page(after,limit)
        with self.database._atomic(write=False) as db:
            return tuple(dict(sequence=row[0],operation_sequence=row[1],kind=row[2],data=_decode(row[3],4096)) for row in db.execute("SELECT sequence,operation_sequence,kind,CASE WHEN typeof(data)='blob' AND length(data)<=4096 THEN data ELSE NULL END FROM wallet_audit WHERE sequence>? ORDER BY sequence LIMIT ?",(after,limit)))
