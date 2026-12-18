// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <sys/types.h>
#include <cerrno>
#include <array>
#include <algorithm>
#include <cassert>
#include <cstring>
static int mode=0,calls=0;
extern "C" ssize_t __real_getrandom(void*,size_t,unsigned int);
extern "C" ssize_t __wrap_getrandom(void* p,size_t n,unsigned int flags) {
    ++calls;
    if(mode==1 && calls==1){errno=EINTR;return -1;}
    if(mode==2){if(calls==1){std::memset(p,0x42,std::min<size_t>(n,5));return std::min<size_t>(n,5);}errno=EIO;return -1;}
    if(mode==3)return 0;
    if(mode==4)return __real_getrandom(p,std::min<size_t>(3,n),flags);
    return __real_getrandom(p,n,flags);
}
int main(){
    std::array<uint8_t,64> bytes{};
    for(int selected:{0,1,4}){mode=selected;calls=0;assert(mca_random_bytes(bytes.data(),bytes.size())==0);assert(calls>0);}
    for(int selected:{2,3}){mode=selected;calls=0;bytes.fill(0x42);assert(mca_random_bytes(bytes.data(),bytes.size())==7002);assert(std::all_of(bytes.begin(),bytes.end(),[](auto b){return b==0;}));
        calls=0;mca_master_seed_t* seed=nullptr;assert(mca_master_seed_generate(0,&seed)==7002);assert(!seed);}
    mode=0;calls=0;assert(mca_random_bytes(nullptr,0)==0);assert(calls==0);assert(mca_random_bytes(nullptr,1)==4001);
    mca_master_seed_t* seed=nullptr;assert(mca_master_seed_generate(0,&seed)==0);mca_master_seed_destroy(seed);
}
