// SPDX-License-Identifier: MIT
// Code generated from SDK7_CURRENT_ABI.json; DO NOT EDIT.
package native

type operation uint8

const (
	op_mca_get_abi_version           operation = 1
	op_mca_get_library_version       operation = 2
	op_mca_get_capabilities          operation = 3
	op_mca_random_bytes              operation = 4
	op_mca_master_seed_generate      operation = 5
	op_mca_master_seed_import        operation = 6
	op_mca_master_seed_export        operation = 7
	op_mca_master_seed_memory_status operation = 8
	op_mca_master_seed_destroy       operation = 9
	op_mca_public_key_import         operation = 10
	op_mca_public_key_export         operation = 11
	op_mca_public_key_destroy        operation = 12
	op_mca_secret_key_public_key     operation = 13
	op_mca_secret_key_export         operation = 14
	op_mca_secret_key_memory_status  operation = 15
	op_mca_secret_key_destroy        operation = 16
	op_mca_mldsa65_keypair_generate  operation = 17
	op_mca_mldsa65_keypair_from_seed operation = 18
	op_mca_mldsa65_sign              operation = 19
	op_mca_mldsa65_verify            operation = 20
	op_mca_sha256                    operation = 21
	op_mca_sha3_384                  operation = 22
	op_mca_double_sha256             operation = 23
	op_mca_tagged_sha256             operation = 24
	op_mca_hmac_sha3_384             operation = 25
	op_mca_hkdf_sha3_384             operation = 26
	op_mca_standard_keypair_derive   operation = 27
	op_mca_mercaweave_keypair_derive operation = 28
	op_mca_mercaweave_address_nonce  operation = 29
	op_mca_standard_key_commitment   operation = 30
	op_mca_mercaweave_key_commitment operation = 31
	op_mca_get_domain                operation = 32
	op_mca_validate_protocol_context operation = 33
	op_mca_pqh384                    operation = 34
	op_mca_master_seed_keypair       operation = 35
	op_mca_wallet_crypto_profile     operation = 36
	op_mca_wallet_key_generate       operation = 37
	op_mca_wallet_key_memory_status  operation = 38
	op_mca_wallet_key_destroy        operation = 39
	op_mca_wallet_key_wrap           operation = 40
	op_mca_wallet_key_unwrap         operation = 41
	op_mca_wallet_key_seal_seed      operation = 42
	op_mca_wallet_key_open_seed      operation = 43
	op_mca_portable_export           operation = 44
	op_mca_portable_import           operation = 45
	op_mca_wallet_key_seal_chunk     operation = 46
	op_mca_wallet_key_open_chunk     operation = 47
	op_mca_mercaweave_records_mac    operation = 48
)

var operationInputKinds = map[operation][]kind{
	op_mca_master_seed_export:        {seedKind},
	op_mca_master_seed_memory_status: {seedKind},
	op_mca_public_key_export:         {publicKind},
	op_mca_secret_key_public_key:     {secretKind},
	op_mca_secret_key_export:         {secretKind},
	op_mca_secret_key_memory_status:  {secretKind},
	op_mca_mldsa65_sign:              {secretKind},
	op_mca_mldsa65_verify:            {publicKind},
	op_mca_standard_keypair_derive:   {seedKind},
	op_mca_mercaweave_keypair_derive: {seedKind},
	op_mca_mercaweave_address_nonce:  {seedKind},
	op_mca_standard_key_commitment:   {publicKind},
	op_mca_mercaweave_key_commitment: {publicKind},
	op_mca_master_seed_keypair:       {seedKind},
	op_mca_wallet_key_memory_status:  {walletKind},
	op_mca_wallet_key_wrap:           {walletKind},
	op_mca_wallet_key_seal_seed:      {walletKind, seedKind},
	op_mca_wallet_key_open_seed:      {walletKind},
	op_mca_portable_export:           {seedKind},
	op_mca_wallet_key_seal_chunk:     {walletKind},
	op_mca_wallet_key_open_chunk:     {walletKind},
	op_mca_mercaweave_records_mac:    {seedKind},
}
var operationOutputKinds = map[operation][]kind{
	op_mca_master_seed_generate:      {seedKind},
	op_mca_master_seed_import:        {seedKind},
	op_mca_public_key_import:         {publicKind},
	op_mca_secret_key_public_key:     {publicKind},
	op_mca_mldsa65_keypair_generate:  {secretKind, publicKind},
	op_mca_mldsa65_keypair_from_seed: {secretKind, publicKind},
	op_mca_standard_keypair_derive:   {secretKind, publicKind},
	op_mca_mercaweave_keypair_derive: {secretKind, publicKind},
	op_mca_master_seed_keypair:       {secretKind, publicKind},
	op_mca_wallet_key_generate:       {walletKind},
	op_mca_wallet_key_unwrap:         {walletKind},
	op_mca_wallet_key_open_seed:      {seedKind},
	op_mca_portable_import:           {seedKind},
}
