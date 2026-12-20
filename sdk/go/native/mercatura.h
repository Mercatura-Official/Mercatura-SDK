/* Copyright (c) 2026 The Mercatura Core developers. MIT license. */
#ifndef MERCATURA_MERCATURA_H
#define MERCATURA_MERCATURA_H
#include <stddef.h>
#include <stdint.h>
#if defined(_WIN32) && !defined(MCA_STATIC)
# if defined(MCA_BUILDING_LIBRARY)
#  define MCA_API __declspec(dllexport)
# else
#  define MCA_API __declspec(dllimport)
# endif
#elif defined(__GNUC__)
# define MCA_API __attribute__((visibility("default")))
#else
# define MCA_API
#endif
#ifdef __cplusplus
# define MCA_NOEXCEPT noexcept
extern "C" {
#else
# define MCA_NOEXCEPT
#endif
#define MCA_ABI_MAJOR 1u
#define MCA_ABI_MINOR 0u
#define MCA_ABI_VERSION UINT32_C(65536)
#define MCA_MLDSA65_SEED_BYTES 32u
#define MCA_MLDSA65_PUBLIC_KEY_BYTES 1952u
#define MCA_MLDSA65_SECRET_KEY_BYTES 4032u
#define MCA_MLDSA65_SIGNATURE_BYTES 3309u
#define MCA_MLDSA65_RANDOM_BYTES 32u
#define MCA_MLDSA65_MAX_CONTEXT_BYTES 255u
#define MCA_HKDF_MAX_BYTES 12240u
#define MCA_REQUIRE_LOCK UINT32_C(1)
#define MCA_MEMORY_LOCKED UINT32_C(1)
#define MCA_SECRET_EXPORT_CONSENT UINT32_C(1)
#define MCA_CAP_SECURE_MEMORY UINT64_C(1)
#define MCA_CAP_OS_RANDOM UINT64_C(2)
#define MCA_CAP_MLDSA65 UINT64_C(4)
#define MCA_CAP_HASH_KDF UINT64_C(8)
#define MCA_CAP_DOMAINS UINT64_C(16)
#define MCA_CAP_OPAQUE_SEED_KEYPAIR UINT64_C(32)
#define MCA_CAP_WALLET_ENCRYPTION UINT64_C(64)
#define MCA_CAP_PORTABLE_RECOVERY UINT64_C(128)
#define MCA_CAP_BACKUP_CHUNKS UINT64_C(256)
#define MCA_CAP_MERCAWEAVE_RECORD_MAC UINT64_C(512)
#define MCA_WALLET_CONTEXT_BYTES UINT32_C(112)
#define MCA_WALLET_WRAPPED_KEY_BYTES UINT32_C(124)
#define MCA_WALLET_ENCRYPTED_SEED_BYTES UINT32_C(88)
#define MCA_DOMAIN_STANDARD_AUTH UINT32_C(4)
#define MCA_DOMAIN_MERCAWEAVE_AUTH UINT32_C(9)
#define MCA_DOMAIN_MERCAWEAVE_MONITORING UINT32_C(10)
#define MCA_SUCCESS UINT32_C(0)
#define MCA_INVALID_PARAMETER UINT32_C(4001)
#define MCA_CAPABILITY_UNAVAILABLE UINT32_C(5004)
#define MCA_INVALID_SIGNATURE UINT32_C(7007)
typedef struct mca_wallet_key mca_wallet_key_t;
typedef struct mca_master_seed mca_master_seed_t;
typedef struct mca_secret_key mca_secret_key_t;
typedef struct mca_public_key mca_public_key_t;
/* All nonzero byte ranges must be valid; zero input permits NULL. Byte output
 * ranges must not overlap inputs. Creation outputs must be distinct, valid and
 * initially NULL. Fixed output capacities must hold the complete result; no
 * partial successful output. Handle ownership stays in this library: destroy
 * through the matching function only. NULL destruction is harmless. Destroyed
 * pointers and destruction racing with use are unsupported. Immutable operations
 * can run concurrently; synchronize destruction. Status0=success,7007=invalid
 * signature only; input/internal/RNG failures remain distinct registry errors.
 * Sensitive export requires the explicit consent flag. Flags0=best-effort locking,
 * REQUIRE_LOCK fails if owned secret memory cannot be locked. This is not a
 * guarantee about every backend stack/managed copy or host compromise. Genesis
 * arguments are canonical raw32-byte Core serialization, never displayed hex.
 * Generic ML-DSA contexts follow FIPS204; protocol validation is separate. See
 * SDK5_ABI_REVIEW.md and current ABI JSON for per-operation semantics/limits. */
MCA_API uint32_t mca_get_abi_version(void) MCA_NOEXCEPT;
MCA_API const char* mca_get_library_version(void) MCA_NOEXCEPT;
MCA_API uint64_t mca_get_capabilities(void) MCA_NOEXCEPT;
MCA_API uint32_t mca_random_bytes(uint8_t* output, size_t length) MCA_NOEXCEPT;
MCA_API uint32_t mca_master_seed_generate(uint32_t flags, mca_master_seed_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_master_seed_import(const uint8_t* seed, size_t seed_length, uint32_t flags, mca_master_seed_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_master_seed_export(const mca_master_seed_t* seed, uint8_t* output, size_t capacity, uint32_t consent) MCA_NOEXCEPT;
MCA_API uint32_t mca_master_seed_memory_status(const mca_master_seed_t* seed, uint32_t* flags) MCA_NOEXCEPT;
MCA_API void mca_master_seed_destroy(mca_master_seed_t* seed) MCA_NOEXCEPT;
MCA_API uint32_t mca_public_key_import(const uint8_t* data, size_t length, mca_public_key_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_public_key_export(const mca_public_key_t* key, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API void mca_public_key_destroy(mca_public_key_t* key) MCA_NOEXCEPT;
MCA_API uint32_t mca_secret_key_public_key(const mca_secret_key_t* key, mca_public_key_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_secret_key_export(const mca_secret_key_t* key, uint8_t* output, size_t capacity, uint32_t consent) MCA_NOEXCEPT;
MCA_API uint32_t mca_secret_key_memory_status(const mca_secret_key_t* key, uint32_t* flags) MCA_NOEXCEPT;
MCA_API void mca_secret_key_destroy(mca_secret_key_t* key) MCA_NOEXCEPT;
/* Encrypted custody: context112; profile1; password1..1024 explicit bytes.
 * Immutable handle calls may run concurrently; destruction requires exclusion.
 * Outputs remain unchanged on failure. No data-key export is provided. */
MCA_API uint32_t mca_wallet_crypto_profile(uint32_t profile, uint32_t* memory_kib, uint32_t* passes, uint32_t* lanes) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_generate(uint32_t flags, mca_wallet_key_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_memory_status(const mca_wallet_key_t* key, uint32_t* flags) MCA_NOEXCEPT;
MCA_API void mca_wallet_key_destroy(mca_wallet_key_t* key) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_wrap(const mca_wallet_key_t* key, const uint8_t* password, size_t password_length, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_unwrap(const uint8_t* password, size_t password_length, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t envelope_length, uint32_t flags, mca_wallet_key_t** output) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_seal_seed(const mca_wallet_key_t* key, const mca_master_seed_t* seed, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_open_seed(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t envelope_length, uint32_t flags, mca_master_seed_t** output) MCA_NOEXCEPT;
/* Optional additive capabilities; existing ABI1.0 ownership/thread rules apply.
 * Portable format1=.pqseed144 with12LE metadata bytes(account,next receiving,next
 * change); format2=.pqkey160 with no input metadata. Import writes12metadata bytes
 * (zero for format2) and creates one native seed only after full authentication.
 * Export requires explicit consent1 and deliberately returns plaintext recovery.
 * Caller owns/cleanses exported buffers. No partial output/handle on failure.
 * Backup chunks: canonical SDK6BAK1 associated context112, max1048576 plaintext
 * bytes; seal output length=input+56, open output length=envelope-56. Each seal
 * draws a fresh OS nonce. Open authenticates in native secure memory before copy.
 * All input/output/handle-slot regions must be disjoint. */
MCA_API uint32_t mca_portable_export(const mca_master_seed_t* seed, uint32_t format, const uint8_t* genesis, size_t genesis_length, const uint8_t* metadata, size_t metadata_length, uint8_t* output, size_t capacity, uint32_t consent) MCA_NOEXCEPT;
MCA_API uint32_t mca_portable_import(uint32_t format, const uint8_t* genesis, size_t genesis_length, const uint8_t* record, size_t length, uint32_t flags, mca_master_seed_t** output, uint8_t* metadata, size_t metadata_capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_seal_chunk(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_wallet_key_open_chunk(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_master_seed_keypair(const mca_master_seed_t* seed, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key) MCA_NOEXCEPT;
MCA_API uint32_t mca_mldsa65_keypair_generate(uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key) MCA_NOEXCEPT;
MCA_API uint32_t mca_mldsa65_keypair_from_seed(const uint8_t* seed, size_t seed_length, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key) MCA_NOEXCEPT;
MCA_API uint32_t mca_mldsa65_sign(const mca_secret_key_t* key, const uint8_t* message, size_t message_length, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_mldsa65_verify(const mca_public_key_t* key, const uint8_t* message, size_t message_length, const uint8_t* context, size_t context_length, const uint8_t* signature, size_t signature_length) MCA_NOEXCEPT;
MCA_API uint32_t mca_sha256(const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_sha3_384(const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_double_sha256(const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_tagged_sha256(const uint8_t* tag, size_t tag_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_hmac_sha3_384(const uint8_t* key, size_t key_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_hkdf_sha3_384(const uint8_t* ikm, size_t ikm_length, const uint8_t* salt, size_t salt_length, const uint8_t* info, size_t info_length, uint8_t* output, size_t output_length, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_standard_keypair_derive(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t branch, uint32_t index, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key) MCA_NOEXCEPT;
MCA_API uint32_t mca_mercaweave_keypair_derive(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t purpose, uint32_t group, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key) MCA_NOEXCEPT;
MCA_API uint32_t mca_mercaweave_address_nonce(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t purpose, uint32_t group, uint32_t address_index, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_standard_key_commitment(const mca_public_key_t* key, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_mercaweave_key_commitment(const mca_public_key_t* key, const uint8_t* genesis, size_t genesis_length, const uint8_t* nonce, size_t nonce_length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
/* Optional512: HMAC-SHA3-384 using opaque master and Core's exact record domain.
 * metadata is version1/derivation1/raw genesis32/canonical CompactSize count/
 * count*1997 public record bytes; count0..4096. Genesis must match explicitly.
 * This computes a MAC, NOT deterministic ownership, freshness, monitoring or
 * complete recovery. Caller must separately validate all records/issuance.
 * Fixed output48; no output on failure; common ownership/thread rules apply. */
MCA_API uint32_t mca_mercaweave_records_mac(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, const uint8_t* metadata, size_t metadata_length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
MCA_API uint32_t mca_get_domain(uint32_t domain, uint8_t* output, size_t capacity, size_t* written) MCA_NOEXCEPT;
MCA_API uint32_t mca_validate_protocol_context(uint32_t domain, const uint8_t* context, size_t length) MCA_NOEXCEPT;
MCA_API uint32_t mca_pqh384(const uint8_t* tag, size_t tag_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity) MCA_NOEXCEPT;
#ifdef __cplusplus
}
#endif
#endif
