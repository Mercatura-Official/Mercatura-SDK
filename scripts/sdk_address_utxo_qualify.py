#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Address/UTXO qualification using only a dedicated temporary regtest fixture."""
from sdk_core_model_qualify import isolated_core
from mercatura.addresses import Address,AddressClient,AddressKind
from mercatura.blockchain.utxo import UTXOClient,UTXOState,OutPoint
from mercatura.errors import MercaturaError


def main():
    with isolated_core(maximum_retries=2) as (rpc,cli):
        params=rpc.endpoint.network;validator=AddressClient(rpc)
        for version in (2,3):
            for program in (bytes(32),bytes(range(32)),bytes([255])*32):
                address=Address(params,version,program)
                result=validator.validate(address)
                assert result.core_valid and result.owned is None and result.spendable is None
                assert rpc.call('validateaddress',[address.text.upper()])['isvalid']
        address=Address(params,2,bytes(32)).text
        invalid=address[:-1]+('q' if address[-1]!='q' else 'p')
        assert rpc.call('validateaddress',[invalid])['isvalid'] is False
        cli('createwallet','sdk311_qualification')
        receiving=cli('-rpcwallet=sdk311_qualification','getnewaddress')
        parsed=Address.parse(receiving,params)
        assert parsed.kind==AddressKind.STANDARD_PQ and validator.validate(parsed).core_valid
        blocks=cli('generatetoaddress','1',receiving)
        txid=cli('getblock',blocks[0],'1')['tx'][0]
        node=UTXOClient(rpc);wallet=UTXOClient(rpc.for_wallet('sdk311_qualification'))
        immature=node.lookup(OutPoint(txid,0))
        assert immature.state==UTXOState.UNSPENT and immature.mature is False
        assert node.lookup(OutPoint('0'*64,0)).state==UTXOState.UNKNOWN
        values=wallet.wallet_unspent(include_immature=True)
        assert len(values)==1 and not values[0].eligible
        assert UTXOClient.total(values)==immature.amount
        assert wallet.wallet_locks()==()
        assert node.utxo_set_info()['height']==1
        scan=node.scan_addresses((parsed,),authorize_scan=True)
        assert scan['success'] is True and len(scan['unspents'])==1
        assert node.scan_status() is None
        try:wallet.wallet_unspent(maximum_outputs=1,include_immature=True)
        except MercaturaError:raise AssertionError('bounded single-output retrieval failed')
        # Maturity is qualified against the candidate spend height after 99 more blocks.
        cli('generatetoaddress','99',receiving,rpc_timeout=600)
        mature=node.lookup(OutPoint(txid,0))
        assert mature.confirmations==100 and mature.mature is True
        assert wallet.wallet_unspent(eligible_only=True)==()
        observed=wallet.wallet_unspent(include_immature=True)
        assert any(v.outpoint==OutPoint(txid,0) and v.observation.mature is True and not v.wallet_eligible for v in observed)
        # Pinned Core wallet policy retains one additional confirmation.
        cli('generatetoaddress','1',receiving)
        eligible=wallet.wallet_unspent(eligible_only=True)
        assert any(v.outpoint==OutPoint(txid,0) for v in eligible)
        import json
        lock=json.dumps([{'txid':txid,'vout':0}])
        cli('-rpcwallet=sdk311_qualification','lockunspent','false',lock)
        assert OutPoint(txid,0) in wallet.wallet_locks()
        assert node.lookup(OutPoint(txid,0)).state==UTXOState.UNSPENT
        cli('-rpcwallet=sdk311_qualification','lockunspent','true',lock)
        try:wallet.wallet_unspent(maximum_outputs=1,include_immature=True)
        except MercaturaError:pass
        else:raise AssertionError('wallet enumeration silently truncated')
        print('PASS: native address parity, negative checksum, UTXOs, candidate maturity, wallet bounds and Core scanning; temporary resources cleaned')


if __name__=='__main__':main()
