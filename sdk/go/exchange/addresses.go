// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/journalaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"path/filepath"
	"strconv"
)

// AddressAllocator persists permanent assignment before returning a customer
// address, and verifies a fresh owned backup after issuance. Replays of uncertain
// issuance never request a second address. Zero is invalid and owns no resources.
type AddressAllocator struct{ registry *WalletRegistry }

func NewAddressAllocator(registry *WalletRegistry) (*AddressAllocator, error) {
	if registry == nil || registry.exchange == nil || registry.root == nil {
		return nil, invalid()
	}
	return &AddressAllocator{registry}, nil
}
func (a *AddressAllocator) lease(ctx context.Context) (context.Context, func(), error) {
	if a == nil || a.registry == nil {
		return nil, nil, invalid()
	}
	return a.registry.lease(ctx)
}
func (a *AddressAllocator) digest(operation string) (string, error) {
	r := a.registry
	return recordDigest([]any{r.exchange.Identity().InstanceID(), r.exchange.NodeID(), operation})
}
func (a *AddressAllocator) issueID(operation string) (string, error) {
	digest, e := a.digest(operation)
	if e != nil {
		return "", e
	}
	return a.registry.operationID("issue-" + digest)
}
func (a *AddressAllocator) backupID(operation string) (string, error) {
	digest, e := a.digest(operation)
	if e != nil {
		return "", e
	}
	return a.registry.operationID("backup-" + digest)
}
func (a *AddressAllocator) proof(ctx context.Context, wallet *transactions.CoreWallet, address addresses.Address, policy AddressPolicy) (any, error) {
	if !address.Valid() || !address.Network().Equal(a.registry.exchange.Identity().Network()) || !policy.valid() {
		return nil, invalid()
	}
	version := byte(2)
	if policy == MercaWeave {
		version = 3
	}
	if address.WitnessVersion() != version {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	info, e := wallet.AddressInfo(ctx, address)
	if e != nil {
		return nil, e
	}
	if info["ismine"] != true || info["scriptPubKey"] != hex.EncodeToString(address.ScriptPubKey()) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	if policy == StandardPQ {
		return nil, nil
	}
	if info["pq_group_authenticated"] != true || info["pq_group_authentication_pending"] != false || info["mercaweave_active"] != true {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	values := map[string]any{}
	for name, bound := range map[string]int64{"pq_group_account": 4294967295, "pq_group_purpose": 2, "pq_group_index": 4294967295, "pq_address_index": 63} {
		n, e := number(info[name])
		if e != nil || n < 0 || n > bound {
			return nil, invalid()
		}
		values[name] = n
	}
	for name, size := range map[string]int{"pq_group_public_key": 1952, "pq_address_nonce": 32} {
		text, ok := info[name].(string)
		if !ok {
			return nil, invalid()
		}
		raw, e := hex.DecodeString(text)
		if e != nil || len(raw) != size || hex.EncodeToString(raw) != text {
			return nil, invalid()
		}
		values[name] = text
	}
	return values, nil
}
func (a *AddressAllocator) result(ctx context.Context, row Allocation) (Allocation, error) {
	if row.state != "READY" {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	_, wallet, _, close, e := a.registry.binding(ctx, row.alias)
	if e != nil {
		return Allocation{}, e
	}
	defer close()
	address, e := addresses.Parse(row.address, a.registry.exchange.Identity().Network())
	if e != nil {
		return Allocation{}, e
	}
	groups, e := a.proof(ctx, wallet, address, row.policy)
	if e != nil {
		return Allocation{}, e
	}
	saved, e := row.GroupInfo()
	if e != nil {
		return Allocation{}, e
	}
	if !sameCanonical(groups, saved) {
		return Allocation{}, financial(sdk.NETWORK_MISMATCH)
	}
	backup, e := asMap(row.backup)
	if e != nil {
		return Allocation{}, e
	}
	path, ok := backup["node_path"].(string)
	if !ok {
		return Allocation{}, invalid()
	}
	verifier, e := NewLocalBackupVerifier(true, 0)
	if e != nil {
		return Allocation{}, e
	}
	evidence, e := verifier.Verify(ctx, path)
	if e != nil {
		return Allocation{}, e
	}
	count, e := number(backup["bytes_verified"])
	if e != nil {
		return Allocation{}, e
	}
	if evidence.Digest != backup["digest"] || evidence.BytesVerified != count {
		return Allocation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return row, nil
}
func (a *AddressAllocator) finish(ctx context.Context, row Allocation, backupPath string) (Allocation, error) {
	r := a.registry
	store, instance := r.exchange.state.store, r.exchange.Identity().InstanceID()
	_, wallet, _, close, e := r.binding(ctx, row.alias)
	if e != nil {
		return Allocation{}, e
	}
	defer close()
	issue, e := a.issueID(row.id)
	if e != nil {
		return Allocation{}, e
	}
	record, e := r.journal.Evidence(ctx, issue)
	if e != nil {
		return Allocation{}, e
	}
	if record == nil || record.State != "COMPLETED" && record.State != "RECONCILED" {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	backup, e := a.backupID(row.id)
	if e != nil {
		return Allocation{}, e
	}
	if e = store.PlanAllocationBackup(ctx, instance, row.id, map[string]any{"node_path": backupPath, "journal_operation": backup}); e != nil {
		return Allocation{}, e
	}
	previous, e := r.journal.Evidence(ctx, backup)
	if e != nil {
		return Allocation{}, e
	}
	verifier, e := NewLocalBackupVerifier(true, 0)
	if e != nil {
		return Allocation{}, e
	}
	if previous == nil {
		digest, e := a.digest(row.id)
		if e != nil {
			return Allocation{}, e
		}
		if _, e = r.Backup(ctx, row.alias, backupPath, "backup-"+digest, true, verifier); e != nil {
			return Allocation{}, e
		}
		previous, e = r.journal.Evidence(ctx, backup)
		if e != nil {
			return Allocation{}, e
		}
	}
	_, scope, e := wallet.PublicBinding()
	if e != nil {
		return Allocation{}, e
	}
	if previous == nil || previous.Kind != "wallet_mutation" || previous.State != "COMPLETED" {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	saved := previous.Evidence()
	if !sameCanonical(saved["scope"], scope) || saved["method"] != "backupwallet" || saved["node_path"] != backupPath {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	verified, e := verifier.Verify(ctx, backupPath)
	if e != nil {
		return Allocation{}, e
	}
	evidence := map[string]any{"status": "HASH_VERIFIED", "digest": verified.Digest, "bytes_verified": verified.BytesVerified, "node_path": backupPath, "verifier": "local", "maximum_bytes": int64(268435456), "journal_operation": backup}
	walletEvidence := map[string]any{}
	for key, value := range evidence {
		if key != "journal_operation" {
			walletEvidence[key] = value
		}
	}
	if e = store.RecordBackup(ctx, instance, row.alias, walletEvidence); e != nil {
		return Allocation{}, e
	}
	if e = store.FinishAllocation(ctx, instance, row.id, evidence); e != nil {
		return Allocation{}, e
	}
	result, found, e := store.Allocation(ctx, instance, row.id)
	if e != nil {
		return Allocation{}, e
	}
	if !found {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return a.result(ctx, result)
}

type AllocateOptions struct {
	Request    AllocationRequest
	BackupPath string
	Authorize  bool
}

func (a *AddressAllocator) Allocate(ctx context.Context, options AllocateOptions) (Allocation, error) {
	ctx, release, e := a.lease(ctx)
	if e != nil {
		return Allocation{}, e
	}
	defer release()
	if !options.Authorize {
		return Allocation{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	r := a.registry
	request := options.Request
	if request.NodeID == "" {
		request.NodeID = r.exchange.NodeID()
	}
	if request.NodeID != r.exchange.NodeID() {
		return Allocation{}, financial(sdk.NETWORK_MISMATCH)
	}
	if _, e = request.details(); e != nil {
		return Allocation{}, e
	}
	if _, e = r.Select(ctx, "deposit", request.Alias); e != nil {
		return Allocation{}, e
	}
	store, instance := r.exchange.state.store, r.exchange.Identity().InstanceID()
	_, found, e := store.Allocation(ctx, instance, request.ID)
	if e != nil {
		return Allocation{}, e
	}
	hasCurrent := false
	if request.Customer != "" {
		_, hasCurrent, e = store.CustomerAllocation(ctx, instance, request.Customer)
		if e != nil {
			return Allocation{}, e
		}
	}
	if !found && !request.UsePreallocated && !(hasCurrent && !request.Rotate) {
		v, e := NewLocalBackupVerifier(true, 0)
		if e != nil {
			return Allocation{}, e
		}
		if e = v.Preflight(ctx, options.BackupPath); e != nil {
			return Allocation{}, e
		}
	}
	digest, e := a.digest(request.ID)
	if e != nil {
		return Allocation{}, e
	}
	row, new, e := store.ReserveAllocation(ctx, instance, request, "sdk4-address:"+digest)
	if e != nil {
		return Allocation{}, e
	}
	if row.state == "READY" {
		return a.result(ctx, row)
	}
	if !new {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	_, wallet, _, close, e := r.binding(ctx, request.Alias)
	if e != nil {
		return Allocation{}, e
	}
	defer close()
	ready, e := wallet.Readiness(ctx, request.Policy == MercaWeave)
	if e != nil {
		return Allocation{}, e
	}
	if !ready.Ready {
		return Allocation{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	issue, e := a.issueID(request.ID)
	if e != nil {
		return Allocation{}, e
	}
	address, e := wallet.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: issue}, Label: row.label, MercaWeave: request.Policy == MercaWeave})
	if e != nil {
		return Allocation{}, e
	}
	groups, e := a.proof(ctx, wallet, address, request.Policy)
	if e != nil {
		return Allocation{}, e
	}
	if e = store.AssociateAllocation(ctx, instance, row.id, address, groups); e != nil {
		return Allocation{}, e
	}
	row, found, e = store.Allocation(ctx, instance, request.ID)
	if e != nil {
		return Allocation{}, e
	}
	if !found {
		return Allocation{}, financial(sdk.RECONCILIATION_REQUIRED)
	}
	return a.finish(ctx, row, options.BackupPath)
}

// Reconcile observes the original durable label and original journal scope; it
// never issues another address. Unknown is returned when Core has no label proof.
func (a *AddressAllocator) Reconcile(ctx context.Context, operation, backupPath string, authorize bool) (result Allocation, known bool, err error) {
	ctx, release, err := a.lease(ctx)
	if err != nil {
		return result, false, err
	}
	defer release()
	if !authorize {
		return result, false, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	r := a.registry
	store, instance := r.exchange.state.store, r.exchange.Identity().InstanceID()
	row, found, err := store.Allocation(ctx, instance, operation)
	if err != nil {
		return result, false, err
	}
	if !found {
		return result, false, financial(sdk.RECONCILIATION_REQUIRED)
	}
	if row.state == "READY" {
		result, err = a.result(ctx, row)
		return result, err == nil, err
	}
	_, wallet, client, close, err := r.binding(ctx, row.alias)
	if err != nil {
		return result, false, err
	}
	defer close()
	owned, err := r.journal.LeaseOwned(journalaccess.Controller())
	if err != nil {
		return result, false, err
	}
	defer owned.Close()
	value, err := client.Call(ctx, "getaddressesbylabel", []any{row.label})
	if err != nil {
		var typed *sdk.Error
		if errors.As(err, &typed) {
			if code, ok := typed.CoreRPCCode(); ok && code == -11 {
				return result, false, nil
			}
		}
		return result, false, err
	}
	addressesByLabel, ok := value.(map[string]any)
	if !ok || len(addressesByLabel) != 1 {
		return result, false, financial(sdk.RECONCILIATION_REQUIRED)
	}
	var text string
	for address := range addressesByLabel {
		text = address
	}
	address, err := addresses.Parse(text, r.exchange.Identity().Network())
	if err != nil {
		return result, false, err
	}
	groups, err := a.proof(ctx, wallet, address, row.policy)
	if err != nil {
		return result, false, err
	}
	if err = store.AssociateAllocation(ctx, instance, row.id, address, groups); err != nil {
		return result, false, err
	}
	issue, err := a.issueID(row.id)
	if err != nil {
		return result, false, err
	}
	_, scope, err := wallet.PublicBinding()
	if err != nil {
		return result, false, err
	}
	method := "getnewaddress"
	if row.policy == MercaWeave {
		method = "getnewmercaweaveaddress"
	}
	if err = owned.ReconcileAddress(ctx, issue, scope, method); err != nil {
		return result, false, err
	}
	row, found, err = store.Allocation(ctx, instance, row.id)
	if err != nil {
		return result, false, err
	}
	if !found {
		return result, false, financial(sdk.RECONCILIATION_REQUIRED)
	}
	result, err = a.finish(ctx, row, backupPath)
	return result, err == nil, err
}
func (a *AddressAllocator) Preallocate(ctx context.Context, alias string, policy AddressPolicy, operation, backupDirectory string, count int, authorize bool) ([]string, error) {
	ctx, release, e := a.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(alias, operation) != nil || !policy.valid() || count < 1 || count > 100 {
		return nil, invalid()
	}
	r := a.registry
	if e = r.exchange.state.store.PreallocationRequest(ctx, r.exchange.Identity().InstanceID(), operation, map[string]any{"kind": "preallocation", "alias": alias, "policy": string(policy), "count": count}); e != nil {
		return nil, e
	}
	out := make([]string, 0, count)
	for index := range count {
		digest, e := a.digest(operation + ":" + strconv.Itoa(index))
		if e != nil {
			return out, e
		}
		child := "pool-" + digest
		result, e := a.Allocate(ctx, AllocateOptions{Request: AllocationRequest{ID: child, Alias: alias, Policy: policy}, BackupPath: filepath.Join(backupDirectory, child+".dat"), Authorize: true})
		if e != nil {
			return out, e
		}
		out = append(out, result.id)
	}
	return out, nil
}
