# SPDX-License-Identifier: MIT
"""Durable public signing requests; no secret custody or financial RPC operations."""
import hashlib
import uuid
from dataclasses import dataclass,field
from mercatura.errors import WalletError,ValidationError
from .independent_store import WalletDatabase,_encode
from .storage import WalletStateStore,_OPERATION_COLUMNS,_json,_decode
from .keys import operation_id


def approval_envelope(database,raw,request):
    if type(database) is not WalletDatabase or type(raw) is not bytes or not 1<=len(raw)<=8388608:raise ValidationError(4001)
    payload=_json(request,1048576)
    return dict(wallet_id=database.identity.wallet_id,identity_sha256=hashlib.sha256(_encode(database.identity).encode('ascii')).hexdigest(),unsigned_sha256=hashlib.sha256(raw).hexdigest(),request_sha256=hashlib.sha256(payload).hexdigest())


@dataclass(frozen=True)
class ApprovedConstruction:
    operation: str
    claim: str|None
    operation_version: int
    state: str
    raw: bytes=field(repr=False)
    request: dict=field(repr=False)


class WalletSigningStore:
    def __init__(self,database):
        if type(database) is not WalletDatabase:raise ValidationError(4001)
        self.database=database;self.store=WalletStateStore(database)

    def retain_request(self,operation,raw,request,*,generation):
        operation_id(operation);envelope=approval_envelope(self.database,raw,request);payload=_json(request,1048576)
        if len(raw)>self.database.storage_policy.maximum_transaction_bytes:raise ValidationError(4001)
        with self.database._atomic() as db:
            from .recovery_state import require_issuance
            require_issuance(db)
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.approval.get('intent')!=envelope:raise WalletError(6011)
            prior=db.execute('SELECT raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?',(op.sequence,)).fetchone()
            if prior is not None:
                if prior!=(envelope['unsigned_sha256'],envelope['request_sha256']):raise WalletError(6011)
                return
            if op.state!='APPROVED' or op.claim is not None:raise WalletError(6011)
            db.execute('INSERT INTO wallet_constructions VALUES(?,?,?,?,?)',(op.sequence,raw,payload,envelope['unsigned_sha256'],envelope['request_sha256']))
            self.store._audit(db,'SIGNING_REQUEST_RETAINED',dict(unsigned_sha256=envelope['unsigned_sha256'],request_sha256=envelope['request_sha256']),op.sequence)

    def complete_reservation(self,operation,*,claim,generation):
        operation_id(operation)
        with self.database._atomic() as db:
            from .recovery_state import require_issuance
            require_issuance(db)
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.claim is None or op.claim!=claim or op.state not in ('RESERVED','CONSTRUCTED') or db.execute('SELECT 1 FROM wallet_constructions WHERE operation_sequence=?',(op.sequence,)).fetchone() is None:raise WalletError(6011)
            if op.state=='RESERVED':
                db.execute("UPDATE wallet_operations SET state='CONSTRUCTED',version=version+1 WHERE sequence=?",(op.sequence,))
                self.store._audit(db,'CONSTRUCTION_RESERVATION_COMPLETE',{},op.sequence)

    def construction(self,operation,*,claim):
        operation_id(operation)
        with self.database._atomic(write=False) as db:
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(operation,)).fetchone())
            if op is None or op.claim!=claim or claim is None and op.state!='APPROVED':raise WalletError(6011)
            row=db.execute("SELECT CASE WHEN typeof(unsigned_raw)='blob' AND length(unsigned_raw) BETWEEN 1 AND 8388608 THEN unsigned_raw ELSE NULL END,CASE WHEN typeof(request)='blob' AND length(request) BETWEEN 2 AND 1048576 THEN request ELSE NULL END,raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?",(op.sequence,)).fetchone()
            if row is None or row[0] is None or row[1] is None:raise WalletError(6008)
            request=_decode(row[1],1048576);envelope=approval_envelope(self.database,row[0],request)
            if (envelope['unsigned_sha256'],envelope['request_sha256'])!=row[2:] or op.approval.get('intent')!=envelope:raise WalletError(6008)
            return ApprovedConstruction(operation,claim,op.version,op.state,row[0],request)

    def begin_signing(self,construction,*,generation):
        if type(construction) is not ApprovedConstruction:raise ValidationError(4001)
        envelope=approval_envelope(self.database,construction.raw,construction.request)
        owner=str(uuid.uuid4())
        with self.database._atomic() as db:
            from .recovery_state import require_issuance
            require_issuance(db)
            if db.execute('SELECT generation FROM encrypted_vault WHERE singleton=1').fetchone()!=(generation,):raise WalletError(6004)
            op=self.store._operation(db.execute('SELECT '+_OPERATION_COLUMNS+' FROM wallet_operations WHERE operation=?',(construction.operation,)).fetchone())
            if op is None or op.claim is None or op.claim!=construction.claim or op.version!=construction.operation_version or op.state!='CONSTRUCTED':raise WalletError(6011)
            if op.approval.get('intent')!=envelope or db.execute('SELECT raw_hash,request_hash FROM wallet_constructions WHERE operation_sequence=?',(op.sequence,)).fetchone()!=(envelope['unsigned_sha256'],envelope['request_sha256']):raise WalletError(6008)
            if db.execute("SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')").fetchone():raise WalletError(6007)
            if db.execute('SELECT 1 FROM wallet_signing_claims WHERE operation_sequence=?',(op.sequence,)).fetchone():raise WalletError(6011)
            db.execute("INSERT INTO wallet_signing_claims VALUES(?,?,'STARTED')",(op.sequence,owner))
            # Conservative global hold while another process can possess signing
            # authority. A missing return/completion is never permission to retry.
            db.execute("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?",(op.sequence,))
            self.store._audit(db,'LOCAL_SIGNING_STARTED',{},op.sequence)
            return owner
