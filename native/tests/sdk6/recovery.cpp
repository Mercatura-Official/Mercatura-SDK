// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <array>
#include <cassert>
#include <cstring>
#include <vector>
#include <thread>
int main(){
    std::array<uint8_t,32> seed{},genesis{};for(size_t i=0;i<32;++i)seed[i]=static_cast<uint8_t>(i);
    mca_master_seed_t* master=nullptr;assert(mca_master_seed_import(seed.data(),32,0,&master)==0);
    std::array<uint8_t,12> metadata{2,0,0,0,21,0,0,0,34,0,0,0},decoded{};std::array<uint8_t,160> record{};record.fill(0x55);
    assert(mca_portable_export(master,1,genesis.data(),32,metadata.data(),12,record.data(),144,0)==4001 && record[0]==0x55);
    for(uint32_t format:{1u,2u}){
        size_t length=format==1?144:160;
        assert(mca_portable_export(master,format,genesis.data(),32,metadata.data(),format==1?12:0,record.data(),length,1)==0);
        mca_master_seed_t* restored=nullptr;
        assert(mca_portable_import(format,genesis.data(),32,record.data(),length,0,&restored,decoded.data(),12)==0);
        std::array<uint8_t,32> actual{};assert(mca_master_seed_export(restored,actual.data(),32,1)==0 && actual==seed);mca_master_seed_destroy(restored);restored=nullptr;
        for(size_t i=0;i<length;++i){record[i]^=1;decoded.fill(0x55);assert(mca_portable_import(format,genesis.data(),32,record.data(),length,0,&restored,decoded.data(),12)!=0 && restored==nullptr && decoded[0]==0x55);record[i]^=1;}
        assert(mca_portable_import(format,genesis.data(),32,record.data(),length-1,0,&restored,decoded.data(),12)!=0 && !restored);
        genesis[0]=1;assert(mca_portable_import(format,genesis.data(),32,record.data(),length,0,&restored,decoded.data(),12)==6010 && !restored);genesis[0]=0;
    }
    mca_master_seed_destroy(master);
    if(mca_get_capabilities()&MCA_CAP_BACKUP_CHUNKS){
        mca_wallet_key_t* key=nullptr;assert(mca_wallet_key_generate(0,&key)==0);std::array<uint8_t,112> ctx{};std::memcpy(ctx.data(),"SDK6BAK1",8);
        for(size_t size:{size_t(0),size_t(1),size_t(65536),size_t(1048576)}){
            std::vector<uint8_t> plain(size,0x42),cipher(size+56),out(size?size:1,0x55);
            assert(mca_wallet_key_seal_chunk(key,ctx.data(),112,plain.data(),size,cipher.data(),cipher.size())==0);
            assert(mca_wallet_key_open_chunk(key,ctx.data(),112,cipher.data(),cipher.size(),out.data(),size)==0);
            assert(std::equal(plain.begin(),plain.end(),out.begin()));
            cipher.back()^=1;std::fill(out.begin(),out.end(),0x55);assert(mca_wallet_key_open_chunk(key,ctx.data(),112,cipher.data(),cipher.size(),out.data(),size)==6009 && out[0]==0x55);
        }
        std::array<uint8_t,56> empty{};assert(mca_wallet_key_seal_chunk(key,ctx.data(),112,nullptr,1048577,empty.data(),56)==4001);
        std::vector<std::thread> threads;for(int i=0;i<4;++i)threads.emplace_back([&]{std::array<uint8_t,56> local{};assert(mca_wallet_key_seal_chunk(key,ctx.data(),112,nullptr,0,local.data(),56)==0);});for(auto& t:threads)t.join();mca_wallet_key_destroy(key);
    }
}
