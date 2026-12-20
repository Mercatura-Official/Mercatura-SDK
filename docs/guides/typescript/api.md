# TypeScript public API reference

Generated from exact compiler declarations and actual controlled package root. Names
are case-sensitive. ESM and CommonJS declarations are checked equal. Use `bigint`
for exact financial integers. See [configuration](operations.md), [wallets](wallets.md),
[exchange](exchange.md), [merchant](merchant.md) and [webhooks](webhooks.md) for
required ownership, readiness and explicit authorization. Private/protected members
retain their compiler access restrictions; aliases show the original declaration.

MercaWeave requires eligible shared authorization within approved custody. Actual
input structure determines size, fee, storage and congestion benefits; savings are
not universal. Configure policies and preserve group distribution, retirement,
backup and recovery evidence. Standard PQ remains the separate-authorization
alternative. No guaranteed finality or unrestricted production claim is made.

`SDK9_PUBLIC_SIGNATURES.json` records558 actual root exports:378 runtime values
and180 type-only exports. `SDK9_API_INVENTORY.json` retains all emitted supporting
module declarations. Package exports permit the root only; internal helpers are
not supported entry points. The exact blocks below retain referenced local module
type names; follow the shipped declaration files for their imports and definitions.

## AccountingOperation

Runtime export; source: `exchange-accounting.ts`.

```ts
export declare class AccountingOperation {
    readonly operationId: string;
    readonly kind: string;
    readonly state: string;
    readonly details: FinancialRecord['details'];
    readonly receipt: FinancialRecord['receipt'];
    readonly networkFee: Amount;
    readonly customerCharge: Amount;
    constructor(operationId: string, kind: string, state: string, record: FinancialRecord);
    static fromRecord(record: FinancialRecord): AccountingOperation;
}
```

## AccountingService

Runtime export; source: `exchange-accounting.ts`.

```ts
export declare class AccountingService {
    #private;
    readonly engine: SettlementEngine;
    readonly monitor: DepositMonitor;
    readonly registry: DepositMonitor['registry'];
    readonly store: DepositMonitor['store'];
    readonly instance: string;
    readonly alias: string;
    constructor(engine: SettlementEngine);
    reconcile(options?: CallOptions & {
        readonly maximumRows?: number;
    }): Promise<ReconciliationReport>;
    requireReady(options?: CallOptions): Promise<ReconciliationReport>;
    requestCredit(txid: string, vout: bigint, options: CallOptions & {
        readonly operationId: string;
        readonly authorize: true;
    }): Promise<AccountingOperation>;
    recordCreditReceipt(operationId: string, options: CallOptions & {
        readonly receiptId: string;
        readonly amount: Amount;
        readonly authorize: true;
    }): Promise<AccountingOperation>;
    recordCreditReversalReceipt(operationId: string, options: {
        readonly receiptId: string;
        readonly amount: Amount;
        readonly authorize: true;
    }): AccountingOperation;
    registerWithdrawal(operationId: string, options: CallOptions & {
        readonly walletAlias: string;
        readonly destination: Address;
        readonly amount: Amount;
        readonly maximumNetworkFee: Amount;
        readonly customerCharge?: Amount;
        readonly authorize: true;
    }): Promise<AccountingOperation>;
    fees(operationId: string): Readonly<Record<string, RPCInput>>;
    subscribe(consumer: string): void;
    events(consumer: string, limit?: number): readonly ExchangeEvent[];
    acknowledge(consumer: string, eventId: string): void;
    acknowledgeBatch(consumer: string, eventIds: readonly string[]): void;
}
```

## Address

Runtime export; source: `addresses.ts`.

```ts
export declare class Address {
    #private;
    readonly network: NetworkParameters;
    readonly witnessVersion: number;
    constructor(network: NetworkParameters, witnessVersion: number, program: Uint8Array);
    get program(): Uint8Array;
    get kind(): AddressKind;
    get text(): string;
    toString(): string;
    get scriptPubKey(): Uint8Array;
    static parse(text: string, network: NetworkParameters): Address;
    equals(other: unknown): boolean;
}
```

## AddressAllocation

Runtime export; source: `exchange-addresses.ts`.

```ts
export declare class AddressAllocation {
    readonly allocationId: string;
    readonly customerId: string | null;
    readonly walletAlias: string;
    readonly policy: ExchangeAddressPolicy;
    readonly groupInfo: JSONValue;
    constructor(allocationId: string, customerId: string | null, walletAlias: string, policy: ExchangeAddressPolicy, address: Address, groupInfo: JSONValue);
    get address(): Address;
}
```

## AddressAllocator

Runtime export; source: `exchange-addresses.ts`.

```ts
export declare class AddressAllocator {
    #private;
    readonly registry: WalletRegistry;
    readonly exchange: WalletRegistry['exchange'];
    readonly store: WalletRegistry['store'];
    readonly instance: string;
    constructor(registry: WalletRegistry);
    allocate(customerId: string | null, alias: string, options: AllocateAddressOptions): Promise<AddressAllocation>;
    reconcile(operationId: string, options: CallOptions & {
        readonly backupPath: string;
        readonly authorize: true;
    }): Promise<AddressAllocation | null>;
    preallocate(alias: string, options: CallOptions & {
        readonly policy: ExchangeAddressPolicy;
        readonly operationId: string;
        readonly count: number;
        readonly backupDirectory: string;
        readonly authorize: true;
    }): Promise<readonly string[]>;
}
```

## AddressClient

Runtime export; source: `address-client.ts`.

```ts
export declare class AddressClient {
    #private;
    constructor(rpc: RPCInterface);
    validate(address: Address, options?: CallOptions): Promise<AddressObservation>;
}
```

## AddressKind

Type-only export; source: `addresses.ts`.

```ts
export type AddressKind = 'STANDARD_PQ' | 'MERCAWEAVE' | 'UNKNOWN';
```

## AddressManager

Runtime export; source: `wallet-addresses.ts`.

```ts
export declare class AddressManager {
    #private;
    constructor(database: WalletDatabase, options?: {
        readonly wallet?: EncryptedWallet;
    });
    allocate(operation: string, options?: NativeOperationOptions & {
        readonly account?: number;
        readonly branch?: 0 | 1;
    }): Promise<WalletAddress>;
    allocateImported(operation: string, key: PublicKeyRecord): Promise<WalletAddress>;
    watch(operation: string, address: Address, options: {
        readonly authorize: true;
    }): WalletAddress;
    destination(text: string): Address;
    page(options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly WalletAddress[];
    lookup(script: Uint8Array): WalletAddress | null;
}
```

## AddressObservation

Runtime export; source: `address-client.ts`.

```ts
export declare class AddressObservation {
    readonly address: Address;
    readonly syntaxValid: boolean;
    readonly coreValid: boolean;
    readonly owned: boolean | null;
    readonly spendable: boolean | null;
    constructor(address: Address, syntaxValid: boolean, coreValid: boolean, owned?: boolean | null, spendable?: boolean | null);
}
```

## AllocateAddressOptions

Type-only export; source: `exchange-addresses.ts`.

```ts
export interface AllocateAddressOptions extends CallOptions {
    readonly policy: ExchangeAddressPolicy;
    readonly operationId: string;
    readonly backupPath: string;
    readonly authorize: true;
    readonly rotate?: boolean;
    readonly usePreallocated?: boolean;
}
```

## allocateNetworkFee

Runtime export; source: `exchange-fee-policy.ts`.

```ts
export declare function allocateNetworkFee(total: Amount, members: readonly NetworkFeeMember[], method?: 'equal' | 'proportional'): ReadonlyMap<string, Amount>;
```

## AllocationRecord

Type-only export; source: `exchange-store-addresses.ts`.

```ts
export interface AllocationRecord {
    readonly id: string;
    readonly alias: string;
    readonly customer: string | null;
    readonly policy: ExchangeAddressPolicy;
    readonly label: string;
    readonly state: 'RESERVED' | 'GENERATED' | 'READY';
    readonly genesis: string;
    readonly script: string | null;
    readonly address: string | null;
    readonly groups: JSONValue;
    readonly backup: JSONValue;
}
```

## AllocationRequest

Type-only export; source: `exchange-store-addresses.ts`.

```ts
export interface AllocationRequest {
    readonly kind: 'allocation';
    readonly alias: string;
    readonly customer: string | null;
    readonly policy: ExchangeAddressPolicy;
    readonly rotate: boolean;
    readonly use_preallocated: boolean;
    readonly node: string;
}
```

## Amount

Runtime export; source: `amounts.ts`.

```ts
export declare class Amount extends ExactAmount {
    constructor(units: bigint);
    static parse(text: string): Amount;
    static fromRpc(value: string | ExactDecimal | bigint): Amount;
}
```

## ApplicationCredentials

Runtime export; source: `rpc-config.ts`.

```ts
export declare class ApplicationCredentials implements CredentialProvider {
    #private;
    constructor(callback: () => Credentials | Promise<Credentials>);
    getCredentials(): Promise<Credentials>;
    toJSON(): string;
    [inspectSymbol](): string;
}
```

## ApprovedConstruction

Runtime export; source: `wallet-signing-store.ts`.

```ts
export declare class ApprovedConstruction {
    #private;
    readonly operation: string;
    readonly claim: string | null;
    readonly operationVersion: bigint;
    readonly state: OperationState;
    readonly request: Readonly<Record<string, JSONValue>>;
    constructor(operation: string, claim: string | null, operationVersion: bigint, state: OperationState, raw: Uint8Array, request: Readonly<Record<string, JSONValue>>);
    get raw(): Uint8Array;
}
```

## attachGroupSignatures

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function attachGroupSignatures(prepared: UnsignedGroupTransaction, signatures: readonly Uint8Array[], options?: {
    readonly standardWitnesses?: readonly (readonly Uint8Array[] | null)[];
    readonly resources?: TransactionResources;
}): Uint8Array;
```

## AuthenticationError

Runtime export; source: `errors.ts`.

```ts
export declare class AuthenticationError extends HTTPError {
}
```

## authorizationCost

Runtime export; source: `amounts.ts`.

```ts
export declare function authorizationCost(pq: number | bigint, groups: number | bigint, grouped: number | bigint): bigint;
```

## AuthorizationGroup

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare class AuthorizationGroup {
    #private;
    readonly anchor: number;
    readonly members: readonly GroupMember[];
    constructor(anchor: number, publicKey: Uint8Array, members: readonly GroupMember[]);
    get publicKey(): Uint8Array;
}
```

## AuthorizationMeasurement

Type-only export; source: `fees.ts`.

```ts
export interface AuthorizationMeasurement {
    readonly pqInputs: bigint;
    readonly mercaWeaveInputs: bigint;
    readonly authorizationGroups: bigint;
    readonly signatures: bigint;
    readonly authorizationWitnessBytes: bigint;
    readonly verificationCost: bigint;
    readonly serializedBytes: bigint;
    readonly cryptographicAuthority: string;
}
```

## authorizationWitnessSize

Runtime export; source: `amounts.ts`.

```ts
export declare function authorizationWitnessSize(pq: number | bigint, groups: number | bigint, grouped: number | bigint): bigint;
```

## Availability

Runtime export; source: `wallet-provider.ts`.

```ts
export declare enum Availability {
    PRESENT = "PRESENT",
    UNKNOWN = "UNKNOWN",
    ABSENT = "ABSENT"
}
```

## BackupEvidence

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class BackupEvidence {
    readonly status: 'COPY_REPORTED' | 'HASH_VERIFIED';
    readonly digest: string | null;
    readonly bytesVerified: bigint;
    constructor(status: 'COPY_REPORTED' | 'HASH_VERIFIED', digest?: string | null, bytesVerified?: bigint);
}
```

## backupFreshness

Runtime export; source: `wallet-backup.ts`.

```ts
export declare function backupFreshness(database: WalletDatabase): 'UNKNOWN' | 'CURRENT' | 'STALE';
```

## BackupPolicy

Runtime export; source: `wallet-backup.ts`.

```ts
export declare class BackupPolicy {
    readonly chunkBytes: number;
    readonly maximumSnapshotBytes: bigint;
    readonly maximumSeconds: number;
    readonly copyPages: number;
    readonly minimumFreeBytes: bigint;
    constructor(options?: {
        readonly chunkBytes?: number;
        readonly maximumSnapshotBytes?: bigint;
        readonly maximumSeconds?: number;
        readonly copyPages?: number;
        readonly minimumFreeBytes?: bigint;
    });
}
```

## BackupReceipt

Type-only export; source: `wallet-backup.ts`.

```ts
export interface BackupReceipt {
    readonly backupId: string;
    readonly category: 'FULL_ENCRYPTED_WALLET' | 'WATCH_ONLY';
    readonly path: string;
    readonly snapshotBytes: bigint;
    readonly sha256: string;
}
```

## BackupVerifier

Type-only export; source: `exchange-wallets.ts`.

```ts
export interface BackupVerifier {
    preflight(nodePath: string, options?: CallOptions): void | Promise<void>;
    verify(nodePath: string, options?: CallOptions): BackupEvidence | Promise<BackupEvidence>;
}
```

## Balance

Runtime export; source: `amounts.ts`.

```ts
export declare class Balance {
    readonly inputTotal: Amount;
    readonly outputTotal: Amount;
    readonly fee: Amount;
    constructor(inputTotal: Amount, outputTotal: Amount, fee: Amount);
}
```

## BalanceSnapshot

Type-only export; source: `wallet-sync.ts`.

```ts
export interface BalanceSnapshot {
    readonly confirmed: bigint;
    readonly unconfirmed: bigint;
    readonly immature: bigint;
    readonly unknown: bigint;
    readonly conflicted: bigint;
    readonly reserved: bigint;
    readonly available: bigint | null;
    readonly height: bigint;
    readonly blockHash: string | null;
    readonly completeAtAnchor: boolean;
}
```

## BatchPolicy

Runtime export; source: `exchange-batches.ts`.

```ts
export declare class BatchPolicy {
    readonly maximumSize: number;
    readonly intervalSeconds: number;
    readonly maximumSerializedBytes: number;
    readonly maximumVerificationCost: number;
    readonly maximumWeight: number;
    constructor(options?: {
        readonly maximumSize?: number;
        readonly intervalSeconds?: number;
        readonly maximumSerializedBytes?: number;
        readonly maximumVerificationCost?: number;
        readonly maximumWeight?: number;
    });
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## BatchWithdrawalService

Runtime export; source: `exchange-batches.ts`.

```ts
export declare class BatchWithdrawalService extends WithdrawalService {
    #private;
    constructor(registry: WalletRegistry, options: {
        readonly accounting: AccountingService;
        readonly policy?: BatchPolicy;
        readonly limits?: WithdrawalLimits;
        readonly approvalPolicy?: ExternalApprovalPolicy;
    });
    get policy(): BatchPolicy;
    protected wallet(row: Readonly<{
        operation_id: string | null;
        approved: WithdrawalRecord['approved'];
        inputs: WithdrawalRecord['inputs'];
    }>, options?: CallOptions & {
        readonly spending?: boolean;
    }): Promise<TransactionClient>;
    reconfigure(policy: BatchPolicy, options: {
        readonly operationId: string;
        readonly authorize: true;
    }): void;
    enqueue(operationId: string, options: {
        readonly urgent?: boolean;
        readonly authorize: true;
    }): void;
    preview(options?: {
        readonly now?: bigint;
        readonly maximumSize?: number;
    }): readonly (readonly string[])[];
    authorizeBatch(batchId: string, operationIds: readonly string[], options: CallOptions & {
        readonly feeLimits: FeeLimits;
        readonly approvalEvidence?: RPCInput;
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    reserve(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    protected signedLimits(row: WithdrawalRecord, transaction: Transaction): void;
    validate(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    broadcast(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    members(batchId: string): readonly WithdrawalObservation[];
}
```

## BlockchainClient

Runtime export; source: `blockchain.ts`.

```ts
export declare class BlockchainClient {
    #private;
    constructor(rpc: RPCInterface);
    info(): Promise<ChainInfo>;
    height(): Promise<bigint>;
    bestBlockHash(): Promise<string>;
    blockHash(height: bigint): Promise<string>;
    header(blockHash: string): Promise<BlockHeader>;
    networkInfo(): Promise<NetworkInfo>;
    observation(): Promise<ChainObservation>;
    historicalAvailability(height: bigint): Promise<readonly [HistoricalAvailability, ChainObservation]>;
    block(blockHash: string, options: {
        readonly verbosity: 0;
    }): Promise<Uint8Array>;
    block(blockHash: string, options: {
        readonly verbosity: 1 | 2 | 3;
    }): Promise<DecodedBlock>;
    blockStatistics(blockHash: string, fields?: readonly string[]): Promise<Readonly<Record<string, JSONValue>>>;
    confirmations(blockHash: string): Promise<ConfirmationObservation>;
    isActive(blockHash: string): Promise<boolean>;
    difficulty(): Promise<ExactDecimal>;
    chainwork(): Promise<bigint>;
    peers(): Promise<readonly Readonly<Record<string, JSONValue>>[]>;
    mempool(): Promise<Readonly<Record<string, JSONValue>>>;
    mining(): Promise<Readonly<Record<string, JSONValue>>>;
    activations(): Promise<Readonly<Record<string, JSONValue>>>;
    emission(): Promise<EmissionInfo>;
    capacity(height: bigint): bigint;
    nativeActivations(height: bigint): Readonly<Record<string, JSONValue>>;
    iterBlockHashes(start: bigint, stop: bigint, options?: {
        readonly maximumBlocks?: number;
        readonly signal?: AbortSignal;
    }): AsyncGenerator<readonly [bigint, string]>;
}
```

## BlockchainProvider

Type-only export; source: `wallet-provider.ts`.

```ts
export interface BlockchainProvider {
    readonly network: NetworkParameters;
    status(options?: CallOptions): Promise<ProviderStatus>;
    header(hash: string, options?: CallOptions): Promise<BlockHeader>;
    blockHash(height: bigint, options?: CallOptions): Promise<string>;
    block(hash: string, options?: CallOptions): Promise<BlockData>;
    headerPage(cursor?: BlockCursor, options?: CallOptions & {
        readonly limit?: number;
    }): Promise<HeaderPage>;
    transaction(txid: string, options?: CallOptions & {
        readonly blockHash?: string;
    }): Promise<TransactionEvidence>;
    previousOutput(outpoint: OutPoint, options?: CallOptions & {
        readonly blockHash?: string;
    }): Promise<PreviousOutputEvidence>;
    unspent(outpoint: OutPoint, options?: CallOptions): Promise<UTXOObservation>;
    mempoolSnapshot(options?: CallOptions & {
        readonly maximumTransactions?: number;
    }): Promise<MempoolSnapshot>;
}
```

## BlockCursor

Runtime export; source: `wallet-provider.ts`.

```ts
export declare class BlockCursor {
    readonly network: NetworkParameters;
    readonly height: bigint;
    readonly blockHash: string;
    constructor(network: NetworkParameters, height: bigint, blockHash: string);
    equals(v: unknown): boolean;
}
```

## BlockData

Runtime export; source: `wallet-provider.ts`.

```ts
export declare class BlockData {
    #private;
    readonly header: BlockHeader;
    constructor(header: BlockHeader, transactions: readonly JSONValue[]);
    get transactionCount(): number;
    transaction(index: number): Transaction;
}
```

## BlockHash

Type-only export; source: `contracts.ts`.

```ts
export type BlockHash = Hash256Text & {
    readonly __blockHash: unique symbol;
};
```

## BlockHashRequest

Runtime export; source: `rpc-methods.ts`.

```ts
export declare class BlockHashRequest {
    readonly height: bigint;
    constructor(height: bigint);
    toRpc(): RPCRequest;
}
```

## BlockHeader

Runtime export; source: `rpc-models.ts`.

```ts
export declare class BlockHeader {
    readonly blockHash: string;
    readonly confirmations: bigint;
    readonly height: bigint;
    readonly previousBlockHash: string | null;
    readonly nextBlockHash: string | null;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): BlockHeader;
}
```

## BlockHeaderRequest

Runtime export; source: `rpc-methods.ts`.

```ts
export declare class BlockHeaderRequest {
    readonly blockHash: string;
    constructor(blockHash: string);
    toRpc(): RPCRequest;
}
```

## BoundedPage

Type-only export; source: `contracts.ts`.

```ts
export interface BoundedPage<T, Cursor> {
    readonly records: readonly T[];
    readonly next: Cursor | null;
    readonly complete: boolean;
}
```

## CallOptions

Type-only export; source: `rpc-client.ts`.

```ts
export interface CallOptions {
    readonly authorizeMutation?: boolean;
    readonly timeoutMs?: number;
    readonly signal?: AbortSignal;
}
```

## CancellationOptions

Type-only export; source: `contracts.ts`.

```ts
export interface CancellationOptions {
    readonly signal?: AbortSignal;
}
```

## Capability

Runtime export; source: `rpc-methods.ts`.

```ts
export declare enum Capability {
    AVAILABLE = "AVAILABLE",
    UNAVAILABLE = "UNAVAILABLE",
    UNSUPPORTED = "UNSUPPORTED",
    UNKNOWN = "UNKNOWN"
}
```

## CapabilityState

Type-only export; source: `contracts.ts`.

```ts
export type CapabilityState = 'AVAILABLE' | 'UNAVAILABLE' | 'UNKNOWN';
```

## ChainInfo

Runtime export; source: `rpc-models.ts`.

```ts
export declare class ChainInfo {
    readonly chain: string;
    readonly blocks: bigint;
    readonly headers: bigint;
    readonly bestBlockHash: string;
    readonly initialBlockDownload: boolean;
    readonly pruned: boolean;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): ChainInfo;
}
```

## ChainObservation

Runtime export; source: `blockchain.ts`.

```ts
export declare class ChainObservation {
    readonly bestBlockHash: string;
    readonly height: bigint;
    readonly headers: bigint;
    readonly initialBlockDownload: boolean;
    readonly verificationProgress: ExactDecimal;
    readonly chainwork: bigint;
    readonly difficulty: ExactDecimal;
    readonly pruned: boolean;
    readonly pruneHeight: bigint | null;
    constructor(bestBlockHash: string, height: bigint, headers: bigint, initialBlockDownload: boolean, verificationProgress: ExactDecimal, chainwork: bigint, difficulty: ExactDecimal, pruned: boolean, pruneHeight: bigint | null);
    get synchronized(): boolean;
}
```

## chargeSummary

Runtime export; source: `exchange-fee-policy.ts`.

```ts
export declare function chargeSummary(withdrawal: import('./exchange-store-withdrawals.js').WithdrawalRecord, financial: import('./exchange-store-financial.js').FinancialRecord, options?: {
    readonly estimatedFee?: bigint | null;
}): Readonly<Record<string, RPCInput>>;
```

## checkedTotal

Runtime export; source: `amounts.ts`.

```ts
export declare function checkedTotal(values: Iterable<Amount>, limit?: number): Amount;
```

## CheckpointStore

Type-only export; source: `event-store.ts`.

```ts
export interface CheckpointStore {
    readonly identity: Readonly<Record<string, JSONValue>>;
    readonly checkpoint: EventCheckpoint | null;
    snapshot(): readonly [bigint, EventState];
    commit(revision: bigint, state: EventState, events: readonly (readonly [string, Readonly<Record<string, RPCInput>>])[]): void;
    markRequired(): void;
    subscribe(subscriptionId: string): void;
    read(subscriptionId: string, limit?: number): readonly DurableEvent[];
    acknowledge(subscriptionId: string, sequence: string): void;
    closeSubscription(subscriptionId: string): void;
    deliveryFailed(subscriptionId: string, sequence: string): void;
}
```

## ClientOptions

Type-only export; source: `rpc-client.ts`.

```ts
export interface ClientOptions {
    readonly transport?: Transport;
    readonly timeoutMs?: number;
    readonly maximumRetries?: number;
    readonly maxResponseBytes?: number;
    readonly transportOptions?: TransportOptions;
}
```

## CodecOptions

Type-only export; source: `rpc-codec.ts`.

```ts
export interface CodecOptions {
    readonly requestLimit?: number;
    readonly responseLimit?: number;
    readonly depthLimit?: number;
    readonly numericLimit?: number;
    readonly batchLimit?: number;
    readonly allowLargeResponse?: boolean;
}
```

## coinbaseMature

Runtime export; source: `utxo.ts`.

```ts
export declare function coinbaseMature(createdHeight: bigint, candidateSpendHeight: bigint): boolean;
```

## compact

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function compact(value: bigint): Uint8Array;
```

## compareFeeOutcomes

Runtime export; source: `fees.ts`.

```ts
export declare function compareFeeOutcomes(standard: FeeQuote | FeeMeasurement, grouped: FeeQuote | FeeMeasurement): Readonly<{
    scope: string;
    serializedByteSavings: bigint;
    verificationCostSavings: bigint;
    networkFeeSavingsUnits: bigint;
    guaranteedFutureSavings: false;
}>;
```

## compareGroupCosts

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare function compareGroupCosts(prepared: UnsignedGroupTransaction | UnsignedStandardTransaction, rate: FeeRate, options?: {
    readonly observedRaw?: Uint8Array;
    readonly resources?: TransactionResources;
}): GroupCostComparison;
```

## CompatibilityError

Runtime export; source: `errors.ts`.

```ts
export declare class CompatibilityError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## ConfiguredOfflineVerifier

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class ConfiguredOfflineVerifier implements OfflineCustodyVerifier {
    readonly expected: string;
    readonly operator: string;
    readonly recovery: string;
    constructor(expectedDigest: string, options: {
        readonly operatorId: string;
        readonly recoveryTestId: string;
        readonly assertOfflineIsolationVerified: true;
    });
    verify(manifest: OfflineCustodyManifest): Readonly<Record<string, RPCInput>>;
}
```

## ConfirmationObservation

Runtime export; source: `blockchain.ts`.

```ts
export declare class ConfirmationObservation {
    readonly blockHash: string;
    readonly blockHeight: bigint;
    readonly tipHash: string;
    readonly tipHeight: bigint;
    readonly active: boolean;
    readonly confirmations: bigint;
    readonly source = "core_rpc_multi_call_checked";
    readonly atomic = false;
    constructor(blockHash: string, blockHeight: bigint, tipHash: string, tipHeight: bigint, active: boolean, confirmations: bigint);
}
```

## ConfirmationPolicy

Runtime export; source: `exchange-settlement.ts`.

```ts
export declare class ConfirmationPolicy {
    readonly confirmations: number;
    readonly tiers: readonly ConfirmationTier[];
    readonly minimumDeposit: Amount;
    constructor(options?: {
        readonly confirmations?: number;
        readonly tiers?: readonly ConfirmationTier[];
        readonly minimumDeposit?: Amount;
    });
    toRecord(): Readonly<Record<string, RPCInput>>;
    required(amount: Amount, options?: {
        readonly coinbase?: boolean;
    }): number;
    evaluate(amount: Amount, observation: DepositObservation, options?: {
        readonly coinbase?: boolean;
        readonly accountingReady?: boolean;
    }): SettlementEvaluation;
}
```

## ConfirmationTier

Runtime export; source: `exchange-settlement.ts`.

```ts
export declare class ConfirmationTier {
    readonly minimumAmount: Amount;
    readonly confirmations: number;
    constructor(minimumAmount: Amount, confirmations: number);
}
```

## ConnectionState

Runtime export; source: `rpc-client.ts`.

```ts
export declare enum ConnectionState {
    DISCONNECTED = "DISCONNECTED",
    CONNECTING = "CONNECTING",
    VERIFYING = "VERIFYING",
    READY = "READY",
    DEGRADED = "DEGRADED",
    CLOSED = "CLOSED"
}
```

## ConnectionVerifier

Type-only export; source: `rpc-transport.ts`.

```ts
export type ConnectionVerifier = (connection: TransportConnection, deadline: number, signal: AbortSignal | undefined) => Promise<void>;
```

## ConsolidationAuthorization

Type-only export; source: `exchange-consolidation.ts`.

```ts
export interface ConsolidationAuthorization extends CallOptions {
    readonly preview: ConsolidationPreview;
    readonly feeLimits: FeeLimits;
    readonly approvalEvidence?: RPCInput;
    readonly notBefore?: bigint;
    readonly authorize: true;
}
```

## ConsolidationPlanner

Runtime export; source: `exchange-consolidation.ts`.

```ts
export declare class ConsolidationPlanner {
    readonly registry: WalletRegistry;
    readonly source: string;
    readonly target: string;
    readonly policy: ConsolidationPolicy;
    constructor(registry: WalletRegistry, source: string, target: string, options?: {
        readonly policy?: ConsolidationPolicy;
    });
    preview(options: CallOptions & {
        readonly rate: FeeRate;
        readonly feeLimits: FeeLimits;
    }): Promise<ConsolidationPreview | null>;
}
```

## ConsolidationPolicy

Runtime export; source: `exchange-consolidation.ts`.

```ts
export declare class ConsolidationPolicy {
    readonly minimumInputs: number;
    readonly maximumInputs: number;
    readonly minimumEligibleBalance: Amount;
    readonly minimumOutput: Amount;
    readonly intervalSeconds: number;
    readonly maximumSerializedBytes: number;
    readonly maximumWeight: number;
    readonly maximumVerificationCost: number;
    readonly automaticSweeping: boolean;
    constructor(options?: {
        readonly minimumInputs?: number;
        readonly maximumInputs?: number;
        readonly minimumEligibleBalance?: Amount;
        readonly minimumOutput?: Amount;
        readonly intervalSeconds?: number;
        readonly maximumSerializedBytes?: number;
        readonly maximumWeight?: number;
        readonly maximumVerificationCost?: number;
        readonly automaticSweeping?: boolean;
    });
}
```

## ConsolidationPreview

Runtime export; source: `exchange-consolidation.ts`.

```ts
export declare class ConsolidationPreview {
    readonly sourceAlias: string;
    readonly targetAlias: string;
    readonly observedTip: string;
    readonly destination: Address;
    readonly inputTotal: Amount;
    readonly estimatedFee: Amount;
    readonly estimatedReceive: Amount;
    readonly financialAuthorization = false;
    readonly reservationCreated = false;
    readonly inputs: readonly WithdrawalInput[];
    readonly estimates: Readonly<Record<string, RPCInput>>;
    constructor(sourceAlias: string, targetAlias: string, observedTip: string, destination: Address, inputs: readonly WithdrawalInput[], inputTotal: Amount, estimatedFee: Amount, estimatedReceive: Amount, estimates: Readonly<Record<string, RPCInput>>);
}
```

## ConsolidationService

Runtime export; source: `exchange-consolidation.ts`.

```ts
export declare class ConsolidationService {
    #private;
    readonly planner: ConsolidationPlanner;
    readonly policy: ConsolidationPolicy;
    constructor(registry: WalletRegistry, options: ConsolidationServiceOptions);
    authorize(operationId: string, options: ConsolidationAuthorization): Promise<WithdrawalObservation>;
    claim(operationId: string, options?: CallOptions): Promise<OperationClaim>;
    reserve(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    construct(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    fund(claim: OperationClaim, options: CallOptions & {
        readonly rate: FeeRate;
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    sign(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    validate(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    broadcast(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    reconcile(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    recoverSubmission(operationId: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    cancel(claim: OperationClaim, options: {
        readonly authorize: true;
    }): WithdrawalObservation;
    due(options?: {
        readonly limit?: number;
    }): readonly string[];
    runScheduled(operationId: string, options: CallOptions & {
        readonly rate: FeeRate;
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
}
```

## ConsolidationServiceOptions

Type-only export; source: `exchange-consolidation.ts`.

```ts
export interface ConsolidationServiceOptions {
    readonly accounting: AccountingService;
    readonly targetAccounting: AccountingService;
    readonly policy?: ConsolidationPolicy;
    readonly limits?: WithdrawalLimits;
    readonly approvalPolicy?: ExternalApprovalPolicy;
}
```

## constructGrouped

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function constructGrouped(native: NativeLibrary, network: NetworkParameters, inputs: readonly TransactionInput[], recipients: readonly TransactionOutput[], options: ConstructGroupedOptions): Promise<UnsignedGroupTransaction>;
```

## ConstructGroupedOptions

Type-only export; source: `transactions-mercaweave.ts`.

```ts
export interface ConstructGroupedOptions extends ConstructStandardOptions, NativeOperationOptions {
    readonly spentOutputs: readonly SpentOutput[];
    readonly members: readonly GroupMember[];
    readonly candidateHeight: bigint;
}
```

## constructStandard

Runtime export; source: `transactions-independent.ts`.

```ts
export declare function constructStandard(network: NetworkParameters, inputs: readonly TransactionInput[], recipients: readonly TransactionOutput[], options?: ConstructStandardOptions): UnsignedStandardTransaction;
```

## ConstructStandardOptions

Type-only export; source: `transactions-independent.ts`.

```ts
export interface ConstructStandardOptions {
    readonly change?: TransactionOutput;
    readonly changePosition?: number;
    readonly locktime?: bigint;
    readonly resources?: TransactionResources;
}
```

## CookieCredentials

Runtime export; source: `rpc-config.ts`.

```ts
export declare class CookieCredentials implements CredentialProvider {
    #private;
    constructor(path: string);
    getCredentials(): Promise<Credentials>;
    toJSON(): string;
    [inspectSymbol](): string;
}
```

## CoreAuditState

Type-only export; source: `exchange-store-reconciliation.ts`.

```ts
export interface CoreAuditState {
    readonly value: CoreAuditValue;
    readonly pending: bigint;
    readonly complete: boolean;
}
```

## CoreAuditValue

Type-only export; source: `exchange-store-reconciliation.ts`.

```ts
export interface CoreAuditValue extends Record<string, JSONValue> {
    phase: 'BOOTSTRAP' | 'COMPLETE';
    cursor: string;
    unexpected: bigint;
    missing: bigint;
    unknown: bigint;
}
```

## CoreBlockchainProvider

Runtime export; source: `wallet-provider.ts`.

```ts
export declare class CoreBlockchainProvider implements BlockchainProvider {
    #private;
    readonly network: NetworkParameters;
    readonly policy: ProviderPolicy;
    constructor(rpc: RPCClient, network: NetworkParameters, options?: {
        readonly policy?: ProviderPolicy;
    });
    status(options?: CallOptions): Promise<ProviderStatus>;
    feeQuote(serializedBytes: number, verificationCost: number, options: FeeQuoteOptions): Promise<FeeQuote>;
    blockHash(height: bigint, options?: CallOptions): Promise<string>;
    header(hash: string, options?: CallOptions): Promise<BlockHeader>;
    headerPage(cursor?: BlockCursor, options?: CallOptions & {
        readonly limit?: number;
    }): Promise<HeaderPage>;
    block(hash: string, options?: CallOptions): Promise<BlockData>;
    transaction(txid: string, options?: CallOptions & {
        readonly blockHash?: string;
    }): Promise<TransactionEvidence>;
    previousOutput(point: OutPoint, options?: CallOptions & {
        readonly blockHash?: string;
    }): Promise<PreviousOutputEvidence>;
    unspent(point: OutPoint, options?: CallOptions): Promise<UTXOObservation>;
    mempoolSnapshot(options?: CallOptions & {
        readonly maximumTransactions?: number;
    }): Promise<MempoolSnapshot>;
}
```

## CoreReceiptSource

Runtime export; source: `merchant-payment-sources.ts`.

```ts
export declare class CoreReceiptSource {
    readonly monitor: DepositMonitor;
    readonly store: DepositMonitor['store'];
    readonly network: DepositMonitor['exchange']['identity']['network'];
    readonly walletId: string;
    readonly sourceIdentity: string;
    readonly key: string;
    readonly consumer: string;
    readonly provider: CoreBlockchainProvider;
    private constructor();
    static open(monitor: DepositMonitor, merchants: MerchantStore, merchant: string, options?: CallOptions): Promise<CoreReceiptSource>;
    advance(options?: CallOptions): Promise<void>;
    snapshot(options?: CallOptions): Promise<ReceiptSourceSnapshot>;
    events(_after: bigint, _proof: string | null, limit: number): readonly ExchangeEvent[];
    eventProof(event: ExchangeEvent): string;
    acknowledge(db: PrivateDatabase, event: ExchangeEvent): void;
    eventObservation(event: ExchangeEvent, snapshot: ReceiptSourceSnapshot, options?: CallOptions): Promise<ReceiptObservation | null>;
    outpoint(point: OutPoint, snapshot: ReceiptSourceSnapshot, options?: CallOptions): Promise<ReceiptObservation | null>;
    invoicePage(evidence: Readonly<Record<string, JSONValue>>, after: ReceiptReplayCursor, limit: number, snapshot: ReceiptSourceSnapshot, expectedScript: Uint8Array, options?: CallOptions): Promise<readonly (readonly [readonly [string, bigint], ReceiptObservation])[]>;
}
```

## CoreRPCError

Runtime export; source: `errors.ts`.

```ts
export declare class CoreRPCError extends ProtocolError {
    constructor(coreRpcCode: number, message?: string, options?: {
        financiallySensitive?: boolean;
    });
}
```

## CoreWalletMutationOptions

Type-only export; source: `wallet-core.ts`.

```ts
export interface CoreWalletMutationOptions extends CallOptions {
    readonly operationId: string;
    readonly authorize: true;
}
```

## createBackup

Runtime export; source: `wallet-backup.ts`.

```ts
export declare function createBackup(source: EncryptedWallet | WalletDatabase, destination: string, password: Uint8Array, options: CreateBackupOptions): Promise<BackupReceipt>;
```

## CreateBackupOptions

Type-only export; source: `wallet-backup.ts`.

```ts
export interface CreateBackupOptions extends NativeOperationOptions {
    readonly native?: NativeLibrary;
    readonly journal?: SubmissionJournal;
    readonly authorize: true;
    readonly policy?: BackupPolicy;
}
```

## CredentialProvider

Type-only export; source: `rpc-config.ts`.

```ts
export interface CredentialProvider {
    getCredentials(options?: {
        readonly refresh?: boolean;
    }): Credentials | Promise<Credentials>;
}
```

## Credentials

Runtime export; source: `rpc-config.ts`.

```ts
export declare class Credentials {
    #private;
    constructor(username: string, password: string);
    basicHeader(): string;
    toJSON(): string;
    toString(): string;
    [inspectSymbol](): string;
}
```

## CryptographyError

Runtime export; source: `errors.ts`.

```ts
export declare class CryptographyError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## CURRENT_TRANSACTION_VERSION

Runtime export; source: `network.ts`.

```ts
export declare const CURRENT_TRANSACTION_VERSION = 2;
```

## custodyContext

Runtime export; source: `wallet-custody.ts`.

```ts
export declare function custodyContext(identity: WalletIdentity, recordId: string, kind: 0 | 1 | 2): Uint8Array;
```

## CustodyProfile

Type-only export; source: `exchange-store-treasury.ts`.

```ts
export interface CustodyProfile {
    readonly record: Readonly<Record<string, JSONValue>>;
    readonly verification: Readonly<Record<string, JSONValue>>;
    readonly digest: string;
}
```

## customerDebitLimit

Runtime export; source: `exchange-fee-policy.ts`.

```ts
export declare function customerDebitLimit(amount: Amount, maximumNetworkFee: Amount, policy: FeePolicy): Amount;
```

## DecodedBlock

Runtime export; source: `blockchain.ts`.

```ts
export declare class DecodedBlock {
    readonly blockHash: string;
    readonly height: bigint;
    readonly confirmations: bigint;
    readonly transactions: readonly JSONValue[];
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(value: unknown): DecodedBlock;
}
```

## DecodedOutput

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class DecodedOutput {
    #private;
    readonly index: bigint;
    readonly amount: Amount;
    constructor(index: bigint, amount: Amount, script: Uint8Array);
    get script(): Uint8Array;
    equals(other: unknown): boolean;
}
```

## decodeTransaction

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function decodeTransaction(raw: Uint8Array, options?: WireLimits): Transaction;
```

## DEFAULT_DUST_RATE

Runtime export; source: `wallet-fees.ts`.

```ts
export declare const DEFAULT_DUST_RATE: FeeRate;
```

## DepositEvaluation

Type-only export; source: `exchange-settlement.ts`.

```ts
export interface DepositEvaluation extends SettlementEvaluation {
    readonly genesis: string;
    readonly txid: string;
    readonly vout: bigint;
}
```

## DepositMonitor

Runtime export; source: `exchange-deposits.ts`.

```ts
export declare class DepositMonitor {
    #private;
    readonly registry: WalletRegistry;
    readonly events: CheckpointStore;
    readonly exchange: WalletRegistry['exchange'];
    readonly store: WalletRegistry['store'];
    readonly instance: string;
    readonly maximum: number;
    readonly start: bigint;
    readonly rpc: RPCInterface;
    readonly poller: EventPoller;
    readonly history: WalletHistoryPager;
    readonly subscription = "sdk4-output-recognition";
    readonly alias: string;
    private constructor();
    static eventIdentity(registry: WalletRegistry, alias: string, options?: CallOptions & {
        readonly walletRole?: WalletRole;
    }): Promise<Readonly<Record<string, RPCInput>>>;
    static open(registry: WalletRegistry, alias: string, events: CheckpointStore, options?: DepositMonitorOptions & CallOptions): Promise<DepositMonitor>;
    /** Bounded internal pager entry; it records observations and cannot authorize funds. */
    observeTransaction(txid: string, tip: string, height: bigint, _client: WalletClient, token: string, options?: CallOptions): Promise<void>;
    poll(options?: CallOptions): Promise<MonitorRecord>;
    close(): void;
}
```

## DepositMonitorOptions

Type-only export; source: `exchange-deposits.ts`.

```ts
export interface DepositMonitorOptions {
    readonly startHeight?: bigint;
    readonly maximumTransactions?: number;
    readonly walletRole?: WalletRole;
}
```

## DepositObservation

Type-only export; source: `exchange-store-deposits.ts`.

```ts
export type DepositObservation = Readonly<Record<string, RPCInput>> & {
    readonly status: string;
    readonly confirmations: bigint | null;
    readonly active_chain: boolean | null;
    readonly block_hash?: string | null;
    readonly conflicts?: readonly string[];
    readonly replaced_by?: string | null;
};
```

## DepositRecord

Type-only export; source: `exchange-store-deposits.ts`.

```ts
export interface DepositRecord {
    readonly genesis: string;
    readonly txid: string;
    readonly vout: bigint;
    readonly allocation: string;
    readonly units: bigint;
    readonly coinbase: boolean;
    readonly observation: DepositObservation;
}
```

## DurableEvent

Type-only export; source: `event-store.ts`.

```ts
export interface DurableEvent {
    readonly schema_version: bigint;
    readonly event_id: string;
    readonly event_type: string;
    readonly genesis_hash: string;
    readonly source_id: string;
    readonly source_type: 'RPC_POLLING';
    readonly stream_id: string;
    readonly sequence: string;
    readonly observed_at: bigint;
    readonly payload: Readonly<Record<string, JSONValue>>;
    readonly replay?: boolean;
}
```

## dustThreshold

Runtime export; source: `wallet-fees.ts`.

```ts
export declare function dustThreshold(address: Address, options?: {
    readonly dustRate?: FeeRate;
}): Amount;
```

## EconomicInputReport

Type-only export; source: `exchange-selection.ts`.

```ts
export interface EconomicInputReport extends Readonly<Record<string, RPCInput>> {
    readonly estimated_input_bytes: bigint;
    readonly pq_inputs: bigint;
    readonly mercaweave_inputs: bigint;
    readonly authorization_groups: bigint;
    readonly estimated_signatures: bigint;
    readonly estimated_verification_cost: bigint;
    readonly baseline_estimated_input_bytes: bigint;
    readonly globally_optimal: false;
    readonly source: string;
}
```

## EmissionInfo

Runtime export; source: `blockchain.ts`.

```ts
export declare class EmissionInfo {
    readonly height: bigint;
    readonly bestBlockHash: string;
    readonly phase: string;
    readonly currentSubsidy: Amount | null;
    readonly nextHeight: bigint;
    readonly nextSubsidy: Amount;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(value: unknown): EmissionInfo;
}
```

## EncryptedWallet

Runtime export; source: `wallet-custody.ts`.

```ts
export declare class EncryptedWallet {
    private constructor();
    static open(database: WalletDatabase, native: NativeLibrary, options?: EncryptedWalletOptions): Promise<EncryptedWallet>;
    static create(filename: string, network: NetworkParameters, password: Uint8Array, options: EncryptedWalletCreateOptions): Promise<EncryptedWallet>;
    get identity(): WalletIdentity;
    get database(): WalletDatabase;
    get session(): WalletSession;
    unlock(password: Uint8Array, options?: NativeOperationOptions): Promise<void>;
    lock(): void;
    derive(operation: string, options?: NativeOperationOptions & {
        readonly account?: number;
        readonly branch?: 0 | 1;
    }): Promise<PublicKeyRecord>;
    importChildSeed(operation: string, seed: Uint8Array, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<PublicKeyRecord>;
    importNativeChild(operation: string, child: MasterSeed, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<PublicKeyRecord>;
    withImportedSeed<T>(record: PublicKeyRecord, work: (seed: MasterSeed) => Promise<T>): Promise<T>;
    changePassword(oldPassword: Uint8Array, newPassword: Uint8Array, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<void>;
    close(): void;
    toJSON(): never;
    toString(): string;
    [INSPECT](): string;
}
```

## EncryptedWalletCreateOptions

Type-only export; source: `wallet-custody.ts`.

```ts
export interface EncryptedWalletCreateOptions extends EncryptedWalletOptions, NativeOperationOptions {
    readonly native: NativeLibrary;
    readonly kind?: WalletKind.PRIVATE | WalletKind.OFFLINE_SIGNER;
}
```

## EncryptedWalletOptions

Type-only export; source: `wallet-custody.ts`.

```ts
export interface EncryptedWalletOptions {
    readonly automaticLockSeconds?: number;
    readonly requireLock?: boolean;
}
```

## Endpoint

Runtime export; source: `rpc-config.ts`.

```ts
export declare class Endpoint {
    #private;
    readonly network: NetworkParameters;
    readonly host: string;
    readonly port: number;
    readonly scheme: 'http' | 'https';
    readonly wallet: string | undefined;
    readonly privateTunnel: boolean;
    constructor(network: NetworkParameters, options?: EndpointOptions);
    static fromURL(network: NetworkParameters, url: string, options?: Pick<EndpointOptions, 'caFile' | 'privateTunnel'>): Endpoint;
    get path(): string;
    forWallet(name: string): Endpoint;
    trustedCA(): Promise<Uint8Array | undefined>;
}
```

## EndpointOptions

Type-only export; source: `rpc-config.ts`.

```ts
export interface EndpointOptions {
    readonly host?: string;
    readonly port?: number;
    readonly scheme?: 'http' | 'https';
    readonly wallet?: string;
    readonly caFile?: string;
    readonly privateTunnel?: boolean;
}
```

## EnvironmentCredentials

Runtime export; source: `rpc-config.ts`.

```ts
export declare class EnvironmentCredentials implements CredentialProvider {
    #private;
    constructor(usernameVariable: string, passwordVariable: string);
    getCredentials(): Credentials;
    toJSON(): string;
    [inspectSymbol](): string;
}
```

## ErrorCode

Runtime export; source: `errors.ts`.

```ts
export declare const ErrorCode: {
    readonly CONNECTION_FAILED: 1001;
    readonly CONNECTION_TIMEOUT: 1002;
    readonly RESPONSE_TIMEOUT: 1003;
    readonly REQUEST_DEADLINE_EXCEEDED: 1004;
    readonly CONNECTION_LOST: 1005;
    readonly CLIENT_CLOSED: 1006;
    readonly REQUEST_CANCELLED: 1007;
    readonly POOL_ACQUISITION_TIMEOUT: 1008;
    readonly TRANSPORT_UNAVAILABLE: 1009;
    readonly AMBIGUOUS_EXECUTION: 1010;
    readonly HTTP_ERROR: 2001;
    readonly AUTHENTICATION_FAILED: 2002;
    readonly AUTHORIZATION_FAILED: 2003;
    readonly CREDENTIALS_UNAVAILABLE: 2004;
    readonly INVALID_COOKIE: 2005;
    readonly INSECURE_CREDENTIAL_STORAGE: 2006;
    readonly TLS_VALIDATION_FAILED: 2007;
    readonly INSECURE_TRANSPORT: 2008;
    readonly REDIRECT_REJECTED: 2009;
    readonly CREDENTIAL_PROVIDER_FAILED: 2010;
    readonly INVALID_JSON: 3001;
    readonly INVALID_JSONRPC_VERSION: 3002;
    readonly INVALID_RPC_RESPONSE: 3003;
    readonly RESPONSE_ID_MISMATCH: 3004;
    readonly DUPLICATE_JSON_KEY: 3005;
    readonly INVALID_RPC_ERROR: 3006;
    readonly MISSING_BATCH_RESPONSE: 3007;
    readonly DUPLICATE_RESPONSE_ID: 3008;
    readonly UNEXPECTED_RESPONSE_ID: 3009;
    readonly CORE_RPC_ERROR: 3010;
    readonly INVALID_BATCH_RESPONSE: 3011;
    readonly INVALID_RPC_REQUEST: 3012;
    readonly INVALID_PARAMETER: 4001;
    readonly MISSING_PARAMETER: 4002;
    readonly UNEXPECTED_PARAMETER: 4003;
    readonly INVALID_PARAMETER_TYPE: 4004;
    readonly INVALID_RESPONSE_FIELD: 4005;
    readonly MISSING_RESPONSE_FIELD: 4006;
    readonly INVALID_AMOUNT: 4007;
    readonly AMOUNT_OUT_OF_RANGE: 4008;
    readonly PRECISION_LOSS: 4009;
    readonly ARITHMETIC_OVERFLOW: 4010;
    readonly INVALID_FEE_RATE: 4011;
    readonly INVALID_ADDRESS: 4012;
    readonly INVALID_HASH: 4013;
    readonly INVALID_TRANSACTION: 4014;
    readonly INVALID_PSBT: 4015;
    readonly INVALID_BLOCK_HEIGHT: 4016;
    readonly INVALID_WALLET_NAME: 4017;
    readonly INVALID_ENCODING: 4018;
    readonly INVALID_OUTPOINT: 4019;
    readonly INVALID_CONFIGURATION: 4020;
    readonly NETWORK_MISMATCH: 5001;
    readonly GENESIS_MISMATCH: 5002;
    readonly UNSUPPORTED_CORE_VERSION: 5003;
    readonly CAPABILITY_UNAVAILABLE: 5004;
    readonly UNSUPPORTED_RPC_METHOD: 5005;
    readonly UNSUPPORTED_SCHEMA_VERSION: 5006;
    readonly NATIVE_ABI_MISMATCH: 5007;
    readonly FEATURE_NOT_ACTIVE: 5008;
    readonly UNQUALIFIED_COMPATIBILITY: 5009;
    readonly NETWORK_CONFIGURATION_MISMATCH: 5010;
    readonly WALLET_REQUIRED: 6001;
    readonly WALLET_NOT_FOUND: 6002;
    readonly WALLET_NOT_LOADED: 6003;
    readonly WALLET_LOCKED: 6004;
    readonly WALLET_NOT_SYNCHRONIZED: 6005;
    readonly RECOVERY_INCOMPLETE: 6006;
    readonly ACCOUNTING_INCOMPLETE: 6007;
    readonly INVALID_RECOVERY_RECORD: 6008;
    readonly RECOVERY_AUTHENTICATION_FAILED: 6009;
    readonly RECOVERY_NETWORK_MISMATCH: 6010;
    readonly RECOVERY_RECORD_CONFLICT: 6011;
    readonly RECOVERY_RANGE_EXCEEDED: 6012;
    readonly ISSUANCE_RECONCILIATION_REQUIRED: 6013;
    readonly WALLET_CAPABILITY_UNAVAILABLE: 6014;
    readonly BACKUP_FAILED: 6015;
    readonly RECOVERY_HISTORY_UNAVAILABLE: 6016;
    readonly NATIVE_LIBRARY_UNAVAILABLE: 7001;
    readonly SECURE_RANDOMNESS_UNAVAILABLE: 7002;
    readonly KEY_GENERATION_FAILED: 7003;
    readonly KEY_DERIVATION_FAILED: 7004;
    readonly INVALID_PUBLIC_KEY: 7005;
    readonly INVALID_PRIVATE_KEY: 7006;
    readonly INVALID_SIGNATURE: 7007;
    readonly SIGNING_FAILED: 7008;
    readonly SIGNATURE_VERIFICATION_FAILED: 7009;
    readonly KEY_COMMITMENT_MISMATCH: 7010;
    readonly AUTHORIZATION_DIGEST_FAILED: 7011;
    readonly UNSUPPORTED_WITNESS_VERSION: 7012;
    readonly INVALID_GROUP_MANIFEST: 7013;
    readonly INVALID_GROUP_REFERENCE: 7014;
    readonly INCOMPLETE_AUTHORIZATION: 7015;
    readonly CRYPTOGRAPHIC_OPERATION_FAILED: 7016;
    readonly AMBIGUOUS_BROADCAST: 8001;
    readonly FEE_LIMIT_EXCEEDED: 8002;
    readonly INSUFFICIENT_FUNDS: 8003;
    readonly MISSING_PREVOUT: 8004;
    readonly DUPLICATE_INPUT: 8005;
    readonly INVALID_TRANSACTION_BALANCE: 8006;
    readonly SPENDING_LIMIT_EXCEEDED: 8007;
    readonly RECONCILIATION_REQUIRED: 8008;
    readonly DUPLICATE_OPERATION: 8009;
    readonly CHAIN_NOT_SYNCHRONIZED: 8010;
    readonly FINANCIAL_READINESS_FAILED: 8011;
    readonly TRANSACTION_NOT_FULLY_SIGNED: 8012;
    readonly TRANSACTION_POLICY_REJECTED: 8013;
    readonly OPERATION_JOURNAL_FAILED: 8014;
    readonly CONFIRMATION_REQUIREMENT_NOT_MET: 8015;
    readonly REORGANIZATION_DETECTED: 8016;
    readonly AMBIGUOUS_PAYMENT: 8017;
    readonly OPERATION_ID_CONFLICT: 8018;
    readonly REQUEST_SIZE_LIMIT_EXCEEDED: 9001;
    readonly RESPONSE_SIZE_LIMIT_EXCEEDED: 9002;
    readonly JSON_DEPTH_LIMIT_EXCEEDED: 9003;
    readonly NUMERIC_TOKEN_LIMIT_EXCEEDED: 9004;
    readonly BATCH_LIMIT_EXCEEDED: 9005;
    readonly QUEUE_LIMIT_EXCEEDED: 9006;
    readonly MEMORY_ALLOCATION_FAILED: 9007;
    readonly RESOURCE_LIMIT_EXCEEDED: 9008;
    readonly INTERNAL_ERROR: 9009;
    readonly UNIMPLEMENTED_FEATURE: 9010;
    readonly STORAGE_ERROR: 9011;
    readonly DEPENDENCY_UNAVAILABLE: 9012;
};
```

## ErrorOptions

Type-only export; source: `errors.ts`.

```ts
export interface ErrorOptions {
    readonly executionState?: ExecutionState;
    readonly retryable?: boolean;
    readonly reconciliationRequired?: boolean;
    readonly operationReadOnly?: boolean;
    readonly financiallySensitive?: boolean;
    readonly coreRpcCode?: number;
    readonly httpStatus?: number;
}
```

## ErrorRecord

Type-only export; source: `errors.ts`.

```ts
export interface ErrorRecord {
    readonly schema_version: 1;
    readonly sdk_code: number;
    readonly name: string;
    readonly category: string;
    readonly message: string;
    readonly retryable: boolean;
    readonly execution_state: ExecutionState;
    readonly reconciliation_required: boolean;
    readonly core_rpc_code?: number;
    readonly http_status?: number;
}
```

## EventCheckpoint

Runtime export; source: `event-store.ts`.

```ts
export declare class EventCheckpoint {
    readonly value: Readonly<EventCheckpointValue>;
    constructor(value: EventCheckpointValue);
    get ready(): boolean;
    toRecord(): Readonly<EventCheckpointValue>;
}
```

## EventCheckpointValue

Type-only export; source: `event-store.ts`.

```ts
export interface EventCheckpointValue {
    schema_version: bigint;
    genesis_hash: string;
    source_id: string;
    stream_id: string;
    block_height: bigint;
    block_hash: string;
    last_event_sequence: string;
    recovery_state: string;
    accounting_complete: boolean;
    reconciliation_required: boolean;
    updated_at: bigint;
    wallet_id?: string;
    wallet_cursor?: string;
}
```

## EventPoller

Runtime export; source: `events.ts`.

```ts
export declare class EventPoller {
    #private;
    readonly rpc: RPCInterface;
    readonly store: CheckpointStore;
    readonly startHeight: bigint;
    readonly requiredConfirmations: number;
    readonly recentHistory: number;
    readonly intervalSeconds: number;
    constructor(rpc: RPCInterface, store: CheckpointStore, options: EventPollerOptions);
    protected wallet(state: EventState, events: PendingEvent[], chain: Readonly<Record<string, JSONValue>>, options: CallOptions): Promise<readonly [string, boolean]>;
    poll(options?: CallOptions): Promise<EventCheckpoint | null>;
    run(options?: CallOptions): Promise<void>;
    consume(subscriptionId: string, callback: (event: DurableEvent) => void | Promise<void>, options?: {
        readonly limit?: number;
    }): Promise<void>;
    zmqCapability(options?: CallOptions): Promise<Capability>;
    close(): void;
}
```

## EventPollerOptions

Type-only export; source: `events.ts`.

```ts
export interface EventPollerOptions {
    readonly sourceId: string;
    readonly streamId: string;
    readonly startHeight?: bigint;
    readonly requiredConfirmations?: number;
    readonly recentHistory?: number;
    readonly intervalSeconds?: number;
    readonly walletJournal?: SubmissionJournal;
}
```

## EventState

Type-only export; source: `event-store.ts`.

```ts
export interface EventState {
    format_version: bigint;
    checkpoint: EventCheckpointValue | null;
    history: Record<string, string>;
    transactions: Record<string, {
        confirmations: bigint | null;
        block_hash: string | null;
    }>;
    sequence: bigint;
    policy?: {
        start_height: bigint;
        required_confirmations: bigint;
        recent_history: bigint;
    };
}
```

## ExactDecimal

Runtime export; source: `amounts.ts`.

```ts
export declare class ExactDecimal {
    readonly token: string;
    constructor(token: string);
    toString(): string;
}
```

## ExactIntegerText

Type-only export; source: `contracts.ts`.

```ts
export type ExactIntegerText = string & {
    readonly __exactIntegerText: unique symbol;
};
```

## Exchange

Runtime export; source: `exchange.ts`.

```ts
export declare class Exchange {
    #private;
    readonly identity: ExchangeIdentity;
    readonly store: SQLiteExchangeStore;
    readonly rpc: RPCClient;
    readonly nodeId: string;
    readonly policy: ExchangePolicy;
    constructor(identity: ExchangeIdentity, store: SQLiteExchangeStore, rpc: RPCClient, options: {
        readonly nodeId: string;
        readonly policy?: ExchangePolicy;
    });
    static open(identity: ExchangeIdentity, filename: string, rpc: RPCClient, options: {
        readonly nodeId: string;
        readonly policy?: ExchangePolicy;
        readonly storagePolicy?: StoragePolicy;
        readonly signal?: AbortSignal;
    }): Promise<Exchange>;
    observe(options?: CallOptions): Promise<NodeObservation>;
    recordLocalOperation(operationId: string, kind: 'configuration' | 'observation', details: RPCInput): Operation;
    close(): void;
}
```

## ExchangeAddressPolicy

Type-only export; source: `exchange-store-addresses.ts`.

```ts
export type ExchangeAddressPolicy = 'STANDARD_PQ' | 'MERCAWEAVE';
```

## ExchangeBalances

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class ExchangeBalances {
    readonly confirmed: Amount | null;
    readonly trusted: Amount | null;
    readonly unconfirmedPending: Amount | null;
    readonly unconfirmedObserved: Amount | null;
    readonly immature: Amount | null;
    readonly locked: Amount | null;
    readonly available: Amount | null;
    constructor(confirmed: Amount | null, trusted: Amount | null, unconfirmedPending: Amount | null, unconfirmedObserved: Amount | null, immature: Amount | null, locked: Amount | null, available: Amount | null);
}
```

## ExchangeEvent

Type-only export; source: `exchange-store-deposits.ts`.

```ts
export interface ExchangeEvent {
    readonly eventId: string;
    readonly sequence: bigint;
    readonly kind: string;
    readonly payload: JSONValue;
    readonly replay?: boolean;
}
```

## ExchangeFeeQuote

Runtime export; source: `fees.ts`; root alias of `FeeQuote`.

```ts
export declare class FeeQuote {
    readonly available: boolean;
    readonly rate: FeeRate | null;
    readonly minimumRelayRate: FeeRate;
    readonly serializedBytes: bigint;
    readonly verificationCost: bigint;
    readonly feeSize: bigint;
    readonly networkFee: Amount | null;
    readonly source: string;
    constructor(available: boolean, rate: FeeRate | null, minimumRelayRate: FeeRate, serializedBytes: bigint, verificationCost: bigint, feeSize: bigint, networkFee: Amount | null, source: string);
}
```

## ExchangeIdentity

Runtime export; source: `exchange-models.ts`.

```ts
export declare class ExchangeIdentity {
    readonly instanceId: string;
    readonly network: NetworkParameters;
    constructor(instanceId: string, network: NetworkParameters);
}
```

## ExchangeInputPlan

Runtime export; source: `exchange-mercaweave.ts`.

```ts
export declare class ExchangeInputPlan {
    readonly walletAlias: string;
    readonly observedTip: string;
    readonly financialAuthorization = false;
    readonly inputs: readonly WithdrawalInput[];
    readonly estimates: Readonly<Record<string, RPCInput>>;
    constructor(walletAlias: string, observedTip: string, inputs: readonly WithdrawalInput[], estimates: Readonly<Record<string, RPCInput>>);
}
```

## ExchangeOperationClaim

Runtime export; source: `exchange-models.ts`; root alias of `OperationClaim`.

```ts
export declare class OperationClaim {
    #private;
    readonly operationId: string;
    constructor(operationId: string, token: string);
    get token(): string;
    toString(): string;
    [INSPECT](): string;
    toJSON(): never;
}
```

## ExchangePolicy

Runtime export; source: `exchange-models.ts`.

```ts
export declare class ExchangePolicy {
    readonly depositConfirmations: number;
    readonly enableBatching: boolean;
    readonly automaticSweeping: boolean;
    readonly automaticReplenishment = false;
    readonly automaticColdTransfers = false;
    constructor(options?: {
        readonly depositConfirmations?: number;
        readonly enableBatching?: boolean;
        readonly automaticSweeping?: boolean;
        readonly automaticReplenishment?: false;
        readonly automaticColdTransfers?: false;
    });
}
```

## ExchangeStorageStatus

Type-only export; source: `storage-policy.ts`.

```ts
export interface ExchangeStorageStatus extends StorageStatus {
    readonly unacknowledged_events: bigint;
    readonly transactions: bigint;
    readonly failed_transactions: bigint;
    readonly last_transaction_microseconds: bigint;
    readonly maximum_transaction_microseconds: bigint;
    readonly record_counts: Readonly<Record<string, bigint>>;
    readonly page_size: number;
    readonly maximum_page_size: number;
    readonly maximum_materialized: number;
    readonly cache_kib: number;
}
```

## ExchangeStore

Type-only export; source: `exchange-store.ts`.

```ts
export type ExchangeStore = Pick<SQLiteExchangeStore, keyof SQLiteExchangeStore>;
```

## ExecutionClass

Runtime export; source: `rpc-methods.ts`.

```ts
export declare enum ExecutionClass {
    READ_ONLY = "read_only",
    MUTATION = "mutation",
    FINANCIAL = "financial",
    BROADCAST = "broadcast",
    UNKNOWN = "unknown"
}
```

## ExecutionControl

Runtime export; source: `exchange-monitoring.ts`.

```ts
export declare class ExecutionControl {
    readonly store: Exchange['store'];
    readonly instance: string;
    constructor(exchange: Exchange);
    status(): ReturnType<SQLiteExchangeStore['executionControl']>;
    suspend(operationId: string, options: {
        readonly actor: string;
        readonly reason?: 'OPERATOR_REQUEST' | 'SECURITY' | 'STORAGE' | 'RECONCILIATION' | 'SHUTDOWN';
        readonly authorize: true;
    }): ReturnType<SQLiteExchangeStore['executionControl']>;
    resume(operationId: string, options: {
        readonly actor: string;
        readonly expectedGeneration: bigint;
        readonly authorize: true;
    }): ReturnType<SQLiteExchangeStore['executionControl']>;
}
```

## ExecutionControlStatus

Type-only export; source: `exchange-store-control.ts`.

```ts
export interface ExecutionControlStatus {
    readonly suspended: boolean;
    readonly generation: bigint;
    readonly reason: string | null;
    readonly actor: string | null;
    readonly changed_at: bigint | null;
}
```

## ExecutionOutcome

Type-only export; source: `contracts.ts`.

```ts
export type ExecutionOutcome = 'NOT_SUBMITTED' | 'REJECTED' | 'COMPLETED' | 'RPC_ERROR' | 'AMBIGUOUS';
```

## ExecutionState

Runtime export; source: `errors.ts`.

```ts
export declare enum ExecutionState {
    NOT_SUBMITTED = "NOT_SUBMITTED",
    REJECTED = "REJECTED",
    COMPLETED = "COMPLETED",
    RPC_ERROR = "RPC_ERROR",
    AMBIGUOUS = "AMBIGUOUS"
}
```

## ExplicitApprovalPolicy

Runtime export; source: `exchange-withdrawals.ts`.

```ts
export declare class ExplicitApprovalPolicy implements ExternalApprovalPolicy {
    readonly policyId = "explicit-owner-authorization-v1";
    readonly minimumApprovers = 1;
    constructor();
    approvers(_details: Readonly<Record<string, JSONValue>>, evidence: JSONValue): readonly string[];
}
```

## ExplicitFinancialAuthorization

Type-only export; source: `contracts.ts`.

```ts
export interface ExplicitFinancialAuthorization {
    readonly authorize: true;
    readonly spendingPolicyId: string;
    readonly approvalEvidence: unknown;
}
```

## exportPrivateRecord

Runtime export; source: `wallet-portable.ts`.

```ts
export declare function exportPrivateRecord(wallet: EncryptedWallet, key: PublicKeyRecord, destination: string, options: NativeOperationOptions & {
    readonly authorize: true;
}): Promise<string>;
```

## exportSeedRecord

Runtime export; source: `wallet-portable.ts`.

```ts
export declare function exportSeedRecord(wallet: EncryptedWallet, destination: string, options: NativeOperationOptions & {
    readonly account?: number;
    readonly authorize: true;
}): Promise<string>;
```

## ExternalApprovalPolicy

Type-only export; source: `exchange-withdrawals.ts`.

```ts
export interface ExternalApprovalPolicy {
    readonly policyId: string;
    readonly minimumApprovers: number;
    approvers(immutableDetails: Readonly<Record<string, JSONValue>>, evidence: JSONValue, options?: CallOptions): readonly string[] | Promise<readonly string[]>;
}
```

## FeeLimits

Runtime export; source: `amounts.ts`.

```ts
export declare class FeeLimits {
    readonly maximumFee: Amount;
    readonly maximumRate: FeeRate;
    constructor(maximumFee: Amount, maximumRate: FeeRate);
    validate(fee: Amount, size: number | bigint): void;
}
```

## FeeManager

Runtime export; source: `fees.ts`.

```ts
export declare class FeeManager {
    readonly rpc: RPCInterface;
    constructor(rpc: RPCInterface);
    quote(serializedBytes: number, verificationCost: number, options: FeeQuoteOptions): Promise<FeeQuote>;
    measureSigned(client: TransactionClient, raw: string, options: {
        readonly limits: FeeLimits;
    }): Promise<FeeMeasurement>;
}
```

## FeeMeasurement

Runtime export; source: `fees.ts`.

```ts
export declare class FeeMeasurement {
    readonly serializedBytes: bigint;
    readonly authorizationWitnessBytes: bigint;
    readonly verificationCost: bigint;
    readonly feeSize: bigint;
    readonly networkFee: Amount;
    readonly signatures: bigint;
    readonly authorizationGroups: bigint;
    readonly source = "Core-validated signed candidate; fee encoded, not proof of payment";
    constructor(serializedBytes: bigint, authorizationWitnessBytes: bigint, verificationCost: bigint, feeSize: bigint, networkFee: Amount, signatures: bigint, authorizationGroups: bigint);
}
```

## FeePolicy

Runtime export; source: `exchange-fee-policy.ts`.

```ts
export declare class FeePolicy {
    readonly payer: 'exchange' | 'customer';
    readonly allocation: 'equal' | 'proportional';
    readonly fixedCharge: Amount;
    constructor(options?: {
        readonly payer?: 'exchange' | 'customer';
        readonly allocation?: 'equal' | 'proportional';
        readonly fixedCharge?: Amount;
    });
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## FeeQuote

Runtime export; source: `amounts.ts`.

```ts
export declare class FeeQuote {
    readonly rate: FeeRate;
    readonly size: FeeSize;
    readonly estimated: boolean;
    constructor(rate: FeeRate, size: FeeSize, estimated?: boolean);
    get fee(): Amount;
}
```

## FeeQuoteOptions

Type-only export; source: `fees.ts`.

```ts
export interface FeeQuoteOptions extends CallOptions {
    readonly limits: FeeLimits;
    readonly confirmationTarget?: number;
    readonly rate?: FeeRate;
}
```

## FeeRate

Runtime export; source: `amounts.ts`.

```ts
export declare class FeeRate {
    readonly numerator: bigint;
    readonly denominator: bigint;
    constructor(numerator: bigint, denominator: bigint);
    compare(other: FeeRate): number;
    fee(size: number | bigint): Amount;
    static fromRpcMaxFeeRate(value: string | ExactDecimal | bigint): FeeRate;
    static fromRpcWalletFeeRate(value: string | ExactDecimal | bigint): FeeRate;
}
```

## FeeSize

Runtime export; source: `amounts.ts`.

```ts
export declare class FeeSize {
    readonly serialized: bigint;
    readonly stripped: bigint;
    readonly sigopCost: bigint;
    readonly bytesPerSigop: bigint;
    constructor(serialized: number | bigint, stripped: number | bigint, sigopCost?: number | bigint, bytesPerSigop?: number | bigint);
    get weight(): bigint;
    get virtual(): bigint;
    get effective(): bigint;
}
```

## FeeStrategyQuote

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare class FeeStrategyQuote {
    readonly metrics: FeeSize;
    readonly authorizationBytes: bigint;
    readonly groupCount: number;
    readonly signatureCount: number;
    readonly requiredFee: Amount;
    readonly evidence: string;
    constructor(metrics: FeeSize, authorizationBytes: bigint, groupCount: number, signatureCount: number, requiredFee: Amount, evidence: string);
}
```

## fieldValue

Runtime export; source: `rpc-models.ts`.

```ts
export declare function fieldValue(value: unknown, name: string, type: 'string' | 'integer' | 'boolean' | 'object', options?: {
    required?: boolean;
    nullable?: boolean;
}): JSONValue | typeof MISSING;
```

## FinancialKind

Type-only export; source: `exchange-store-financial.ts`.

```ts
export type FinancialKind = 'DEPOSIT_CREDIT' | 'WITHDRAWAL' | 'WITHDRAWAL_BATCH' | 'INTERNAL_TRANSFER' | 'INTERNAL_RECEIPT' | 'TREASURY_OUT' | 'TREASURY_IN';
```

## FinancialOptions

Type-only export; source: `transactions.ts`.

```ts
export interface FinancialOptions extends CallOptions {
    readonly authorize?: true;
    readonly operationId: string;
    readonly limits: FeeLimits;
}
```

## FinancialRecord

Type-only export; source: `exchange-store-financial.ts`.

```ts
export interface FinancialRecord {
    readonly operation_id: string;
    readonly alias: string;
    readonly kind: FinancialKind;
    readonly details: Readonly<Record<string, JSONValue>>;
    readonly state: string;
    readonly receipt: Readonly<Record<string, JSONValue>> | null;
    readonly txid: string | null;
    readonly network_fee: bigint;
    readonly customer_charge: bigint;
}
```

## FinancialSafetyError

Runtime export; source: `errors.ts`.

```ts
export declare class FinancialSafetyError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## FundedTransaction

Runtime export; source: `transactions.ts`.

```ts
export declare class FundedTransaction {
    readonly transaction: Transaction;
    readonly fee: Amount;
    readonly changePosition: bigint;
    constructor(transaction: Transaction, fee: Amount, changePosition: bigint);
}
```

## fundGrouped

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare function fundGrouped(native: NativeLibrary, network: NetworkParameters, selection: GroupSelectionPlan, recipients: readonly TransactionOutput[], options: FundGroupedOptions): Promise<GroupFundingPreview>;
```

## FundGroupedOptions

Type-only export; source: `wallet-group-fees.ts`.

```ts
export interface FundGroupedOptions extends FundStandardOptions, NativeOperationOptions {
    readonly spentOutputs: readonly SpentOutput[];
}
```

## FundingOptions

Type-only export; source: `transactions.ts`.

```ts
export interface FundingOptions extends FinancialOptions {
    readonly change: Address;
    readonly rate: FeeRate;
    readonly changePosition?: bigint;
    readonly addInputs?: boolean;
    readonly spendingMode?: 'automatic' | 'v2' | 'v3';
}
```

## FundingPreview

Runtime export; source: `wallet-fees.ts`.

```ts
export declare class FundingPreview {
    readonly selection: SelectionPlan;
    readonly prepared: UnsignedStandardTransaction;
    readonly change: TransactionOutput | null;
    readonly encodedFee: Amount;
    readonly requiredFee: Amount;
    readonly limits: FeeLimits;
    readonly resources: TransactionResources;
    readonly allowFeeRemainder: boolean;
    readonly recipients: readonly TransactionOutput[];
    constructor(selection: SelectionPlan, prepared: UnsignedStandardTransaction, recipients: readonly TransactionOutput[], change: TransactionOutput | null, encodedFee: Amount, requiredFee: Amount, limits: FeeLimits, resources: TransactionResources, allowFeeRemainder: boolean);
}
```

## fundStandard

Runtime export; source: `wallet-fees.ts`.

```ts
export declare function fundStandard(network: NetworkParameters, selection: SelectionPlan, recipients: readonly TransactionOutput[], options: FundStandardOptions): FundingPreview;
```

## FundStandardOptions

Type-only export; source: `wallet-fees.ts`.

```ts
export interface FundStandardOptions extends Omit<ConstructStandardOptions, 'change'> {
    readonly changeAddress: Address;
    readonly limits: FeeLimits;
    readonly dustRate?: FeeRate;
    readonly allowFeeRemainder?: boolean;
    readonly sequences?: readonly bigint[];
}
```

## GenesisHash

Type-only export; source: `contracts.ts`.

```ts
export type GenesisHash = Hash256Text & {
    readonly __genesisHash: unique symbol;
};
```

## GroupAddress

Runtime export; source: `wallet-group-addresses.ts`.

```ts
export declare class GroupAddress {
    #private;
    readonly walletId: string;
    readonly genesisHash: string;
    readonly groupId: string;
    readonly position: number;
    readonly record: WalletAddress;
    readonly distributionOperation: string | null;
    constructor(walletId: string, genesisHash: string, groupId: string, position: number, nonce: Uint8Array, record: WalletAddress, distributionOperation: string | null);
    get nonce(): Uint8Array;
    get address(): string;
    get script(): Uint8Array;
}
```

## GroupAddressManager

Runtime export; source: `wallet-group-addresses.ts`.

```ts
export declare class GroupAddressManager {
    #private;
    readonly groups: GroupManager;
    readonly database: GroupManager['database'];
    constructor(groups: GroupManager);
    allocate(operation: string, group: WalletGroup, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<GroupAddress>;
    page(group: WalletGroup, options?: {
        readonly after?: number;
        readonly limit?: number;
    }): readonly GroupAddress[];
    receiveCore(operation: string, options: Parameters<GroupManager['receiveCore']>[1]): Promise<Address>;
}
```

## GroupBalancePolicy

Runtime export; source: `wallet-group-balances.ts`.

```ts
export declare class GroupBalancePolicy {
    readonly recordsPerStep: number;
    constructor(options?: {
        readonly recordsPerStep?: number;
    });
}
```

## GroupBalanceSnapshot

Type-only export; source: `wallet-group-balances.ts`.

```ts
export interface GroupBalanceSnapshot {
    readonly scope: string;
    readonly confirmed: bigint;
    readonly unconfirmed: bigint;
    readonly immature: bigint;
    readonly unknown: bigint;
    readonly conflicted: bigint;
    readonly reserved: bigint;
    readonly available: bigint | null;
    readonly height: bigint;
    readonly blockHash: string | null;
    readonly ledgerRevision: bigint;
    readonly completeAtAnchor: boolean;
    readonly state: 'STALE_RESTART_REQUIRED' | 'COMPLETE' | 'ACCOUNTING_HELD' | 'SCANNING';
    readonly processed: number;
}
```

## GroupCoinSelector

Runtime export; source: `wallet-group-selection.ts`.

```ts
export declare class GroupCoinSelector extends WalletCoinSelector {
    #private;
    constructor(groups: GroupManager, provider: BlockchainProvider, options?: {
        readonly policy?: GroupSelectionPolicy;
        readonly resources?: TransactionResources;
    });
    get groups(): GroupManager;
    get groupPolicy(): GroupSelectionPolicy;
    get resources(): TransactionResources;
    plan(target: Amount, options: SelectionOptions): Promise<GroupSelectionPlan>;
    reserve(operation: string, plan: SelectionPlan, options: CallOptions & {
        readonly wallet: EncryptedWallet;
        readonly intent: Readonly<Record<string, RPCInput>>;
        readonly authorize: true;
    }): Promise<InputReservation>;
}
```

## GroupConsolidationPlanner

Runtime export; source: `wallet-group-consolidation.ts`.

```ts
export declare class GroupConsolidationPlanner {
    readonly groups: GroupManager;
    readonly provider: BlockchainProvider;
    readonly database: GroupManager['database'];
    readonly policy: GroupConsolidationPolicy;
    readonly selectionPolicy: GroupSelectionPolicy;
    readonly resources: TransactionResources;
    readonly selector: GroupCoinSelector;
    constructor(groups: GroupManager, provider: BlockchainProvider, options?: {
        readonly policy?: GroupConsolidationPolicy;
        readonly selectionPolicy?: GroupSelectionPolicy;
        readonly resources?: TransactionResources;
    });
    preview(destination: Address, options: CallOptions & {
        readonly rate: FeeRate;
        readonly limits: FeeLimits;
        readonly explicitInputs?: readonly OutPoint[];
    }): Promise<GroupConsolidationPreview>;
}
```

## GroupConsolidationPolicy

Runtime export; source: `wallet-group-consolidation.ts`.

```ts
export declare class GroupConsolidationPolicy {
    readonly minimumInputs: number;
    readonly minimumInputTotal: Amount;
    readonly minimumOutput: Amount;
    readonly allowExternalDestinations: boolean;
    constructor(options?: {
        readonly minimumInputs?: number;
        readonly minimumInputTotal?: Amount;
        readonly minimumOutput?: Amount;
        readonly allowExternalDestinations?: boolean;
    });
}
```

## GroupConsolidationPreview

Runtime export; source: `wallet-group-consolidation.ts`.

```ts
export declare class GroupConsolidationPreview {
    readonly funding: GroupFundingPreview;
    readonly comparison: GroupCostComparison;
    readonly ownedDestination: boolean;
    readonly financialAuthorization = false;
    readonly reservationCreated = false;
    constructor(funding: GroupFundingPreview, comparison: GroupCostComparison, ownedDestination: boolean);
}
```

## groupContext

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function groupContext(): Uint8Array;
```

## GroupCostComparison

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare class GroupCostComparison {
    readonly standard: FeeStrategyQuote;
    readonly grouped: FeeStrategyQuote;
    constructor(standard: FeeStrategyQuote, grouped: FeeStrategyQuote);
    get savedBytes(): bigint;
    get savedFeeUnits(): bigint;
    get byteSavingsPercent(): readonly [bigint, bigint];
    get feeSavingsPercent(): readonly [bigint, bigint] | null;
}
```

## GroupDigests

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare class GroupDigests {
    readonly components: readonly Uint8Array[];
    readonly transaction: Uint8Array;
    readonly manifest: Uint8Array;
    readonly authorization: readonly Uint8Array[];
    constructor(components: readonly Uint8Array[], transaction: Uint8Array, manifest: Uint8Array, authorization: readonly Uint8Array[]);
}
```

## groupedDigests

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function groupedDigests(native: NativeLibrary, prepared: UnsignedGroupTransaction, options?: NativeOperationOptions): Promise<GroupDigests>;
```

## GroupEntry

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare class GroupEntry {
    #private;
    readonly account: number;
    readonly purpose: 0 | 1 | 2;
    readonly group: number;
    readonly position: number;
    constructor(account: number, purpose: 0 | 1 | 2, group: number, position: number, publicKey: Uint8Array, nonce: Uint8Array);
    get publicKey(): Uint8Array;
    get nonce(): Uint8Array;
    encode(): Uint8Array;
}
```

## GroupFeePlanner

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare class GroupFeePlanner {
    readonly groups: GroupManager;
    readonly database: GroupManager['database'];
    constructor(groups: GroupManager);
    issueChange(operation: string, group: WalletGroup, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<GroupAddress>;
    preview(selection: GroupSelectionPlan, recipients: readonly TransactionOutput[], options: Omit<FundGroupedOptions, 'changeAddress'> & {
        readonly change: GroupAddress;
    }): Promise<GroupFundingPreview>;
}
```

## GroupFundingPreview

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare class GroupFundingPreview extends FundingPreview {
    readonly selection: GroupSelectionPlan;
    readonly prepared: UnsignedGroupTransaction | UnsignedStandardTransaction;
}
```

## GroupInput

Runtime export; source: `wallet-group-selection.ts`.

```ts
export declare class GroupInput {
    #private;
    readonly outputSequence: bigint;
    readonly groupId: string;
    constructor(outputSequence: bigint, groupId: string, publicKey: Uint8Array, nonce: Uint8Array);
    get publicKey(): Uint8Array;
    get nonce(): Uint8Array;
}
```

## GroupInventory

Runtime export; source: `exchange-mercaweave.ts`.

```ts
export declare class GroupInventory {
    readonly scheme: 'STANDARD_PQ' | 'MERCAWEAVE';
    readonly groupId: string | null;
    readonly units: bigint;
    readonly estimatedSignatures: bigint;
    readonly estimatedAuthorizationBytes: bigint;
    readonly candidateViewComplete: boolean;
    readonly inputs: readonly WithdrawalInput[];
    constructor(scheme: 'STANDARD_PQ' | 'MERCAWEAVE', groupId: string | null, inputs: readonly WithdrawalInput[], units: bigint, estimatedSignatures: bigint, estimatedAuthorizationBytes: bigint, candidateViewComplete?: boolean);
}
```

## groupIssuanceDigest

Runtime export; source: `wallet-group-recovery.ts`.

```ts
export declare function groupIssuanceDigest(groups: GroupManager, group: WalletGroup): string;
```

## GroupManager

Runtime export; source: `wallet-groups.ts`.

```ts
export declare class GroupManager {
    #private;
    readonly database: WalletDatabase;
    readonly policy: GroupPolicy;
    constructor(database: WalletDatabase, options?: GroupManagerOptions);
    current(group: WalletGroup): StoredGroup;
    capabilities(): Readonly<Record<string, boolean>>;
    create(operation: string, options: NativeOperationOptions & {
        readonly account?: number;
        readonly purpose?: 0 | 1 | 2;
        readonly label?: string;
        readonly authorize: true;
    }): Promise<WalletGroup>;
    inspect(group: WalletGroup): WalletGroup;
    page(options?: Parameters<GroupStore['page']>[0]): readonly WalletGroup[];
    label(operation: string, group: WalletGroup, value: string, options: {
        readonly authorize: true;
    }): WalletGroup;
    retire(operation: string, group: WalletGroup, options: {
        readonly authorize: true;
    }): WalletGroup;
    receiveCore(operation: string, options: NativeOperationOptions & {
        readonly account?: number;
        readonly purpose?: 'receive' | 'change' | 'mining';
        readonly label?: string;
        readonly authorize: true;
    }): Promise<Address>;
    trustMonitoringSigner(operation: string, commitment: Uint8Array, options: {
        readonly evidenceSha256: string;
        readonly replaceCurrent?: Uint8Array;
        readonly authorize: true;
    }): void;
    publicRecords(options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<GroupRecords>;
    monitoringCertificate(records: GroupRecords, options: NativeOperationOptions & {
        readonly authorize: true;
    }): Promise<readonly [MonitoringCertificate, readonly [number, number, number]]>;
    importRecords(operation: string, data: Uint8Array, options: NativeOperationOptions & {
        readonly certificate?: MonitoringCertificate;
        readonly authorize: true;
    }): Promise<readonly WalletGroup[]>;
    restoreGroups(operation: string, data: Uint8Array, options: NativeOperationOptions & {
        readonly certificate?: MonitoringCertificate;
        readonly authorize: true;
    }): Promise<readonly WalletGroup[]>;
}
```

## GroupManagerOptions

Type-only export; source: `wallet-groups.ts`.

```ts
export interface GroupManagerOptions {
    readonly wallet?: EncryptedWallet;
    readonly native?: NativeLibrary;
    readonly coreWallet?: WalletClient;
    readonly policy?: GroupPolicy;
}
```

## groupManifest

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function groupManifest(groups: readonly AuthorizationGroup[]): Uint8Array;
```

## GroupMember

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare class GroupMember {
    #private;
    readonly inputIndex: number;
    constructor(inputIndex: number, publicKey: Uint8Array, nonce: Uint8Array);
    get publicKey(): Uint8Array;
    get nonce(): Uint8Array;
}
```

## GroupMonitor

Runtime export; source: `wallet-group-balances.ts`.

```ts
export declare class GroupMonitor {
    #private;
    readonly groups: GroupManager;
    readonly provider: BlockchainProvider;
    readonly database: GroupManager['database'];
    readonly policy: GroupBalancePolicy;
    readonly sync: WalletSynchronizer;
    constructor(groups: GroupManager, provider: BlockchainProvider, options?: {
        readonly policy?: GroupBalancePolicy;
        readonly syncPolicy?: SyncPolicy;
    });
    step(options?: CallOptions): Promise<SyncProgress>;
    walletBalances(options?: CallOptions): Promise<BalanceSnapshot>;
    balances(group?: WalletGroup | null, options?: CallOptions & {
        readonly address?: GroupAddress;
        readonly restart?: boolean;
    }): Promise<GroupBalanceSnapshot>;
}
```

## GroupOrigin

Type-only export; source: `wallet-group-store.ts`.

```ts
export type GroupOrigin = 'DERIVED' | 'RECOVERED' | 'WATCH_ONLY' | 'CORE_BACKED';
```

## GroupPolicy

Runtime export; source: `wallet-groups.ts`.

```ts
export declare class GroupPolicy {
    readonly maximumImportGroups: number;
    readonly maximumImportRecords: number;
    constructor(options?: {
        readonly maximumImportGroups?: number;
        readonly maximumImportRecords?: number;
    });
}
```

## GroupPSBT

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare class GroupPSBT extends StandardPSBT {
    static parse(value: string | Uint8Array): GroupPSBT;
    protected validateInputs(): void;
    prepared(native: NativeLibrary, network: NetworkParameters, options: GroupPSBTOptions): Promise<UnsignedGroupTransaction>;
    inspect(native: NativeLibrary, network: NetworkParameters, options: GroupPSBTOptions): Promise<GroupPSBTInspection>;
    finalize(native: NativeLibrary, network: NetworkParameters, options: NativeOperationOptions & {
        readonly limits: FeeLimits;
        readonly resources?: TransactionResources;
        readonly candidateHeight?: bigint;
    }): Promise<Uint8Array>;
    merge(other: StandardPSBT): GroupPSBT;
}
```

## GroupPSBTInspection

Type-only export; source: `transactions-group-psbt.ts`.

```ts
export interface GroupPSBTInspection {
    readonly prepared: UnsignedGroupTransaction;
    readonly complete: readonly boolean[];
    readonly witnesses: readonly (readonly Uint8Array[])[];
}
```

## GroupPSBTOptions

Type-only export; source: `transactions-group-psbt.ts`.

```ts
export interface GroupPSBTOptions extends NativeOperationOptions {
    readonly candidateHeight: bigint;
    readonly resources?: TransactionResources;
}
```

## GroupRecords

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare class GroupRecords {
    #private;
    readonly network: NetworkParameters;
    readonly entries: readonly GroupEntry[];
    constructor(network: NetworkParameters, entries: readonly GroupEntry[], mac: Uint8Array);
    get mac(): Uint8Array;
    get metadata(): Uint8Array;
    get serialized(): Uint8Array;
    encode(): Uint8Array;
    static parse(data: Uint8Array, network: NetworkParameters): GroupRecords;
    verifyPublic(native: NativeLibrary, options?: NativeOperationOptions): Promise<void>;
    verifyPrivate(master: MasterSeed, options?: NativeLockOptions & {
        readonly maximumGroups?: number;
    }): Promise<void>;
}
```

## GroupRecoveryPolicy

Runtime export; source: `wallet-group-recovery.ts`.

```ts
export declare class GroupRecoveryPolicy {
    readonly groupsPerStep: number;
    constructor(options?: {
        readonly groupsPerStep?: number;
    });
}
```

## GroupSelectionPlan

Runtime export; source: `wallet-group-selection.ts`.

```ts
export declare class GroupSelectionPlan extends SelectionPlan {
    constructor(base: SelectionPlan, entries: readonly GroupInput[], resources?: TransactionResources, candidateLimitReached?: boolean);
    get groupInputs(): readonly GroupInput[];
    get resources(): TransactionResources;
    get candidateLimitReached(): boolean;
    get metrics(): FeeSize;
    approval(): Readonly<Record<string, RPCInput>>;
}
```

## GroupSelectionPolicy

Runtime export; source: `wallet-group-selection.ts`.

```ts
export declare class GroupSelectionPolicy {
    readonly strategy: GroupSelectionStrategy;
    readonly maximumCandidates: number;
    readonly maximumInputs: number;
    readonly pageSize: number;
    readonly minimumConfirmations: number;
    readonly selectedGroups: readonly string[];
    readonly maximumStrategyTrials: number;
    constructor(options?: {
        readonly strategy?: GroupSelectionStrategy;
        readonly maximumCandidates?: number;
        readonly maximumInputs?: number;
        readonly pageSize?: number;
        readonly minimumConfirmations?: number;
        readonly selectedGroups?: readonly string[];
        readonly maximumStrategyTrials?: number;
    });
}
```

## GroupSelectionStrategy

Type-only export; source: `wallet-selection.ts`.

```ts
export type GroupSelectionStrategy = 'automatic' | 'prefer_mercaweave' | 'lowest_estimated_fee' | 'standard_only' | 'selected_groups' | 'manual' | 'consolidation';
```

## GroupWalletPSBT

Runtime export; source: `wallet-group-psbt.ts`.

```ts
export declare class GroupWalletPSBT {
    #private;
    readonly groups: GroupManager;
    readonly candidateHeight: bigint;
    constructor(groups: GroupManager, candidateHeight: bigint);
    get database(): WalletPSBT['database'];
    get store(): WalletPSBT['store'];
    approve(...args: Parameters<WalletPSBT['approve']>): Promise<PSBTApproval>;
    export(...args: Parameters<WalletPSBT['export']>): GroupPSBT;
    sign(...args: Parameters<WalletPSBT['sign']>): Promise<GroupPSBT>;
    accept(...args: Parameters<WalletPSBT['accept']>): Promise<Uint8Array>;
    result(...args: Parameters<WalletPSBT['result']>): GroupPSBT;
    cancelUnsigned(...args: Parameters<WalletPSBT['cancelUnsigned']>): void;
}
```

## GroupWalletRecovery

Runtime export; source: `wallet-group-recovery.ts`.

```ts
export declare class GroupWalletRecovery {
    #private;
    readonly groups: GroupManager;
    readonly database: GroupManager['database'];
    readonly policy: GroupRecoveryPolicy;
    constructor(groups: GroupManager, provider?: BlockchainProvider | null, options?: Omit<WalletRecoveryOptions, 'wallet'> & {
        readonly policy?: GroupRecoveryPolicy;
    });
    get monitor(): WalletRecovery['monitor'];
    issuanceDigest(group: WalletGroup): string;
    restoreDistribution(records: readonly (readonly [WalletGroup, string, number])[], options: {
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): void;
    restoreRetirement(operation: string, group: WalletGroup, options: {
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): void;
    attestGroup(group: WalletGroup, options: {
        readonly expectedDigest: string;
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): void;
    attestNamespaces(records: readonly (readonly [number, 0 | 1 | 2, number])[], options: {
        readonly expectedNamespaceCount: bigint;
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): void;
    attestIssuance(...args: Parameters<WalletRecovery['attestIssuance']>): void;
    attestFinancialReconciliation(...args: Parameters<WalletRecovery['attestFinancialReconciliation']>): void;
    authorizeOfflineCustody(options: Parameters<WalletRecovery['authorizeOfflineCustody']>[0]): Promise<RecoveryProgress>;
    step(options?: CallOptions): Promise<RecoveryProgress>;
}
```

## GroupWalletSigner

Runtime export; source: `wallet-group-signing.ts`.

```ts
export declare class GroupWalletSigner {
    #private;
    readonly groups: GroupManager;
    readonly selector: GroupCoinSelector;
    constructor(groups: GroupManager, provider: BlockchainProvider, options?: {
        readonly selectionPolicy?: GroupSelectionPolicy;
        readonly resources?: TransactionResources;
        readonly dustRate?: FeeRate;
    });
    get database(): StandardWalletSigner['database'];
    get store(): StandardWalletSigner['store'];
    get signing(): StandardWalletSigner['signing'];
    approve(...args: Parameters<StandardWalletSigner['approve']>): Promise<Awaited<ReturnType<StandardWalletSigner['approve']>>>;
    sign(...args: Parameters<StandardWalletSigner['sign']>): Promise<SignedPayment>;
    evidence(...args: Parameters<StandardWalletSigner['evidence']>): Promise<SignedPayment>;
}
```

## Hash256Text

Type-only export; source: `contracts.ts`.

```ts
export type Hash256Text = string & {
    readonly __hash256: unique symbol;
};
```

## hashIdentifier

Runtime export; source: `rpc-models.ts`.

```ts
export declare function hashIdentifier(value: unknown): string;
```

## HeaderPage

Type-only export; source: `wallet-provider.ts`.

```ts
export interface HeaderPage {
    readonly headers: readonly BlockHeader[];
    readonly cursor: BlockCursor;
    readonly observedTip: BlockCursor;
    readonly completeAtObservedTip: boolean;
}
```

## hexBytes

Runtime export; source: `rpc-models.ts`.

```ts
export declare function hexBytes(value: unknown, maximumBytes?: number): Uint8Array;
```

## HistoricalAvailability

Runtime export; source: `blockchain.ts`.

```ts
export declare enum HistoricalAvailability {
    PRUNED = "PRUNED",
    NOT_DOWNLOADED = "NOT_DOWNLOADED",
    UNKNOWN = "UNKNOWN",
    BODY_EXPECTED = "BODY_EXPECTED"
}
```

## historicalTotal

Runtime export; source: `amounts.ts`.

```ts
export declare function historicalTotal(values: Iterable<bigint>, options: {
    maxEntries: number;
    maxDigits: number;
}): bigint;
```

## HistoryOutput

Type-only export; source: `exchange-store-history.ts`.

```ts
export interface HistoryOutput {
    readonly vout: bigint;
    readonly units: bigint;
    readonly script: string;
    readonly coinbase: boolean;
}
```

## HistoryRow

Type-only export; source: `exchange-store-history.ts`.

```ts
export interface HistoryRow {
    readonly txid: string;
    readonly cursor: string | readonly [bigint, string];
}
```

## HTTPError

Runtime export; source: `errors.ts`.

```ts
export declare class HTTPError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## HTTPTransport

Runtime export; source: `rpc-transport.ts`.

```ts
export declare class HTTPTransport implements Transport {
    #private;
    readonly endpoint: Endpoint;
    readonly requestLimit: number;
    readonly responseLimit: number;
    constructor(endpoint: Endpoint, options?: TransportOptions);
    setConnectionVerifier(verifier: ConnectionVerifier): void;
    request(payload: Uint8Array, credentials: Credentials, options?: RequestOptions): Promise<TransportResponse>;
    close(): void;
}
```

## IdempotentLedgerConsumer

Type-only export; source: `exchange-accounting.ts`.

```ts
export interface IdempotentLedgerConsumer {
    accept(event: ExchangeEvent): void | Promise<void>;
}
```

## InboxNotification

Runtime export; source: `merchant-webhooks.ts`.

```ts
export declare class InboxNotification {
    #private;
    readonly sequence: bigint;
    readonly eventId: string;
    readonly duplicate: boolean;
    readonly acknowledged: boolean;
    constructor(sequence: bigint, eventId: string, body: Uint8Array, duplicate?: boolean, acknowledged?: boolean);
    get body(): Uint8Array;
}
```

## IndependentMerchantConsolidation

Runtime export; source: `merchant-consolidation.ts`.

```ts
export declare class IndependentMerchantConsolidation {
    readonly merchants: MerchantStore;
    readonly merchant: string;
    readonly planner: GroupConsolidationPlanner;
    readonly walletId: string;
    readonly store: MerchantStore['store'];
    readonly instance: string;
    readonly allowed: readonly Address[];
    constructor(merchants: MerchantStore, merchant: string, planner: GroupConsolidationPlanner, options: {
        readonly allowedDestinations: readonly Address[];
        readonly configurationId?: string;
        readonly authorize?: true;
    });
    preview(destination: Address, options: CallOptions & {
        readonly rate: FeeRate;
        readonly limits: FeeLimits;
        readonly explicitInputs?: readonly OutPoint[];
    }): Promise<GroupConsolidationPreview>;
}
```

## IndependentMerchantIssuer

Runtime export; source: `merchant-addresses.ts`.

```ts
export declare class IndependentMerchantIssuer {
    readonly manager: AddressManager | GroupAddressManager;
    readonly database: WalletDatabase;
    readonly binding: MerchantWalletBinding;
    readonly context: Readonly<Record<string, RPCInput>>;
    constructor(manager: AddressManager | GroupAddressManager, options?: {
        readonly group?: WalletGroup;
    });
    readonly group: WalletGroup | null;
    checkBinding(): void;
    issue(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
    recover(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
}
```

## InputReservation

Runtime export; source: `wallet-selection.ts`.

```ts
export declare class InputReservation {
    readonly operation: string;
    readonly claim: string;
    readonly operationVersion: bigint;
    readonly state: string;
    readonly inputSequences: readonly bigint[];
    constructor(operation: string, claim: string, operationVersion: bigint, inputSequences: readonly bigint[], state: string);
}
```

## InternalError

Runtime export; source: `errors.ts`.

```ts
export declare class InternalError extends ResourceError {
}
```

## Invoice

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class Invoice {
    readonly invoiceId: string;
    readonly merchantId: string;
    readonly walletId: string;
    readonly orderReference: string;
    readonly address: Address;
    readonly amount: Amount;
    readonly createdAt: bigint;
    readonly expiresAt: bigint;
    readonly requiredConfirmations: number;
    readonly state: InvoiceState;
    readonly revision: bigint;
    constructor(invoiceId: string, merchantId: string, walletId: string, orderReference: string, address: Address, amount: Amount, createdAt: bigint, expiresAt: bigint, requiredConfirmations: number, state: InvoiceState, revision: bigint);
    get genesisHash(): string;
    get addressScheme(): MerchantAddressScheme;
    expiredAt(timestamp: bigint): boolean;
    paymentRequest(options?: Omit<PaymentURIOptions, 'amount' | 'required'>): PaymentURI;
}
```

## InvoiceCreateOptions

Type-only export; source: `merchant-invoices.ts`.

```ts
export interface InvoiceCreateOptions extends CallOptions {
    readonly scheme?: MerchantAddressScheme;
    readonly createdAt?: bigint;
    readonly lifetimeSeconds?: bigint;
    readonly requiredConfirmations?: number;
    readonly handlingPolicy?: InvoiceHandlingPolicy;
    readonly authorize: true;
}
```

## InvoiceFunding

Runtime export; source: `merchant-handling.ts`.

```ts
export declare class InvoiceFunding {
    readonly requested: Amount;
    readonly everObservedUnits: bigint;
    readonly knownActiveUnits: bigint;
    readonly currentActiveUnits: bigint | null;
    readonly currentLateUnits: bigint | null;
    readonly everLateUnits: bigint;
    readonly currentSettledUnits: bigint | null;
    readonly funding: 'UNKNOWN' | 'UNPAID' | 'PARTIAL' | 'EXACT' | 'EXCESS';
    readonly timing: 'LATE_DISCOVERY' | 'EXPIRED_UNPAID' | 'EXPIRED_WITH_RECEIPTS_OR_UNKNOWN' | 'ACTIVE';
    readonly expired: boolean;
    readonly sourceCurrent: boolean;
    readonly reviewReasons: readonly string[];
    constructor(requested: Amount, everObservedUnits: bigint, knownActiveUnits: bigint, currentActiveUnits: bigint | null, currentLateUnits: bigint | null, everLateUnits: bigint, currentSettledUnits: bigint | null, funding: 'UNKNOWN' | 'UNPAID' | 'PARTIAL' | 'EXACT' | 'EXCESS', timing: 'LATE_DISCOVERY' | 'EXPIRED_UNPAID' | 'EXPIRED_WITH_RECEIPTS_OR_UNKNOWN' | 'ACTIVE', expired: boolean, reviewReasons: readonly string[], sourceCurrent: boolean);
    get remainingRequestedUnits(): bigint | null;
    get excessUnits(): bigint | null;
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## InvoiceHandlingPolicy

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class InvoiceHandlingPolicy {
    readonly latePayments: 'REVIEW' | 'ACCEPT';
    readonly excessPayments: 'REVIEW' | 'ACCEPT';
    readonly version = 1;
    constructor(options?: {
        readonly latePayments?: 'REVIEW' | 'ACCEPT';
        readonly excessPayments?: 'REVIEW' | 'ACCEPT';
        readonly version?: 1;
    });
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## InvoiceLifecycle

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class InvoiceLifecycle extends InvoiceReader {
    constructor(merchants: MerchantStore, merchant: string);
    protected transition(invoice: string, target: InvoiceState, now: bigint): Invoice;
    expire(invoice: string, options: {
        readonly now?: bigint;
        readonly authorize: true;
    }): Invoice;
    cancel(invoice: string, options: {
        readonly authorize: true;
    }): Invoice;
}
```

## InvoicePaymentHandling

Runtime export; source: `merchant-handling.ts`.

```ts
export declare class InvoicePaymentHandling {
    #private;
    readonly engine: MerchantSettlementEngine;
    readonly monitor: MerchantSettlementEngine['monitor'];
    readonly source: MerchantSettlementEngine['source'];
    readonly store: MerchantSettlementEngine['store'];
    readonly instance: string;
    readonly merchant: string;
    readonly name: string;
    constructor(engine: MerchantSettlementEngine);
    policy(invoice: string): InvoiceHandlingPolicy;
    step(options?: CallOptions & {
        readonly maximumRows?: number;
    }): Promise<MerchantWork>;
    snapshot(invoice: string, options?: CallOptions & {
        readonly now?: bigint;
    }): Promise<InvoiceFunding>;
    close(): void;
}
```

## InvoicePolicy

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class InvoicePolicy {
    readonly lifetimeSeconds: bigint;
    readonly requiredConfirmations: number;
    constructor(options?: {
        readonly lifetimeSeconds?: bigint;
        readonly requiredConfirmations?: number;
    });
    get settlementPolicy(): ConfirmationPolicy;
}
```

## InvoiceReader

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class InvoiceReader {
    readonly merchants: MerchantStore;
    readonly merchant: string;
    readonly store: SQLiteExchangeStore;
    readonly instance: string;
    constructor(merchants: MerchantStore, merchant: string);
    get(invoice: string): Invoice | null;
    page(options?: {
        readonly after?: string;
        readonly limit?: number;
    }): readonly Invoice[];
}
```

## InvoiceService

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare class InvoiceService extends InvoiceLifecycle {
    readonly allocator: MerchantAddressAllocator;
    readonly provider: BlockchainProvider;
    readonly policy: InvoicePolicy;
    constructor(allocator: MerchantAddressAllocator, provider: BlockchainProvider, options?: {
        readonly policy?: InvoicePolicy;
    });
    readiness(scheme: MerchantAddressScheme, options?: CallOptions): Promise<ProviderStatus>;
    create(invoice: string, orderReference: string, amount: Amount, options: InvoiceCreateOptions): Promise<Invoice>;
}
```

## InvoiceState

Runtime export; source: `merchant-invoices.ts`.

```ts
export declare enum InvoiceState {
    CREATED = "CREATED",
    AWAITING_PAYMENT = "AWAITING_PAYMENT",
    PAYMENT_DETECTED = "PAYMENT_DETECTED",
    PARTIALLY_PAID = "PARTIALLY_PAID",
    CONFIRMING = "CONFIRMING",
    PAID = "PAID",
    COMPLETED = "COMPLETED",
    EXPIRED = "EXPIRED",
    CANCELLED = "CANCELLED",
    REORGANIZED = "REORGANIZED",
    RECONCILIATION_REQUIRED = "RECONCILIATION_REQUIRED"
}
```

## JournalEvidence

Type-only export; source: `submission-journal.ts`.

```ts
export interface JournalEvidence {
    readonly kind: string;
    readonly evidence: Readonly<Record<string, JSONValue>>;
    readonly state: string;
}
```

## JournalPolicyOptions

Type-only export; source: `submission-journal.ts`.

```ts
export interface JournalPolicyOptions {
    readonly maximumOperations?: bigint | null;
    readonly maximumDatabaseBytes?: bigint | null;
    readonly minimumFreeBytes?: bigint;
    readonly busyTimeoutMs?: number;
    readonly cacheKiB?: number;
    readonly warningUsedPercent?: number;
    readonly criticalUsedPercent?: number;
}
```

## JournalStoragePolicy

Runtime export; source: `submission-journal.ts`.

```ts
export declare class JournalStoragePolicy {
    readonly maximumOperations: bigint | null;
    readonly maximumDatabaseBytes: bigint | null;
    readonly minimumFreeBytes: bigint;
    readonly busyTimeoutMs: number;
    readonly cacheKiB: number;
    readonly warningUsedPercent: number;
    readonly criticalUsedPercent: number;
    constructor(options?: JournalPolicyOptions);
}
```

## JSONRPCCodec

Runtime export; source: `rpc-codec.ts`.

```ts
export declare class JSONRPCCodec {
    #private;
    readonly requestLimit: number;
    readonly responseLimit: number;
    readonly depthLimit: number;
    readonly numericLimit: number;
    readonly batchLimit: number;
    constructor(options?: CodecOptions);
    loads(payload: Uint8Array): JSONValue;
    dumps(value: RPCInput): Uint8Array;
    encode(request: RPCRequest): Uint8Array;
    encodeBatch(requests: readonly RPCRequest[]): Uint8Array;
    decode(payload: Uint8Array, expectedId: string): RPCResponse;
    decodeBatch(payload: Uint8Array, expectedIds: readonly string[]): readonly RPCResponse[];
}
```

## JSONValue

Type-only export; source: `rpc-codec.ts`.

```ts
export type JSONValue = null | boolean | string | bigint | ExactDecimal | readonly JSONValue[] | {
    readonly [key: string]: JSONValue;
};
```

## KeyManager

Runtime export; source: `wallet-keys.ts`.

```ts
export declare class KeyManager {
    #private;
    constructor(session: WalletSession, database: WalletDatabase);
    derive(operation: string, options?: NativeOperationOptions & {
        readonly account?: number;
        readonly branch?: 0 | 1;
    }): Promise<PublicKeyRecord>;
    importChildSeed(operation: string, seed: Uint8Array, options: NativeOperationOptions & {
        readonly network: NetworkParameters;
        readonly authorize: true;
    }): Promise<PublicKeyRecord>;
    page(options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly PublicKeyRecord[];
}
```

## LiquidityMonitor

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class LiquidityMonitor {
    readonly registry: WalletRegistry;
    readonly alias: string;
    readonly policy: LiquidityPolicy;
    constructor(registry: WalletRegistry, alias: string, policy: LiquidityPolicy);
    observe(options?: CallOptions): Promise<LiquidityObservation>;
}
```

## LiquidityObservation

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class LiquidityObservation {
    readonly walletAlias: string;
    readonly status: 'READINESS_REQUIRED' | 'EXCESS_BALANCE' | 'CANDIDATE_LOWER_BOUND' | 'REPLENISHMENT_REQUIRED' | 'WITHIN_TARGET_RANGE';
    readonly available: Amount | null;
    readonly target: Amount;
    readonly complete: boolean;
    readonly automaticExecutionAuthorized = false;
    constructor(walletAlias: string, status: 'READINESS_REQUIRED' | 'EXCESS_BALANCE' | 'CANDIDATE_LOWER_BOUND' | 'REPLENISHMENT_REQUIRED' | 'WITHIN_TARGET_RANGE', available: Amount | null, target: Amount, complete?: boolean);
}
```

## LiquidityPolicy

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class LiquidityPolicy {
    readonly minimum: Amount;
    readonly target: Amount;
    readonly maximum: Amount;
    constructor(minimum: Amount, target: Amount, maximum: Amount);
}
```

## LocalBackupVerifier

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class LocalBackupVerifier implements BackupVerifier {
    #private;
    readonly maximumBytes: bigint;
    constructor(options: {
        readonly assertLocalCore: true;
        readonly maximumBytes?: bigint;
    });
    preflight(nodePath: string, options?: CallOptions): Promise<void>;
    verify(nodePath: string, options?: CallOptions): Promise<BackupEvidence>;
}
```

## MasterSeed

Runtime export; source: `native.ts`.

```ts
export declare class MasterSeed extends Handle {
    private constructor();
    memoryLocked(options?: NativeOperationOptions): Promise<boolean>;
    exportSecret(options: NativeExportOptions): Promise<Uint8Array>;
    keypair(options?: NativeLockOptions): Promise<NativeKeyPair>;
    deriveStandard(genesis: Uint8Array, account: number, branch: 0 | 1, index: number, options?: NativeLockOptions): Promise<NativeKeyPair>;
    deriveMercaWeave(genesis: Uint8Array, account: number, purpose: 0 | 1 | 2, group: number, options?: NativeLockOptions): Promise<NativeKeyPair>;
    private derive;
    addressNonce(genesis: Uint8Array, account: number, purpose: 0 | 1 | 2, group: number, index: number, options?: NativeOperationOptions): Promise<Uint8Array>;
    groupRecordsMAC(genesis: Uint8Array, metadata: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    exportPortable(genesis: Uint8Array, format: 1 | 2, metadata: readonly number[], options: NativeExportOptions): Promise<Uint8Array>;
}
```

## MAX_GROUP_FILE_BYTES

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare const MAX_GROUP_RECORDS = 4096, MAX_GROUP_FILE_BYTES = 8179815;
```

## MAX_GROUP_MEMBERS

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare const MAX_GROUPED_INPUTS = 4096, MAX_GROUPS = 256, MAX_GROUP_MEMBERS = 1024;
```

## MAX_GROUP_RECORDS

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare const MAX_GROUP_RECORDS = 4096, MAX_GROUP_FILE_BYTES = 8179815;
```

## MAX_GROUPED_INPUTS

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare const MAX_GROUPED_INPUTS = 4096, MAX_GROUPS = 256, MAX_GROUP_MEMBERS = 1024;
```

## MAX_GROUPS

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare const MAX_GROUPED_INPUTS = 4096, MAX_GROUPS = 256, MAX_GROUP_MEMBERS = 1024;
```

## MAX_MONEY

Runtime export; source: `amounts.ts`.

```ts
export declare const MAX_MONEY = 999999999999999999n;
```

## MAX_PSBT_BYTES

Runtime export; source: `transactions-psbt.ts`.

```ts
export declare const PSBT_PUBLIC_KEY = "fc094d657263617475726101", PSBT_SIGNATURE = "fc094d657263617475726102", MAX_PSBT_BYTES = 8388608;
```

## MAX_RAW_BYTES

Runtime export; source: `transactions-wire.ts`.

```ts
export declare const MAX_RAW_BYTES = 8388608;
```

## measureAuthorization

Runtime export; source: `fees.ts`.

```ts
export declare function measureAuthorization(transaction: Transaction, inputScripts: ReadonlyMap<string, string>): AuthorizationMeasurement;
```

## MempoolSnapshot

Type-only export; source: `wallet-provider.ts`.

```ts
export interface MempoolSnapshot {
    readonly nodeSequence: bigint;
    readonly transactionIds: readonly string[];
    readonly fingerprint: string;
    readonly tipHash: string;
}
```

## MercaturaError

Runtime export; source: `errors.ts`.

```ts
export declare class MercaturaError extends Error {
    readonly sdkCode: number;
    readonly name: string;
    readonly category: string;
    readonly executionState: ExecutionState;
    readonly retryable: boolean;
    readonly reconciliationRequired: boolean;
    readonly coreRpcCode: number | undefined;
    readonly httpStatus: number | undefined;
    constructor(sdkCode: number, _untrustedMessage?: string, options?: ErrorOptions, categoryConstraint?: string);
    toJSON(): ErrorRecord;
    toString(): string;
}
```

## MercaWeaveOptimizer

Runtime export; source: `exchange-mercaweave.ts`.

```ts
export declare class MercaWeaveOptimizer {
    #private;
    readonly registry: WalletRegistry;
    readonly alias: string;
    readonly exchange: WalletRegistry['exchange'];
    readonly store: WalletRegistry['store'];
    readonly instance: string;
    constructor(registry: WalletRegistry, alias: string);
    inventory(options?: CallOptions): Promise<readonly GroupInventory[]>;
    planInputs(amount: Amount, options?: CallOptions & {
        readonly maximumFee?: Amount;
        readonly maximumInputs?: number;
    }): Promise<ExchangeInputPlan>;
    consolidationCandidates(options?: CallOptions & {
        readonly minimumInputs?: number;
    }): Promise<readonly GroupInventory[]>;
}
```

## MERCHANT_EVENT_TYPES

Runtime export; source: `merchant-events.ts`.

```ts
export declare const MERCHANT_EVENT_TYPES: readonly ["INVOICE_CREATED", "PAYMENT_DETECTED", "PARTIAL_PAYMENT", "REQUESTED_AMOUNT_RECEIVED", "EXCESS_PAYMENT", "INVOICE_EXPIRED", "INVOICE_CANCELLED", "LATE_PAYMENT_DISCOVERED", "SETTLEMENT", "CONFIRMATION_LOSS", "REFUND_AUTHORIZED", "REFUND_SUBMITTED", "REFUND_CONFIRMED", "RECONCILIATION_REQUIRED"];
```

## MerchantAccessAdmin

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantAccessAdmin {
    readonly processor: MerchantProcessor;
    constructor(processor: MerchantProcessor);
    grant(merchant: string, actor: string, grant: string, permissions: readonly MerchantPermission[], options: {
        readonly authorize: true;
    }): MerchantClient;
    revoke(merchant: string, actor: string, grant: string, options: {
        readonly authorize: true;
    }): void;
}
```

## MerchantAddressAllocator

Runtime export; source: `merchant-addresses.ts`.

```ts
export declare class MerchantAddressAllocator {
    readonly store: MerchantStore;
    readonly merchant: string;
    readonly issuer: MerchantIssuer;
    constructor(store: MerchantStore, merchant: string, issuer: MerchantIssuer);
    checkBinding(options?: CallOptions): Promise<void>;
    allocate(invoice: string, orderReference: string, options: MerchantIssuanceOptions & {
        readonly scheme?: MerchantAddressScheme;
        readonly details?: Readonly<Record<string, RPCInput>>;
    }): Promise<MerchantAllocation>;
    reconcile(invoice: string, options: MerchantIssuanceOptions): Promise<MerchantAllocation>;
}
```

## MerchantAddressScheme

Type-only export; source: `merchant-storage.ts`.

```ts
export type MerchantAddressScheme = 'STANDARD_PQ' | 'MERCAWEAVE';
```

## MerchantAllocation

Runtime export; source: `merchant-storage.ts`.

```ts
export declare class MerchantAllocation {
    readonly merchantId: string;
    readonly invoiceId: string;
    readonly orderReference: string;
    readonly walletId: string;
    readonly operationId: string;
    readonly state: 'CLAIMED' | 'READY';
    readonly reservedAt: bigint;
    readonly address: Address | null;
    readonly request: Readonly<Record<string, JSONValue>>;
    constructor(merchantId: string, invoiceId: string, orderReference: string, walletId: string, operationId: string, state: 'CLAIMED' | 'READY', reservedAt: bigint, address: Address | null, request: Readonly<Record<string, JSONValue>>);
}
```

## MerchantAllocationOptions

Type-only export; source: `merchant-storage.ts`.

```ts
export interface MerchantAllocationOptions {
    readonly scheme?: MerchantAddressScheme;
    readonly details?: Readonly<Record<string, RPCInput>>;
    readonly authorize: true;
}
```

## MerchantClient

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantClient {
    readonly actor: string;
    readonly grant: string;
    constructor(scope: MerchantScope, actor: string, grant: string);
    require(permission: MerchantPermission, options?: {
        readonly active?: boolean;
    }): void;
    invoice(invoice: string): import("./merchant-invoices.js").Invoice | null;
    invoices(options?: Parameters<ReturnType<MerchantScope['invoices']>['page']>[0]): readonly import("./merchant-invoices.js").Invoice[];
    paymentTotals(invoice: string, options?: CallOptions): Promise<import("./merchant-payments.js").PaymentTotals>;
    lifecycle(invoice: string, options: {
        readonly cancel?: boolean;
        readonly now?: bigint;
        readonly authorize: true;
    }): import("./merchant-invoices.js").Invoice;
    issuer(service: InvoiceService): MerchantInvoiceAPI;
    monitor(source: MerchantReceiptSource, options?: CallOptions): Promise<MerchantMonitorAPI>;
    events(store: SQLiteEventStore): MerchantEventsAPI;
    finance<S extends MerchantFinancialService>(service: S): MerchantFinanceAPI<S>;
}
```

## MerchantColdTreasury

Runtime export; source: `merchant-treasury.ts`.

```ts
export declare class MerchantColdTreasury extends MerchantFinanceBase<TreasuryService> {
    #private;
    private constructor();
    static open(merchants: MerchantStore, merchant: string, engine: TreasuryService, options?: CallOptions): Promise<MerchantColdTreasury>;
    custodyIdentity(local: string): string;
    registerCustody(local: string, manifest: OfflineCustodyManifest, options: CallOptions & {
        readonly authorize: true;
    }): Promise<void>;
    authorizeTransfer(local: string, options: MerchantFinancialAuthorization & {
        readonly custodyId: string;
        readonly destination: Address;
    }): Promise<MerchantFinancialOperation>;
    requestReplenishment(local: string, options: MerchantFinancialAuthorization & {
        readonly custodyId: string;
    }): Promise<TreasuryEnvelope>;
    claimReplenishment(local: string, options?: CallOptions): Promise<OperationClaim>;
    importReplenishment(local: string, claim: OperationClaim, artifact: TreasuryEnvelope | Readonly<Record<string, RPCInput>>, options: CallOptions & {
        readonly authorize: true;
    }): Promise<MerchantFinancialOperation>;
    broadcastReplenishment(local: string, claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<MerchantFinancialOperation>;
    recoverReplenishment(local: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    protected beforePerform(original: MerchantFinancialOperation, method: MerchantFinancialMethod, options: CallOptions): Promise<void>;
}
```

## MerchantConsolidation

Runtime export; source: `merchant-consolidation.ts`.

```ts
export declare class MerchantConsolidation extends MerchantFinanceBase<ConsolidationService> {
    readonly targetWalletId: string;
    private constructor();
    protected get registryRole(): 'deposit';
    protected gate(active: boolean, options: CallOptions): Promise<void>;
    static open(merchants: MerchantStore, merchant: string, engine: ConsolidationService, options?: CallOptions & {
        readonly configurationId?: string;
        readonly authorize?: true;
    }): Promise<MerchantConsolidation>;
    preview(options: CallOptions & {
        readonly rate: FeeRate;
        readonly feeLimits: FeeLimits;
    }): Promise<MerchantConsolidationPreview | null>;
    authorize(local: string, options: CallOptions & {
        readonly preview: MerchantConsolidationPreview;
        readonly feeLimits: FeeLimits;
        readonly approvalEvidence?: RPCInput;
        readonly authorize: true;
    }): Promise<MerchantFinancialOperation>;
}
```

## MerchantConsolidationPreview

Runtime export; source: `merchant-consolidation.ts`.

```ts
export declare class MerchantConsolidationPreview {
    readonly merchantId: string;
    readonly walletId: string;
    readonly targetWalletId: string;
    readonly plan: ConsolidationPreview;
    readonly financialAuthorization = false;
    readonly reservationCreated = false;
    readonly comparison: Readonly<Record<string, JSONValue>>;
    constructor(merchantId: string, walletId: string, targetWalletId: string, plan: ConsolidationPreview, comparison: Readonly<Record<string, RPCInput>>);
}
```

## merchantCustodyIdentity

Runtime export; source: `merchant-treasury.ts`.

```ts
export declare function merchantCustodyIdentity(instance: string, merchant: string, local: string): string;
```

## MerchantEvent

Runtime export; source: `merchant-events.ts`.

```ts
export declare class MerchantEvent {
    #private;
    readonly sequence: string;
    readonly eventId: string;
    readonly eventType: string;
    readonly replay: boolean;
    constructor(sequence: string, eventId: string, eventType: string, body: Uint8Array, replay?: boolean);
    get body(): Uint8Array;
}
```

## MerchantEventsAPI

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantEventsAPI {
    #private;
    constructor(client: MerchantClient, stream: MerchantEventStream);
    publish(options?: Parameters<MerchantEventStream['publish']>[0]): Readonly<{
        published: number;
        released: number;
        sourceAfter: bigint;
        complete: boolean;
    }>;
    subscribe(consumer: string): void;
    read(consumer: string, options?: Parameters<MerchantEventStream['read']>[1]): readonly import("./merchant-events.js").MerchantEvent[];
    acknowledge(consumer: string, sequence: string): void;
    closeSubscription(consumer: string): void;
}
```

## MerchantEventStream

Runtime export; source: `merchant-events.ts`.

```ts
export declare class MerchantEventStream extends InvoiceReader {
    readonly events: SQLiteEventStore;
    constructor(merchants: MerchantStore, merchant: string, events: SQLiteEventStore);
    static identity(store: MerchantStore, merchant: string): Readonly<Record<string, RPCInput>>;
    publish(options?: {
        readonly maximumRows?: number;
    }): Readonly<{
        published: number;
        released: number;
        sourceAfter: bigint;
        complete: boolean;
    }>;
    subscribe(consumer: string): void;
    closeSubscription(consumer: string): void;
    read(consumer: string, options?: {
        readonly limit?: number;
    }): readonly MerchantEvent[];
    acknowledge(consumer: string, sequence: string): void;
    dispatchCallbacks(consumer: string, callback: (event: MerchantEvent) => unknown | Promise<unknown>, options?: {
        readonly maximumEvents?: number;
    }): Promise<number>;
}
```

## MerchantFinanceAPI

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantFinanceAPI<S extends MerchantFinancialService = MerchantFinancialService> {
    #private;
    constructor(client: MerchantClient, service: S);
    preview(...args: Args<S, 'preview'>): Result<S, 'preview'>;
    balance(...args: Args<S, 'balance'>): Result<S, 'balance'>;
    get(local: string): S extends RefundService ? ReturnType<RefundService['getRefund']> : S extends IndependentMerchantConsolidation ? never : ReturnType<MerchantPayouts['get']>;
    authorizeRefund(...args: S extends RefundService ? Parameters<RefundService['authorize']> : never): Result<RefundService, 'authorize'>;
    authorizePayout(...args: Args<S, 'authorizePayout'>): Result<S, 'authorizePayout'>;
    authorizeBatch(...args: Args<S, 'authorizeBatch'>): Result<S, 'authorizeBatch'>;
    authorizeTransfer(...args: Args<S, 'authorizeTransfer'>): Result<S, 'authorizeTransfer'>;
    requestReplenishment(...args: Args<S, 'requestReplenishment'>): Result<S, 'requestReplenishment'>;
    authorizeConsolidation(...args: S extends MerchantConsolidation ? Parameters<MerchantConsolidation['authorize']> : never): Result<MerchantConsolidation, 'authorize'>;
    claim(...args: Args<S, 'claim'>): Result<S, 'claim'>;
    reserve(...args: Args<S, 'reserve'>): Result<S, 'reserve'>;
    construct(...args: Args<S, 'construct'>): Result<S, 'construct'>;
    fund(...args: Args<S, 'fund'>): Result<S, 'fund'>;
    sign(...args: Args<S, 'sign'>): Result<S, 'sign'>;
    validate(...args: Args<S, 'validate'>): Result<S, 'validate'>;
    broadcast(...args: Args<S, 'broadcast'>): Result<S, 'broadcast'>;
    reconcile(...args: Args<S, 'reconcile'>): Result<S, 'reconcile'>;
    cancel(...args: Args<S, 'cancel'>): Result<S, 'cancel'>;
    recoverSubmission(...args: Args<S, 'recoverSubmission'>): Result<S, 'recoverSubmission'>;
    enqueue(...args: Args<S, 'enqueue'>): Result<S, 'enqueue'>;
    previewSchedule(...args: Args<S, 'previewSchedule'>): Result<S, 'previewSchedule'>;
    claimReplenishment(...args: Args<S, 'claimReplenishment'>): Result<S, 'claimReplenishment'>;
    importReplenishment(...args: Args<S, 'importReplenishment'>): Result<S, 'importReplenishment'>;
    broadcastReplenishment(...args: Args<S, 'broadcastReplenishment'>): Result<S, 'broadcastReplenishment'>;
    recoverReplenishment(...args: Args<S, 'recoverReplenishment'>): Result<S, 'recoverReplenishment'>;
}
```

## MerchantFinancialAuthorization

Type-only export; source: `merchant-treasury.ts`.

```ts
export interface MerchantFinancialAuthorization extends CallOptions {
    readonly amount: Amount;
    readonly feeLimits: FeeLimits;
    readonly approvalEvidence?: RPCInput;
    readonly authorize: true;
}
```

## MerchantFinancialOperation

Runtime export; source: `merchant-treasury.ts`.

```ts
export declare class MerchantFinancialOperation {
    readonly merchantId: string;
    readonly localId: string;
    readonly operationId: string;
    readonly kind: string;
    readonly state: string;
    readonly terms: Readonly<Record<string, JSONValue>>;
    readonly txid: string | null;
    readonly fee: Amount | null;
    constructor(merchantId: string, localId: string, operationId: string, kind: string, state: string, terms: Readonly<Record<string, JSONValue>>, txid?: string | null, fee?: Amount | null);
}
```

## MerchantFinancialService

Type-only export; source: `merchant-api.ts`.

```ts
export type MerchantFinancialService = RefundService | MerchantPayouts | MerchantColdTreasury | MerchantConsolidation | IndependentMerchantConsolidation;
```

## MerchantInvoiceAPI

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantInvoiceAPI {
    #private;
    constructor(client: MerchantClient, service: InvoiceService);
    create(invoice: string, orderReference: string, amount: Amount, options: InvoiceCreateOptions): Promise<import("./merchant-invoices.js").Invoice>;
}
```

## MerchantIssuanceOptions

Type-only export; source: `merchant-addresses.ts`.

```ts
export interface MerchantIssuanceOptions extends CallOptions {
    readonly authorize: true;
}
```

## MerchantIssuanceResult

Type-only export; source: `merchant-addresses.ts`.

```ts
export type MerchantIssuanceResult = readonly [Address, Readonly<Record<string, RPCInput>>];
```

## MerchantIssuer

Type-only export; source: `merchant-addresses.ts`.

```ts
export type MerchantIssuer = IndependentMerchantIssuer | RPCMerchantIssuer | WatchOnlyMerchantIssuer;
```

## MerchantMonitorAPI

Runtime export; source: `merchant-api.ts`.

```ts
export declare class MerchantMonitorAPI {
    #private;
    private constructor();
    static open(client: MerchantClient, engine: MerchantSettlementEngine, options?: CallOptions): Promise<MerchantMonitorAPI>;
    step(options?: Parameters<MerchantSettlementEngine['step']>[0]): Promise<import("./merchant-payments.js").MerchantWork>;
    settlement(invoice: string, options?: CallOptions): Promise<import("./merchant-settlement.js").MerchantSettlement>;
}
```

## MerchantPaymentMonitor

Runtime export; source: `merchant-payments.ts`.

```ts
export declare class MerchantPaymentMonitor extends PaymentReader {
    #private;
    readonly source: MerchantReceiptSource;
    readonly walletId: string;
    readonly name: string;
    readonly lifecycle: InvoiceLifecycle;
    constructor(merchants: MerchantStore, merchant: string, source: MerchantReceiptSource);
    step(options?: CallOptions & {
        readonly maximumRows?: number;
    }): Promise<MerchantWork>;
    totals(invoice: string, options?: CallOptions): Promise<PaymentTotals>;
    close(): void;
}
```

## MerchantPaymentRecord

Type-only export; source: `merchant-payments.ts`.

```ts
export interface MerchantPaymentRecord {
    readonly sequence: bigint;
    readonly genesis: string;
    readonly txid: string;
    readonly vout: bigint;
    readonly amountBaseUnits: string;
    readonly script: string;
    readonly original: Readonly<Record<string, JSONValue>>;
    readonly observation: Readonly<Record<string, JSONValue>>;
}
```

## MerchantPayoutOptions

Type-only export; source: `merchant-treasury.ts`.

```ts
export interface MerchantPayoutOptions extends CallOptions {
    readonly allowedDestinations: readonly Address[];
    readonly liquidityPolicy: LiquidityPolicy;
    readonly configurationId?: string;
    readonly authorize?: true;
}
```

## MerchantPayouts

Runtime export; source: `merchant-treasury.ts`.

```ts
export declare class MerchantPayouts extends MerchantFinanceBase<BatchWithdrawalService> {
    readonly allowed: readonly Address[];
    readonly liquidity: LiquidityMonitor;
    private constructor();
    static open(merchants: MerchantStore, merchant: string, engine: BatchWithdrawalService, options: MerchantPayoutOptions): Promise<MerchantPayouts>;
    balance(options?: CallOptions): Promise<LiquidityObservation>;
    preview(options: CallOptions & {
        readonly destination: Address;
        readonly amount: Amount;
        readonly feeLimits: FeeLimits;
    }): Promise<PayoutPreview>;
    authorizePayout(local: string, options: MerchantFinancialAuthorization & {
        readonly destination: Address;
    }): Promise<MerchantFinancialOperation>;
    enqueue(local: string, options: CallOptions & {
        readonly urgent?: boolean;
        readonly authorize: true;
    }): Promise<void>;
    previewSchedule(options?: {
        readonly now?: bigint;
        readonly maximumSize?: number;
    }): readonly (readonly string[])[];
    authorizeBatch(local: string, payouts: readonly string[], options: CallOptions & {
        readonly feeLimits: FeeLimits;
        readonly approvalEvidence?: RPCInput;
        readonly authorize: true;
    }): Promise<MerchantFinancialOperation>;
    protected beforePerform(original: MerchantFinancialOperation, method: MerchantFinancialMethod, options: CallOptions): Promise<void>;
}
```

## MerchantPermission

Runtime export; source: `merchant-api.ts`.

```ts
export declare enum MerchantPermission {
    READ = "READ",
    ISSUE = "ISSUE",
    MUTATE_INVOICE = "MUTATE_INVOICE",
    MONITOR = "MONITOR",
    EVENTS = "EVENTS",
    NOTIFY = "NOTIFY",
    AUTHORIZE_REFUND = "AUTHORIZE_REFUND",
    AUTHORIZE_TREASURY = "AUTHORIZE_TREASURY",
    AUTHORIZE_CONSOLIDATION = "AUTHORIZE_CONSOLIDATION",
    PREPARE = "PREPARE",
    FUND = "FUND",
    SIGN = "SIGN",
    SUBMIT = "SUBMIT",
    RECONCILE = "RECONCILE"
}
```

## MerchantProcessor

Runtime export; source: `merchant-processor.ts`.

```ts
export declare class MerchantProcessor {
    readonly merchants: MerchantStore;
    readonly store: MerchantStore['store'];
    readonly instance: string;
    readonly deployment: string;
    constructor(merchants: MerchantStore, deploymentId: string);
    configure(merchant: string, policy: ProcessorPolicy, options: {
        readonly authorize: true;
    }): MerchantScope;
    scope(merchant: string): MerchantScope;
    assignWallet(merchant: string, wallet: string, roles: readonly MerchantWalletCapability[], options: {
        readonly authorize: true;
    }): readonly MerchantWalletCapability[];
}
```

## MerchantReceiptSource

Type-only export; source: `merchant-payment-sources.ts`.

```ts
export type MerchantReceiptSource = NativeReceiptSource | CoreReceiptSource;
```

## MerchantScope

Runtime export; source: `merchant-processor.ts`.

```ts
export declare class MerchantScope {
    readonly merchants: MerchantStore;
    readonly deployment: string;
    readonly merchant: string;
    readonly store: MerchantStore['store'];
    readonly instance: string;
    readonly policy: ProcessorPolicy;
    constructor(merchants: MerchantStore, deployment: string, merchant: string);
    walletRoles(wallet: string): readonly MerchantWalletCapability[];
    requireWalletRole(wallet: string, role: MerchantWalletCapability, options?: {
        readonly active?: boolean;
    }): void;
    invoices(): InvoiceReader;
    payments(): PaymentReader;
    events(store: SQLiteEventStore): MerchantEventStream;
    monitor(source: MerchantReceiptSource, options?: CallOptions): Promise<MerchantPaymentMonitor>;
    settlement(source: MerchantReceiptSource, options?: CallOptions): Promise<MerchantSettlementEngine>;
}
```

## MerchantSettlement

Runtime export; source: `merchant-settlement.ts`.

```ts
export declare class MerchantSettlement {
    readonly knownEligibleUnits: bigint;
    readonly currentEligibleUnits: bigint | null;
    readonly requiredConfirmations: number;
    readonly current: boolean;
    readonly recordedTip: string | null;
    constructor(knownEligibleUnits: bigint, currentEligibleUnits: bigint | null, requiredConfirmations: number, current: boolean, recordedTip: string | null);
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## MerchantSettlementEngine

Runtime export; source: `merchant-settlement.ts`.

```ts
export declare class MerchantSettlementEngine {
    #private;
    readonly monitor: MerchantPaymentMonitor;
    readonly store: MerchantPaymentMonitor['store'];
    readonly instance: string;
    readonly merchant: string;
    readonly source: MerchantPaymentMonitor['source'];
    readonly name: string;
    constructor(monitor: MerchantPaymentMonitor);
    step(options?: CallOptions & {
        readonly maximumRows?: number;
    }): Promise<MerchantWork>;
    settlement(invoice: string, options?: CallOptions): Promise<MerchantSettlement>;
    totals(invoice: string, options?: CallOptions): Promise<PaymentTotals>;
    close(): void;
}
```

## MerchantStore

Runtime export; source: `merchant-storage.ts`.

```ts
export declare class MerchantStore {
    readonly store: SQLiteExchangeStore;
    readonly identity: ExchangeIdentity;
    readonly instance: string;
    constructor(store: SQLiteExchangeStore, identity: ExchangeIdentity);
    register(merchant: string, options: {
        readonly details?: Readonly<Record<string, RPCInput>>;
        readonly authorize: true;
    }): string;
    retire(merchant: string, options: {
        readonly authorize: true;
    }): void;
    bindWallet(merchant: string, binding: MerchantWalletBinding, options: {
        readonly authorize: true;
    }): void;
    wallet(merchant: string, wallet: string): Readonly<Record<string, JSONValue>>;
    allocation(merchant: string, invoice: string): MerchantAllocation | null;
    reserveAllocation(merchant: string, invoice: string, orderReference: string, wallet: string, options: MerchantAllocationOptions): readonly [MerchantAllocation, string, boolean];
    completeAllocation(merchant: string, invoice: string, token: string, address: Address, options: {
        readonly evidence: Readonly<Record<string, RPCInput>>;
    }): MerchantAllocation;
    allocations(merchant: string, options?: {
        readonly after?: string;
        readonly limit?: number;
    }): readonly MerchantAllocation[];
}
```

## MerchantWalletBinding

Runtime export; source: `merchant-storage.ts`.

```ts
export declare class MerchantWalletBinding {
    readonly walletId: string;
    readonly network: NetworkParameters;
    readonly mode: MerchantWalletMode;
    readonly sourceIdentity: string;
    readonly capabilities: readonly MerchantWalletCapability[];
    constructor(walletId: string, network: NetworkParameters, mode: MerchantWalletMode, sourceIdentity: string, capabilities?: readonly MerchantWalletCapability[]);
    get sourceKey(): string;
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## MerchantWalletCapability

Type-only export; source: `merchant-storage.ts`.

```ts
export type MerchantWalletCapability = 'monitor' | 'issue' | 'spend' | 'offline_sign';
```

## MerchantWalletMode

Type-only export; source: `merchant-storage.ts`.

```ts
export type MerchantWalletMode = 'RPC_BACKED' | 'PRIVATE' | 'WATCH_ONLY' | 'OFFLINE_SIGNER';
```

## MerchantWork

Type-only export; source: `merchant-payments.ts`.

```ts
export interface MerchantWork {
    readonly complete: boolean;
    readonly processed: number;
}
```

## METHODS

Runtime export; source: `rpc-methods.ts`.

```ts
export declare const METHODS: Readonly<Record<string, RPCMethod>>;
```

## MISSING

Runtime export; source: `rpc-models.ts`.

```ts
export declare const MISSING: unique symbol;
```

## MonitoringCertificate

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare class MonitoringCertificate {
    #private;
    constructor(publicKey: Uint8Array, signature: Uint8Array);
    get publicKey(): Uint8Array;
    get signature(): Uint8Array;
    encode(): Uint8Array;
    static parse(data: Uint8Array): MonitoringCertificate;
    verify(records: GroupRecords, native: NativeLibrary, options: NativeOperationOptions & {
        readonly trustedCommitment: Uint8Array;
    }): Promise<void>;
}
```

## monitoringContext

Runtime export; source: `wallet-group-records.ts`.

```ts
export declare function monitoringContext(): Uint8Array;
```

## MonitoringPolicy

Runtime export; source: `exchange-monitoring.ts`.

```ts
export declare class MonitoringPolicy {
    readonly maximumBacklogSample: number;
    readonly staleMonitorSeconds: bigint;
    readonly pendingWarningRecords: number;
    readonly latencyWarningMicroseconds: bigint;
    constructor(options?: {
        readonly maximumBacklogSample?: number;
        readonly staleMonitorSeconds?: bigint;
        readonly pendingWarningRecords?: number;
        readonly latencyWarningMicroseconds?: bigint;
    });
}
```

## MonitorRecord

Type-only export; source: `exchange-store-deposits.ts`.

```ts
export interface MonitorRecord {
    readonly status: 'READY' | 'RECONCILING' | 'RECONCILIATION_REQUIRED';
    readonly tip: string | null;
    readonly scan_digest: string | null;
    readonly scan_after: string;
}
```

## NativeExportOptions

Type-only export; source: `native.ts`.

```ts
export interface NativeExportOptions extends NativeOperationOptions {
    readonly consent: true;
}
```

## NativeInfo

Type-only export; source: `native.ts`.

```ts
export interface NativeInfo {
    readonly abi: 65536;
    readonly capabilities: bigint;
    readonly resources: number;
    readonly globalResources: number;
    readonly environments: number;
    readonly active: number;
    readonly queued: number;
    readonly inputBytes: number;
}
```

## NativeKeyPair

Type-only export; source: `native.ts`.

```ts
export interface NativeKeyPair {
    readonly secretKey: SecretKey;
    readonly publicKey: PublicKey;
}
```

## NativeLibrary

Runtime export; source: `native.ts`.

```ts
export declare class NativeLibrary {
    #private;
    private constructor();
    static load(options: NativeLoadOptions): Promise<NativeLibrary>;
    get info(): NativeInfo;
    close(): void;
    [DISPOSE](box: Box): void;
    [INTERNAL](op: string, handles?: readonly Handle[], bytes?: readonly Uint8Array[], numbers?: readonly number[], options?: NativeOperationOptions): Promise<NativeResult>;
    randomBytes(length: number, options?: NativeOperationOptions): Promise<Uint8Array>;
    generateSeed(options?: NativeLockOptions): Promise<MasterSeed>;
    importSeed(seed: Uint8Array, options?: NativeLockOptions): Promise<MasterSeed>;
    importPublicKey(bytes: Uint8Array, options?: NativeOperationOptions): Promise<PublicKey>;
    generateWalletKey(options?: NativeLockOptions): Promise<WalletKey>;
    unwrapWalletKey(password: Uint8Array, context: Uint8Array, envelope: Uint8Array, options?: NativeLockOptions): Promise<WalletKey>;
    walletProfile(options?: NativeOperationOptions): Promise<NativeWalletProfile>;
    importPortable(format: 1 | 2, genesis: Uint8Array, record: Uint8Array, options?: NativeLockOptions): Promise<PortableImport>;
    keypair(seed?: Uint8Array, options?: NativeLockOptions): Promise<NativeKeyPair>;
    private pair;
    sha256(data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    sha3_384(data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    doubleSha256(data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    taggedSha256(tag: Uint8Array, data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    hmacSha3_384(key: Uint8Array, data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    pqh384(tag: Uint8Array, data: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    hkdfSha3_384(ikm: Uint8Array, salt: Uint8Array, info: Uint8Array, length: number, options?: NativeOperationOptions): Promise<Uint8Array>;
    domain(identifier: number, options?: NativeOperationOptions): Promise<Uint8Array>;
    validateProtocolContext(identifier: number, context: Uint8Array, options?: NativeOperationOptions): Promise<void>;
    private hash;
}
```

## NativeLoadOptions

Type-only export; source: `native.ts`.

```ts
export interface NativeLoadOptions {
    readonly addonPath: string;
    readonly libraryPath: string;
    readonly addonSHA256?: string;
    readonly librarySHA256?: string;
}
```

## NativeLockOptions

Type-only export; source: `native.ts`.

```ts
export interface NativeLockOptions extends NativeOperationOptions {
    readonly requireLock?: boolean;
}
```

## NativeOperationOptions

Type-only export; source: `native.ts`.

```ts
export interface NativeOperationOptions {
    readonly signal?: AbortSignal;
}
```

## NativeReceiptSource

Runtime export; source: `merchant-payment-sources.ts`.

```ts
export declare class NativeReceiptSource {
    readonly synchronizer: WalletSynchronizer;
    readonly database: WalletDatabase;
    readonly state: WalletStateStore;
    readonly network: WalletDatabase['identity']['network'];
    readonly walletId: string;
    readonly sourceIdentity: string;
    readonly key: string;
    constructor(synchronizer: WalletSynchronizer);
    advance(options?: CallOptions): Promise<void>;
    snapshot(options?: CallOptions): Promise<ReceiptSourceSnapshot>;
    events(after: bigint, proof: string | null, limit: number): readonly NativeReceiptEvent[];
    eventObservation(event: NativeReceiptEvent, snapshot: ReceiptSourceSnapshot, options?: CallOptions): Promise<ReceiptObservation | null>;
    eventProof(event: NativeReceiptEvent): string;
    acknowledge(_db: PrivateDatabase, _event: NativeReceiptEvent): void;
    outpoint(point: OutPoint, snapshot: ReceiptSourceSnapshot, options?: CallOptions): Promise<ReceiptObservation | null>;
    invoicePage(evidence: Readonly<Record<string, JSONValue>>, after: ReceiptReplayCursor, limit: number, snapshot: ReceiptSourceSnapshot, expectedScript: Uint8Array, options?: CallOptions): Promise<readonly (readonly [bigint, ReceiptObservation])[]>;
}
```

## NativeWalletProfile

Type-only export; source: `native.ts`.

```ts
export interface NativeWalletProfile {
    readonly profile: 1;
    readonly memoryKiB: number;
    readonly passes: number;
    readonly lanes: number;
    readonly saltBytes: 32;
}
```

## NetworkFeeMember

Type-only export; source: `exchange-fee-policy.ts`.

```ts
export interface NetworkFeeMember {
    readonly operationId: string;
    readonly units: bigint;
}
```

## NetworkInfo

Runtime export; source: `rpc-models.ts`.

```ts
export declare class NetworkInfo {
    readonly version: bigint;
    readonly subversion: string;
    readonly protocolVersion: bigint;
    readonly networkActive: boolean;
    readonly connections: bigint;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): NetworkInfo;
}
```

## NetworkName

Type-only export; source: `contracts.ts`.

```ts
export type NetworkName = 'mainnet' | 'testnet' | 'signet' | 'regtest';
```

## NetworkOptions

Type-only export; source: `network.ts`.

```ts
export interface NetworkOptions {
    readonly genesisHash?: string;
    readonly mercahashV2Height?: bigint | null;
    readonly mercaweaveHeight?: bigint | null;
    readonly witnessResourceHeight?: bigint | null;
    readonly signetChallenge?: Uint8Array | null;
}
```

## networkParameters

Runtime export; source: `network.ts`.

```ts
export declare function networkParameters(network: NetworkName, options?: NetworkOptions): NetworkParameters;
```

## NetworkParameters

Runtime export; source: `network.ts`.

```ts
export declare class NetworkParameters {
    #private;
    readonly network: NetworkName;
    readonly genesisHash: string;
    readonly mercahashV2Height: bigint | null;
    readonly mercaweaveHeight: bigint | null;
    readonly witnessResourceHeight: bigint | null;
    constructor(network: NetworkName, options?: NetworkOptions);
    get defaults(): Readonly<Defaults>;
    get rpcChain(): string;
    get rpcPort(): number;
    get p2pPort(): number;
    get bech32Hrp(): string;
    get genesisBytes(): Uint8Array;
    get signetChallenge(): Uint8Array | null;
    get expectedSignetChallenge(): Uint8Array | null;
    get messageStart(): Uint8Array;
    verifyIdentity(chain: string, genesisHash: string, signetChallenge?: Uint8Array | null): void;
    activation(feature: 'mercahash_v2' | 'mercaweave' | 'witness_resource', at: bigint): boolean;
    capacityBytes(at: bigint): bigint;
    equals(other: unknown): boolean;
}
```

## NodeObservation

Runtime export; source: `exchange-models.ts`.

```ts
export declare class NodeObservation {
    readonly nodeId: string;
    readonly connected: boolean;
    readonly synchronized: boolean;
    readonly tip: string;
    readonly height: bigint;
    readonly financiallyReady = false;
    constructor(nodeId: string, connected: boolean, synchronized: boolean, tip: string, height: bigint);
}
```

## NormalizedHistoryState

Type-only export; source: `exchange-store-history.ts`.

```ts
export interface NormalizedHistoryState {
    readonly value: WalletHistoryState;
    readonly revision: bigint;
    readonly known: bigint;
}
```

## NotificationSecrets

Runtime export; source: `merchant-webhooks.ts`.

```ts
export declare class NotificationSecrets {
    #private;
    constructor(values: Readonly<Record<string, WebhookSecret>> | ReadonlyMap<string, WebhookSecret>);
    get(reference: string): WebhookSecret;
    toJSON(): never;
}
```

## NotificationTransport

Type-only export; source: `events.ts`.

```ts
export interface NotificationTransport {
    waitHint(timeoutSeconds: number, signal?: AbortSignal): Promise<void>;
    close(): void;
}
```

## observationState

Runtime export; source: `utxo.ts`.

```ts
export declare function observationState(found: boolean | null, options?: {
    readonly spentEvidence?: boolean;
}): UTXOState;
```

## OfflineCoreSigner

Runtime export; source: `exchange-offline-signer.ts`.

```ts
export declare class OfflineCoreSigner {
    #private;
    constructor(wallet: WalletClient, options: {
        readonly allowedHotDestinations?: readonly Address[];
        readonly assertOfflineOperator: true;
    });
    exportManifest(custodyId: string, anchor: Address, addresses: readonly Address[], options: CallOptions & {
        readonly backupPath: string;
        readonly recoveryTestId: string;
        readonly operationId: string;
        readonly authorize: true;
    }): Promise<OfflineCustodyManifest>;
    signReplenishment(request: TreasuryEnvelope | Readonly<Record<string, RPCInput>>, manifest: OfflineCustodyManifest, options: CallOptions & {
        readonly rate: FeeRate;
        readonly backupPath: string;
        readonly inputAddresses?: readonly Address[];
        readonly authorize: true;
    }): Promise<TreasuryEnvelope>;
}
```

## OfflineCustodyManifest

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class OfflineCustodyManifest {
    readonly custodyId: string;
    readonly ownerAnchor: Address;
    readonly backupSHA256: string;
    readonly recoveryTestId: string;
    readonly snapshotTip: string;
    readonly snapshotHeight: bigint;
    readonly addresses: readonly Address[];
    constructor(custodyId: string, ownerAnchor: Address, addresses: readonly Address[], backupSHA256: string, recoveryTestId: string, snapshotTip: string, snapshotHeight: bigint);
    toRecord(): Readonly<Record<string, RPCInput>>;
    get digest(): string;
}
```

## OfflineCustodyVerifier

Type-only export; source: `exchange-treasury-types.ts`.

```ts
export interface OfflineCustodyVerifier {
    verify(manifest: OfflineCustodyManifest, options?: CallOptions): Readonly<Record<string, RPCInput>> | Promise<Readonly<Record<string, RPCInput>>>;
}
```

## Operation

Runtime export; source: `exchange-models.ts`.

```ts
export declare class Operation {
    readonly operationId: string;
    readonly nodeId: string;
    readonly kind: string;
    readonly state: string;
    readonly details: JSONValue;
    constructor(operationId: string, nodeId: string, kind: string, state: string, encoded: string);
}
```

## OperationalBacklog

Type-only export; source: `exchange-monitoring.ts`.

```ts
export interface OperationalBacklog {
    readonly PENDING: BacklogSample;
    readonly RECONCILIATION_REQUIRED: BacklogSample;
}
```

## OperationalMonitor

Runtime export; source: `exchange-monitoring.ts`.

```ts
export declare class OperationalMonitor {
    #private;
    readonly accounting: AccountingService;
    readonly registry: AccountingService['registry'];
    readonly exchange: Exchange;
    readonly store: AccountingService['store'];
    readonly alias: string;
    readonly instance: string;
    readonly policy: MonitoringPolicy;
    constructor(accounting: AccountingService, options?: {
        readonly policy?: MonitoringPolicy;
        readonly liquidity?: LiquidityMonitor;
    });
    collect(options?: CallOptions): Promise<OperationalSnapshot>;
    close(): void;
}
```

## OperationalSnapshot

Runtime export; source: `exchange-monitoring.ts`.

```ts
export declare class OperationalSnapshot {
    readonly financiallyReady = false;
    readonly value: Readonly<Record<string, JSONValue>>;
    constructor(value: Readonly<Record<string, JSONValue>>);
    toRecord(): Readonly<Record<string, JSONValue>>;
    toJSON(): Readonly<Record<string, JSONValue>>;
    toJSONString(): string;
}
```

## OperationClaim

Type-only export; source: `contracts.ts`.

```ts
export interface OperationClaim extends OperationIdentity {
    readonly claimToken: string;
}
```

## OperationIdentity

Type-only export; source: `contracts.ts`.

```ts
export interface OperationIdentity {
    readonly instanceId: string;
    readonly operationId: string;
    readonly genesisHash: GenesisHash;
}
```

## OperationState

Type-only export; source: `wallet-state.ts`.

```ts
export type OperationState = 'APPROVED' | 'RESERVED' | 'CONSTRUCTED' | 'SIGNED' | 'EXTERNAL_SIGNING' | 'SUBMITTING' | 'AMBIGUOUS' | 'SUBMITTED' | 'CONFIRMED' | 'CONFLICTED' | 'CANCELLED' | 'RECONCILIATION';
```

## orderedUnsigned

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function orderedUnsigned(network: NetworkParameters, inputs: readonly TransactionInput[], outputs: readonly TransactionOutput[], options?: {
    readonly locktime?: bigint;
}): string;
```

## OutPoint

Runtime export; source: `utxo.ts`.

```ts
export declare class OutPoint {
    readonly txid: string;
    readonly index: bigint;
    constructor(txid: string, index: bigint);
    toString(): string;
    equals(other: unknown): boolean;
}
```

## OutputObservation

Runtime export; source: `wallet-state.ts`.

```ts
export declare class OutputObservation {
    readonly outpoint: OutPoint;
    readonly amount: Amount;
    readonly addressSequence: bigint;
    readonly state: OutputState;
    readonly height: bigint | null;
    readonly blockHash: string | null;
    readonly coinbase: boolean;
    readonly spendingTxid: string | null;
    constructor(outpoint: OutPoint, amount: Amount, addressSequence: bigint, state: OutputState, height?: bigint | null, blockHash?: string | null, coinbase?: boolean, spendingTxid?: string | null);
    equals(other: OutputObservation): boolean;
}
```

## OutputState

Type-only export; source: `wallet-state.ts`.

```ts
export type OutputState = 'UNCONFIRMED' | 'CONFIRMED' | 'SPENT' | 'CONFLICTED' | 'UNKNOWN';
```

## PageOptions

Type-only export; source: `wallet-state.ts`.

```ts
export interface PageOptions {
    readonly after?: bigint;
    readonly limit?: number;
}
```

## parsePaymentURI

Runtime export; source: `merchant-uri.ts`.

```ts
export declare function parsePaymentURI(value: string, network: NetworkParameters): PaymentURI;
```

## PaymentReader

Runtime export; source: `merchant-payments.ts`.

```ts
export declare class PaymentReader extends InvoiceReader {
    constructor(store: MerchantStore, merchant: string);
    payments(invoice: string, options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly MerchantPaymentRecord[];
    totals(invoice: string, options?: CallOptions): Promise<PaymentTotals>;
}
```

## PaymentTotals

Runtime export; source: `merchant-payments.ts`.

```ts
export declare class PaymentTotals {
    readonly requested: Amount;
    readonly knownObserved: bigint;
    readonly sdkAccounted: bigint;
    readonly knownConfirmed: bigint;
    readonly currentConfirmed: bigint | null;
    readonly settled: bigint | null;
    readonly refunded: bigint | null;
    readonly unknownReceipts: bigint;
    readonly sourceCurrent: boolean;
    readonly recordedTip: string | null;
    constructor(requested: Amount, knownObserved: bigint, sdkAccounted: bigint, knownConfirmed: bigint, currentConfirmed: bigint | null, settled: bigint | null, refunded: bigint | null, unknownReceipts: bigint, sourceCurrent: boolean, recordedTip: string | null);
    toRecord(): Readonly<Record<string, RPCInput>>;
    toJSONString(): string;
}
```

## PaymentURI

Runtime export; source: `merchant-uri.ts`.

```ts
export declare class PaymentURI {
    readonly destination: Address;
    readonly amount: Amount | null;
    readonly label: string;
    readonly message: string;
    readonly required: readonly Parameter[];
    constructor(destination: Address, options?: PaymentURIOptions);
    get text(): string;
    qrPayload(): QRPayload;
}
```

## PaymentURIOptions

Type-only export; source: `merchant-uri.ts`.

```ts
export interface PaymentURIOptions {
    readonly amount?: Amount | null;
    readonly label?: string;
    readonly message?: string;
    readonly required?: readonly Parameter[];
}
```

## PayoutPreview

Runtime export; source: `merchant-treasury.ts`.

```ts
export declare class PayoutPreview {
    readonly destination: Address;
    readonly amount: Amount;
    readonly maximumFee: Amount;
    readonly available: Amount;
    readonly minimumRetained: Amount;
    readonly financialAuthorization = false;
    constructor(destination: Address, amount: Amount, maximumFee: Amount, available: Amount, minimumRetained: Amount);
}
```

## PINNED_CORE_COMMIT

Runtime export; source: `index.ts`.

```ts
export declare const PINNED_CORE_COMMIT: 'a2e485bfa85c621a9dbace3e6a587544ac3fafdd';
```

## PINNED_CORE_VERSION

Runtime export; source: `index.ts`.

```ts
export declare const PINNED_CORE_VERSION: '1.0.4';
```

## PinnedWebhookHTTPS

Runtime export; source: `merchant-webhook-transport.ts`.

```ts
export declare class PinnedWebhookHTTPS {
    #private;
    readonly endpoint: WebhookEndpoint;
    constructor(endpoint: WebhookEndpoint, options?: {
        readonly trustedCA?: Uint8Array;
    });
    close(): void;
    post(headers: WebhookHeaderCollection, body: Uint8Array, policy: WebhookRetryPolicy, options?: CallOptions): Promise<WebhookHTTPResult>;
}
```

## PortableImport

Type-only export; source: `native.ts`.

```ts
export interface PortableImport {
    readonly seed: MasterSeed;
    readonly metadata: readonly [number, number, number];
}
```

## prepareGroupPSBT

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare function prepareGroupPSBT(unsignedRaw: Uint8Array, previousTransactions: readonly Uint8Array[], options: {
    readonly members: readonly GroupMember[];
    readonly standardPublicKeys?: readonly (Uint8Array | null)[];
}): GroupPSBT;
```

## preparePSBT

Runtime export; source: `wallet-psbt.ts`.

```ts
export declare function preparePSBT(unsignedRaw: Uint8Array, previousTransactions: readonly Uint8Array[], options?: {
    readonly publicKeys?: readonly (Uint8Array | null)[];
}): StandardPSBT;
```

## PreviousOutputEvidence

Type-only export; source: `wallet-provider.ts`.

```ts
export interface PreviousOutputEvidence {
    readonly availability: Availability;
    readonly output: DecodedOutput | null;
    readonly transaction: Transaction | null;
    readonly reason: string;
}
```

## ProcessorMode

Runtime export; source: `merchant-processor.ts`.

```ts
export declare enum ProcessorMode {
    SINGLE_MERCHANT = "SINGLE_MERCHANT",
    NONCUSTODIAL_PROCESSOR = "NONCUSTODIAL_PROCESSOR",
    AUTHORIZED_CUSTODIAL_PROCESSOR = "AUTHORIZED_CUSTODIAL_PROCESSOR",
    WATCH_ONLY_GATEWAY = "WATCH_ONLY_GATEWAY"
}
```

## ProcessorPolicy

Runtime export; source: `merchant-processor.ts`.

```ts
export declare class ProcessorPolicy {
    readonly mode: ProcessorMode;
    readonly spendingPolicyId: string | null;
    readonly custodyAuthorizationId: string | null;
    constructor(mode: ProcessorMode, options?: {
        readonly spendingPolicyId?: string | null;
        readonly custodyAuthorizationId?: string | null;
    });
    get financialRoleAvailable(): boolean;
    toRecord(): Readonly<Record<string, RPCInput>>;
}
```

## proportionalAllocation

Runtime export; source: `exchange-fee-policy.ts`.

```ts
export declare function proportionalAllocation(total: Amount, weights: ReadonlyMap<string, Amount>): ReadonlyMap<string, Amount>;
```

## PROTOCOL

Runtime export; source: `network.ts`.

```ts
export declare const PROTOCOL: {
    readonly schema_version: 1;
    readonly core_reference: {
        readonly version: "1.0.4";
        readonly commit: "a2e485bfa85c621a9dbace3e6a587544ac3fafdd";
    };
    readonly currency: {
        readonly name: "Mercatura";
        readonly ticker: "MCA";
        readonly base_units_per_coin: 100;
        readonly decimal_places: 2;
        readonly amount_bits: 64;
        readonly amount_signed: true;
        readonly max_money_base_units: "999999999999999999";
        readonly fixed_aggregate_supply_cap: null;
    };
    readonly networks: {
        readonly mainnet: {
            readonly rpc_chain: "main";
            readonly genesis_hash: "e10822155d7901d42232ed8a75eff88ab6016a8aac7805d6fa9012ccb952f3e3";
            readonly bech32_hrp: "mca";
            readonly message_start_hex: "bda0e3fd";
            readonly p2p_port: 27777;
            readonly rpc_port: 27776;
            readonly base58_pubkey: 50;
            readonly base58_script: 63;
            readonly base58_secret: 176;
            readonly initial_capacity_bytes: 4194304;
            readonly capacity_4mib_height: null;
            readonly mercahash_v2_height: 0;
            readonly mercaweave_height: 0;
            readonly witness_resource_height: 0;
            readonly difficulty_retargeting: true;
            readonly minimum_difficulty_allowed: false;
        };
        readonly testnet: {
            readonly rpc_chain: "test";
            readonly genesis_hash: "b3fc707c9a89dc45d1cf6a837284b22ad2b6fd41b99af601079db9dcbeff6920";
            readonly bech32_hrp: "tmca";
            readonly message_start_hex: "d7dbeea4";
            readonly p2p_port: 27778;
            readonly rpc_port: 27775;
            readonly base58_pubkey: 111;
            readonly base58_script: 196;
            readonly base58_secret: 239;
            readonly initial_capacity_bytes: 1048576;
            readonly capacity_4mib_height: 8000;
            readonly mercahash_v2_height: 17000;
            readonly mercaweave_height: 23000;
            readonly witness_resource_height: null;
            readonly difficulty_retargeting: true;
            readonly minimum_difficulty_allowed: true;
            readonly minimum_difficulty_disable_height: 500;
        };
        readonly signet: {
            readonly rpc_chain: "signet";
            readonly genesis_hash: "eebe2b23469b0d91056cc9240387ba7ee601ce138160da3c508142e039e1f36b";
            readonly bech32_hrp: "tmca";
            readonly message_start_hex: "cefa22d1";
            readonly p2p_port: 27779;
            readonly rpc_port: 27774;
            readonly base58_pubkey: 111;
            readonly base58_script: 196;
            readonly base58_secret: 239;
            readonly initial_capacity_bytes: 1048576;
            readonly capacity_4mib_height: null;
            readonly mercahash_v2_height: null;
            readonly mercaweave_height: null;
            readonly witness_resource_height: null;
            readonly difficulty_retargeting: true;
            readonly minimum_difficulty_allowed: false;
            readonly custom_challenge_requires_explicit_configuration: true;
        };
        readonly regtest: {
            readonly rpc_chain: "regtest";
            readonly genesis_hash: "8e2308efb3a16b126e69444329cc0ed81bea0596e99db1032ccd750e7028f685";
            readonly bech32_hrp: "mcrt";
            readonly message_start_hex: "fcc1b7dc";
            readonly p2p_port: 27780;
            readonly rpc_port: 27773;
            readonly base58_pubkey: 111;
            readonly base58_script: 196;
            readonly base58_secret: 239;
            readonly initial_capacity_bytes: 4194304;
            readonly capacity_4mib_height: null;
            readonly mercahash_v2_height: null;
            readonly mercaweave_height: null;
            readonly witness_resource_height: null;
            readonly difficulty_retargeting: false;
            readonly minimum_difficulty_allowed: true;
            readonly activation_overrides_supported: true;
            readonly alternative_genesis: {
                readonly mercahash_v2: "f7086cc3933445280f0e03607dc8b1199a010111f161f11a0c86e0a6f76a9ffe";
                readonly mining_stress: "9336d4e8d61fa82a08386748ac6c1020e200a3e9f0ce303253a1ea3322686802";
            };
        };
    };
    readonly address_encoding: {
        readonly native_encoding: "bech32m";
        readonly bech32m_checksum_constant: 734539939;
        readonly checksum_characters: 6;
        readonly charset: "qpzry9x8gf2tvdw0s3jn54khce6mua7l";
        readonly native_program_bytes: 32;
        readonly native_script_bytes: 34;
        readonly standard_pq_witness_version: 2;
        readonly mercaweave_witness_version: 3;
        readonly standard_pq_script_prefix_hex: "5220";
        readonly mercaweave_script_prefix_hex: "5320";
    };
    readonly cryptography: {
        readonly signature_algorithm: "ML-DSA-65";
        readonly seed_bytes: 32;
        readonly signing_randomness_bytes: 32;
        readonly public_key_bytes: 1952;
        readonly secret_key_bytes: 4032;
        readonly signature_bytes: 3309;
        readonly maximum_context_bytes: 255;
        readonly commitment_algorithm: "tagged-SHA-256";
        readonly commitment_bytes: 32;
        readonly authorization_hash_algorithm: "SHA3-384";
        readonly authorization_digest_bytes: 48;
        readonly derivation_algorithm: "HKDF-HMAC-SHA3-384";
        readonly master_seed_bytes: 32;
        readonly child_seed_bytes: 32;
        readonly standard_pq: {
            readonly scheme_version: 1;
            readonly derivation_version: 1;
            readonly commitment_tag: "Mercatura/PQKeyCommitment/v1";
            readonly derivation_salt: "Mercatura/PQWalletMaster/v1";
            readonly derivation_tag: "Mercatura/MLDSA65Key/v1";
            readonly authorization_context: "Mercatura/PQAuth/v1";
            readonly authorization_domains: {
                readonly prevouts: "Mercatura/PQAuth/v1/Prevouts";
                readonly amounts: "Mercatura/PQAuth/v1/Amounts";
                readonly script_pubkeys: "Mercatura/PQAuth/v1/ScriptPubKeys";
                readonly sequences: "Mercatura/PQAuth/v1/Sequences";
                readonly outputs: "Mercatura/PQAuth/v1/Outputs";
                readonly final: "Mercatura/PQAuth/v1/Final";
            };
        };
        readonly mercaweave: {
            readonly commitment_tag: "Mercatura/PQGroupKey/v1";
            readonly derivation_salt: "Mercatura/PQGroupWalletMaster/v1";
            readonly group_key_derivation_tag: "Mercatura/PQGroupMLDSA65Key/v1";
            readonly address_nonce_derivation_tag: "Mercatura/PQGroupAddrNonce/v1";
            readonly authorization_context: "Mercatura/PQGroupAuth/v1";
            readonly authorization_domains: {
                readonly prevouts: "Mercatura/PQGroupAuth/v1/Prevouts";
                readonly amounts: "Mercatura/PQGroupAuth/v1/Amounts";
                readonly script_pubkeys: "Mercatura/PQGroupAuth/v1/ScriptPubKeys";
                readonly sequences: "Mercatura/PQGroupAuth/v1/Sequences";
                readonly outputs: "Mercatura/PQGroupAuth/v1/Outputs";
                readonly transaction: "Mercatura/PQGroupAuth/v1/Tx";
                readonly manifest: "Mercatura/PQGroupAuth/v1/Manifest";
                readonly final: "Mercatura/PQGroupAuth/v1/Final";
            };
            readonly maximum_grouped_inputs: 4096;
            readonly maximum_groups: 256;
            readonly maximum_members_per_group: 1024;
            readonly nonce_bytes: 32;
            readonly verification_cost_per_group: 4;
            readonly verification_cost_per_input: 1;
        };
    };
    readonly consensus: {
        readonly target_block_seconds: 150;
        readonly coinbase_maturity: 100;
        readonly witness_scale_factor: 4;
        readonly block_capacity: {
            readonly initial_bytes: 4194304;
            readonly legacy_initial_bytes: 1048576;
            readonly maximum_bytes: 1073741824;
            readonly doubling_interval_blocks: 1051200;
            readonly maximum_initial_schedule_doublings: 8;
            readonly maximum_legacy_schedule_doublings: 10;
            readonly absolute_height_schedule: true;
            readonly witness_discount: false;
        };
        readonly difficulty: {
            readonly algorithm: "DGWv3";
            readonly lookback_blocks: 24;
            readonly target_timespan_seconds: 3600;
            readonly minimum_timespan_seconds: 1200;
            readonly maximum_timespan_seconds: 10800;
        };
        readonly verification: {
            readonly maximum_block_sigop_cost: 80000;
            readonly standard_pq_sigop_cost: 4;
        };
        readonly witness_resources: {
            readonly maximum_stack_items: 1003;
            readonly maximum_item_bytes: 33554432;
            readonly block_capacity_divisor: 256;
            readonly maximum_block_items: 4194304;
        };
    };
    readonly policy_defaults: {
        readonly maximum_standard_transaction_weight: 400000;
        readonly minimum_standard_nonwitness_bytes: 65;
        readonly maximum_standard_transaction_sigop_cost: 16000;
        readonly minimum_standard_transaction_version: 1;
        readonly maximum_standard_transaction_version: 3;
        readonly bytes_per_sigop: 20;
        readonly minimum_relay_fee_base_units_per_k: 1;
        readonly incremental_relay_fee_base_units_per_k: 1;
        readonly minimum_mining_fee_base_units_per_k: 1;
        readonly dust_relay_fee_base_units_per_k: 1;
        readonly fee_witness_discount: false;
    };
    readonly emission: {
        readonly bootstrap_first_height: 1;
        readonly bootstrap_half_blocks: 155520;
        readonly bootstrap_last_height: 311040;
        readonly adaptive_activation_height: 311041;
        readonly bootstrap_edge_subsidy_base_units: "2378234";
        readonly bootstrap_half_issuance_base_units: "1000000000000";
        readonly bootstrap_total_issuance_base_units: "2000000000000";
        readonly perpetual_subsidy_floor_base_units: "23782";
        readonly short_ema_divisor: 4033;
        readonly long_ema_divisor: 103681;
        readonly controller_divisor: 840960;
        readonly current_subsidy_authority: "Core RPC";
    };
};
```

## PROTOCOL_VERSION

Runtime export; source: `network.ts`.

```ts
export declare const PROTOCOL_VERSION = 70017;
```

## ProtocolError

Runtime export; source: `errors.ts`.

```ts
export declare class ProtocolError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## ProviderPolicy

Runtime export; source: `wallet-provider.ts`.

```ts
export declare class ProviderPolicy {
    readonly headerBatch: number;
    readonly maximumHeaderBatch: number;
    readonly maximumRPCBytes: number;
    readonly maximumBlockTransactions: number;
    constructor(options?: {
        readonly headerBatch?: number;
        readonly maximumHeaderBatch?: number;
        readonly maximumRPCBytes?: number;
        readonly maximumBlockTransactions?: number;
    });
}
```

## ProviderStatus

Runtime export; source: `wallet-provider.ts`.

```ts
export declare class ProviderStatus {
    readonly network: NetworkParameters;
    readonly height: bigint;
    readonly blockHash: string;
    readonly synchronized: boolean;
    readonly pruned: boolean;
    readonly availableFromHeight: bigint;
    readonly coreVersion: bigint;
    constructor(network: NetworkParameters, height: bigint, blockHash: string, synchronized: boolean, pruned: boolean, availableFromHeight: bigint, coreVersion: bigint);
    get financiallyReady(): false;
    canScanFrom(height: bigint): boolean;
}
```

## PSBT_GROUP_FIELDS

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare const PSBT_GROUP_NONCE: string, PSBT_GROUP_REFERENCE: string, PSBT_GROUP_PUBLIC_KEY: string, PSBT_GROUP_SIGNATURE: string, PSBT_GROUP_FIELDS: readonly string[];
```

## PSBT_GROUP_NONCE

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare const PSBT_GROUP_NONCE: string, PSBT_GROUP_REFERENCE: string, PSBT_GROUP_PUBLIC_KEY: string, PSBT_GROUP_SIGNATURE: string, PSBT_GROUP_FIELDS: readonly string[];
```

## PSBT_GROUP_PUBLIC_KEY

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare const PSBT_GROUP_NONCE: string, PSBT_GROUP_REFERENCE: string, PSBT_GROUP_PUBLIC_KEY: string, PSBT_GROUP_SIGNATURE: string, PSBT_GROUP_FIELDS: readonly string[];
```

## PSBT_GROUP_REFERENCE

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare const PSBT_GROUP_NONCE: string, PSBT_GROUP_REFERENCE: string, PSBT_GROUP_PUBLIC_KEY: string, PSBT_GROUP_SIGNATURE: string, PSBT_GROUP_FIELDS: readonly string[];
```

## PSBT_GROUP_SIGNATURE

Runtime export; source: `transactions-group-psbt.ts`.

```ts
export declare const PSBT_GROUP_NONCE: string, PSBT_GROUP_REFERENCE: string, PSBT_GROUP_PUBLIC_KEY: string, PSBT_GROUP_SIGNATURE: string, PSBT_GROUP_FIELDS: readonly string[];
```

## PSBT_PUBLIC_KEY

Runtime export; source: `transactions-psbt.ts`.

```ts
export declare const PSBT_PUBLIC_KEY = "fc094d657263617475726101", PSBT_SIGNATURE = "fc094d657263617475726102", MAX_PSBT_BYTES = 8388608;
```

## PSBT_SIGNATURE

Runtime export; source: `transactions-psbt.ts`.

```ts
export declare const PSBT_PUBLIC_KEY = "fc094d657263617475726101", PSBT_SIGNATURE = "fc094d657263617475726102", MAX_PSBT_BYTES = 8388608;
```

## PSBTApproval

Runtime export; source: `wallet-psbt.ts`.

```ts
export declare class PSBTApproval {
    readonly operation: string;
    readonly claim: string;
    readonly unsignedTxid: string;
    constructor(operation: string, claim: string, unsignedTxid: string);
}
```

## PSBTEntry

Type-only export; source: `transactions-psbt.ts`.

```ts
export type PSBTEntry = readonly [Uint8Array, Uint8Array];
```

## PSBTMap

Type-only export; source: `transactions-psbt.ts`.

```ts
export type PSBTMap = readonly PSBTEntry[];
```

## PSBTResult

Runtime export; source: `transactions.ts`.

```ts
export declare class PSBTResult {
    readonly psbt: string;
    readonly complete: boolean | null;
    readonly transaction: Transaction | null;
    readonly fee: Amount | null;
    readonly changePosition: bigint | null;
    constructor(psbt: string, complete?: boolean | null, transaction?: Transaction | null, fee?: Amount | null, changePosition?: bigint | null);
}
```

## PublicKey

Runtime export; source: `native.ts`.

```ts
export declare class PublicKey extends Handle {
    private constructor();
    export(options?: NativeOperationOptions): Promise<Uint8Array>;
    verify(message: Uint8Array, signature: Uint8Array, context?: Uint8Array, options?: NativeOperationOptions): Promise<boolean>;
    standardCommitment(options?: NativeOperationOptions): Promise<Uint8Array>;
    mercaWeaveCommitment(genesis: Uint8Array, nonce: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
}
```

## PublicKeyRecord

Runtime export; source: `wallet-keys.ts`.

```ts
export declare class PublicKeyRecord implements WalletKeyRecord {
    #private;
    readonly sequence: bigint;
    readonly recordId: string;
    readonly operationId: string;
    readonly origin: 'DERIVED' | 'IMPORTED';
    readonly account: number | null;
    readonly branch: number | null;
    readonly index: number | null;
    readonly state: 'PENDING' | 'READY';
    readonly commitment: string | null;
    readonly scheme: 'STANDARD_PQ';
    constructor(record: WalletKeyRecord);
    get publicKey(): Uint8Array | null;
    equals(record: WalletKeyRecord): boolean;
}
```

## QRPayload

Runtime export; source: `merchant-uri.ts`.

```ts
export declare class QRPayload {
    #private;
    constructor(data: Uint8Array);
    get data(): Uint8Array;
    render(renderer: QRRenderer): unknown;
}
```

## QRRenderer

Type-only export; source: `merchant-uri.ts`.

```ts
export interface QRRenderer {
    render(payload: Uint8Array, options: Readonly<{
        errorCorrection: 'L';
        mode: '8';
    }>): unknown;
}
```

## QualificationEvidence

Type-only export; source: `contracts.ts`.

```ts
export interface QualificationEvidence {
    readonly state: QualificationState;
    readonly scope: string;
    readonly sourceCommit: string;
    readonly evidenceReferences: readonly string[];
}
```

## QualificationState

Type-only export; source: `contracts.ts`.

```ts
export type QualificationState = 'NOT_TESTED' | 'IN_PROGRESS' | 'QUALIFIED' | 'QUALIFIED_WITH_RESTRICTIONS' | 'INCOMPATIBLE';
```

## ReceiptObservation

Runtime export; source: `merchant-payment-sources.ts`.

```ts
export declare class ReceiptObservation {
    #private;
    readonly outpoint: OutPoint;
    readonly amount: Amount;
    readonly coinbase: boolean;
    readonly status: ReceiptStatus;
    readonly height: bigint | null;
    readonly blockHash: string | null;
    readonly confirmations: bigint | null;
    readonly activeChain: boolean | null;
    readonly tip: string;
    readonly issuanceOperation: string | null;
    constructor(outpoint: OutPoint, amount: Amount, script: Uint8Array, coinbase: boolean, status: ReceiptStatus, height: bigint | null, blockHash: string | null, confirmations: bigint | null, activeChain: boolean | null, tip: string, issuanceOperation?: string | null);
    get script(): Uint8Array;
    observation(): Readonly<Record<string, RPCInput>>;
}
```

## ReceiptReplayCursor

Type-only export; source: `merchant-payment-sources.ts`.

```ts
export type ReceiptReplayCursor = bigint | readonly [string, bigint] | null;
```

## ReceiptSourceSnapshot

Runtime export; source: `merchant-payment-sources.ts`.

```ts
export declare class ReceiptSourceSnapshot {
    readonly ready: boolean;
    readonly height: bigint;
    readonly tip: string | null;
    readonly revision: bigint;
    readonly highWater: bigint;
    constructor(ready: boolean, height: bigint, tip: string | null, revision: bigint, highWater: bigint);
    stamp(): Readonly<Record<string, RPCInput>>;
}
```

## ReceiptStatus

Type-only export; source: `merchant-payment-sources.ts`.

```ts
export type ReceiptStatus = 'CONFIRMED' | 'UNCONFIRMED' | 'CONFLICTED' | 'REPLACED' | 'UNKNOWN';
```

## recognizeAddress

Runtime export; source: `addresses.ts`.

```ts
export declare function recognizeAddress(version: number, programBytes: number): AddressKind;
```

## ReconciliationReport

Runtime export; source: `exchange-accounting.ts`.

```ts
export declare class ReconciliationReport {
    readonly value: Readonly<Record<string, JSONValue>>;
    constructor(value: Readonly<Record<string, JSONValue>>);
    get ready(): boolean;
    toJSON(): Readonly<Record<string, JSONValue>>;
    toJSONString(): string;
}
```

## RecoveryError

Runtime export; source: `errors.ts`.

```ts
export declare class RecoveryError extends WalletError {
}
```

## RecoveryProgress

Type-only export; source: `wallet-recovery.ts`.

```ts
export interface RecoveryProgress {
    readonly phase: string;
    readonly processed: number;
    readonly complete: boolean;
}
```

## RecoveryReview

Runtime export; source: `exchange-recovery.ts`.

```ts
export declare class RecoveryReview {
    readonly nextAfter: string | null;
    readonly financialHold: boolean;
    readonly journalHold: boolean;
    readonly financiallyReady = false;
    readonly completeCoreReconciliation = false;
    readonly records: readonly Readonly<Record<string, JSONValue>>[];
    constructor(records: readonly Readonly<Record<string, JSONValue>>[], nextAfter: string | null, financialHold: boolean, journalHold: boolean);
}
```

## RecoveryService

Runtime export; source: `exchange-recovery.ts`.

```ts
export declare class RecoveryService {
    #private;
    readonly store: WithdrawalService['store'];
    readonly instance: string;
    readonly alias: string;
    constructor(service: WithdrawalService | TreasuryService | ConsolidationService);
    review(options?: {
        readonly after?: string;
        readonly maximumRecords?: number;
    }): RecoveryReview;
    recoverSubmission(operationId: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    reconcile(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
}
```

## Refund

Runtime export; source: `merchant-refunds.ts`.

```ts
export declare class Refund {
    readonly refundId: string;
    readonly invoiceId: string;
    readonly operationId: string;
    readonly state: string;
    readonly terms: Readonly<Record<string, JSONValue>>;
    readonly txid: string | null;
    readonly submitted: boolean;
    constructor(refundId: string, invoiceId: string, operationId: string, state: string, terms: Readonly<Record<string, JSONValue>>, txid: string | null, submitted: boolean);
}
```

## RefundAuthorization

Type-only export; source: `merchant-refunds.ts`.

```ts
export interface RefundAuthorization extends CallOptions {
    readonly destination: Address;
    readonly amount: Amount;
    readonly feeLimits: FeeLimits;
    readonly approvalEvidence?: RPCInput;
    readonly authorize: true;
}
```

## RefundBalance

Runtime export; source: `merchant-refunds.ts`.

```ts
export declare class RefundBalance {
    readonly eligibleUnits: bigint | null;
    readonly reservedUnits: bigint;
    readonly submittedUnits: bigint;
    readonly availableUnits: bigint | null;
    readonly reconciliationRequired: boolean;
    constructor(eligibleUnits: bigint | null, reservedUnits: bigint, submittedUnits: bigint, availableUnits: bigint | null, reconciliationRequired: boolean);
}
```

## RefundPreview

Runtime export; source: `merchant-refunds.ts`.

```ts
export declare class RefundPreview {
    readonly invoiceId: string;
    readonly destination: Address;
    readonly amount: Amount;
    readonly balance: RefundBalance;
    readonly fee: FeeQuote;
    readonly observedTip: string;
    readonly financialAuthorization = false;
    readonly reservationCreated = false;
    constructor(invoiceId: string, destination: Address, amount: Amount, balance: RefundBalance, fee: FeeQuote, observedTip: string);
}
```

## RefundService

Runtime export; source: `merchant-refunds.ts`.

```ts
export declare class RefundService extends InvoiceReader {
    #private;
    readonly settlement: MerchantSettlementEngine;
    readonly engine: WithdrawalService;
    readonly financeWallet: string;
    private constructor();
    static open(settlement: MerchantSettlementEngine, engine: WithdrawalService, financeWallet: string, options?: CallOptions): Promise<RefundService>;
    getRefund(refund: string): Refund;
    refunds(invoice: string, options?: {
        readonly after?: string;
        readonly limit?: number;
    }): readonly Refund[];
    balance(invoice: string, options?: CallOptions): Promise<RefundBalance>;
    preview(invoice: string, options: CallOptions & {
        readonly destination: Address;
        readonly amount: Amount;
        readonly feeLimits: FeeLimits;
        readonly rate: FeeRate;
    }): Promise<RefundPreview>;
    authorize(refund: string, invoice: string, options: RefundAuthorization): Promise<Refund>;
    claim(refund: string, options?: CallOptions): Promise<OperationClaim>;
    reserve(refund: string, claim: OperationClaim, options?: CallOptions): Promise<Refund>;
    construct(refund: string, claim: OperationClaim, options?: CallOptions): Promise<Refund>;
    fund(refund: string, claim: OperationClaim, options: CallOptions & {
        readonly rate: FeeRate;
        readonly authorize: true;
    }): Promise<Refund>;
    sign(refund: string, claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<Refund>;
    validate(refund: string, claim: OperationClaim, options?: CallOptions): Promise<Refund>;
    broadcast(refund: string, claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<Refund>;
    reconcile(refund: string, claim: OperationClaim, options?: CallOptions): Promise<Refund>;
    cancel(refund: string, claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<Refund>;
    recoverSubmission(refund: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    totals(invoice: string, options?: CallOptions): Promise<PaymentTotals>;
}
```

## REGISTRY

Runtime export; source: `errors.ts`.

```ts
export declare const REGISTRY: Readonly<Record<number, RegistryEntry>>;
```

## RegistryEntry

Type-only export; source: `errors.ts`.

```ts
export interface RegistryEntry {
    readonly name: string;
    readonly category: string;
}
```

## ReplenishmentAuthorization

Type-only export; source: `exchange-treasury.ts`.

```ts
export interface ReplenishmentAuthorization extends CallOptions {
    readonly custodyId: string;
    readonly amount: Amount;
    readonly feeLimits: FeeLimits;
    readonly approvalEvidence?: RPCInput;
    readonly authorize: true;
}
```

## RequestOptions

Type-only export; source: `rpc-transport.ts`.

```ts
export interface RequestOptions {
    readonly path?: string;
    readonly deadline?: number;
    readonly signal?: AbortSignal;
}
```

## ResourceBudget

Type-only export; source: `contracts.ts`.

```ts
export interface ResourceBudget {
    readonly maximumRows: number;
    readonly maximumBytes: number;
    readonly deadlineMilliseconds: number;
}
```

## ResourceError

Runtime export; source: `errors.ts`.

```ts
export declare class ResourceError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## restoreBackup

Runtime export; source: `wallet-backup.ts`.

```ts
export declare function restoreBackup(source: string, destinationDirectory: string, password: Uint8Array, network: NetworkParameters, options: RestoreBackupOptions): Promise<string>;
```

## RestoreBackupOptions

Type-only export; source: `wallet-backup.ts`.

```ts
export interface RestoreBackupOptions extends NativeOperationOptions {
    readonly native: NativeLibrary;
    readonly authorize: true;
    readonly policy?: BackupPolicy;
}
```

## restorePortable

Runtime export; source: `wallet-portable.ts`.

```ts
export declare function restorePortable(source: string, destinationDirectory: string, password: Uint8Array, network: NetworkParameters, options: RestorePortableOptions): Promise<string>;
```

## RestorePortableOptions

Type-only export; source: `wallet-portable.ts`.

```ts
export interface RestorePortableOptions extends NativeOperationOptions {
    readonly native: NativeLibrary;
    readonly format: 1 | 2;
    readonly kind?: WalletKind.PRIVATE | WalletKind.OFFLINE_SIGNER;
    readonly authorize: true;
}
```

## RPCClient

Runtime export; source: `rpc-client.ts`.

```ts
export declare class RPCClient implements RPCInterface {
    #private;
    readonly endpoint: Endpoint;
    readonly codec: JSONRPCCodec;
    readonly timeoutMs: number;
    readonly maximumRetries: number;
    constructor(endpoint: Endpoint, credentials: CredentialProvider, options?: ClientOptions);
    get state(): ConnectionState;
    get synchronized(): boolean;
    get financiallyReady(): false;
    forWallet(name: string): RPCInterface;
    call(method: string, params?: RPCParameters, options?: CallOptions): Promise<JSONValue>;
    /** Package-internal journal-backed transaction workflows only; never exported as raw authority. */
    [CONTROLLED_RPC](endpoint: Endpoint, method: string, params: RPCParameters, options?: Omit<CallOptions, 'authorizeMutation'>): Promise<JSONValue>;
    batch(requests: readonly RPCRequest[], options?: Omit<CallOptions, 'authorizeMutation'>): Promise<readonly RPCResponse[]>;
    close(): void;
}
```

## RPCDomain

Runtime export; source: `rpc-methods.ts`.

```ts
export declare enum RPCDomain {
    NODE = "node",
    WALLET = "wallet",
    MINING = "mining",
    ADMINISTRATIVE = "administrative"
}
```

## RPCInput

Type-only export; source: `rpc-codec.ts`.

```ts
export type RPCInput = null | boolean | string | bigint | number | ExactDecimal | Amount | SignedAmount | readonly RPCInput[] | {
    readonly [key: string]: RPCInput;
};
```

## RPCInterface

Type-only export; source: `rpc-client.ts`.

```ts
export interface RPCInterface {
    readonly endpoint: Endpoint;
    readonly state: ConnectionState;
    readonly synchronized: boolean;
    readonly financiallyReady: false;
    call(method: string, params?: RPCParameters, options?: CallOptions): Promise<JSONValue>;
    batch(requests: readonly RPCRequest[], options?: Omit<CallOptions, 'authorizeMutation'>): Promise<readonly RPCResponse[]>;
    close(): void;
}
```

## RPCMerchantIssuer

Runtime export; source: `merchant-addresses.ts`.

```ts
export declare class RPCMerchantIssuer {
    readonly allocator: AddressAllocator;
    readonly alias: string;
    readonly backupPath: string;
    readonly binding: MerchantWalletBinding;
    readonly context: Readonly<Record<string, RPCInput>>;
    private constructor();
    static open(allocator: AddressAllocator, alias: string, backupPath: string, options?: CallOptions): Promise<RPCMerchantIssuer>;
    checkBinding(options?: CallOptions): Promise<void>;
    issue(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
    recover(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
}
```

## RPCMethod

Type-only export; source: `rpc-methods.ts`.

```ts
export interface RPCMethod {
    readonly name: string;
    readonly category: string;
    readonly walletScope: 'node' | 'wallet_required';
    readonly executionClass: ExecutionClass;
    readonly source: string;
    readonly sourceLine: number;
    readonly typedResult: boolean;
    readonly domain: RPCDomain;
    readonly operational: boolean;
}
```

## RPCParameters

Type-only export; source: `rpc-codec.ts`.

```ts
export type RPCParameters = readonly RPCInput[] | {
    readonly [key: string]: RPCInput;
};
```

## RPCRequest

Runtime export; source: `rpc-codec.ts`.

```ts
export declare class RPCRequest {
    readonly method: string;
    readonly params: RPCParameters;
    readonly requestId: string;
    constructor(method: string, params?: RPCParameters, requestId?: string);
    asObject(): RPCInput;
}
```

## RPCResponse

Type-only export; source: `rpc-codec.ts`.

```ts
export interface RPCResponse {
    readonly requestId: string;
    readonly result: JSONValue | undefined;
    readonly error: CoreRPCError | null;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    readonly errorDataPresent: boolean;
    readonly errorData: '[REDACTED]' | null;
    readonly successful: boolean;
}
```

## rpcUnits

Runtime export; source: `amounts.ts`.

```ts
export declare function rpcUnits(value: string | ExactDecimal | bigint, options?: {
    decimals?: number;
    signed?: boolean;
}): bigint;
```

## ScriptPubKey

Runtime export; source: `addresses.ts`.

```ts
export declare class ScriptPubKey {
    #private;
    constructor(raw: Uint8Array);
    get raw(): Uint8Array;
    get kind(): AddressKind;
    address(network: NetworkParameters): Address;
}
```

## SDK_VERSION

Runtime export; source: `index.ts`.

```ts
export declare const SDK_VERSION: '1.0.0-dev';
```

## SecretKey

Runtime export; source: `native.ts`.

```ts
export declare class SecretKey extends Handle {
    private constructor();
    memoryLocked(options?: NativeOperationOptions): Promise<boolean>;
    exportSecret(options: NativeExportOptions): Promise<Uint8Array>;
    publicKey(options?: NativeOperationOptions): Promise<PublicKey>;
    sign(message: Uint8Array, context?: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
}
```

## SecurityError

Runtime export; source: `errors.ts`.

```ts
export declare class SecurityError extends HTTPError {
}
```

## selectionMetrics

Runtime export; source: `wallet-group-selection.ts`.

```ts
export declare function selectionMetrics(baseSize: number, count: number, groupInputs: readonly GroupInput[]): FeeSize;
```

## SelectionOptions

Type-only export; source: `wallet-selection.ts`.

```ts
export interface SelectionOptions extends CallOptions {
    readonly feeRate: FeeRate;
    readonly baseSize: number;
    readonly maximumFee: Amount;
    readonly explicitInputs?: readonly OutPoint[];
}
```

## SelectionPlan

Runtime export; source: `wallet-selection.ts`.

```ts
export declare class SelectionPlan {
    readonly walletId: string;
    readonly genesisHash: string;
    readonly target: Amount;
    readonly estimatedFee: Amount;
    readonly estimatedSignedSize: number;
    readonly baseSize: number;
    readonly rate: FeeRate;
    readonly maximumFee: Amount;
    readonly height: bigint;
    readonly blockHash: string;
    readonly revision: bigint;
    readonly strategy: SelectionStrategy;
    readonly outputs: readonly StoredOutput[];
    constructor(walletId: string, genesisHash: string, outputs: readonly StoredOutput[], target: Amount, estimatedFee: Amount, estimatedSignedSize: number, baseSize: number, rate: FeeRate, maximumFee: Amount, height: bigint, blockHash: string, revision: bigint, strategy: SelectionStrategy);
    get total(): Amount;
    approval(): Readonly<Record<string, RPCInput>>;
}
```

## SelectionPolicy

Runtime export; source: `wallet-selection.ts`.

```ts
export declare class SelectionPolicy {
    readonly strategy: SelectionStrategy;
    readonly maximumCandidates: number;
    readonly maximumInputs: number;
    readonly pageSize: number;
    constructor(options?: {
        readonly strategy?: SelectionStrategy;
        readonly maximumCandidates?: number;
        readonly maximumInputs?: number;
        readonly pageSize?: number;
    });
}
```

## SelectionStrategy

Type-only export; source: `wallet-selection.ts`.

```ts
export type SelectionStrategy = 'largest_first' | 'oldest_first' | GroupSelectionStrategy;
```

## serializeTransaction

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function serializeTransaction(transaction: Transaction, options?: {
    readonly witnesses?: readonly (readonly Uint8Array[])[];
    readonly maximumBytes?: number;
}): Uint8Array;
```

## SessionCreateOptions

Type-only export; source: `wallet-custody.ts`.

```ts
export interface SessionCreateOptions extends NativeLockOptions {
    readonly native?: NativeLibrary;
    readonly maximumLoadedImports?: number;
}
```

## SessionOptions

Type-only export; source: `wallet-custody.ts`.

```ts
export interface SessionOptions extends NativeLockOptions {
    readonly master?: MasterSeed;
    readonly maximumLoadedImports?: number;
}
```

## SessionReadiness

Type-only export; source: `wallet-custody.ts`.

```ts
export interface SessionReadiness {
    readonly closed: boolean;
    readonly privateKeyLoaded: boolean;
    readonly canDerive: boolean;
    readonly canSignTransaction: false;
    readonly canBroadcast: false;
    readonly financialReady: false;
    readonly reason: 'CLOSED' | 'DURABLE_STORAGE_AND_CHAIN_READINESS_NOT_ESTABLISHED';
}
```

## SettlementCandidate

Type-only export; source: `exchange-store-settlement.ts`.

```ts
export type SettlementCandidate = Omit<DepositRecord, 'allocation'>;
```

## SettlementEngine

Runtime export; source: `exchange-settlement.ts`.

```ts
export declare class SettlementEngine {
    readonly monitor: SettlementMonitor;
    readonly store: SQLiteExchangeStore;
    readonly instance: string;
    readonly alias: string;
    readonly policy: ConfirmationPolicy;
    constructor(monitor: SettlementMonitor, options?: {
        readonly policy?: ConfirmationPolicy;
    });
    advance(options?: CallOptions & {
        readonly maximumRows?: number;
    }): Promise<import('./exchange-store-settlement.js').SettlementWork>;
    poll(options?: CallOptions): Promise<readonly (import('./exchange-store-settlement.js').SettlementView)[]>;
}
```

## SettlementEvaluation

Type-only export; source: `exchange-settlement.ts`.

```ts
export interface SettlementEvaluation extends Readonly<Record<string, RPCInput>> {
    readonly state: 'SUSPENDED' | 'UNKNOWN' | 'CONFLICTED' | 'BELOW_MINIMUM' | 'ELIGIBLE' | 'PENDING';
    readonly eligible: boolean;
    readonly units: bigint;
    readonly required_confirmations: bigint;
    readonly observed_confirmations: bigint | null;
    readonly below_minimum: boolean;
    readonly coinbase: boolean;
    readonly coinbase_consensus_next_candidate: boolean;
    readonly coinbase_normal_wallet: boolean;
}
```

## SettlementMonitor

Type-only export; source: `exchange-settlement.ts`.

```ts
export interface SettlementMonitor {
    readonly store: SQLiteExchangeStore;
    readonly instance: string;
    readonly alias: string;
    readonly exchange: Exchange;
    readonly rpc: RPCInterface;
    poll(options?: CallOptions): Promise<MonitorRecord>;
}
```

## SettlementView

Type-only export; source: `exchange-store-settlement.ts`.

```ts
export interface SettlementView extends Readonly<Record<string, JSONValue>> {
    readonly eligible: boolean;
    readonly state: string;
    readonly observed_tip: string | null;
}
```

## SettlementWork

Type-only export; source: `exchange-store-settlement.ts`.

```ts
export interface SettlementWork {
    readonly phase: 'BOOTSTRAP' | 'COMPLETE';
    readonly cursor: readonly [string, bigint] | null;
    readonly pending: bigint;
    readonly noticePending: boolean;
    readonly complete: boolean;
    readonly processed?: number;
}
```

## SignedAmount

Runtime export; source: `amounts.ts`.

```ts
export declare class SignedAmount extends ExactAmount {
    constructor(units: bigint);
    static parse(text: string): SignedAmount;
    static fromRpc(value: string | ExactDecimal | bigint): SignedAmount;
}
```

## SignedPayment

Runtime export; source: `wallet-signing.ts`.

```ts
export declare class SignedPayment {
    #private;
    readonly operation: string;
    readonly txid: string;
    readonly wtxid: string;
    readonly encodedFee: Amount;
    readonly state: string;
    constructor(operation: string, txid: string, wtxid: string, encodedFee: Amount, state: string, raw: Uint8Array);
    get raw(): Uint8Array;
}
```

## SigningResult

Runtime export; source: `transactions.ts`.

```ts
export declare class SigningResult {
    readonly transaction: Transaction;
    readonly complete: boolean;
    constructor(transaction: Transaction, complete: boolean);
}
```

## SourceContribution

Type-only export; source: `exchange-reconciliation.ts`.

```ts
export type SourceContribution = Readonly<Record<SourceField, bigint>>;
```

## SourceField

Type-only export; source: `exchange-reconciliation.ts`.

```ts
export type SourceField = typeof SOURCE_FIELDS[number];
```

## SourceReconciliation

Runtime export; source: `exchange-reconciliation.ts`.

```ts
export declare class SourceReconciliation {
    readonly store: SQLiteExchangeStore;
    readonly instance: string;
    readonly alias: string;
    constructor(store: SQLiteExchangeStore, instance: string, alias: string);
    advance(options?: {
        readonly maximumRows?: number;
    }): SourceReconciliationState;
    get state(): SourceReconciliationState;
}
```

## SourceReconciliationState

Runtime export; source: `exchange-reconciliation.ts`.

```ts
export declare class SourceReconciliationState {
    readonly phase: string;
    readonly pending: bigint;
    readonly revision: bigint;
    readonly localComplete: boolean;
    readonly financialAuthorization = false;
    readonly totals: SourceTotals;
    constructor(phase: string, pending: bigint, revision: bigint, localComplete: boolean, totals: SourceTotals);
}
```

## SourceState

Type-only export; source: `exchange-store-reconciliation.ts`.

```ts
export interface SourceState {
    readonly revision: bigint;
    readonly pending: bigint;
    readonly phase: 'UNINITIALIZED' | 'DEPOSITS' | 'FINANCIAL' | 'COMPLETE';
    readonly cursor: readonly [string, bigint] | string | null;
    readonly totals: SourceTotals;
    readonly processed_revision: bigint;
    readonly local_complete: boolean;
}
```

## SourceTotals

Type-only export; source: `exchange-reconciliation.ts`.

```ts
export type SourceTotals = Readonly<Record<SourceField, string>>;
```

## SpentOutput

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class SpentOutput {
    #private;
    readonly outpoint: OutPoint;
    readonly amount: Amount;
    readonly observedTip: string | null;
    constructor(outpoint: OutPoint, amount: Amount, script: Uint8Array, observedTip?: string | null);
    get script(): Uint8Array;
}
```

## SQLiteEventStore

Runtime export; source: `event-store.ts`.

```ts
export declare class SQLiteEventStore implements CheckpointStore {
    #private;
    readonly identity: Readonly<Record<string, JSONValue>>;
    readonly maximumPending: number;
    private constructor();
    static open(filename: string, identity: Readonly<Record<string, RPCInput>>, options?: {
        readonly maximumPending?: number;
        readonly storagePolicy?: JournalStoragePolicy;
    }): Promise<SQLiteEventStore>;
    snapshot(): readonly [bigint, EventState];
    get checkpoint(): EventCheckpoint | null;
    commit(revision: bigint, state: EventState, events: readonly (readonly [string, Readonly<Record<string, RPCInput>>])[]): void;
    markRequired(): void;
    subscribe(subscriptionId: string): void;
    read(subscriptionId: string, limit?: number): readonly DurableEvent[];
    acknowledge(subscriptionId: string, sequence: string): void;
    deliveryFailed(subscriptionId: string, sequence: string): void;
    closeSubscription(subscriptionId: string): void;
    /** Explicit bounded retention; unacknowledged delivery and financial journals never expire.
     * nextAfter is a resumable scan cursor, not evidence of financial completion.
     */
    pruneAcknowledged(options?: {
        readonly afterSequence?: bigint;
        readonly maximumRows?: number;
    }): Readonly<{
        nextAfter: bigint;
        processed: number;
        complete: boolean;
    }>;
    close(): void;
}
```

## SQLiteExchangeStore

Runtime export; source: `exchange-store.ts`.

```ts
export declare class SQLiteExchangeStore {
    #private;
    readonly policy: StoragePolicy;
    private constructor();
    static open(filename: string, options?: {
        readonly policy?: StoragePolicy;
        readonly signal?: AbortSignal;
    }): Promise<SQLiteExchangeStore>;
    bindInstance(identity: ExchangeIdentity): void;
    bindNode(instanceId: string, nodeId: string, endpoint: Readonly<Record<string, RPCInput>>): void;
    recordOperation(instanceId: string, nodeId: string, operationId: string, kind: 'configuration' | 'observation', details: RPCInput): Operation;
    operation(instanceId: string, operationId: string): Operation | null;
    claim(instanceId: string, operationId: string): OperationClaim;
    suspend(instanceId: string, claim: OperationClaim): void;
    completeLocal(instanceId: string, claim: OperationClaim): void;
    history(instanceId: string, operationId: string): readonly SQLRow[];
    bindWallet(instanceId: string, alias: string, nodeId: string, wallet: string, anchor: string, roles: readonly string[], custody: string): void;
    wallets(instanceId: string, alias?: string): readonly Readonly<Record<string, JSONValue>>[];
    recordBackup(instanceId: string, alias: string, evidence: RPCInput): void;
    page(kind: 'wallet_bindings' | 'accounting_consumers' | 'operations' | 'allocations' | 'deposits' | 'financial_operations', instance: string, alias?: string | null, options?: {
        readonly after?: readonly (string | bigint)[];
        readonly limit?: number;
    }): readonly Readonly<Record<string, JSONValue | Uint8Array>>[];
    storageStatus(): ExchangeStorageStatus;
    allocation(...args: Parameters<typeof addresses.allocation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.allocation>;
    customerAllocation(...args: Parameters<typeof addresses.customerAllocation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.customerAllocation>;
    preallocationRequest(...args: Parameters<typeof addresses.preallocationRequest> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.preallocationRequest>;
    reserveAllocation(...args: Parameters<typeof addresses.reserveAllocation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.reserveAllocation>;
    associateAllocation(...args: Parameters<typeof addresses.associateAllocation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.associateAllocation>;
    planAllocationBackup(...args: Parameters<typeof addresses.planAllocationBackup> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.planAllocationBackup>;
    finishAllocation(...args: Parameters<typeof addresses.finishAllocation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.finishAllocation>;
    assignedScripts(...args: Parameters<typeof addresses.assignedScripts> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.assignedScripts>;
    protectInternalDestination(...args: Parameters<typeof addresses.protectInternalDestination> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof addresses.protectInternalDestination>;
    bindMonitor(...args: Parameters<typeof deposits.bindMonitor> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.bindMonitor>;
    monitor(...args: Parameters<typeof deposits.monitor> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.monitor>;
    updateMonitor(...args: Parameters<typeof deposits.updateMonitor> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.updateMonitor>;
    recognizeDeposit(...args: Parameters<typeof deposits.recognizeDeposit> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.recognizeDeposit>;
    deposits(...args: Parameters<typeof deposits.deposits> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.deposits>;
    depositEvents(...args: Parameters<typeof deposits.depositEvents> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof deposits.depositEvents>;
    subscribeAccounting(...args: Parameters<typeof events.subscribeAccounting> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof events.subscribeAccounting>;
    accountingEvents(...args: Parameters<typeof events.accountingEvents> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof events.accountingEvents>;
    acknowledgeAccounting(...args: Parameters<typeof events.acknowledgeAccounting> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof events.acknowledgeAccounting>;
    acknowledgeAccountingBatch(...args: Parameters<typeof events.acknowledgeAccountingBatch> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof events.acknowledgeAccountingBatch>;
    bindSettlementPolicy(...args: Parameters<typeof settlement.bindSettlementPolicy> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.bindSettlementPolicy>;
    beginSettlementWork(...args: Parameters<typeof settlement.beginSettlementWork> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.beginSettlementWork>;
    settlementWorkState(...args: Parameters<typeof settlement.settlementWorkState> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.settlementWorkState>;
    advanceSettlementWork(...args: Parameters<typeof settlement.advanceSettlementWork> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.advanceSettlementWork>;
    recordSettlements(...args: Parameters<typeof settlement.recordSettlements> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.recordSettlements>;
    settlement(...args: Parameters<typeof settlement.settlement> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.settlement>;
    settlements(...args: Parameters<typeof settlement.settlements> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.settlements>;
    suspendSettlements(...args: Parameters<typeof settlement.suspendSettlements> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.suspendSettlements>;
    flushSettlementNotice(...args: Parameters<typeof settlement.flushSettlementNotice> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof settlement.flushSettlementNotice>;
    beginHistory(...args: Parameters<typeof normalizedHistory.beginHistory> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.beginHistory>;
    historyState(...args: Parameters<typeof normalizedHistory.historyState> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyState>;
    historyTarget(...args: Parameters<typeof normalizedHistory.historyTarget> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyTarget>;
    historyClaim(...args: Parameters<typeof normalizedHistory.historyClaim> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyClaim>;
    historyRelease(...args: Parameters<typeof normalizedHistory.historyRelease> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyRelease>;
    historySave(...args: Parameters<typeof normalizedHistory.historySave> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historySave>;
    historyContains(...args: Parameters<typeof normalizedHistory.historyContains> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyContains>;
    historyPage(...args: Parameters<typeof normalizedHistory.historyPage> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyPage>;
    historyObserve(...args: Parameters<typeof normalizedHistory.historyObserve> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyObserve>;
    historyMatchAddresses(...args: Parameters<typeof normalizedHistory.historyMatchAddresses> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyMatchAddresses>;
    historyReady(...args: Parameters<typeof normalizedHistory.historyReady> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof normalizedHistory.historyReady>;
    financialOperation(...args: Parameters<typeof financial.financialOperation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.financialOperation>;
    financialOperations(...args: Parameters<typeof financial.financialOperations> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.financialOperations>;
    recordFinancialOperation(...args: Parameters<typeof financial.recordFinancialOperation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.recordFinancialOperation>;
    creditRequest(...args: Parameters<typeof financial.creditRequest> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.creditRequest>;
    financialReceipt(...args: Parameters<typeof financial.financialReceipt> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.financialReceipt>;
    financialReversalReceipt(...args: Parameters<typeof financial.financialReversalReceipt> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.financialReversalReceipt>;
    financialHoldExists(...args: Parameters<typeof financial.financialHoldExists> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.financialHoldExists>;
    accountingGate(...args: Parameters<typeof financial.accountingGate> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.accountingGate>;
    recordAccountingReport(...args: Parameters<typeof financial.recordAccountingReport> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof financial.recordAccountingReport>;
    beginSourceReconciliation(...args: Parameters<typeof reconciliation.beginSourceReconciliation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof reconciliation.beginSourceReconciliation>;
    sourceReconciliationState(...args: Parameters<typeof reconciliation.sourceReconciliationState> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof reconciliation.sourceReconciliationState>;
    advanceSourceReconciliation(...args: Parameters<typeof reconciliation.advanceSourceReconciliation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof reconciliation.advanceSourceReconciliation>;
    advanceCoreAudit(...args: Parameters<typeof reconciliation.advanceCoreAudit> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof reconciliation.advanceCoreAudit>;
    executionControl(...args: Parameters<typeof control.executionControl> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof control.executionControl>;
    requireExecutionEnabled(...args: Parameters<typeof control.requireExecutionEnabled> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof control.requireExecutionEnabled>;
    setExecutionSuspension(...args: Parameters<typeof control.setExecutionSuspension> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof control.setExecutionSuspension>;
    withdrawal(...args: Parameters<typeof withdrawals.withdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.withdrawal>;
    bindWithdrawalSettings(...args: Parameters<typeof withdrawals.bindWithdrawalSettings> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.bindWithdrawalSettings>;
    authorizeWithdrawal(...args: Parameters<typeof withdrawals.authorizeWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.authorizeWithdrawal>;
    claimWithdrawal(...args: Parameters<typeof withdrawals.claimWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.claimWithdrawal>;
    reserveWithdrawal(...args: Parameters<typeof withdrawals.reserveWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.reserveWithdrawal>;
    transitionWithdrawal(...args: Parameters<typeof withdrawals.transitionWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.transitionWithdrawal>;
    confirmWithdrawalObservation(...args: Parameters<typeof withdrawals.confirmWithdrawalObservation> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.confirmWithdrawalObservation>;
    holdWithdrawal(...args: Parameters<typeof withdrawals.holdWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.holdWithdrawal>;
    recoverSubmissionClaim(...args: Parameters<typeof withdrawals.recoverSubmissionClaim> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.recoverSubmissionClaim>;
    cancelWithdrawal(...args: Parameters<typeof withdrawals.cancelWithdrawal> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.cancelWithdrawal>;
    recoveryPage(...args: Parameters<typeof withdrawals.recoveryPage> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof withdrawals.recoveryPage>;
    bindBatchPolicy(...args: Parameters<typeof batches.bindBatchPolicy> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.bindBatchPolicy>;
    reviseBatchPolicy(...args: Parameters<typeof batches.reviseBatchPolicy> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.reviseBatchPolicy>;
    enqueueBatch(...args: Parameters<typeof batches.enqueueBatch> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.enqueueBatch>;
    queuedBatches(...args: Parameters<typeof batches.queuedBatches> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.queuedBatches>;
    verifyBatchMembership(...args: Parameters<typeof batches.verifyBatchMembership> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.verifyBatchMembership>;
    createBatch(...args: Parameters<typeof batches.createBatch> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.createBatch>;
    unreservedCandidates(...args: Parameters<typeof batches.unreservedCandidates> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.unreservedCandidates>;
    recordBatchSelection(...args: Parameters<typeof batches.recordBatchSelection> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.recordBatchSelection>;
    memberBatch(...args: Parameters<typeof batches.memberBatch> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.memberBatch>;
    batchSelection(...args: Parameters<typeof batches.batchSelection> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.batchSelection>;
    batchMemberRows(...args: Parameters<typeof batches.batchMemberRows> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof batches.batchMemberRows>;
    authorizeInternalTransfer(...args: Parameters<typeof internal.authorizeInternalTransfer> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof internal.authorizeInternalTransfer>;
    consolidationDeadline(...args: Parameters<typeof internal.consolidationDeadline> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof internal.consolidationDeadline>;
    dueConsolidations(...args: Parameters<typeof internal.dueConsolidations> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof internal.dueConsolidations>;
    observeInternalReceipt(...args: Parameters<typeof internal.observeInternalReceipt> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof internal.observeInternalReceipt>;
    bindCustodyProfile(...args: Parameters<typeof treasury.bindCustodyProfile> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof treasury.bindCustodyProfile>;
    custodyProfile(...args: Parameters<typeof treasury.custodyProfile> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof treasury.custodyProfile>;
    authorizeTreasury(...args: Parameters<typeof treasury.authorizeTreasury> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof treasury.authorizeTreasury>;
    reserveExactInputs(...args: Parameters<typeof treasury.reserveExactInputs> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof treasury.reserveExactInputs>;
    recordTreasuryReceipt(...args: Parameters<typeof treasury.recordTreasuryReceipt> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof treasury.recordTreasuryReceipt>;
    operationalBacklog(...args: Parameters<typeof monitoring.operationalBacklog> extends readonly [SQLiteExchangeStore, ...infer Rest] ? Rest : never): ReturnType<typeof monitoring.operationalBacklog>;
    verifyWithdrawalClaim(row: withdrawals.WithdrawalRecord | null, claim: OperationClaim, expected: readonly string[]): void;
    close(): void;
}
```

## STANDARD_CONTEXT

Runtime export; source: `transactions-independent.ts`.

```ts
export declare const STANDARD_CONTEXT: Uint8Array<ArrayBuffer>;
```

## standardAuthDigest

Runtime export; source: `transactions-independent.ts`.

```ts
export declare function standardAuthDigest(native: NativeLibrary, network: NetworkParameters, transaction: Transaction, spent: readonly SpentOutput[], inputIndex: number, options?: NativeOperationOptions): Promise<Uint8Array>;
```

## standardContext

Runtime export; source: `transactions-independent.ts`.

```ts
export declare function standardContext(): Uint8Array;
```

## StandardPSBT

Runtime export; source: `transactions-psbt.ts`.

```ts
export declare class StandardPSBT {
    #private;
    constructor(globalMap: PSBTMap, inputMaps: readonly PSBTMap[], outputMaps: readonly PSBTMap[]);
    get globalMap(): PSBTMap;
    get inputMaps(): readonly PSBTMap[];
    get outputMaps(): readonly PSBTMap[];
    get unsigned(): Transaction;
    static parse(value: string | Uint8Array): StandardPSBT;
    encode(): string;
    protected validateInputs(): void;
    previousOutputs(options?: {
        readonly requireFull?: boolean;
    }): readonly SpentOutput[];
    merge(other: StandardPSBT): StandardPSBT;
    finalize(native: NativeLibrary, network: NetworkParameters, options: NativeOperationOptions & {
        readonly limits: FeeLimits;
        readonly resources?: TransactionResources;
    }): Promise<Uint8Array>;
}
```

## StandardWalletSigner

Runtime export; source: `wallet-signing.ts`.

```ts
export declare class StandardWalletSigner {
    #private;
    readonly wallet: EncryptedWallet;
    readonly provider: BlockchainProvider;
    readonly database: WalletDatabase;
    readonly store: WalletStateStore;
    readonly signing: WalletSigningStore;
    get selector(): WalletCoinSelector;
    readonly dustRate: FeeRate;
    constructor(wallet: EncryptedWallet, provider: BlockchainProvider, options?: {
        readonly dustRate?: FeeRate;
    });
    approve(operation: string, preview: FundingPreview, options: CallOptions & {
        readonly authorize: true;
    }): Promise<InputReservation>;
    sign(operation: string, options: CallOptions & {
        readonly claim: string;
        readonly authorize: true;
    }): Promise<SignedPayment>;
    evidence(operation: string, claim: string): Promise<SignedPayment>;
}
```

## StaticCredentials

Runtime export; source: `rpc-config.ts`.

```ts
export declare class StaticCredentials implements CredentialProvider {
    #private;
    constructor(credentials: Credentials);
    getCredentials(): Credentials;
    toJSON(): string;
    [inspectSymbol](): string;
}
```

## StoragePolicy

Runtime export; source: `storage-policy.ts`.

```ts
export declare class StoragePolicy {
    readonly pageSize: number;
    readonly maximumPageSize: number;
    readonly maximumMaterialized: number;
    readonly maximumPendingEvents: number;
    readonly maximumBatchQueue: number;
    readonly maximumDatabaseBytes: bigint | null;
    readonly minimumFreeBytes: bigint;
    readonly busyTimeoutMs: number;
    readonly cacheKiB: number;
    readonly migrationTimeoutSeconds: number;
    readonly warningUsedPercent: number;
    readonly criticalUsedPercent: number;
    readonly maximumInstances: number;
    readonly maximumNodesPerInstance: number;
    readonly maximumWalletsPerInstance: bigint | null;
    readonly maximumConsumersPerInstance: bigint | null;
    readonly recordQuotas: Readonly<Record<string, bigint>>;
    constructor(options?: StoragePolicyOptions);
}
```

## StoragePolicyOptions

Type-only export; source: `storage-policy.ts`.

```ts
export interface StoragePolicyOptions {
    readonly pageSize?: number;
    readonly maximumPageSize?: number;
    readonly maximumMaterialized?: number;
    readonly maximumPendingEvents?: number;
    readonly maximumBatchQueue?: number;
    readonly maximumDatabaseBytes?: bigint | null;
    readonly minimumFreeBytes?: bigint;
    readonly busyTimeoutMs?: number;
    readonly cacheKiB?: number;
    readonly migrationTimeoutSeconds?: number;
    readonly warningUsedPercent?: number;
    readonly criticalUsedPercent?: number;
    readonly maximumInstances?: number;
    readonly maximumNodesPerInstance?: number;
    readonly maximumWalletsPerInstance?: bigint | null;
    readonly maximumConsumersPerInstance?: bigint | null;
    readonly recordQuotas?: Readonly<Record<string, bigint>>;
}
```

## StorageStatus

Type-only export; source: `storage-policy.ts`.

```ts
export interface StorageStatus {
    readonly schema_version: bigint;
    readonly status: 'OK' | 'WARNING' | 'CRITICAL';
    readonly used_percent: bigint;
    readonly database_bytes: bigint;
    readonly maximum_database_bytes: bigint | null;
    readonly filesystem_free_bytes: bigint;
    readonly retention: string;
}
```

## StoredGroup

Runtime export; source: `wallet-group-store.ts`.

```ts
export declare class StoredGroup {
    #private;
    readonly sequence: bigint;
    readonly recordId: string;
    readonly operation: string;
    readonly account: number;
    readonly purpose: 0 | 1 | 2;
    readonly groupIndex: number;
    readonly origin: GroupOrigin;
    readonly vaultRecordId: string | null;
    readonly state: 'PREPARING' | 'READY';
    readonly label: string;
    readonly retired: boolean;
    readonly version: bigint;
    constructor(sequence: bigint, recordId: string, operation: string, account: number, purpose: 0 | 1 | 2, groupIndex: number, publicKey: Uint8Array, origin: GroupOrigin, vaultRecordId: string | null, state: 'PREPARING' | 'READY', label: string, retired: boolean, version: bigint);
    get publicKey(): Uint8Array;
}
```

## StoredGroupMember

Type-only export; source: `wallet-group-store.ts`; root alias of `GroupMember`.

```ts
export interface GroupMember {
    readonly position: number;
    readonly nonce: Uint8Array;
    readonly address: WalletAddressRecord;
}
```

## StoredOperation

Runtime export; source: `wallet-state.ts`.

```ts
export declare class StoredOperation {
    readonly sequence: bigint;
    readonly operation: string;
    readonly kind: 'PAYMENT' | 'PSBT';
    readonly approval: Readonly<Record<string, JSONValue>>;
    readonly fingerprint: string;
    readonly state: OperationState;
    readonly claim: string | null;
    readonly version: bigint;
    constructor(sequence: bigint, operation: string, kind: 'PAYMENT' | 'PSBT', approval: Readonly<Record<string, JSONValue>>, fingerprint: string, state: OperationState, claim: string | null, version: bigint);
}
```

## StoredOutput

Runtime export; source: `wallet-state.ts`.

```ts
export declare class StoredOutput {
    readonly sequence: bigint;
    readonly observation: OutputObservation;
    readonly version: bigint;
    constructor(sequence: bigint, observation: OutputObservation, version: bigint);
    equals(other: StoredOutput): boolean;
}
```

## streamIdentity

Runtime export; source: `events.ts`.

```ts
export declare function streamIdentity(rpc: RPCInterface, options: {
    readonly sourceId: string;
    readonly streamId: string;
}): Readonly<Record<string, RPCInput>>;
```

## SubmissionJournal

Runtime export; source: `submission-journal.ts`.

```ts
export declare class SubmissionJournal {
    #private;
    readonly storagePolicy: JournalStoragePolicy;
    private constructor();
    static open(filename: string, options?: {
        readonly storagePolicy?: JournalStoragePolicy;
    }): Promise<SubmissionJournal>;
    prepare(operationId: string, kind: 'fund' | 'sign' | 'psbt_fund' | 'psbt_sign' | 'broadcast' | 'wallet_mutation', evidence: Readonly<Record<string, RPCInput>>): void;
    record(operationId: string, state: 'COMPLETED' | 'AMBIGUOUS' | 'RPC_ERROR' | 'NOT_SUBMITTED' | 'REJECTED'): void;
    evidence(operationId: string): JournalEvidence | null;
    recoveryRequired(scope: Readonly<Record<string, RPCInput>>): boolean;
    hasUnresolved(): boolean;
    [JOURNAL_RECOVERY](scope: Readonly<Record<string, RPCInput>>): void;
    [JOURNAL_RECONCILE](operationId: string): void;
    /** Package-only, after unique Core-label ownership proof and permanent address association. */
    [JOURNAL_ISSUANCE](operationId: string, scope: Readonly<Record<string, RPCInput>>, method: 'getnewaddress' | 'getnewmercaweaveaddress'): void;
    storageStatus(): Readonly<Record<string, JSONValue>>;
    close(): void;
}
```

## SubmissionStatus

Type-only export; source: `wallet-submission.ts`.

```ts
export interface SubmissionStatus {
    readonly operation: string;
    readonly txid: string;
    readonly state: string;
    readonly confirmations: bigint | null;
    readonly observedTip: string;
}
```

## SyncPolicy

Runtime export; source: `wallet-sync.ts`.

```ts
export declare class SyncPolicy {
    readonly eventsPerStep: number;
    readonly maximumMempoolTransactions: number;
    readonly mempool: boolean;
    constructor(options?: {
        readonly eventsPerStep?: number;
        readonly maximumMempoolTransactions?: number;
        readonly mempool?: boolean;
    });
}
```

## SyncProgress

Type-only export; source: `wallet-sync.ts`.

```ts
export interface SyncProgress {
    readonly state: string;
    readonly height: bigint;
    readonly events: number;
    readonly complete: boolean;
}
```

## Transaction

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class Transaction {
    readonly txid: TransactionID;
    readonly wtxid: WitnessTransactionID;
    readonly version: bigint;
    readonly locktime: bigint;
    readonly inputs: readonly TransactionInput[];
    readonly outputs: readonly DecodedOutput[];
    readonly metrics: FeeSize;
    readonly raw: string;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    constructor(txid: TransactionID, wtxid: WitnessTransactionID, version: bigint, locktime: bigint, inputs: readonly TransactionInput[], outputs: readonly DecodedOutput[], metrics: FeeSize, raw: string, additionalFields: Readonly<Record<string, JSONValue>>);
    static fromRpc(value: unknown, raw: string): Transaction;
}
```

## transactionBalance

Runtime export; source: `amounts.ts`.

```ts
export declare function transactionBalance(inputs: Iterable<readonly [string, Amount]>, outputs: Iterable<Amount>): Balance;
```

## TransactionClient

Runtime export; source: `transactions.ts`.

```ts
export declare class TransactionClient {
    #private;
    constructor(rpc: RPCInterface, journal: SubmissionJournal);
    [TRANSACTION_SCOPE](): Readonly<Record<string, RPCInput>>;
    [CORE_WALLET_OPERATION]<T>(method: string, params: RPCParameters, id: string, evidence: Readonly<Record<string, RPCInput>>, decode: (value: JSONValue) => T | Promise<T>, options?: CallOptions): Promise<T>;
    construct(inputs: readonly TransactionInput[], outputs: readonly TransactionOutput[], options?: CallOptions & {
        readonly locktime?: bigint;
        readonly replaceable?: boolean;
    }): Promise<string>;
    decode(raw: string, options?: CallOptions): Promise<Transaction>;
    constructOrdered(inputs: readonly TransactionInput[], outputs: readonly TransactionOutput[], options?: CallOptions & {
        readonly locktime?: bigint;
    }): Promise<string>;
    rawTransaction(txid: TransactionID, options?: CallOptions & {
        readonly blockHash?: string;
    }): Promise<Transaction>;
    walletTransaction(txid: TransactionID, options?: CallOptions): Promise<WalletTransaction>;
    status(txid: TransactionID, options?: CallOptions & {
        readonly requiredConfirmations?: bigint;
    }): Promise<TransactionStatus>;
    estimateRate(confirmationTarget?: number, options?: CallOptions): Promise<FeeRate | null>;
    spentOutputs(tx: Transaction, options?: CallOptions): Promise<readonly SpentOutput[]>;
    fund(raw: string, options: FundingOptions): Promise<FundedTransaction>;
    sign(raw: string, options: FinancialOptions): Promise<SigningResult>;
    psbtCreate(inputs: readonly TransactionInput[], outputs: readonly TransactionOutput[], options?: CallOptions & {
        readonly locktime?: bigint;
    }): Promise<PSBTResult>;
    psbtInspect(psbt: string, options?: CallOptions & {
        readonly analyze?: boolean;
    }): Promise<Readonly<Record<string, JSONValue>>>;
    psbtFund(inputs: readonly TransactionInput[], outputs: readonly TransactionOutput[], options: FundingOptions & {
        readonly locktime?: bigint;
    }): Promise<PSBTResult>;
    psbtProcess(psbt: string, options: FinancialOptions): Promise<PSBTResult>;
    psbtConvert(raw: string, options: FinancialOptions): Promise<PSBTResult>;
    psbtFinalize(psbt: string, options?: CallOptions): Promise<PSBTResult>;
    testAcceptance(raw: string, options: CallOptions & {
        readonly limits: FeeLimits;
    }): Promise<Readonly<Record<string, JSONValue>>>;
    broadcast(raw: string, options: FinancialOptions): Promise<TransactionID>;
    reconcile(operationId: string, options?: CallOptions): Promise<TransactionState>;
}
```

## transactionDigest

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function transactionDigest(value: Uint8Array): string;
```

## TransactionEvidence

Type-only export; source: `wallet-provider.ts`.

```ts
export interface TransactionEvidence {
    readonly availability: Availability;
    readonly transaction: Transaction | null;
    readonly reason: string;
}
```

## TransactionId

Type-only export; source: `contracts.ts`.

```ts
export type TransactionId = Hash256Text & {
    readonly __transactionId: unique symbol;
};
```

## TransactionID

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class TransactionID {
    readonly value: string;
    constructor(value: string);
    equals(other: unknown): boolean;
}
```

## TransactionInput

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class TransactionInput {
    #private;
    readonly outpoint: OutPoint;
    readonly sequence: bigint;
    readonly coinbase: boolean;
    constructor(outpoint: OutPoint, sequence?: bigint, scriptSig?: Uint8Array, witness?: readonly Uint8Array[], coinbase?: boolean);
    get scriptSig(): Uint8Array;
    get witness(): readonly Uint8Array[];
    toRpc(): RPCParameters;
    equals(other: unknown): boolean;
}
```

## TransactionObservationOptions

Type-only export; source: `wallet-state.ts`.

```ts
export interface TransactionObservationOptions {
    readonly height?: bigint | null;
    readonly blockHash?: string | null;
    readonly fee?: Amount | null;
    readonly expectedVersion?: bigint;
}
```

## TransactionOutput

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class TransactionOutput {
    readonly address: Address;
    readonly amount: Amount;
    constructor(address: Address, amount: Amount);
}
```

## TransactionResources

Runtime export; source: `transactions-independent.ts`.

```ts
export declare class TransactionResources {
    readonly maximumBytes: number;
    readonly maximumWeight: number;
    readonly maximumVerificationCost: number;
    readonly maximumInputs: number;
    readonly maximumOutputs: number;
    constructor(options?: {
        readonly maximumBytes?: number;
        readonly maximumWeight?: number;
        readonly maximumVerificationCost?: number;
        readonly maximumInputs?: number;
        readonly maximumOutputs?: number;
    });
    validate(metrics: FeeSize, cost: bigint): void;
}
```

## TransactionState

Runtime export; source: `transactions-wire.ts`.

```ts
export declare enum TransactionState {
    DRAFT = "DRAFT",
    FUNDED = "FUNDED",
    SIGNED = "SIGNED",
    LOCALLY_VALIDATED = "LOCALLY_VALIDATED",
    BROADCAST_SUBMITTED = "BROADCAST_SUBMITTED",
    MEMPOOL_OBSERVED = "MEMPOOL_OBSERVED",
    CONFIRMED = "CONFIRMED",
    CONFIRMATION_REQUIREMENT_MET = "CONFIRMATION_REQUIREMENT_MET",
    REJECTED = "REJECTED",
    AMBIGUOUS = "AMBIGUOUS",
    CONFLICTED = "CONFLICTED",
    REPLACED = "REPLACED",
    EVICTED = "EVICTED",
    REORGANIZED = "REORGANIZED",
    UNKNOWN = "UNKNOWN"
}
```

## TransactionStatus

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class TransactionStatus {
    readonly txid: TransactionID;
    readonly state: TransactionState;
    readonly confirmations: bigint | null;
    readonly blockHash: string | null;
    readonly observedTip: string;
    readonly source: string;
    constructor(txid: TransactionID, state: TransactionState, confirmations: bigint | null, blockHash: string | null, observedTip: string, source: string);
}
```

## Transport

Type-only export; source: `rpc-transport.ts`.

```ts
export interface Transport {
    setConnectionVerifier(verifier: ConnectionVerifier): void;
    request(payload: Uint8Array, credentials: Credentials, options?: RequestOptions): Promise<TransportResponse>;
    close(): void;
}
```

## TransportConnection

Type-only export; source: `rpc-transport.ts`.

```ts
export interface TransportConnection {
    request(payload: Uint8Array, credentials: Credentials, options?: RequestOptions): Promise<TransportResponse>;
}
```

## TransportError

Runtime export; source: `errors.ts`.

```ts
export declare class TransportError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## TransportOptions

Type-only export; source: `rpc-transport.ts`.

```ts
export interface TransportOptions {
    readonly connectionTimeoutMs?: number;
    readonly responseTimeoutMs?: number;
    readonly totalTimeoutMs?: number;
    readonly poolTimeoutMs?: number;
    readonly idleTimeoutMs?: number;
    readonly maxConnections?: number;
    readonly maxQueued?: number;
    readonly requestLimit?: number;
    readonly responseLimit?: number;
    readonly allowLargeResponse?: boolean;
}
```

## TransportResponse

Type-only export; source: `rpc-transport.ts`.

```ts
export interface TransportResponse {
    readonly status: number;
    readonly body: Uint8Array;
}
```

## TreasuryAuthorization

Type-only export; source: `exchange-treasury.ts`.

```ts
export interface TreasuryAuthorization extends CallOptions {
    readonly custodyId: string;
    readonly destination: Address;
    readonly amount: Amount;
    readonly feeLimits: FeeLimits;
    readonly approvalEvidence?: RPCInput;
    readonly authorize: true;
}
```

## TreasuryEnvelope

Runtime export; source: `exchange-treasury-types.ts`.

```ts
export declare class TreasuryEnvelope {
    readonly value: Readonly<Record<string, JSONValue>>;
    constructor(value: Readonly<Record<string, RPCInput>>);
    toRecord(): Readonly<Record<string, JSONValue>>;
    toJSON(): Readonly<Record<string, JSONValue>>;
    toJSONString(): string;
    static fromJSON(text: string): TreasuryEnvelope;
}
```

## TreasuryService

Runtime export; source: `exchange-treasury.ts`.

```ts
export declare class TreasuryService {
    #private;
    readonly registry: WalletRegistry;
    readonly store: WalletRegistry['store'];
    readonly accounting: AccountingService;
    readonly instance: string;
    readonly liquidity: LiquidityMonitor;
    constructor(registry: WalletRegistry, options: TreasuryServiceOptions);
    registerCustody(manifest: OfflineCustodyManifest, options: CallOptions & {
        readonly authorize: true;
    }): Promise<void>;
    authorize(operationId: string, options: TreasuryAuthorization): Promise<WithdrawalObservation>;
    requestReplenishment(operationId: string, options: ReplenishmentAuthorization): Promise<TreasuryEnvelope>;
    claim(operationId: string, options?: CallOptions): Promise<OperationClaim>;
    reserve(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    construct(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    fund(claim: OperationClaim, options: CallOptions & {
        readonly rate: FeeRate;
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    sign(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    validate(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    broadcast(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    claimReplenishment(operationId: string, options?: CallOptions): Promise<OperationClaim>;
    importReplenishment(claim: OperationClaim, artifact: TreasuryEnvelope | Readonly<Record<string, RPCInput>>, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    broadcastReplenishment(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    reconcile(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    recoverSubmission(operationId: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    recoverReplenishment(operationId: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    cancel(claim: OperationClaim, options: {
        readonly authorize: true;
    }): WithdrawalObservation;
}
```

## TreasuryServiceOptions

Type-only export; source: `exchange-treasury.ts`.

```ts
export interface TreasuryServiceOptions {
    readonly accounting: AccountingService;
    readonly custodyVerifier: OfflineCustodyVerifier;
    readonly allowedDestinations: readonly Address[];
    readonly liquidityPolicy: LiquidityPolicy;
    readonly limits?: WithdrawalLimits;
    readonly approvalPolicy?: ExternalApprovalPolicy;
}
```

## TxOutRequest

Runtime export; source: `rpc-methods.ts`.

```ts
export declare class TxOutRequest {
    readonly vout: bigint;
    readonly includeMempool: boolean;
    readonly txid: string;
    constructor(txid: string, vout: bigint, includeMempool?: boolean);
    toRpc(): RPCRequest;
}
```

## TypedCall

Runtime export; source: `rpc-methods.ts`.

```ts
export declare class TypedCall<T> {
    readonly request: RPCRequest;
    readonly decode: (value: JSONValue) => T;
    constructor(request: RPCRequest, decode: (value: JSONValue) => T);
}
```

## TypedRPC

Runtime export; source: `rpc-methods.ts`.

```ts
export declare class TypedRPC {
    readonly client: RPCInterface;
    constructor(client: RPCInterface);
    execute<T>(call: TypedCall<T>): Promise<T>;
    chainInfo(): Promise<ChainInfo>;
    networkInfo(): Promise<NetworkInfo>;
    blockHash(request: BlockHashRequest): Promise<string>;
    blockHeader(request: BlockHeaderRequest): Promise<BlockHeader>;
    txOut(request: TxOutRequest): Promise<UTXOInfo | null>;
    walletInfo(): Promise<WalletInfo>;
    walletTransaction(txid: string): Promise<WalletTransaction>;
    capability(method: string): Promise<Capability>;
}
```

## uint

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function uint(value: bigint, maximum?: bigint): bigint;
```

## UnlockPolicy

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class UnlockPolicy {
    readonly allowUnlock: boolean;
    readonly maximumSeconds: number;
    constructor(options?: {
        readonly allowUnlock?: boolean;
        readonly maximumSeconds?: number;
    });
}
```

## UnsignedGroupTransaction

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare class UnsignedGroupTransaction {
    readonly network: NetworkParameters;
    readonly transaction: Transaction;
    readonly changeIndex: bigint | null;
    readonly estimatedSignedMetrics: FeeSize;
    readonly verificationCost: bigint;
    readonly candidateHeight: bigint;
    readonly recipientIndexes: readonly bigint[];
    readonly groups: readonly AuthorizationGroup[];
    readonly spentOutputs: readonly SpentOutput[];
    constructor(network: NetworkParameters, transaction: Transaction, recipientIndexes: readonly bigint[], changeIndex: bigint | null, estimatedSignedMetrics: FeeSize, verificationCost: bigint, groups: readonly AuthorizationGroup[], spent: readonly SpentOutput[], candidateHeight: bigint);
}
```

## UnsignedStandardTransaction

Runtime export; source: `transactions-independent.ts`.

```ts
export declare class UnsignedStandardTransaction {
    readonly network: NetworkParameters;
    readonly transaction: Transaction;
    readonly changeIndex: bigint | null;
    readonly estimatedSignedMetrics: FeeSize;
    readonly verificationCost: bigint;
    readonly recipientIndexes: readonly bigint[];
    constructor(network: NetworkParameters, transaction: Transaction, recipientIndexes: readonly bigint[], changeIndex: bigint | null, estimatedSignedMetrics: FeeSize, verificationCost: bigint);
}
```

## UTXOClient

Runtime export; source: `utxo.ts`.

```ts
export declare class UTXOClient {
    #private;
    constructor(rpc: RPCInterface, node?: RPCInterface);
    lookup(outpoint: OutPoint, options?: CallOptions & {
        readonly includeMempool?: boolean;
    }): Promise<UTXOObservation>;
    walletUnspent(filters?: UTXOFilters): Promise<readonly WalletUTXO[]>;
    walletCandidates(filters?: UTXOFilters): Promise<WalletUTXOCandidates>;
    walletLocks(options?: CallOptions): Promise<readonly OutPoint[]>;
    utxoSetInfo(): Promise<Readonly<Record<string, JSONValue>>>;
    scanAddresses(addresses: readonly Address[], options?: {
        readonly authorizeScan?: true;
        readonly maximumOutputs?: number;
        readonly timeoutMs?: number;
        readonly signal?: AbortSignal;
    }): Promise<Readonly<Record<string, JSONValue>>>;
    scanStatus(): Promise<Readonly<Record<string, JSONValue>> | null>;
    abortScan(options?: {
        readonly authorizeAbort?: true;
    }): Promise<boolean>;
    iterWalletUnspent(filters?: UTXOFilters): AsyncGenerator<WalletUTXO>;
    static total(values: readonly WalletUTXO[]): Amount;
}
```

## UTXOFilters

Type-only export; source: `utxo.ts`.

```ts
export interface UTXOFilters extends CallOptions {
    readonly minimumConfirmations?: bigint;
    readonly maximumConfirmations?: bigint;
    readonly maximumOutputs?: number;
    readonly includeImmature?: boolean;
    readonly addresses?: readonly Address[];
    readonly eligibleOnly?: boolean;
    readonly signal?: AbortSignal;
}
```

## UTXOInfo

Runtime export; source: `rpc-models.ts`.

```ts
export declare class UTXOInfo {
    readonly bestBlock: string;
    readonly confirmations: bigint;
    readonly amount: Amount;
    readonly coinbase: boolean;
    readonly scriptPubKey: Readonly<Record<string, JSONValue>>;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): UTXOInfo | null;
}
```

## UTXOObservation

Runtime export; source: `utxo.ts`.

```ts
export declare class UTXOObservation {
    readonly outpoint: OutPoint;
    readonly state: UTXOState;
    readonly bestBlockHash: string;
    readonly amount: Amount | null;
    readonly confirmations: bigint | null;
    readonly coinbase: boolean | null;
    readonly scriptPubKey: ScriptPubKey | null;
    readonly source = "core_gettxout";
    constructor(outpoint: OutPoint, state: UTXOState, bestBlockHash: string, amount: Amount | null, confirmations: bigint | null, coinbase: boolean | null, scriptPubKey: ScriptPubKey | null);
    get mature(): boolean | null;
}
```

## UTXOState

Runtime export; source: `utxo.ts`.

```ts
export declare enum UTXOState {
    UNSPENT = "UNSPENT",
    SPENT = "SPENT",
    UNKNOWN = "UNKNOWN",
    INCONSISTENT = "INCONSISTENT"
}
```

## validatePSBT

Runtime export; source: `transactions.ts`.

```ts
export declare function validatePSBT(value: string): string;
```

## ValidationError

Runtime export; source: `errors.ts`.

```ts
export declare class ValidationError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## vector

Runtime export; source: `transactions-wire.ts`.

```ts
export declare function vector(value: Uint8Array): Uint8Array;
```

## VerifiedWebhook

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare class VerifiedWebhook {
    #private;
    readonly eventId: string;
    readonly timestamp: bigint;
    constructor(eventId: string, timestamp: bigint, body: Uint8Array);
    get body(): Uint8Array;
}
```

## verifyGrouped

Runtime export; source: `transactions-mercaweave.ts`.

```ts
export declare function verifyGrouped(native: NativeLibrary, prepared: UnsignedGroupTransaction, raw: Uint8Array, options?: NativeOperationOptions & {
    readonly resources?: TransactionResources;
}): Promise<boolean>;
```

## verifyGroupedFees

Runtime export; source: `wallet-group-fees.ts`.

```ts
export declare function verifyGroupedFees(preview: GroupFundingPreview, raw: Uint8Array): Amount;
```

## verifyOrderedOutputs

Runtime export; source: `transactions.ts`.

```ts
export declare function verifyOrderedOutputs(transaction: Transaction, outputs: readonly TransactionOutput[], options: {
    readonly funded: FundedTransaction;
    readonly change: Address;
    readonly limits: FeeLimits;
}): readonly bigint[];
```

## verifyPSBTSignatures

Runtime export; source: `transactions-psbt.ts`.

```ts
export declare function verifyPSBTSignatures(psbt: StandardPSBT, native: NativeLibrary, network: NetworkParameters, options?: NativeOperationOptions): Promise<void>;
```

## verifySignedFees

Runtime export; source: `wallet-fees.ts`.

```ts
export declare function verifySignedFees(preview: FundingPreview, raw: Uint8Array): Amount;
```

## verifyWebhook

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare function verifyWebhook(secret: WebhookSecret, headers: WebhookHeaderCollection, body: Uint8Array, options: {
    readonly now: bigint;
}): VerifiedWebhook;
```

## WalletAddress

Runtime export; source: `wallet-addresses.ts`.

```ts
export declare class WalletAddress implements WalletAddressRecord {
    #private;
    readonly sequence: bigint;
    readonly recordId: string;
    readonly operationId: string;
    readonly keySequence: bigint | null;
    readonly address: string;
    readonly origin: WalletAddressRecord['origin'];
    constructor(record: WalletAddressRecord);
    get script(): Uint8Array;
}
```

## WalletAddressRecord

Type-only export; source: `wallet-database.ts`.

```ts
export interface WalletAddressRecord {
    readonly sequence: bigint;
    readonly recordId: string;
    readonly operationId: string;
    readonly keySequence: bigint | null;
    readonly address: string;
    readonly script: Uint8Array;
    readonly origin: 'DERIVED' | 'IMPORTED' | 'WATCH_ONLY' | 'MERCAWEAVE';
}
```

## WalletBalances

Runtime export; source: `wallet-core.ts`.

```ts
export declare class WalletBalances {
    readonly available: boolean;
    readonly confirmed: Amount | null;
    readonly trusted: Amount | null;
    readonly unconfirmedPending: Amount | null;
    readonly immature: Amount | null;
    readonly observedTip: string | null;
    readonly reason: string | null;
    constructor(available: boolean, confirmed: Amount | null, trusted: Amount | null, unconfirmedPending: Amount | null, immature: Amount | null, observedTip: string | null, reason?: string | null);
}
```

## WalletBinding

Type-only export; source: `exchange-wallets.ts`.

```ts
export interface WalletBinding {
    readonly alias: string;
    readonly node_id: string;
    readonly wallet: string;
    readonly anchor: string;
    readonly roles: readonly WalletRole[];
    readonly custody: WalletCustody;
    readonly backup: Readonly<Record<string, JSONValue>> | null;
}
```

## WalletClient

Runtime export; source: `wallet-core.ts`.

```ts
export declare class WalletClient {
    #private;
    readonly journal: SubmissionJournal;
    constructor(rpc: RPCInterface, journal: SubmissionJournal);
    forWallet(value: string): WalletClient;
    inventory(options?: CallOptions): Promise<Readonly<Record<string, JSONValue>>>;
    create(value: string, options: CoreWalletMutationOptions & {
        readonly passphrase?: string;
    }): Promise<JSONValue>;
    load(value: string, options: CoreWalletMutationOptions): Promise<JSONValue>;
    unload(options: CoreWalletMutationOptions): Promise<JSONValue>;
    info(options?: CallOptions): Promise<WalletInfo>;
    readiness(options?: CallOptions & {
        readonly mercaweave?: boolean;
    }): Promise<WalletReadiness>;
    capabilities(options?: CallOptions): Promise<Readonly<Record<string, JSONValue>>>;
    balances(options?: CallOptions): Promise<WalletBalances>;
    receive(options: CoreWalletMutationOptions & {
        readonly label?: string;
        readonly mercaweave?: boolean;
        readonly account?: number;
        readonly purpose?: 'receive' | 'change' | 'mining';
    }): Promise<Address>;
    addressInfo(address: Address, options?: CallOptions): Promise<Readonly<Record<string, JSONValue>>>;
    history(options?: CallOptions & {
        readonly count?: number;
        readonly skip?: number;
    }): Promise<readonly WalletHistoryEntry[]>;
    lock(options: CoreWalletMutationOptions): Promise<JSONValue>;
    unlock(passphrase: string, options: CoreWalletMutationOptions & {
        readonly seconds: number;
    }): Promise<JSONValue>;
    backup(value: string, options: CoreWalletMutationOptions): Promise<JSONValue>;
    restore(value: string, file: string, options: CoreWalletMutationOptions & {
        readonly issuedRangesReconciled: true;
    }): Promise<JSONValue>;
    rescan(options: CoreWalletMutationOptions & {
        readonly start?: bigint;
        readonly stop?: bigint;
        readonly readinessTimeoutSeconds?: number;
    }): Promise<JSONValue>;
    scanProgress(options?: CallOptions): Promise<WalletInfo['scanning']>;
    abortRescan(options: CoreWalletMutationOptions): Promise<JSONValue>;
}
```

## WalletCoinSelector

Runtime export; source: `wallet-selection.ts`.

```ts
export declare class WalletCoinSelector {
    #private;
    readonly database: WalletDatabase;
    readonly provider: BlockchainProvider;
    readonly store: WalletStateStore;
    readonly policy: SelectionPolicy;
    constructor(database: WalletDatabase, provider: BlockchainProvider, options?: {
        readonly policy?: SelectionPolicy;
    });
    static estimate(baseSize: number, count: number, rate: FeeRate): readonly [number, Amount];
    plan(target: Amount, options: SelectionOptions): Promise<SelectionPlan>;
    reserve(operation: string, plan: SelectionPlan, options: CallOptions & {
        readonly wallet: EncryptedWallet;
        readonly intent: Readonly<Record<string, RPCInput>>;
        readonly authorize: true;
    }): Promise<InputReservation>;
    reservation(operation: string, claim: string): InputReservation;
    cancelUnsigned(reservation: InputReservation, options: {
        readonly authorize: true;
    }): void;
}
```

## WalletCustody

Type-only export; source: `exchange-wallets.ts`.

```ts
export type WalletCustody = 'online_signer' | 'watch_only' | 'separately_controlled_online';
```

## WalletDatabase

Runtime export; source: `wallet-database.ts`.

```ts
export declare class WalletDatabase {
    #private;
    readonly storagePolicy: WalletStoragePolicy;
    private constructor();
    static create(filename: string, identity: WalletIdentity, options?: WalletDatabaseOptions): Promise<WalletDatabase>;
    static open(filename: string, options?: WalletDatabaseOptions): Promise<WalletDatabase>;
    get identity(): WalletIdentity;
    openSession(expectedIdentity: WalletIdentity, network: NetworkParameters, options?: SessionOptions): Promise<WalletSession>;
    keyRecord(operation: string): WalletKeyRecord | null;
    reserveKey(operation: string, account: number, branch: 0 | 1): void;
    finishKey(operation: string, publicKey: Uint8Array, commitment: string, imported?: boolean): void;
    keyPage(options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly WalletKeyRecord[];
    vault(): WalletVault | null;
    initializeVault(recordId: string, wrappedKey: Uint8Array, masterCipher: Uint8Array): void;
    requireGeneration(generation: bigint): void;
    rewrapVault(generation: bigint, oldWrapped: Uint8Array, newWrapped: Uint8Array): void;
    reserveImport(operation: string, generation: bigint): void;
    finishEncryptedImport(operation: string, publicKey: Uint8Array, commitment: string, cipher: Uint8Array, generation: bigint): void;
    encryptedImport(keySequence: bigint): Uint8Array;
    registerAddress(operation: string, address: Address, options?: {
        readonly keySequence?: bigint | null;
        readonly origin?: 'WATCH_ONLY' | 'DERIVED' | 'IMPORTED';
        readonly generation?: bigint;
        readonly freshDerivation?: boolean;
    }): WalletAddressRecord;
    addressPage(options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly WalletAddressRecord[];
    addressLookup(script: Uint8Array): WalletAddressRecord | null;
    storageStatus(): WalletStorageStatus;
    close(): void;
}
```

## WalletDatabaseOptions

Type-only export; source: `wallet-database.ts`.

```ts
export interface WalletDatabaseOptions {
    readonly storagePolicy?: WalletStoragePolicy;
    readonly signal?: AbortSignal;
}
```

## WalletError

Runtime export; source: `errors.ts`.

```ts
export declare class WalletError extends MercaturaError {
    constructor(code: number, message?: string, options?: ErrorOptions);
}
```

## WalletFeePlanner

Runtime export; source: `wallet-fees.ts`.

```ts
export declare class WalletFeePlanner {
    readonly wallet: EncryptedWallet;
    constructor(wallet: EncryptedWallet);
    issueChange(operation: string, options: NativeOperationOptions & {
        readonly account?: number;
        readonly authorize: true;
    }): Promise<WalletAddress>;
    preview(selection: SelectionPlan, recipients: readonly TransactionOutput[], options: Omit<FundStandardOptions, 'changeAddress'> & {
        readonly change: WalletAddress;
    }): FundingPreview;
}
```

## WalletGroup

Runtime export; source: `wallet-groups.ts`.

```ts
export declare class WalletGroup {
    readonly walletId: string;
    readonly genesisHash: string;
    readonly record: StoredGroup;
    constructor(walletId: string, genesisHash: string, record: StoredGroup);
    get recordId(): string;
}
```

## WalletHealth

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class WalletHealth {
    readonly alias: string;
    readonly monitoringReady: boolean;
    readonly coreSignerReady: boolean;
    readonly withdrawalReady: boolean;
    readonly backupStatus: string;
    readonly coldIsolationProven: boolean;
    readonly balances: ExchangeBalances;
    readonly capabilities: Readonly<Record<string, JSONValue>>;
    readonly utxoViewComplete: boolean;
    readonly reasons: readonly string[];
    constructor(alias: string, monitoringReady: boolean, coreSignerReady: boolean, withdrawalReady: boolean, backupStatus: string, coldIsolationProven: boolean, reasons: readonly string[], balances: ExchangeBalances, capabilities: Readonly<Record<string, JSONValue>>, utxoViewComplete?: boolean);
}
```

## WalletHistoryEntry

Runtime export; source: `wallet-core.ts`.

```ts
export declare class WalletHistoryEntry {
    readonly txid: string;
    readonly amount: SignedAmount;
    readonly confirmations: bigint;
    readonly category: string;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    constructor(txid: string, amount: SignedAmount, confirmations: bigint, category: string, additionalFields: Readonly<Record<string, JSONValue>>);
}
```

## WalletHistoryPager

Runtime export; source: `exchange-history.ts`.

```ts
export declare class WalletHistoryPager {
    #private;
    readonly monitor: DepositMonitor;
    readonly store: DepositMonitor['store'];
    readonly instance: string;
    readonly alias: string;
    constructor(monitor: DepositMonitor);
    advance(tip: string, height: bigint, client: WalletClient, options?: CallOptions): Promise<boolean>;
}
```

## WalletHistoryState

Type-only export; source: `exchange-history-state.ts`.

```ts
export interface WalletHistoryState {
    phase: 'BOOTSTRAP' | 'HEAD' | 'HELD';
    offset: bigint;
    last_count: bigint;
    watch_after: string;
    audit_after: string;
    reorg_ancestor: bigint | null;
    reorg_after: [bigint, string];
    event_work: {
        sequence: string;
        block: string;
        position: bigint;
    } | null;
    tip: string | null;
    height: bigint;
}
```

## WalletIdentity

Runtime export; source: `wallet-identity.ts`.

```ts
export declare class WalletIdentity {
    readonly walletId: string;
    readonly kind: WalletKind;
    readonly network: NetworkParameters;
    readonly rootCommitment: string | null;
    constructor(walletId: string, kind: WalletKind, network: NetworkParameters, rootCommitment?: string | null);
    toRecord(): Readonly<Record<string, RPCInput>>;
    encode(): string;
    equals(other: unknown): boolean;
    static decode(text: string): WalletIdentity;
}
```

## WalletInfo

Runtime export; source: `rpc-models.ts`.

```ts
export declare class WalletInfo {
    readonly walletName: string;
    readonly walletVersion: bigint;
    readonly scanning: JSONValue | typeof MISSING;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): WalletInfo;
}
```

## WalletKey

Runtime export; source: `native.ts`.

```ts
export declare class WalletKey extends Handle {
    private constructor();
    memoryLocked(options?: NativeOperationOptions): Promise<boolean>;
    wrap(password: Uint8Array, context: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    sealSeed(seed: MasterSeed, context: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    openSeed(context: Uint8Array, envelope: Uint8Array, options?: NativeLockOptions): Promise<MasterSeed>;
    sealChunk(plaintext: Uint8Array, context: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
    openChunk(envelope: Uint8Array, context: Uint8Array, options?: NativeOperationOptions): Promise<Uint8Array>;
}
```

## WalletKeyRecord

Type-only export; source: `wallet-database.ts`.

```ts
export interface WalletKeyRecord {
    readonly sequence: bigint;
    readonly recordId: string;
    readonly operationId: string;
    readonly origin: 'DERIVED' | 'IMPORTED';
    readonly account: number | null;
    readonly branch: number | null;
    readonly index: number | null;
    readonly state: 'PENDING' | 'READY';
    readonly publicKey: Uint8Array | null;
    readonly commitment: string | null;
}
```

## WalletKind

Runtime export; source: `wallet-identity.ts`.

```ts
export declare enum WalletKind {
    PRIVATE = "PRIVATE",
    WATCH_ONLY = "WATCH_ONLY",
    OFFLINE_SIGNER = "OFFLINE_SIGNER",
    RPC_BACKED = "RPC_BACKED"
}
```

## WalletPSBT

Runtime export; source: `wallet-psbt.ts`.

```ts
export declare class WalletPSBT {
    #private;
    readonly database: WalletDatabase;
    readonly store: WalletStateStore;
    constructor(database: WalletDatabase, options?: {
        readonly wallet?: EncryptedWallet;
    });
    approve(operation: string, psbt: StandardPSBT, recipients: readonly TransactionOutput[], options: NativeOperationOptions & {
        readonly changeIndexes?: readonly number[];
        readonly limits: FeeLimits;
        readonly authorize: true;
    }): Promise<PSBTApproval>;
    export(ticket: PSBTApproval, options: {
        readonly authorize: true;
    }): StandardPSBT;
    sign(ticket: PSBTApproval, options: NativeOperationOptions & {
        readonly authorize: true;
        readonly allowPartial?: boolean;
    }): Promise<StandardPSBT>;
    accept(ticket: PSBTApproval, result: StandardPSBT, options: NativeOperationOptions & {
        readonly native: NativeLibrary;
        readonly authorize: true;
    }): Promise<Uint8Array>;
    result(ticket: PSBTApproval): StandardPSBT;
    cancelUnsigned(ticket: PSBTApproval, options: {
        readonly authorize: true;
    }): void;
}
```

## WalletReadiness

Runtime export; source: `wallet-readiness.ts`.

```ts
export declare class WalletReadiness {
    readonly ready: boolean;
    readonly reasons: readonly string[];
    readonly observedTip: string | null;
    private constructor();
    static evaluate(chain: unknown, wallet: unknown, options?: {
        readonly mercaweave?: boolean;
    }): WalletReadiness;
}
```

## WalletRecovery

Runtime export; source: `wallet-recovery.ts`.

```ts
export declare class WalletRecovery {
    #private;
    readonly database: WalletDatabase;
    readonly provider: BlockchainProvider | null;
    readonly store: WalletStateStore;
    readonly monitor: WalletSynchronizer | null;
    constructor(database: WalletDatabase, provider?: BlockchainProvider | null, options?: WalletRecoveryOptions);
    attestIssuance(ranges: readonly (readonly [number, number, number])[], options: {
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): void;
    attestFinancialReconciliation(options: {
        readonly evidenceSha256: string;
        readonly noMissingOperationEvidence: true;
        readonly authorize: true;
    }): void;
    authorizeOfflineCustody(options: {
        readonly evidenceSha256: string;
        readonly authorize: true;
    }): RecoveryProgress;
    step(options?: CallOptions): Promise<RecoveryProgress>;
}
```

## WalletRecoveryOptions

Type-only export; source: `wallet-recovery.ts`.

```ts
export interface WalletRecoveryOptions {
    readonly wallet?: EncryptedWallet;
    readonly journal?: SubmissionJournal;
    readonly syncPolicy?: SyncPolicy;
}
```

## WalletRegistry

Runtime export; source: `exchange-wallets.ts`.

```ts
export declare class WalletRegistry {
    readonly exchange: Exchange;
    readonly journal: SubmissionJournal;
    readonly store: Exchange['store'];
    constructor(exchange: Exchange, journal: SubmissionJournal, options?: {
        readonly unlockPolicy?: UnlockPolicy;
    });
    create(name: string, options: CoreWalletMutationOptions & {
        readonly passphrase?: string;
    }): Promise<JSONValue>;
    load(name: string, options: CoreWalletMutationOptions): Promise<JSONValue>;
    register(alias: string, name: string, anchor: Address, options: CallOptions & {
        readonly roles: readonly WalletRole[];
        readonly custody?: WalletCustody;
        readonly authorize: true;
    }): Promise<void>;
    select(role: WalletRole, alias: string, options?: CallOptions): Promise<WalletBinding>;
    walletsForRole(role: WalletRole): readonly WalletBinding[];
    unlock(alias: string, passphrase: string, options: CoreWalletMutationOptions & {
        readonly seconds: number;
    }): Promise<JSONValue>;
    lock(alias: string, options: CoreWalletMutationOptions): Promise<JSONValue>;
    backup(alias: string, nodePath: string, options: CoreWalletMutationOptions & {
        readonly verifier?: BackupVerifier;
    }): Promise<BackupEvidence>;
    health(alias: string, options?: CallOptions & {
        readonly mercaweave?: boolean;
        readonly maximumOutputs?: number;
        readonly backupVerifier?: BackupVerifier;
    }): Promise<WalletHealth>;
}
```

## WalletRole

Type-only export; source: `exchange-wallets.ts`.

```ts
export type WalletRole = 'deposit' | 'hot' | 'cold' | 'monitoring';
```

## WalletSession

Runtime export; source: `wallet-custody.ts`.

```ts
export declare class WalletSession {
    readonly identity: WalletIdentity;
    private constructor();
    static open(identity: WalletIdentity, options?: SessionOptions): Promise<WalletSession>;
    static create(kind: WalletKind, network: NetworkParameters, options?: SessionCreateOptions): Promise<WalletSession>;
    get readiness(): SessionReadiness;
    requireContext(identity: WalletIdentity, network: NetworkParameters): void;
    close(): void;
    toJSON(): never;
    toString(): string;
    [INSPECT](): string;
}
```

## WalletSigningStore

Runtime export; source: `wallet-signing-store.ts`.

```ts
export declare class WalletSigningStore {
    readonly database: WalletDatabase;
    constructor(database: WalletDatabase);
    retainRequest(operation: string, raw: Uint8Array, request: Readonly<Record<string, RPCInput>>, generation: bigint): void;
    completeReservation(operation: string, claim: string, generation: bigint): void;
    construction(operation: string, claim: string | null): ApprovedConstruction;
    beginSigning(construction: ApprovedConstruction, generation: bigint): string;
}
```

## WalletStateStore

Runtime export; source: `wallet-state.ts`.

```ts
export declare class WalletStateStore {
    readonly database: WalletDatabase;
    constructor(database: WalletDatabase);
    observeOutput(observation: OutputObservation, options?: {
        readonly expectedVersion?: bigint;
    }): StoredOutput;
    output(outpoint: OutPoint): StoredOutput | null;
    outputPage(options?: PageOptions & {
        readonly state?: OutputState;
    }): readonly StoredOutput[];
    recordOperation(operation: string, kind: 'PAYMENT' | 'PSBT', approval: Readonly<Record<string, RPCInput>>): StoredOperation;
    operation(operation: string): StoredOperation | null;
    operationPage(options?: PageOptions): readonly StoredOperation[];
    signedEvidence(operation: string): {
        readonly txid: string;
        readonly raw: Uint8Array;
        readonly sha256: string;
    } | null;
    observeTransaction(txid: string, state: 'UNCONFIRMED' | 'CONFIRMED' | 'CONFLICTED' | 'UNKNOWN', options?: TransactionObservationOptions): readonly [bigint, bigint];
    historyPage(options?: PageOptions): readonly Readonly<Record<string, JSONValue>>[];
    saveCheckpoint(name: string, cursor: Readonly<Record<string, RPCInput>>, options?: {
        readonly expectedRevision?: bigint;
        readonly complete?: boolean;
    }): bigint;
    checkpoint(name: string): {
        readonly cursor: Readonly<Record<string, JSONValue>>;
        readonly complete: boolean;
        readonly revision: bigint;
    } | null;
    auditPage(options?: PageOptions): readonly Readonly<Record<string, JSONValue>>[];
}
```

## WalletStoragePolicy

Runtime export; source: `storage-policy.ts`.

```ts
export declare class WalletStoragePolicy {
    readonly cacheKiB: number;
    readonly pageSize: number;
    readonly maximumPageSize: number;
    readonly mutationBatch: number;
    readonly maximumTransactionBytes: number;
    readonly maximumDatabaseBytes: bigint | null;
    readonly minimumFreeBytes: bigint;
    readonly busyTimeoutMs: number;
    readonly warningUsedPercent: number;
    readonly criticalUsedPercent: number;
    readonly migrationTimeoutSeconds: number;
    constructor(options?: WalletStoragePolicyOptions);
}
```

## WalletStoragePolicyOptions

Type-only export; source: `storage-policy.ts`.

```ts
export interface WalletStoragePolicyOptions {
    readonly cacheKiB?: number;
    readonly pageSize?: number;
    readonly maximumPageSize?: number;
    readonly mutationBatch?: number;
    readonly maximumTransactionBytes?: number;
    readonly maximumDatabaseBytes?: bigint | null;
    readonly minimumFreeBytes?: bigint;
    readonly busyTimeoutMs?: number;
    readonly warningUsedPercent?: number;
    readonly criticalUsedPercent?: number;
    readonly migrationTimeoutSeconds?: number;
}
```

## WalletStorageStatus

Type-only export; source: `storage-policy.ts`.

```ts
export interface WalletStorageStatus extends StorageStatus {
    readonly cache_kib: number;
    readonly page_size: number;
    readonly maximum_page_size: number;
}
```

## WalletSubmitter

Runtime export; source: `wallet-submission.ts`.

```ts
export declare class WalletSubmitter {
    #private;
    readonly database: WalletDatabase;
    readonly provider: CoreBlockchainProvider;
    readonly journal: SubmissionJournal;
    readonly store: WalletStateStore;
    constructor(database: WalletDatabase, provider: CoreBlockchainProvider, journal: SubmissionJournal);
    broadcast(operation: string, options: CallOptions & {
        readonly claim: string;
        readonly authorize: true;
    }): Promise<SubmissionStatus>;
    reconcile(operation: string, options: CallOptions & {
        readonly claim: string;
    }): Promise<SubmissionStatus>;
}
```

## WalletSynchronizer

Runtime export; source: `wallet-sync.ts`.

```ts
export declare class WalletSynchronizer {
    #private;
    readonly database: WalletDatabase;
    readonly provider: BlockchainProvider;
    readonly store: WalletStateStore;
    readonly policy: SyncPolicy;
    constructor(database: WalletDatabase, provider: BlockchainProvider, options?: {
        readonly policy?: SyncPolicy;
    });
    balances(options?: CallOptions): Promise<BalanceSnapshot>;
    step(options?: CallOptions): Promise<SyncProgress>;
}
```

## WalletTransaction

Runtime export; source: `rpc-models.ts`.

```ts
export declare class WalletTransaction {
    readonly txid: string;
    readonly amount: SignedAmount;
    readonly fee: SignedAmount | null;
    readonly confirmations: bigint;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    private constructor();
    static fromRpc(v: unknown): WalletTransaction;
}
```

## WalletUTXO

Runtime export; source: `utxo.ts`.

```ts
export declare class WalletUTXO {
    readonly outpoint: OutPoint;
    readonly amount: Amount;
    readonly confirmations: bigint;
    readonly scriptPubKey: ScriptPubKey;
    readonly spendable: boolean;
    readonly solvable: boolean;
    readonly safe: boolean;
    readonly observation: UTXOObservation;
    readonly locked: boolean;
    readonly walletEligible: boolean;
    readonly additionalFields: Readonly<Record<string, JSONValue>>;
    constructor(outpoint: OutPoint, amount: Amount, confirmations: bigint, scriptPubKey: ScriptPubKey, spendable: boolean, solvable: boolean, safe: boolean, observation: UTXOObservation, locked: boolean, walletEligible: boolean, additionalFields: Readonly<Record<string, JSONValue>>);
    get eligible(): boolean;
}
```

## WalletUTXOCandidates

Runtime export; source: `utxo.ts`.

```ts
export declare class WalletUTXOCandidates {
    readonly outputs: readonly WalletUTXO[];
    readonly complete: boolean;
    readonly maximumOutputs: number;
    constructor(outputs: readonly WalletUTXO[], complete: boolean, maximumOutputs: number);
}
```

## WalletVault

Type-only export; source: `wallet-database.ts`.

```ts
export interface WalletVault {
    readonly recordId: string;
    readonly generation: bigint;
    readonly wrappedKey: Uint8Array;
    readonly masterCipher: Uint8Array;
}
```

## WatchOnlyMerchantIssuer

Runtime export; source: `merchant-addresses.ts`.

```ts
export declare class WatchOnlyMerchantIssuer {
    #private;
    readonly publicIssuer: IndependentMerchantIssuer;
    readonly database: WalletDatabase;
    readonly binding: MerchantWalletBinding;
    readonly context: Readonly<Record<string, RPCInput>>;
    constructor(owner: IndependentMerchantIssuer | RPCMerchantIssuer, publicManager: AddressManager | GroupAddressManager, options?: {
        readonly group?: WalletGroup;
    });
    checkBinding(options?: CallOptions): Promise<void>;
    issue(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
    recover(operation: string, scheme: MerchantAddressScheme, options: MerchantIssuanceOptions): Promise<MerchantIssuanceResult>;
}
```

## WEBHOOK_AUTH_HEADERS

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare const WEBHOOK_AUTH_HEADERS: readonly ["x-mercatura-version", "x-mercatura-timestamp", "x-mercatura-event-id", "x-mercatura-signature"];
```

## WEBHOOK_MAX_BODY_BYTES

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare const WEBHOOK_MAX_BODY_BYTES = 262144;
```

## WEBHOOK_TIMESTAMP_TOLERANCE

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare const WEBHOOK_TIMESTAMP_TOLERANCE = 300n;
```

## WebhookDeliveryOutcome

Runtime export; source: `merchant-webhooks.ts`.

```ts
export declare class WebhookDeliveryOutcome {
    readonly eventId: string;
    readonly state: DeliveryState | 'DEFERRED';
    readonly attempts: number;
    readonly nextAt: bigint | null;
    readonly httpStatus: number | null;
    readonly financialAuthorization = false;
    constructor(eventId: string, state: DeliveryState | 'DEFERRED', attempts: number, nextAt: bigint | null, httpStatus?: number | null);
}
```

## WebhookDispatcher

Runtime export; source: `merchant-webhooks.ts`.

```ts
export declare class WebhookDispatcher {
    #private;
    readonly stream: MerchantEventStream;
    readonly subscription: string;
    readonly secrets: NotificationSecrets;
    readonly store: MerchantEventStream['store'];
    readonly instance: string;
    readonly merchant: string;
    readonly endpoint: WebhookEndpoint;
    readonly policy: WebhookRetryPolicy;
    readonly secretRef: string;
    readonly consumer: string;
    readonly transport: PinnedWebhookHTTPS;
    static register(stream: MerchantEventStream, subscription: string, endpoint: WebhookEndpoint, secretRef: string, options: {
        readonly policy?: WebhookRetryPolicy;
        readonly authorize: true;
    }): void;
    constructor(stream: MerchantEventStream, subscription: string, secrets: NotificationSecrets, options?: WebhookDispatcherOptions);
    close(): void;
    step(options?: CallOptions & {
        readonly maximumEvents?: number;
    }): Promise<readonly WebhookDeliveryOutcome[]>;
    acknowledgeFailure(options: {
        readonly authorize: true;
    }): void;
}
```

## WebhookDispatcherOptions

Type-only export; source: `merchant-webhooks.ts`.

```ts
export interface WebhookDispatcherOptions {
    readonly transport?: PinnedWebhookHTTPS;
    readonly clock?: () => bigint;
}
```

## WebhookEndpoint

Runtime export; source: `merchant-webhook-transport.ts`.

```ts
export declare class WebhookEndpoint {
    readonly url: string;
    readonly pinnedIPs: readonly string[];
    readonly permittedPrivateIPs: readonly string[];
    readonly host: string;
    readonly port: number;
    readonly path: string;
    constructor(url: string, options?: {
        readonly pinnedIPs?: readonly string[];
        readonly permittedPrivateIPs?: readonly string[];
    });
    toRecord(): Readonly<{
        url: string;
        pinned_ips: readonly string[];
        permitted_private_ips: readonly string[];
    }>;
}
```

## webhookFrame

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare function webhookFrame(deliveryTimestamp: bigint, eventId: string, body: Uint8Array): Uint8Array;
```

## WebhookHeaderCollection

Type-only export; source: `merchant-webhook-auth.ts`.

```ts
export type WebhookHeaderCollection = Readonly<Record<string, string>> | ReadonlyMap<string, string> | readonly (readonly [string, string])[];
```

## webhookHeaders

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare function webhookHeaders(secret: WebhookSecret, deliveryTimestamp: bigint, eventId: string, body: Uint8Array): Readonly<Record<string, string>>;
```

## WebhookHTTPResult

Runtime export; source: `merchant-webhook-transport.ts`.

```ts
export declare class WebhookHTTPResult {
    readonly status: number;
    readonly responseBytes: number;
    readonly tlsVersion: string;
    constructor(status: number, responseBytes: number, tlsVersion: string);
}
```

## WebhookInbox

Runtime export; source: `merchant-webhooks.ts`.

```ts
export declare class WebhookInbox extends InvoiceReader {
    readonly sender: string;
    readonly secretRef: string;
    readonly secrets: NotificationSecrets;
    constructor(merchants: MerchantStore, merchant: string, sender: string, secretRef: string, secrets: NotificationSecrets, options?: {
        readonly authorize?: true;
    });
    accept(headers: WebhookHeaderCollection, body: Uint8Array, options?: {
        readonly now?: bigint;
    }): InboxNotification;
    pending(options?: {
        readonly after?: bigint;
        readonly limit?: number;
    }): readonly InboxNotification[];
    acknowledge(sequence: bigint): void;
}
```

## webhookMAC

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare function webhookMAC(secret: WebhookSecret, deliveryTimestamp: bigint, eventId: string, body: Uint8Array): string;
```

## WebhookRetryPolicy

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare class WebhookRetryPolicy {
    readonly maximumAttempts: number;
    readonly delaysSeconds: readonly number[];
    readonly timeoutSeconds: number;
    readonly maximumBodyBytes: number;
    readonly maximumResponseBytes: number;
    constructor(options?: {
        readonly maximumAttempts?: number;
        readonly delaysSeconds?: readonly number[];
        readonly timeoutSeconds?: number;
        readonly maximumBodyBytes?: number;
        readonly maximumResponseBytes?: number;
    });
    toRecord(): Readonly<{
        maximum_attempts: number;
        delays_seconds: readonly number[];
        timeout_seconds: number;
        maximum_body_bytes: number;
        maximum_response_bytes: number;
    }>;
}
```

## WebhookSecret

Runtime export; source: `merchant-webhook-auth.ts`.

```ts
export declare class WebhookSecret {
    constructor(key: Uint8Array);
    close(): void;
    toJSON(): never;
}
```

## WireLimits

Type-only export; source: `transactions-wire.ts`.

```ts
export interface WireLimits {
    readonly maximumBytes?: number;
    readonly maximumInputs?: number;
    readonly maximumOutputs?: number;
}
```

## WireReader

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class WireReader {
    #private;
    constructor(data: Uint8Array, maximum?: number);
    get position(): number;
    get remaining(): number;
    get data(): Uint8Array;
    take(count: number): Uint8Array;
    integer(size: number): bigint;
    compact(maximum: bigint): bigint;
    blob(maximum: number): Uint8Array;
}
```

## WithdrawalAuthorization

Type-only export; source: `exchange-withdrawals.ts`.

```ts
export interface WithdrawalAuthorization extends CallOptions {
    readonly walletAlias: string;
    readonly destination: Address;
    readonly amount: Amount;
    readonly feeLimits: FeeLimits;
    readonly customerCharge?: Amount;
    readonly feePolicy?: FeePolicy;
    readonly approvalEvidence?: RPCInput;
    readonly authorize: true;
}
```

## WithdrawalInput

Type-only export; source: `exchange-store-withdrawals.ts`.

```ts
export interface WithdrawalInput {
    readonly txid: string;
    readonly vout: bigint;
    readonly units: bigint;
    readonly script: string;
}
```

## WithdrawalLimits

Runtime export; source: `exchange-withdrawals.ts`.

```ts
export declare class WithdrawalLimits {
    readonly maximumTransaction: Amount;
    readonly maximumPending: Amount;
    constructor(options?: {
        readonly maximumTransaction?: Amount;
        readonly maximumPending?: Amount;
    });
}
```

## WithdrawalMapping

Type-only export; source: `exchange-store-withdrawals.ts`.

```ts
export interface WithdrawalMapping extends Readonly<Record<string, RPCInput>> {
    readonly operation_id: string;
    readonly vout: bigint;
    readonly units: bigint;
    readonly script: string;
}
```

## WithdrawalObservation

Runtime export; source: `exchange-withdrawals.ts`.

```ts
export declare class WithdrawalObservation {
    readonly operationId: string;
    readonly state: string;
    readonly txid: string | null;
    readonly fee: Amount | null;
    readonly outputMapping: readonly WithdrawalMapping[] | null;
    constructor(operationId: string, state: string, txid: string | null, fee: Amount | null, mapping: readonly WithdrawalMapping[] | null);
}
```

## WithdrawalRecord

Type-only export; source: `exchange-store-withdrawals.ts`.

```ts
export interface WithdrawalRecord {
    readonly operation_id: string;
    readonly approved: Readonly<Record<string, JSONValue>>;
    readonly state: string;
    readonly owner: string | null;
    readonly inputs: readonly WithdrawalInput[] | null;
    readonly reserved_units: bigint;
    readonly raw: string | null;
    readonly fee: bigint | null;
    readonly change_position: bigint | null;
    readonly mapping: readonly WithdrawalMapping[] | null;
    readonly txid: string | null;
    readonly wtxid: string | null;
    readonly submission: string | null;
}
```

## WithdrawalService

Runtime export; source: `exchange-withdrawals.ts`.

```ts
export declare class WithdrawalService {
    #private;
    readonly registry: WalletRegistry;
    readonly exchange: WalletRegistry['exchange'];
    readonly store: WalletRegistry['store'];
    readonly instance: string;
    readonly accounting: AccountingService;
    readonly limits: WithdrawalLimits;
    readonly approval: ExternalApprovalPolicy;
    constructor(registry: WalletRegistry, options: {
        readonly accounting: AccountingService;
        readonly limits?: WithdrawalLimits;
        readonly approvalPolicy?: ExternalApprovalPolicy;
    });
    protected get walletRole(): WalletRole;
    protected get operationPurpose(): string | null;
    protected get approvalId(): string;
    protected applyApproval(approved: Record<string, RPCInput>, evidence: RPCInput, options: CallOptions): Promise<void>;
    protected journalId(operation: string, stage: string): string;
    protected view(row: WithdrawalRecord): WithdrawalObservation;
    protected fees(row: WithdrawalRecord): FeeLimits;
    protected row(claim: OperationClaim, states: readonly string[]): WithdrawalRecord;
    protected requests(row: Readonly<{
        operation_id: string | null;
        approved: Readonly<Record<string, JSONValue>>;
    }>): readonly Request[];
    protected checkFeeShares(row: WithdrawalRecord, fee: Amount): void;
    protected spendingReady(alias: string, mercaweave: boolean, options: CallOptions): Promise<boolean>;
    protected wallet(row: Readonly<{
        operation_id: string | null;
        approved: WithdrawalRecord['approved'];
        inputs: WithdrawalRecord['inputs'];
    }>, options?: CallOptions & {
        readonly spending?: boolean;
    }): Promise<TransactionClient>;
    authorize(operationId: string, options: WithdrawalAuthorization): Promise<WithdrawalObservation>;
    claim(operationId: string, options?: CallOptions): Promise<OperationClaim>;
    reserve(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    protected verify(row: WithdrawalRecord, transaction: Transaction, changePosition: bigint): readonly WithdrawalMapping[];
    protected transactionFee(tx: TransactionClient, transaction: Transaction, limits: FeeLimits, options?: CallOptions): Promise<Amount>;
    construct(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    fund(claim: OperationClaim, options: CallOptions & {
        readonly rate: FeeRate;
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    sign(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    validate(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    broadcast(claim: OperationClaim, options: CallOptions & {
        readonly authorize: true;
    }): Promise<WithdrawalObservation>;
    reconcile(claim: OperationClaim, options?: CallOptions): Promise<WithdrawalObservation>;
    recoverSubmission(operationId: string, options: CallOptions & {
        readonly authorize: true;
    }): Promise<OperationClaim>;
    cancel(claim: OperationClaim, options: {
        readonly authorize: true;
    }): WithdrawalObservation;
}
```

## WithdrawalUpdates

Type-only export; source: `exchange-store-withdrawals.ts`.

```ts
export interface WithdrawalUpdates {
    readonly raw?: string;
    readonly fee?: bigint;
    readonly change_position?: bigint;
    readonly mapping?: readonly WithdrawalMapping[];
    readonly txid?: string;
    readonly wtxid?: string;
    readonly submission?: string;
}
```

## WitnessTransactionId

Type-only export; source: `contracts.ts`.

```ts
export type WitnessTransactionId = Hash256Text & {
    readonly __witnessTransactionId: unique symbol;
};
```

## WitnessTransactionID

Runtime export; source: `transactions-wire.ts`.

```ts
export declare class WitnessTransactionID {
    readonly value: string;
    constructor(value: string);
    equals(other: unknown): boolean;
}
```

