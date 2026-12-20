// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"slices"
	"sync"
	"time"
)

type BatchPolicyOptions struct {
	MaximumSize                                                    int
	IntervalSeconds                                                *int64
	MaximumSerializedBytes, MaximumVerificationCost, MaximumWeight int64
}

// BatchPolicy is immutable. Zero selects size64,60seconds,400000serialized bytes,
// 400000weight and16000verification cost. These distinct resource concepts are
// independently enforced. An explicit pointer permits a zero waiting interval.
type BatchPolicy struct {
	maximumSize                        int
	interval, serialized, cost, weight int64
}

func NewBatchPolicy(options BatchPolicyOptions) (BatchPolicy, error) {
	p := BatchPolicy{64, 60, 400000, 16000, 400000}
	if options.MaximumSize != 0 {
		p.maximumSize = options.MaximumSize
	}
	if options.IntervalSeconds != nil {
		p.interval = *options.IntervalSeconds
	}
	if options.MaximumSerializedBytes != 0 {
		p.serialized = options.MaximumSerializedBytes
	}
	if options.MaximumVerificationCost != 0 {
		p.cost = options.MaximumVerificationCost
	}
	if options.MaximumWeight != 0 {
		p.weight = options.MaximumWeight
	}
	if p.maximumSize < 1 || p.maximumSize > 500 || p.interval < 0 || p.interval > 3600 || p.serialized < 1 || p.serialized > transactions.MaxRawBytes || p.cost < 1 || p.cost > 16000 || p.weight < 1 || p.weight > 400000 {
		return BatchPolicy{}, invalid()
	}
	return p, nil
}
func (p BatchPolicy) normalized() BatchPolicy {
	if p.maximumSize == 0 {
		p, _ = NewBatchPolicy(BatchPolicyOptions{})
	}
	return p
}
func (p BatchPolicy) Record() map[string]any {
	p = p.normalized()
	return map[string]any{"maximum_size": p.maximumSize, "interval_seconds": p.interval, "maximum_serialized_bytes": p.serialized, "maximum_verification_cost": p.cost, "maximum_weight": p.weight}
}
func (p BatchPolicy) MaximumSize() int { return p.normalized().maximumSize }
func batchPolicyFrom(record map[string]any) (BatchPolicy, error) {
	keys := []string{"maximum_size", "interval_seconds", "maximum_serialized_bytes", "maximum_verification_cost", "maximum_weight"}
	values := make([]int64, 5)
	for i, key := range keys {
		value, exists := record[key]
		if !exists && key == "maximum_weight" {
			values[i] = 400000
			continue
		}
		n, e := number(value)
		if e != nil {
			return BatchPolicy{}, e
		}
		values[i] = n
	}
	if values[0] < 1 || values[2] < 1 || values[3] < 1 || values[4] < 1 {
		return BatchPolicy{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return NewBatchPolicy(BatchPolicyOptions{MaximumSize: int(values[0]), IntervalSeconds: &values[1], MaximumSerializedBytes: values[2], MaximumVerificationCost: values[3], MaximumWeight: values[4]})
}
func storedBatchPolicy(ctx context.Context, store *Store, instance string) (out BatchPolicy, err error) {
	err = store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT policy FROM ex_batch_policy WHERE instance=?", instance)
		if e != nil {
			return e
		}
		if len(r) != 1 {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		m, e := asMap(r[0])
		if e != nil {
			return e
		}
		out, e = batchPolicyFrom(m)
		return e
	})
	return
}
func enforceBatchSignedLimits(ctx context.Context, store *Store, instance string, row WithdrawalRecord) error {
	approved, e := row.Approved()
	if e != nil {
		return e
	}
	if _, exists := approved["members"]; !exists {
		return nil
	}
	policy, e := storedBatchPolicy(ctx, store, instance)
	if e != nil {
		return e
	}
	members, e := approvedMembers(approved)
	if e != nil {
		return e
	}
	if len(members) > policy.maximumSize {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	if row.state != "SIGNED" && row.state != "VALIDATED" {
		return nil
	}
	raw, e := rpc.HexBytes(row.raw, transactions.MaxRawBytes)
	if e != nil {
		return e
	}
	transaction, e := transactions.Decode(raw, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
	if e != nil {
		return e
	}
	inputs, e := withdrawalInputs(row)
	if e != nil {
		return e
	}
	measured, e := MeasureAuthorization(transaction, inputs)
	if e != nil {
		return e
	}
	if measured.SerializedBytes > policy.serialized || transaction.Metrics().Weight() > policy.weight || measured.VerificationCost > policy.cost {
		return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	record, _, e := store.BatchSelection(ctx, instance, row.operation)
	if e != nil {
		return e
	}
	evidence := map[string]any{}
	if record != nil {
		var ok bool
		evidence, ok = record.(map[string]any)
		if !ok {
			return invalid()
		}
	}
	actual := measured.record()
	actual["conventional_weight"] = transaction.Metrics().Weight()
	evidence["actual"] = actual
	if row.fee != nil {
		evidence["actual_fee_units"] = *row.fee
	}
	return store.RecordBatchSelection(ctx, instance, row.operation, evidence)
}

// BatchWithdrawalService composes the common explicit withdrawal stages. The
// underlying service also enforces the stored batch policy before signed
// validation/publication, so composing the base interface cannot bypass limits.
type BatchWithdrawalService struct {
	*WithdrawalService
	mu     sync.RWMutex
	policy BatchPolicy
}

func NewBatchWithdrawalService(ctx context.Context, registry *WalletRegistry, accounting *AccountingService, policy BatchPolicy, options WithdrawalOptions) (*BatchWithdrawalService, error) {
	base, e := NewWithdrawalService(ctx, registry, accounting, options)
	if e != nil {
		return nil, e
	}
	policy = policy.normalized()
	if e = base.store.BindBatchPolicy(ctx, base.instance, policy.Record()); e != nil {
		return nil, e
	}
	return &BatchWithdrawalService{WithdrawalService: base, policy: policy}, nil
}
func (b *BatchWithdrawalService) Policy() BatchPolicy {
	if b == nil {
		return BatchPolicy{}
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.policy
}
func (b *BatchWithdrawalService) Reconfigure(ctx context.Context, policy BatchPolicy, operation string, authorize bool) error {
	if b == nil || b.WithdrawalService == nil {
		return invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	if !authorize {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	policy = policy.normalized()
	b.mu.Lock()
	defer b.mu.Unlock()
	if e = b.store.ReviseBatchPolicy(ctx, b.instance, b.registry.exchange.NodeID(), operation, b.policy.Record(), policy.Record()); e != nil {
		return e
	}
	b.policy = policy
	return nil
}
func (b *BatchWithdrawalService) Enqueue(ctx context.Context, operation string, urgent, authorize bool) error {
	if b == nil || b.WithdrawalService == nil {
		return invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	if !authorize {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	return b.store.EnqueueBatch(ctx, b.instance, operation, urgent)
}
func (b *BatchWithdrawalService) Preview(ctx context.Context, now *int64, maximumSize int) ([][]string, error) {
	if b == nil || b.WithdrawalService == nil {
		return nil, invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	policy := b.Policy()
	at := time.Now().Unix()
	if now != nil {
		at = *now
	}
	if maximumSize == 0 {
		maximumSize = policy.maximumSize
	}
	if at < 0 || maximumSize < 1 || maximumSize > policy.maximumSize {
		return nil, invalid()
	}
	queued, e := b.store.QueuedBatches(ctx, b.instance, b.accounting.alias)
	if e != nil {
		return nil, e
	}
	if len(queued) == 0 {
		return [][]string{}, nil
	}
	urgent := false
	oldest := queued[0].CreatedAt
	for _, q := range queued {
		urgent = urgent || q.Urgent
		oldest = min(oldest, q.CreatedAt)
	}
	if !urgent && (at < oldest || at-oldest < policy.interval) {
		return [][]string{}, nil
	}
	out := [][]string{}
	for start := 0; start < len(queued); start += maximumSize {
		group := make([]string, 0, maximumSize)
		for _, q := range queued[start:min(start+maximumSize, len(queued))] {
			group = append(group, q.OperationID)
		}
		out = append(out, group)
	}
	return out, nil
}

type BatchAuthorization struct {
	OperationID      string
	Members          []string
	FeeLimits        amounts.FeeLimits
	ApprovalEvidence any
	Authorize        bool
}

func (b *BatchWithdrawalService) AuthorizeBatch(ctx context.Context, request BatchAuthorization) (WithdrawalObservation, error) {
	if b == nil || b.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	if !request.Authorize || !b.registry.exchange.Policy().EnableBatching {
		return WithdrawalObservation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	policy := b.Policy()
	if identifiers(request.OperationID) != nil || len(request.Members) < 1 || len(request.Members) > policy.maximumSize || !request.FeeLimits.Valid() {
		return WithdrawalObservation{}, invalid()
	}
	members := make([]any, 0, len(request.Members))
	digests := map[string]string{}
	amount, totalFees := amounts.Amount{}, amounts.Amount{}
	var first map[string]any
	methods, payers := map[string]bool{}, map[string]bool{}
	for _, operation := range slices.Clone(request.Members) {
		if identifiers(operation) != nil || operation == request.OperationID {
			return WithdrawalObservation{}, invalid()
		}
		if _, exists := digests[operation]; exists {
			return WithdrawalObservation{}, invalid()
		}
		row, found, e := b.store.Withdrawal(ctx, b.instance, operation)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		if !found {
			return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
		}
		approved, e := row.Approved()
		if e != nil {
			return WithdrawalObservation{}, e
		}
		if _, batch := approved["members"]; batch {
			return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
		}
		if approved["wallet_alias"] != b.accounting.alias || approved["node"] != b.registry.exchange.NodeID() {
			return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
		}
		fees, e := withdrawalFees(row)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		comparison, e := request.FeeLimits.MaximumRate().Compare(fees.MaximumRate())
		if e != nil || comparison > 0 {
			return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
		}
		units, e := validatedAmount(approved["units"])
		if e != nil {
			return WithdrawalObservation{}, e
		}
		payout, _ := amounts.New(units)
		amount, e = amount.Add(payout)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		totalFees, e = totalFees.Add(fees.MaximumFee())
		if e != nil {
			return WithdrawalObservation{}, e
		}
		feePolicy, e := approvedFeePolicy(approved)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		record, e := feePolicy.Record()
		if e != nil {
			return WithdrawalObservation{}, e
		}
		methods[feePolicy.Allocation] = true
		payers[feePolicy.Payer] = true
		digest, e := recordDigest(approved)
		if e != nil {
			return WithdrawalObservation{}, e
		}
		digests[operation] = digest
		descriptor := map[string]any{"operation_id": operation, "units": units, "destination": approved["destination"], "script": approved["script"], "maximum_network_fee": fees.MaximumFee().Units(), "maximum_rate": approved["maximum_rate"], "approval_digest": digest, "fee_policy": record}
		members = append(members, descriptor)
		if first == nil {
			first = approved
		} else if !sameCanonical(first["change"], approved["change"]) {
			return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
		}
	}
	budget, e := amount.Add(request.FeeLimits.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if amount.Compare(b.limits.MaximumTransaction) > 0 || budget.Compare(b.limits.MaximumPending) > 0 || request.FeeLimits.MaximumFee().Compare(totalFees) > 0 {
		return WithdrawalObservation{}, financial(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if len(methods) != 1 {
		return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
	}
	method := ""
	for value := range methods {
		method = value
	}
	payer := "mixed"
	if len(payers) == 1 {
		for value := range payers {
			payer = value
		}
	}
	details := map[string]any{"genesis": first["genesis"], "node": first["node"], "wallet_alias": first["wallet_alias"], "units": amount.Units(), "maximum_network_fee": request.FeeLimits.MaximumFee().Units(), "members": slices.Clone(request.Members)}
	approved := map[string]any{}
	for key, value := range details {
		approved[key] = value
	}
	approved["scope"] = first["scope"]
	approved["change"] = first["change"]
	approved["members"] = members
	approved["fee_payer"] = payer
	approved["fee_allocation"] = method
	approved["maximum_rate"] = []any{request.FeeLimits.MaximumRate().Numerator(), request.FeeLimits.MaximumRate().Denominator()}
	approved["policy"] = b.approvalID
	prior, exists, e := b.store.Withdrawal(ctx, b.instance, request.OperationID)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if exists {
		old, e := prior.Approved()
		if e != nil {
			return WithdrawalObservation{}, e
		}
		if _, present := old["fee_allocation"]; !present {
			if method != "proportional" || len(payers) != 1 || !payers["exchange"] {
				return WithdrawalObservation{}, financial(sdk.DUPLICATE_OPERATION)
			}
			delete(approved, "fee_allocation")
			for _, member := range members {
				delete(member.(map[string]any), "fee_policy")
			}
		}
	}
	approved, e = b.approve(ctx, approved, request.ApprovalEvidence)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	payload, e := Canonical(approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	_, _, close, e := b.wallet(ctx, WithdrawalRecord{approved: payload}, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	close()
	if e = b.store.BindBatchPolicy(ctx, b.instance, policy.Record()); e != nil {
		return WithdrawalObservation{}, e
	}
	row, e := b.store.CreateBatch(ctx, b.instance, request.OperationID, b.accounting.alias, details, approved, digests)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (b *BatchWithdrawalService) Reserve(ctx context.Context, claim OperationClaim) (WithdrawalObservation, error) {
	if b == nil || b.WithdrawalService == nil {
		return WithdrawalObservation{}, invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer release()
	row, e := b.row(ctx, claim, []string{"CLAIMED"})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	approved, e := row.Approved()
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if _, batch := approved["members"]; !batch {
		return b.WithdrawalService.Reserve(ctx, claim)
	}
	_, client, close, e := b.wallet(ctx, row, true)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	defer close()
	wallet, e := transactions.NewCoreWallet(client, b.registry.journal)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	utxo, e := blockchain.NewUTXO(client)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	minimum := int64(1)
	page, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, MaximumOutputs: 1000, EligibleOnly: true})
	if e != nil {
		return WithdrawalObservation{}, e
	}
	candidates := make([]InputCandidate, 0, len(page.Outputs))
	for _, u := range page.Outputs {
		candidates = append(candidates, InputCandidate{TxID: u.Outpoint.Transaction.String(), Vout: u.Outpoint.Index, Amount: u.Amount, Script: hex.EncodeToString(u.Script.Raw())})
	}
	candidates, e = b.store.UnreservedCandidates(ctx, b.registry.exchange.Identity().Network().GenesisHash(), candidates)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	units, e := validatedAmount(approved["units"])
	if e != nil {
		return WithdrawalObservation{}, e
	}
	payout, _ := amounts.New(units)
	fees, e := withdrawalFees(row)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	required, e := payout.Add(fees.MaximumFee())
	if e != nil {
		return WithdrawalObservation{}, e
	}
	selected, report, e := economicalInputs(ctx, b.registry, wallet, candidates, required)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	members, e := approvedMembers(approved)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	outputCount := len(members) + 1
	stripped := int64(8 + len(transactions.Compact(uint64(len(selected)))) + len(transactions.Compact(uint64(outputCount))) + 43*outputCount + 41*len(selected))
	inputBytes := report["estimated_input_bytes"].(int64)
	serialized := stripped + 2 + inputBytes - 41*int64(len(selected))
	weight := 3*stripped + serialized
	policy := b.Policy()
	if serialized > policy.serialized || weight > policy.weight || report["estimated_verification_cost"].(int64) > policy.cost {
		return WithdrawalObservation{}, financial(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	report["estimated_serialized_upper_bound"] = serialized
	report["estimated_weight_upper_bound"] = weight
	report["recipient_count"] = len(members)
	row, e = b.store.ReserveWithdrawal(ctx, b.instance, claim, selected, required, b.limits.MaximumPending)
	if e != nil {
		return WithdrawalObservation{}, e
	}
	if e = b.store.RecordBatchSelection(ctx, b.instance, claim.operation, map[string]any{"estimated": report}); e != nil {
		return WithdrawalObservation{}, e
	}
	return withdrawalView(row)
}
func (b *BatchWithdrawalService) Members(ctx context.Context, batch string) ([]WithdrawalObservation, error) {
	if b == nil || b.WithdrawalService == nil {
		return nil, invalid()
	}
	ctx, release, e := b.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	rows, e := b.store.BatchMemberRows(ctx, b.instance, batch)
	if e != nil {
		return nil, e
	}
	out := make([]WithdrawalObservation, 0, len(rows))
	for _, row := range rows {
		value, e := withdrawalView(row)
		if e != nil {
			return nil, e
		}
		out = append(out, value)
	}
	return out, nil
}
