// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <array>
#include <cassert>
#include <cstdint>
#include <limits>
#include <thread>
#include <vector>
int main(){
    std::array<uint8_t,32> seed{},genesis{};mca_master_seed_t* master=nullptr;
    for(int i=0;i<2000;++i){assert(mca_master_seed_import(seed.data(),32,0,&master)==0);mca_master_seed_destroy(master);master=nullptr;}
    assert(mca_master_seed_import(seed.data(),32,0,&master)==0);
    std::array<uint8_t,64> out{};out.fill(0x42);
    auto invalid=reinterpret_cast<const uint8_t*>(std::numeric_limits<uintptr_t>::max()-16);
    assert(mca_sha256(invalid,32,out.data(),32)==4001);
    assert(mca_sha3_384(nullptr,1,out.data(),48)==4001);
    assert(mca_hmac_sha3_384(nullptr,1,nullptr,0,out.data(),48)==4001);
    assert(mca_tagged_sha256(nullptr,1,nullptr,0,out.data(),32)==4001);
    assert(mca_hkdf_sha3_384(nullptr,0,nullptr,0,nullptr,1,out.data(),32,32)==4001);
    assert(mca_pqh384(nullptr,1,nullptr,0,out.data(),48)==4001);
    assert(mca_mercaweave_address_nonce(master,genesis.data(),32,0,3,0,0,out.data(),32)==4001);
    for(auto b:out)assert(b==0x42);
    size_t written=0;assert(mca_get_domain(0,out.data(),64,&written)==4001);assert(written==0);
    assert(mca_get_domain(1,out.data(),64,nullptr)==4001);
    mca_secret_key_t* sk=nullptr;mca_public_key_t* pk=nullptr;
    assert(mca_mldsa65_keypair_from_seed(seed.data(),32,0,&sk,&pk)==0);
    assert(mca_mldsa65_sign(sk,nullptr,1,nullptr,0,out.data(),64)==4001);
    std::array<uint8_t,3309> signature{};assert(mca_mldsa65_sign(sk,seed.data(),32,nullptr,0,signature.data(),signature.size())==0);
    for(size_t i=0;i<256;++i){auto corrupted=signature;corrupted[(i*13)%signature.size()]^=static_cast<uint8_t>(1u<<(i%8));
        assert(mca_mldsa65_verify(pk,seed.data(),32,nullptr,0,corrupted.data(),corrupted.size())==7007);}
    std::vector<std::thread> workers;
    for(int t=0;t<8;++t)workers.emplace_back([&]{for(int i=0;i<16;++i){std::array<uint8_t,3309> sig{};
        assert(mca_mldsa65_sign(sk,seed.data(),32,nullptr,0,sig.data(),sig.size())==0);
        assert(mca_mldsa65_verify(pk,seed.data(),32,nullptr,0,sig.data(),sig.size())==0);}});
    for(auto& worker:workers)worker.join();
    mca_master_seed_destroy(master);mca_secret_key_destroy(sk);mca_public_key_destroy(pk);
}
