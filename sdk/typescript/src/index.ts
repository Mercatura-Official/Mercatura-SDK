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
export {RPCRequest,JSONRPCCodec} from './rpc-codec.js';
export type {JSONValue,RPCInput,RPCParameters,RPCResponse,CodecOptions} from './rpc-codec.js';
export {Endpoint,Credentials,StaticCredentials,CookieCredentials,EnvironmentCredentials,ApplicationCredentials} from './rpc-config.js';
export type {EndpointOptions,CredentialProvider} from './rpc-config.js';
export {HTTPTransport} from './rpc-transport.js';
export type {TransportResponse,RequestOptions,TransportConnection,ConnectionVerifier,Transport,TransportOptions} from './rpc-transport.js';
export {RPCClient,ConnectionState} from './rpc-client.js';
export type {CallOptions,ClientOptions,RPCInterface} from './rpc-client.js';
export {ChainInfo,NetworkInfo,BlockHeader,UTXOInfo,WalletInfo,WalletTransaction,hashIdentifier,hexBytes,MISSING,fieldValue} from './rpc-models.js';
export {TypedRPC,TypedCall,METHODS,ExecutionClass,Capability,RPCDomain,BlockHashRequest,BlockHeaderRequest,TxOutRequest} from './rpc-methods.js';
export type {RPCMethod} from './rpc-methods.js';
export {BlockchainClient,ChainObservation,ConfirmationObservation,DecodedBlock,EmissionInfo,HistoricalAvailability} from './blockchain.js';
export {UTXOClient,OutPoint,UTXOState,UTXOObservation,WalletUTXO,WalletUTXOCandidates,coinbaseMature,observationState} from './utxo.js';
export type {UTXOFilters} from './utxo.js';
export {Transaction,TransactionID,WitnessTransactionID,TransactionState,TransactionInput,TransactionOutput,DecodedOutput,SpentOutput,TransactionStatus,WireReader,decodeTransaction,serializeTransaction,orderedUnsigned,compact,vector,uint,transactionDigest,MAX_RAW_BYTES} from './transactions-wire.js';
export type {WireLimits} from './transactions-wire.js';
export {TransactionClient,FundedTransaction,SigningResult,PSBTResult,validatePSBT,verifyOrderedOutputs} from './transactions.js';
export type {FinancialOptions,FundingOptions} from './transactions.js';
export {SubmissionJournal,JournalStoragePolicy} from './submission-journal.js';
export type {JournalPolicyOptions,JournalEvidence} from './submission-journal.js';
export {WalletReadiness} from './wallet-readiness.js';
export {NativeLibrary,MasterSeed,SecretKey,PublicKey,WalletKey} from './native.js';
export type {NativeLoadOptions,NativeOperationOptions,NativeLockOptions,NativeExportOptions,NativeInfo,NativeWalletProfile,NativeKeyPair,PortableImport} from './native.js';
export {WalletKind,WalletIdentity} from './wallet-identity.js';
export {WalletStoragePolicy,StoragePolicy} from './storage-policy.js';
export type {WalletStoragePolicyOptions,StoragePolicyOptions,StorageStatus,WalletStorageStatus,ExchangeStorageStatus} from './storage-policy.js';
export {WalletDatabase} from './wallet-database.js';
export type {WalletDatabaseOptions,WalletKeyRecord,WalletAddressRecord,WalletVault} from './wallet-database.js';
export {ExchangeIdentity,Operation,OperationClaim as ExchangeOperationClaim} from './exchange-models.js';
export {SQLiteExchangeStore} from './exchange-store.js';
export {WalletSession,EncryptedWallet,custodyContext} from './wallet-custody.js';
export type {SessionOptions,SessionCreateOptions,SessionReadiness,EncryptedWalletOptions,EncryptedWalletCreateOptions} from './wallet-custody.js';
export {PublicKeyRecord,KeyManager} from './wallet-keys.js';
export {WalletAddress,AddressManager} from './wallet-addresses.js';
export {OutputObservation,StoredOutput,StoredOperation,WalletStateStore} from './wallet-state.js';
export type {OutputState,OperationState,PageOptions,TransactionObservationOptions} from './wallet-state.js';
export{ProviderPolicy,ProviderStatus,BlockCursor,Availability,BlockData,CoreBlockchainProvider}from'./wallet-provider.js';
export type{HeaderPage,TransactionEvidence,PreviousOutputEvidence,MempoolSnapshot,BlockchainProvider}from'./wallet-provider.js';
export{SyncPolicy,WalletSynchronizer}from'./wallet-sync.js';
export type{SyncProgress,BalanceSnapshot}from'./wallet-sync.js';
export{SelectionPolicy,SelectionPlan,InputReservation,WalletCoinSelector}from'./wallet-selection.js';
export type{SelectionStrategy,SelectionOptions}from'./wallet-selection.js';
export{TransactionResources,UnsignedStandardTransaction,constructStandard,standardAuthDigest,standardContext,STANDARD_CONTEXT}from'./transactions-independent.js';
export type{ConstructStandardOptions}from'./transactions-independent.js';
export{DEFAULT_DUST_RATE,dustThreshold,FundingPreview,fundStandard,verifySignedFees,WalletFeePlanner}from'./wallet-fees.js';
export type{FundStandardOptions}from'./wallet-fees.js';
export{ApprovedConstruction,WalletSigningStore}from'./wallet-signing-store.js';
export{SignedPayment,StandardWalletSigner}from'./wallet-signing.js';
export{StandardPSBT,verifyPSBTSignatures,PSBT_PUBLIC_KEY,PSBT_SIGNATURE,MAX_PSBT_BYTES}from'./transactions-psbt.js';
export type{PSBTEntry,PSBTMap}from'./transactions-psbt.js';
export{PSBTApproval,preparePSBT,WalletPSBT}from'./wallet-psbt.js';
export{WalletSubmitter}from'./wallet-submission.js';
export type{SubmissionStatus}from'./wallet-submission.js';
export{BackupPolicy,createBackup,restoreBackup,backupFreshness}from'./wallet-backup.js';
export type{BackupReceipt,CreateBackupOptions,RestoreBackupOptions}from'./wallet-backup.js';
export{WalletRecovery}from'./wallet-recovery.js';
export type{RecoveryProgress,WalletRecoveryOptions}from'./wallet-recovery.js';
export{exportSeedRecord,exportPrivateRecord,restorePortable}from'./wallet-portable.js';
export type{RestorePortableOptions}from'./wallet-portable.js';
export{FeeQuote as ExchangeFeeQuote,FeeMeasurement,FeeManager,measureAuthorization,compareFeeOutcomes}from'./fees.js';
export type{AuthorizationMeasurement,FeeQuoteOptions}from'./fees.js';
