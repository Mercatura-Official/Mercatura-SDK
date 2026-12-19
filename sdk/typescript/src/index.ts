// SPDX-License-Identifier: MIT
/** Importing the package performs no network, wallet, financial or native operation. */
export const SDK_VERSION = '1.0.0-dev' as const;
export const PINNED_CORE_VERSION = '1.0.4' as const;
export const PINNED_CORE_COMMIT = 'a2e485bfa85c621a9dbace3e6a587544ac3fafdd' as const;
export type {
  NetworkName, CapabilityState, QualificationState, ExecutionOutcome,
  ExactIntegerText, Hash256Text, TransactionId, WitnessTransactionId,
  BlockHash, GenesisHash, QualificationEvidence, OperationIdentity,
  OperationClaim, ExplicitFinancialAuthorization, ResourceBudget,
  BoundedPage, CancellationOptions,
} from './contracts.js';
