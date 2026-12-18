#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Real native offline signature over a synthetic, non-spendable previous transaction.

No node, broadcast, real funds or private diagnostics. See docs/wallet/OFFLINE_PSBT.md.
"""
import json,os
from pathlib import Path
from tempfile import TemporaryDirectory
from mercatura.crypto import NativeLibrary
from mercatura.network import network_parameters
from mercatura.amounts import Amount,FeeRate,FeeLimits
from mercatura.addresses import Address
from mercatura.blockchain.utxo import OutPoint
from mercatura.transactions.models import TransactionInput,TransactionOutput
from mercatura.transactions.ordered import ordered_unsigned
from mercatura.transactions.wire import decode_transaction
from mercatura.transactions.independent import construct_standard
from mercatura.wallet.independent import WalletKind
from mercatura.wallet.encryption import EncryptedWallet
from mercatura.wallet.addresses import AddressManager
from mercatura.wallet.psbt import prepare_psbt,WalletPSBT


def main():
    native=NativeLibrary(os.environ['SDK6_NATIVE_LIBRARY']);network=network_parameters('regtest')
    with TemporaryDirectory(prefix='mercatura-offline-example-') as temporary:
        with EncryptedWallet.create(Path(temporary)/'offline.sqlite',network,b'disposable-offline-password',native=native,kind=WalletKind.OFFLINE_SIGNER) as wallet:
            wallet.unlock(b'disposable-offline-password');owned=AddressManager(wallet.database,wallet=wallet).allocate('offline-owned');address=Address.parse(owned.address,network)
            previous=decode_transaction(bytes.fromhex(ordered_unsigned(network,(TransactionInput(OutPoint('11'*32,0)),),(TransactionOutput(address,Amount(10000)),),locktime=7)))
            recipients=(TransactionOutput(address,Amount(4990)),TransactionOutput(address,Amount(4990)))
            unsigned=construct_standard(network,(TransactionInput(OutPoint(previous.txid.value,0)),),recipients)
            psbt=prepare_psbt(bytes.fromhex(unsigned.transaction.raw),(bytes.fromhex(previous.raw),));limits=FeeLimits(Amount(1000),FeeRate(1,100))
            engine=WalletPSBT(wallet.database,wallet=wallet);ticket=engine.approve('offline-demo',psbt,recipients,limits=limits,authorize=True);signed=engine.sign(ticket,authorize=True)
            final=decode_transaction(signed.finalize(native,network,limits=limits))
            assert len(final.outputs)==2 and all(item.amount.units==4990 for item in final.outputs)
            print(json.dumps(dict(network='regtest',offline=True,repeated_outputs=2,fee_units=20,serialized_bytes=len(bytes.fromhex(final.raw)),broadcast=False,synthetic_previous_output=True)))

if __name__=='__main__':main()
