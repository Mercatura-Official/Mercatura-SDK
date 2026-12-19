// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include "boundary.hpp"
extern "C" {
uint32_t mca_get_abi_version(void) noexcept { return MCA_ABI_VERSION; }
const char* mca_get_library_version(void) noexcept { return "1.0.0-dev"; }
uint64_t mca_get_capabilities(void) noexcept { return MCA_CAP_SECURE_MEMORY|MCA_CAP_OS_RANDOM|MCA_CAP_MLDSA65|MCA_CAP_HASH_KDF|MCA_CAP_DOMAINS|MCA_CAP_OPAQUE_SEED_KEYPAIR|MCA_CAP_PORTABLE_RECOVERY|MCA_CAP_MERCAWEAVE_RECORD_MAC
#if defined(MCA_WALLET_CRYPTO_ENABLED)
|MCA_CAP_WALLET_ENCRYPTION|MCA_CAP_BACKUP_CHUNKS
#endif
; }
}
