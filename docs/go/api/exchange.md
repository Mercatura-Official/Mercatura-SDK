# Package exchange

Import `git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange`.

[Capability guide](../EXCHANGE.md) · [Ownership, cancellation and recovery](../LIFECYCLE_AND_RECOVERY.md) · [API index](../API_REFERENCE.md)

Signatures preserve exact typed fields and interfaces. Pointer receivers retain
the resource ownership documented in the capability/lifecycle guide. A constructor
error leaves no usable result; follow its guide for exclusive file creation,
transferred database ownership and explicit authorization. Imported packages perform
no financial action. This reference does not claim every zero struct is ready.

<a id="reconciliationreport"></a>

## ReconciliationReport

ReconciliationReport is an immutable exact report, not a trading ledger. Large
historical aggregates are decimal strings outside signed64, never binary floats.

```go
type ReconciliationReport struct{ record string }
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="reconciliationreport-record"></a>

## ReconciliationReport.Record

```go
func (r ReconciliationReport) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="reconciliationreport-ready"></a>

## ReconciliationReport.Ready

```go
func (r ReconciliationReport) Ready() bool
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="reconciliationreport-json"></a>

## ReconciliationReport.JSON

```go
func (r ReconciliationReport) JSON() []byte
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="reconciliationreport-string"></a>

## ReconciliationReport.String

```go
func (r ReconciliationReport) String() string
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="reconciliationreport-gostring"></a>

## ReconciliationReport.GoString

```go
func (r ReconciliationReport) GoString() string
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice"></a>

## AccountingService

AccountingService borrows the settlement/monitoring graph. It never invokes an
external ledger or retries its effects. Zero is invalid and owns no resources.

```go
type AccountingService struct {
	engine          *SettlementEngine
	monitor         *DepositMonitor
	registry        *WalletRegistry
	store           *Store
	instance, alias string
}
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="newaccountingservice"></a>

## NewAccountingService

```go
func NewAccountingService(engine *SettlementEngine) (*AccountingService, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="accountingservice-reconcile"></a>

## *AccountingService.Reconcile

```go
func (a *AccountingService) Reconcile(ctx context.Context, maximumRows int) (out ReconciliationReport, err error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice-requireready"></a>

## *AccountingService.RequireReady

```go
func (a *AccountingService) RequireReady(ctx context.Context) (ReconciliationReport, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice-requestcredit"></a>

## *AccountingService.RequestCredit

```go
func (a *AccountingService) RequestCredit(ctx context.Context, txid string, vout uint32, operation string, authorize bool) (FinancialRecord, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice-recordcreditreceipt"></a>

## *AccountingService.RecordCreditReceipt

```go
func (a *AccountingService) RecordCreditReceipt(ctx context.Context, operation string, receipt LedgerReceipt, authorize bool) (FinancialRecord, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice-recordcreditreversalreceipt"></a>

## *AccountingService.RecordCreditReversalReceipt

```go
func (a *AccountingService) RecordCreditReversalReceipt(ctx context.Context, operation string, receipt LedgerReceipt, authorize bool) (FinancialRecord, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="accountingservice-registerwithdrawal"></a>

## *AccountingService.RegisterWithdrawal

```go
func (a *AccountingService) RegisterWithdrawal(ctx context.Context, operation, alias string, destination addresses.Address, amount, maximumFee, customerCharge amounts.Amount, authorize bool) (FinancialRecord, error)
```

[Source](../../../sdk/go/exchange/accounting.go)

<a id="idempotentledgerconsumer"></a>

## IdempotentLedgerConsumer

IdempotentLedgerConsumer is an application-owned integration contract. Persist
event/operation identity before external effects and reconcile after crashes.
The SDK never invokes this financial interface or promises distributed exactly
once effects between an exchange database and an independent trading ledger.

```go
type IdempotentLedgerConsumer interface {
	Accept(context.Context, AccountingEvent) error
}
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="chargesummary"></a>

## ChargeSummary

```go
type ChargeSummary struct{ record string }
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="chargesummary-record"></a>

## ChargeSummary.Record

```go
func (c ChargeSummary) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="chargesummary-string"></a>

## ChargeSummary.String

```go
func (c ChargeSummary) String() string
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="chargesummary-gostring"></a>

## ChargeSummary.GoString

```go
func (c ChargeSummary) GoString() string
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="accountingservice-fees"></a>

## *AccountingService.Fees

```go
func (a *AccountingService) Fees(ctx context.Context, operation string) (ChargeSummary, error)
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="accountingservice-subscribe"></a>

## *AccountingService.Subscribe

```go
func (a *AccountingService) Subscribe(ctx context.Context, consumer string) error
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="accountingservice-events"></a>

## *AccountingService.Events

```go
func (a *AccountingService) Events(ctx context.Context, consumer string, limit int) ([]AccountingEvent, error)
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="accountingservice-acknowledge"></a>

## *AccountingService.Acknowledge

```go
func (a *AccountingService) Acknowledge(ctx context.Context, consumer, event string) error
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="accountingservice-acknowledgebatch"></a>

## *AccountingService.AcknowledgeBatch

```go
func (a *AccountingService) AcknowledgeBatch(ctx context.Context, consumer string, events []string) error
```

[Source](../../../sdk/go/exchange/accounting_delivery.go)

<a id="addressallocator"></a>

## AddressAllocator

AddressAllocator persists permanent assignment before returning a customer
address, and verifies a fresh owned backup after issuance. Replays of uncertain
issuance never request a second address. Zero is invalid and owns no resources.

```go
type AddressAllocator struct{ registry *WalletRegistry }
```

[Source](../../../sdk/go/exchange/addresses.go)

<a id="newaddressallocator"></a>

## NewAddressAllocator

```go
func NewAddressAllocator(registry *WalletRegistry) (*AddressAllocator, error)
```

[Source](../../../sdk/go/exchange/addresses.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="allocateoptions"></a>

## AllocateOptions

```go
type AllocateOptions struct {
	Request    AllocationRequest
	BackupPath string
	Authorize  bool
}
```

[Source](../../../sdk/go/exchange/addresses.go)

<a id="addressallocator-allocate"></a>

## *AddressAllocator.Allocate

```go
func (a *AddressAllocator) Allocate(ctx context.Context, options AllocateOptions) (Allocation, error)
```

[Source](../../../sdk/go/exchange/addresses.go)

<a id="addressallocator-reconcile"></a>

## *AddressAllocator.Reconcile

Reconcile observes the original durable label and original journal scope; it
never issues another address. Unknown is returned when Core has no label proof.

```go
// Reconcile observes the original durable label and original journal scope; it
// never issues another address. Unknown is returned when Core has no label proof.
func (a *AddressAllocator) Reconcile(ctx context.Context, operation, backupPath string, authorize bool) (result Allocation, known bool, err error)
```

[Source](../../../sdk/go/exchange/addresses.go)

<a id="addressallocator-preallocate"></a>

## *AddressAllocator.Preallocate

```go
func (a *AddressAllocator) Preallocate(ctx context.Context, alias string, policy AddressPolicy, operation, backupDirectory string, count int, authorize bool) ([]string, error)
```

[Source](../../../sdk/go/exchange/addresses.go)

<a id="backupevidence"></a>

## BackupEvidence

```go
type BackupEvidence struct {
	Status, Digest string
	BytesVerified  int64
}
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="backupevidence-string"></a>

## BackupEvidence.String

```go
func (b BackupEvidence) String() string
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="backupevidence-gostring"></a>

## BackupEvidence.GoString

```go
func (b BackupEvidence) GoString() string
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="backupverifier"></a>

## BackupVerifier

BackupVerifier checks an explicitly requested Core backup. Implementations
must verify the original bytes, not merely accept a successful backup RPC.

```go
type BackupVerifier interface {
	Preflight(context.Context, string) error
	Verify(context.Context, string) (BackupEvidence, error)
}
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="localbackupverifier"></a>

## LocalBackupVerifier

LocalBackupVerifier supports the qualified Linux POSIX development platform.
Zero is invalid; constructor requires an explicit assertion that Core's backup
path is on this local owned filesystem. No remote path is silently mapped.

```go
type LocalBackupVerifier struct{ maximum int64 }
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="newlocalbackupverifier"></a>

## NewLocalBackupVerifier

```go
func NewLocalBackupVerifier(assertLocalCore bool, maximumBytes int64) (*LocalBackupVerifier, error)
```

[Source](../../../sdk/go/exchange/backup.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="localbackupverifier-preflight"></a>

## *LocalBackupVerifier.Preflight

```go
func (v *LocalBackupVerifier) Preflight(ctx context.Context, path string) error
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="localbackupverifier-verify"></a>

## *LocalBackupVerifier.Verify

```go
func (v *LocalBackupVerifier) Verify(ctx context.Context, path string) (out BackupEvidence, err error)
```

[Source](../../../sdk/go/exchange/backup.go)

<a id="batchpolicyoptions"></a>

## BatchPolicyOptions

```go
type BatchPolicyOptions struct {
	MaximumSize                                                    int
	IntervalSeconds                                                *int64
	MaximumSerializedBytes, MaximumVerificationCost, MaximumWeight int64
}
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchpolicy"></a>

## BatchPolicy

BatchPolicy is immutable. Zero selects size64,60seconds,400000serialized bytes,
400000weight and16000verification cost. These distinct resource concepts are
independently enforced. An explicit pointer permits a zero waiting interval.

```go
type BatchPolicy struct {
	maximumSize                        int
	interval, serialized, cost, weight int64
}
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="newbatchpolicy"></a>

## NewBatchPolicy

```go
func NewBatchPolicy(options BatchPolicyOptions) (BatchPolicy, error)
```

[Source](../../../sdk/go/exchange/batches.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="batchpolicy-record"></a>

## BatchPolicy.Record

```go
func (p BatchPolicy) Record() map[string]any
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchpolicy-maximumsize"></a>

## BatchPolicy.MaximumSize

```go
func (p BatchPolicy) MaximumSize() int
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice"></a>

## BatchWithdrawalService

BatchWithdrawalService composes the common explicit withdrawal stages. The
underlying service also enforces the stored batch policy before signed
validation/publication, so composing the base interface cannot bypass limits.

```go
type BatchWithdrawalService struct {
	*WithdrawalService
	mu     sync.RWMutex
	policy BatchPolicy
}
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="newbatchwithdrawalservice"></a>

## NewBatchWithdrawalService

```go
func NewBatchWithdrawalService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, policy BatchPolicy, options WithdrawalOptions) (*BatchWithdrawalService, error)
```

[Source](../../../sdk/go/exchange/batches.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="batchwithdrawalservice-policy"></a>

## *BatchWithdrawalService.Policy

```go
func (b *BatchWithdrawalService) Policy() BatchPolicy
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-reconfigure"></a>

## *BatchWithdrawalService.Reconfigure

```go
func (b *BatchWithdrawalService) Reconfigure(ctx context.Context, policy BatchPolicy, operation string, authorize bool) error
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-enqueue"></a>

## *BatchWithdrawalService.Enqueue

```go
func (b *BatchWithdrawalService) Enqueue(ctx context.Context, operation string, urgent, authorize bool) error
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-preview"></a>

## *BatchWithdrawalService.Preview

```go
func (b *BatchWithdrawalService) Preview(ctx context.Context, now *int64, maximumSize int) ([][]string, error)
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchauthorization"></a>

## BatchAuthorization

```go
type BatchAuthorization struct {
	OperationID      string
	Members          []string
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-authorizebatch"></a>

## *BatchWithdrawalService.AuthorizeBatch

```go
func (b *BatchWithdrawalService) AuthorizeBatch(ctx context.Context, request BatchAuthorization) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-reserve"></a>

## *BatchWithdrawalService.Reserve

```go
func (b *BatchWithdrawalService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="batchwithdrawalservice-members"></a>

## *BatchWithdrawalService.Members

```go
func (b *BatchWithdrawalService) Members(ctx context.Context, batch string) ([]WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/batches.go)

<a id="consolidationservice"></a>

## ConsolidationService

ConsolidationService explicitly transfers fixed approved inputs between owned
registered roles. It preserves customer deposits and original transfer/receipt
evidence. Scheduled execution needs exchange opt-in, source opt-in, an immutable
authorized job, its due time and one permanent claim; no worker is installed.

```go
type ConsolidationService struct {
	*WithdrawalService
	target  *AccountingService
	planner *ConsolidationPlanner
	policy  ConsolidationPolicy
}
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="newconsolidationservice"></a>

## NewConsolidationService

```go
func NewConsolidationService(ctx context.Context, registry *WalletRegistry, accounting, target *AccountingService, policy ConsolidationPolicy, options WithdrawalOptions) (*ConsolidationService, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="consolidationservice-preview"></a>

## *ConsolidationService.Preview

```go
func (s *ConsolidationService) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationauthorization"></a>

## ConsolidationAuthorization

```go
type ConsolidationAuthorization struct {
	OperationID      string
	Preview          ConsolidationPreview
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	NotBefore        *int64
	Authorize        bool
}
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-authorize"></a>

## *ConsolidationService.Authorize

```go
func (s *ConsolidationService) Authorize(ctx context.Context, request ConsolidationAuthorization) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-due"></a>

## *ConsolidationService.Due

```go
func (s *ConsolidationService) Due(ctx context.Context, limit int) ([]string, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-runscheduled"></a>

## *ConsolidationService.RunScheduled

```go
func (s *ConsolidationService) RunScheduled(ctx context.Context, operation string, rate amounts.FeeRate, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-reserve"></a>

## *ConsolidationService.Reserve

```go
func (s *ConsolidationService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-broadcast"></a>

## *ConsolidationService.Broadcast

```go
func (s *ConsolidationService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationservice-reconcile"></a>

## *ConsolidationService.Reconcile

```go
func (s *ConsolidationService) Reconcile(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/consolidation.go)

<a id="consolidationpolicyoptions"></a>

## ConsolidationPolicyOptions

```go
type ConsolidationPolicyOptions struct {
	MinimumInputs, MaximumInputs                                   int
	MinimumEligibleBalance, MinimumOutput                          amounts.Amount
	IntervalSeconds                                                *int64
	MaximumSerializedBytes, MaximumWeight, MaximumVerificationCost int64
	AutomaticSweeping                                              bool
}
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpolicy"></a>

## ConsolidationPolicy

ConsolidationPolicy is immutable. Zero selects2..100inputs,one-unit minimum
output,24hour interval,qualified Core resource ceilings and no automatic sweep.

```go
type ConsolidationPolicy struct {
	minimumInputs, maximumInputs       int
	minimumBalance, minimumOutput      amounts.Amount
	interval, serialized, weight, cost int64
	automatic                          bool
}
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="newconsolidationpolicy"></a>

## NewConsolidationPolicy

```go
func NewConsolidationPolicy(options ConsolidationPolicyOptions) (ConsolidationPolicy, error)
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="consolidationpolicy-record"></a>

## ConsolidationPolicy.Record

```go
func (p ConsolidationPolicy) Record() map[string]any
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview"></a>

## ConsolidationPreview

```go
type ConsolidationPreview struct {
	source, target, tip string
	destination         addresses.Address
	inputs              []InputCandidate
	total, fee, receive amounts.Amount
	estimates           string
}
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-sourcealias"></a>

## ConsolidationPreview.SourceAlias

```go
func (p ConsolidationPreview) SourceAlias() string
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-targetalias"></a>

## ConsolidationPreview.TargetAlias

```go
func (p ConsolidationPreview) TargetAlias() string
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-observedtip"></a>

## ConsolidationPreview.ObservedTip

```go
func (p ConsolidationPreview) ObservedTip() string
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-destination"></a>

## ConsolidationPreview.Destination

```go
func (p ConsolidationPreview) Destination() addresses.Address
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-inputs"></a>

## ConsolidationPreview.Inputs

```go
func (p ConsolidationPreview) Inputs() []InputCandidate
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-inputtotal"></a>

## ConsolidationPreview.InputTotal

```go
func (p ConsolidationPreview) InputTotal() amounts.Amount
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-estimatedfee"></a>

## ConsolidationPreview.EstimatedFee

```go
func (p ConsolidationPreview) EstimatedFee() amounts.Amount
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-estimatedreceive"></a>

## ConsolidationPreview.EstimatedReceive

```go
func (p ConsolidationPreview) EstimatedReceive() amounts.Amount
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-estimates"></a>

## ConsolidationPreview.Estimates

```go
func (p ConsolidationPreview) Estimates() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-financialauthorization"></a>

## ConsolidationPreview.FinancialAuthorization

```go
func (p ConsolidationPreview) FinancialAuthorization() bool
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-reservationcreated"></a>

## ConsolidationPreview.ReservationCreated

```go
func (p ConsolidationPreview) ReservationCreated() bool
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-string"></a>

## ConsolidationPreview.String

```go
func (p ConsolidationPreview) String() string
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationpreview-gostring"></a>

## ConsolidationPreview.GoString

```go
func (p ConsolidationPreview) GoString() string
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="consolidationplanner"></a>

## ConsolidationPlanner

```go
type ConsolidationPlanner struct {
	registry       *WalletRegistry
	source, target string
	policy         ConsolidationPolicy
}
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="newconsolidationplanner"></a>

## NewConsolidationPlanner

```go
func NewConsolidationPlanner(ctx context.Context, registry *WalletRegistry, source, target string, policy ConsolidationPolicy) (*ConsolidationPlanner, error)
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="consolidationplanner-preview"></a>

## *ConsolidationPlanner.Preview

```go
func (p *ConsolidationPlanner) Preview(ctx context.Context, rate amounts.FeeRate, limits amounts.FeeLimits) (ConsolidationPreview, bool, error)
```

[Source](../../../sdk/go/exchange/consolidation_plan.go)

<a id="creditreceiptattestation"></a>

## CreditReceiptAttestation

CreditReceiptAttestation reaffirms an original external receipt after operator
review. It grants no new ledger effect and cannot replace the permanent receipt.

```go
type CreditReceiptAttestation struct {
	OperationID string
	Receipt     LedgerReceipt
}
```

[Source](../../../sdk/go/exchange/credit_recovery.go)

<a id="accountingservice-reconcilecreditreceipts"></a>

## *AccountingService.ReconcileCreditReceipts

ReconcileCreditReceipts explicitly revalidates up to128 original ledger effects
against complete current ownership, settlement, Core history, source accounting,
balances and journal evidence. It clears only those receipt holds. Other holds
and execution barriers remain independent. No external ledger is called, and no
credit, reversal or transaction is created. Interrupted batches are idempotent.

```go
// ReconcileCreditReceipts explicitly revalidates up to128 original ledger effects
// against complete current ownership, settlement, Core history, source accounting,
// balances and journal evidence. It clears only those receipt holds. Other holds
// and execution barriers remain independent. No external ledger is called, and no
// credit, reversal or transaction is created. Interrupted batches are idempotent.
func (a *AccountingService) ReconcileCreditReceipts(ctx context.Context, attestations []CreditReceiptAttestation, authorize bool) ([]FinancialRecord, error)
```

[Source](../../../sdk/go/exchange/credit_recovery.go)

<a id="offlinemanifestoptions"></a>

## OfflineManifestOptions

```go
type OfflineManifestOptions struct {
	CustodyID                                 string
	OwnerAnchor                               addresses.Address
	Addresses                                 []addresses.Address
	BackupSHA256, RecoveryTestID, SnapshotTip string
	SnapshotHeight                            int64
}
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="offlinecustodymanifest"></a>

## OfflineCustodyManifest

OfflineCustodyManifest is an immutable public backup/recovery and ownership
attestation. It contains no private key or credentials and cannot prove physical
isolation. Construct only after performing the independent recovery procedure.

```go
type OfflineCustodyManifest struct {
	record, digest string
	options        OfflineManifestOptions
}
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="newofflinecustodymanifest"></a>

## NewOfflineCustodyManifest

```go
func NewOfflineCustodyManifest(options OfflineManifestOptions) (OfflineCustodyManifest, error)
```

[Source](../../../sdk/go/exchange/custody.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="offlinecustodymanifest-valid"></a>

## OfflineCustodyManifest.Valid

```go
func (m OfflineCustodyManifest) Valid() bool
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="offlinecustodymanifest-digest"></a>

## OfflineCustodyManifest.Digest

```go
func (m OfflineCustodyManifest) Digest() string
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="offlinecustodymanifest-record"></a>

## OfflineCustodyManifest.Record

```go
func (m OfflineCustodyManifest) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="offlinecustodymanifest-string"></a>

## OfflineCustodyManifest.String

```go
func (m OfflineCustodyManifest) String() string
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="offlinecustodymanifest-gostring"></a>

## OfflineCustodyManifest.GoString

```go
func (m OfflineCustodyManifest) GoString() string
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="configuredofflineverifier"></a>

## ConfiguredOfflineVerifier

ConfiguredOfflineVerifier pins an independently reviewed public manifest. The
online service receives no cold-wallet private keys, backup bytes or RPC access.

```go
type ConfiguredOfflineVerifier struct{ expected, operator, recovery string }
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="newconfiguredofflineverifier"></a>

## NewConfiguredOfflineVerifier

```go
func NewConfiguredOfflineVerifier(expectedDigest, operator, recoveryTest string, assertOfflineIsolationVerified bool) (*ConfiguredOfflineVerifier, error)
```

[Source](../../../sdk/go/exchange/custody.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="configuredofflineverifier-verify"></a>

## *ConfiguredOfflineVerifier.Verify

```go
func (v *ConfiguredOfflineVerifier) Verify(manifest OfflineCustodyManifest) (map[string]any, error)
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="store-bindcustodyprofile"></a>

## *Store.BindCustodyProfile

```go
func (s *Store) BindCustodyProfile(ctx context.Context, instance string, manifest OfflineCustodyManifest, verifier *ConfiguredOfflineVerifier) error
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="custodyprofile"></a>

## CustodyProfile

```go
type CustodyProfile struct {
	Digest               string
	record, verification string
}
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="custodyprofile-record"></a>

## CustodyProfile.Record

```go
func (p CustodyProfile) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="custodyprofile-verification"></a>

## CustodyProfile.Verification

```go
func (p CustodyProfile) Verification() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="custodyprofile-string"></a>

## CustodyProfile.String

```go
func (p CustodyProfile) String() string
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="custodyprofile-gostring"></a>

## CustodyProfile.GoString

```go
func (p CustodyProfile) GoString() string
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="store-custodyprofile"></a>

## *Store.CustodyProfile

```go
func (s *Store) CustodyProfile(ctx context.Context, instance, custodyID string) (out CustodyProfile, found bool, err error)
```

[Source](../../../sdk/go/exchange/custody.go)

<a id="depositobservation"></a>

## DepositObservation

DepositObservation is explicit chain evidence. Nil confirmations or active-chain
membership mean unknown, never a failed transaction or reusable payment identity.

```go
type DepositObservation struct {
	Status        string
	Confirmations *int64
	ActiveChain   *bool
	BlockHash     string
	Conflicts     []string
	ReplacedBy    string
}
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="deposit"></a>

## Deposit

Deposit identifies one permanently assigned output by genesis + TxId + vout.
Formatting redacts the customer assignment and observation contents.

```go
type Deposit struct {
	Genesis, TxID string
	Vout          uint32
	AllocationID  string
	Amount        amounts.Amount
	Coinbase      bool
	Observation   DepositObservation
}
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="deposit-string"></a>

## Deposit.String

```go
func (d Deposit) String() string
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="deposit-gostring"></a>

## Deposit.GoString

```go
func (d Deposit) GoString() string
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="confirmationtier"></a>

## ConfirmationTier

```go
type ConfirmationTier struct {
	MinimumAmount amounts.Amount
	Confirmations int64
}
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="confirmationpolicy"></a>

## ConfirmationPolicy

ConfirmationPolicy defaults to 24 confirmations. Tiers must increase in amount
without reducing confirmation requirements. Zero confirmations are prohibited.

```go
type ConfirmationPolicy struct {
	Confirmations  int64
	Tiers          []ConfirmationTier
	MinimumDeposit amounts.Amount
}
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="confirmationpolicy-record"></a>

## ConfirmationPolicy.Record

Record returns an independent exact shared policy record, with normalized
defaults and distinct coinbase consensus and wallet-selection requirements.

```go
// Record returns an independent exact shared policy record, with normalized
// defaults and distinct coinbase consensus and wallet-selection requirements.
func (p ConfirmationPolicy) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="confirmationpolicy-required"></a>

## ConfirmationPolicy.Required

```go
func (p ConfirmationPolicy) Required(amount amounts.Amount, coinbase bool) (int64, error)
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="settlementevaluation"></a>

## SettlementEvaluation

```go
type SettlementEvaluation struct {
	Deposit                                                        Deposit
	State                                                          string
	Eligible                                                       bool
	RequiredConfirmations                                          int64
	BelowMinimum, ConsensusCandidateEligible, NormalWalletEligible bool
	ObservedTip                                                    string
}
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="confirmationpolicy-evaluate"></a>

## ConfirmationPolicy.Evaluate

```go
func (p ConfirmationPolicy) Evaluate(amount amounts.Amount, o DepositObservation, coinbase, accountingReady bool) (SettlementEvaluation, error)
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="settlementevaluation-record"></a>

## SettlementEvaluation.Record

Record returns an exact independent public eligibility projection. It grants
no credit, spending, settlement-finality or refund authority.

```go
// Record returns an exact independent public eligibility projection. It grants
// no credit, spending, settlement-finality or refund authority.
func (r SettlementEvaluation) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/deposit_models.go)

<a id="depositeventidentity"></a>

## DepositEventIdentity

```go
func DepositEventIdentity(ctx context.Context, registry *WalletRegistry, alias, role string) (events.Identity, error)
```

[Source](../../../sdk/go/exchange/deposits.go)

<a id="depositmonitoroptions"></a>

## DepositMonitorOptions

```go
type DepositMonitorOptions struct {
	StartHeight         int64
	MaximumTransactions int
	WalletRole          string
}
```

[Source](../../../sdk/go/exchange/deposits.go)

<a id="depositmonitor"></a>

## DepositMonitor

DepositMonitor borrows permanent stores, registry and journal. It owns only a
temporary wallet RPC scope and an explicitly driven chain poller. Poll performs
bounded resumable work. Close cancels/drains reads and never closes borrowed
custody resources. It does not sign, submit or credit customer funds.

```go
type DepositMonitor struct {
	registry              *WalletRegistry
	exchange              *Exchange
	store                 *Store
	instance, alias, role string
	client                *rpc.Client
	events                *events.Store
	poller                *events.Poller
	maximum               int
	gate                  sync.Mutex
	stop                  context.Context
	cancel                context.CancelFunc
}
```

[Source](../../../sdk/go/exchange/deposits.go)

<a id="newdepositmonitor"></a>

## NewDepositMonitor

```go
func NewDepositMonitor(ctx context.Context, registry *WalletRegistry, alias string, eventStore *events.Store, options DepositMonitorOptions) (*DepositMonitor, error)
```

[Source](../../../sdk/go/exchange/deposits.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="depositmonitor-poll"></a>

## *DepositMonitor.Poll

```go
func (m *DepositMonitor) Poll(ctx context.Context) (out MonitorState, err error)
```

[Source](../../../sdk/go/exchange/deposits.go)

<a id="depositmonitor-close"></a>

## *DepositMonitor.Close

```go
func (m *DepositMonitor) Close() error
```

[Source](../../../sdk/go/exchange/deposits.go)

<a id="policy"></a>

## Policy

Policy controls integration behavior but grants no financial authority. Zero
selects 24 confirmations, with batching and scheduled sweeping disabled.
Automatic replenishment/cold transfers are unsupported and rejected.

```go
type Policy struct {
	DepositConfirmations                                                              int64
	EnableBatching, AutomaticSweeping, AutomaticReplenishment, AutomaticColdTransfers bool
}
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange"></a>

## Exchange

Exchange borrows the selected root RPC client and Store. Zero is closed. It
installs no workers and performs no financial action at construction/import.
Close drains accepted operations; only OpenExchange owns and closes its Store.
The RPC owner remains the application's responsibility.

```go
type Exchange struct{ state *exchangeState }
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="newexchange"></a>

## NewExchange

```go
func NewExchange(ctx context.Context, identity Identity, store *Store, client *rpc.Client, nodeID string, policy Policy) (*Exchange, error)
```

[Source](../../../sdk/go/exchange/exchange.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="openexchange"></a>

## OpenExchange

```go
func OpenExchange(ctx context.Context, identity Identity, path string, client *rpc.Client, nodeID string, policy Policy, storage StoragePolicy) (*Exchange, error)
```

[Source](../../../sdk/go/exchange/exchange.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="exchange-identity"></a>

## *Exchange.Identity

```go
func (e *Exchange) Identity() Identity
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-nodeid"></a>

## *Exchange.NodeID

```go
func (e *Exchange) NodeID() string
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-policy"></a>

## *Exchange.Policy

```go
func (e *Exchange) Policy() Policy
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="nodeobservation"></a>

## NodeObservation

```go
type NodeObservation struct {
	NodeID                  string
	Connected, Synchronized bool
	Tip                     string
	Height                  int64
}
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-observe"></a>

## *Exchange.Observe

```go
func (e *Exchange) Observe(ctx context.Context) (out NodeObservation, err error)
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-recordlocaloperation"></a>

## *Exchange.RecordLocalOperation

```go
func (e *Exchange) RecordLocalOperation(ctx context.Context, operation, kind string, details any) (Operation, error)
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-close"></a>

## *Exchange.Close

```go
func (e *Exchange) Close() error
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-string"></a>

## *Exchange.String

```go
func (e *Exchange) String() string
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="exchange-gostring"></a>

## *Exchange.GoString

```go
func (e *Exchange) GoString() string
```

[Source](../../../sdk/go/exchange/exchange.go)

<a id="executioncontrol"></a>

## ExecutionControl

ExecutionControl is a durable operational fence. Resuming requires an exact
generation; replaying an old resume cannot override a later suspension.

```go
type ExecutionControl struct {
	Suspended     bool
	Generation    int64
	Reason, Actor string
	ChangedAt     int64
}
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="store-executioncontrol"></a>

## *Store.ExecutionControl

```go
func (s *Store) ExecutionControl(ctx context.Context, instance string) (out ExecutionControl, err error)
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="store-requireexecutionenabled"></a>

## *Store.RequireExecutionEnabled

```go
func (s *Store) RequireExecutionEnabled(ctx context.Context, instance string) error
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="executionchange"></a>

## ExecutionChange

```go
type ExecutionChange struct {
	OperationID, Actor, Reason string
	Suspended                  bool
	ExpectedGeneration         *int64
}
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="store-setexecutionsuspension"></a>

## *Store.SetExecutionSuspension

```go
func (s *Store) SetExecutionSuspension(ctx context.Context, instance string, change ExecutionChange) (out ExecutionControl, err error)
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="backlogsample"></a>

## BacklogSample

```go
type BacklogSample struct {
	SampledRecords int
	Truncated      bool
	ByKind         map[string]int
}
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="store-operationalbacklog"></a>

## *Store.OperationalBacklog

```go
func (s *Store) OperationalBacklog(ctx context.Context, instance, alias string, limit int) (out map[string]BacklogSample, err error)
```

[Source](../../../sdk/go/exchange/execution.go)

<a id="feequote"></a>

## FeeQuote

```go
type FeeQuote struct {
	Available                                  bool
	Rate                                       *amounts.FeeRate
	MinimumRelayRate                           amounts.FeeRate
	SerializedBytes, VerificationCost, FeeSize int64
	NetworkFee                                 *amounts.Amount
	Source                                     string
}
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="authorizationmeasurement"></a>

## AuthorizationMeasurement

```go
type AuthorizationMeasurement struct{ PQInputs, MercaWeaveInputs, AuthorizationGroups, Signatures, AuthorizationWitnessBytes, VerificationCost, SerializedBytes int64 }
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="measureauthorization"></a>

## MeasureAuthorization

MeasureAuthorization counts only public witness structure. Core must separately
verify every authorization and commitment. This creates no spending capability.

```go
// MeasureAuthorization counts only public witness structure. Core must separately
// verify every authorization and commitment. This creates no spending capability.
func MeasureAuthorization(transaction transactions.Transaction, inputs []InputCandidate) (out AuthorizationMeasurement, err error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feemeasurement"></a>

## FeeMeasurement

```go
type FeeMeasurement struct {
	SerializedBytes, AuthorizationWitnessBytes, VerificationCost, FeeSize, Signatures, AuthorizationGroups int64
	NetworkFee                                                                                             amounts.Amount
	Source                                                                                                 string
}
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feemanager"></a>

## FeeManager

FeeManager borrows one verified RPC endpoint and installs no worker or default
fee fallback. Zero is invalid. Quotes and comparisons never authorize spending.

```go
type FeeManager struct{ client *rpc.Client }
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="newfeemanager"></a>

## NewFeeManager

```go
func NewFeeManager(client *rpc.Client) (*FeeManager, error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="quoteoptions"></a>

## QuoteOptions

```go
type QuoteOptions struct {
	Limits             amounts.FeeLimits
	ConfirmationTarget uint32
	Rate               *amounts.FeeRate
}
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feemanager-quote"></a>

## *FeeManager.Quote

```go
func (m *FeeManager) Quote(ctx context.Context, serializedBytes, verificationCost int64, options QuoteOptions) (out FeeQuote, err error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feemanager-measuresigned"></a>

## *FeeManager.MeasureSigned

```go
func (m *FeeManager) MeasureSigned(ctx context.Context, selected *rpc.Client, journal *transactions.Journal, raw []byte, limits amounts.FeeLimits) (out FeeMeasurement, err error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feecomparison"></a>

## FeeComparison

```go
type FeeComparison struct {
	Scope                                                                  string
	SerializedByteSavings, VerificationCostSavings, NetworkFeeSavingsUnits int64
}
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="comparefeequotes"></a>

## CompareFeeQuotes

```go
func CompareFeeQuotes(standard, grouped FeeQuote) (FeeComparison, error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="comparefeemeasurements"></a>

## CompareFeeMeasurements

```go
func CompareFeeMeasurements(standard, grouped FeeMeasurement) (FeeComparison, error)
```

[Source](../../../sdk/go/exchange/fee_manager.go)

<a id="feepolicy"></a>

## FeePolicy

FeePolicy separates exact recipient obligations, customer service charges and
network fees. No policy deducts a fee from the approved recipient amount.
Zero selects exchange-paid, proportional allocation with no service charge.

```go
type FeePolicy struct {
	Payer, Allocation string
	FixedCharge       amounts.Amount
}
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="feepolicy-record"></a>

## FeePolicy.Record

```go
func (p FeePolicy) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="feepolicy-customerdebitlimit"></a>

## FeePolicy.CustomerDebitLimit

```go
func (p FeePolicy) CustomerDebitLimit(payout, maximumFee amounts.Amount) (amounts.Amount, error)
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="proportionalallocation"></a>

## ProportionalAllocation

ProportionalAllocation uses exact largest remainders, with operation identity
as the deterministic tie breaker. Every returned share is individually valid;
bounded wide intermediates avoid overflow in amount * weight and weight sums.

```go
// ProportionalAllocation uses exact largest remainders, with operation identity
// as the deterministic tie breaker. Every returned share is individually valid;
// bounded wide intermediates avoid overflow in amount * weight and weight sums.
func ProportionalAllocation(total amounts.Amount, weights map[string]amounts.Amount) (map[string]amounts.Amount, error)
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="feemember"></a>

## FeeMember

```go
type FeeMember struct {
	OperationID string
	Amount      amounts.Amount
}
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="allocatenetworkfee"></a>

## AllocateNetworkFee

```go
func AllocateNetworkFee(total amounts.Amount, members []FeeMember, method string) (map[string]amounts.Amount, error)
```

[Source](../../../sdk/go/exchange/fees.go)

<a id="liquiditypolicy"></a>

## LiquidityPolicy

```go
type LiquidityPolicy struct{ Minimum, Target, Maximum amounts.Amount }
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="liquidityobservation"></a>

## LiquidityObservation

```go
type LiquidityObservation struct {
	WalletAlias, Status string
	Available           *amounts.Amount
	Target              amounts.Amount
	Complete            bool
}
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="liquidityobservation-automaticexecutionauthorized"></a>

## LiquidityObservation.AutomaticExecutionAuthorized

```go
func (LiquidityObservation) AutomaticExecutionAuthorized() bool
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="liquidityobservation-string"></a>

## LiquidityObservation.String

```go
func (o LiquidityObservation) String() string
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="liquidityobservation-gostring"></a>

## LiquidityObservation.GoString

```go
func (o LiquidityObservation) GoString() string
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="liquiditymonitor"></a>

## LiquidityMonitor

LiquidityMonitor is read-only. Alerts never authorize replenishment or transfer.

```go
type LiquidityMonitor struct {
	registry *WalletRegistry
	alias    string
	policy   LiquidityPolicy
}
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="newliquiditymonitor"></a>

## NewLiquidityMonitor

```go
func NewLiquidityMonitor(ctx context.Context, registry *WalletRegistry, alias string, policy LiquidityPolicy) (*LiquidityMonitor, error)
```

[Source](../../../sdk/go/exchange/liquidity.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="liquiditymonitor-observe"></a>

## *LiquidityMonitor.Observe

```go
func (l *LiquidityMonitor) Observe(ctx context.Context) (LiquidityObservation, error)
```

[Source](../../../sdk/go/exchange/liquidity.go)

<a id="groupinventory"></a>

## GroupInventory

GroupInventory is a copied bounded candidate observation. Wide exact units are
accounting aggregates, not an individual transaction amount or spending right.

```go
type GroupInventory struct {
	Scheme                                           AddressPolicy
	GroupID                                          string
	Inputs                                           []InputCandidate
	Units                                            amounts.Aggregate
	EstimatedSignatures, EstimatedAuthorizationBytes int64
	CandidateViewComplete                            bool
}
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="groupinventory-string"></a>

## GroupInventory.String

```go
func (g GroupInventory) String() string
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="groupinventory-gostring"></a>

## GroupInventory.GoString

```go
func (g GroupInventory) GoString() string
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan"></a>

## InputPlan

```go
type InputPlan struct {
	WalletAlias, ObservedTip string
	inputs                   []InputCandidate
	estimates                string
}
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan-inputs"></a>

## InputPlan.Inputs

```go
func (p InputPlan) Inputs() []InputCandidate
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan-estimates"></a>

## InputPlan.Estimates

```go
func (p InputPlan) Estimates() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan-financialauthorization"></a>

## InputPlan.FinancialAuthorization

```go
func (p InputPlan) FinancialAuthorization() bool
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan-string"></a>

## InputPlan.String

```go
func (p InputPlan) String() string
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="inputplan-gostring"></a>

## InputPlan.GoString

```go
func (p InputPlan) GoString() string
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="mercaweaveoptimizer"></a>

## MercaWeaveOptimizer

MercaWeaveOptimizer borrows only Core-backed integration resources. Inventory
and plans never reserve inputs, sign, sweep or authorize any financial action.

```go
type MercaWeaveOptimizer struct {
	registry *WalletRegistry
	alias    string
}
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="newmercaweaveoptimizer"></a>

## NewMercaWeaveOptimizer

```go
func NewMercaWeaveOptimizer(registry *WalletRegistry, alias string) (*MercaWeaveOptimizer, error)
```

[Source](../../../sdk/go/exchange/mercaweave.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="mercaweaveoptimizer-inventory"></a>

## *MercaWeaveOptimizer.Inventory

```go
func (m *MercaWeaveOptimizer) Inventory(ctx context.Context) ([]GroupInventory, error)
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="mercaweaveoptimizer-planinputs"></a>

## *MercaWeaveOptimizer.PlanInputs

```go
func (m *MercaWeaveOptimizer) PlanInputs(ctx context.Context, amount, maximumFee amounts.Amount, maximumInputs int) (InputPlan, error)
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="mercaweaveoptimizer-consolidationcandidates"></a>

## *MercaWeaveOptimizer.ConsolidationCandidates

```go
func (m *MercaWeaveOptimizer) ConsolidationCandidates(ctx context.Context, minimumInputs int) ([]GroupInventory, error)
```

[Source](../../../sdk/go/exchange/mercaweave.go)

<a id="store-merchantbackend"></a>

## *Store.MerchantBackend

MerchantBackend is a sealed SDK-internal bridge, using the existing exact
schema and transaction owner. Applications use the merchant public controllers.
A zero permit is rejected. The borrowed backend cannot authorize an RPC.

```go
// MerchantBackend is a sealed SDK-internal bridge, using the existing exact
// schema and transaction owner. Applications use the merchant public controllers.
// A zero permit is rejected. The borrowed backend cannot authorize an RPC.
func (s *Store) MerchantBackend(permit merchantaccess.Permit) (*merchantaccess.Backend, error)
```

[Source](../../../sdk/go/exchange/merchant_backend.go)

<a id="depositmonitor-merchantsource"></a>

## *DepositMonitor.MerchantSource

MerchantSource borrows only the existing monitor's public chain-read client
and exact storage identity. Callers do not own or close the returned client.

```go
// MerchantSource borrows only the existing monitor's public chain-read client
// and exact storage identity. Callers do not own or close the returned client.
func (m *DepositMonitor) MerchantSource(ctx context.Context, p merchantaccess.Permit) (*Store, Identity, string, string, *rpc.Client, error)
```

[Source](../../../sdk/go/exchange/merchant_backend.go)

<a id="depositmonitor-merchantwatchonly"></a>

## *DepositMonitor.MerchantWatchOnly

MerchantWatchOnly verifies custody from the bound Core wallet, rather than an
application-supplied label. It returns no RPC or private wallet handle.

```go
// MerchantWatchOnly verifies custody from the bound Core wallet, rather than an
// application-supplied label. It returns no RPC or private wallet handle.
func (m *DepositMonitor) MerchantWatchOnly(ctx context.Context, p merchantaccess.Permit) error
```

[Source](../../../sdk/go/exchange/merchant_backend.go)

<a id="addressallocator-merchantbinding"></a>

## *AddressAllocator.MerchantBinding

MerchantBinding supplies public immutable routing and original shared-store
identity to the SDK merchant issuer. It exports no RPC or private authority.

```go
// MerchantBinding supplies public immutable routing and original shared-store
// identity to the SDK merchant issuer. It exports no RPC or private authority.
func (a *AddressAllocator) MerchantBinding(ctx context.Context, p merchantaccess.Permit, alias string) (*Store, Identity, string, error)
```

[Source](../../../sdk/go/exchange/merchant_backend.go)

<a id="addressallocator-merchantready"></a>

## *AddressAllocator.MerchantReady

```go
func (a *AddressAllocator) MerchantReady(ctx context.Context, p merchantaccess.Permit, alias string, grouped bool) error
```

[Source](../../../sdk/go/exchange/merchant_backend.go)

<a id="merchantfinancebinding"></a>

## MerchantFinanceBinding

MerchantFinanceBinding is copied public identity, with borrowed storage only.
It carries no RPC client, native key, private wallet or operation authority.

```go
type MerchantFinanceBinding struct {
	Store                                         *Store
	Identity                                      Identity
	WalletAlias, SourceIdentity, ApprovalPolicyID string
	Purpose                                       string
}
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="withdrawalservice-merchantfinance"></a>

## *WithdrawalService.MerchantFinance

```go
func (s *WithdrawalService) MerchantFinance(ctx context.Context, p merchantaccess.Permit) (MerchantFinanceBinding, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="withdrawalservice-merchantrequireready"></a>

## *WithdrawalService.MerchantRequireReady

```go
func (s *WithdrawalService) MerchantRequireReady(ctx context.Context, p merchantaccess.Permit) error
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="withdrawalservice-merchantfeepreview"></a>

## *WithdrawalService.MerchantFeePreview

MerchantFeePreview composes the existing bounded, authenticated economical
input planner. A quote creates no reservation and grants no execution authority.

```go
// MerchantFeePreview composes the existing bounded, authenticated economical
// input planner. A quote creates no reservation and grants no execution authority.
func (s *WithdrawalService) MerchantFeePreview(ctx context.Context, p merchantaccess.Permit, destination addresses.Address, value amounts.Amount, limits amounts.FeeLimits, rate amounts.FeeRate) (amounts.FeeQuote, string, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="withdrawalservice-merchantliquidity"></a>

## *WithdrawalService.MerchantLiquidity

```go
func (s *WithdrawalService) MerchantLiquidity(ctx context.Context, p merchantaccess.Permit, policy LiquidityPolicy) (LiquidityObservation, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="withdrawalservice-merchantcheckliquidity"></a>

## *WithdrawalService.MerchantCheckLiquidity

MerchantCheckLiquidity adds back only this original operation's reservations;
other workers' inputs remain unavailable. Exact wide arithmetic avoids wrap.

```go
// MerchantCheckLiquidity adds back only this original operation's reservations;
// other workers' inputs remain unavailable. Exact wide arithmetic avoids wrap.
func (s *WithdrawalService) MerchantCheckLiquidity(ctx context.Context, p merchantaccess.Permit, operation string, policy LiquidityPolicy) error
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="consolidationservice-merchantconfiguration"></a>

## *ConsolidationService.MerchantConfiguration

```go
func (s *ConsolidationService) MerchantConfiguration(ctx context.Context, p merchantaccess.Permit) (MerchantFinanceBinding, map[string]any, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="store-merchantwithdrawal"></a>

## *Store.MerchantWithdrawal

MerchantWithdrawal reads original qualified engine evidence inside the same
borrowed merchant transaction, avoiding nested transactions or stale copies.

```go
// MerchantWithdrawal reads original qualified engine evidence inside the same
// borrowed merchant transaction, avoiding nested transactions or stale copies.
func (s *Store) MerchantWithdrawal(p merchantaccess.Permit, tx *sqlite.Tx, instance, operation string) (WithdrawalRecord, bool, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="treasuryservice-merchantprofile"></a>

## *TreasuryService.MerchantProfile

```go
func (s *TreasuryService) MerchantProfile(ctx context.Context, p merchantaccess.Permit, custody, digest string) (OfflineCustodyManifest, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="treasuryservice-merchantliquiditypolicy"></a>

## *TreasuryService.MerchantLiquidityPolicy

```go
func (s *TreasuryService) MerchantLiquidityPolicy(p merchantaccess.Permit) (LiquidityPolicy, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="merchantfinancebinding-string"></a>

## MerchantFinanceBinding.String

```go
func (MerchantFinanceBinding) String() string
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="merchantfinancebinding-gostring"></a>

## MerchantFinanceBinding.GoString

```go
func (b MerchantFinanceBinding) GoString() string
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="merchantconsolidationcomparison"></a>

## MerchantConsolidationComparison

MerchantConsolidationComparison reuses qualified same-count constructions;
it compares this structure only and makes no universal savings promise.

```go
// MerchantConsolidationComparison reuses qualified same-count constructions;
// it compares this structure only and makes no universal savings promise.
func MerchantConsolidationComparison(p merchantaccess.Permit, preview ConsolidationPreview, rate amounts.FeeRate) (map[string]any, error)
```

[Source](../../../sdk/go/exchange/merchant_finance.go)

<a id="canonical"></a>

## Canonical

Canonical encodes the accepted bounded ASCII exact exchange JSON format.
Binary floating point, binary blobs and integers outside signed64 are rejected.

```go
// Canonical encodes the accepted bounded ASCII exact exchange JSON format.
// Binary floating point, binary blobs and integers outside signed64 are rejected.
func Canonical(value any) (string, error)
```

[Source](../../../sdk/go/exchange/models.go)

<a id="identity"></a>

## Identity

Identity is immutable instance/network scope. Zero is invalid and no constructor
creates an account, wallet, network connection or financial authorization.

```go
type Identity struct {
	instance string
	network  network.Parameters
}
```

[Source](../../../sdk/go/exchange/models.go)

<a id="newidentity"></a>

## NewIdentity

```go
func NewIdentity(instance string, profile network.Parameters) (Identity, error)
```

[Source](../../../sdk/go/exchange/models.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="identity-instanceid"></a>

## Identity.InstanceID

```go
func (i Identity) InstanceID() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="identity-network"></a>

## Identity.Network

```go
func (i Identity) Network() network.Parameters
```

[Source](../../../sdk/go/exchange/models.go)

<a id="identity-valid"></a>

## Identity.Valid

```go
func (i Identity) Valid() bool
```

[Source](../../../sdk/go/exchange/models.go)

<a id="networkscope"></a>

## NetworkScope

```go
func NetworkScope(profile network.Parameters) (map[string]any, error)
```

[Source](../../../sdk/go/exchange/models.go)

<a id="nodebinding"></a>

## NodeBinding

```go
type NodeBinding struct {
	NodeID, Host, Scheme string
	Port                 uint16
	Network              network.Parameters
}
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation"></a>

## Operation

Operation is a copied immutable local lifecycle record. Details returns a new
exact JSON snapshot on each call; ordinary formatting redacts its contents.

```go
type Operation struct{ id, node, kind, state, details string }
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-id"></a>

## Operation.ID

```go
func (o Operation) ID() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-nodeid"></a>

## Operation.NodeID

```go
func (o Operation) NodeID() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-kind"></a>

## Operation.Kind

```go
func (o Operation) Kind() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-state"></a>

## Operation.State

```go
func (o Operation) State() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-details"></a>

## Operation.Details

```go
func (o Operation) Details() (any, error)
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-string"></a>

## Operation.String

```go
func (o Operation) String() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operation-gostring"></a>

## Operation.GoString

```go
func (o Operation) GoString() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operationclaim"></a>

## OperationClaim

OperationClaim is an explicit opaque one-time local operation capability.
Zero is invalid. Token access/import is explicit for durable owner recovery.

```go
type OperationClaim struct{ operation, token string }
```

[Source](../../../sdk/go/exchange/models.go)

<a id="newoperationclaim"></a>

## NewOperationClaim

```go
func NewOperationClaim(operation, token string) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/models.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="operationclaim-operationid"></a>

## OperationClaim.OperationID

```go
func (c OperationClaim) OperationID() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operationclaim-token"></a>

## OperationClaim.Token

```go
func (c OperationClaim) Token() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operationclaim-string"></a>

## OperationClaim.String

```go
func (c OperationClaim) String() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operationclaim-gostring"></a>

## OperationClaim.GoString

```go
func (c OperationClaim) GoString() string
```

[Source](../../../sdk/go/exchange/models.go)

<a id="operationclaim-marshaljson"></a>

## OperationClaim.MarshalJSON

```go
func (c OperationClaim) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/exchange/models.go)

<a id="monitoringpolicy"></a>

## MonitoringPolicy

```go
type MonitoringPolicy struct {
	MaximumBacklogSample, PendingWarningRecords     int
	StaleMonitorSeconds, LatencyWarningMicroseconds int64
}
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot"></a>

## OperationalSnapshot

OperationalSnapshot is immutable, numeric/boolean metrics with fixed alerts.
Remote strings, wallet identities and exception text never enter its JSON.

```go
type OperationalSnapshot struct{ record string }
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot-record"></a>

## OperationalSnapshot.Record

```go
func (s OperationalSnapshot) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot-json"></a>

## OperationalSnapshot.JSON

```go
func (s OperationalSnapshot) JSON() []byte
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot-financiallyready"></a>

## OperationalSnapshot.FinanciallyReady

```go
func (OperationalSnapshot) FinanciallyReady() bool
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot-string"></a>

## OperationalSnapshot.String

```go
func (OperationalSnapshot) String() string
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalsnapshot-gostring"></a>

## OperationalSnapshot.GoString

```go
func (s OperationalSnapshot) GoString() string
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalmonitor"></a>

## OperationalMonitor

OperationalMonitor borrows accounting and optional same-wallet liquidity. It
starts no worker. Collect rejects overlap, honors cancellation and performs
no financial mutation. Close revokes future calls and drains active collection.
Zero is closed; referenced resources remain caller-owned.

```go
type OperationalMonitor struct {
	accounting *AccountingService
	policy     MonitoringPolicy
	liquidity  *LiquidityMonitor
	mu         sync.Mutex
	closed     atomic.Bool
}
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="newoperationalmonitor"></a>

## NewOperationalMonitor

```go
func NewOperationalMonitor(accounting *AccountingService, policy MonitoringPolicy, liquidity *LiquidityMonitor) (*OperationalMonitor, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="operationalmonitor-close"></a>

## *OperationalMonitor.Close

```go
func (o *OperationalMonitor) Close() error
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="operationalmonitor-collect"></a>

## *OperationalMonitor.Collect

```go
func (o *OperationalMonitor) Collect(ctx context.Context) (OperationalSnapshot, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="executioncontroller"></a>

## ExecutionController

ExecutionController is an explicit durable fence. Resume requires the exact
current generation. Neither action overrides independent readiness gates.

```go
type ExecutionController struct{ exchange *Exchange }
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="newexecutioncontroller"></a>

## NewExecutionController

```go
func NewExecutionController(exchange *Exchange) (*ExecutionController, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="executioncontroller-status"></a>

## *ExecutionController.Status

```go
func (c *ExecutionController) Status(ctx context.Context) (ExecutionControl, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="executioncontroller-suspend"></a>

## *ExecutionController.Suspend

```go
func (c *ExecutionController) Suspend(ctx context.Context, operation, actor, reason string, authorize bool) (ExecutionControl, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="executioncontroller-resume"></a>

## *ExecutionController.Resume

```go
func (c *ExecutionController) Resume(ctx context.Context, operation, actor string, expectedGeneration int64, authorize bool) (ExecutionControl, error)
```

[Source](../../../sdk/go/exchange/monitoring.go)

<a id="offlinecoresigner"></a>

## OfflineCoreSigner

OfflineCoreSigner runs separately on the operator's offline custody system.
It borrows only that explicitly selected wallet RPC/journal and holds no online
exchange service. Constructor assertions do not constitute physical-isolation
proof. Every signing operation rechecks networkactive=false and zero peers.

```go
type OfflineCoreSigner struct {
	client  *rpc.Client
	journal *transactions.Journal
	wallet  *transactions.CoreWallet
	tx      *transactions.Client
	allowed []addresses.Address
}
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

<a id="newofflinecoresigner"></a>

## NewOfflineCoreSigner

```go
func NewOfflineCoreSigner(client *rpc.Client, journal *transactions.Journal, allowedHotDestinations []addresses.Address, assertOfflineOperator bool) (*OfflineCoreSigner, error)
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="exportmanifestoptions"></a>

## ExportManifestOptions

```go
type ExportManifestOptions struct {
	CustodyID                               string
	Anchor                                  addresses.Address
	Addresses                               []addresses.Address
	BackupPath, RecoveryTestID, OperationID string
	Authorize                               bool
}
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

<a id="offlinecoresigner-exportmanifest"></a>

## *OfflineCoreSigner.ExportManifest

```go
func (s *OfflineCoreSigner) ExportManifest(ctx context.Context, options ExportManifestOptions) (OfflineCustodyManifest, error)
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

<a id="offlinereplenishmentoptions"></a>

## OfflineReplenishmentOptions

```go
type OfflineReplenishmentOptions struct {
	Rate           amounts.FeeRate
	BackupPath     string
	InputAddresses []addresses.Address
	Authorize      bool
}
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

<a id="offlinecoresigner-signreplenishment"></a>

## *OfflineCoreSigner.SignReplenishment

```go
func (s *OfflineCoreSigner) SignReplenishment(ctx context.Context, envelope TreasuryEnvelope, manifest OfflineCustodyManifest, options OfflineReplenishmentOptions) (out TreasuryEnvelope, err error)
```

[Source](../../../sdk/go/exchange/offline_treasury.go)

<a id="sourcereconciliationstate"></a>

## SourceReconciliationState

SourceReconciliationState reports exact bounded local accumulation. Complete
never establishes Core history, balance, custody or financial authorization.

```go
type SourceReconciliationState struct {
	Phase                                string
	Pending, Revision, ProcessedRevision int64
	LocalComplete                        bool
	Totals                               map[string]string
	cursor                               any
}
```

[Source](../../../sdk/go/exchange/reconciliation.go)

<a id="store-beginsourcereconciliation"></a>

## *Store.BeginSourceReconciliation

```go
func (s *Store) BeginSourceReconciliation(ctx context.Context, instance, alias string) error
```

[Source](../../../sdk/go/exchange/reconciliation.go)

<a id="store-sourcereconciliationstate"></a>

## *Store.SourceReconciliationState

```go
func (s *Store) SourceReconciliationState(ctx context.Context, instance, alias string) (out SourceReconciliationState, err error)
```

[Source](../../../sdk/go/exchange/reconciliation.go)

<a id="store-advancesourcereconciliation"></a>

## *Store.AdvanceSourceReconciliation

AdvanceSourceReconciliation uses fixed bounded keyset/bootstrap pages and a
trigger-maintained work queue. It replaces prior contributions rather than
double counting observations, and retains orphaned/removed identity evidence.

```go
// AdvanceSourceReconciliation uses fixed bounded keyset/bootstrap pages and a
// trigger-maintained work queue. It replaces prior contributions rather than
// double counting observations, and retains orphaned/removed identity evidence.
func (s *Store) AdvanceSourceReconciliation(ctx context.Context, instance, alias string, maximumRows int) (out SourceReconciliationState, err error)
```

[Source](../../../sdk/go/exchange/reconciliation.go)

<a id="recoveryreview"></a>

## RecoveryReview

RecoveryReview contains bounded operational evidence, never financial authority.

```go
type RecoveryReview struct {
	Records                    []RecoveryReviewRecord
	NextAfter                  string
	FinancialHold, JournalHold bool
}
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryreviewrecord"></a>

## RecoveryReviewRecord

```go
type RecoveryReviewRecord struct {
	RecoveryRecord
	RequiredAction string
}
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryreview-financiallyready"></a>

## RecoveryReview.FinanciallyReady

```go
func (RecoveryReview) FinanciallyReady() bool
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryreview-completecorereconciliation"></a>

## RecoveryReview.CompleteCoreReconciliation

```go
func (RecoveryReview) CompleteCoreReconciliation() bool
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryservice"></a>

## RecoveryService

RecoveryService borrows its controller. Recovery rotates only a claim backed
by original signed submission evidence. It never signs, sends, releases inputs,
adjusts balances or treats an expired worker as proof of non-execution.
Zero is invalid; it owns no worker or resources.

```go
type RecoveryService struct {
	service       *WithdrawalService
	treasury      *TreasuryService
	consolidation *ConsolidationService
}
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="newrecoveryservice"></a>

## NewRecoveryService

```go
func NewRecoveryService(service *WithdrawalService) (*RecoveryService, error)
```

[Source](../../../sdk/go/exchange/recovery.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newtreasuryrecoveryservice"></a>

## NewTreasuryRecoveryService

```go
func NewTreasuryRecoveryService(service *TreasuryService) (*RecoveryService, error)
```

[Source](../../../sdk/go/exchange/recovery.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="newconsolidationrecoveryservice"></a>

## NewConsolidationRecoveryService

```go
func NewConsolidationRecoveryService(service *ConsolidationService) (*RecoveryService, error)
```

[Source](../../../sdk/go/exchange/recovery.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="recoveryservice-review"></a>

## *RecoveryService.Review

```go
func (r *RecoveryService) Review(ctx context.Context, after string, maximumRecords int) (out RecoveryReview, err error)
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryservice-recoversubmission"></a>

## *RecoveryService.RecoverSubmission

```go
func (r *RecoveryService) RecoverSubmission(ctx context.Context, operation string, authorize bool) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="recoveryservice-reconcile"></a>

## *RecoveryService.Reconcile

```go
func (r *RecoveryService) Reconcile(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/recovery.go)

<a id="settlementengine"></a>

## SettlementEngine

SettlementEngine borrows a monitor and stores its immutable confirmation
policy. Zero is invalid. Observed eligibility never performs a ledger credit.

```go
type SettlementEngine struct {
	monitor *DepositMonitor
	policy  ConfirmationPolicy
}
```

[Source](../../../sdk/go/exchange/settlement.go)

<a id="newsettlementengine"></a>

## NewSettlementEngine

```go
func NewSettlementEngine(ctx context.Context, monitor *DepositMonitor, policy ConfirmationPolicy) (*SettlementEngine, error)
```

[Source](../../../sdk/go/exchange/settlement.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="settlementengine-advance"></a>

## *SettlementEngine.Advance

```go
func (s *SettlementEngine) Advance(ctx context.Context, maximumRows int) (out SettlementWork, err error)
```

[Source](../../../sdk/go/exchange/settlement.go)

<a id="settlementengine-poll"></a>

## *SettlementEngine.Poll

```go
func (s *SettlementEngine) Poll(ctx context.Context, maximumRows int) ([]SettlementRecord, error)
```

[Source](../../../sdk/go/exchange/settlement.go)

<a id="storageoptions"></a>

## StorageOptions

```go
type StorageOptions struct {
	PageSize, MaximumPageSize, MaximumMaterialized, MaximumPendingEvents, MaximumBatchQueue int
	MaximumInstances, MaximumNodesPerInstance                                               int
	MaximumWalletsPerInstance, MaximumConsumersPerInstance                                  int64 // Zero is unlimited.
	MaximumDatabaseBytes                                                                    int64 // Zero is unlimited.
	MinimumFreeBytes                                                                        *int64
	BusyTimeout                                                                             *time.Duration
	MigrationTimeout, OperationTimeout                                                      time.Duration
	CacheKiB, WarningUsedPercent, CriticalUsedPercent                                       int
	RecordQuotas                                                                            map[string]int64 // Optional capacity policy; copied at construction.
}
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="storagepolicy"></a>

## StoragePolicy

StoragePolicy is immutable and has no default lifetime record ceiling. Zero
selects ordinary approved defaults; infrastructure limits never authorize money.

```go
type StoragePolicy struct{ limits *storeLimits }
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="newstoragepolicy"></a>

## NewStoragePolicy

```go
func NewStoragePolicy(o StorageOptions) (StoragePolicy, error)
```

[Source](../../../sdk/go/exchange/storage_policy.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="storagepolicy-pagesize"></a>

## StoragePolicy.PageSize

```go
func (p StoragePolicy) PageSize() int
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="storagepolicy-maximumpagesize"></a>

## StoragePolicy.MaximumPageSize

```go
func (p StoragePolicy) MaximumPageSize() int
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="storagepolicy-maximummaterialized"></a>

## StoragePolicy.MaximumMaterialized

```go
func (p StoragePolicy) MaximumMaterialized() int
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="storagepolicy-recordquotas"></a>

## StoragePolicy.RecordQuotas

```go
func (p StoragePolicy) RecordQuotas() map[string]int64
```

[Source](../../../sdk/go/exchange/storage_policy.go)

<a id="store"></a>

## Store

Store owns permanent exchange, merchant and event evidence in the accepted
SQLite schema. Copies alias ownership. Zero is closed; explicit Close drains
accepted work. No wallet handle, private key or network service is retained.

```go
type Store struct{ state *storeState }
```

[Source](../../../sdk/go/exchange/store.go)

<a id="openstore"></a>

## OpenStore

OpenStore opens or initializes owned private storage and qualifies exact
historical schema and event barriers. Caller owns Close. This authorizes no
signing, submission, exchange credit, customer withdrawal or merchant refund.

```go
// OpenStore opens or initializes owned private storage and qualifies exact
// historical schema and event barriers. Caller owns Close. This authorizes no
// signing, submission, exchange credit, customer withdrawal or merchant refund.
func OpenStore(ctx context.Context, path string, policy StoragePolicy) (*Store, error)
```

[Source](../../../sdk/go/exchange/store.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="store-policy"></a>

## *Store.Policy

```go
func (s *Store) Policy() StoragePolicy
```

[Source](../../../sdk/go/exchange/store.go)

<a id="store-closed"></a>

## *Store.Closed

```go
func (s *Store) Closed() bool
```

[Source](../../../sdk/go/exchange/store.go)

<a id="store-close"></a>

## *Store.Close

```go
func (s *Store) Close() error
```

[Source](../../../sdk/go/exchange/store.go)

<a id="store-string"></a>

## *Store.String

```go
func (s *Store) String() string
```

[Source](../../../sdk/go/exchange/store.go)

<a id="store-gostring"></a>

## *Store.GoString

```go
func (s *Store) GoString() string
```

[Source](../../../sdk/go/exchange/store.go)

<a id="store-marshaljson"></a>

## *Store.MarshalJSON

```go
func (s *Store) MarshalJSON() ([]byte, error)
```

[Source](../../../sdk/go/exchange/store.go)

<a id="addresspolicy"></a>

## AddressPolicy

AddressPolicy selects native authorization. Classical addresses are excluded.

```go
type AddressPolicy string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="standardpq"></a>

## StandardPQ

```go
const StandardPQ AddressPolicy = "STANDARD_PQ"
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="mercaweave"></a>

## MercaWeave

```go
const MercaWeave AddressPolicy = "MERCAWEAVE"
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocationrequest"></a>

## AllocationRequest

AllocationRequest permanently binds an idempotent assignment request. An empty
customer creates a pool entry; only an explicit customer assignment releases it.

```go
type AllocationRequest struct {
	ID, Alias, Customer, NodeID string
	Policy                      AddressPolicy
	Rotate, UsePreallocated     bool
}
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation"></a>

## Allocation

Allocation is a copied durable record. Sensitive address/customer contents are
redacted by formatting. A pool address cannot be released through Address.

```go
type Allocation struct {
	id, alias, customer, label, state, genesis, address, script, groups, backup string
	policy                                                                      AddressPolicy
}
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-id"></a>

## Allocation.ID

```go
func (a Allocation) ID() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-alias"></a>

## Allocation.Alias

```go
func (a Allocation) Alias() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-customer"></a>

## Allocation.Customer

```go
func (a Allocation) Customer() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-state"></a>

## Allocation.State

```go
func (a Allocation) State() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-policy"></a>

## Allocation.Policy

```go
func (a Allocation) Policy() AddressPolicy
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-label"></a>

## Allocation.Label

```go
func (a Allocation) Label() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-address"></a>

## Allocation.Address

```go
func (a Allocation) Address() (string, error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-groupinfo"></a>

## Allocation.GroupInfo

```go
func (a Allocation) GroupInfo() (any, error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-backupevidence"></a>

## Allocation.BackupEvidence

```go
func (a Allocation) BackupEvidence() (any, error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-string"></a>

## Allocation.String

```go
func (a Allocation) String() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="allocation-gostring"></a>

## Allocation.GoString

```go
func (a Allocation) GoString() string
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-allocation"></a>

## *Store.Allocation

```go
func (s *Store) Allocation(ctx context.Context, instance, request string) (Allocation, bool, error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-customerallocation"></a>

## *Store.CustomerAllocation

```go
func (s *Store) CustomerAllocation(ctx context.Context, instance, customer string) (Allocation, bool, error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-preallocationrequest"></a>

## *Store.PreallocationRequest

```go
func (s *Store) PreallocationRequest(ctx context.Context, instance, request string, details any) error
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-reserveallocation"></a>

## *Store.ReserveAllocation

ReserveAllocation commits identity before issuance. New is false for every
replay, including an interrupted issuance; a replay never authorizes another key.

```go
// ReserveAllocation commits identity before issuance. New is false for every
// replay, including an interrupted issuance; a replay never authorizes another key.
func (s *Store) ReserveAllocation(ctx context.Context, instance string, request AllocationRequest, label string) (result Allocation, new bool, err error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-associateallocation"></a>

## *Store.AssociateAllocation

```go
func (s *Store) AssociateAllocation(ctx context.Context, instance, id string, address addresses.Address, groups any) error
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-planallocationbackup"></a>

## *Store.PlanAllocationBackup

```go
func (s *Store) PlanAllocationBackup(ctx context.Context, instance, id string, plan any) error
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-finishallocation"></a>

## *Store.FinishAllocation

FinishAllocation records controller-verified backup evidence. This low-level
transition alone cannot establish current wallet or exchange financial readiness.

```go
// FinishAllocation records controller-verified backup evidence. This low-level
// transition alone cannot establish current wallet or exchange financial readiness.
func (s *Store) FinishAllocation(ctx context.Context, instance, id string, backup any) error
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="assignedscript"></a>

## AssignedScript

```go
type AssignedScript struct{ AllocationID, Customer, Script, State string }
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-assignedscripts"></a>

## *Store.AssignedScripts

```go
func (s *Store) AssignedScripts(ctx context.Context, instance, alias string) (out []AssignedScript, err error)
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="store-protectinternaldestination"></a>

## *Store.ProtectInternalDestination

ProtectInternalDestination permanently separates an explicitly registered
treasury anchor from customer deposits. Controllers must independently recheck
current Core ownership before calling this storage transition.

```go
// ProtectInternalDestination permanently separates an explicitly registered
// treasury anchor from customer deposits. Controllers must independently recheck
// current Core ownership before calling this storage transition.
func (s *Store) ProtectInternalDestination(ctx context.Context, instance, alias string, destination addresses.Address) error
```

[Source](../../../sdk/go/exchange/store_allocations.go)

<a id="coreauditstate"></a>

## CoreAuditState

CoreAuditState compares durable source transaction identities with normalized
Core wallet history. Complete is local audit coverage, not wallet readiness.

```go
type CoreAuditState struct {
	Phase, Cursor                         string
	Unexpected, Missing, Unknown, Pending int64
	Complete                              bool
	Samples                               map[string][]string
}
```

[Source](../../../sdk/go/exchange/store_audit.go)

<a id="store-advancecoreaudit"></a>

## *Store.AdvanceCoreAudit

```go
func (s *Store) AdvanceCoreAudit(ctx context.Context, instance, alias string, maximumRows int) (out CoreAuditState, err error)
```

[Source](../../../sdk/go/exchange/store_audit.go)

<a id="accountingevidence"></a>

## AccountingEvidence

AccountingEvidence fences a report to the exact source and history revisions
independently observed by the controller. Nil can record only an unready report.

```go
type AccountingEvidence struct{ SourceRevision, HistoryRevision int64 }
```

[Source](../../../sdk/go/exchange/store_audit.go)

<a id="store-recordaccountingreport"></a>

## *Store.RecordAccountingReport

```go
func (s *Store) RecordAccountingReport(ctx context.Context, instance, alias string, report any, evidence *AccountingEvidence) error
```

[Source](../../../sdk/go/exchange/store_audit.go)

<a id="store-bindbatchpolicy"></a>

## *Store.BindBatchPolicy

```go
func (s *Store) BindBatchPolicy(ctx context.Context, instance string, policy any) error
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-revisebatchpolicy"></a>

## *Store.ReviseBatchPolicy

```go
func (s *Store) ReviseBatchPolicy(ctx context.Context, instance, node, operation string, expected, policy any) error
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-enqueuebatch"></a>

## *Store.EnqueueBatch

```go
func (s *Store) EnqueueBatch(ctx context.Context, instance, operation string, urgent bool) error
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="queuedwithdrawal"></a>

## QueuedWithdrawal

```go
type QueuedWithdrawal struct {
	OperationID string
	Urgent      bool
	CreatedAt   int64
}
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-queuedbatches"></a>

## *Store.QueuedBatches

```go
func (s *Store) QueuedBatches(ctx context.Context, instance, alias string) (out []QueuedWithdrawal, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-verifybatchmembership"></a>

## *Store.VerifyBatchMembership

```go
func (s *Store) VerifyBatchMembership(ctx context.Context, instance, batch string, approved any) (out []WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-createbatch"></a>

## *Store.CreateBatch

```go
func (s *Store) CreateBatch(ctx context.Context, instance, batch, alias string, details, approved any, memberDigests map[string]string) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-recordbatchselection"></a>

## *Store.RecordBatchSelection

```go
func (s *Store) RecordBatchSelection(ctx context.Context, instance, batch string, evidence any) error
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-memberbatch"></a>

## *Store.MemberBatch

```go
func (s *Store) MemberBatch(ctx context.Context, instance, operation string) (out string, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-batchselection"></a>

## *Store.BatchSelection

```go
func (s *Store) BatchSelection(ctx context.Context, instance, batch string) (out any, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-batchmemberrows"></a>

## *Store.BatchMemberRows

```go
func (s *Store) BatchMemberRows(ctx context.Context, instance, batch string) (out []WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_batches.go)

<a id="store-bindmonitor"></a>

## *Store.BindMonitor

```go
func (s *Store) BindMonitor(ctx context.Context, instance, alias string, policy any) error
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="monitorstate"></a>

## MonitorState

```go
type MonitorState struct{ Status, Tip, ScanDigest, ScanAfter string }
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="store-monitor"></a>

## *Store.Monitor

```go
func (s *Store) Monitor(ctx context.Context, instance, alias string) (result MonitorState, err error)
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="store-updatemonitor"></a>

## *Store.UpdateMonitor

```go
func (s *Store) UpdateMonitor(ctx context.Context, instance, alias string, state MonitorState) error
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="store-recognizedeposit"></a>

## *Store.RecognizeDeposit

```go
func (s *Store) RecognizeDeposit(ctx context.Context, instance, alias, allocation string, deposit Deposit) error
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="store-deposits"></a>

## *Store.Deposits

```go
func (s *Store) Deposits(ctx context.Context, instance, alias, txid string) (out []Deposit, err error)
```

[Source](../../../sdk/go/exchange/store_deposits.go)

<a id="accountingevent"></a>

## AccountingEvent

AccountingEvent is permanent delivery evidence. Payload returns a fresh exact
snapshot. Replay is at least once; delivery never authorizes financial action.

```go
type AccountingEvent struct {
	ID       string
	Sequence int64
	Kind     string
	Replay   bool
	payload  string
}
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="accountingevent-payload"></a>

## AccountingEvent.Payload

```go
func (e AccountingEvent) Payload() (any, error)
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="accountingevent-string"></a>

## AccountingEvent.String

```go
func (e AccountingEvent) String() string
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="accountingevent-gostring"></a>

## AccountingEvent.GoString

```go
func (e AccountingEvent) GoString() string
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="store-subscribeaccounting"></a>

## *Store.SubscribeAccounting

```go
func (s *Store) SubscribeAccounting(ctx context.Context, instance, consumer string) error
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="store-accountingevents"></a>

## *Store.AccountingEvents

```go
func (s *Store) AccountingEvents(ctx context.Context, instance, consumer string, limit int) (out []AccountingEvent, err error)
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="store-acknowledgeaccounting"></a>

## *Store.AcknowledgeAccounting

```go
func (s *Store) AcknowledgeAccounting(ctx context.Context, instance, consumer, event string) error
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="store-acknowledgeaccountingbatch"></a>

## *Store.AcknowledgeAccountingBatch

```go
func (s *Store) AcknowledgeAccountingBatch(ctx context.Context, instance, consumer string, events []string) error
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="store-depositevents"></a>

## *Store.DepositEvents

DepositEvents returns a bounded union of unacknowledged and pending replay
events. Permanent positions define ordering; duplicate deliveries share identity.

```go
// DepositEvents returns a bounded union of unacknowledged and pending replay
// events. Permanent positions define ordering; duplicate deliveries share identity.
func (s *Store) DepositEvents(ctx context.Context, instance string, limit int) (out []AccountingEvent, err error)
```

[Source](../../../sdk/go/exchange/store_events.go)

<a id="financialrecord"></a>

## FinancialRecord

FinancialRecord is immutable durable accounting evidence. No receipt proves
chain finality or independently authorizes another financial operation.

```go
type FinancialRecord struct {
	id, alias, kind, state, details, receipt, txid string
	fee, charge                                    amounts.Amount
}
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-id"></a>

## FinancialRecord.ID

```go
func (r FinancialRecord) ID() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-alias"></a>

## FinancialRecord.Alias

```go
func (r FinancialRecord) Alias() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-kind"></a>

## FinancialRecord.Kind

```go
func (r FinancialRecord) Kind() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-state"></a>

## FinancialRecord.State

```go
func (r FinancialRecord) State() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-txid"></a>

## FinancialRecord.TxID

```go
func (r FinancialRecord) TxID() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-networkfee"></a>

## FinancialRecord.NetworkFee

```go
func (r FinancialRecord) NetworkFee() amounts.Amount
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-customercharge"></a>

## FinancialRecord.CustomerCharge

```go
func (r FinancialRecord) CustomerCharge() amounts.Amount
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-details"></a>

## FinancialRecord.Details

```go
func (r FinancialRecord) Details() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-receipt"></a>

## FinancialRecord.Receipt

```go
func (r FinancialRecord) Receipt() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-string"></a>

## FinancialRecord.String

```go
func (r FinancialRecord) String() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="financialrecord-gostring"></a>

## FinancialRecord.GoString

```go
func (r FinancialRecord) GoString() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-financialoperation"></a>

## *Store.FinancialOperation

```go
func (s *Store) FinancialOperation(ctx context.Context, instance, operation string) (out FinancialRecord, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-financialoperations"></a>

## *Store.FinancialOperations

```go
func (s *Store) FinancialOperations(ctx context.Context, instance, alias string) (out []FinancialRecord, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-recordfinancialoperation"></a>

## *Store.RecordFinancialOperation

```go
func (s *Store) RecordFinancialOperation(ctx context.Context, instance, alias, operation, kind string, details any, customerCharge amounts.Amount) (out FinancialRecord, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="accountinggate"></a>

## AccountingGate

```go
type AccountingGate struct {
	Status string
	report string
}
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="accountinggate-report"></a>

## AccountingGate.Report

```go
func (g AccountingGate) Report() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="accountinggate-string"></a>

## AccountingGate.String

```go
func (g AccountingGate) String() string
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-accountinggate"></a>

## *Store.AccountingGate

```go
func (s *Store) AccountingGate(ctx context.Context, instance, alias string) (out AccountingGate, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-financialholdexists"></a>

## *Store.FinancialHoldExists

```go
func (s *Store) FinancialHoldExists(ctx context.Context, instance, alias string) (out bool, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-creditrequest"></a>

## *Store.CreditRequest

CreditRequest permanently deduplicates the deposit identity across operation
aliases. It records an external ledger request, never an executed customer credit.

```go
// CreditRequest permanently deduplicates the deposit identity across operation
// aliases. It records an external ledger request, never an executed customer credit.
func (s *Store) CreditRequest(ctx context.Context, instance, alias, operation string, deposit Deposit, details any) (out FinancialRecord, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="ledgerreceipt"></a>

## LedgerReceipt

LedgerReceipt describes an external effect already executed. Recording it is
independent of current network readiness so a lost connection cannot lose an
actual customer ledger effect. Unready effects remain under reconciliation.

```go
type LedgerReceipt struct {
	ID     string
	Amount amounts.Amount
}
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-financialreceipt"></a>

## *Store.FinancialReceipt

```go
func (s *Store) FinancialReceipt(ctx context.Context, instance, operation string, receipt LedgerReceipt, reconciliationReady bool) (out FinancialRecord, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="store-financialreversalreceipt"></a>

## *Store.FinancialReversalReceipt

```go
func (s *Store) FinancialReversalReceipt(ctx context.Context, instance, operation string, receipt LedgerReceipt) (out FinancialRecord, err error)
```

[Source](../../../sdk/go/exchange/store_financial.go)

<a id="historysnapshot"></a>

## HistorySnapshot

```go
type HistorySnapshot struct {
	Revision, Known int64
	value           string
}
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historysnapshot-value"></a>

## HistorySnapshot.Value

```go
func (h HistorySnapshot) Value() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historysnapshot-string"></a>

## HistorySnapshot.String

```go
func (h HistorySnapshot) String() string
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historysnapshot-gostring"></a>

## HistorySnapshot.GoString

```go
func (h HistorySnapshot) GoString() string
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-beginhistory"></a>

## *Store.BeginHistory

```go
func (s *Store) BeginHistory(ctx context.Context, instance, alias string) error
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historystate"></a>

## *Store.HistoryState

```go
func (s *Store) HistoryState(ctx context.Context, instance, alias string) (out HistorySnapshot, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historytarget"></a>

## *Store.HistoryTarget

```go
func (s *Store) HistoryTarget(ctx context.Context, instance, alias string) (out int64, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historylease"></a>

## HistoryLease

HistoryLease fences only read-only monitoring work. Expiry never applies to
financial operation claims, signing, reservations or ambiguous submissions.

```go
type HistoryLease struct{ token string }
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historylease-token"></a>

## HistoryLease.Token

```go
func (h HistoryLease) Token() string
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historylease-string"></a>

## HistoryLease.String

```go
func (h HistoryLease) String() string
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historylease-gostring"></a>

## HistoryLease.GoString

```go
func (h HistoryLease) GoString() string
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historyclaim"></a>

## *Store.HistoryClaim

```go
func (s *Store) HistoryClaim(ctx context.Context, instance, alias string, seconds int64) (out HistoryLease, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historyrelease"></a>

## *Store.HistoryRelease

```go
func (s *Store) HistoryRelease(ctx context.Context, instance, alias string, lease HistoryLease) error
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historysave"></a>

## *Store.HistorySave

```go
func (s *Store) HistorySave(ctx context.Context, instance, alias string, lease HistoryLease, revision int64, value any) error
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historycontains"></a>

## *Store.HistoryContains

```go
func (s *Store) HistoryContains(ctx context.Context, instance, alias, txid string) (out bool, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historypageoptions"></a>

## HistoryPageOptions

```go
type HistoryPageOptions struct {
	Kind        string
	AfterTxID   string
	AfterHeight int64
	Limit       int
	Ancestor    *int64
}
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historypagerecord"></a>

## HistoryPageRecord

```go
type HistoryPageRecord struct {
	TxID   string
	Height int64
}
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historypage"></a>

## *Store.HistoryPage

```go
func (s *Store) HistoryPage(ctx context.Context, instance, alias string, options HistoryPageOptions) (out []HistoryPageRecord, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="historyoutput"></a>

## HistoryOutput

```go
type HistoryOutput struct {
	Vout     uint32
	Amount   amounts.Amount
	Script   string
	Coinbase bool
}
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historyobserve"></a>

## *Store.HistoryObserve

```go
func (s *Store) HistoryObserve(ctx context.Context, instance, alias string, lease HistoryLease, txid string, observation DepositObservation, blockHeight *int64, watch bool, outputs []HistoryOutput) error
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historymatchaddresses"></a>

## *Store.HistoryMatchAddresses

```go
func (s *Store) HistoryMatchAddresses(ctx context.Context, instance, alias string, lease HistoryLease, limit int, height int64) (out bool, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-historyready"></a>

## *Store.HistoryReady

```go
func (s *Store) HistoryReady(ctx context.Context, instance, alias string, coreCount int64) (out bool, err error)
```

[Source](../../../sdk/go/exchange/store_history.go)

<a id="store-recordoperation"></a>

## *Store.RecordOperation

```go
func (s *Store) RecordOperation(ctx context.Context, instance, node, operation, kind string, details any) (Operation, error)
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="store-operation"></a>

## *Store.Operation

```go
func (s *Store) Operation(ctx context.Context, instance, operation string) (Operation, bool, error)
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="store-claim"></a>

## *Store.Claim

Claim permanently acquires one local configuration/observation operation.
Local claims do not authorize arbitrary financial RPC execution or spending.

```go
// Claim permanently acquires one local configuration/observation operation.
// Local claims do not authorize arbitrary financial RPC execution or spending.
func (s *Store) Claim(ctx context.Context, instance, operation string) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="store-suspend"></a>

## *Store.Suspend

```go
func (s *Store) Suspend(ctx context.Context, instance string, claim OperationClaim) error
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="store-completelocal"></a>

## *Store.CompleteLocal

```go
func (s *Store) CompleteLocal(ctx context.Context, instance string, claim OperationClaim) error
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="historyrecord"></a>

## HistoryRecord

```go
type HistoryRecord struct {
	Previous, Current string
	PreviousPresent   bool
	Timestamp         int64
}
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="store-history"></a>

## *Store.History

```go
func (s *Store) History(ctx context.Context, instance, operation string) ([]HistoryRecord, error)
```

[Source](../../../sdk/go/exchange/store_operations.go)

<a id="pagekind"></a>

## PageKind

```go
type PageKind string
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="walletbindings"></a>

## WalletBindings

```go
const WalletBindings PageKind = "wallet_bindings"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="accountingconsumers"></a>

## AccountingConsumers

```go
const AccountingConsumers PageKind = "accounting_consumers"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="operations"></a>

## Operations

```go
const Operations PageKind = "operations"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="allocations"></a>

## Allocations

```go
const Allocations PageKind = "allocations"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="deposits"></a>

## Deposits

```go
const Deposits PageKind = "deposits"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="financialoperations"></a>

## FinancialOperations

```go
const FinancialOperations PageKind = "financial_operations"
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="pagecursor"></a>

## PageCursor

PageCursor resumes an indexed scan; zero is before the first row. Index is used
only for deposit outpoints. Multi-page exports do not prove financial readiness.

```go
type PageCursor struct {
	Present bool
	Key     string
	Index   int64
}
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="pageoptions"></a>

## PageOptions

```go
type PageOptions struct {
	After PageCursor
	Limit int
}
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="pagerecord"></a>

## PageRecord

```go
type PageRecord struct {
	Values map[string]any
	Cursor PageCursor
}
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="store-page"></a>

## *Store.Page

Page returns bounded copied SQL values using a closed catalogue of indexed
read-only views. It never accepts application SQL or changes durable state.

```go
// Page returns bounded copied SQL values using a closed catalogue of indexed
// read-only views. It never accepts application SQL or changes durable state.
func (s *Store) Page(ctx context.Context, kind PageKind, instance, alias string, options PageOptions) ([]PageRecord, error)
```

[Source](../../../sdk/go/exchange/store_pages.go)

<a id="store-bindinstance"></a>

## *Store.BindInstance

```go
func (s *Store) BindInstance(ctx context.Context, identity Identity) error
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="store-bindnode"></a>

## *Store.BindNode

```go
func (s *Store) BindNode(ctx context.Context, instance string, node NodeBinding) error
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="walletregistration"></a>

## WalletRegistration

```go
type WalletRegistration struct {
	Alias, NodeID, Wallet, Anchor, Custody string
	Roles                                  []string
}
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="walletbinding"></a>

## WalletBinding

```go
type WalletBinding struct {
	Alias, NodeID, Wallet, Anchor, Custody string
	Roles                                  []string
	Backup                                 any
}
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="store-bindwallet"></a>

## *Store.BindWallet

```go
func (s *Store) BindWallet(ctx context.Context, instance string, binding WalletRegistration) error
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="store-wallets"></a>

## *Store.Wallets

```go
func (s *Store) Wallets(ctx context.Context, instance, alias string) ([]WalletBinding, error)
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="store-recordbackup"></a>

## *Store.RecordBackup

RecordBackup stores verification evidence supplied by the approved backup
controller. Recording an arbitrary object alone never enables financial readiness.

```go
// RecordBackup stores verification evidence supplied by the approved backup
// controller. Recording an arbitrary object alone never enables financial readiness.
func (s *Store) RecordBackup(ctx context.Context, instance, alias string, evidence any) error
```

[Source](../../../sdk/go/exchange/store_registration.go)

<a id="settlementwork"></a>

## SettlementWork

```go
type SettlementWork struct {
	Phase                   string
	After                   PageCursor
	Pending                 int64
	NoticePending, Complete bool
	Processed               int
}
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-beginsettlementwork"></a>

## *Store.BeginSettlementWork

```go
func (s *Store) BeginSettlementWork(ctx context.Context, instance, alias string) error
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-settlementworkstate"></a>

## *Store.SettlementWorkState

```go
func (s *Store) SettlementWorkState(ctx context.Context, instance, alias string) (out SettlementWork, err error)
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-bindsettlementpolicy"></a>

## *Store.BindSettlementPolicy

```go
func (s *Store) BindSettlementPolicy(ctx context.Context, instance, alias string, policy ConfirmationPolicy) error
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-advancesettlementwork"></a>

## *Store.AdvanceSettlementWork

AdvanceSettlementWork applies a bounded persisted work queue using the bound
confirmation policy. It never credits an external ledger. All rows and cursor
changes commit together; stale or incomplete monitor evidence fails closed.

```go
// AdvanceSettlementWork applies a bounded persisted work queue using the bound
// confirmation policy. It never credits an external ledger. All rows and cursor
// changes commit together; stale or incomplete monitor evidence fails closed.
func (s *Store) AdvanceSettlementWork(ctx context.Context, instance, alias, tip string, maximumRows int, policy ConfirmationPolicy) (out SettlementWork, err error)
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-suspendsettlements"></a>

## *Store.SuspendSettlements

```go
func (s *Store) SuspendSettlements(ctx context.Context, instance, alias string) error
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-flushsettlementnotice"></a>

## *Store.FlushSettlementNotice

```go
func (s *Store) FlushSettlementNotice(ctx context.Context, instance, alias string) error
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="settlementrecord"></a>

## SettlementRecord

SettlementRecord retains canonical exact evaluation plus observed tip. Value
returns a fresh snapshot; a wallet or queue hold overlays ineligibility.

```go
type SettlementRecord struct {
	value string
	tip   string
	held  bool
}
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="settlementrecord-value"></a>

## SettlementRecord.Value

```go
func (r SettlementRecord) Value() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="settlementrecord-eligible"></a>

## SettlementRecord.Eligible

```go
func (r SettlementRecord) Eligible() bool
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="settlementrecord-string"></a>

## SettlementRecord.String

```go
func (r SettlementRecord) String() string
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="settlementrecord-gostring"></a>

## SettlementRecord.GoString

```go
func (r SettlementRecord) GoString() string
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-settlement"></a>

## *Store.Settlement

```go
func (s *Store) Settlement(ctx context.Context, instance, alias, txid string, vout uint32) (out SettlementRecord, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="store-settlements"></a>

## *Store.Settlements

Settlements is a bounded convenience. Scalable callers use indexed Deposits
pages and point Settlement reads instead of allocating lifetime history.

```go
// Settlements is a bounded convenience. Scalable callers use indexed Deposits
// pages and point Settlement reads instead of allocating lifetime history.
func (s *Store) Settlements(ctx context.Context, instance, alias string) (out []SettlementRecord, err error)
```

[Source](../../../sdk/go/exchange/store_settlement.go)

<a id="storagestatus"></a>

## StorageStatus

```go
type StorageStatus struct {
	SchemaVersion                                                                                 int
	Status                                                                                        string
	DatabaseBytes, FreeDatabaseBytes, ConfiguredMaximumBytes, SQLiteMaximumBytes                  int64
	FilesystemFreeBytes                                                                           uint64
	UsedPercent                                                                                   uint64
	RecordCounts                                                                                  map[string]int64
	RecordQuotaUsedPercent                                                                        map[string]uint64
	UnacknowledgedEvents                                                                          int64
	Transactions, FailedTransactions, LastTransactionMicroseconds, MaximumTransactionMicroseconds uint64
	PageSize, MaximumPageSize, MaximumMaterialized, CacheKiB                                      int
	Retention                                                                                     string
}
```

[Source](../../../sdk/go/exchange/store_status.go)

<a id="store-storagestatus"></a>

## *Store.StorageStatus

```go
func (s *Store) StorageStatus(ctx context.Context) (StorageStatus, error)
```

[Source](../../../sdk/go/exchange/store_status.go)

<a id="store-authorizeinternaltransfer"></a>

## *Store.AuthorizeInternalTransfer

```go
func (s *Store) AuthorizeInternalTransfer(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="store-consolidationdeadline"></a>

## *Store.ConsolidationDeadline

```go
func (s *Store) ConsolidationDeadline(ctx context.Context, instance, alias string) (out int64, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="store-dueconsolidations"></a>

## *Store.DueConsolidations

```go
func (s *Store) DueConsolidations(ctx context.Context, instance, alias string, now int64, limit int) (out []string, err error)
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="recipientreceipt"></a>

## RecipientReceipt

RecipientReceipt is positive chain/mempool output evidence independently
verified by a controller. It never infers the recipient from transaction inputs.

```go
type RecipientReceipt struct {
	TxID, Tip, Script, BlockHash string
	Vout                         uint32
	Amount                       amounts.Amount
	Confirmations                int64
}
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="store-observeinternalreceipt"></a>

## *Store.ObserveInternalReceipt

```go
func (s *Store) ObserveInternalReceipt(ctx context.Context, instance string, claim OperationClaim, receipt RecipientReceipt) error
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="store-authorizetreasury"></a>

## *Store.AuthorizeTreasury

```go
func (s *Store) AuthorizeTreasury(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="store-recordtreasuryreceipt"></a>

## *Store.RecordTreasuryReceipt

```go
func (s *Store) RecordTreasuryReceipt(ctx context.Context, instance string, claim OperationClaim, receipt RecipientReceipt) error
```

[Source](../../../sdk/go/exchange/store_treasury.go)

<a id="withdrawalrecord"></a>

## WithdrawalRecord

WithdrawalRecord retains original immutable approval and signing/submission
artifacts across holds, restart and worker fencing. Accessors return copies.

```go
type WithdrawalRecord struct {
	operation, approved, state, owner, inputs, raw, mapping, txid, wtxid, submission string
	reserved                                                                         int64
	fee                                                                              *int64
	change                                                                           *int64
}
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-operationid"></a>

## WithdrawalRecord.OperationID

```go
func (w WithdrawalRecord) OperationID() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-state"></a>

## WithdrawalRecord.State

```go
func (w WithdrawalRecord) State() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-approved"></a>

## WithdrawalRecord.Approved

```go
func (w WithdrawalRecord) Approved() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-inputs"></a>

## WithdrawalRecord.Inputs

```go
func (w WithdrawalRecord) Inputs() (any, error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-mapping"></a>

## WithdrawalRecord.Mapping

```go
func (w WithdrawalRecord) Mapping() (any, error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-signedorconstructedbytes"></a>

## WithdrawalRecord.SignedOrConstructedBytes

```go
func (w WithdrawalRecord) SignedOrConstructedBytes() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-txid"></a>

## WithdrawalRecord.TxID

```go
func (w WithdrawalRecord) TxID() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-witnesstxid"></a>

## WithdrawalRecord.WitnessTxID

```go
func (w WithdrawalRecord) WitnessTxID() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-submissionoperationid"></a>

## WithdrawalRecord.SubmissionOperationID

```go
func (w WithdrawalRecord) SubmissionOperationID() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-reservedunits"></a>

## WithdrawalRecord.ReservedUnits

```go
func (w WithdrawalRecord) ReservedUnits() int64
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-networkfee"></a>

## WithdrawalRecord.NetworkFee

```go
func (w WithdrawalRecord) NetworkFee() (amounts.Amount, bool, error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-changeposition"></a>

## WithdrawalRecord.ChangePosition

```go
func (w WithdrawalRecord) ChangePosition() (int64, bool)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-string"></a>

## WithdrawalRecord.String

```go
func (w WithdrawalRecord) String() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalrecord-gostring"></a>

## WithdrawalRecord.GoString

```go
func (w WithdrawalRecord) GoString() string
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-withdrawal"></a>

## *Store.Withdrawal

```go
func (s *Store) Withdrawal(ctx context.Context, instance, operation string) (out WithdrawalRecord, found bool, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-bindwithdrawalsettings"></a>

## *Store.BindWithdrawalSettings

```go
func (s *Store) BindWithdrawalSettings(ctx context.Context, instance string, settings any) error
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-authorizewithdrawal"></a>

## *Store.AuthorizeWithdrawal

AuthorizeWithdrawal records a controller-approved immutable intent. This
storage transition dispatches no RPC and cannot bypass the typed spending gates.

```go
// AuthorizeWithdrawal records a controller-approved immutable intent. This
// storage transition dispatches no RPC and cannot bypass the typed spending gates.
func (s *Store) AuthorizeWithdrawal(ctx context.Context, instance, operation string, approved any) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-claimwithdrawal"></a>

## *Store.ClaimWithdrawal

```go
func (s *Store) ClaimWithdrawal(ctx context.Context, instance, operation string) (claim OperationClaim, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="inputcandidate"></a>

## InputCandidate

InputCandidate contains independently verified spendable previous-output
evidence. Storage enforces uniqueness and ownership of the financial claim;
controllers still verify current Core eligibility before construction/signing.

```go
type InputCandidate struct {
	TxID   string
	Vout   uint32
	Amount amounts.Amount
	Script string
}
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-unreservedcandidates"></a>

## *Store.UnreservedCandidates

```go
func (s *Store) UnreservedCandidates(ctx context.Context, genesis string, candidates []InputCandidate) (out []InputCandidate, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-reservewithdrawal"></a>

## *Store.ReserveWithdrawal

```go
func (s *Store) ReserveWithdrawal(ctx context.Context, instance string, claim OperationClaim, candidates []InputCandidate, required, aggregateLimit amounts.Amount) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-reserveexactinputs"></a>

## *Store.ReserveExactInputs

```go
func (s *Store) ReserveExactInputs(ctx context.Context, instance string, claim OperationClaim, candidates []InputCandidate, aggregateLimit amounts.Amount) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="withdrawalupdate"></a>

## WithdrawalUpdate

WithdrawalUpdate has a closed field set. Nil retains prior evidence. Complete
original signed bytes cannot be replaced after SIGNED, including during recovery.

```go
type WithdrawalUpdate struct {
	Raw, TxID, WitnessTxID, Submission *string
	Fee                                *amounts.Amount
	ChangePosition                     *int64
	Mapping                            any
}
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-transitionwithdrawal"></a>

## *Store.TransitionWithdrawal

```go
func (s *Store) TransitionWithdrawal(ctx context.Context, instance string, claim OperationClaim, expected []string, current string, update WithdrawalUpdate) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-holdwithdrawal"></a>

## *Store.HoldWithdrawal

```go
func (s *Store) HoldWithdrawal(ctx context.Context, instance string, claim OperationClaim) error
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-recoversubmissionclaim"></a>

## *Store.RecoverSubmissionClaim

RecoverSubmissionClaim rotates worker ownership into reconciliation only. It
never expires a claim, releases inputs or authorizes rebroadcast/reconstruction.

```go
// RecoverSubmissionClaim rotates worker ownership into reconciliation only. It
// never expires a claim, releases inputs or authorizes rebroadcast/reconstruction.
func (s *Store) RecoverSubmissionClaim(ctx context.Context, instance string, observed WithdrawalRecord) (claim OperationClaim, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-confirmwithdrawalobservation"></a>

## *Store.ConfirmWithdrawalObservation

ConfirmWithdrawalObservation releases an accounting epoch after controllers
independently reverify the unchanged original signed submission on Core.

```go
// ConfirmWithdrawalObservation releases an accounting epoch after controllers
// independently reverify the unchanged original signed submission on Core.
func (s *Store) ConfirmWithdrawalObservation(ctx context.Context, instance string, claim OperationClaim, state string) (out WithdrawalRecord, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-cancelwithdrawal"></a>

## *Store.CancelWithdrawal

```go
func (s *Store) CancelWithdrawal(ctx context.Context, instance string, claim OperationClaim) error
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="recoveryrecord"></a>

## RecoveryRecord

RecoveryRecord is a bounded review, never evidence that an uncertain submission
failed. Claim rotation requires the complete observed original withdrawal.

```go
type RecoveryRecord struct {
	OperationID, Kind, FinancialState, ExecutionState, TxID              string
	SubmissionEvidencePresent, SignedArtifactPresent, WorkerClaimPresent bool
	ReservedUnits                                                        int64
}
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="recoverypage"></a>

## RecoveryPage

```go
type RecoveryPage struct {
	Records   []RecoveryRecord
	NextAfter string
}
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="store-recoverypage"></a>

## *Store.RecoveryPage

```go
func (s *Store) RecoveryPage(ctx context.Context, instance, alias, after string, limit int) (out RecoveryPage, err error)
```

[Source](../../../sdk/go/exchange/store_withdrawals.go)

<a id="treasuryoptions"></a>

## TreasuryOptions

```go
type TreasuryOptions struct {
	WithdrawalOptions   WithdrawalOptions
	CustodyVerifier     *ConfiguredOfflineVerifier
	AllowedDestinations []addresses.Address
	LiquidityPolicy     LiquidityPolicy
}
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice"></a>

## TreasuryService

TreasuryService owns no cold wallet RPC/key handle. It borrows only the online
registry and immutable public custody pins. OfflineCoreSigner runs separately;
portable public requests and signed PSBT artifacts cross the custody boundary.

```go
type TreasuryService struct {
	*WithdrawalService
	verifier  *ConfiguredOfflineVerifier
	allowed   []addresses.Address
	liquidity *LiquidityMonitor
}
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="newtreasuryservice"></a>

## NewTreasuryService

```go
func NewTreasuryService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, options TreasuryOptions) (*TreasuryService, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="treasuryservice-registercustody"></a>

## *TreasuryService.RegisterCustody

```go
func (s *TreasuryService) RegisterCustody(ctx context.Context, manifest OfflineCustodyManifest, authorize bool) error
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryauthorization"></a>

## TreasuryAuthorization

```go
type TreasuryAuthorization struct {
	OperationID, CustodyID string
	Destination            addresses.Address
	Amount                 amounts.Amount
	FeeLimits              amounts.FeeLimits
	ApprovalEvidence       any
	Authorize              bool
}
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-authorize"></a>

## *TreasuryService.Authorize

```go
func (s *TreasuryService) Authorize(ctx context.Context, request TreasuryAuthorization) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="replenishmentrequest"></a>

## ReplenishmentRequest

```go
type ReplenishmentRequest struct {
	OperationID, CustodyID string
	Amount                 amounts.Amount
	FeeLimits              amounts.FeeLimits
	ApprovalEvidence       any
	Authorize              bool
}
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-requestreplenishment"></a>

## *TreasuryService.RequestReplenishment

```go
func (s *TreasuryService) RequestReplenishment(ctx context.Context, request ReplenishmentRequest) (TreasuryEnvelope, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-claimreplenishment"></a>

## *TreasuryService.ClaimReplenishment

```go
func (s *TreasuryService) ClaimReplenishment(ctx context.Context, operation string) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-importreplenishment"></a>

## *TreasuryService.ImportReplenishment

```go
func (s *TreasuryService) ImportReplenishment(ctx context.Context, claim OperationClaim, envelope TreasuryEnvelope, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-broadcast"></a>

## *TreasuryService.Broadcast

```go
func (s *TreasuryService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-broadcastreplenishment"></a>

## *TreasuryService.BroadcastReplenishment

```go
func (s *TreasuryService) BroadcastReplenishment(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-reconcile"></a>

## *TreasuryService.Reconcile

```go
func (s *TreasuryService) Reconcile(ctx context.Context, claim OperationClaim) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryservice-recoverreplenishment"></a>

## *TreasuryService.RecoverReplenishment

```go
func (s *TreasuryService) RecoverReplenishment(ctx context.Context, operation string, authorize bool) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/treasury.go)

<a id="treasuryenvelope"></a>

## TreasuryEnvelope

TreasuryEnvelope is an immutable bounded portable public intent or signed PSBT
handoff. Zero is invalid. Parsing an envelope grants no financial authority.

```go
type TreasuryEnvelope struct{ record string }
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="newtreasuryenvelope"></a>

## NewTreasuryEnvelope

```go
func NewTreasuryEnvelope(value map[string]any) (TreasuryEnvelope, error)
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="parsetreasuryenvelope"></a>

## ParseTreasuryEnvelope

```go
func ParseTreasuryEnvelope(raw []byte) (TreasuryEnvelope, error)
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="treasuryenvelope-record"></a>

## TreasuryEnvelope.Record

```go
func (e TreasuryEnvelope) Record() (map[string]any, error)
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="treasuryenvelope-json"></a>

## TreasuryEnvelope.JSON

```go
func (e TreasuryEnvelope) JSON() []byte
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="treasuryenvelope-string"></a>

## TreasuryEnvelope.String

```go
func (e TreasuryEnvelope) String() string
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="treasuryenvelope-gostring"></a>

## TreasuryEnvelope.GoString

```go
func (e TreasuryEnvelope) GoString() string
```

[Source](../../../sdk/go/exchange/treasury_envelope.go)

<a id="unlockpolicy"></a>

## UnlockPolicy

```go
type UnlockPolicy struct {
	AllowUnlock    bool
	MaximumSeconds uint32
}
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry"></a>

## WalletRegistry

WalletRegistry borrows the Exchange and permanent submission journal. It retains
no independent private wallet/key handle, creates no workers and owns no RPC
connections. Each operation uses an explicit temporary wallet scope.

```go
type WalletRegistry struct {
	exchange *Exchange
	journal  *transactions.Journal
	root     *transactions.CoreWallet
	unlock   UnlockPolicy
}
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="newwalletregistry"></a>

## NewWalletRegistry

```go
func NewWalletRegistry(ctx context.Context, exchange *Exchange, journal *transactions.Journal, policy UnlockPolicy) (*WalletRegistry, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="walletregistry-create"></a>

## *WalletRegistry.Create

```go
func (r *WalletRegistry) Create(ctx context.Context, name, operation, passphrase string, authorize bool) (any, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-load"></a>

## *WalletRegistry.Load

```go
func (r *WalletRegistry) Load(ctx context.Context, name, operation string, authorize bool) (any, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-register"></a>

## *WalletRegistry.Register

```go
func (r *WalletRegistry) Register(ctx context.Context, registration WalletRegistration, authorize bool) error
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-select"></a>

## *WalletRegistry.Select

```go
func (r *WalletRegistry) Select(ctx context.Context, role, alias string) (WalletBinding, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-walletsforrole"></a>

## *WalletRegistry.WalletsForRole

```go
func (r *WalletRegistry) WalletsForRole(ctx context.Context, role string) ([]WalletBinding, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-unlock"></a>

## *WalletRegistry.Unlock

```go
func (r *WalletRegistry) Unlock(ctx context.Context, alias, passphrase, operation string, seconds uint32, authorize bool) (any, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-lock"></a>

## *WalletRegistry.Lock

```go
func (r *WalletRegistry) Lock(ctx context.Context, alias, operation string, authorize bool) (any, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-backup"></a>

## *WalletRegistry.Backup

```go
func (r *WalletRegistry) Backup(ctx context.Context, alias, path, operation string, authorize bool, verifier BackupVerifier) (BackupEvidence, error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="exchangebalances"></a>

## ExchangeBalances

```go
type ExchangeBalances struct{ Confirmed, Trusted, UnconfirmedPending, UnconfirmedObserved, Immature, Locked, Available *amounts.Amount }
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="wallethealth"></a>

## WalletHealth

```go
type WalletHealth struct {
	Alias                                             string
	MonitoringReady, CoreSignerReady, WithdrawalReady bool
	BackupStatus                                      string
	ColdIsolationProven                               bool
	Reasons                                           []string
	Balances                                          ExchangeBalances
	Capabilities                                      map[string]any
	UTXOViewComplete                                  bool
}
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="wallethealth-string"></a>

## WalletHealth.String

```go
func (h WalletHealth) String() string
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="wallethealth-gostring"></a>

## WalletHealth.GoString

```go
func (h WalletHealth) GoString() string
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="healthoptions"></a>

## HealthOptions

```go
type HealthOptions struct {
	MercaWeave     bool
	MaximumOutputs int
	BackupVerifier BackupVerifier
}
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="walletregistry-health"></a>

## *WalletRegistry.Health

```go
func (r *WalletRegistry) Health(ctx context.Context, alias string, options HealthOptions) (out WalletHealth, err error)
```

[Source](../../../sdk/go/exchange/wallets.go)

<a id="approvalpolicy"></a>

## ApprovalPolicy

ApprovalPolicy receives copied immutable intent/evidence. It must honor ctx;
implementations authorize identities only and must not execute financial work.

```go
type ApprovalPolicy interface {
	PolicyID() string
	MinimumApprovers() int
	Approvers(context.Context, map[string]any, any) ([]string, error)
}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="explicitapprovalpolicy"></a>

## ExplicitApprovalPolicy

```go
type ExplicitApprovalPolicy struct{}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="explicitapprovalpolicy-policyid"></a>

## ExplicitApprovalPolicy.PolicyID

```go
func (ExplicitApprovalPolicy) PolicyID() string
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="explicitapprovalpolicy-minimumapprovers"></a>

## ExplicitApprovalPolicy.MinimumApprovers

```go
func (ExplicitApprovalPolicy) MinimumApprovers() int
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="explicitapprovalpolicy-approvers"></a>

## ExplicitApprovalPolicy.Approvers

```go
func (ExplicitApprovalPolicy) Approvers(ctx context.Context, _ map[string]any, evidence any) ([]string, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawallimits"></a>

## WithdrawalLimits

```go
type WithdrawalLimits struct{ MaximumTransaction, MaximumPending amounts.Amount }
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawaloptions"></a>

## WithdrawalOptions

```go
type WithdrawalOptions struct {
	Limits         WithdrawalLimits
	ApprovalPolicy ApprovalPolicy
}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalobservation"></a>

## WithdrawalObservation

```go
type WithdrawalObservation struct {
	OperationID, State, TxID string
	Fee                      *amounts.Amount
	mapping                  string
}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalobservation-outputmapping"></a>

## WithdrawalObservation.OutputMapping

```go
func (o WithdrawalObservation) OutputMapping() (any, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalobservation-string"></a>

## WithdrawalObservation.String

```go
func (o WithdrawalObservation) String() string
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalobservation-gostring"></a>

## WithdrawalObservation.GoString

```go
func (o WithdrawalObservation) GoString() string
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice"></a>

## WithdrawalService

WithdrawalService composes explicit approved Core spending with permanent
exchange claims, reservations and submission evidence. Zero is invalid. It
borrows resources, creates no worker and never replays an ambiguous operation.

```go
type WithdrawalService struct {
	registry         *WalletRegistry
	accounting       *AccountingService
	store            *Store
	instance         string
	limits           WithdrawalLimits
	approval         ApprovalPolicy
	approvalID       string
	minimumApprovers int
	approvalGate     chan struct{}
	approvalPending  atomic.Int32
	purpose, role    string
	extraGate        func(context.Context, WithdrawalRecord, bool) error
	spendingReady    func(context.Context, string, bool) (bool, error)
}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="newwithdrawalservice"></a>

## NewWithdrawalService

```go
func NewWithdrawalService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, options WithdrawalOptions) (*WithdrawalService, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

Construction: follow the [capability guide](../EXCHANGE.md) for required identity,
authority and policy inputs. Resource and borrowed-owner lifetime rules are in
[the lifecycle table](../LIFECYCLE_AND_RECOVERY.md). Inspect the error before using
the returned value; successful construction alone does not prove financial readiness.

<a id="withdrawalauthorization"></a>

## WithdrawalAuthorization

```go
type WithdrawalAuthorization struct {
	OperationID, WalletAlias string
	Destination              addresses.Address
	Amount                   amounts.Amount
	FeeLimits                amounts.FeeLimits
	CustomerCharge           amounts.Amount
	FeePolicy                FeePolicy
	ApprovalEvidence         any
	Authorize                bool
}
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-authorize"></a>

## *WithdrawalService.Authorize

```go
func (s *WithdrawalService) Authorize(ctx context.Context, request WithdrawalAuthorization) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-claim"></a>

## *WithdrawalService.Claim

```go
func (s *WithdrawalService) Claim(ctx context.Context, operation string) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-reserve"></a>

## *WithdrawalService.Reserve

```go
func (s *WithdrawalService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-construct"></a>

## *WithdrawalService.Construct

```go
func (s *WithdrawalService) Construct(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-fund"></a>

## *WithdrawalService.Fund

```go
func (s *WithdrawalService) Fund(ctx context.Context, claim OperationClaim, rate amounts.FeeRate, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-sign"></a>

## *WithdrawalService.Sign

```go
func (s *WithdrawalService) Sign(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-validate"></a>

## *WithdrawalService.Validate

```go
func (s *WithdrawalService) Validate(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-broadcast"></a>

## *WithdrawalService.Broadcast

```go
func (s *WithdrawalService) Broadcast(ctx context.Context, claim OperationClaim, authorize bool) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-reconcile"></a>

## *WithdrawalService.Reconcile

```go
func (s *WithdrawalService) Reconcile(ctx context.Context, claim OperationClaim) (out WithdrawalObservation, err error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-recoversubmission"></a>

## *WithdrawalService.RecoverSubmission

```go
func (s *WithdrawalService) RecoverSubmission(ctx context.Context, operation string, authorize bool) (OperationClaim, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)

<a id="withdrawalservice-cancel"></a>

## *WithdrawalService.Cancel

```go
func (s *WithdrawalService) Cancel(ctx context.Context, claim OperationClaim, authorize bool) (WithdrawalObservation, error)
```

[Source](../../../sdk/go/exchange/withdrawals.go)
