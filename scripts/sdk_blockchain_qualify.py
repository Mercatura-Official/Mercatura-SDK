#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Blockchain inspection qualification on a temporary isolated Core fixture."""
from sdk_core_model_qualify import isolated_core
from mercatura.blockchain import BlockchainClient, HistoricalAvailability


def main():
    with isolated_core() as (rpc,cli):
        chain=BlockchainClient(rpc)
        genesis=chain.block_hash(0)
        assert chain.height()==0 and chain.best_block_hash()==genesis
        assert chain.header(genesis).height==0
        assert chain.block(genesis,verbosity=0)
        for verbosity in (1,2,3):assert chain.block(genesis,verbosity=verbosity).height==0
        assert chain.is_active(genesis) and chain.confirmations(genesis).confirmations==1
        assert chain.observation().height==0
        assert chain.historical_availability(0)[0]==HistoricalAvailability.BODY_EXPECTED
        assert chain.historical_availability(1)[0]==HistoricalAvailability.NOT_DOWNLOADED
        assert chain.network_info().version==10004
        assert chain.peers()==()
        assert chain.mempool()['size']==0
        assert chain.mining()['blocks']==0
        assert chain.activations()
        assert chain.emission().current_subsidy is None
        assert chain.emission().next_height==1
        assert chain.capacity(0)==4194304
        assert chain.native_activations(0)['source']=='configured_network_profile'
        assert list(chain.iter_block_hashes(0,1))==[(0,genesis)]
        cli('createwallet','sdk310_qualification')
        address=cli('-rpcwallet=sdk310_qualification','getnewaddress')
        blocks=cli('generatetoaddress','1',address)
        assert chain.emission().height==1
        assert chain.block_statistics(blocks[0],('height','subsidy'))['height']==1
        assert chain.confirmations(genesis).confirmations==2
        print('PASS: blockchain inspection scenario on pinned isolated Core; temporary resources cleaned on exit')


if __name__=='__main__':main()
