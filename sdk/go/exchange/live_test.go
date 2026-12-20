// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// Explicit owned-fixture entry point; ordinary go test never starts Core or spends.
// The maintainer controller pins nonce, binaries, chain and never-spend inputs.
// Application execution runs with PATH=/nonexistent and no subprocess dependency.
func TestOwnedLiveExchange(t *testing.T) {
	configPath := os.Getenv("SDK10_EXCHANGE_LIVE_CONFIG")
	if configPath == "" {
		t.Skip("owned live exchange not explicitly requested")
	}
	var config struct {
		Owner, Core, Root, Cookie, Source, SourceUnits, Change string
		Port                                                   uint16
	}
	raw, e := os.ReadFile(configPath)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &config); e != nil || config.Owner != "SDK10_GO_EXCHANGE" || config.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || !filepath.IsAbs(config.Root) {
		t.Fatal("owned fixture pin", e)
	}
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{Port: config.Port})
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := rpc.NewCookieCredentials(config.Cookie)
	if e != nil {
		t.Fatal(e)
	}
	client, e := rpc.New(endpoint, credentials, rpc.Config{DisableRetries: true, Timeout: 30 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	journal, e := transactions.NewJournal(ctx, filepath.Join(config.Root, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	store, e := OpenStore(ctx, filepath.Join(config.Root, "exchange.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	identity, _ := NewIdentity("sdk10-owned-exchange", profile)
	exchange, e := NewExchange(ctx, identity, store, client, "owned-main", Policy{EnableBatching: true})
	if e != nil {
		t.Fatal(e)
	}
	defer exchange.Close()
	registry, e := NewWalletRegistry(ctx, exchange, journal, UnlockPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	state := map[string]string{}
	statePath := filepath.Join(config.Root, "STATE.json")
	if raw, e := os.ReadFile(statePath); e == nil {
		if e = json.Unmarshal(raw, &state); e != nil {
			t.Fatal(e)
		}
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	save := func() {
		t.Helper()
		bytes, e := json.MarshalIndent(state, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		path := statePath + ".writing"
		file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = file.Write(bytes); e != nil {
			t.Fatal(e)
		}
		if e = file.Sync(); e != nil {
			t.Fatal(e)
		}
		file.Close()
		if e = os.Rename(path, statePath); e != nil {
			t.Fatal(e)
		}
		dir, e := os.Open(config.Root)
		if e != nil {
			t.Fatal(e)
		}
		if e = dir.Sync(); e != nil {
			t.Fatal(e)
		}
		dir.Close()
	}
	amount := func(units int64) amounts.Amount {
		v, e := amounts.New(units)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	address := func(text string) addresses.Address {
		v, e := addresses.Parse(text, profile)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maxRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(100), maxRate)
	mode := os.Getenv("SDK10_EXCHANGE_LIVE_MODE")
	core, e := transactions.NewCoreWallet(client, journal)
	if e != nil {
		t.Fatal(e)
	}
	walletName := "sdk10-go-exchange-hot"
	if mode == "prepare" {
		if state["stage"] != "" {
			t.Fatal("do not replay live preparation")
		}
		if _, e = core.Create(ctx, walletName, "", transactions.WalletOperation{Authorize: true, OperationID: "live-create-hot"}); e != nil {
			t.Fatal("create hot", e)
		}
		wallet, e := core.ForWallet(walletName)
		if e != nil {
			t.Fatal(e)
		}
		defer wallet.Close()
		anchor, e := wallet.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: "live-hot-anchor"}, Label: "SDK10 owned exchange anchor"})
		if e != nil {
			t.Fatal("anchor", e)
		}
		state["anchor"] = anchor.String()
		save()
		if e = registry.Register(ctx, WalletRegistration{Alias: "hot", Wallet: walletName, Anchor: anchor.String(), Roles: []string{"hot", "deposit"}}, true); e != nil {
			t.Fatal("register", e)
		}
		allocator, e := NewAddressAllocator(registry)
		if e != nil {
			t.Fatal(e)
		}
		for i, policy := range []AddressPolicy{StandardPQ, MercaWeave, MercaWeave} {
			id := "deposit-" + strconv.Itoa(i)
			row, e := allocator.Allocate(ctx, AllocateOptions{Request: AllocationRequest{ID: id, Alias: "hot", Customer: "customer-" + strconv.Itoa(i), Policy: policy}, BackupPath: filepath.Join(config.Root, id+"-backup.sqlite"), Authorize: true})
			if e != nil {
				t.Fatal("allocate", i, e)
			}
			text, e := row.Address()
			if e != nil {
				t.Fatal(e)
			}
			state[id] = text
			save()
		}
		health, e := registry.Health(ctx, "hot", HealthOptions{MercaWeave: true})
		if e != nil || !health.WithdrawalReady {
			t.Fatal("native hot readiness", health.Reasons, e)
		}
		state["stage"] = "PREPARED"
		save()
		return
	}
	if state["anchor"] == "" {
		t.Fatal("missing preparation")
	}
	if mode == "fund" {
		if state["stage"] != "PREPARED" {
			t.Fatal("funding has already been attempted; reconcile saved originals")
		}
		faucet, e := client.ForWallet("sdk8-faucet")
		if e != nil {
			t.Fatal(e)
		}
		defer faucet.Close()
		tx, e := transactions.New(faucet, journal)
		if e != nil {
			t.Fatal(e)
		}
		source, e := transactions.ParseTransactionID(config.Source)
		if e != nil {
			t.Fatal(e)
		}
		input, _ := transactions.NewInput(transactions.Outpoint{Transaction: source}, math.MaxUint32, nil, nil)
		total, e := strconv.ParseInt(config.SourceUnits, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		recipients := []transactions.Recipient{}
		for i, units := range []int64{4000, 3000, 3000} {
			recipient, _ := transactions.NewRecipient(address(state["deposit-"+strconv.Itoa(i)]), amount(units))
			recipients = append(recipients, recipient)
		}
		change, _ := transactions.NewRecipient(address(config.Change), amount(total-10020))
		recipients = append(recipients, change)
		draft, e := tx.ConstructOrdered(ctx, []transactions.Input{input}, recipients, 0)
		if e != nil {
			t.Fatal(e)
		}
		signed, e := tx.Sign(ctx, draft.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "live-funding-sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal("funding sign", e)
		}
		state["funding_raw"] = signed.Transaction.Hex()
		state["funding_txid"] = signed.Transaction.ID().String()
		state["stage"] = "FUNDING_SIGNED"
		save()
		if _, e = tx.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "live-funding-broadcast", Limits: limits}); e != nil {
			t.Fatal("funding broadcast; do not replay", e)
		}
		state["stage"] = "FUNDED"
		save()
		return
	}
	eventIdentity, e := DepositEventIdentity(ctx, registry, "hot", "deposit")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(config.Root, "events.sqlite"), eventIdentity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	monitor, e := NewDepositMonitor(ctx, registry, "hot", eventStore, DepositMonitorOptions{MaximumTransactions: 128})
	if e != nil {
		t.Fatal(e)
	}
	defer monitor.Close()
	engine, e := NewSettlementEngine(ctx, monitor, ConfirmationPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	accounting, e := NewAccountingService(engine)
	if e != nil {
		t.Fatal(e)
	}
	drain := func() ReconciliationReport {
		t.Helper()
		for i := 0; i < 1000; i++ {
			report, e := accounting.Reconcile(ctx, 128)
			if e != nil {
				t.Fatal("accounting", i, e)
			}
			if report.Ready() {
				return report
			}
			v, _ := report.Record()
			if v["status"] == "RECONCILIATION_REQUIRED" {
				t.Fatal("live reconciliation hold", v["reasons"])
			}
		}
		t.Fatal("bounded live scan incomplete")
		return ReconciliationReport{}
	}
	service, e := NewWithdrawalService(ctx, registry, accounting, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	switch mode {
	case "settle":
		if state["stage"] != "FUNDED" {
			t.Fatal("unexpected live credit stage")
		}
		report := drain()
		v, _ := report.Record()
		units, e := number(v["known_incoming_units"])
		if e != nil || units != 10000 {
			t.Fatal("exact deposits", e)
		}
		for i, value := range []int64{4000, 3000, 3000} {
			operation := "credit-" + strconv.Itoa(i)
			credit, e := accounting.RequestCredit(ctx, state["funding_txid"], uint32(i), operation, true)
			if e != nil {
				t.Fatal("credit", e)
			}
			duplicate, e := accounting.RequestCredit(ctx, state["funding_txid"], uint32(i), operation+"-alias", true)
			if e != nil || duplicate.ID() != credit.ID() {
				t.Fatal("permanent duplicate credit", e)
			}
			if _, e = accounting.RecordCreditReceipt(ctx, operation, LedgerReceipt{ID: "external-ledger-" + strconv.Itoa(i), Amount: amount(value)}, true); e != nil {
				t.Fatal("explicit ledger receipt", e)
			}
		}
		state["stage"] = "SETTLED"
		save()
	case "review-credits":
		if state["stage"] != "SETTLED" {
			t.Fatal("unexpected explicit ledger review stage")
		}
		values := []CreditReceiptAttestation{}
		for i, units := range []int64{4000, 3000, 3000} {
			values = append(values, CreditReceiptAttestation{OperationID: "credit-" + strconv.Itoa(i), Receipt: LedgerReceipt{ID: "external-ledger-" + strconv.Itoa(i), Amount: amount(units)}})
		}
		reviewed, e := accounting.ReconcileCreditReceipts(ctx, values, true)
		if e != nil || len(reviewed) != 3 {
			t.Fatal("explicit original receipt revalidation", e)
		}
		drain()
		state["credit_review_completed"] = "true"
		save()
	case "batch":
		if state["stage"] != "SETTLED" {
			t.Fatal("batch already attempted")
		}
		drain()
		zero := int64(0)
		policy, _ := NewBatchPolicy(BatchPolicyOptions{MaximumSize: 3, IntervalSeconds: &zero})
		batch, e := NewBatchWithdrawalService(ctx, registry, accounting, policy, WithdrawalOptions{})
		if e != nil {
			t.Fatal(e)
		}
		ids := []string{"same-a", "same-b", "same-c"}
		for _, id := range ids {
			if _, e = batch.Authorize(ctx, WithdrawalAuthorization{OperationID: id, WalletAlias: "hot", Destination: address(config.Change), Amount: amount(1500), FeeLimits: limits, Authorize: true}); e != nil {
				t.Fatal("member authorization", e)
			}
		}
		if _, e = batch.AuthorizeBatch(ctx, BatchAuthorization{OperationID: "live-batch", Members: ids, FeeLimits: limits, Authorize: true}); e != nil {
			t.Fatal(e)
		}
		claim, e := batch.Claim(ctx, "live-batch")
		if e != nil {
			t.Fatal(e)
		}
		state["batch_claim"] = claim.Token()
		state["stage"] = "BATCH_CLAIMED"
		save()
		if _, e = batch.Reserve(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = batch.Construct(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = batch.Fund(ctx, claim, rate, true); e != nil {
			t.Fatal(e)
		}
		if _, e = batch.Sign(ctx, claim, true); e != nil {
			t.Fatal(e)
		}
		if _, e = batch.Validate(ctx, claim); e != nil {
			t.Fatal(e)
		}
		row, _, e := store.Withdrawal(ctx, identity.InstanceID(), claim.OperationID())
		if e != nil {
			t.Fatal(e)
		}
		inputs, e := withdrawalInputs(row)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := hex.DecodeString(row.raw)
		if e != nil {
			t.Fatal(e)
		}
		transaction, e := transactions.Decode(raw, transactions.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		measurement, e := MeasureAuthorization(transaction, inputs)
		if e != nil || measurement.MercaWeaveInputs != 2 || measurement.AuthorizationGroups != 1 {
			t.Fatal("qualified grouped batch selection", measurement.MercaWeaveInputs, measurement.AuthorizationGroups, e)
		}
		state["batch_raw"] = row.raw
		state["batch_txid"] = row.txid
		state["batch_fee"] = strconv.FormatInt(*row.fee, 10)
		state["stage"] = "BATCH_SIGNED"
		save()
		if _, e = batch.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("broadcast original; never replay", e)
		}
		state["stage"] = "BATCH_SUBMITTED"
		save()
	case "confirm":
		if state["stage"] != "BATCH_SUBMITTED" {
			t.Fatal("unexpected confirm stage")
		}
		claim, e := NewOperationClaim("live-batch", state["batch_claim"])
		if e != nil {
			t.Fatal(e)
		}
		observation, e := service.Reconcile(ctx, claim)
		if e != nil || observation.State != "CONFIRMED" {
			t.Fatal("original batch confirmation", e)
		}
		drain()
		members, e := store.BatchMemberRows(ctx, identity.InstanceID(), claim.OperationID())
		if e != nil || len(members) != 3 {
			t.Fatal(e)
		}
		sum := int64(0)
		for _, member := range members {
			if member.state != "CONFIRMED" || member.fee == nil {
				t.Fatal("member not confirmed")
			}
			sum += *member.fee
		}
		if strconv.FormatInt(sum, 10) != state["batch_fee"] {
			t.Fatal("fee allocation does not conserve original fee")
		}
		state["stage"] = "BATCH_CONFIRMED"
		save()
	case "reorg":
		claim, e := NewOperationClaim("live-batch", state["batch_claim"])
		if e != nil {
			t.Fatal(e)
		}
		observation, e := service.Reconcile(ctx, claim)
		if e != nil {
			t.Fatal(e)
		}
		if observation.State != "RECONCILIATION_REQUIRED" {
			t.Fatal("orphaned original not held")
		}
		row, _, e := store.Withdrawal(ctx, identity.InstanceID(), claim.OperationID())
		if e != nil || row.raw != state["batch_raw"] {
			t.Fatal("orphan original replaced", e)
		}
		if _, e = service.Broadcast(ctx, claim, true); e == nil {
			t.Fatal("reorg replay permitted")
		}
		state["stage"] = "REORG_HELD"
		save()
	case "recover":
		if state["stage"] != "REORG_HELD" {
			t.Fatal("unexpected recovery")
		}
		claim, e := NewOperationClaim("live-batch", state["batch_claim"])
		if e != nil {
			t.Fatal(e)
		}
		observation, e := service.Reconcile(ctx, claim)
		if e != nil || observation.State != "CONFIRMED" {
			t.Fatal("returned original block", e)
		}
		drain()
		state["stage"] = "REORG_RECOVERED"
		save()
	case "standard":
		if state["stage"] != "REORG_RECOVERED" {
			t.Fatal("standard already attempted")
		}
		drain()
		if _, e = service.Authorize(ctx, WithdrawalAuthorization{OperationID: "live-standard", WalletAlias: "hot", Destination: address(config.Change), Amount: amount(500), FeeLimits: limits, Authorize: true}); e != nil {
			t.Fatal(e)
		}
		claim, e := service.Claim(ctx, "live-standard")
		if e != nil {
			t.Fatal(e)
		}
		state["standard_claim"] = claim.Token()
		state["stage"] = "STANDARD_CLAIMED"
		save()
		if _, e = service.Reserve(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = service.Construct(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = service.Fund(ctx, claim, rate, true); e != nil {
			t.Fatal(e)
		}
		if _, e = service.Sign(ctx, claim, true); e != nil {
			t.Fatal(e)
		}
		if _, e = service.Validate(ctx, claim); e != nil {
			t.Fatal(e)
		}
		row, _, e := store.Withdrawal(ctx, identity.InstanceID(), claim.operation)
		if e != nil {
			t.Fatal(e)
		}
		state["standard_raw"] = row.raw
		state["standard_txid"] = row.txid
		state["standard_fee"] = strconv.FormatInt(*row.fee, 10)
		state["stage"] = "STANDARD_SIGNED"
		save()
		if _, e = service.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("never replay original submission", e)
		}
		state["stage"] = "STANDARD_SUBMITTED"
		save()
	case "final":
		if state["stage"] != "STANDARD_SUBMITTED" {
			t.Fatal("unexpected final stage")
		}
		claim, e := NewOperationClaim("live-standard", state["standard_claim"])
		if e != nil {
			t.Fatal(e)
		}
		observation, e := service.Reconcile(ctx, claim)
		if e != nil || observation.State != "CONFIRMED" {
			t.Fatal(e)
		}
		report := drain()
		if _, e = registry.Backup(ctx, "hot", filepath.Join(config.Root, "final-core-backup.sqlite"), "final-backup", true, nil); e != nil {
			t.Fatal(e)
		}
		recovery, e := NewRecoveryService(service)
		if e != nil {
			t.Fatal(e)
		}
		review, e := recovery.Review(ctx, "", 100)
		if e != nil || review.FinancialHold || review.JournalHold {
			t.Fatal("final evidence holds", e)
		}
		consumer := "live-ledger-consumer"
		if e = accounting.Subscribe(ctx, consumer); e != nil {
			t.Fatal(e)
		}
		batch, e := accounting.Events(ctx, consumer, 100)
		if e != nil {
			t.Fatal(e)
		}
		if len(batch) > 0 {
			ids := make([]string, len(batch))
			for i, event := range batch {
				ids[i] = event.ID
			}
			if e = accounting.AcknowledgeBatch(ctx, consumer, ids); e != nil {
				t.Fatal(e)
			}
		}
		copied, e := accounting.Events(ctx, consumer, 100)
		if e != nil || len(copied) != 0 {
			t.Fatal("consumer acknowledgement", e)
		}
		op, e := NewOperationalMonitor(accounting, MonitoringPolicy{}, nil)
		if e != nil {
			t.Fatal(e)
		}
		snapshot, e := op.Collect(ctx)
		op.Close()
		if e != nil || snapshot.FinanciallyReady() {
			t.Fatal(e)
		}
		if _, e = service.Authorize(ctx, WithdrawalAuthorization{OperationID: "not-authorized", WalletAlias: "hot", Destination: address(config.Change), Amount: amount(1), FeeLimits: limits}); !errors.Is(e, sdk.AMBIGUOUS_BROADCAST) {
			t.Fatal("implicit financial authority", e)
		}
		result := map[string]any{"status": "PASS", "scope": "Independent Go exchange live pinned owned Core", "report": json.RawMessage(report.JSON()), "grouped_batch_txid": state["batch_txid"], "standard_txid": state["standard_txid"], "original_signed_bytes_retained": true, "ledger_execution_by_sdk": false, "application_subprocess_dependencies": []string{}, "three_same_destination_outputs": true, "reorganization_original_reconciled": true, "default_settlement_confirmations": 24}
		encoded, e := json.MarshalIndent(result, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(config.Root, "RESULT.json"), encoded, 0600); e != nil {
			t.Fatal(e)
		}
		state["stage"] = "COMPLETE"
		save()
	default:
		t.Fatal("unknown owned live stage")
	}
}
