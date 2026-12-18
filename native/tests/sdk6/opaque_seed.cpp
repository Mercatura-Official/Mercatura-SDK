// SPDX-License-Identifier: MIT
#include <mercatura/mercatura.h>
#include <array>
#include <cassert>
#include <type_traits>
static_assert(std::is_same_v<decltype(&mca_master_seed_keypair),uint32_t(*)(const mca_master_seed_t*,uint32_t,mca_secret_key_t**,mca_public_key_t**) noexcept>);
int main(){
    std::array<uint8_t,32> material{};mca_master_seed_t* seed=nullptr;
    mca_secret_key_t *a=nullptr,*b=nullptr;mca_public_key_t *p=nullptr,*q=nullptr;
    assert(mca_master_seed_import(material.data(),32,0,&seed)==0);
    assert(mca_master_seed_keypair(seed,2,&a,&p)==4001);assert(!a&&!p);
    assert(mca_master_seed_keypair(nullptr,0,&a,&p)==4001);assert(!a&&!p);
    assert(mca_master_seed_keypair(seed,0,&a,&p)==0);
    assert(mca_mldsa65_keypair_from_seed(material.data(),32,0,&b,&q)==0);
    std::array<uint8_t,1952> first{},second{};
    assert(mca_public_key_export(p,first.data(),first.size())==0);
    assert(mca_public_key_export(q,second.data(),second.size())==0);assert(first==second);
    mca_master_seed_destroy(seed);
    std::array<uint8_t,3309> sig{};
    assert(mca_mldsa65_sign(a,nullptr,0,nullptr,0,sig.data(),sig.size())==0);
    assert(mca_mldsa65_verify(q,nullptr,0,nullptr,0,sig.data(),sig.size())==0);
    mca_secret_key_destroy(a);mca_secret_key_destroy(b);mca_public_key_destroy(p);mca_public_key_destroy(q);
}
