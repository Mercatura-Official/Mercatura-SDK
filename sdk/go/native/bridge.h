// Code generated from SDK7_CURRENT_ABI.json; DO NOT EDIT.
// SPDX-License-Identifier: MIT
#ifndef MCA_GO_BRIDGE_H
#define MCA_GO_BRIDGE_H
#include "mercatura.h"
#include <stdlib.h>
#include <string.h>
#include <dlfcn.h>
typedef struct m_go_library {void *object;
  uint32_t (*mca_get_abi_version)(void);
  const char* (*mca_get_library_version)(void);
  uint64_t (*mca_get_capabilities)(void);
  uint32_t (*mca_random_bytes)(uint8_t* output, size_t length);
  uint32_t (*mca_master_seed_generate)(uint32_t flags, mca_master_seed_t** output);
  uint32_t (*mca_master_seed_import)(const uint8_t* seed, size_t seed_length, uint32_t flags, mca_master_seed_t** output);
  uint32_t (*mca_master_seed_export)(const mca_master_seed_t* seed, uint8_t* output, size_t capacity, uint32_t consent);
  uint32_t (*mca_master_seed_memory_status)(const mca_master_seed_t* seed, uint32_t* flags);
  void (*mca_master_seed_destroy)(mca_master_seed_t* seed);
  uint32_t (*mca_public_key_import)(const uint8_t* data, size_t length, mca_public_key_t** output);
  uint32_t (*mca_public_key_export)(const mca_public_key_t* key, uint8_t* output, size_t capacity);
  void (*mca_public_key_destroy)(mca_public_key_t* key);
  uint32_t (*mca_secret_key_public_key)(const mca_secret_key_t* key, mca_public_key_t** output);
  uint32_t (*mca_secret_key_export)(const mca_secret_key_t* key, uint8_t* output, size_t capacity, uint32_t consent);
  uint32_t (*mca_secret_key_memory_status)(const mca_secret_key_t* key, uint32_t* flags);
  void (*mca_secret_key_destroy)(mca_secret_key_t* key);
  uint32_t (*mca_mldsa65_keypair_generate)(uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key);
  uint32_t (*mca_mldsa65_keypair_from_seed)(const uint8_t* seed, size_t seed_length, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key);
  uint32_t (*mca_mldsa65_sign)(const mca_secret_key_t* key, const uint8_t* message, size_t message_length, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity);
  uint32_t (*mca_mldsa65_verify)(const mca_public_key_t* key, const uint8_t* message, size_t message_length, const uint8_t* context, size_t context_length, const uint8_t* signature, size_t signature_length);
  uint32_t (*mca_sha256)(const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_sha3_384)(const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_double_sha256)(const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_tagged_sha256)(const uint8_t* tag, size_t tag_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_hmac_sha3_384)(const uint8_t* key, size_t key_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_hkdf_sha3_384)(const uint8_t* ikm, size_t ikm_length, const uint8_t* salt, size_t salt_length, const uint8_t* info, size_t info_length, uint8_t* output, size_t output_length, size_t capacity);
  uint32_t (*mca_standard_keypair_derive)(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t branch, uint32_t index, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key);
  uint32_t (*mca_mercaweave_keypair_derive)(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t purpose, uint32_t group, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key);
  uint32_t (*mca_mercaweave_address_nonce)(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, uint32_t account, uint32_t purpose, uint32_t group, uint32_t address_index, uint8_t* output, size_t capacity);
  uint32_t (*mca_standard_key_commitment)(const mca_public_key_t* key, uint8_t* output, size_t capacity);
  uint32_t (*mca_mercaweave_key_commitment)(const mca_public_key_t* key, const uint8_t* genesis, size_t genesis_length, const uint8_t* nonce, size_t nonce_length, uint8_t* output, size_t capacity);
  uint32_t (*mca_get_domain)(uint32_t domain, uint8_t* output, size_t capacity, size_t* written);
  uint32_t (*mca_validate_protocol_context)(uint32_t domain, const uint8_t* context, size_t length);
  uint32_t (*mca_pqh384)(const uint8_t* tag, size_t tag_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_master_seed_keypair)(const mca_master_seed_t* seed, uint32_t flags, mca_secret_key_t** secret, mca_public_key_t** public_key);
  uint32_t (*mca_wallet_crypto_profile)(uint32_t profile, uint32_t* memory_kib, uint32_t* passes, uint32_t* lanes);
  uint32_t (*mca_wallet_key_generate)(uint32_t flags, mca_wallet_key_t** output);
  uint32_t (*mca_wallet_key_memory_status)(const mca_wallet_key_t* key, uint32_t* flags);
  void (*mca_wallet_key_destroy)(mca_wallet_key_t* key);
  uint32_t (*mca_wallet_key_wrap)(const mca_wallet_key_t* key, const uint8_t* password, size_t password_length, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity);
  uint32_t (*mca_wallet_key_unwrap)(const uint8_t* password, size_t password_length, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t envelope_length, uint32_t flags, mca_wallet_key_t** output);
  uint32_t (*mca_wallet_key_seal_seed)(const mca_wallet_key_t* key, const mca_master_seed_t* seed, const uint8_t* context, size_t context_length, uint8_t* output, size_t capacity);
  uint32_t (*mca_wallet_key_open_seed)(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t envelope_length, uint32_t flags, mca_master_seed_t** output);
  uint32_t (*mca_portable_export)(const mca_master_seed_t* seed, uint32_t format, const uint8_t* genesis, size_t genesis_length, const uint8_t* metadata, size_t metadata_length, uint8_t* output, size_t capacity, uint32_t consent);
  uint32_t (*mca_portable_import)(uint32_t format, const uint8_t* genesis, size_t genesis_length, const uint8_t* record, size_t length, uint32_t flags, mca_master_seed_t** output, uint8_t* metadata, size_t metadata_capacity);
  uint32_t (*mca_wallet_key_seal_chunk)(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* input, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_wallet_key_open_chunk)(const mca_wallet_key_t* key, const uint8_t* context, size_t context_length, const uint8_t* envelope, size_t length, uint8_t* output, size_t capacity);
  uint32_t (*mca_mercaweave_records_mac)(const mca_master_seed_t* master, const uint8_t* genesis, size_t genesis_length, const uint8_t* metadata, size_t metadata_length, uint8_t* output, size_t capacity);
} m_go_library;
typedef union {mca_master_seed_t *seed;mca_secret_key_t *secret;mca_public_key_t *public_key;mca_wallet_key_t *wallet;} m_go_created;
typedef struct {uintptr_t handles[2];m_go_created created[2];const uint8_t *input[4];size_t length[4];uint32_t number[5],result_number[3];uint8_t *output;size_t capacity,written;uint8_t metadata[12];} m_go_request;
static uintptr_t m_go_created_id(m_go_request *r,int index,int kind){switch(kind){case 1:return(uintptr_t)r->created[index].seed;case 2:return(uintptr_t)r->created[index].secret;case 3:return(uintptr_t)r->created[index].public_key;case 4:return(uintptr_t)r->created[index].wallet;default:return 0;}}
static void m_go_clear(void *p,size_t n){if(p){volatile unsigned char *v=p;while(n--)*v++=0;}}
static void m_go_free(void *p,size_t n){if(p){m_go_clear(p,n);free(p);}}
static void *m_go_copy(const void *p,size_t n){if(!n)return NULL;void *copy=malloc(n);if(copy)memcpy(copy,p,n);return copy;}
static m_go_request *m_go_request_new(void){return calloc(1,sizeof(m_go_request));}
static void m_go_request_free(m_go_request *r){if(!r)return;for(size_t i=0;i<4;i++)m_go_free((void*)r->input[i],r->length[i]);m_go_free(r->output,r->capacity);m_go_free(r,sizeof(*r));}
static void m_go_close(m_go_library *l){if(l){if(l->object)dlclose(l->object);m_go_free(l,sizeof(*l));}}
static m_go_library *m_go_open(const char *path,uint32_t *status){m_go_library *l=calloc(1,sizeof(*l));if(!l){*status=9007;return NULL;}l->object=dlopen(path,RTLD_NOW|RTLD_LOCAL);if(!l->object){*status=7001;m_go_close(l);return NULL;}
  {void *symbol=dlsym(l->object,"mca_get_abi_version");_Static_assert(sizeof(symbol)==sizeof(l->mca_get_abi_version),"POSIX function-pointer representation required");memcpy(&l->mca_get_abi_version,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_get_library_version");_Static_assert(sizeof(symbol)==sizeof(l->mca_get_library_version),"POSIX function-pointer representation required");memcpy(&l->mca_get_library_version,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_get_capabilities");_Static_assert(sizeof(symbol)==sizeof(l->mca_get_capabilities),"POSIX function-pointer representation required");memcpy(&l->mca_get_capabilities,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_random_bytes");_Static_assert(sizeof(symbol)==sizeof(l->mca_random_bytes),"POSIX function-pointer representation required");memcpy(&l->mca_random_bytes,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_generate");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_generate),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_generate,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_import");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_import),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_import,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_export");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_export),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_export,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_memory_status");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_memory_status),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_memory_status,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_destroy");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_destroy),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_destroy,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_public_key_import");_Static_assert(sizeof(symbol)==sizeof(l->mca_public_key_import),"POSIX function-pointer representation required");memcpy(&l->mca_public_key_import,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_public_key_export");_Static_assert(sizeof(symbol)==sizeof(l->mca_public_key_export),"POSIX function-pointer representation required");memcpy(&l->mca_public_key_export,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_public_key_destroy");_Static_assert(sizeof(symbol)==sizeof(l->mca_public_key_destroy),"POSIX function-pointer representation required");memcpy(&l->mca_public_key_destroy,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_secret_key_public_key");_Static_assert(sizeof(symbol)==sizeof(l->mca_secret_key_public_key),"POSIX function-pointer representation required");memcpy(&l->mca_secret_key_public_key,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_secret_key_export");_Static_assert(sizeof(symbol)==sizeof(l->mca_secret_key_export),"POSIX function-pointer representation required");memcpy(&l->mca_secret_key_export,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_secret_key_memory_status");_Static_assert(sizeof(symbol)==sizeof(l->mca_secret_key_memory_status),"POSIX function-pointer representation required");memcpy(&l->mca_secret_key_memory_status,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_secret_key_destroy");_Static_assert(sizeof(symbol)==sizeof(l->mca_secret_key_destroy),"POSIX function-pointer representation required");memcpy(&l->mca_secret_key_destroy,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mldsa65_keypair_generate");_Static_assert(sizeof(symbol)==sizeof(l->mca_mldsa65_keypair_generate),"POSIX function-pointer representation required");memcpy(&l->mca_mldsa65_keypair_generate,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mldsa65_keypair_from_seed");_Static_assert(sizeof(symbol)==sizeof(l->mca_mldsa65_keypair_from_seed),"POSIX function-pointer representation required");memcpy(&l->mca_mldsa65_keypair_from_seed,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mldsa65_sign");_Static_assert(sizeof(symbol)==sizeof(l->mca_mldsa65_sign),"POSIX function-pointer representation required");memcpy(&l->mca_mldsa65_sign,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mldsa65_verify");_Static_assert(sizeof(symbol)==sizeof(l->mca_mldsa65_verify),"POSIX function-pointer representation required");memcpy(&l->mca_mldsa65_verify,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_sha256");_Static_assert(sizeof(symbol)==sizeof(l->mca_sha256),"POSIX function-pointer representation required");memcpy(&l->mca_sha256,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_sha3_384");_Static_assert(sizeof(symbol)==sizeof(l->mca_sha3_384),"POSIX function-pointer representation required");memcpy(&l->mca_sha3_384,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_double_sha256");_Static_assert(sizeof(symbol)==sizeof(l->mca_double_sha256),"POSIX function-pointer representation required");memcpy(&l->mca_double_sha256,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_tagged_sha256");_Static_assert(sizeof(symbol)==sizeof(l->mca_tagged_sha256),"POSIX function-pointer representation required");memcpy(&l->mca_tagged_sha256,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_hmac_sha3_384");_Static_assert(sizeof(symbol)==sizeof(l->mca_hmac_sha3_384),"POSIX function-pointer representation required");memcpy(&l->mca_hmac_sha3_384,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_hkdf_sha3_384");_Static_assert(sizeof(symbol)==sizeof(l->mca_hkdf_sha3_384),"POSIX function-pointer representation required");memcpy(&l->mca_hkdf_sha3_384,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_standard_keypair_derive");_Static_assert(sizeof(symbol)==sizeof(l->mca_standard_keypair_derive),"POSIX function-pointer representation required");memcpy(&l->mca_standard_keypair_derive,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mercaweave_keypair_derive");_Static_assert(sizeof(symbol)==sizeof(l->mca_mercaweave_keypair_derive),"POSIX function-pointer representation required");memcpy(&l->mca_mercaweave_keypair_derive,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mercaweave_address_nonce");_Static_assert(sizeof(symbol)==sizeof(l->mca_mercaweave_address_nonce),"POSIX function-pointer representation required");memcpy(&l->mca_mercaweave_address_nonce,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_standard_key_commitment");_Static_assert(sizeof(symbol)==sizeof(l->mca_standard_key_commitment),"POSIX function-pointer representation required");memcpy(&l->mca_standard_key_commitment,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mercaweave_key_commitment");_Static_assert(sizeof(symbol)==sizeof(l->mca_mercaweave_key_commitment),"POSIX function-pointer representation required");memcpy(&l->mca_mercaweave_key_commitment,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_get_domain");_Static_assert(sizeof(symbol)==sizeof(l->mca_get_domain),"POSIX function-pointer representation required");memcpy(&l->mca_get_domain,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_validate_protocol_context");_Static_assert(sizeof(symbol)==sizeof(l->mca_validate_protocol_context),"POSIX function-pointer representation required");memcpy(&l->mca_validate_protocol_context,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_pqh384");_Static_assert(sizeof(symbol)==sizeof(l->mca_pqh384),"POSIX function-pointer representation required");memcpy(&l->mca_pqh384,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_master_seed_keypair");_Static_assert(sizeof(symbol)==sizeof(l->mca_master_seed_keypair),"POSIX function-pointer representation required");memcpy(&l->mca_master_seed_keypair,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_crypto_profile");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_crypto_profile),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_crypto_profile,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_generate");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_generate),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_generate,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_memory_status");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_memory_status),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_memory_status,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_destroy");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_destroy),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_destroy,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_wrap");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_wrap),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_wrap,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_unwrap");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_unwrap),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_unwrap,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_seal_seed");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_seal_seed),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_seal_seed,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_open_seed");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_open_seed),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_open_seed,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_portable_export");_Static_assert(sizeof(symbol)==sizeof(l->mca_portable_export),"POSIX function-pointer representation required");memcpy(&l->mca_portable_export,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_portable_import");_Static_assert(sizeof(symbol)==sizeof(l->mca_portable_import),"POSIX function-pointer representation required");memcpy(&l->mca_portable_import,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_seal_chunk");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_seal_chunk),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_seal_chunk,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_wallet_key_open_chunk");_Static_assert(sizeof(symbol)==sizeof(l->mca_wallet_key_open_chunk),"POSIX function-pointer representation required");memcpy(&l->mca_wallet_key_open_chunk,&symbol,sizeof(symbol));}
  {void *symbol=dlsym(l->object,"mca_mercaweave_records_mac");_Static_assert(sizeof(symbol)==sizeof(l->mca_mercaweave_records_mac),"POSIX function-pointer representation required");memcpy(&l->mca_mercaweave_records_mac,&symbol,sizeof(symbol));}
  if(!l->mca_get_abi_version||!l->mca_get_capabilities||!l->mca_get_library_version||l->mca_get_abi_version()!=65536){*status=5007;m_go_close(l);return NULL;}
  uint64_t caps=l->mca_get_capabilities();
  if(!l->mca_get_abi_version){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_get_library_version){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_get_capabilities){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_random_bytes){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_master_seed_generate){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_master_seed_import){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_master_seed_export){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_master_seed_memory_status){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_master_seed_destroy){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_public_key_import){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_public_key_export){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_public_key_destroy){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_secret_key_public_key){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_secret_key_export){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_secret_key_memory_status){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_secret_key_destroy){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mldsa65_keypair_generate){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mldsa65_keypair_from_seed){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mldsa65_sign){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mldsa65_verify){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_sha256){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_sha3_384){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_double_sha256){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_tagged_sha256){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_hmac_sha3_384){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_hkdf_sha3_384){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_standard_keypair_derive){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mercaweave_keypair_derive){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mercaweave_address_nonce){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_standard_key_commitment){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_mercaweave_key_commitment){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_get_domain){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_validate_protocol_context){*status=5007;m_go_close(l);return NULL;}
  if(!l->mca_pqh384){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(32))==UINT64_C(32))&&!l->mca_master_seed_keypair){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_crypto_profile){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_generate){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_memory_status){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_destroy){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_wrap){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_unwrap){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_seal_seed){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(64))==UINT64_C(64))&&!l->mca_wallet_key_open_seed){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(128))==UINT64_C(128))&&!l->mca_portable_export){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(128))==UINT64_C(128))&&!l->mca_portable_import){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(256))==UINT64_C(256))&&!l->mca_wallet_key_seal_chunk){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(256))==UINT64_C(256))&&!l->mca_wallet_key_open_chunk){*status=5007;m_go_close(l);return NULL;}
  if(((caps&UINT64_C(512))==UINT64_C(512))&&!l->mca_mercaweave_records_mac){*status=5007;m_go_close(l);return NULL;}
  const char *version=l->mca_get_library_version();if(!version||!strnlen(version,129)||strnlen(version,129)>128){*status=5007;m_go_close(l);return NULL;}
  *status=0;return l;}
static uint32_t m_go_abi(m_go_library *l){return l->mca_get_abi_version();}
static uint64_t m_go_capabilities(m_go_library *l){return l->mca_get_capabilities();}
static const char *m_go_version(m_go_library *l){return l->mca_get_library_version();}
static uint32_t m_go_dispatch(m_go_library *l,int op,m_go_request *r){switch(op){
case 4:if(!l->mca_random_bytes)return 5004;return l->mca_random_bytes(r->output,r->capacity);
case 5:if(!l->mca_master_seed_generate)return 5004;return l->mca_master_seed_generate(r->number[0],&r->created[0].seed);
case 6:if(!l->mca_master_seed_import)return 5004;return l->mca_master_seed_import(r->input[0],r->length[0],r->number[0],&r->created[0].seed);
case 7:if(!l->mca_master_seed_export)return 5004;return l->mca_master_seed_export((const mca_master_seed_t*)r->handles[0],r->output,r->capacity,r->number[0]);
case 8:if(!l->mca_master_seed_memory_status)return 5004;return l->mca_master_seed_memory_status((const mca_master_seed_t*)r->handles[0],&r->result_number[0]);
case 9:if(!l->mca_master_seed_destroy)return 5004;l->mca_master_seed_destroy((mca_master_seed_t*)r->handles[0]);return 0;
case 10:if(!l->mca_public_key_import)return 5004;return l->mca_public_key_import(r->input[0],r->length[0],&r->created[0].public_key);
case 11:if(!l->mca_public_key_export)return 5004;return l->mca_public_key_export((const mca_public_key_t*)r->handles[0],r->output,r->capacity);
case 12:if(!l->mca_public_key_destroy)return 5004;l->mca_public_key_destroy((mca_public_key_t*)r->handles[0]);return 0;
case 13:if(!l->mca_secret_key_public_key)return 5004;return l->mca_secret_key_public_key((const mca_secret_key_t*)r->handles[0],&r->created[0].public_key);
case 14:if(!l->mca_secret_key_export)return 5004;return l->mca_secret_key_export((const mca_secret_key_t*)r->handles[0],r->output,r->capacity,r->number[0]);
case 15:if(!l->mca_secret_key_memory_status)return 5004;return l->mca_secret_key_memory_status((const mca_secret_key_t*)r->handles[0],&r->result_number[0]);
case 16:if(!l->mca_secret_key_destroy)return 5004;l->mca_secret_key_destroy((mca_secret_key_t*)r->handles[0]);return 0;
case 17:if(!l->mca_mldsa65_keypair_generate)return 5004;return l->mca_mldsa65_keypair_generate(r->number[0],&r->created[0].secret,&r->created[1].public_key);
case 18:if(!l->mca_mldsa65_keypair_from_seed)return 5004;return l->mca_mldsa65_keypair_from_seed(r->input[0],r->length[0],r->number[0],&r->created[0].secret,&r->created[1].public_key);
case 19:if(!l->mca_mldsa65_sign)return 5004;return l->mca_mldsa65_sign((const mca_secret_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 20:if(!l->mca_mldsa65_verify)return 5004;return l->mca_mldsa65_verify((const mca_public_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->input[2],r->length[2]);
case 21:if(!l->mca_sha256)return 5004;return l->mca_sha256(r->input[0],r->length[0],r->output,r->capacity);
case 22:if(!l->mca_sha3_384)return 5004;return l->mca_sha3_384(r->input[0],r->length[0],r->output,r->capacity);
case 23:if(!l->mca_double_sha256)return 5004;return l->mca_double_sha256(r->input[0],r->length[0],r->output,r->capacity);
case 24:if(!l->mca_tagged_sha256)return 5004;return l->mca_tagged_sha256(r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 25:if(!l->mca_hmac_sha3_384)return 5004;return l->mca_hmac_sha3_384(r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 26:if(!l->mca_hkdf_sha3_384)return 5004;return l->mca_hkdf_sha3_384(r->input[0],r->length[0],r->input[1],r->length[1],r->input[2],r->length[2],r->output,r->capacity,r->capacity);
case 27:if(!l->mca_standard_keypair_derive)return 5004;return l->mca_standard_keypair_derive((const mca_master_seed_t*)r->handles[0],r->input[0],r->length[0],r->number[0],r->number[1],r->number[2],r->number[3],&r->created[0].secret,&r->created[1].public_key);
case 28:if(!l->mca_mercaweave_keypair_derive)return 5004;return l->mca_mercaweave_keypair_derive((const mca_master_seed_t*)r->handles[0],r->input[0],r->length[0],r->number[0],r->number[1],r->number[2],r->number[3],&r->created[0].secret,&r->created[1].public_key);
case 29:if(!l->mca_mercaweave_address_nonce)return 5004;return l->mca_mercaweave_address_nonce((const mca_master_seed_t*)r->handles[0],r->input[0],r->length[0],r->number[0],r->number[1],r->number[2],r->number[3],r->output,r->capacity);
case 30:if(!l->mca_standard_key_commitment)return 5004;return l->mca_standard_key_commitment((const mca_public_key_t*)r->handles[0],r->output,r->capacity);
case 31:if(!l->mca_mercaweave_key_commitment)return 5004;return l->mca_mercaweave_key_commitment((const mca_public_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 32:if(!l->mca_get_domain)return 5004;return l->mca_get_domain(r->number[0],r->output,r->capacity,&r->written);
case 33:if(!l->mca_validate_protocol_context)return 5004;return l->mca_validate_protocol_context(r->number[0],r->input[0],r->length[0]);
case 34:if(!l->mca_pqh384)return 5004;return l->mca_pqh384(r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 35:if(!l->mca_master_seed_keypair)return 5004;return l->mca_master_seed_keypair((const mca_master_seed_t*)r->handles[0],r->number[0],&r->created[0].secret,&r->created[1].public_key);
case 36:if(!l->mca_wallet_crypto_profile)return 5004;return l->mca_wallet_crypto_profile(r->number[0],&r->result_number[0],&r->result_number[1],&r->result_number[2]);
case 37:if(!l->mca_wallet_key_generate)return 5004;return l->mca_wallet_key_generate(r->number[0],&r->created[0].wallet);
case 38:if(!l->mca_wallet_key_memory_status)return 5004;return l->mca_wallet_key_memory_status((const mca_wallet_key_t*)r->handles[0],&r->result_number[0]);
case 39:if(!l->mca_wallet_key_destroy)return 5004;l->mca_wallet_key_destroy((mca_wallet_key_t*)r->handles[0]);return 0;
case 40:if(!l->mca_wallet_key_wrap)return 5004;return l->mca_wallet_key_wrap((const mca_wallet_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 41:if(!l->mca_wallet_key_unwrap)return 5004;return l->mca_wallet_key_unwrap(r->input[0],r->length[0],r->input[1],r->length[1],r->input[2],r->length[2],r->number[0],&r->created[0].wallet);
case 42:if(!l->mca_wallet_key_seal_seed)return 5004;return l->mca_wallet_key_seal_seed((const mca_wallet_key_t*)r->handles[0],(const mca_master_seed_t*)r->handles[1],r->input[0],r->length[0],r->output,r->capacity);
case 43:if(!l->mca_wallet_key_open_seed)return 5004;return l->mca_wallet_key_open_seed((const mca_wallet_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->number[0],&r->created[0].seed);
case 44:if(!l->mca_portable_export)return 5004;return l->mca_portable_export((const mca_master_seed_t*)r->handles[0],r->number[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity,r->number[1]);
case 45:if(!l->mca_portable_import)return 5004;return l->mca_portable_import(r->number[0],r->input[0],r->length[0],r->input[1],r->length[1],r->number[1],&r->created[0].seed,r->metadata,sizeof(r->metadata));
case 46:if(!l->mca_wallet_key_seal_chunk)return 5004;return l->mca_wallet_key_seal_chunk((const mca_wallet_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 47:if(!l->mca_wallet_key_open_chunk)return 5004;return l->mca_wallet_key_open_chunk((const mca_wallet_key_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
case 48:if(!l->mca_mercaweave_records_mac)return 5004;return l->mca_mercaweave_records_mac((const mca_master_seed_t*)r->handles[0],r->input[0],r->length[0],r->input[1],r->length[1],r->output,r->capacity);
default:return 5004;}}
#endif
