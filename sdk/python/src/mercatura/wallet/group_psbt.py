# SPDX-License-Identifier: MIT
"""Group PSBT controller over the shared offline approval/reservation lifecycle."""
from mercatura.amounts import Amount,FeeLimits,checked_total
from mercatura.transactions.models import TransactionOutput
from mercatura.transactions.group_psbt import GroupPSBT,GROUP_SIGNATURE
from mercatura.transactions.psbt import PUBLIC_KEY,SIGNATURE
from mercatura.transactions.group_authorization import GROUP_CONTEXT,grouped_digests
from mercatura.transactions.authorization import STANDARD_CONTEXT,standard_auth_digest
from mercatura.transactions.independent import TransactionResources
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CompatibilityError
from .groups import GroupManager
from .group_signing import owned_group_key
from .signing import owned_standard_key
from .psbt import WalletPSBT


class GroupWalletPSBT(WalletPSBT):
    _psbt_type=GroupPSBT

    def __init__(self,groups: GroupManager,*,candidate_height: int):
        if type(groups) is not GroupManager or type(candidate_height) is not int or not 0<=candidate_height<=2147483647:raise ValidationError(4001)
        super().__init__(groups.database,wallet=groups.wallet)
        self.groups=groups;self.candidate_height=candidate_height

    def _resources(self):return TransactionResources(maximum_bytes=self.database.storage_policy.maximum_transaction_bytes)

    def _approval_extra(self):return dict(authorization='MercaWeave',candidate_height=self.candidate_height)

    def _verify_approval(self,approval):
        if approval.get('authorization')!='MercaWeave' or approval.get('candidate_height')!=self.candidate_height:raise WalletError(6008)

    def _inspection(self,psbt,native=None):
        native=self.groups.native if native is None else native
        if native is None:raise CompatibilityError(5004)
        return psbt.inspect(native,self.database.identity.network,candidate_height=self.candidate_height,resources=self._resources())

    def _verify_supplied(self,psbt,native):return self._inspection(psbt,native)

    def _finalize(self,psbt,native,limits):
        return psbt.finalize(native,self.database.identity.network,limits=limits,candidate_height=self.candidate_height,resources=self._resources())

    def _verify_expected(self,psbt,recipients,change_indexes,limits):
        if type(psbt) is not GroupPSBT or type(recipients) is not tuple or not 1<=len(recipients)<=1000 or any(type(item) is not TransactionOutput or item.address.network!=self.database.identity.network for item in recipients) or type(change_indexes) is not tuple or type(limits) is not FeeLimits:raise ValidationError(4001)
        inspection=self._inspection(psbt);tx=inspection.prepared.transaction;spent=inspection.prepared.spent_outputs
        if len(tx.inputs)>self.database.storage_policy.mutation_batch:raise ValidationError(4001)
        if any(type(index) is not int or not 0<=index<len(tx.outputs) for index in change_indexes) or len(set(change_indexes))!=len(change_indexes):raise ValidationError(4005)
        payout=tuple(output for output in tx.outputs if output.index not in change_indexes)
        if [(output.amount,output.script) for output in payout]!=[(item.amount,item.address.script_pub_key) for item in recipients]:raise FinancialSafetyError(8006)
        with self.database._atomic(write=False) as db:
            for index in change_indexes:
                script=tx.outputs[index].script
                if script[:2]==b'\x52\x20':
                    row=db.execute('SELECT a.origin,k.branch FROM wallet_addresses a LEFT JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.script=?',(script,)).fetchone()
                    if row is None or self.wallet is not None and row!=('DERIVED',1):raise WalletError(6007)
                else:
                    row=db.execute('SELECT g.purpose,g.state,g.origin,i.operation FROM wallet_addresses a JOIN wallet_group_members m ON m.address_sequence=a.sequence JOIN wallet_groups g ON g.sequence=m.group_sequence LEFT JOIN wallet_group_issuance i ON i.address_sequence=a.sequence WHERE a.script=?',(script,)).fetchone()
                    if row is None or row[:2]!=(1,'READY') or self.wallet is not None and (row[2] not in ('DERIVED','RECOVERED') or row[3] is None):raise WalletError(6007)
            if self.wallet is None:
                for output in spent:
                    if db.execute('SELECT 1 FROM wallet_addresses WHERE script=?',(output.script,)).fetchone() is None:raise WalletError(6014)
        try:fee=Amount(checked_total(output.amount for output in spent).units-checked_total(output.amount for output in tx.outputs).units);limits.validate(fee,inspection.prepared.estimated_signed_metrics.effective)
        except ValueError:raise FinancialSafetyError(8002) from None
        return tx,spent,fee

    def _owned_inputs(self,spent):
        result=[]
        with self.database._atomic(write=False) as db:
            for output in spent:
                row=db.execute('SELECT a.sequence,a.key_sequence,g.origin FROM wallet_addresses a LEFT JOIN wallet_group_members m ON m.address_sequence=a.sequence LEFT JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE a.script=?',(output.script,)).fetchone()
                result.append(None if row is None or (row[1] is None if output.script[:2]==b'\x52\x20' else row[2] not in ('DERIVED','RECOVERED')) else row[0])
        return tuple(result)

    def _verify_change_key(self,address_sequence,script):
        if script[:2]==b'\x52\x20':return super()._verify_change_key(address_sequence,script)
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT g.record_id FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE m.address_sequence=?',(address_sequence,)).fetchone()
        if row is None:raise WalletError(6007)
        with owned_group_key(self.groups,row[0]):pass

    def _sign_maps(self,psbt,spent,owned):
        inspection=self._inspection(psbt);prepared=inspection.prepared
        digests=grouped_digests(self.wallet._native,prepared);maps=[dict(entries) for entries in psbt.input_maps]
        for group,digest in zip(prepared.groups,digests.authorization):
            if GROUP_SIGNATURE in maps[group.anchor] or not any(owned[member.input_index] is not None for member in group.members):continue
            with self.database._atomic(write=False) as db:row=db.execute('SELECT record_id FROM wallet_groups WHERE public_key=?',(group.public_key,)).fetchone()
            if row is None:raise WalletError(6014)
            with owned_group_key(self.groups,row[0]) as (secret,public):
                signature=secret.sign(digest,context=GROUP_CONTEXT)
                if not public.verify(digest,signature,context=GROUP_CONTEXT):raise FinancialSafetyError(8013)
                maps[group.anchor][GROUP_SIGNATURE]=signature
        for index,(output,address_sequence) in enumerate(zip(spent,owned)):
            if output.script[:2]!=b'\x52\x20' or address_sequence is None or SIGNATURE in maps[index]:continue
            with owned_standard_key(self.wallet,address_sequence,output.script) as (secret,public):
                digest=standard_auth_digest(self.wallet._native,self.database.identity.network,prepared.transaction,spent,index)
                signature=secret.sign(digest,context=STANDARD_CONTEXT)
                if not public.verify(digest,signature,context=STANDARD_CONTEXT) or maps[index][PUBLIC_KEY]!=public.export():raise FinancialSafetyError(8013)
                maps[index][SIGNATURE]=signature
        return GroupPSBT(psbt.global_map,tuple(tuple(sorted(values.items())) for values in maps),psbt.output_maps)

    def _complete(self,psbt):return all(self._inspection(psbt).complete)
