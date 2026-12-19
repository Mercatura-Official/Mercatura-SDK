// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <array>
#include <cassert>
#include <cstring>
#include <vector>
int main()
{
    std::array<uint8_t,32> seed{},network{};
    mca_master_seed_t* master=nullptr;
    assert(mca_master_seed_import(seed.data(),32,0,&master)==0);
    std::vector<uint8_t> metadata(41);metadata[0]=metadata[4]=1;
    std::array<uint8_t,48> output{},saved{};saved.fill(0xa5);output=saved;
    assert(mca_mercaweave_records_mac(master,network.data(),32,metadata.data(),metadata.size(),output.data(),48)==0);
    assert(output!=saved);output=saved;
    auto reject=[&](const uint8_t* p,size_t n,size_t capacity=48){
        assert(mca_mercaweave_records_mac(master,network.data(),32,p,n,output.data(),capacity)!=0);
        assert(output==saved);
    };
    reject(nullptr,41);reject(metadata.data(),40);reject(metadata.data(),8179756);
    reject(metadata.data(),41,47);
    metadata[0]=2;reject(metadata.data(),41);metadata[0]=1;
    metadata[4]=0;reject(metadata.data(),41);metadata[4]=1;
    metadata[8]=1;reject(metadata.data(),41);metadata[8]=0;
    metadata[40]=1;reject(metadata.data(),41);
    metadata.resize(43);metadata[40]=253;reject(metadata.data(),43); // noncanonical zero
    metadata[41]=1;metadata[42]=16;reject(metadata.data(),43); // 4097
    metadata[40]=254;reject(metadata.data(),43);
    metadata[40]=255;reject(metadata.data(),43);
    metadata.assign(96,0);metadata[0]=metadata[4]=1;
    assert(mca_mercaweave_records_mac(master,network.data(),32,metadata.data(),41,metadata.data(),48)!=0);
    assert(mca_mercaweave_records_mac(nullptr,network.data(),32,metadata.data(),41,output.data(),48)!=0);
    mca_master_seed_destroy(master);
}
