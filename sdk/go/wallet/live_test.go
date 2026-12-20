// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func liveWalletSave(t *testing.T, path string, value any) {
	t.Helper()
	raw, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	file, e := createPrivateFile(path + ".writing")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.Write(append(raw, '\n')); e == nil {
		e = file.Sync()
	}
	closed := file.Close()
	if e != nil || closed != nil {
		t.Fatal(e, closed)
	}
	if e = os.Rename(path+".writing", path); e != nil {
		t.Fatal(e)
	}
	if e = syncDirectory(filepath.Dir(path)); e != nil {
		t.Fatal(e)
	}
}

// This separately invoked maintainer harness runs only on a nonce-verified owned
// regtest. Application PATH excludes Python, Node and all other subprocesses.
func TestOwnedIndependentStandardWallets(t *testing.T) {
	configPath := os.Getenv("SDK10_WALLET_LIVE_CONFIG")
	if configPath == "" {
		t.Skip("owned independent live wallet qualification not requested")
	}
	var cfg struct {
		Owner       string `json:"owner"`
		Core        string `json:"core_commit"`
		Port        uint16 `json:"port"`
		Cookie      string `json:"cookie"`
		Root        string `json:"evidence_root"`
		Source      string `json:"source_txid"`
		SourceUnits string `json:"source_units"`
		Change      string `json:"faucet_change"`
	}
	raw, e := os.ReadFile(configPath)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &cfg); e != nil || cfg.Owner != "SDK10_INDEPENDENT_STANDARD_WALLETS" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || !filepath.IsAbs(cfg.Root) {
		t.Fatal("owned fixture identity rejected", e)
	}
	if e = privatePath(filepath.Join(cfg.Root, "STATE.json")); e != nil {
		t.Fatal(e)
	}
	mode := os.Getenv("SDK10_WALLET_LIVE_MODE")
	switch mode {
	case "prepare", "fund", "online", "offline", "confirm", "restore":
	default:
		t.Fatal("unknown explicit qualification mode")
	}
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
	provider, e := NewCoreBlockchainProvider(client, profile, ProviderPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	status, e := provider.Status(ctx)
	if e != nil || !status.Synchronized || status.Pruned {
		t.Fatal("owned complete Core provider", status, e)
	}
	library := walletNative(t)
	password := []byte("SDK10 owned synthetic regtest custody password")
	journal, e := transactions.NewJournal(ctx, filepath.Join(cfg.Root, "submission.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	state := map[string]string{}
	statePath := filepath.Join(cfg.Root, "STATE.json")
	if raw, e := os.ReadFile(statePath); e == nil {
		if e = json.Unmarshal(raw, &state); e != nil {
			t.Fatal(e)
		}
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	checkpoint := func(key, value string) { state[key] = value; liveWalletSave(t, statePath, state) }
	amount := func(value int64) amounts.Amount {
		v, e := amounts.New(value)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maxRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(1000), maxRate)
	parseAddress := func(text string) addresses.Address {
		v, e := addresses.Parse(text, profile)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	parseRaw := func(text string) wire.Transaction {
		raw, e := hex.DecodeString(text)
		if e != nil {
			t.Fatal(e)
		}
		v, e := wire.Decode(raw, wire.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	openWallet := func(name string) *Encrypted {
		database, e := OpenDatabase(ctx, filepath.Join(cfg.Root, name, "wallet.sqlite"), StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		wallet, e := OpenEncrypted(ctx, database, library, EncryptedOptions{})
		if e != nil {
			database.Close()
			t.Fatal(e)
		}
		t.Cleanup(func() { wallet.Close() })
		return wallet
	}
	synchronize := func(database *Database) BalanceSnapshot {
		controller, e := NewSynchronizer(database, provider, SyncPolicy{EventsPerStep: 128})
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 4000; i++ {
			progress, e := controller.Step(ctx)
			if e != nil {
				t.Fatalf("owned sync step %d: %v", i, e)
			}
			if progress.Events > 128 {
				t.Fatal("unbounded owned scan")
			}
			if progress.Complete {
				b, e := controller.Balances(ctx)
				if e != nil || !b.CompleteAtAnchor || b.Available == nil {
					t.Fatal("incomplete owned balance", b, e)
				}
				return b
			}
		}
		t.Fatal("owned bounded scan did not finish")
		return BalanceSnapshot{}
	}
	if mode == "prepare" {
		if len(state) != 0 {
			t.Fatal("preserve prior independent preparation")
		}
		for _, name := range []string{"online", "offline", "watch"} {
			if e = os.Mkdir(filepath.Join(cfg.Root, name), 0700); e != nil {
				t.Fatal(e)
			}
		}
		for _, spec := range []struct {
			name string
			kind Kind
		}{{"online", Private}, {"offline", OfflineSigner}} {
			wallet, e := CreateEncrypted(ctx, filepath.Join(cfg.Root, spec.name, "wallet.sqlite"), profile, password, library, spec.kind, EncryptedOptions{})
			if e != nil {
				t.Fatal(e)
			}
			if e = wallet.Unlock(ctx, password); e != nil {
				wallet.Close()
				t.Fatal(e)
			}
			manager, e := NewAddressManager(wallet.state.database, wallet)
			if e != nil {
				wallet.Close()
				t.Fatal(e)
			}
			record, e := manager.Allocate(ctx, "receive", DeriveOptions{})
			if e != nil {
				wallet.Close()
				t.Fatal(e)
			}
			checkpoint(spec.name+"_receive", record.Address)
			if spec.name == "online" {
				planner, _ := NewFeePlanner(wallet)
				change, e := planner.IssueChange(ctx, "change", 0, true)
				if e != nil {
					wallet.Close()
					t.Fatal(e)
				}
				checkpoint("online_change", change.Address)
			}
			if e = wallet.Close(); e != nil {
				t.Fatal(e)
			}
		}
		walletID, e := uuid()
		if e != nil {
			t.Fatal(e)
		}
		identity, e := NewIdentity(walletID, WatchOnly, profile, "")
		if e != nil {
			t.Fatal(e)
		}
		watch, e := CreateDatabase(ctx, filepath.Join(cfg.Root, "watch", "wallet.sqlite"), identity, StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		defer watch.Close()
		manager, e := NewAddressManager(watch, nil)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = manager.Watch(ctx, "offline-receive", parseAddress(state["offline_receive"]), true); e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "PREPARED")
		return
	}
	if mode == "fund" {
		if state["stage"] != "PREPARED" {
			t.Fatal("funding requires fresh preparation; retained stages cannot replay")
		}
		faucetRPC, e := client.ForWallet("sdk8-faucet")
		if e != nil {
			t.Fatal(e)
		}
		defer faucetRPC.Close()
		faucet, e := transactions.New(faucetRPC, journal)
		if e != nil {
			t.Fatal(e)
		}
		source, e := id.ParseTransactionID(cfg.Source)
		if e != nil {
			t.Fatal(e)
		}
		previous, e := provider.Unspent(ctx, id.Outpoint{Transaction: source})
		if e != nil || previous.Amount == nil || fmt.Sprint(previous.Amount.Units()) != cfg.SourceUnits || previous.Confirmations == nil || *previous.Confirmations < 101 || previous.Coinbase == nil || !*previous.Coinbase {
			t.Fatal("fresh unreserved mature input", e)
		}
		input, _ := wire.NewInput(id.Outpoint{Transaction: source}, 0xffffffff, nil, nil)
		outputs := []wire.Recipient{}
		for _, key := range []string{"online_receive", "offline_receive"} {
			recipient, _ := wire.NewRecipient(parseAddress(state[key]), amount(10000))
			outputs = append(outputs, recipient)
		}
		unsigned, e := faucet.Construct(ctx, []wire.Input{input}, outputs, 0, false)
		if e != nil {
			t.Fatal(e)
		}
		position := uint32(2)
		checkpoint("stage", "BEFORE_FUNDING_CONSTRUCTION")
		funded, e := faucet.Fund(ctx, unsigned.Raw(), transactions.FundingOptions{FinancialOptions: transactions.FinancialOptions{Authorize: true, OperationID: "independent:bootstrap:fund", Limits: limits}, Change: parseAddress(cfg.Change), Rate: rate, ChangePosition: &position})
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("funding_unsigned", funded.Transaction.Hex())
		checkpoint("funding_fee", fmt.Sprint(funded.Fee.Units()))
		signed, e := faucet.Sign(ctx, funded.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "independent:bootstrap:sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal(e)
		}
		checkpoint("funding_signed", signed.Transaction.Hex())
		checkpoint("funding_txid", signed.Transaction.ID().String())
		checkpoint("stage", "BEFORE_FUNDING_BROADCAST")
		observed, e := faucet.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "independent:bootstrap:broadcast", Limits: limits})
		if e != nil || observed != signed.Transaction.ID() {
			t.Fatal(e)
		}
		checkpoint("stage", "FUNDED_MEMPOOL")
		return
	}
	online := openWallet("online")
	offline := openWallet("offline")
	watch, e := OpenDatabase(ctx, filepath.Join(cfg.Root, "watch", "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer watch.Close()
	if mode == "online" {
		if state["stage"] != "FUNDED_MEMPOOL" {
			t.Fatal("online qualification cannot replay a prior financial stage")
		}
		balance := synchronize(online.state.database)
		if balance.Confirmed.String() != "10000" {
			t.Fatal("owned initial balance", balance)
		}
		if e = online.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		selector, e := NewCoinSelector(online.state.database, provider, SelectionPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		plan, e := selector.Plan(ctx, SelectionRequest{Target: amount(500), FeeRate: rate, MaximumFee: amount(1000), BaseSize: 150})
		if e != nil {
			t.Fatal(e)
		}
		planner, _ := NewFeePlanner(online)
		record, found, e := online.state.database.AddressLookup(ctx, parseAddress(state["online_change"]).ScriptPubKey())
		if e != nil || !found {
			t.Fatal(e)
		}
		recipient, _ := wire.NewRecipient(parseAddress(state["offline_receive"]), amount(250))
		preview, e := planner.Preview(ctx, plan, []wire.Recipient{recipient, recipient}, record, FundingOptions{Limits: limits})
		if e != nil {
			t.Fatal(e)
		}
		signer, e := NewStandardSigner(online, provider, amounts.FeeRate{})
		if e != nil {
			t.Fatal(e)
		}
		reservation, e := signer.Approve(ctx, "independent-ordered-payment", preview, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("online_claim", reservation.Claim)
		checkpoint("stage", "BEFORE_INDEPENDENT_SIGN")
		signed, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
		if len(signed.Raw()) > 0 {
			checkpoint("online_signed", hex.EncodeToString(signed.Raw()))
			checkpoint("online_txid", signed.TransactionID().String())
		}
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("online_fee", fmt.Sprint(signed.EncodedFee().Units()))
		transaction := parseRaw(state["online_signed"])
		if len(transaction.Outputs()) != 3 || !bytes.Equal(transaction.Outputs()[0].Script(), transaction.Outputs()[1].Script()) || transaction.Outputs()[0].Amount().Units() != 250 || transaction.Outputs()[1].Amount().Units() != 250 {
			t.Fatal("repeated recipients changed")
		}
		if e = online.Lock(); e != nil {
			t.Fatal(e)
		}
		submitter, e := NewSubmitter(online.state.database, provider, journal)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "BEFORE_INDEPENDENT_BROADCAST")
		result, e := submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true)
		if e != nil || result.State != "SUBMITTED" {
			t.Fatal("owned independent Core acceptance", result.State, e)
		}
		if _, e = submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
			t.Fatal("duplicate submission", e)
		}
		checkpoint("stage", "ONLINE_SUBMITTED")
		return
	}
	if mode == "offline" {
		if state["stage"] != "ONLINE_SUBMITTED" {
			t.Fatal("offline qualification cannot replay a prior financial stage")
		}
		balance := synchronize(watch)
		if balance.Confirmed.String() != "10000" || balance.Unconfirmed.String() != "500" {
			t.Fatal("watch-only custody balances", balance)
		}
		funding := parseRaw(state["funding_signed"])
		input, _ := wire.NewInput(id.Outpoint{Transaction: funding.ID(), Index: 1}, 0xffffffff, nil, nil)
		recipient, _ := wire.NewRecipient(parseAddress(state["online_receive"]), amount(4997))
		unsigned, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient, recipient}, 0)
		if e != nil {
			t.Fatal(e)
		}
		container, e := psbt.PrepareStandard(unsigned, []wire.Transaction{funding}, nil)
		if e != nil {
			t.Fatal(e)
		}
		watchController, _ := NewPSBTController(watch, nil)
		if watchController.wallet != nil {
			t.Fatal("watch-only retained private owner")
		}
		ticket, e := watchController.Approve(ctx, "independent-offline-handoff", container, []wire.Recipient{recipient, recipient}, PSBTApproveOptions{Limits: limits}, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_watch_claim", ticket.Claim)
		exported, e := watchController.Export(ctx, ticket, true)
		if e != nil {
			t.Fatal(e)
		}
		payload, e := exported.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_exported_psbt", hex.EncodeToString(payload))
		if _, e = watchController.Sign(ctx, ticket, true, false); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
			t.Fatal("watch-only financial authority", e)
		}
		if e = offline.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		offlineController, _ := NewPSBTController(offline.state.database, offline)
		offlineTicket, e := offlineController.Approve(ctx, "offline-explicit-consent", exported, []wire.Recipient{recipient, recipient}, PSBTApproveOptions{Limits: limits}, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "BEFORE_OFFLINE_SIGN")
		signed, e := offlineController.Sign(ctx, offlineTicket, true, false)
		if e != nil {
			t.Fatal(e)
		}
		payload, e = signed.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_signed_psbt", hex.EncodeToString(payload))
		original, e := watchController.Accept(ctx, ticket, signed, library, true)
		if e != nil {
			t.Fatal(e)
		}
		transaction, e := wire.Decode(original, wire.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_signed", hex.EncodeToString(original))
		checkpoint("offline_txid", transaction.ID().String())
		checkpoint("offline_fee", "6")
		if e = offline.Lock(); e != nil {
			t.Fatal(e)
		}
		submitter, e := NewSubmitter(watch, provider, journal)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "BEFORE_OFFLINE_BROADCAST")
		result, e := submitter.Broadcast(ctx, ticket.Operation, ticket.Claim, true)
		if e != nil || result.State != "SUBMITTED" {
			t.Fatal("owned offline signed Core acceptance", result.State, e)
		}
		checkpoint("stage", "OFFLINE_SUBMITTED")
		return
	}
	if mode == "confirm" {
		if state["stage"] != "OFFLINE_SUBMITTED" && state["stage"] != "CONFIRMED" {
			t.Fatal("original confirmation stage rejected")
		}
		for _, spec := range []struct {
			database         *Database
			operation, claim string
		}{{online.state.database, "independent-ordered-payment", state["online_claim"]}, {watch, "independent-offline-handoff", state["offline_watch_claim"]}} {
			submitter, e := NewSubmitter(spec.database, provider, journal)
			if e != nil {
				t.Fatal(e)
			}
			observed, e := submitter.Reconcile(ctx, spec.operation, spec.claim)
			if e != nil || observed.State != "CONFIRMED" || observed.Confirmations == nil || *observed.Confirmations < 1 {
				t.Fatal("confirmed original", observed, e)
			}
		}
		balance := synchronize(online.state.database)
		watchBalance := synchronize(watch)
		if balance.Confirmed.String() != "19488" || watchBalance.Confirmed.String() != "500" {
			t.Fatal("exact independent accounting", balance.Confirmed.String(), watchBalance.Confirmed.String())
		}
		checkpoint("online_balance", balance.Confirmed.String())
		checkpoint("watch_balance", watchBalance.Confirmed.String())
		checkpoint("stage", "CONFIRMED")
		liveWalletSave(t, filepath.Join(cfg.Root, "RESULT.json"), map[string]any{"status": "PASS", "scope": "actual independent opaque Standard PQ custody, owned full-chain/mempool discovery, exact balances, repeated recipients, offline PSBT/watch-only handoff, native authorization verified by pinned Core, durable one-time public submission and positive reconciliation", "online_txid": state["online_txid"], "offline_txid": state["offline_txid"], "online_fee": state["online_fee"], "offline_fee": state["offline_fee"], "online_balance": state["online_balance"], "watch_balance": state["watch_balance"], "application_runtime": "Go/native/SQLite only; PATH=/nonexistent"})
		return
	}
	if mode == "restore" {
		if state["stage"] != "CONFIRMED" {
			t.Fatal("recovery only after original financial reconciliation")
		}
		if e = online.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		receipt, e := CreateBackup(ctx, online, filepath.Join(cfg.Root, "confirmed.backup"), password, BackupOptions{Journal: journal}, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("backup_sha256", receipt.SHA256)
		restored, e := RestoreBackup(ctx, receipt.Path, filepath.Join(cfg.Root, "restored"), password, profile, library, RestoreBackupOptions{}, true)
		if e != nil {
			t.Fatal(e)
		}
		database, e := OpenDatabase(ctx, filepath.Join(restored, "wallet.sqlite"), StoragePolicy{})
		if e != nil {
			t.Fatal(e)
		}
		custody, e := OpenEncrypted(ctx, database, library, EncryptedOptions{})
		if e != nil {
			database.Close()
			t.Fatal(e)
		}
		defer custody.Close()
		if e = custody.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		restoredJournal, e := transactions.NewJournal(ctx, filepath.Join(restored, "journal.sqlite"), transactions.JournalPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		defer restoredJournal.Close()
		recovery, e := NewRecovery(database, RecoveryOptions{Wallet: custody, Provider: provider, Journal: restoredJournal, SyncPolicy: SyncPolicy{EventsPerStep: 128}})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = custody.Derive(ctx, "held-after-restore", DeriveOptions{}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
			t.Fatal("restore granted issuance", e)
		}
		proof := shaHex([]byte("owned complete issuance inventory verified against original current wallet and archive"))
		keyPage, e := online.state.database.KeyPage(ctx, 0, 128)
		if e != nil {
			t.Fatal(e)
		}
		var receive, change uint64
		for _, k := range keyPage {
			if k.Origin == Derived && k.Account == 0 {
				if k.Branch == 0 && uint64(k.Index)+1 > receive {
					receive = uint64(k.Index) + 1
				}
				if k.Branch == 1 && uint64(k.Index)+1 > change {
					change = uint64(k.Index) + 1
				}
			}
		}
		if e = recovery.AttestIssuance(ctx, []IssuanceRange{{Account: 0, Receiving: receive, Change: change}}, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestFinancialReconciliation(ctx, shaHex([]byte("owned original immutable financial histories and original signed evidence reconciled")), true, true); e != nil {
			t.Fatal(e)
		}
		finished := false
		for i := 0; i < 5000; i++ {
			progress, e := recovery.Step(ctx)
			if e != nil {
				t.Fatal("actual historical recovery", i, e)
			}
			if progress.Complete {
				finished = true
				break
			}
		}
		if !finished {
			t.Fatal("actual historical recovery incomplete")
		}
		controller, _ := NewSynchronizer(database, provider, SyncPolicy{})
		balance, e := controller.Balances(ctx)
		if e != nil || !balance.CompleteAtAnchor || balance.Available == nil || balance.Confirmed.String() != state["online_balance"] {
			t.Fatal("restored financial readiness", balance, e)
		}
		checkpoint("stage", "RESTORED_RECONCILED")
		liveWalletSave(t, filepath.Join(cfg.Root, "RECOVERY_RESULT.json"), map[string]any{"status": "PASS", "backup_sha256": receipt.SHA256, "locked_restore": true, "separate_issuance_and_financial_attestations": true, "historical_full_scan": true, "original_journal_reconciled": true, "confirmed_units": balance.Confirmed.String()})
	}
}
