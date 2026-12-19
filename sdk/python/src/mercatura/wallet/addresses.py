# SPDX-License-Identifier: MIT
"""Standard PQ controllers and shared permanent native-address records."""
from dataclasses import dataclass
import uuid
from mercatura.addresses import Address,AddressKind
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError
from .independent import WalletKind
from .independent_store import WalletDatabase
from .encryption import EncryptedWallet
from .keys import PublicKeyRecord,operation_id


@dataclass(frozen=True)
class WalletAddress:
    sequence: int
    record_id: str
    operation: str
    key_sequence: int|None
    address: str
    script: bytes
    origin: str

    def __post_init__(self):
        try:
            record=uuid.UUID(self.record_id)
            valid=str(record)==self.record_id and record.version==4
        except (ValueError,TypeError,AttributeError):valid=False
        if not valid or type(self.sequence) is not int or self.sequence<1 or self.origin not in ('DERIVED','IMPORTED','WATCH_ONLY','MERCAWEAVE'):raise WalletError(6008)
        if type(self.script) is not bytes or len(self.script)!=34 or self.script[:2]!=(b'\x53\x20' if self.origin=='MERCAWEAVE' else b'\x52\x20'):raise WalletError(6008)
        if self.origin in ('WATCH_ONLY','MERCAWEAVE'):
            if self.key_sequence is not None:raise WalletError(6008)
        elif type(self.key_sequence) is not int or self.key_sequence<1:raise WalletError(6008)


class AddressManager:
    def __init__(self,database,*,wallet=None):
        if type(database) is not WalletDatabase:raise ValidationError(4001)
        if wallet is None:
            if database.identity.kind!=WalletKind.WATCH_ONLY:raise WalletError(6014)
        elif type(wallet) is not EncryptedWallet or wallet.database is not database:raise ValidationError(4001)
        self._db=database;self._wallet=wallet

    def _record(self,row):
        record=WalletAddress(*row)
        parsed=Address.parse(record.address,self._db.identity.network)
        if parsed.script_pub_key!=record.script:raise WalletError(6008)
        return record

    def allocate(self,operation,*,account=0,branch=0):
        from .recovery_state import require_issuance
        with self._db._atomic(write=False) as db:require_issuance(db)
        operation_id(operation)
        if self._wallet is None:raise WalletError(6014)
        with self._wallet._custody():
            fresh=self._db.key_record(operation) is None
            key=self._wallet.derive(operation,account=account,branch=branch)
            address=Address(self._db.identity.network,2,bytes.fromhex(key.commitment))
            return self._record(self._db.register_address(operation,address,key_sequence=key.sequence,origin='DERIVED',generation=self._wallet._generation,fresh_derivation=fresh))

    def allocate_imported(self,operation,key):
        from .recovery_state import require_issuance
        with self._db._atomic(write=False) as db:require_issuance(db)
        operation_id(operation)
        if self._wallet is None or type(key) is not PublicKeyRecord or key.origin!='IMPORTED':raise WalletError(6014)
        with self._wallet._custody(),self._wallet.imported_seed(key) as seed:
            secret,public=seed.keypair()
            with secret,public:
                if public.standard_commitment().hex()!=key.commitment:raise WalletError(6008)
            address=Address(self._db.identity.network,2,bytes.fromhex(key.commitment))
            return self._record(self._db.register_address(operation,address,key_sequence=key.sequence,origin='IMPORTED',generation=self._wallet._generation))

    def watch(self,operation,address,*,authorize=False):
        from .recovery_state import require_issuance
        with self._db._atomic(write=False) as db:require_issuance(db)
        operation_id(operation)
        if authorize is not True:raise FinancialSafetyError(8011)
        if self._wallet is not None:raise WalletError(6014)
        if type(address) is not Address or address.network!=self._db.identity.network:raise WalletError(6010)
        if address.kind!=AddressKind.STANDARD_PQ:raise WalletError(6014)
        return self._record(self._db.register_address(operation,address))

    def destination(self,text):
        """Recognize v2/v3 destinations; does not grant ownership or group readiness."""
        return Address.parse(text,self._db.identity.network)

    def page(self,*,after=0,limit=None):
        return tuple(self._record(row) for row in self._db.address_page(after=after,limit=limit))

    def lookup(self,script):
        row=self._db.address_lookup(script)
        return None if row is None else self._record(row)
