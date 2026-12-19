// SPDX-License-Identifier: MIT
/** Representation contracts. Identifiers never grant financial authorization. */
export type NetworkName = 'mainnet' | 'testnet' | 'signet' | 'regtest';
export type CapabilityState = 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN';
export type QualificationState = 'NOT_TESTED' | 'IN_PROGRESS' | 'QUALIFIED' | 'QUALIFIED_WITH_RESTRICTIONS' | 'INCOMPATIBLE';
export type ExecutionOutcome = 'NOT_SUBMITTED' | 'REJECTED' | 'COMPLETED' | 'RPC_ERROR' | 'AMBIGUOUS';
export type ExactIntegerText = string & {readonly __exactIntegerText: unique symbol};
export type Hash256Text = string & {readonly __hash256: unique symbol};
export type TransactionId = Hash256Text & {readonly __transactionId: unique symbol};
export type WitnessTransactionId = Hash256Text & {readonly __witnessTransactionId: unique symbol};
export type BlockHash = Hash256Text & {readonly __blockHash: unique symbol};
export type GenesisHash = Hash256Text & {readonly __genesisHash: unique symbol};
export interface QualificationEvidence {
  readonly state: QualificationState;
  readonly scope: string;
  readonly sourceCommit: string;
  readonly evidenceReferences: readonly string[];
}
export interface OperationIdentity {
  readonly instanceId: string;
  readonly operationId: string;
  readonly genesisHash: GenesisHash;
}
export interface OperationClaim extends OperationIdentity {
  readonly claimToken: string;
}
export interface ExplicitFinancialAuthorization {
  readonly authorize: true;
  readonly spendingPolicyId: string;
  readonly approvalEvidence: unknown;
}
export interface ResourceBudget {
  readonly maximumRows: number;
  readonly maximumBytes: number;
  readonly deadlineMilliseconds: number;
}
export interface BoundedPage<T, Cursor> {
  readonly records: readonly T[];
  readonly next: Cursor | null;
  readonly complete: boolean;
}
export interface CancellationOptions {
  readonly signal?: AbortSignal;
}
