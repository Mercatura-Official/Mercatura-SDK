// SPDX-License-Identifier: MIT
package transactions_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	tx "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func savePrivate(t *testing.T, path string, value any) {
	t.Helper()
	raw, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	file, e := os.OpenFile(path+".writing", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.Write(append(raw, '\n')); e == nil {
		e = file.Sync()
	}
	closeError := file.Close()
	if e != nil || closeError != nil {
		t.Fatal("durable evidence write", e, closeError)
	}
	if e = os.Rename(path+".writing", path); e != nil {
		t.Fatal(e)
	}
	dir, e := os.Open(filepath.Dir(path))
	if e != nil {
		t.Fatal(e)
	}
	defer dir.Close()
	if e = dir.Sync(); e != nil {
		t.Fatal(e)
	}
}
func TestOwnedGoTransactions(t *testing.T) {
	path := os.Getenv("SDK10_TRANSACTION_LIVE_CONFIG")
	if path == "" {
		t.Skip("owned financial regtest qualification runs separately")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var cfg struct {
		Owner         string `json:"owner"`
		Core          string `json:"core_commit"`
		Port          uint16 `json:"port"`
		Cookie        string `json:"cookie"`
		EvidenceRoot  string `json:"evidence_root"`
		Source        string `json:"source_txid"`
		SourceUnits   string `json:"source_units"`
		FaucetChange  string `json:"faucet_change"`
		InitialHeight int64  `json:"initial_height"`
	}
	if e = json.Unmarshal(raw, &cfg); e != nil || cfg.Owner != "SDK10_OWNED_CORE_FINANCE" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || cfg.InitialHeight < 178 || !filepath.IsAbs(cfg.EvidenceRoot) {
		t.Fatal("owned configuration rejected", e)
	}
	mode := os.Getenv("SDK10_TRANSACTION_LIVE_MODE")
	if mode != "bootstrap" && mode != "run" && mode != "confirm" && mode != "draft" && mode != "correction" {
		t.Fatal("unknown owned application mode")
	}
	meta, e := os.Lstat(cfg.EvidenceRoot)
	if e != nil || !meta.IsDir() || meta.Mode().Perm()&0077 != 0 || meta.Mode()&os.ModeSymlink != 0 {
		t.Fatal("private evidence directory rejected", e)
	}
	p, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	endpoint, e := rpc.NewEndpoint(p, rpc.EndpointOptions{Port: cfg.Port})
	if e != nil {
		t.Fatal(e)
	}
	credentials, e := rpc.NewCookieCredentials(cfg.Cookie)
	if e != nil {
		t.Fatal(e)
	}
	root, e := rpc.New(endpoint, credentials, rpc.Config{DisableRetries: true, Timeout: 30 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	ctx := context.Background()
	journal, e := tx.NewJournal(ctx, filepath.Join(cfg.EvidenceRoot, "submission.sqlite"), tx.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	owner, e := tx.NewCoreWallet(root, journal)
	if e != nil {
		t.Fatal(e)
	}
	statePath := filepath.Join(cfg.EvidenceRoot, "STATE.json")
	state := map[string]string{}
	if b, e := os.ReadFile(statePath); e == nil {
		if e = json.Unmarshal(b, &state); e != nil {
			t.Fatal(e)
		}
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	checkpoint := func(key, value string) { state[key] = value; savePrivate(t, statePath, state) }
	inventory, e := owner.Inventory(ctx)
	if e != nil {
		t.Fatal(e)
	}
	financeName := "sdk10-core-finance"
	found := false
	for _, name := range inventory.Loaded {
		found = found || name == financeName
	}
	if !found {
		record, e := journal.Evidence(ctx, "wallet:create")
		if e != nil {
			t.Fatal(e)
		}
		if record != nil {
			t.Fatal("existing create claim requires original lifecycle reconciliation")
		}
		checkpoint("stage", "BEFORE_CREATE")
		if _, e = owner.Create(ctx, financeName, "", tx.WalletOperation{Authorize: true, OperationID: "wallet:create"}); e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "CREATED")
	}
	finance, e := owner.ForWallet(financeName)
	if e != nil {
		t.Fatal(e)
	}
	financeRPC, e := root.ForWallet(financeName)
	if e != nil {
		t.Fatal(e)
	}
	defer financeRPC.Close()
	faucetRPC, e := root.ForWallet("sdk8-faucet")
	if e != nil {
		t.Fatal(e)
	}
	defer faucetRPC.Close()
	faucet, e := tx.New(faucetRPC, journal)
	if e != nil {
		t.Fatal(e)
	}
	client, e := tx.New(financeRPC, journal)
	if e != nil {
		t.Fatal(e)
	}
	ready := func(scope *rpc.Client) {
		deadline := time.Now().Add(30 * time.Second)
		for {
			r, e := tx.RequireWalletReady(ctx, scope, false)
			if e == nil && r.Ready {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal("owned wallet not ready", r.Reasons, e)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	ready(financeRPC)
	ready(faucetRPC)
	receive := func(key string) addresses.Address {
		if text := state[key]; text != "" {
			a, e := addresses.Parse(text, p)
			if e != nil {
				t.Fatal(e)
			}
			return a
		}
		id := "receive:" + key
		record, e := journal.Evidence(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		var a addresses.Address
		if record == nil {
			a, e = finance.Receive(ctx, tx.ReceiveOptions{WalletOperation: tx.WalletOperation{Authorize: true, OperationID: id}, Label: "SDK10.6 " + key})
		} else {
			a, e = finance.ReceiveReceipt(ctx, id)
		}
		if e != nil {
			t.Fatal("permanent issuance", key, e)
		}
		checkpoint(key, a.String())
		return a
	}
	fundingRaw := receive("funding_raw")
	fundingPSBT := receive("funding_psbt")
	recipient := receive("recipient")
	change := receive("change")
	amount := func(n int64) amounts.Amount {
		v, e := amounts.New(n)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maximumRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(1000), maximumRate)
	recipientOf := func(a addresses.Address, n int64) tx.Recipient {
		r, e := tx.NewRecipient(a, amount(n))
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	sourceID, e := tx.ParseTransactionID(cfg.Source)
	if e != nil {
		t.Fatal(e)
	}
	decodeHex := func(text string) []byte {
		raw, e := hex.DecodeString(text)
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	resultArtifact := func(id, key string) string {
		v, e := journal.ResultEvidence(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		text, ok := v[key].(string)
		if !ok {
			t.Fatal("original result artifact missing", id, key)
		}
		return text
	}
	begin := func(id string) {
		record, e := journal.Evidence(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		if record != nil {
			t.Fatal("existing financial claim requires original evidence reconciliation", id, record.State)
		}
	}
	submit := func(c *tx.Client, key string, raw []byte) {
		parsed, e := tx.Decode(raw, tx.Limits{MaximumBytes: tx.MaxRawBytes, MaximumInputs: 1000, MaximumOutputs: 1000})
		if e != nil {
			t.Fatal(e)
		}
		checkpoint(key+"_signed", hex.EncodeToString(raw))
		checkpoint(key+"_txid", parsed.ID().String())
		id := key + ":broadcast"
		record, e := journal.Evidence(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		if record == nil {
			acceptance, e := c.TestAcceptance(ctx, raw, limits)
			if e != nil || acceptance["allowed"] != true {
				t.Fatal("pinned Core acceptance", acceptance, e)
			}
			checkpoint("stage", "BEFORE_"+strings.ToUpper(key)+"_BROADCAST")
			observed, e := c.Broadcast(ctx, raw, tx.FinancialOptions{Authorize: true, OperationID: id, Limits: limits})
			if e != nil || observed != parsed.ID() {
				t.Fatal("original broadcast", e)
			}
		}
		observation, e := c.Reconcile(ctx, id)
		if e != nil || observation != tx.MempoolObserved && observation != tx.Confirmed {
			t.Fatal("original transaction reconciliation", observation, e)
		}
		retained, e := journal.Evidence(ctx, id)
		if e != nil || retained.Evidence()["raw"] != hex.EncodeToString(raw) {
			t.Fatal("submission evidence lost", e)
		}
		checkpoint("stage", strings.ToUpper(key)+"_SUBMITTED")
	}
	if mode == "correction" {
		t.Run("current_readiness_guards_financial_execution", func(t *testing.T) {
			if state["readiness_signed"] != "" {
				submit(client, "readiness", decodeHex(state["readiness_signed"]))
				return
			}
			observer, e := blockchain.NewUTXO(financeRPC)
			if e != nil {
				t.Fatal(e)
			}
			candidates, e := observer.WalletUnspent(ctx, blockchain.UTXOOptions{MaximumOutputs: 20, EligibleOnly: true})
			if e != nil {
				t.Fatal(e)
			}
			var point *tx.Outpoint
			for _, candidate := range candidates {
				if candidate.Amount.Units() >= 1000 && candidate.Confirmations >= 1 {
					p := candidate.Outpoint
					point = &p
					break
				}
			}
			if point == nil {
				t.Fatal("no owned Go finance output for affected-path qualification")
			}
			input, e := tx.NewInput(*point, 4294967295, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			outputs := []tx.Recipient{recipientOf(recipient, 250)}
			unsigned, e := client.Construct(ctx, []tx.Input{input}, outputs, 0, false)
			if e != nil {
				t.Fatal(e)
			}
			begin("readiness:fund")
			checkpoint("stage", "BEFORE_READINESS_FUND")
			position := uint32(1)
			funded, e := client.Fund(ctx, unsigned.Raw(), tx.FundingOptions{FinancialOptions: tx.FinancialOptions{true, "readiness:fund", limits}, Change: change, Rate: rate, ChangePosition: &position})
			if e != nil {
				t.Fatal(e)
			}
			checkpoint("readiness_funded", funded.Transaction.Hex())
			checkpoint("readiness_fee_units", fmt.Sprint(funded.Fee.Units()))
			begin("readiness:sign")
			checkpoint("stage", "BEFORE_READINESS_SIGN")
			signed, e := client.Sign(ctx, funded.Transaction.Raw(), tx.FinancialOptions{true, "readiness:sign", limits})
			if e != nil || !signed.Complete {
				t.Fatal(e)
			}
			if _, e = tx.VerifyOrderedOutputs(signed.Transaction, outputs, funded, change, limits); e != nil {
				t.Fatal(e)
			}
			submit(client, "readiness", signed.Transaction.Raw())
		})
		return
	}
	if mode == "draft" {
		t.Run("zero_input_core_draft_requires_explicit_funding", func(t *testing.T) {
			outputs := []tx.Recipient{recipientOf(recipient, 100)}
			draft, e := client.Construct(ctx, nil, outputs, 0, false)
			if e != nil || !draft.DraftOnly() {
				t.Fatal("Core zero-input draft", e)
			}
			if _, e = tx.Decode(draft.Raw(), tx.Limits{}); e == nil {
				t.Fatal("draft accepted as an ordinary transaction")
			}
			container, e := client.PSBTCreate(ctx, nil, outputs, 0)
			if e != nil {
				t.Fatal("Core PSBT draft", e)
			}
			if _, e = client.PSBTInspect(ctx, container.Encoded(), false); e != nil {
				t.Fatal(e)
			}
			if _, e = client.PSBTInspect(ctx, container.Encoded(), true); e != nil {
				t.Fatal(e)
			}
			begin("draft:fund")
			position := uint32(1)
			funded, e := client.Fund(ctx, draft.Raw(), tx.FundingOptions{FinancialOptions: tx.FinancialOptions{Authorize: true, OperationID: "draft:fund", Limits: limits}, Change: change, Rate: rate, ChangePosition: &position, AddInputs: true})
			if e != nil || funded.Transaction.DraftOnly() || len(funded.Transaction.Inputs()) < 1 {
				t.Fatal("explicitly funded Core draft", e)
			}
			savePrivate(t, filepath.Join(cfg.EvidenceRoot, "DRAFT_QUALIFICATION.json"), map[string]any{"status": "PASS", "unsigned_funded_hex": funded.Transaction.Hex(), "fee_units": fmt.Sprint(funded.Fee.Units()), "financial_signatures": 0, "financial_submissions": 0, "core_input_locks_requested": false})
		})
		return
	}
	if mode == "bootstrap" {
		if state["bootstrap_signed"] != "" {
			submit(faucet, "bootstrap", decodeHex(state["bootstrap_signed"]))
			return
		}
		input, _ := tx.NewInput(tx.Outpoint{Transaction: sourceID}, ^uint32(0), nil, nil)
		utxo, e := blockchain.NewUTXO(faucetRPC)
		if e != nil {
			t.Fatal(e)
		}
		previous, e := utxo.Lookup(ctx, input.Outpoint(), true)
		if e != nil || previous.Amount == nil || fmt.Sprint(previous.Amount.Units()) != cfg.SourceUnits || previous.Confirmations == nil || *previous.Confirmations < 101 {
			t.Fatal("unreserved original mature input", e)
		}
		outputs := []tx.Recipient{recipientOf(fundingRaw, 10000), recipientOf(fundingPSBT, 10000)}
		unsigned, e := faucet.Construct(ctx, []tx.Input{input}, outputs, 0, false)
		if e != nil {
			t.Fatal(e)
		}
		faucetChange, e := addresses.Parse(cfg.FaucetChange, p)
		if e != nil {
			t.Fatal(e)
		}
		position := uint32(2)
		begin("bootstrap:fund")
		checkpoint("stage", "BEFORE_BOOTSTRAP_FUND")
		funded, e := faucet.Fund(ctx, unsigned.Raw(), tx.FundingOptions{FinancialOptions: tx.FinancialOptions{true, "bootstrap:fund", limits}, Change: faucetChange, Rate: rate, ChangePosition: &position})
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("bootstrap_funded", funded.Transaction.Hex())
		checkpoint("bootstrap_fee_units", fmt.Sprint(funded.Fee.Units()))
		begin("bootstrap:sign")
		checkpoint("stage", "BEFORE_BOOTSTRAP_SIGN")
		signed, e := faucet.Sign(ctx, funded.Transaction.Raw(), tx.FinancialOptions{true, "bootstrap:sign", limits})
		if e != nil || !signed.Complete {
			t.Fatal("real Core bootstrap signing", e)
		}
		if resultArtifact("bootstrap:sign", "hex") != signed.Transaction.Hex() {
			t.Fatal("original signing bytes not durable")
		}
		submit(faucet, "bootstrap", signed.Transaction.Raw())
		return
	}
	bootstrap, e := tx.ParseTransactionID(state["bootstrap_txid"])
	if e != nil {
		t.Fatal(e)
	}
	if mode == "run" {
		t.Run("ordered_raw_and_portable_psbt", func(t *testing.T) {
			if state["raw_signed"] != "" {
				submit(client, "raw", decodeHex(state["raw_signed"]))
				return
			}
			input, _ := tx.NewInput(tx.Outpoint{Transaction: bootstrap, Index: 0}, ^uint32(0), nil, nil)
			outputs := []tx.Recipient{recipientOf(recipient, 250), recipientOf(recipient, 250)}
			unsigned, e := client.ConstructOrdered(ctx, []tx.Input{input}, outputs, 0)
			if e != nil {
				t.Fatal(e)
			}
			position := uint32(1)
			begin("raw:fund")
			checkpoint("stage", "BEFORE_RAW_FUND")
			funded, e := client.Fund(ctx, unsigned.Raw(), tx.FundingOptions{FinancialOptions: tx.FinancialOptions{true, "raw:fund", limits}, Change: change, Rate: rate, ChangePosition: &position})
			if e != nil {
				t.Fatal(e)
			}
			checkpoint("raw_funded", funded.Transaction.Hex())
			checkpoint("raw_fee_units", fmt.Sprint(funded.Fee.Units()))
			begin("raw:sign")
			checkpoint("stage", "BEFORE_RAW_SIGN")
			signed, e := client.Sign(ctx, funded.Transaction.Raw(), tx.FinancialOptions{true, "raw:sign", limits})
			if e != nil || !signed.Complete {
				t.Fatal("real Core raw signing", e)
			}
			checkpoint("raw_signature_candidate", signed.Transaction.Hex())
			acceptance, e := client.TestAcceptance(ctx, signed.Transaction.Raw(), limits)
			if e != nil || acceptance["allowed"] != true {
				t.Fatal("native raw authorization acceptance", e)
			}
			begin("raw:psbt-convert")
			checkpoint("stage", "BEFORE_RAW_PSBT_CONVERT")
			converted, e := client.PSBTConvert(ctx, funded.Transaction.Raw(), tx.FinancialOptions{true, "raw:psbt-convert", limits})
			if e != nil {
				t.Fatal("metadata-only conversion", e)
			}
			checkpoint("raw_original_psbt", converted.Encoded())
			begin("raw:psbt-process")
			checkpoint("stage", "BEFORE_RAW_PSBT_PROCESS")
			processed, e := client.PSBTProcess(ctx, converted.Encoded(), tx.FinancialOptions{true, "raw:psbt-process", limits})
			if e != nil {
				t.Fatal("real Core PSBT signing", e)
			}
			checkpoint("raw_signed_psbt", processed.Encoded())
			if processed.Complete == nil {
				t.Fatal("Core completion state lost")
			}
			finalized, e := client.PSBTFinalize(ctx, processed.Encoded())
			if e != nil || finalized.Complete == nil || !*finalized.Complete || finalized.Transaction == nil {
				t.Fatal("PSBT finalization", e)
			}
			indexes, e := tx.VerifyOrderedOutputs(*finalized.Transaction, outputs, funded, change, limits)
			if e != nil || len(indexes) != 2 || indexes[0] != 0 || indexes[1] != 2 {
				t.Fatal("repeated recipient mapping", indexes, e)
			}
			if resultArtifact("raw:psbt-process", "psbt") != processed.Encoded() {
				t.Fatal("PSBT signing evidence lost")
			}
			submit(client, "raw", finalized.Transaction.Raw())
		})
		t.Run("funded_psbt_transaction", func(t *testing.T) {
			if state["psbt_signed"] != "" {
				submit(client, "psbt", decodeHex(state["psbt_signed"]))
				return
			}
			input, _ := tx.NewInput(tx.Outpoint{Transaction: bootstrap, Index: 1}, ^uint32(0), nil, nil)
			outputs := []tx.Recipient{recipientOf(recipient, 500)}
			position := uint32(1)
			begin("psbt:fund")
			checkpoint("stage", "BEFORE_PSBT_FUND")
			funded, e := client.PSBTFund(ctx, []tx.Input{input}, outputs, 0, tx.FundingOptions{FinancialOptions: tx.FinancialOptions{true, "psbt:fund", limits}, Change: change, Rate: rate, ChangePosition: &position})
			if e != nil {
				t.Fatal("Core funded PSBT", e)
			}
			checkpoint("psbt_original_psbt", funded.Encoded())
			checkpoint("psbt_fee_units", fmt.Sprint(funded.Fee.Units()))
			begin("psbt:process")
			checkpoint("stage", "BEFORE_PSBT_PROCESS")
			processed, e := client.PSBTProcess(ctx, funded.Encoded(), tx.FinancialOptions{true, "psbt:process", limits})
			if e != nil {
				t.Fatal(e)
			}
			checkpoint("psbt_signed_psbt", processed.Encoded())
			finalized, e := client.PSBTFinalize(ctx, processed.Encoded())
			if e != nil || finalized.Transaction == nil || finalized.Complete == nil || !*finalized.Complete {
				t.Fatal(e)
			}
			submit(client, "psbt", finalized.Transaction.Raw())
		})
		return
	}
	t.Run("blockchain_and_address_observations", func(t *testing.T) {
		chain, e := blockchain.New(root)
		if e != nil {
			t.Fatal(e)
		}
		observation, e := chain.Observation(ctx)
		if e != nil || !observation.Synchronized() || observation.Height < cfg.InitialHeight {
			t.Fatal("current source-aware chain observation", e)
		}
		header, e := chain.Header(ctx, observation.BestBlockHash)
		if e != nil || header.Height != observation.Height {
			t.Fatal("typed header", e)
		}
		active, e := chain.Confirmations(ctx, observation.BestBlockHash)
		if e != nil || !active.Active || active.Confirmations != 1 || active.Atomic {
			t.Fatal("checked active-chain confirmation", e)
		}
		decoded, e := chain.Block(ctx, observation.BestBlockHash, 2)
		if e != nil || len(decoded.Transactions()) < 1 {
			t.Fatal("decoded block", e)
		}
		raw, e := chain.RawBlock(ctx, observation.BestBlockHash)
		if e != nil || len(raw) < 80 {
			t.Fatal("bounded raw block", e)
		}
		if _, e = chain.BlockStatistics(ctx, observation.BestBlockHash, []string{"subsidy", "totalfee", "total_out"}); e != nil {
			t.Fatal("method-specific base-unit statistics", e)
		}
		if _, e = chain.Emission(ctx); e != nil {
			t.Fatal("method-specific emission", e)
		}
		for _, read := range []func(context.Context) (map[string]any, error){chain.Mempool, chain.Mining, chain.Activations} {
			if _, e = read(ctx); e != nil {
				t.Fatal("owned read-only catalogue", e)
			}
		}
		utxo, e := blockchain.NewUTXO(financeRPC)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = utxo.SetInfo(ctx); e != nil {
			t.Fatal("UTXO-set observation", e)
		}
		candidates, e := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MaximumOutputs: 20})
		if e != nil || !candidates.Complete || len(candidates.Outputs) < 1 {
			t.Fatal("bounded wallet outputs", e)
		}
		validator, e := addresses.NewClient(financeRPC)
		if e != nil {
			t.Fatal(e)
		}
		address, e := validator.Validate(ctx, recipient)
		if e != nil || !address.SyntaxValid || !address.CoreValid || address.Owned != nil {
			t.Fatal("separate address recognition and ownership", e)
		}
	})
	t.Run("original_signed_evidence_and_confirmations", func(t *testing.T) {
		keys := []string{"bootstrap", "raw", "psbt"}
		if state["readiness_txid"] != "" {
			keys = append(keys, "readiness")
		}
		for _, key := range keys {
			c := client
			if key == "bootstrap" {
				c = faucet
			}
			id, e := tx.ParseTransactionID(state[key+"_txid"])
			if e != nil {
				t.Fatal(e)
			}
			actual, e := c.RawTransaction(ctx, id, nil)
			if e != nil || !bytes.Equal(actual.Raw(), decodeHex(state[key+"_signed"])) {
				t.Fatal("original signed bytes changed", key, e)
			}
			status, e := c.Status(ctx, id, 1)
			if e != nil || status.State != tx.ConfirmationRequirementMet {
				t.Fatal("live confirmation", key, status, e)
			}
			observed, e := c.Reconcile(ctx, key+":broadcast")
			if e != nil || observed != tx.Confirmed {
				t.Fatal("confirmed reconciliation", key, e)
			}
		}
		balances, e := finance.Balances(ctx)
		if e != nil || !balances.Available || balances.Confirmed == nil {
			t.Fatal("independent exact wallet accounting", e)
		}
		rawFee, e := strconv.ParseInt(state["raw_fee_units"], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		psbtFee, e := strconv.ParseInt(state["psbt_fee_units"], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		var readinessFee int64
		if state["readiness_fee_units"] != "" {
			readinessFee, e = strconv.ParseInt(state["readiness_fee_units"], 10, 64)
			if e != nil {
				t.Fatal(e)
			}
		}
		if balances.Confirmed.Units() != 20000-rawFee-psbtFee-readinessFee {
			t.Fatal("exact financial reconciliation", balances.Confirmed.Units(), rawFee, psbtFee)
		}
		checkpoint("exact_balance_units", fmt.Sprint(balances.Confirmed.Units()))
		checkpoint("stage", "QUALIFIED")
		savePrivate(t, filepath.Join(cfg.EvidenceRoot, "RESULT.json"), map[string]any{"status": "PASS", "stage": "SDK10.6_CORE_BACKED_FINANCE", "original_signed_bytes_retained": true, "raw_and_psbt_native_authorization_verified_by_core": true, "exact_balance_units": fmt.Sprint(balances.Confirmed.Units()), "application_runtime": "Go; SQLite cgo; no Python or Node dependency", "confirmation_is_guaranteed_finality": false})
	})
}
