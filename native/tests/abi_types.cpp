// Reviewed ABI1.0 type assertions. MIT license. Generated once from current reviewed contract.
#include <mercatura/mercatura.h>
#include <type_traits>
static_assert(std::is_same_v<decltype(&mca_get_abi_version),uint32_t (*)() noexcept>);
static_assert(std::is_same_v<decltype(&mca_get_library_version),const char* (*)() noexcept>);
static_assert(std::is_same_v<decltype(&mca_get_capabilities),uint64_t (*)() noexcept>);
static_assert(std::is_same_v<decltype(&mca_random_bytes),uint32_t (*)(uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_master_seed_generate),uint32_t (*)(uint32_t,mca_master_seed_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_master_seed_import),uint32_t (*)(const uint8_t*,size_t,uint32_t,mca_master_seed_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_master_seed_export),uint32_t (*)(const mca_master_seed_t*,uint8_t*,size_t,uint32_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_master_seed_memory_status),uint32_t (*)(const mca_master_seed_t*,uint32_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_master_seed_destroy),void (*)(mca_master_seed_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_public_key_import),uint32_t (*)(const uint8_t*,size_t,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_public_key_export),uint32_t (*)(const mca_public_key_t*,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_public_key_destroy),void (*)(mca_public_key_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_secret_key_public_key),uint32_t (*)(const mca_secret_key_t*,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_secret_key_export),uint32_t (*)(const mca_secret_key_t*,uint8_t*,size_t,uint32_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_secret_key_memory_status),uint32_t (*)(const mca_secret_key_t*,uint32_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_secret_key_destroy),void (*)(mca_secret_key_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mldsa65_keypair_generate),uint32_t (*)(uint32_t,mca_secret_key_t**,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mldsa65_keypair_from_seed),uint32_t (*)(const uint8_t*,size_t,uint32_t,mca_secret_key_t**,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mldsa65_sign),uint32_t (*)(const mca_secret_key_t*,const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mldsa65_verify),uint32_t (*)(const mca_public_key_t*,const uint8_t*,size_t,const uint8_t*,size_t,const uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_sha256),uint32_t (*)(const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_sha3_384),uint32_t (*)(const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_double_sha256),uint32_t (*)(const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_tagged_sha256),uint32_t (*)(const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_hmac_sha3_384),uint32_t (*)(const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_hkdf_sha3_384),uint32_t (*)(const uint8_t*,size_t,const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_standard_keypair_derive),uint32_t (*)(const mca_master_seed_t*,const uint8_t*,size_t,uint32_t,uint32_t,uint32_t,uint32_t,mca_secret_key_t**,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mercaweave_keypair_derive),uint32_t (*)(const mca_master_seed_t*,const uint8_t*,size_t,uint32_t,uint32_t,uint32_t,uint32_t,mca_secret_key_t**,mca_public_key_t**) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mercaweave_address_nonce),uint32_t (*)(const mca_master_seed_t*,const uint8_t*,size_t,uint32_t,uint32_t,uint32_t,uint32_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_standard_key_commitment),uint32_t (*)(const mca_public_key_t*,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mercaweave_key_commitment),uint32_t (*)(const mca_public_key_t*,const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_get_domain),uint32_t (*)(uint32_t,uint8_t*,size_t,size_t*) noexcept>);
static_assert(std::is_same_v<decltype(&mca_validate_protocol_context),uint32_t (*)(uint32_t,const uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_pqh384),uint32_t (*)(const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
static_assert(std::is_same_v<decltype(&mca_mercaweave_records_mac),uint32_t (*)(const mca_master_seed_t*,const uint8_t*,size_t,const uint8_t*,size_t,uint8_t*,size_t) noexcept>);
int main(){return 0;}
