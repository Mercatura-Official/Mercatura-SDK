#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Disposable offline grouped signing and held full restore; no node or broadcast.

The previous transaction is synthetic and non-spendable. No real-wallet inputs,
production credentials or private diagnostic output are accepted by this example.
"""
from dataclasses import replace
from pathlib import Path
from tempfile import TemporaryDirectory
import json,os
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput,SpentOutput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.mercaweave import GroupMember,construct_grouped
from mercatura.transactions.group_psbt import prepare_group_psbt
from mercatura.transactions.group_authorization import verify_grouped
from mercatura.wallet.independent import WalletKind
from mercatura.wallet.independent_store import WalletDatabase
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.groups import GroupManager
from mercatura.wallet.group_addresses import GroupAddressManager
from mercatura.wallet.group_psbt import GroupWalletPSBT
from mercatura.wallet.group_fees import compare_group_costs
from mercatura.wallet.group_recovery import GroupWalletRecovery
from mercatura.wallet.backup import create_backup,restore_backup


def main():
    native=NativeLibrary(os.environ['SDK7_NATIVE_LIBRARY'])
    # Explicit matching synthetic activation profile, never a production change.
    network=replace(network_parameters('regtest'),mercaweave_height=0)
    limits=FeeLimits(Amount(1000),FeeRate(1,100))
    with TemporaryDirectory(prefix='mercatura-group-example-') as temporary:
        root=Path(temporary)
        with EncryptedWallet.create(root/'offline.sqlite',network,b'disposable-offline-password',native=native,kind=WalletKind.OFFLINE_SIGNER) as wallet:
            wallet.unlock(b'disposable-offline-password');groups=GroupManager(wallet.database,wallet=wallet)
            group=groups.create('example-receiving',authorize=True);addresses=GroupAddressManager(groups)
            owned=tuple(addresses.allocate('example-address-'+str(index),group,authorize=True) for index in range(2))
            previous=decode_transaction(bytes.fromhex(ordered_unsigned(network,(TransactionInput(OutPoint('11'*32,0)),),tuple(TransactionOutput(Address.parse(item.address,network),Amount(10000)) for item in owned),locktime=7)))
            inputs=tuple(TransactionInput(OutPoint(previous.txid.value,index)) for index in range(2))
            spent=tuple(SpentOutput(item.outpoint,previous.outputs[index].amount,previous.outputs[index].script) for index,item in enumerate(inputs))
            members=tuple(GroupMember(index,group.record.public_key,address.nonce) for index,address in enumerate(owned))
            recipients=tuple(TransactionOutput(Address.parse(owned[0].address,network),Amount(9997)) for _ in range(2))
            prepared=construct_grouped(native,network,inputs,recipients,spent_outputs=spent,members=members,candidate_height=1)
            psbt=prepare_group_psbt(bytes.fromhex(prepared.transaction.raw),tuple(bytes.fromhex(previous.raw) for _ in inputs),members=members)
            controller=GroupWalletPSBT(groups,candidate_height=1);ticket=controller.approve('example-offline-payment',psbt,recipients,limits=limits,authorize=True)
            signed=controller.sign(ticket,authorize=True);raw=signed.finalize(native,network,limits=limits,candidate_height=1)
            final=decode_transaction(raw)
            assert verify_grouped(native,prepared,raw)
            assert len(final.outputs)==2 and all(item.amount.units==9997 for item in final.outputs)
            quote=compare_group_costs(prepared,FeeRate(1,1000),observed_raw=raw)
            create_backup(wallet,root/'full.mcab',b'disposable-backup-password',authorize=True)
        # Original custody is closed. This restored copy cannot certify freshness.
        restored=restore_backup(root/'full.mcab',root/'restored',b'disposable-backup-password',network,native=native,authorize=True)
        with EncryptedWallet(WalletDatabase(restored/'wallet.sqlite'),native) as wallet:
            wallet.unlock(b'disposable-backup-password');groups=GroupManager(wallet.database,wallet=wallet)
            progress=GroupWalletRecovery(groups).step()
            assert progress.phase=='GROUP_RECONCILIATION_REQUIRED' and not progress.complete
        print(json.dumps(dict(network='regtest',offline=True,synthetic_previous_transaction=True,broadcast=False,repeated_outputs=2,fee_units=6,serialized_bytes=quote.grouped.metrics.serialized,groups=quote.grouped.group_count,signatures=quote.grouped.signature_count,restored_reconciliation_required=True)))


if __name__=='__main__':main()
