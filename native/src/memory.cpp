// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#if defined(_WIN32)
#include <windows.h>
#else
#include <sys/mman.h>
#endif
namespace mercatura::sdk {
SecureBytes::SecureBytes(size_t size,uint32_t flags):size_(size),required_((flags&MCA_REQUIRE_LOCK)!=0) {
    require(size>0 && (flags&~MCA_REQUIRE_LOCK)==0);
#if defined(_WIN32)
    value_=static_cast<uint8_t*>(VirtualAlloc(nullptr,size,MEM_COMMIT|MEM_RESERVE,PAGE_READWRITE));
    require(value_!=nullptr,9007);
    locked_=VirtualLock(value_,size)!=0;
#else
    void* block=mmap(nullptr,size,PROT_READ|PROT_WRITE,MAP_PRIVATE|MAP_ANONYMOUS,-1,0);
    require(block!=MAP_FAILED,9007);value_=static_cast<uint8_t*>(block);
    locked_=mlock(value_,size)==0;
#if defined(MADV_DONTDUMP)
    (void)madvise(value_,size,MADV_DONTDUMP);
#endif
#endif
    if(required_ && !locked_) {
        memory_cleanse(value_,size_);
#if defined(_WIN32)
        VirtualFree(value_,0,MEM_RELEASE);
#else
        munmap(value_,size_);
#endif
        value_=nullptr;throw Failure{9008};
    }
}
SecureBytes::~SecureBytes() noexcept {
    if(!value_)return;
    memory_cleanse(value_,size_);
#if defined(_WIN32)
    if(locked_)VirtualUnlock(value_,size_);
    VirtualFree(value_,0,MEM_RELEASE);
#else
    if(locked_)munlock(value_,size_);
    munmap(value_,size_);
#endif
}
}
