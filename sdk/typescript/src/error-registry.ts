// SPDX-License-Identifier: MIT
// Generated from frozen SDK_ERROR_CODES.json.
export const ERROR_REGISTRY_DATA = {
  "1001": {
    "name": "CONNECTION_FAILED",
    "category": "transport"
  },
  "1002": {
    "name": "CONNECTION_TIMEOUT",
    "category": "transport"
  },
  "1003": {
    "name": "RESPONSE_TIMEOUT",
    "category": "transport"
  },
  "1004": {
    "name": "REQUEST_DEADLINE_EXCEEDED",
    "category": "transport"
  },
  "1005": {
    "name": "CONNECTION_LOST",
    "category": "transport"
  },
  "1006": {
    "name": "CLIENT_CLOSED",
    "category": "transport"
  },
  "1007": {
    "name": "REQUEST_CANCELLED",
    "category": "transport"
  },
  "1008": {
    "name": "POOL_ACQUISITION_TIMEOUT",
    "category": "transport"
  },
  "1009": {
    "name": "TRANSPORT_UNAVAILABLE",
    "category": "transport"
  },
  "1010": {
    "name": "AMBIGUOUS_EXECUTION",
    "category": "transport"
  },
  "2001": {
    "name": "HTTP_ERROR",
    "category": "http_authentication"
  },
  "2002": {
    "name": "AUTHENTICATION_FAILED",
    "category": "http_authentication"
  },
  "2003": {
    "name": "AUTHORIZATION_FAILED",
    "category": "http_authentication"
  },
  "2004": {
    "name": "CREDENTIALS_UNAVAILABLE",
    "category": "http_authentication"
  },
  "2005": {
    "name": "INVALID_COOKIE",
    "category": "http_authentication"
  },
  "2006": {
    "name": "INSECURE_CREDENTIAL_STORAGE",
    "category": "http_authentication"
  },
  "2007": {
    "name": "TLS_VALIDATION_FAILED",
    "category": "http_authentication"
  },
  "2008": {
    "name": "INSECURE_TRANSPORT",
    "category": "http_authentication"
  },
  "2009": {
    "name": "REDIRECT_REJECTED",
    "category": "http_authentication"
  },
  "2010": {
    "name": "CREDENTIAL_PROVIDER_FAILED",
    "category": "http_authentication"
  },
  "3001": {
    "name": "INVALID_JSON",
    "category": "protocol"
  },
  "3002": {
    "name": "INVALID_JSONRPC_VERSION",
    "category": "protocol"
  },
  "3003": {
    "name": "INVALID_RPC_RESPONSE",
    "category": "protocol"
  },
  "3004": {
    "name": "RESPONSE_ID_MISMATCH",
    "category": "protocol"
  },
  "3005": {
    "name": "DUPLICATE_JSON_KEY",
    "category": "protocol"
  },
  "3006": {
    "name": "INVALID_RPC_ERROR",
    "category": "protocol"
  },
  "3007": {
    "name": "MISSING_BATCH_RESPONSE",
    "category": "protocol"
  },
  "3008": {
    "name": "DUPLICATE_RESPONSE_ID",
    "category": "protocol"
  },
  "3009": {
    "name": "UNEXPECTED_RESPONSE_ID",
    "category": "protocol"
  },
  "3010": {
    "name": "CORE_RPC_ERROR",
    "category": "protocol"
  },
  "3011": {
    "name": "INVALID_BATCH_RESPONSE",
    "category": "protocol"
  },
  "3012": {
    "name": "INVALID_RPC_REQUEST",
    "category": "protocol"
  },
  "4001": {
    "name": "INVALID_PARAMETER",
    "category": "validation"
  },
  "4002": {
    "name": "MISSING_PARAMETER",
    "category": "validation"
  },
  "4003": {
    "name": "UNEXPECTED_PARAMETER",
    "category": "validation"
  },
  "4004": {
    "name": "INVALID_PARAMETER_TYPE",
    "category": "validation"
  },
  "4005": {
    "name": "INVALID_RESPONSE_FIELD",
    "category": "validation"
  },
  "4006": {
    "name": "MISSING_RESPONSE_FIELD",
    "category": "validation"
  },
  "4007": {
    "name": "INVALID_AMOUNT",
    "category": "validation"
  },
  "4008": {
    "name": "AMOUNT_OUT_OF_RANGE",
    "category": "validation"
  },
  "4009": {
    "name": "PRECISION_LOSS",
    "category": "validation"
  },
  "4010": {
    "name": "ARITHMETIC_OVERFLOW",
    "category": "validation"
  },
  "4011": {
    "name": "INVALID_FEE_RATE",
    "category": "validation"
  },
  "4012": {
    "name": "INVALID_ADDRESS",
    "category": "validation"
  },
  "4013": {
    "name": "INVALID_HASH",
    "category": "validation"
  },
  "4014": {
    "name": "INVALID_TRANSACTION",
    "category": "validation"
  },
  "4015": {
    "name": "INVALID_PSBT",
    "category": "validation"
  },
  "4016": {
    "name": "INVALID_BLOCK_HEIGHT",
    "category": "validation"
  },
  "4017": {
    "name": "INVALID_WALLET_NAME",
    "category": "validation"
  },
  "4018": {
    "name": "INVALID_ENCODING",
    "category": "validation"
  },
  "4019": {
    "name": "INVALID_OUTPOINT",
    "category": "validation"
  },
  "4020": {
    "name": "INVALID_CONFIGURATION",
    "category": "validation"
  },
  "5001": {
    "name": "NETWORK_MISMATCH",
    "category": "compatibility"
  },
  "5002": {
    "name": "GENESIS_MISMATCH",
    "category": "compatibility"
  },
  "5003": {
    "name": "UNSUPPORTED_CORE_VERSION",
    "category": "compatibility"
  },
  "5004": {
    "name": "CAPABILITY_UNAVAILABLE",
    "category": "compatibility"
  },
  "5005": {
    "name": "UNSUPPORTED_RPC_METHOD",
    "category": "compatibility"
  },
  "5006": {
    "name": "UNSUPPORTED_SCHEMA_VERSION",
    "category": "compatibility"
  },
  "5007": {
    "name": "NATIVE_ABI_MISMATCH",
    "category": "compatibility"
  },
  "5008": {
    "name": "FEATURE_NOT_ACTIVE",
    "category": "compatibility"
  },
  "5009": {
    "name": "UNQUALIFIED_COMPATIBILITY",
    "category": "compatibility"
  },
  "5010": {
    "name": "NETWORK_CONFIGURATION_MISMATCH",
    "category": "compatibility"
  },
  "6001": {
    "name": "WALLET_REQUIRED",
    "category": "wallet_recovery"
  },
  "6002": {
    "name": "WALLET_NOT_FOUND",
    "category": "wallet_recovery"
  },
  "6003": {
    "name": "WALLET_NOT_LOADED",
    "category": "wallet_recovery"
  },
  "6004": {
    "name": "WALLET_LOCKED",
    "category": "wallet_recovery"
  },
  "6005": {
    "name": "WALLET_NOT_SYNCHRONIZED",
    "category": "wallet_recovery"
  },
  "6006": {
    "name": "RECOVERY_INCOMPLETE",
    "category": "wallet_recovery"
  },
  "6007": {
    "name": "ACCOUNTING_INCOMPLETE",
    "category": "wallet_recovery"
  },
  "6008": {
    "name": "INVALID_RECOVERY_RECORD",
    "category": "wallet_recovery"
  },
  "6009": {
    "name": "RECOVERY_AUTHENTICATION_FAILED",
    "category": "wallet_recovery"
  },
  "6010": {
    "name": "RECOVERY_NETWORK_MISMATCH",
    "category": "wallet_recovery"
  },
  "6011": {
    "name": "RECOVERY_RECORD_CONFLICT",
    "category": "wallet_recovery"
  },
  "6012": {
    "name": "RECOVERY_RANGE_EXCEEDED",
    "category": "wallet_recovery"
  },
  "6013": {
    "name": "ISSUANCE_RECONCILIATION_REQUIRED",
    "category": "wallet_recovery"
  },
  "6014": {
    "name": "WALLET_CAPABILITY_UNAVAILABLE",
    "category": "wallet_recovery"
  },
  "6015": {
    "name": "BACKUP_FAILED",
    "category": "wallet_recovery"
  },
  "6016": {
    "name": "RECOVERY_HISTORY_UNAVAILABLE",
    "category": "wallet_recovery"
  },
  "7001": {
    "name": "NATIVE_LIBRARY_UNAVAILABLE",
    "category": "cryptography"
  },
  "7002": {
    "name": "SECURE_RANDOMNESS_UNAVAILABLE",
    "category": "cryptography"
  },
  "7003": {
    "name": "KEY_GENERATION_FAILED",
    "category": "cryptography"
  },
  "7004": {
    "name": "KEY_DERIVATION_FAILED",
    "category": "cryptography"
  },
  "7005": {
    "name": "INVALID_PUBLIC_KEY",
    "category": "cryptography"
  },
  "7006": {
    "name": "INVALID_PRIVATE_KEY",
    "category": "cryptography"
  },
  "7007": {
    "name": "INVALID_SIGNATURE",
    "category": "cryptography"
  },
  "7008": {
    "name": "SIGNING_FAILED",
    "category": "cryptography"
  },
  "7009": {
    "name": "SIGNATURE_VERIFICATION_FAILED",
    "category": "cryptography"
  },
  "7010": {
    "name": "KEY_COMMITMENT_MISMATCH",
    "category": "cryptography"
  },
  "7011": {
    "name": "AUTHORIZATION_DIGEST_FAILED",
    "category": "cryptography"
  },
  "7012": {
    "name": "UNSUPPORTED_WITNESS_VERSION",
    "category": "cryptography"
  },
  "7013": {
    "name": "INVALID_GROUP_MANIFEST",
    "category": "cryptography"
  },
  "7014": {
    "name": "INVALID_GROUP_REFERENCE",
    "category": "cryptography"
  },
  "7015": {
    "name": "INCOMPLETE_AUTHORIZATION",
    "category": "cryptography"
  },
  "7016": {
    "name": "CRYPTOGRAPHIC_OPERATION_FAILED",
    "category": "cryptography"
  },
  "8001": {
    "name": "AMBIGUOUS_BROADCAST",
    "category": "financial_safety"
  },
  "8002": {
    "name": "FEE_LIMIT_EXCEEDED",
    "category": "financial_safety"
  },
  "8003": {
    "name": "INSUFFICIENT_FUNDS",
    "category": "financial_safety"
  },
  "8004": {
    "name": "MISSING_PREVOUT",
    "category": "financial_safety"
  },
  "8005": {
    "name": "DUPLICATE_INPUT",
    "category": "financial_safety"
  },
  "8006": {
    "name": "INVALID_TRANSACTION_BALANCE",
    "category": "financial_safety"
  },
  "8007": {
    "name": "SPENDING_LIMIT_EXCEEDED",
    "category": "financial_safety"
  },
  "8008": {
    "name": "RECONCILIATION_REQUIRED",
    "category": "financial_safety"
  },
  "8009": {
    "name": "DUPLICATE_OPERATION",
    "category": "financial_safety"
  },
  "8010": {
    "name": "CHAIN_NOT_SYNCHRONIZED",
    "category": "financial_safety"
  },
  "8011": {
    "name": "FINANCIAL_READINESS_FAILED",
    "category": "financial_safety"
  },
  "8012": {
    "name": "TRANSACTION_NOT_FULLY_SIGNED",
    "category": "financial_safety"
  },
  "8013": {
    "name": "TRANSACTION_POLICY_REJECTED",
    "category": "financial_safety"
  },
  "8014": {
    "name": "OPERATION_JOURNAL_FAILED",
    "category": "financial_safety"
  },
  "8015": {
    "name": "CONFIRMATION_REQUIREMENT_NOT_MET",
    "category": "financial_safety"
  },
  "8016": {
    "name": "REORGANIZATION_DETECTED",
    "category": "financial_safety"
  },
  "8017": {
    "name": "AMBIGUOUS_PAYMENT",
    "category": "financial_safety"
  },
  "8018": {
    "name": "OPERATION_ID_CONFLICT",
    "category": "financial_safety"
  },
  "9001": {
    "name": "REQUEST_SIZE_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9002": {
    "name": "RESPONSE_SIZE_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9003": {
    "name": "JSON_DEPTH_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9004": {
    "name": "NUMERIC_TOKEN_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9005": {
    "name": "BATCH_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9006": {
    "name": "QUEUE_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9007": {
    "name": "MEMORY_ALLOCATION_FAILED",
    "category": "resource_internal"
  },
  "9008": {
    "name": "RESOURCE_LIMIT_EXCEEDED",
    "category": "resource_internal"
  },
  "9009": {
    "name": "INTERNAL_ERROR",
    "category": "resource_internal"
  },
  "9010": {
    "name": "UNIMPLEMENTED_FEATURE",
    "category": "resource_internal"
  },
  "9011": {
    "name": "STORAGE_ERROR",
    "category": "resource_internal"
  },
  "9012": {
    "name": "DEPENDENCY_UNAVAILABLE",
    "category": "resource_internal"
  }
} as const;
export const ErrorCode = {
  "CONNECTION_FAILED": 1001,
  "CONNECTION_TIMEOUT": 1002,
  "RESPONSE_TIMEOUT": 1003,
  "REQUEST_DEADLINE_EXCEEDED": 1004,
  "CONNECTION_LOST": 1005,
  "CLIENT_CLOSED": 1006,
  "REQUEST_CANCELLED": 1007,
  "POOL_ACQUISITION_TIMEOUT": 1008,
  "TRANSPORT_UNAVAILABLE": 1009,
  "AMBIGUOUS_EXECUTION": 1010,
  "HTTP_ERROR": 2001,
  "AUTHENTICATION_FAILED": 2002,
  "AUTHORIZATION_FAILED": 2003,
  "CREDENTIALS_UNAVAILABLE": 2004,
  "INVALID_COOKIE": 2005,
  "INSECURE_CREDENTIAL_STORAGE": 2006,
  "TLS_VALIDATION_FAILED": 2007,
  "INSECURE_TRANSPORT": 2008,
  "REDIRECT_REJECTED": 2009,
  "CREDENTIAL_PROVIDER_FAILED": 2010,
  "INVALID_JSON": 3001,
  "INVALID_JSONRPC_VERSION": 3002,
  "INVALID_RPC_RESPONSE": 3003,
  "RESPONSE_ID_MISMATCH": 3004,
  "DUPLICATE_JSON_KEY": 3005,
  "INVALID_RPC_ERROR": 3006,
  "MISSING_BATCH_RESPONSE": 3007,
  "DUPLICATE_RESPONSE_ID": 3008,
  "UNEXPECTED_RESPONSE_ID": 3009,
  "CORE_RPC_ERROR": 3010,
  "INVALID_BATCH_RESPONSE": 3011,
  "INVALID_RPC_REQUEST": 3012,
  "INVALID_PARAMETER": 4001,
  "MISSING_PARAMETER": 4002,
  "UNEXPECTED_PARAMETER": 4003,
  "INVALID_PARAMETER_TYPE": 4004,
  "INVALID_RESPONSE_FIELD": 4005,
  "MISSING_RESPONSE_FIELD": 4006,
  "INVALID_AMOUNT": 4007,
  "AMOUNT_OUT_OF_RANGE": 4008,
  "PRECISION_LOSS": 4009,
  "ARITHMETIC_OVERFLOW": 4010,
  "INVALID_FEE_RATE": 4011,
  "INVALID_ADDRESS": 4012,
  "INVALID_HASH": 4013,
  "INVALID_TRANSACTION": 4014,
  "INVALID_PSBT": 4015,
  "INVALID_BLOCK_HEIGHT": 4016,
  "INVALID_WALLET_NAME": 4017,
  "INVALID_ENCODING": 4018,
  "INVALID_OUTPOINT": 4019,
  "INVALID_CONFIGURATION": 4020,
  "NETWORK_MISMATCH": 5001,
  "GENESIS_MISMATCH": 5002,
  "UNSUPPORTED_CORE_VERSION": 5003,
  "CAPABILITY_UNAVAILABLE": 5004,
  "UNSUPPORTED_RPC_METHOD": 5005,
  "UNSUPPORTED_SCHEMA_VERSION": 5006,
  "NATIVE_ABI_MISMATCH": 5007,
  "FEATURE_NOT_ACTIVE": 5008,
  "UNQUALIFIED_COMPATIBILITY": 5009,
  "NETWORK_CONFIGURATION_MISMATCH": 5010,
  "WALLET_REQUIRED": 6001,
  "WALLET_NOT_FOUND": 6002,
  "WALLET_NOT_LOADED": 6003,
  "WALLET_LOCKED": 6004,
  "WALLET_NOT_SYNCHRONIZED": 6005,
  "RECOVERY_INCOMPLETE": 6006,
  "ACCOUNTING_INCOMPLETE": 6007,
  "INVALID_RECOVERY_RECORD": 6008,
  "RECOVERY_AUTHENTICATION_FAILED": 6009,
  "RECOVERY_NETWORK_MISMATCH": 6010,
  "RECOVERY_RECORD_CONFLICT": 6011,
  "RECOVERY_RANGE_EXCEEDED": 6012,
  "ISSUANCE_RECONCILIATION_REQUIRED": 6013,
  "WALLET_CAPABILITY_UNAVAILABLE": 6014,
  "BACKUP_FAILED": 6015,
  "RECOVERY_HISTORY_UNAVAILABLE": 6016,
  "NATIVE_LIBRARY_UNAVAILABLE": 7001,
  "SECURE_RANDOMNESS_UNAVAILABLE": 7002,
  "KEY_GENERATION_FAILED": 7003,
  "KEY_DERIVATION_FAILED": 7004,
  "INVALID_PUBLIC_KEY": 7005,
  "INVALID_PRIVATE_KEY": 7006,
  "INVALID_SIGNATURE": 7007,
  "SIGNING_FAILED": 7008,
  "SIGNATURE_VERIFICATION_FAILED": 7009,
  "KEY_COMMITMENT_MISMATCH": 7010,
  "AUTHORIZATION_DIGEST_FAILED": 7011,
  "UNSUPPORTED_WITNESS_VERSION": 7012,
  "INVALID_GROUP_MANIFEST": 7013,
  "INVALID_GROUP_REFERENCE": 7014,
  "INCOMPLETE_AUTHORIZATION": 7015,
  "CRYPTOGRAPHIC_OPERATION_FAILED": 7016,
  "AMBIGUOUS_BROADCAST": 8001,
  "FEE_LIMIT_EXCEEDED": 8002,
  "INSUFFICIENT_FUNDS": 8003,
  "MISSING_PREVOUT": 8004,
  "DUPLICATE_INPUT": 8005,
  "INVALID_TRANSACTION_BALANCE": 8006,
  "SPENDING_LIMIT_EXCEEDED": 8007,
  "RECONCILIATION_REQUIRED": 8008,
  "DUPLICATE_OPERATION": 8009,
  "CHAIN_NOT_SYNCHRONIZED": 8010,
  "FINANCIAL_READINESS_FAILED": 8011,
  "TRANSACTION_NOT_FULLY_SIGNED": 8012,
  "TRANSACTION_POLICY_REJECTED": 8013,
  "OPERATION_JOURNAL_FAILED": 8014,
  "CONFIRMATION_REQUIREMENT_NOT_MET": 8015,
  "REORGANIZATION_DETECTED": 8016,
  "AMBIGUOUS_PAYMENT": 8017,
  "OPERATION_ID_CONFLICT": 8018,
  "REQUEST_SIZE_LIMIT_EXCEEDED": 9001,
  "RESPONSE_SIZE_LIMIT_EXCEEDED": 9002,
  "JSON_DEPTH_LIMIT_EXCEEDED": 9003,
  "NUMERIC_TOKEN_LIMIT_EXCEEDED": 9004,
  "BATCH_LIMIT_EXCEEDED": 9005,
  "QUEUE_LIMIT_EXCEEDED": 9006,
  "MEMORY_ALLOCATION_FAILED": 9007,
  "RESOURCE_LIMIT_EXCEEDED": 9008,
  "INTERNAL_ERROR": 9009,
  "UNIMPLEMENTED_FEATURE": 9010,
  "STORAGE_ERROR": 9011,
  "DEPENDENCY_UNAVAILABLE": 9012
} as const;
