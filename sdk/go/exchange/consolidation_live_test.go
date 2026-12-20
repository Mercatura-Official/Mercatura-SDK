// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestOwnedLiveConsolidation(t *testing.T) {
	path := os.Getenv("SDK10_CONSOLIDATION_LIVE_CONFIG")
	if path == "" {
		t.Skip("owned grouped consolidation not requested")
	}
	var cfg struct {
		Owner, Core, Root, Public, Cookie, Source, SourceUnits, Change string
		Port                                                           uint16
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &cfg); e != nil || cfg.Owner != "SDK10_GO_CONSOLIDATION" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || !filepath.IsAbs(cfg.Root) || !filepath.IsAbs(cfg.Public) {
		t.Fatal("owned consolidation pin rejected", e)
	}
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{Port: cfg.Port})
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := rpc.NewCookieCredentials(cfg.Cookie)
	if e != nil {
		t.Fatal(e)
	}
	client, e := rpc.New(endpoint, credentials, rpc.Config{DisableRetries: true, Timeout: 30 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	journal, e := transactions.NewJournal(ctx, filepath.Join(cfg.Root, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	amount := func(n int64) amounts.Amount {
		v, e := amounts.New(n)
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
	maximumRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(100), maximumRate)
	mode := os.Getenv("SDK10_CONSOLIDATION_LIVE_MODE")
	identity, _ := NewIdentity("sdk10-owned-exchange", profile)
	store, e := OpenStore(ctx, filepath.Join(cfg.Root, "exchange.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	exchange, e := NewExchange(ctx, identity, store, client, "owned-main", Policy{EnableBatching: true})
	if e != nil {
		t.Fatal(e)
	}
	defer exchange.Close()
	registry, e := NewWalletRegistry(ctx, exchange, journal, UnlockPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	core, e := transactions.NewCoreWallet(client, journal)
	if e != nil {
		t.Fatal(e)
	}
	if mode == "prepare" {
		if _, e = os.Stat(filepath.Join(cfg.Public, "target.json")); !os.IsNotExist(e) {
			t.Fatal("target already prepared")
		}
		name := "sdk10-go-consolidation-target"
		if _, e = core.Create(ctx, name, "", transactions.WalletOperation{Authorize: true, OperationID: "consolidation-target-create"}); e != nil {
			t.Fatal(e)
		}
		wallet, e := core.ForWallet(name)
		if e != nil {
			t.Fatal(e)
		}
		defer wallet.Close()
		anchor, e := wallet.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: "consolidation-target-anchor"}, Label: "SDK10 owned internal hot destination"})
		if e != nil {
			t.Fatal(e)
		}
		if e = registry.Register(ctx, WalletRegistration{Alias: "sweep", Wallet: name, Anchor: anchor.String(), Roles: []string{"hot"}}, true); e != nil {
			t.Fatal(e)
		}
		verifier, e := NewLocalBackupVerifier(true, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = registry.Backup(ctx, "sweep", filepath.Join(cfg.Root, "consolidation-target-backup.sqlite"), "consolidation-target-backup", true, verifier); e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(cfg.Public, "target.json"), map[string]any{"address": anchor.String(), "alias": "sweep"})
		return
	}
	if mode == "fund" {
		if _, e = os.Stat(filepath.Join(cfg.Public, "funding.json")); !os.IsNotExist(e) {
			t.Fatal("funding already attempted")
		}
		state := treasuryLiveRead(t, filepath.Join(cfg.Root, "STATE.json"))
		faucet, e := client.ForWallet("sdk8-faucet")
		if e != nil {
			t.Fatal(e)
		}
		defer faucet.Close()
		tx, e := transactions.New(faucet, journal)
		if e != nil {
			t.Fatal(e)
		}
		hash, e := transactions.ParseTransactionID(cfg.Source)
		if e != nil {
			t.Fatal(e)
		}
		input, _ := transactions.NewInput(transactions.Outpoint{Transaction: hash}, math.MaxUint32, nil, nil)
		total, e := strconv.ParseInt(cfg.SourceUnits, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		recipients := []transactions.Recipient{}
		for _, key := range []string{"deposit-1", "deposit-2"} {
			r, _ := transactions.NewRecipient(address(state[key].(string)), amount(1000))
			recipients = append(recipients, r)
		}
		change, _ := transactions.NewRecipient(address(cfg.Change), amount(total-2010))
		recipients = append(recipients, change)
		draft, e := tx.ConstructOrdered(ctx, []transactions.Input{input}, recipients, 0)
		if e != nil {
			t.Fatal(e)
		}
		signed, e := tx.Sign(ctx, draft.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "consolidation-funding-sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(cfg.Public, "funding.json"), map[string]any{"raw": signed.Transaction.Hex(), "txid": signed.Transaction.ID().String()})
		if _, e = tx.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "consolidation-funding-send", Limits: limits}); e != nil {
			t.Fatal("original funding publication; never replay", e)
		}
		return
	}
	accounting := func(alias, role string) *AccountingService {
		t.Helper()
		identity, e := DepositEventIdentity(ctx, registry, alias, role)
		if e != nil {
			t.Fatal(e)
		}
		filename := "events.sqlite"
		if alias != "hot" {
			filename = "events-" + alias + ".sqlite"
		}
		eventsStore, e := events.OpenStore(ctx, filepath.Join(cfg.Root, filename), identity, events.StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { eventsStore.Close() })
		monitor, e := NewDepositMonitor(ctx, registry, alias, eventsStore, DepositMonitorOptions{WalletRole: role})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { monitor.Close() })
		engine, e := NewSettlementEngine(ctx, monitor, ConfirmationPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewAccountingService(engine)
		if e != nil {
			t.Fatal(e)
		}
		return service
	}
	source, target := accounting("hot", "deposit"), accounting("sweep", "hot")
	drain := func(service *AccountingService) ReconciliationReport {
		t.Helper()
		for range 1000 {
			report, e := service.Reconcile(ctx, 128)
			if e != nil {
				t.Fatal("full internal accounting", e)
			}
			if report.Ready() {
				return report
			}
			v, _ := report.Record()
			if v["status"] == "RECONCILIATION_REQUIRED" {
				t.Fatal("internal evidence hold", v["reasons"])
			}
		}
		t.Fatal("incomplete internal accounting")
		return ReconciliationReport{}
	}
	policy, e := NewConsolidationPolicy(ConsolidationPolicyOptions{MaximumInputs: 2})
	if e != nil {
		t.Fatal(e)
	}
	service, e := NewConsolidationService(ctx, registry, source, target, policy, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	switch mode {
	case "consolidate":
		drain(source)
		drain(target)
		preview, exists, e := service.Preview(ctx, rate, limits)
		if e != nil || !exists || preview.FinancialAuthorization() || preview.ReservationCreated() || len(preview.Inputs()) != 2 {
			t.Fatal("bounded explicit plan", e)
		}
		for _, input := range preview.Inputs() {
			if input.Script[:4] != "5320" {
				t.Fatal("beneficial group not selected")
			}
		}
		if _, e = service.Authorize(ctx, ConsolidationAuthorization{OperationID: "live-group-consolidation", Preview: preview, FeeLimits: limits, Authorize: true}); e != nil {
			t.Fatal(e)
		}
		claim, e := service.Claim(ctx, "live-group-consolidation")
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(cfg.Public, "CLAIM.json"), map[string]any{"operation": claim.OperationID(), "token": claim.Token()})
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
		bytes, e := hex.DecodeString(row.raw)
		if e != nil {
			t.Fatal(e)
		}
		transaction, e := transactions.Decode(bytes, transactions.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		inputs, e := withdrawalInputs(row)
		if e != nil {
			t.Fatal(e)
		}
		measurement, e := MeasureAuthorization(transaction, inputs)
		if e != nil || measurement.AuthorizationGroups != 1 || measurement.MercaWeaveInputs != 2 {
			t.Fatal("qualified shared authorization", e)
		}
		treasuryLiveWrite(t, filepath.Join(cfg.Public, "original.json"), map[string]any{"raw": row.raw, "txid": row.txid, "fee": *row.fee, "grouped_inputs": 2, "authorization_groups": 1})
		if _, e = service.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("positive independent target receipt; never replay", e)
		}
	case "confirm":
		record := treasuryLiveRead(t, filepath.Join(cfg.Public, "CLAIM.json"))
		claim, e := NewOperationClaim(record["operation"].(string), record["token"].(string))
		if e != nil {
			t.Fatal(e)
		}
		view, e := service.Reconcile(ctx, claim)
		if e != nil || view.State != "CONFIRMED" {
			t.Fatal(e)
		}
		sourceReport, targetReport := drain(source), drain(target)
		left, _ := sourceReport.Record()
		right, _ := targetReport.Record()
		funding := treasuryLiveRead(t, filepath.Join(cfg.Public, "funding.json"))
		deposits, e := store.Deposits(ctx, identity.InstanceID(), "hot", funding["txid"].(string))
		if e != nil || len(deposits) != 2 {
			t.Fatal("customer ownership lost", e)
		}
		targetDeposits, e := store.Deposits(ctx, identity.InstanceID(), "sweep", view.TxID)
		if e != nil || len(targetDeposits) != 0 {
			t.Fatal("internal receipt became a customer deposit", e)
		}
		treasuryLiveWrite(t, filepath.Join(cfg.Public, "RESULT.json"), map[string]any{"status": "PASS", "actual_pinned_core_grouped_consolidation": true, "original_customer_obligations_preserved": true, "distinct_target_no_customer_deposit": true, "source_report": left, "target_report": right, "application_subprocess_dependencies": []any{}})
	default:
		t.Fatal("unknown owned consolidation stage")
	}
}
