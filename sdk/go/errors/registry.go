// SPDX-License-Identifier: MIT
// Code generated from specifications/SDK_ERROR_CODES.json; DO NOT EDIT.
package errors

// Stable registry identifiers. Codes also act as errors.Is targets.
const (
	CONNECTION_FAILED                Code = 1001
	CONNECTION_TIMEOUT               Code = 1002
	RESPONSE_TIMEOUT                 Code = 1003
	REQUEST_DEADLINE_EXCEEDED        Code = 1004
	CONNECTION_LOST                  Code = 1005
	CLIENT_CLOSED                    Code = 1006
	REQUEST_CANCELLED                Code = 1007
	POOL_ACQUISITION_TIMEOUT         Code = 1008
	TRANSPORT_UNAVAILABLE            Code = 1009
	AMBIGUOUS_EXECUTION              Code = 1010
	HTTP_ERROR                       Code = 2001
	AUTHENTICATION_FAILED            Code = 2002
	AUTHORIZATION_FAILED             Code = 2003
	CREDENTIALS_UNAVAILABLE          Code = 2004
	INVALID_COOKIE                   Code = 2005
	INSECURE_CREDENTIAL_STORAGE      Code = 2006
	TLS_VALIDATION_FAILED            Code = 2007
	INSECURE_TRANSPORT               Code = 2008
	REDIRECT_REJECTED                Code = 2009
	CREDENTIAL_PROVIDER_FAILED       Code = 2010
	INVALID_JSON                     Code = 3001
	INVALID_JSONRPC_VERSION          Code = 3002
	INVALID_RPC_RESPONSE             Code = 3003
	RESPONSE_ID_MISMATCH             Code = 3004
	DUPLICATE_JSON_KEY               Code = 3005
	INVALID_RPC_ERROR                Code = 3006
	MISSING_BATCH_RESPONSE           Code = 3007
	DUPLICATE_RESPONSE_ID            Code = 3008
	UNEXPECTED_RESPONSE_ID           Code = 3009
	CORE_RPC_ERROR                   Code = 3010
	INVALID_BATCH_RESPONSE           Code = 3011
	INVALID_RPC_REQUEST              Code = 3012
	INVALID_PARAMETER                Code = 4001
	MISSING_PARAMETER                Code = 4002
	UNEXPECTED_PARAMETER             Code = 4003
	INVALID_PARAMETER_TYPE           Code = 4004
	INVALID_RESPONSE_FIELD           Code = 4005
	MISSING_RESPONSE_FIELD           Code = 4006
	INVALID_AMOUNT                   Code = 4007
	AMOUNT_OUT_OF_RANGE              Code = 4008
	PRECISION_LOSS                   Code = 4009
	ARITHMETIC_OVERFLOW              Code = 4010
	INVALID_FEE_RATE                 Code = 4011
	INVALID_ADDRESS                  Code = 4012
	INVALID_HASH                     Code = 4013
	INVALID_TRANSACTION              Code = 4014
	INVALID_PSBT                     Code = 4015
	INVALID_BLOCK_HEIGHT             Code = 4016
	INVALID_WALLET_NAME              Code = 4017
	INVALID_ENCODING                 Code = 4018
	INVALID_OUTPOINT                 Code = 4019
	INVALID_CONFIGURATION            Code = 4020
	NETWORK_MISMATCH                 Code = 5001
	GENESIS_MISMATCH                 Code = 5002
	UNSUPPORTED_CORE_VERSION         Code = 5003
	CAPABILITY_UNAVAILABLE           Code = 5004
	UNSUPPORTED_RPC_METHOD           Code = 5005
	UNSUPPORTED_SCHEMA_VERSION       Code = 5006
	NATIVE_ABI_MISMATCH              Code = 5007
	FEATURE_NOT_ACTIVE               Code = 5008
	UNQUALIFIED_COMPATIBILITY        Code = 5009
	NETWORK_CONFIGURATION_MISMATCH   Code = 5010
	WALLET_REQUIRED                  Code = 6001
	WALLET_NOT_FOUND                 Code = 6002
	WALLET_NOT_LOADED                Code = 6003
	WALLET_LOCKED                    Code = 6004
	WALLET_NOT_SYNCHRONIZED          Code = 6005
	RECOVERY_INCOMPLETE              Code = 6006
	ACCOUNTING_INCOMPLETE            Code = 6007
	INVALID_RECOVERY_RECORD          Code = 6008
	RECOVERY_AUTHENTICATION_FAILED   Code = 6009
	RECOVERY_NETWORK_MISMATCH        Code = 6010
	RECOVERY_RECORD_CONFLICT         Code = 6011
	RECOVERY_RANGE_EXCEEDED          Code = 6012
	ISSUANCE_RECONCILIATION_REQUIRED Code = 6013
	WALLET_CAPABILITY_UNAVAILABLE    Code = 6014
	BACKUP_FAILED                    Code = 6015
	RECOVERY_HISTORY_UNAVAILABLE     Code = 6016
	NATIVE_LIBRARY_UNAVAILABLE       Code = 7001
	SECURE_RANDOMNESS_UNAVAILABLE    Code = 7002
	KEY_GENERATION_FAILED            Code = 7003
	KEY_DERIVATION_FAILED            Code = 7004
	INVALID_PUBLIC_KEY               Code = 7005
	INVALID_PRIVATE_KEY              Code = 7006
	INVALID_SIGNATURE                Code = 7007
	SIGNING_FAILED                   Code = 7008
	SIGNATURE_VERIFICATION_FAILED    Code = 7009
	KEY_COMMITMENT_MISMATCH          Code = 7010
	AUTHORIZATION_DIGEST_FAILED      Code = 7011
	UNSUPPORTED_WITNESS_VERSION      Code = 7012
	INVALID_GROUP_MANIFEST           Code = 7013
	INVALID_GROUP_REFERENCE          Code = 7014
	INCOMPLETE_AUTHORIZATION         Code = 7015
	CRYPTOGRAPHIC_OPERATION_FAILED   Code = 7016
	AMBIGUOUS_BROADCAST              Code = 8001
	FEE_LIMIT_EXCEEDED               Code = 8002
	INSUFFICIENT_FUNDS               Code = 8003
	MISSING_PREVOUT                  Code = 8004
	DUPLICATE_INPUT                  Code = 8005
	INVALID_TRANSACTION_BALANCE      Code = 8006
	SPENDING_LIMIT_EXCEEDED          Code = 8007
	RECONCILIATION_REQUIRED          Code = 8008
	DUPLICATE_OPERATION              Code = 8009
	CHAIN_NOT_SYNCHRONIZED           Code = 8010
	FINANCIAL_READINESS_FAILED       Code = 8011
	TRANSACTION_NOT_FULLY_SIGNED     Code = 8012
	TRANSACTION_POLICY_REJECTED      Code = 8013
	OPERATION_JOURNAL_FAILED         Code = 8014
	CONFIRMATION_REQUIREMENT_NOT_MET Code = 8015
	REORGANIZATION_DETECTED          Code = 8016
	AMBIGUOUS_PAYMENT                Code = 8017
	OPERATION_ID_CONFLICT            Code = 8018
	REQUEST_SIZE_LIMIT_EXCEEDED      Code = 9001
	RESPONSE_SIZE_LIMIT_EXCEEDED     Code = 9002
	JSON_DEPTH_LIMIT_EXCEEDED        Code = 9003
	NUMERIC_TOKEN_LIMIT_EXCEEDED     Code = 9004
	BATCH_LIMIT_EXCEEDED             Code = 9005
	QUEUE_LIMIT_EXCEEDED             Code = 9006
	MEMORY_ALLOCATION_FAILED         Code = 9007
	RESOURCE_LIMIT_EXCEEDED          Code = 9008
	INTERNAL_ERROR                   Code = 9009
	UNIMPLEMENTED_FEATURE            Code = 9010
	STORAGE_ERROR                    Code = 9011
	DEPENDENCY_UNAVAILABLE           Code = 9012
)

var registry = map[Code]Entry{
	1001: {Code: 1001, Name: "CONNECTION_FAILED", Category: "transport"},
	1002: {Code: 1002, Name: "CONNECTION_TIMEOUT", Category: "transport"},
	1003: {Code: 1003, Name: "RESPONSE_TIMEOUT", Category: "transport"},
	1004: {Code: 1004, Name: "REQUEST_DEADLINE_EXCEEDED", Category: "transport"},
	1005: {Code: 1005, Name: "CONNECTION_LOST", Category: "transport"},
	1006: {Code: 1006, Name: "CLIENT_CLOSED", Category: "transport"},
	1007: {Code: 1007, Name: "REQUEST_CANCELLED", Category: "transport"},
	1008: {Code: 1008, Name: "POOL_ACQUISITION_TIMEOUT", Category: "transport"},
	1009: {Code: 1009, Name: "TRANSPORT_UNAVAILABLE", Category: "transport"},
	1010: {Code: 1010, Name: "AMBIGUOUS_EXECUTION", Category: "transport"},
	2001: {Code: 2001, Name: "HTTP_ERROR", Category: "http_authentication"},
	2002: {Code: 2002, Name: "AUTHENTICATION_FAILED", Category: "http_authentication"},
	2003: {Code: 2003, Name: "AUTHORIZATION_FAILED", Category: "http_authentication"},
	2004: {Code: 2004, Name: "CREDENTIALS_UNAVAILABLE", Category: "http_authentication"},
	2005: {Code: 2005, Name: "INVALID_COOKIE", Category: "http_authentication"},
	2006: {Code: 2006, Name: "INSECURE_CREDENTIAL_STORAGE", Category: "http_authentication"},
	2007: {Code: 2007, Name: "TLS_VALIDATION_FAILED", Category: "http_authentication"},
	2008: {Code: 2008, Name: "INSECURE_TRANSPORT", Category: "http_authentication"},
	2009: {Code: 2009, Name: "REDIRECT_REJECTED", Category: "http_authentication"},
	2010: {Code: 2010, Name: "CREDENTIAL_PROVIDER_FAILED", Category: "http_authentication"},
	3001: {Code: 3001, Name: "INVALID_JSON", Category: "protocol"},
	3002: {Code: 3002, Name: "INVALID_JSONRPC_VERSION", Category: "protocol"},
	3003: {Code: 3003, Name: "INVALID_RPC_RESPONSE", Category: "protocol"},
	3004: {Code: 3004, Name: "RESPONSE_ID_MISMATCH", Category: "protocol"},
	3005: {Code: 3005, Name: "DUPLICATE_JSON_KEY", Category: "protocol"},
	3006: {Code: 3006, Name: "INVALID_RPC_ERROR", Category: "protocol"},
	3007: {Code: 3007, Name: "MISSING_BATCH_RESPONSE", Category: "protocol"},
	3008: {Code: 3008, Name: "DUPLICATE_RESPONSE_ID", Category: "protocol"},
	3009: {Code: 3009, Name: "UNEXPECTED_RESPONSE_ID", Category: "protocol"},
	3010: {Code: 3010, Name: "CORE_RPC_ERROR", Category: "protocol"},
	3011: {Code: 3011, Name: "INVALID_BATCH_RESPONSE", Category: "protocol"},
	3012: {Code: 3012, Name: "INVALID_RPC_REQUEST", Category: "protocol"},
	4001: {Code: 4001, Name: "INVALID_PARAMETER", Category: "validation"},
	4002: {Code: 4002, Name: "MISSING_PARAMETER", Category: "validation"},
	4003: {Code: 4003, Name: "UNEXPECTED_PARAMETER", Category: "validation"},
	4004: {Code: 4004, Name: "INVALID_PARAMETER_TYPE", Category: "validation"},
	4005: {Code: 4005, Name: "INVALID_RESPONSE_FIELD", Category: "validation"},
	4006: {Code: 4006, Name: "MISSING_RESPONSE_FIELD", Category: "validation"},
	4007: {Code: 4007, Name: "INVALID_AMOUNT", Category: "validation"},
	4008: {Code: 4008, Name: "AMOUNT_OUT_OF_RANGE", Category: "validation"},
	4009: {Code: 4009, Name: "PRECISION_LOSS", Category: "validation"},
	4010: {Code: 4010, Name: "ARITHMETIC_OVERFLOW", Category: "validation"},
	4011: {Code: 4011, Name: "INVALID_FEE_RATE", Category: "validation"},
	4012: {Code: 4012, Name: "INVALID_ADDRESS", Category: "validation"},
	4013: {Code: 4013, Name: "INVALID_HASH", Category: "validation"},
	4014: {Code: 4014, Name: "INVALID_TRANSACTION", Category: "validation"},
	4015: {Code: 4015, Name: "INVALID_PSBT", Category: "validation"},
	4016: {Code: 4016, Name: "INVALID_BLOCK_HEIGHT", Category: "validation"},
	4017: {Code: 4017, Name: "INVALID_WALLET_NAME", Category: "validation"},
	4018: {Code: 4018, Name: "INVALID_ENCODING", Category: "validation"},
	4019: {Code: 4019, Name: "INVALID_OUTPOINT", Category: "validation"},
	4020: {Code: 4020, Name: "INVALID_CONFIGURATION", Category: "validation"},
	5001: {Code: 5001, Name: "NETWORK_MISMATCH", Category: "compatibility"},
	5002: {Code: 5002, Name: "GENESIS_MISMATCH", Category: "compatibility"},
	5003: {Code: 5003, Name: "UNSUPPORTED_CORE_VERSION", Category: "compatibility"},
	5004: {Code: 5004, Name: "CAPABILITY_UNAVAILABLE", Category: "compatibility"},
	5005: {Code: 5005, Name: "UNSUPPORTED_RPC_METHOD", Category: "compatibility"},
	5006: {Code: 5006, Name: "UNSUPPORTED_SCHEMA_VERSION", Category: "compatibility"},
	5007: {Code: 5007, Name: "NATIVE_ABI_MISMATCH", Category: "compatibility"},
	5008: {Code: 5008, Name: "FEATURE_NOT_ACTIVE", Category: "compatibility"},
	5009: {Code: 5009, Name: "UNQUALIFIED_COMPATIBILITY", Category: "compatibility"},
	5010: {Code: 5010, Name: "NETWORK_CONFIGURATION_MISMATCH", Category: "compatibility"},
	6001: {Code: 6001, Name: "WALLET_REQUIRED", Category: "wallet_recovery"},
	6002: {Code: 6002, Name: "WALLET_NOT_FOUND", Category: "wallet_recovery"},
	6003: {Code: 6003, Name: "WALLET_NOT_LOADED", Category: "wallet_recovery"},
	6004: {Code: 6004, Name: "WALLET_LOCKED", Category: "wallet_recovery"},
	6005: {Code: 6005, Name: "WALLET_NOT_SYNCHRONIZED", Category: "wallet_recovery"},
	6006: {Code: 6006, Name: "RECOVERY_INCOMPLETE", Category: "wallet_recovery"},
	6007: {Code: 6007, Name: "ACCOUNTING_INCOMPLETE", Category: "wallet_recovery"},
	6008: {Code: 6008, Name: "INVALID_RECOVERY_RECORD", Category: "wallet_recovery"},
	6009: {Code: 6009, Name: "RECOVERY_AUTHENTICATION_FAILED", Category: "wallet_recovery"},
	6010: {Code: 6010, Name: "RECOVERY_NETWORK_MISMATCH", Category: "wallet_recovery"},
	6011: {Code: 6011, Name: "RECOVERY_RECORD_CONFLICT", Category: "wallet_recovery"},
	6012: {Code: 6012, Name: "RECOVERY_RANGE_EXCEEDED", Category: "wallet_recovery"},
	6013: {Code: 6013, Name: "ISSUANCE_RECONCILIATION_REQUIRED", Category: "wallet_recovery"},
	6014: {Code: 6014, Name: "WALLET_CAPABILITY_UNAVAILABLE", Category: "wallet_recovery"},
	6015: {Code: 6015, Name: "BACKUP_FAILED", Category: "wallet_recovery"},
	6016: {Code: 6016, Name: "RECOVERY_HISTORY_UNAVAILABLE", Category: "wallet_recovery"},
	7001: {Code: 7001, Name: "NATIVE_LIBRARY_UNAVAILABLE", Category: "cryptography"},
	7002: {Code: 7002, Name: "SECURE_RANDOMNESS_UNAVAILABLE", Category: "cryptography"},
	7003: {Code: 7003, Name: "KEY_GENERATION_FAILED", Category: "cryptography"},
	7004: {Code: 7004, Name: "KEY_DERIVATION_FAILED", Category: "cryptography"},
	7005: {Code: 7005, Name: "INVALID_PUBLIC_KEY", Category: "cryptography"},
	7006: {Code: 7006, Name: "INVALID_PRIVATE_KEY", Category: "cryptography"},
	7007: {Code: 7007, Name: "INVALID_SIGNATURE", Category: "cryptography"},
	7008: {Code: 7008, Name: "SIGNING_FAILED", Category: "cryptography"},
	7009: {Code: 7009, Name: "SIGNATURE_VERIFICATION_FAILED", Category: "cryptography"},
	7010: {Code: 7010, Name: "KEY_COMMITMENT_MISMATCH", Category: "cryptography"},
	7011: {Code: 7011, Name: "AUTHORIZATION_DIGEST_FAILED", Category: "cryptography"},
	7012: {Code: 7012, Name: "UNSUPPORTED_WITNESS_VERSION", Category: "cryptography"},
	7013: {Code: 7013, Name: "INVALID_GROUP_MANIFEST", Category: "cryptography"},
	7014: {Code: 7014, Name: "INVALID_GROUP_REFERENCE", Category: "cryptography"},
	7015: {Code: 7015, Name: "INCOMPLETE_AUTHORIZATION", Category: "cryptography"},
	7016: {Code: 7016, Name: "CRYPTOGRAPHIC_OPERATION_FAILED", Category: "cryptography"},
	8001: {Code: 8001, Name: "AMBIGUOUS_BROADCAST", Category: "financial_safety"},
	8002: {Code: 8002, Name: "FEE_LIMIT_EXCEEDED", Category: "financial_safety"},
	8003: {Code: 8003, Name: "INSUFFICIENT_FUNDS", Category: "financial_safety"},
	8004: {Code: 8004, Name: "MISSING_PREVOUT", Category: "financial_safety"},
	8005: {Code: 8005, Name: "DUPLICATE_INPUT", Category: "financial_safety"},
	8006: {Code: 8006, Name: "INVALID_TRANSACTION_BALANCE", Category: "financial_safety"},
	8007: {Code: 8007, Name: "SPENDING_LIMIT_EXCEEDED", Category: "financial_safety"},
	8008: {Code: 8008, Name: "RECONCILIATION_REQUIRED", Category: "financial_safety"},
	8009: {Code: 8009, Name: "DUPLICATE_OPERATION", Category: "financial_safety"},
	8010: {Code: 8010, Name: "CHAIN_NOT_SYNCHRONIZED", Category: "financial_safety"},
	8011: {Code: 8011, Name: "FINANCIAL_READINESS_FAILED", Category: "financial_safety"},
	8012: {Code: 8012, Name: "TRANSACTION_NOT_FULLY_SIGNED", Category: "financial_safety"},
	8013: {Code: 8013, Name: "TRANSACTION_POLICY_REJECTED", Category: "financial_safety"},
	8014: {Code: 8014, Name: "OPERATION_JOURNAL_FAILED", Category: "financial_safety"},
	8015: {Code: 8015, Name: "CONFIRMATION_REQUIREMENT_NOT_MET", Category: "financial_safety"},
	8016: {Code: 8016, Name: "REORGANIZATION_DETECTED", Category: "financial_safety"},
	8017: {Code: 8017, Name: "AMBIGUOUS_PAYMENT", Category: "financial_safety"},
	8018: {Code: 8018, Name: "OPERATION_ID_CONFLICT", Category: "financial_safety"},
	9001: {Code: 9001, Name: "REQUEST_SIZE_LIMIT_EXCEEDED", Category: "resource_internal"},
	9002: {Code: 9002, Name: "RESPONSE_SIZE_LIMIT_EXCEEDED", Category: "resource_internal"},
	9003: {Code: 9003, Name: "JSON_DEPTH_LIMIT_EXCEEDED", Category: "resource_internal"},
	9004: {Code: 9004, Name: "NUMERIC_TOKEN_LIMIT_EXCEEDED", Category: "resource_internal"},
	9005: {Code: 9005, Name: "BATCH_LIMIT_EXCEEDED", Category: "resource_internal"},
	9006: {Code: 9006, Name: "QUEUE_LIMIT_EXCEEDED", Category: "resource_internal"},
	9007: {Code: 9007, Name: "MEMORY_ALLOCATION_FAILED", Category: "resource_internal"},
	9008: {Code: 9008, Name: "RESOURCE_LIMIT_EXCEEDED", Category: "resource_internal"},
	9009: {Code: 9009, Name: "INTERNAL_ERROR", Category: "resource_internal"},
	9010: {Code: 9010, Name: "UNIMPLEMENTED_FEATURE", Category: "resource_internal"},
	9011: {Code: 9011, Name: "STORAGE_ERROR", Category: "resource_internal"},
	9012: {Code: 9012, Name: "DEPENDENCY_UNAVAILABLE", Category: "resource_internal"},
}

const RegistrySHA256 = "5ad02a422bfa48d67464811437653cae270c0abc0cabd7ab6c34c6881c0a8983"
