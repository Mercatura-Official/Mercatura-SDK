// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#ifndef MCA_WALLET_CRYPTO_HPP
#define MCA_WALLET_CRYPTO_HPP
#include "memory.hpp"
inline constexpr uint64_t MCA_WALLET_KEY_MAGIC=UINT64_C(0x4d434157414c4b59);
struct mca_wallet_key {
    uint64_t magic=MCA_WALLET_KEY_MAGIC;
    mercatura::sdk::SecureBytes bytes;
    explicit mca_wallet_key(uint32_t flags):bytes(32,flags) {}
    ~mca_wallet_key() noexcept {magic=0;}
};
#endif
