# SPDX-License-Identifier: MIT
"""Grouped signing through the existing immutable approval/evidence lifecycle."""
from contextlib import contextmanager
from dataclasses import replace
from mercatura.amounts import Amount,FeeRate
from mercatura.crypto import NativeLibrary
from mercatura.transactions.models import SpentOutput
from mercatura.transactions.independent import TransactionResources
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.group_authorization import GROUP_CONTEXT,grouped_digests,attach_group_signatures,verify_grouped
from mercatura.transactions.authorization import standard_auth_digest,STANDARD_CONTEXT
from mercatura.errors import ValidationError,WalletError,FinancialSafetyError,CompatibilityError
from .groups import GroupManager
from .group_addresses import GroupAddressManager
from .group_selection import GroupCoinSelector,GroupSelectionPolicy,GroupSelectionPlan
from .group_fees import GroupFundingPreview,fund_grouped,verify_grouped_fees
from .fees import DEFAULT_DUST_RATE
from .signing import StandardWalletSigner


@contextmanager
def owned_group_key(groups: GroupManager,group_id: str):
    wallet=groups.wallet;group=groups.store.lookup(group_id)
    if wallet is None or group is None or group.state!='READY' or group.origin not in ('DERIVED','RECOVERED'):raise WalletError(6014)
    with wallet.session._private_material() as master:
        secret,public=master.derive_mercaweave(wallet.identity.network.genesis_bytes,group.account,group.purpose,group.group_index,require_lock=wallet._require_lock)
        with secret,public:
            if public.export()!=group.public_key:raise WalletError(6008)
            yield secret,public


class GroupWalletSigner(StandardWalletSigner):
    _verify_fees=staticmethod(verify_grouped_fees)

    def __init__(self,groups: GroupManager,provider,*,selection_policy: GroupSelectionPolicy|None=None,resources: TransactionResources|None=None,dust_rate: FeeRate=DEFAULT_DUST_RATE):
        if type(groups) is not GroupManager or groups.wallet is None or type(groups.native) is not NativeLibrary:raise ValidationError(4001)
        super().__init__(groups.wallet,provider,dust_rate=dust_rate)
        self.groups=groups;self.selector=GroupCoinSelector(groups,provider,policy=selection_policy,resources=resources)

    def _owned_group(self,group_id):
        return owned_group_key(self.groups,group_id)

    def _selection_from_saved(self,saved,outputs):
        with self.database._atomic(write=False) as db:
            entries=tuple(entry for row in outputs if (entry:=self.selector._describe(db,row)) is not None)
        selection=GroupSelectionPlan(saved['wallet_id'],saved['genesis_hash'],tuple(outputs),Amount(saved['target']),Amount(saved['estimated_fee']),saved['estimated_signed_size'],saved['base_size'],FeeRate(*saved['rate']),Amount(saved['maximum_fee']),saved['height'],saved['block_hash'],saved['revision'],saved['strategy'],entries,TransactionResources(**saved['resources']))
        if selection.approval()!=saved:raise WalletError(6008)
        return selection

    def _spent(self,selection):
        result=[]
        with self.database._atomic(write=False) as db:
            for row in selection.outputs:
                script=db.execute('SELECT script FROM wallet_addresses WHERE sequence=?',(row.observation.address_sequence,)).fetchone()
                if script is None:raise WalletError(6008)
                result.append(SpentOutput(row.observation.outpoint,row.observation.amount,script[0]))
        return tuple(result)

    def _fund_preview(self,selection,recipients,**options):
        return fund_grouped(self.groups.native,self.wallet.identity.network,selection,recipients,spent_outputs=self._spent(selection),**options)

    def _change_record(self,preview,verify_ownership):
        if preview.change is None:return None
        script=preview.change.address.script_pub_key
        with self.database._atomic(write=False) as db:
            row=db.execute('SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM wallet_addresses WHERE script=?',(script,)).fetchone()
            if row is None:raise WalletError(6007)
            if script[:2]==b'\x52\x20':
                key=db.execute('SELECT branch,origin,state FROM wallet_keys WHERE sequence=?',(row[3],)).fetchone()
                if key!=(1,'DERIVED','READY'):raise WalletError(6007)
                group_id=None
            else:
                member=db.execute('SELECT g.record_id,i.operation FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence JOIN wallet_group_issuance i ON i.address_sequence=m.address_sequence WHERE m.address_sequence=?',(row[0],)).fetchone()
                if member is None:raise WalletError(6007)
                group_id=member[0]
        if group_id is None:
            if verify_ownership:
                with self._owned_key(row[0],script):pass
        else:
            group=self.groups.store.lookup(group_id)
            if group is None or group.purpose!=1 or group.state!='READY':raise WalletError(6007)
            address=GroupAddressManager(self.groups)._record(group,row,member[1])
            with self.groups.native.public_key(group.public_key) as public:
                if public.mercaweave_commitment(self.wallet.identity.network.genesis_bytes,address.nonce)!=script[2:]:raise WalletError(6008)
            if verify_ownership:
                with self._owned_group(group_id):pass
        return row[1]

    def _validate_preview(self,preview,*,verify_ownership=True):
        if type(preview) is not GroupFundingPreview or preview.selection.wallet_id!=self.wallet.identity.wallet_id or preview.prepared.network!=self.wallet.identity.network:raise ValidationError(4001)
        selection=self._selection_from_saved(preview.selection.approval(),preview.selection.outputs)
        decoded=decode_transaction(bytes.fromhex(preview.prepared.transaction.raw),maximum_bytes=preview.resources.maximum_bytes)
        if decoded!=preview.prepared.transaction:raise FinancialSafetyError(8006)
        change_record=self._change_record(preview,verify_ownership)
        if preview.change is None:
            from mercatura.addresses import ScriptPubKey
            change_address=ScriptPubKey(self._spent(selection)[0].script).address(self.wallet.identity.network)
        else:change_address=preview.change.address
        rebuilt=self._fund_preview(selection,preview.recipients,change_address=change_address,limits=preview.limits,dust_rate=self.dust_rate,change_position=preview.prepared.change_index,locktime=decoded.locktime,allow_fee_remainder=preview.allow_fee_remainder,resources=preview.resources,sequences=tuple(item.sequence for item in decoded.inputs))
        if rebuilt.prepared.transaction!=decoded or getattr(rebuilt.prepared,'groups',())!=getattr(preview.prepared,'groups',()) or rebuilt.prepared.recipient_indexes!=preview.prepared.recipient_indexes or rebuilt.encoded_fee!=preview.encoded_fee or rebuilt.required_fee!=preview.required_fee or rebuilt.prepared.change_index!=preview.prepared.change_index or rebuilt.prepared.estimated_signed_metrics!=preview.prepared.estimated_signed_metrics or rebuilt.prepared.verification_cost!=preview.prepared.verification_cost:raise FinancialSafetyError(8006)
        if preview.selection.group_inputs and tuple((output.outpoint,output.amount,output.script) for output in rebuilt.prepared.spent_outputs)!=tuple((output.outpoint,output.amount,output.script) for output in preview.prepared.spent_outputs):raise FinancialSafetyError(8006)
        return rebuilt,change_record

    def _signing_context(self):
        self.groups.native.validate_protocol_context(9,GROUP_CONTEXT)
        self.groups.native.validate_protocol_context(4,STANDARD_CONTEXT)

    def _sign_witnesses(self,preview,spent,current):
        if not preview.selection.group_inputs:return super()._sign_witnesses(preview,spent,current)
        if tuple((output.outpoint,output.amount,output.script) for output in spent)!=tuple((output.outpoint,output.amount,output.script) for output in preview.prepared.spent_outputs):raise FinancialSafetyError(8004)
        prepared=replace(preview.prepared,spent_outputs=spent)
        digests=grouped_digests(self.groups.native,prepared);signatures=[]
        identifiers={entry.public_key:entry.group_id for entry in preview.selection.group_inputs}
        for group,digest in zip(prepared.groups,digests.authorization):
            with self._owned_group(identifiers[group.public_key]) as (secret,public):
                signature=secret.sign(digest,context=GROUP_CONTEXT)
                if not public.verify(digest,signature,context=GROUP_CONTEXT):raise FinancialSafetyError(8013)
                signatures.append(signature)
        standard=[]
        for index,row in enumerate(current):
            if spent[index].script[:2]==b'\x53\x20':standard.append(None);continue
            with self._owned_key(row.observation.address_sequence,spent[index].script) as (secret,public):
                digest=standard_auth_digest(self.groups.native,prepared.network,prepared.transaction,spent,index)
                signature=secret.sign(digest,context=STANDARD_CONTEXT)
                if not public.verify(digest,signature,context=STANDARD_CONTEXT):raise FinancialSafetyError(8013)
                standard.append((signature,public.export()))
        raw=attach_group_signatures(prepared,tuple(signatures),standard_witnesses=tuple(standard),resources=preview.resources)
        if not verify_grouped(self.groups.native,prepared,raw,resources=preview.resources):raise FinancialSafetyError(8013)
        return tuple(item.witness for item in decode_transaction(raw).inputs)
