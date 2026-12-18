// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include "memory.hpp"
#include "random.hpp"
#include <algorithm>
#include <cerrno>
#if defined(_WIN32)
#include <windows.h>
#include <bcrypt.h>
#elif defined(__APPLE__)
#include <Security/Security.h>
#elif defined(__linux__)
#include <sys/random.h>
#endif
namespace mercatura::sdk {
void random_fill(uint8_t* output,size_t length) {
    range(output,length);
    try {
        size_t done=0;
        while(done<length) {
            const size_t chunk=std::min<size_t>(length-done,262144);
#if defined(_WIN32)
            require(BCryptGenRandom(nullptr,output+done,static_cast<ULONG>(chunk),BCRYPT_USE_SYSTEM_PREFERRED_RNG)==0,7002);
            done+=chunk;
#elif defined(__APPLE__)
            require(SecRandomCopyBytes(kSecRandomDefault,chunk,output+done)==errSecSuccess,7002);
            done+=chunk;
#elif defined(__linux__)
            const auto result=getrandom(output+done,chunk,0);
            if(result<0 && errno==EINTR)continue;
            require(result>0 && static_cast<size_t>(result)<=chunk,7002);
            done+=static_cast<size_t>(result);
#else
            (void)chunk;require(false,7002);
#endif
        }
    } catch(...) { if(length)memory_cleanse(output,length);throw; }
}
}
extern "C" {
uint32_t mca_random_bytes(uint8_t* output,size_t length) noexcept {
    return mercatura::sdk::boundary([&]()->uint32_t {mercatura::sdk::random_fill(output,length);return 0;});
}
uint32_t mca_master_seed_generate(uint32_t flags,mca_master_seed_t** output) noexcept {
    return mercatura::sdk::boundary([&]()->uint32_t {
        mercatura::sdk::creation_slot(output);
        auto seed=std::make_unique<mca_master_seed>(flags);
        mercatura::sdk::random_fill(seed->bytes.data(),32);*output=seed.release();return 0;
    });
}
}
