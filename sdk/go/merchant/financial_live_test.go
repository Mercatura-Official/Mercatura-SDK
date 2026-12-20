// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// Reorganization observation deliberately requires no finance readiness and
// performs no claim, signature or submission. Incomplete evidence stays held.
func merchantLiveRefundBalance(t *testing.T, root string, registry *exchange.WalletRegistry, store *Store, settlement *SettlementEngine) RefundBalance {
	t.Helper()
	ctx := context.Background()
	identity, e := exchange.DepositEventIdentity(ctx, registry, "finance-qualified", "hot")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(root, "finance-source-finance-qualified.sqlite"), identity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	monitor, e := exchange.NewDepositMonitor(ctx, registry, "finance-qualified", eventStore, exchange.DepositMonitorOptions{WalletRole: "hot"})
	if e != nil {
		t.Fatal(e)
	}
	defer monitor.Close()
	engine, e := exchange.NewSettlementEngine(ctx, monitor, exchange.ConfirmationPolicy{Confirmations: 6})
	if e != nil {
		t.Fatal(e)
	}
	accounting, e := exchange.NewAccountingService(engine)
	if e != nil {
		t.Fatal(e)
	}
	financial, e := exchange.NewWithdrawalService(ctx, registry, accounting, exchange.WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	service, e := NewRefundService(ctx, settlement, financial, "finance-qualified")
	if e != nil {
		t.Fatal(e)
	}
	balance, e := service.Balance(ctx, "std-a")
	if e != nil {
		t.Fatal(e)
	}
	return balance
}

// Runs only from the explicitly owned, pinned TestOwnedLiveMerchant entry point.
// Every financial stage is separate and preserves its intent before dispatch.
func merchantLiveFinance(t *testing.T, root, mode, change string, state map[string]string, save func(), registry *exchange.WalletRegistry, store *Store, handling *PaymentHandling, drive func(*PaymentHandling)) {
	t.Helper()
	ctx := context.Background()
	profile := store.identity.Network()
	value := func(n int64) amounts.Amount {
		v, e := amounts.New(n)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	destination, e := addresses.Parse(change, profile)
	if e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximumRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(value(100), maximumRate)
	accounting := func(alias, role string) (*exchange.AccountingService, string) {
		t.Helper()
		identity, e := exchange.DepositEventIdentity(ctx, registry, alias, role)
		if e != nil {
			t.Fatal(e)
		}
		eventStore, e := events.OpenStore(ctx, filepath.Join(root, "finance-source-"+alias+".sqlite"), identity, events.StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { eventStore.Close() })
		monitor, e := exchange.NewDepositMonitor(ctx, registry, alias, eventStore, exchange.DepositMonitorOptions{WalletRole: role})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { monitor.Close() })
		_, _, _, source, _, e := monitor.MerchantSource(ctx, merchantaccess.Controller())
		if e != nil {
			t.Fatal(e)
		}
		// Explicit owned treasury policy; invoice-source exchange defaults stay24.
		engine, e := exchange.NewSettlementEngine(ctx, monitor, exchange.ConfirmationPolicy{Confirmations: 6})
		if e != nil {
			t.Fatal(e)
		}
		service, e := exchange.NewAccountingService(engine)
		if e != nil {
			t.Fatal(e)
		}
		return service, source
	}
	finance, source := accounting("finance-qualified", "hot")
	binding, e := NewWalletBinding("finance-qualified", profile, RPCBacked, source, []string{"monitor", "spend"})
	if e != nil {
		t.Fatal(e)
	}
	if e = store.BindWallet(ctx, "merchant-a", binding, true); e != nil {
		t.Fatal(e)
	}
	drain := func(service *exchange.AccountingService) exchange.ReconciliationReport {
		t.Helper()
		for i := 0; i < 2000; i++ {
			report, e := service.Reconcile(ctx, 128)
			if e != nil {
				t.Fatal("actual financial reconciliation", e)
			}
			if report.Ready() {
				return report
			}
			record, _ := report.Record()
			if record["status"] == "RECONCILIATION_REQUIRED" {
				t.Fatal("financial evidence held", record["reasons"])
			}
		}
		t.Fatal("bounded financial processing did not complete")
		return exchange.ReconciliationReport{}
	}
	if mode == "finance-ready" {
		if state["finance-account-qualified"] != "" {
			t.Fatal("retain original external ledger receipts")
		}
		report := drain(finance)
		record, e := report.Record()
		if e != nil {
			t.Fatal(e)
		}
		incoming, e := integer(record["known_incoming_units"])
		if e != nil || incoming != 7000 {
			t.Fatal("tracked original treasury deposits", incoming, e)
		}
		for _, v := range []struct {
			index uint32
			units int64
		}{{0, 5000}, {2, 1000}, {3, 1000}} {
			operation := "merchant-treasury-credit-" + strconv.Itoa(int(v.index))
			original, e := finance.RequestCredit(ctx, state["second-funding-txid"], v.index, operation, true)
			if e != nil {
				t.Fatal(e)
			}
			duplicate, e := finance.RequestCredit(ctx, state["second-funding-txid"], v.index, operation+"-alias", true)
			if e != nil || duplicate.ID() != original.ID() {
				t.Fatal("permanent credit identity", e)
			}
			if _, e = finance.RecordCreditReceipt(ctx, operation, exchange.LedgerReceipt{ID: "owned-treasury-ledger-" + strconv.Itoa(int(v.index)), Amount: value(v.units)}, true); e != nil {
				t.Fatal(e)
			}
		}
		report = drain(finance)
		record, _ = report.Record()
		merchantLiveWrite(t, filepath.Join(root, "finance-ready-report.json"), record)
		drive(handling)
		state["finance-account-qualified"] = "PASS"
		save()
		return
	}
	if state["finance-account-qualified"] != "PASS" {
		t.Fatal("treasury accounting not independently qualified")
	}
	drain(finance)
	drive(handling)
	processor, e := NewProcessor(store, "owned-financial-processor")
	if e != nil {
		t.Fatal(e)
	}
	_, e = processor.Configure(ctx, "merchant-a", ProcessorPolicy{Mode: AuthorizedCustodialProcessor, SpendingPolicyID: "explicit-owner-authorization-v1", CustodyAuthorizationID: "owned-synthetic-merchant-custody-v1"}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = processor.AssignWallet(ctx, "merchant-a", "finance-qualified", []string{"monitor", "spend"}, true); e != nil {
		t.Fatal(e)
	}
	admin, e := NewAccessAdmin(processor)
	if e != nil {
		t.Fatal(e)
	}
	client, e := admin.Grant(ctx, "merchant-a", "owned-financial-application", "financial-admin-v1", []Permission{Read, AuthorizeRefund, AuthorizeTreasury, AuthorizeConsolidation, Prepare, Fund, Sign, Submit, Reconcile}, true)
	if e != nil {
		t.Fatal(e)
	}
	original := func(key, operation string) {
		t.Helper()
		row, found, e := store.owner.Withdrawal(ctx, store.instance, operation)
		if e != nil || !found {
			t.Fatal("original operation missing", e)
		}
		raw, e := hex.DecodeString(row.SignedOrConstructedBytes())
		if e != nil {
			t.Fatal(e)
		}
		tx, e := transactions.Decode(raw, transactions.Limits{})
		if e != nil || tx.ID().String() != row.TxID() {
			t.Fatal("original signed transaction", e)
		}
		fee, found, e := row.NetworkFee()
		if e != nil || !found {
			t.Fatal(e)
		}
		state[key+"-raw"] = row.SignedOrConstructedBytes()
		state[key+"-txid"] = row.TxID()
		state[key+"-operation"] = operation
		state[key+"-fee"] = strconv.FormatInt(fee.Units(), 10)
		save()
		mapping, e := row.Mapping()
		if e != nil {
			t.Fatal(e)
		}
		merchantLiveWrite(t, filepath.Join(root, key+"-original.json"), map[string]any{"operation": operation, "raw": row.SignedOrConstructedBytes(), "txid": row.TxID(), "fee_base_units": fee.Units(), "mapping": mapping})
	}
	if strings.HasPrefix(mode, "refund-") {
		engine, e := exchange.NewWithdrawalService(ctx, registry, finance, exchange.WithdrawalOptions{})
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewRefundService(ctx, handling.engine, engine, "finance-qualified")
		if e != nil {
			t.Fatal(e)
		}
		api, e := NewRefundAPI(ctx, client, service)
		if e != nil {
			t.Fatal(e)
		}
		local := "owned-partial-refund"
		key := "partial-refund"
		units := int64(60)
		if strings.Contains(mode, "full") {
			local = "owned-full-refund"
			key = "full-refund"
			units = 440
		}
		if strings.HasSuffix(mode, "-confirm") {
			claim, e := exchange.NewOperationClaim(state[key+"-operation"], state[key+"-claim"])
			if e != nil {
				t.Fatal(e)
			}
			refund, e := api.Reconcile(ctx, local, claim)
			if e != nil || refund.State() != "CONFIRMED" {
				t.Fatal("original refund confirmation", e)
			}
			row, found, e := store.owner.Withdrawal(ctx, store.instance, claim.OperationID())
			if e != nil || !found || row.SignedOrConstructedBytes() != state[key+"-raw"] {
				t.Fatal("original refund evidence changed", e)
			}
			drain(finance)
			drive(handling)
			balance, e := api.Balance(ctx, "std-a")
			if e != nil || balance.ReconciliationRequired || balance.Eligible == nil || *balance.Eligible != "500" || balance.Available == nil {
				t.Fatal("confirmed refund budget", balance, e)
			}
			expected := "440"
			submitted := "60"
			if units == 440 {
				expected = "0"
				submitted = "500"
			}
			if *balance.Available != expected || balance.Submitted != submitted || balance.Reserved != submitted {
				t.Fatal("partial/full exact refund conservation", balance)
			}
			merchantLiveWrite(t, filepath.Join(root, key+"-report.json"), map[string]any{"status": "PASS", "eligible": *balance.Eligible, "available": *balance.Available, "reserved": balance.Reserved, "submitted": balance.Submitted, "original_bytes_preserved": true, "explicit_destination": destination.String()})
			state[key+"-stage"] = "CONFIRMED"
			save()
			return
		}
		if strings.HasSuffix(mode, "-resume") {
			// The prior attempt stopped after authorization and before any claim.
			// Resume exactly that permanent operation; never authorize another.
			if state[key+"-stage"] != "INTENT" || state[key+"-operation"] == "" || state[key+"-claim"] != "" {
				t.Fatal("not an original unclaimed authorization")
			}
			original, e := api.Get(ctx, local)
			if e != nil || original.State() != "AUTHORIZED" || original.OperationID() != state[key+"-operation"] || original.InvoiceID() != "std-a" {
				t.Fatal("original refund authorization differs", e)
			}
			terms, e := original.Terms()
			if e != nil || terms["destination"] != destination.String() || terms["amount_base_units"] != strconv.FormatInt(units, 10) {
				t.Fatal("original refund terms differ", e)
			}
		} else {
			if state[key+"-stage"] != "" {
				t.Fatal("original refund already attempted; reconcile it, never recreate")
			}
			preview, e := api.Preview(ctx, "std-a", destination, value(units), limits, rate)
			if e != nil || preview.FinancialAuthorization() || preview.ReservationCreated() {
				t.Fatal("nonfinancial explicit destination quote", e)
			}
			state[key+"-stage"] = "INTENT"
			save()
			refund, e := api.Authorize(ctx, RefundAuthorization{RefundID: local, InvoiceID: "std-a", Destination: destination, Amount: value(units), FeeLimits: limits, Authorize: true})
			if e != nil {
				t.Fatal("explicit refund authorization", e)
			}
			state[key+"-operation"] = refund.OperationID()
			save()
		}
		// Authorization adds a durable local event. Consume that event before
		// requiring an independently current settlement snapshot for the claim.
		drive(handling)
		claim, e := api.Claim(ctx, local)
		if e != nil {
			t.Fatal("claim original refund", e)
		}
		state[key+"-claim"] = claim.Token()
		state[key+"-stage"] = "CLAIMED"
		save()
		if _, e = api.Reserve(ctx, local, claim); e != nil {
			t.Fatal("reserve", e)
		}
		if _, e = api.Construct(ctx, local, claim); e != nil {
			t.Fatal("construct", e)
		}
		if _, e = api.Fund(ctx, local, claim, rate, true); e != nil {
			t.Fatal("fund", e)
		}
		if _, e = api.Sign(ctx, local, claim, true); e != nil {
			t.Fatal("sign", e)
		}
		if _, e = api.Validate(ctx, local, claim); e != nil {
			t.Fatal("validate", e)
		}
		original(key, claim.OperationID())
		state[key+"-stage"] = "SIGNED"
		save()
		if _, e = api.Broadcast(ctx, local, claim, true); e != nil {
			t.Fatal("retain original refund; no replay", e)
		}
		state[key+"-stage"] = "SUBMITTED"
		save()
		return
	}
	if strings.HasPrefix(mode, "consolidation-") {
		target, targetSource := accounting("merchant-sweep", "hot")
		targetBinding, e := NewWalletBinding("merchant-sweep", profile, RPCBacked, targetSource, []string{"monitor"})
		if e != nil {
			t.Fatal(e)
		}
		if e = store.BindWallet(ctx, "merchant-a", targetBinding, true); e != nil {
			t.Fatal(e)
		}
		if _, e = processor.AssignWallet(ctx, "merchant-a", "merchant-sweep", []string{"monitor"}, true); e != nil {
			t.Fatal(e)
		}
		drain(target)
		drain(finance)
		policy, e := exchange.NewConsolidationPolicy(exchange.ConsolidationPolicyOptions{MaximumInputs: 2})
		if e != nil {
			t.Fatal(e)
		}
		engine, e := exchange.NewConsolidationService(ctx, registry, finance, target, policy, exchange.WithdrawalOptions{})
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewConsolidation(ctx, store, "merchant-a", engine, "owned-group-consolidation-v1", true)
		if e != nil {
			t.Fatal(e)
		}
		api, e := NewFinanceAPI(ctx, client, service)
		if e != nil {
			t.Fatal(e)
		}
		const key = "group-consolidation"
		const local = "owned-group-consolidation"
		if mode == "consolidation-confirm" {
			pipeline, e := api.Pipeline(ctx, local)
			if e != nil {
				t.Fatal(e)
			}
			claim, e := exchange.NewOperationClaim(state[key+"-operation"], state[key+"-claim"])
			if e != nil {
				t.Fatal(e)
			}
			operation, e := pipeline.Reconcile(ctx, claim)
			if e != nil || operation.State() != "CONFIRMED" {
				t.Fatal("original scoped consolidation confirmation", e)
			}
			left, right := drain(finance), drain(target)
			l, _ := left.Record()
			r, _ := right.Record()
			deposits, e := store.owner.Deposits(ctx, store.instance, "merchant-sweep", state[key+"-txid"])
			if e != nil || len(deposits) != 0 {
				t.Fatal("internal receipt became merchant/customer deposit", e)
			}
			row, found, e := store.owner.Withdrawal(ctx, store.instance, claim.OperationID())
			if e != nil || !found || row.SignedOrConstructedBytes() != state[key+"-raw"] {
				t.Fatal("consolidation original replaced", e)
			}
			merchantLiveWrite(t, filepath.Join(root, key+"-report.json"), map[string]any{"status": "PASS", "source": l, "target": r, "grouped_inputs": 2, "authorization_groups": 1, "internal_target_excluded_from_customer_deposits": true, "invoice_ownership_preserved": true})
			state[key+"-stage"] = "CONFIRMED"
			save()
			return
		}
		if state[key+"-stage"] != "" {
			t.Fatal("retain original group consolidation; no replay")
		}
		preview, found, e := api.ConsolidationPreview(ctx, rate, limits)
		if e != nil || !found || preview.FinancialAuthorization() || preview.ReservationCreated() {
			t.Fatal("merchant bounded group preview", e)
		}
		plan := preview.Plan()
		if len(plan.Inputs()) != 2 {
			t.Fatal("two eligible grouped inputs required")
		}
		for _, input := range plan.Inputs() {
			if !strings.HasPrefix(input.Script, "5320") {
				t.Fatal("expected grouped treasury input")
			}
		}
		comparison, e := preview.Comparison()
		if e != nil {
			t.Fatal(e)
		}
		merchantLiveWrite(t, filepath.Join(root, key+"-comparison.json"), comparison)
		state[key+"-stage"] = "INTENT"
		save()
		if _, e = api.AuthorizeConsolidation(ctx, ConsolidationAuthorization{LocalID: local, Preview: preview, FeeLimits: limits, Authorize: true}); e != nil {
			t.Fatal(e)
		}
		pipeline, e := api.Pipeline(ctx, local)
		if e != nil {
			t.Fatal(e)
		}
		claim, e := pipeline.Claim(ctx)
		if e != nil {
			t.Fatal(e)
		}
		state[key+"-operation"] = claim.OperationID()
		state[key+"-claim"] = claim.Token()
		state[key+"-stage"] = "CLAIMED"
		save()
		if _, e = pipeline.Reserve(ctx, claim); e != nil {
			t.Fatal("reserve", e)
		}
		if _, e = pipeline.Construct(ctx, claim); e != nil {
			t.Fatal("construct", e)
		}
		if _, e = pipeline.Fund(ctx, claim, rate, true); e != nil {
			t.Fatal("fund", e)
		}
		if _, e = pipeline.Sign(ctx, claim, true); e != nil {
			t.Fatal("sign", e)
		}
		if _, e = pipeline.Validate(ctx, claim); e != nil {
			t.Fatal("validate", e)
		}
		original(key, claim.OperationID())
		raw, e := hex.DecodeString(state[key+"-raw"])
		if e != nil {
			t.Fatal(e)
		}
		tx, e := transactions.Decode(raw, transactions.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		measurement, e := exchange.MeasureAuthorization(tx, plan.Inputs())
		if e != nil || measurement.AuthorizationGroups != 1 || measurement.MercaWeaveInputs != 2 {
			t.Fatal("actual native grouped transaction", e)
		}
		state[key+"-stage"] = "SIGNED"
		save()
		if _, e = pipeline.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("original grouped submission; no replay", e)
		}
		state[key+"-stage"] = "SUBMITTED"
		save()
		return
	}
	if strings.HasPrefix(mode, "treasury-") {
		public := filepath.Join(root, "cold-public")
		manifest := merchantLiveManifest(t, filepath.Join(public, "manifest.json"), profile)
		record, e := manifest.Record()
		if e != nil {
			t.Fatal(e)
		}
		coldAddress, e := addresses.Parse(record["owner_anchor"].(string), profile)
		if e != nil {
			t.Fatal(e)
		}
		verifier, e := exchange.NewConfiguredOfflineVerifier(manifest.Digest(), "owned-merchant-operator", "sdk10-merchant-actual-backup-restore", true)
		if e != nil {
			t.Fatal(e)
		}
		engine, e := exchange.NewTreasuryService(ctx, registry, finance, exchange.TreasuryOptions{CustodyVerifier: verifier, AllowedDestinations: []addresses.Address{coldAddress}, LiquidityPolicy: exchange.LiquidityPolicy{Minimum: value(100), Target: value(1000), Maximum: value(10000)}})
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewColdTreasury(ctx, store, "merchant-a", engine)
		if e != nil {
			t.Fatal(e)
		}
		api, e := NewFinanceAPI(ctx, client, service)
		if e != nil {
			t.Fatal(e)
		}
		if e = api.RegisterCustody(ctx, "owned-cold", manifest, true); e != nil {
			t.Fatal("scoped public custody registration", e)
		}
		if mode == "treasury-request" {
			if state["merchant-cold-in-stage"] != "" {
				t.Fatal("retain original cold replenishment request")
			}
			state["merchant-cold-in-stage"] = "INTENT"
			save()
			request, e := api.RequestReplenishment(ctx, ReplenishmentRequest{LocalID: "owned-cold-in", CustodyLocalID: "owned-cold", Amount: value(200), FeeLimits: limits, Authorize: true})
			if e != nil {
				t.Fatal(e)
			}
			v, e := request.Record()
			if e != nil {
				t.Fatal(e)
			}
			merchantLiveWrite(t, filepath.Join(public, "request.json"), v)
			state["merchant-cold-in-stage"] = "REQUESTED"
			save()
			return
		}
		if mode == "treasury-import" {
			const key = "merchant-cold-in"
			if state[key+"-stage"] != "REQUESTED" {
				t.Fatal("original request state required")
			}
			claim, e := api.ClaimReplenishment(ctx, "owned-cold-in")
			if e != nil {
				t.Fatal(e)
			}
			state[key+"-operation"] = claim.OperationID()
			state[key+"-claim"] = claim.Token()
			state[key+"-stage"] = "CLAIMED"
			save()
			raw, e := os.ReadFile(filepath.Join(public, "signed-psbt.json"))
			if e != nil {
				t.Fatal(e)
			}
			signed, e := exchange.ParseTreasuryEnvelope(raw)
			if e != nil {
				t.Fatal(e)
			}
			operation, e := api.ImportReplenishment(ctx, "owned-cold-in", claim, signed, true)
			if e != nil || operation.State() != "VALIDATED" {
				t.Fatal("original signed merchant PSBT import", e)
			}
			original(key, claim.OperationID())
			state[key+"-stage"] = "VALIDATED"
			save()
			return
		}
		if mode == "treasury-send" {
			const key = "merchant-cold-in"
			if state[key+"-stage"] != "VALIDATED" {
				t.Fatal("preserve original replenishment; no replay")
			}
			claim, e := exchange.NewOperationClaim(state[key+"-operation"], state[key+"-claim"])
			if e != nil {
				t.Fatal(e)
			}
			if _, e = api.BroadcastReplenishment(ctx, "owned-cold-in", claim, true); e != nil {
				t.Fatal("original merchant cold submission; no replay", e)
			}
			state[key+"-stage"] = "SUBMITTED"
			save()
			return
		}
		if mode == "treasury-confirm" || mode == "treasury-out-confirm" {
			key, local := "merchant-cold-in", "owned-cold-in"
			if mode == "treasury-out-confirm" {
				key, local = "merchant-cold-out", "owned-cold-out"
			}
			pipeline, e := api.Pipeline(ctx, local)
			if e != nil {
				t.Fatal(e)
			}
			claim, e := exchange.NewOperationClaim(state[key+"-operation"], state[key+"-claim"])
			if e != nil {
				t.Fatal(e)
			}
			operation, e := pipeline.Reconcile(ctx, claim)
			if e != nil || operation.State() != "CONFIRMED" {
				t.Fatal("original cold operation confirmation", e)
			}
			row, found, e := store.owner.Withdrawal(ctx, store.instance, claim.OperationID())
			if e != nil || !found || row.SignedOrConstructedBytes() != state[key+"-raw"] {
				t.Fatal("original cold evidence changed", e)
			}
			report := drain(finance)
			v, _ := report.Record()
			merchantLiveWrite(t, filepath.Join(root, key+"-report.json"), map[string]any{"status": "PASS", "original_bytes_preserved": true, "online_retains_cold_keys_or_rpc": false, "namespaced_custody_id": record["custody_id"], "manifest_digest": manifest.Digest(), "finance": v})
			state[key+"-stage"] = "CONFIRMED"
			save()
			return
		}
		if mode == "treasury-out" {
			const key = "merchant-cold-out"
			if state[key+"-stage"] != "" {
				t.Fatal("retain original cold transfer; no replay")
			}
			state[key+"-stage"] = "INTENT"
			save()
			if _, e = api.AuthorizeTransfer(ctx, TreasuryAuthorization{LocalID: "owned-cold-out", CustodyLocalID: "owned-cold", Destination: coldAddress, Amount: value(200), FeeLimits: limits, Authorize: true}); e != nil {
				t.Fatal(e)
			}
			pipeline, e := api.Pipeline(ctx, "owned-cold-out")
			if e != nil {
				t.Fatal(e)
			}
			claim, e := pipeline.Claim(ctx)
			if e != nil {
				t.Fatal(e)
			}
			state[key+"-operation"] = claim.OperationID()
			state[key+"-claim"] = claim.Token()
			state[key+"-stage"] = "CLAIMED"
			save()
			if _, e = pipeline.Reserve(ctx, claim); e != nil {
				t.Fatal("reserve", e)
			}
			if _, e = pipeline.Construct(ctx, claim); e != nil {
				t.Fatal("construct", e)
			}
			if _, e = pipeline.Fund(ctx, claim, rate, true); e != nil {
				t.Fatal("fund", e)
			}
			if _, e = pipeline.Sign(ctx, claim, true); e != nil {
				t.Fatal("sign", e)
			}
			if _, e = pipeline.Validate(ctx, claim); e != nil {
				t.Fatal("validate", e)
			}
			original(key, claim.OperationID())
			state[key+"-stage"] = "SIGNED"
			save()
			if _, e = pipeline.Broadcast(ctx, claim, true); e != nil {
				t.Fatal("original merchant cold transfer; no replay", e)
			}
			state[key+"-stage"] = "SUBMITTED"
			save()
			return
		}
		t.Fatal("unknown merchant treasury stage", mode)
	}
	if strings.HasPrefix(mode, "payout-") {
		zero := int64(0)
		policy, e := exchange.NewBatchPolicy(exchange.BatchPolicyOptions{MaximumSize: 2, IntervalSeconds: &zero})
		if e != nil {
			t.Fatal(e)
		}
		engine, e := exchange.NewBatchWithdrawalService(ctx, registry, finance, policy, exchange.WithdrawalOptions{})
		if e != nil {
			t.Fatal(e)
		}
		service, e := NewPayouts(ctx, store, "merchant-a", engine, []addresses.Address{destination}, exchange.LiquidityPolicy{Minimum: value(100), Target: value(1000), Maximum: value(10000)}, "owned-payouts-v1", true)
		if e != nil {
			t.Fatal(e)
		}
		api, e := NewFinanceAPI(ctx, client, service)
		if e != nil {
			t.Fatal(e)
		}
		const local = "owned-repeated-payouts"
		const key = "payout-batch"
		if mode == "payout-confirm" {
			pipeline, e := api.Pipeline(ctx, local)
			if e != nil {
				t.Fatal(e)
			}
			claim, e := exchange.NewOperationClaim(state[key+"-operation"], state[key+"-claim"])
			if e != nil {
				t.Fatal(e)
			}
			operation, e := pipeline.Reconcile(ctx, claim)
			if e != nil || operation.State() != "CONFIRMED" {
				t.Fatal("original batch confirmation", e)
			}
			members, e := store.owner.BatchMemberRows(ctx, store.instance, claim.OperationID())
			if e != nil || len(members) != 2 {
				t.Fatal("immutable payout membership", e)
			}
			fee := int64(0)
			for _, member := range members {
				if member.State() != "CONFIRMED" {
					t.Fatal("payout member not confirmed")
				}
				f, ok, e := member.NetworkFee()
				if e != nil || !ok {
					t.Fatal(e)
				}
				fee += f.Units()
			}
			if strconv.FormatInt(fee, 10) != state[key+"-fee"] {
				t.Fatal("fee allocation does not conserve original fee")
			}
			report := drain(finance)
			record, _ := report.Record()
			merchantLiveWrite(t, filepath.Join(root, key+"-report.json"), map[string]any{"status": "PASS", "ordered_repeated_destinations": true, "members": 2, "allocated_fee_base_units": fee, "finance": record})
			state[key+"-stage"] = "CONFIRMED"
			save()
			return
		}
		if state[key+"-stage"] != "" {
			t.Fatal("retain original payout batch; no replay")
		}
		state[key+"-stage"] = "INTENT"
		save()
		for _, local := range []string{"owned-payout-a", "owned-payout-b"} {
			if _, e = api.AuthorizePayout(ctx, PayoutAuthorization{LocalID: local, Destination: destination, Amount: value(100), FeeLimits: limits, Authorize: true}); e != nil {
				t.Fatal(e)
			}
			if e = api.Enqueue(ctx, local, false, true); e != nil {
				t.Fatal(e)
			}
		}
		schedule, e := api.PreviewSchedule(ctx, nil, 2)
		if e != nil || len(schedule) != 1 || len(schedule[0]) != 2 {
			t.Fatal("bounded scoped scheduling", e)
		}
		if _, e = api.AuthorizeBatch(ctx, PayoutBatchAuthorization{LocalID: local, PayoutIDs: []string{"owned-payout-a", "owned-payout-b"}, FeeLimits: limits, Authorize: true}); e != nil {
			t.Fatal(e)
		}
		pipeline, e := api.Pipeline(ctx, local)
		if e != nil {
			t.Fatal(e)
		}
		claim, e := pipeline.Claim(ctx)
		if e != nil {
			t.Fatal(e)
		}
		state[key+"-operation"] = claim.OperationID()
		state[key+"-claim"] = claim.Token()
		state[key+"-stage"] = "CLAIMED"
		save()
		if _, e = pipeline.Reserve(ctx, claim); e != nil {
			t.Fatal("reserve", e)
		}
		if _, e = pipeline.Construct(ctx, claim); e != nil {
			t.Fatal("construct", e)
		}
		if _, e = pipeline.Fund(ctx, claim, rate, true); e != nil {
			t.Fatal("fund", e)
		}
		if _, e = pipeline.Sign(ctx, claim, true); e != nil {
			t.Fatal("sign", e)
		}
		if _, e = pipeline.Validate(ctx, claim); e != nil {
			t.Fatal("validate", e)
		}
		original(key, claim.OperationID())
		state[key+"-stage"] = "SIGNED"
		save()
		if _, e = pipeline.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("original payout submission; no replay", e)
		}
		state[key+"-stage"] = "SUBMITTED"
		save()
		return
	}
	t.Fatal("unimplemented explicit financial qualification stage", mode)
}
