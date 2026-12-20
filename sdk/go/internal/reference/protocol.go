// SPDX-License-Identifier: MIT
// Code generated from specifications/PROTOCOL_CONSTANTS.json; DO NOT EDIT.
package reference

const SHA256 = "b01fba85fa9ec3c91bead07a422470c3ef41f293f76d0c2b83fe7226ce7bb2f0"
const JSON = `{
  "schema_version": 1,
  "core_reference": {
    "version": "1.0.4",
    "commit": "a2e485bfa85c621a9dbace3e6a587544ac3fafdd"
  },
  "currency": {
    "name": "Mercatura",
    "ticker": "MCA",
    "base_units_per_coin": 100,
    "decimal_places": 2,
    "amount_bits": 64,
    "amount_signed": true,
    "max_money_base_units": "999999999999999999",
    "fixed_aggregate_supply_cap": null
  },
  "networks": {
    "mainnet": {
      "rpc_chain": "main",
      "genesis_hash": "e10822155d7901d42232ed8a75eff88ab6016a8aac7805d6fa9012ccb952f3e3",
      "bech32_hrp": "mca",
      "message_start_hex": "bda0e3fd",
      "p2p_port": 27777,
      "rpc_port": 27776,
      "base58_pubkey": 50,
      "base58_script": 63,
      "base58_secret": 176,
      "initial_capacity_bytes": 4194304,
      "capacity_4mib_height": null,
      "mercahash_v2_height": 0,
      "mercaweave_height": 0,
      "witness_resource_height": 0,
      "difficulty_retargeting": true,
      "minimum_difficulty_allowed": false
    },
    "testnet": {
      "rpc_chain": "test",
      "genesis_hash": "b3fc707c9a89dc45d1cf6a837284b22ad2b6fd41b99af601079db9dcbeff6920",
      "bech32_hrp": "tmca",
      "message_start_hex": "d7dbeea4",
      "p2p_port": 27778,
      "rpc_port": 27775,
      "base58_pubkey": 111,
      "base58_script": 196,
      "base58_secret": 239,
      "initial_capacity_bytes": 1048576,
      "capacity_4mib_height": 8000,
      "mercahash_v2_height": 17000,
      "mercaweave_height": 23000,
      "witness_resource_height": null,
      "difficulty_retargeting": true,
      "minimum_difficulty_allowed": true,
      "minimum_difficulty_disable_height": 500
    },
    "signet": {
      "rpc_chain": "signet",
      "genesis_hash": "eebe2b23469b0d91056cc9240387ba7ee601ce138160da3c508142e039e1f36b",
      "bech32_hrp": "tmca",
      "message_start_hex": "cefa22d1",
      "p2p_port": 27779,
      "rpc_port": 27774,
      "base58_pubkey": 111,
      "base58_script": 196,
      "base58_secret": 239,
      "initial_capacity_bytes": 1048576,
      "capacity_4mib_height": null,
      "mercahash_v2_height": null,
      "mercaweave_height": null,
      "witness_resource_height": null,
      "difficulty_retargeting": true,
      "minimum_difficulty_allowed": false,
      "custom_challenge_requires_explicit_configuration": true
    },
    "regtest": {
      "rpc_chain": "regtest",
      "genesis_hash": "8e2308efb3a16b126e69444329cc0ed81bea0596e99db1032ccd750e7028f685",
      "bech32_hrp": "mcrt",
      "message_start_hex": "fcc1b7dc",
      "p2p_port": 27780,
      "rpc_port": 27773,
      "base58_pubkey": 111,
      "base58_script": 196,
      "base58_secret": 239,
      "initial_capacity_bytes": 4194304,
      "capacity_4mib_height": null,
      "mercahash_v2_height": null,
      "mercaweave_height": null,
      "witness_resource_height": null,
      "difficulty_retargeting": false,
      "minimum_difficulty_allowed": true,
      "activation_overrides_supported": true,
      "alternative_genesis": {
        "mercahash_v2": "f7086cc3933445280f0e03607dc8b1199a010111f161f11a0c86e0a6f76a9ffe",
        "mining_stress": "9336d4e8d61fa82a08386748ac6c1020e200a3e9f0ce303253a1ea3322686802"
      }
    }
  },
  "address_encoding": {
    "native_encoding": "bech32m",
    "bech32m_checksum_constant": 734539939,
    "checksum_characters": 6,
    "charset": "qpzry9x8gf2tvdw0s3jn54khce6mua7l",
    "native_program_bytes": 32,
    "native_script_bytes": 34,
    "standard_pq_witness_version": 2,
    "mercaweave_witness_version": 3,
    "standard_pq_script_prefix_hex": "5220",
    "mercaweave_script_prefix_hex": "5320"
  },
  "cryptography": {
    "signature_algorithm": "ML-DSA-65",
    "seed_bytes": 32,
    "signing_randomness_bytes": 32,
    "public_key_bytes": 1952,
    "secret_key_bytes": 4032,
    "signature_bytes": 3309,
    "maximum_context_bytes": 255,
    "commitment_algorithm": "tagged-SHA-256",
    "commitment_bytes": 32,
    "authorization_hash_algorithm": "SHA3-384",
    "authorization_digest_bytes": 48,
    "derivation_algorithm": "HKDF-HMAC-SHA3-384",
    "master_seed_bytes": 32,
    "child_seed_bytes": 32,
    "standard_pq": {
      "scheme_version": 1,
      "derivation_version": 1,
      "commitment_tag": "Mercatura/PQKeyCommitment/v1",
      "derivation_salt": "Mercatura/PQWalletMaster/v1",
      "derivation_tag": "Mercatura/MLDSA65Key/v1",
      "authorization_context": "Mercatura/PQAuth/v1",
      "authorization_domains": {
        "prevouts": "Mercatura/PQAuth/v1/Prevouts",
        "amounts": "Mercatura/PQAuth/v1/Amounts",
        "script_pubkeys": "Mercatura/PQAuth/v1/ScriptPubKeys",
        "sequences": "Mercatura/PQAuth/v1/Sequences",
        "outputs": "Mercatura/PQAuth/v1/Outputs",
        "final": "Mercatura/PQAuth/v1/Final"
      }
    },
    "mercaweave": {
      "commitment_tag": "Mercatura/PQGroupKey/v1",
      "derivation_salt": "Mercatura/PQGroupWalletMaster/v1",
      "group_key_derivation_tag": "Mercatura/PQGroupMLDSA65Key/v1",
      "address_nonce_derivation_tag": "Mercatura/PQGroupAddrNonce/v1",
      "authorization_context": "Mercatura/PQGroupAuth/v1",
      "authorization_domains": {
        "prevouts": "Mercatura/PQGroupAuth/v1/Prevouts",
        "amounts": "Mercatura/PQGroupAuth/v1/Amounts",
        "script_pubkeys": "Mercatura/PQGroupAuth/v1/ScriptPubKeys",
        "sequences": "Mercatura/PQGroupAuth/v1/Sequences",
        "outputs": "Mercatura/PQGroupAuth/v1/Outputs",
        "transaction": "Mercatura/PQGroupAuth/v1/Tx",
        "manifest": "Mercatura/PQGroupAuth/v1/Manifest",
        "final": "Mercatura/PQGroupAuth/v1/Final"
      },
      "maximum_grouped_inputs": 4096,
      "maximum_groups": 256,
      "maximum_members_per_group": 1024,
      "nonce_bytes": 32,
      "verification_cost_per_group": 4,
      "verification_cost_per_input": 1
    }
  },
  "consensus": {
    "target_block_seconds": 150,
    "coinbase_maturity": 100,
    "witness_scale_factor": 4,
    "block_capacity": {
      "initial_bytes": 4194304,
      "legacy_initial_bytes": 1048576,
      "maximum_bytes": 1073741824,
      "doubling_interval_blocks": 1051200,
      "maximum_initial_schedule_doublings": 8,
      "maximum_legacy_schedule_doublings": 10,
      "absolute_height_schedule": true,
      "witness_discount": false
    },
    "difficulty": {
      "algorithm": "DGWv3",
      "lookback_blocks": 24,
      "target_timespan_seconds": 3600,
      "minimum_timespan_seconds": 1200,
      "maximum_timespan_seconds": 10800
    },
    "verification": {
      "maximum_block_sigop_cost": 80000,
      "standard_pq_sigop_cost": 4
    },
    "witness_resources": {
      "maximum_stack_items": 1003,
      "maximum_item_bytes": 33554432,
      "block_capacity_divisor": 256,
      "maximum_block_items": 4194304
    }
  },
  "policy_defaults": {
    "maximum_standard_transaction_weight": 400000,
    "minimum_standard_nonwitness_bytes": 65,
    "maximum_standard_transaction_sigop_cost": 16000,
    "minimum_standard_transaction_version": 1,
    "maximum_standard_transaction_version": 3,
    "bytes_per_sigop": 20,
    "minimum_relay_fee_base_units_per_k": 1,
    "incremental_relay_fee_base_units_per_k": 1,
    "minimum_mining_fee_base_units_per_k": 1,
    "dust_relay_fee_base_units_per_k": 1,
    "fee_witness_discount": false
  },
  "emission": {
    "bootstrap_first_height": 1,
    "bootstrap_half_blocks": 155520,
    "bootstrap_last_height": 311040,
    "adaptive_activation_height": 311041,
    "bootstrap_edge_subsidy_base_units": "2378234",
    "bootstrap_half_issuance_base_units": "1000000000000",
    "bootstrap_total_issuance_base_units": "2000000000000",
    "perpetual_subsidy_floor_base_units": "23782",
    "short_ema_divisor": 4033,
    "long_ema_divisor": 103681,
    "controller_divisor": 840960,
    "current_subsidy_authority": "Core RPC"
  }
}
`
