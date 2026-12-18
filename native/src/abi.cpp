// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include "boundary.hpp"
extern "C" {
uint32_t mca_get_abi_version(void) noexcept { return MCA_ABI_VERSION; }
const char* mca_get_library_version(void) noexcept { return "1.0.0-dev"; }
uint64_t mca_get_capabilities(void) noexcept { return 0; }
uint32_t mca_random_bytes(uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_master_seed_generate(uint32_t, mca_master_seed_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_master_seed_import(const uint8_t*, size_t, uint32_t, mca_master_seed_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_master_seed_export(const mca_master_seed_t*, uint8_t*, size_t, uint32_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_master_seed_memory_status(const mca_master_seed_t*, uint32_t*) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
void mca_master_seed_destroy(mca_master_seed_t*) noexcept {  }
uint32_t mca_public_key_import(const uint8_t*, size_t, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_public_key_export(const mca_public_key_t*, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
void mca_public_key_destroy(mca_public_key_t*) noexcept {  }
uint32_t mca_secret_key_public_key(const mca_secret_key_t*, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_secret_key_export(const mca_secret_key_t*, uint8_t*, size_t, uint32_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_secret_key_memory_status(const mca_secret_key_t*, uint32_t*) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
void mca_secret_key_destroy(mca_secret_key_t*) noexcept {  }
uint32_t mca_mldsa65_keypair_generate(uint32_t, mca_secret_key_t**, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mldsa65_keypair_from_seed(const uint8_t*, size_t, uint32_t, mca_secret_key_t**, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mldsa65_sign(const mca_secret_key_t*, const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mldsa65_verify(const mca_public_key_t*, const uint8_t*, size_t, const uint8_t*, size_t, const uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_sha256(const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_sha3_384(const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_double_sha256(const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_tagged_sha256(const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_hmac_sha3_384(const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_hkdf_sha3_384(const uint8_t*, size_t, const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_standard_keypair_derive(const mca_master_seed_t*, const uint8_t*, size_t, uint32_t, uint32_t, uint32_t, uint32_t, mca_secret_key_t**, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mercaweave_keypair_derive(const mca_master_seed_t*, const uint8_t*, size_t, uint32_t, uint32_t, uint32_t, uint32_t, mca_secret_key_t**, mca_public_key_t**) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mercaweave_address_nonce(const mca_master_seed_t*, const uint8_t*, size_t, uint32_t, uint32_t, uint32_t, uint32_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_standard_key_commitment(const mca_public_key_t*, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_mercaweave_key_commitment(const mca_public_key_t*, const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_get_domain(uint32_t, uint8_t*, size_t, size_t*) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_validate_protocol_context(uint32_t, const uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
uint32_t mca_pqh384(const uint8_t*, size_t, const uint8_t*, size_t, uint8_t*, size_t) noexcept { return mercatura::sdk::boundary([]()->uint32_t { return MCA_CAPABILITY_UNAVAILABLE; }); }
}
