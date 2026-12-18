// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include <array>
#include <thread>
#include <vector>
#include <atomic>
#include <cerrno>
#include <sys/mman.h>
static bool fail_map=false,fail_lock=false,observe=false,bad_wipe=false;
static unsigned wiped=0;
extern "C" void* __real_mmap(void*,size_t,int,int,int,off_t);
extern "C" int __real_mlock(const void*,size_t);
extern "C" int __real_munmap(void*,size_t);
extern "C" void* __wrap_mmap(void* p,size_t n,int prot,int flags,int fd,off_t offset) {
    if(fail_map){errno=ENOMEM;return MAP_FAILED;}
    return __real_mmap(p,n,prot,flags,fd,offset);
}
extern "C" int __wrap_mlock(const void* p,size_t n) {
    if(fail_lock){errno=EAGAIN;return -1;}return __real_mlock(p,n);
}
extern "C" int __wrap_munmap(void* p,size_t n) {
    if(observe && (n==32 || n==4032)){
        ++wiped;for(size_t i=0;i<n;++i)if(static_cast<uint8_t*>(p)[i]!=0)bad_wipe=true;
    }
    return __real_munmap(p,n);
}
#define CHECK(x) do { if(!(x)) return __LINE__; } while(0)
int main() {
    std::array<uint8_t,32> seed{},out{};seed.fill(0x42);out.fill(0xa5);
    mca_master_seed_t* handle=nullptr;
    CHECK(mca_master_seed_import(seed.data(),31,0,&handle)==4001 && handle==nullptr);
    CHECK(mca_master_seed_import(nullptr,32,0,&handle)==4001);
    CHECK(mca_master_seed_import(seed.data(),32,2,&handle)==4001);
    fail_map=true;CHECK(mca_master_seed_import(seed.data(),32,0,&handle)==9007 && !handle);fail_map=false;
    observe=true;fail_lock=true;
    CHECK(mca_master_seed_import(seed.data(),32,MCA_REQUIRE_LOCK,&handle)==9008 && !handle);
    CHECK(mca_master_seed_import(seed.data(),32,0,&handle)==0 && handle);
    uint32_t flags=99;CHECK(mca_master_seed_memory_status(handle,&flags)==0 && flags==0);
    CHECK(mca_master_seed_export(handle,out.data(),out.size(),0)==4001 && out[0]==0xa5);
    CHECK(mca_master_seed_export(handle,out.data(),31,1)==4001 && out[0]==0xa5);
    CHECK(mca_master_seed_export(handle,out.data(),out.size(),1)==0 && out==seed);
    CHECK(mca_public_key_export(reinterpret_cast<mca_public_key_t*>(handle),out.data(),out.size())==4001);
    CHECK(mca_master_seed_import(seed.data(),32,0,&handle)==4001);
    std::atomic<bool> correct{true};std::vector<std::thread> threads;
    for(int i=0;i<8;++i)threads.emplace_back([&]{for(int j=0;j<100;++j){std::array<uint8_t,32> local{};
        if(mca_master_seed_export(handle,local.data(),local.size(),1)!=0 || local!=seed)correct=false;}});
    for(auto& thread:threads)thread.join();CHECK(correct.load());
    mca_master_seed_destroy(handle);handle=nullptr;fail_lock=false;
    CHECK(mca_master_seed_import(seed.data(),32,0,&handle)==0);
    CHECK(mca_master_seed_memory_status(handle,&flags)==0 && (flags&~MCA_MEMORY_LOCKED)==0);
    mca_master_seed_destroy(handle);
    auto* secret=new mca_secret_key(0);std::memset(secret->bytes.data(),0x42,4032);mca_secret_key_destroy(secret);
    CHECK(!bad_wipe && wiped>=4);
    mca_master_seed_destroy(nullptr);mca_public_key_destroy(nullptr);mca_secret_key_destroy(nullptr);
    std::array<uint8_t,1952> public_data{};mca_public_key_t* pub=nullptr;
    CHECK(mca_public_key_import(public_data.data(),public_data.size(),&pub)==0);
    CHECK(mca_public_key_export(pub,public_data.data(),public_data.size())==0);mca_public_key_destroy(pub);
    memory_cleanse(seed.data(),seed.size());memory_cleanse(out.data(),out.size());
    return 0;
}
