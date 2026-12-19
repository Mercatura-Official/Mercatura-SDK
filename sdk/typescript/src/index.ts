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
export {Amount,SignedAmount,ExactDecimal,FeeRate,FeeSize,FeeQuote,FeeLimits,Balance,MAX_MONEY,rpcUnits,checkedTotal,transactionBalance,historicalTotal,authorizationWitnessSize,authorizationCost} from './amounts.js';
export {NetworkParameters,networkParameters,PROTOCOL,PROTOCOL_VERSION,CURRENT_TRANSACTION_VERSION} from './network.js';
export type {NetworkOptions} from './network.js';
export {Address,ScriptPubKey,recognizeAddress} from './addresses.js';
export type {AddressKind} from './addresses.js';
export {MercaturaError,TransportError,HTTPError,AuthenticationError,SecurityError,ProtocolError,ValidationError,CompatibilityError,WalletError,RecoveryError,CryptographyError,FinancialSafetyError,ResourceError,InternalError,CoreRPCError,ExecutionState,ErrorCode,REGISTRY} from './errors.js';
export type {ErrorOptions,ErrorRecord,RegistryEntry} from './errors.js';
