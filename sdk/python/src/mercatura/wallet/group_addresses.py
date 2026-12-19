# SPDX-License-Identifier: MIT
"""Explicit group address distribution; preserves every prepared ownership identity."""
from dataclasses import dataclass,field
from contextlib import nullcontext
from mercatura.addresses import Address
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CompatibilityError,MercaturaError
from .addresses import WalletAddress
from .groups import GroupManager,WalletGroup
from .keys import operation_id
from .group_storage import _uuid
from .storage import identifier
from .recovery_state import initialize_recovery


@dataclass(frozen=True)
class GroupAddress:
    wallet_id: str
    genesis_hash: str
    group_id: str
    position: int
    nonce: bytes=field(repr=False)
    record: WalletAddress
    distribution_operation: str|None=field(repr=False)

    def __post_init__(self):
        _uuid(self.wallet_id);_uuid(self.group_id);identifier(self.genesis_hash)
        if type(self.position) is not int or not 0<=self.position<64 or type(self.nonce) is not bytes or len(self.nonce)!=32 or type(self.record) is not WalletAddress or self.record.origin!='MERCAWEAVE':raise ValidationError(4001)
        if self.distribution_operation is not None:operation_id(self.distribution_operation)

    @property
    def address(self) -> str:return self.record.address

    @property
    def script(self) -> bytes:return self.record.script


class GroupAddressManager:
    def __init__(self,groups: GroupManager):
        if type(groups) is not GroupManager:raise ValidationError(4001)
        self.groups=groups;self.database=groups.database

    def _ownership_failure(self,group):
        initialize_recovery(self.database,'MERCAWEAVE_RECORDS',dict(reason='GROUP_ADDRESS_OWNERSHIP_MISMATCH',group=group.record_id))
        raise WalletError(6008)

    def _record(self,group,row,operation):
        try:
            if type(row) is not tuple or len(row)!=7:raise WalletError(6008)
            record=WalletAddress(*row)
            parsed=Address.parse(record.address,self.database.identity.network)
        except (MercaturaError,TypeError):self._ownership_failure(group)
        if record.origin!='MERCAWEAVE' or parsed.script_pub_key!=record.script:self._ownership_failure(group)
        with self.database._atomic(write=False) as db:
            member=db.execute("SELECT address_index,CASE WHEN typeof(nonce)='blob' AND length(nonce)=32 THEN nonce END FROM wallet_group_members WHERE address_sequence=? AND group_sequence=?",(record.sequence,group.sequence)).fetchone()
        if member is None or type(member[0]) is not int or not 0<=member[0]<64 or type(member[1]) is not bytes or len(member[1])!=32:self._ownership_failure(group)
        return GroupAddress(self.database.identity.wallet_id,self.database.identity.network.genesis_hash,group.record_id,member[0],member[1],record,operation)

    def allocate(self,operation: str,group: WalletGroup,*,authorize: bool=False) -> GroupAddress:
        if authorize is not True:raise FinancialSafetyError(8007)
        operation_id(operation);current=self.groups._current(group);wallet=self.groups.wallet
        if self.groups.native is None:raise CompatibilityError(5004)
        # The public-record storage claim is committed before return. A subsequent
        # validation failure retains that identity and never redistributes it.
        with wallet._custody() if wallet is not None else nullcontext():
            with wallet.session._private_material() if wallet is not None else nullcontext(None) as master:
                if wallet is not None:
                    if current.origin not in ('DERIVED','RECOVERED'):raise WalletError(6014)
                    secret,public=master.derive_mercaweave(self.database.identity.network.genesis_bytes,current.account,current.purpose,current.group_index,require_lock=wallet.session._requires_locked_memory)
                else:
                    secret=None;public=self.groups.native.public_key(current.public_key)
                try:
                    with public:
                        if public.export()!=current.public_key:self._ownership_failure(current)
                        raw=self.groups.store.issue(operation,current.record_id)
                        address=self._record(current,raw,operation)
                        if master is not None and master.address_nonce(self.database.identity.network.genesis_bytes,current.account,current.purpose,current.group_index,address.position)!=address.nonce:self._ownership_failure(current)
                        expected=public.mercaweave_commitment(self.database.identity.network.genesis_bytes,address.nonce)
                        if Address.parse(address.address,self.database.identity.network).program!=expected:self._ownership_failure(current)
                        return address
                finally:
                    if secret is not None:secret.close()

    def page(self,group: WalletGroup,*,after: int=-1,limit: int|None=None) -> tuple[GroupAddress,...]:
        current=self.groups._current(group);rows=self.groups.store.members(current.record_id,after=after,limit=limit)
        result=[]
        for row in rows:
            with self.database._atomic(write=False) as db:
                issued=db.execute('SELECT operation FROM wallet_group_issuance WHERE address_sequence=?',(row[2],)).fetchone()
            result.append(self._record(current,row[2:],None if issued is None else issued[0]))
        return tuple(result)

    def receive_core(self,operation: str,*,account: int=0,purpose: str='receive',label: str='',authorize: bool=False) -> Address:
        return self.groups.receive_core(operation,account=account,purpose=purpose,label=label,authorize=authorize)
