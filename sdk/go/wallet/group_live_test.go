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
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// This separately invoked maintainer harness runs only on a nonce-verified owned
// regtest. Application PATH excludes Python, Node and all other subprocesses.
func TestOwnedIndependentGroupWallets(t *testing.T) {
	configPath := os.Getenv("SDK10_GROUP_LIVE_CONFIG")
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
	if e = json.Unmarshal(raw, &cfg); e != nil || cfg.Owner != "SDK10_INDEPENDENT_GROUP_WALLETS" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || !filepath.IsAbs(cfg.Root) {
		t.Fatal("owned fixture identity rejected", e)
	}
	if e = privatePath(filepath.Join(cfg.Root, "STATE.json")); e != nil {
		t.Fatal(e)
	}
	mode := os.Getenv("SDK10_GROUP_LIVE_MODE")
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
	groupManager := func(wallet *Encrypted) *GroupManager {
		g, e := NewGroupManager(wallet.state.database, GroupManagerOptions{Wallet: wallet})
		if e != nil {
			t.Fatal(e)
		}
		return g
	}
	lookupGroup := func(g *GroupManager, key string) WalletGroup {
		page, e := g.Page(ctx, GroupPageOptions{Limit: 128})
		if e != nil {
			t.Fatal(e)
		}
		for _, group := range page {
			if group.RecordID() == state[key] {
				return group
			}
		}
		t.Fatal("missing permanent group", key)
		return WalletGroup{}
	}
	lookupGroupAddress := func(g *GroupManager, key string) GroupAddress {
		page, e := g.Page(ctx, GroupPageOptions{Limit: 128})
		if e != nil {
			t.Fatal(e)
		}
		manager, _ := NewGroupAddressManager(g)
		for _, group := range page {
			members, e := manager.Page(ctx, group, -1, 64)
			if e != nil {
				t.Fatal(e)
			}
			for _, member := range members {
				if member.Address() == state[key] {
					return member
				}
			}
		}
		t.Fatal("missing permanent group address", key)
		return GroupAddress{}
	}
	if mode == "prepare" {
		if len(state) != 0 {
			t.Fatal("preserve prior group preparation")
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
			g := groupManager(wallet)
			manager, _ := NewGroupAddressManager(g)
			for purpose := uint32(0); purpose < 2; purpose++ {
				count := 1
				if spec.name == "online" && purpose == 0 {
					count = 2
				}
				for n := 0; n < count; n++ {
					name := fmt.Sprintf("%s_group_%d_%d", spec.name, purpose, n)
					group, e := g.Create(ctx, name, GroupCreateOptions{Purpose: purpose, Authorize: true})
					if e != nil {
						wallet.Close()
						t.Fatal(e)
					}
					checkpoint(name, group.RecordID())
					address, e := manager.Allocate(ctx, name+"_address_0", group, true)
					if e != nil {
						wallet.Close()
						t.Fatal(e)
					}
					checkpoint(name+"_address_0", address.Address())
					if spec.name == "online" && purpose == 0 {
						address, e = manager.Allocate(ctx, name+"_address_1", group, true)
						if e != nil {
							wallet.Close()
							t.Fatal(e)
						}
						checkpoint(name+"_address_1", address.Address())
					}
				}
			}
			if spec.name == "online" {
				standard, _ := NewAddressManager(g.database, wallet)
				record, e := standard.Allocate(ctx, "online-standard-receive", DeriveOptions{})
				if e != nil {
					wallet.Close()
					t.Fatal(e)
				}
				checkpoint("online_standard", record.Address)
			}
			if e = wallet.Close(); e != nil {
				t.Fatal(e)
			}
		}
		offline := openWallet("offline")
		if e = offline.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		source := groupManager(offline)
		records, e := source.PublicRecords(ctx, true)
		if e != nil {
			t.Fatal(e)
		}
		certificate, _, e := source.MonitoringCertificate(ctx, records, true)
		if e != nil {
			t.Fatal(e)
		}
		key, found, e := offline.state.database.KeyRecord(ctx, "mw.monitoring-signer.v1")
		if e != nil || !found {
			t.Fatal(e)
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
		g, e := NewGroupManager(watch, GroupManagerOptions{Native: library})
		if e != nil {
			t.Fatal(e)
		}
		pin, e := hex.DecodeString(key.Commitment)
		if e != nil {
			t.Fatal(e)
		}
		proof := shaHex([]byte("owned current offline group issuance and namespace ledger independently retained before funding"))
		if e = g.TrustMonitoringSigner(ctx, "independent-source-pin", pin, proof, nil, true); e != nil {
			t.Fatal(e)
		}
		encoded, e := records.Encode()
		if e != nil {
			t.Fatal(e)
		}
		imported, e := g.ImportRecords(ctx, "original-offline-public-records", encoded, GroupImportOptions{Certificate: &certificate, Authorize: true})
		if e != nil {
			t.Fatal(e)
		}
		certificateBytes, e := certificate.Encode()
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_group_records", hex.EncodeToString(encoded))
		checkpoint("offline_group_certificate", hex.EncodeToString(certificateBytes))
		checkpoint("offline_monitoring_pin", key.Commitment)
		recovery, e := NewGroupRecovery(g, GroupRecoveryOptions{Provider: provider, SyncPolicy: SyncPolicy{EventsPerStep: 128}})
		if e != nil {
			t.Fatal(e)
		}
		for _, group := range imported {
			operation := fmt.Sprintf("offline_group_%d_0_address_0", group.Record().Purpose)
			if e = recovery.RestoreDistribution(ctx, []GroupDistributionRecord{{group, operation, 0}}, proof, true); e != nil {
				t.Fatal(e)
			}
		}
		for _, group := range imported {
			sourceGroup := lookupGroup(source, fmt.Sprintf("offline_group_%d_0", group.Record().Purpose))
			digest, e := GroupIssuanceDigest(ctx, source, sourceGroup)
			if e != nil {
				t.Fatal(e)
			}
			if e = recovery.AttestGroup(ctx, group, digest, proof, true); e != nil {
				t.Fatal(e)
			}
		}
		if e = recovery.AttestNamespaces(ctx, []GroupNamespaceRange{{0, 0, 1}, {0, 1, 1}}, 2, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestIssuance(ctx, nil, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestFinancialReconciliation(ctx, proof, true, true); e != nil {
			t.Fatal(e)
		}
		complete := false
		for i := 0; i < 4000; i++ {
			progress, e := recovery.Step(ctx)
			if e != nil {
				t.Fatalf("owned watch recovery %d: %v", i, e)
			}
			if progress.Complete {
				complete = true
				break
			}
		}
		if !complete {
			t.Fatal("owned watch recovery incomplete")
		}
		if g.wallet != nil {
			t.Fatal("watch retained private owner")
		}
		checkpoint("stage", "PREPARED")
		return
	}
	if mode == "fund" {
		if state["stage"] != "PREPARED" {
			t.Fatal("fresh group funding stage required; no replay")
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
		point := id.Outpoint{Transaction: source}
		previous, e := provider.Unspent(ctx, point)
		if e != nil || previous.Amount == nil || fmt.Sprint(previous.Amount.Units()) != cfg.SourceUnits || previous.Amount.Units() <= 16000 || previous.Confirmations == nil || *previous.Confirmations < 101 || previous.Coinbase == nil || !*previous.Coinbase {
			t.Fatal("fresh mature unreserved group funding input", e)
		}
		input, _ := wire.NewInput(point, 0xffffffff, nil, nil)
		outputs := []wire.Recipient{}
		for _, key := range []string{"online_group_0_0_address_0", "online_group_0_0_address_1", "online_group_0_1_address_0", "online_standard", "offline_group_0_0_address_0"} {
			recipient, _ := wire.NewRecipient(parseAddress(state[key]), amount(3000))
			outputs = append(outputs, recipient)
		}
		unsigned, e := faucet.Construct(ctx, []wire.Input{input}, outputs, 0, false)
		if e != nil {
			t.Fatal(e)
		}
		position := uint32(5)
		checkpoint("stage", "BEFORE_FUNDING_CONSTRUCTION")
		funded, e := faucet.Fund(ctx, unsigned.Raw(), transactions.FundingOptions{FinancialOptions: transactions.FinancialOptions{Authorize: true, OperationID: "groups:bootstrap:fund", Limits: limits}, Change: parseAddress(cfg.Change), Rate: rate, ChangePosition: &position})
		if e != nil {
			t.Fatal(e)
		}
		if ins := funded.Transaction.Inputs(); len(ins) != 1 || ins[0].Outpoint() != point {
			t.Fatal("faucet selected additional unapproved inputs")
		}
		checkpoint("funding_unsigned", funded.Transaction.Hex())
		checkpoint("funding_fee", fmt.Sprint(funded.Fee.Units()))
		signed, e := faucet.Sign(ctx, funded.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "groups:bootstrap:sign", Limits: limits})
		if e != nil || !signed.Complete {
			t.Fatal(e)
		}
		checkpoint("funding_signed", signed.Transaction.Hex())
		checkpoint("funding_txid", signed.Transaction.ID().String())
		checkpoint("stage", "BEFORE_FUNDING_BROADCAST")
		observed, e := faucet.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "groups:bootstrap:broadcast", Limits: limits})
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
			t.Fatal("group signing cannot replay prior financial stage")
		}
		balance := synchronize(online.state.database)
		if balance.Confirmed.String() != "12000" {
			t.Fatal("owned grouped funding balance", balance.Confirmed.String())
		}
		if e = online.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		g := groupManager(online)
		policy := GroupSelectionPolicy{Strategy: "manual"}
		selector, e := NewGroupCoinSelector(g, provider, policy, transactions.TransactionResources{})
		if e != nil {
			t.Fatal(e)
		}
		funding := parseRaw(state["funding_signed"])
		points := make([]id.Outpoint, 4)
		for i := range points {
			points[i] = id.Outpoint{Transaction: funding.ID(), Index: uint32(i)}
		}
		plan, e := selector.Plan(ctx, SelectionRequest{Target: amount(1000), FeeRate: rate, MaximumFee: amount(1000), BaseSize: 150, ExplicitInputs: points})
		if e != nil {
			t.Fatal(e)
		}
		spent := make([]wire.SpentOutput, len(points))
		for i, point := range points {
			past, e := provider.PreviousOutput(ctx, point, nil)
			if e != nil || past.Availability != Present {
				t.Fatal(e)
			}
			spent[i], e = wire.NewSpentOutput(point, past.Output.Amount(), past.Output.Script(), &plan.hash)
			if e != nil {
				t.Fatal(e)
			}
		}
		planner, e := NewGroupFeePlanner(g)
		if e != nil {
			t.Fatal(e)
		}
		recipient, _ := wire.NewRecipient(parseAddress(state["offline_group_0_0_address_0"]), amount(500))
		change := lookupGroupAddress(g, "online_group_1_0_address_0")
		preview, e := planner.Preview(ctx, plan, []wire.Recipient{recipient, recipient}, spent, change, FundingOptions{Limits: limits})
		if e != nil {
			t.Fatal(e)
		}
		signer, e := NewGroupSigner(g, provider, policy, transactions.TransactionResources{}, amounts.FeeRate{})
		if e != nil {
			t.Fatal(e)
		}
		reservation, e := signer.Approve(ctx, "grouped-mixed-ordered-payment", preview, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("online_claim", reservation.Claim)
		checkpoint("stage", "BEFORE_GROUPED_MIXED_SIGN")
		signed, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
		if len(signed.Raw()) > 0 {
			checkpoint("online_signed", hex.EncodeToString(signed.Raw()))
			checkpoint("online_txid", signed.TransactionID().String())
		}
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("online_fee", fmt.Sprint(signed.EncodedFee().Units()))
		tx := parseRaw(state["online_signed"])
		if len(tx.Outputs()) != 3 || !bytes.Equal(tx.Outputs()[0].Script(), tx.Outputs()[1].Script()) || tx.Outputs()[0].Amount().Units() != 500 || tx.Outputs()[1].Amount().Units() != 500 {
			t.Fatal("mixed repeated recipients merged/remapped")
		}
		quote, e := CompareGroupCosts(preview.prepared, rate, signed.Raw(), preview.resources)
		if e != nil {
			t.Fatal(e)
		}
		liveWalletSave(t, filepath.Join(cfg.Root, "MIXED_COMPARISON.json"), map[string]any{"standard_counterfactual_bytes": quote.Standard.Metrics.Serialized(), "grouped_bytes": quote.Grouped.Metrics.Serialized(), "stripped_bytes": quote.Grouped.Metrics.Stripped(), "weight": quote.Grouped.Metrics.Weight(), "verification_cost": quote.Grouped.Metrics.SigopCost(), "fee_accounting_bytes": quote.Grouped.Metrics.Effective(), "quoted_standard_fee": quote.Standard.RequiredFee.Units(), "quoted_grouped_fee": quote.Grouped.RequiredFee.Units(), "encoded_fee": signed.EncodedFee().Units(), "saved_bytes": quote.SavedBytes(), "saved_fee_units": quote.SavedFeeUnits(), "evidence": quote.Grouped.Evidence, "same_container_counterfactual": true, "universal_savings_claim": false})
		if e = online.Lock(); e != nil {
			t.Fatal(e)
		}
		submitter, e := NewSubmitter(g.database, provider, journal)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "BEFORE_GROUPED_MIXED_BROADCAST")
		result, e := submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true)
		if e != nil || result.State != "SUBMITTED" {
			t.Fatal("owned mixed Core acceptance", result.State, e)
		}
		if _, e = submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
			t.Fatal("duplicate mixed submission", e)
		}
		checkpoint("stage", "ONLINE_SUBMITTED")
		return
	}
	if mode == "offline" {
		if state["stage"] != "ONLINE_SUBMITTED" {
			t.Fatal("offline group signing cannot replay")
		}
		balance := synchronize(watch)
		if balance.Confirmed.String() != "3000" || balance.Unconfirmed.String() != "1000" {
			t.Fatal("watch group balances", balance.Confirmed.String(), balance.Unconfirmed.String())
		}
		if e = offline.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		source := groupManager(offline)
		g, e := NewGroupManager(watch, GroupManagerOptions{Native: library})
		if e != nil {
			t.Fatal(e)
		}
		member := lookupGroupAddress(source, "offline_group_0_0_address_0")
		group := lookupGroup(source, "offline_group_0_0")
		funding := parseRaw(state["funding_signed"])
		point := id.Outpoint{Transaction: funding.ID(), Index: 4}
		input, _ := wire.NewInput(point, 0xffffffff, nil, nil)
		recipient, _ := wire.NewRecipient(parseAddress(state["online_group_0_1_address_1"]), amount(500))
		changeRecipient, _ := wire.NewRecipient(parseAddress(state["offline_group_1_0_address_0"]), amount(2494))
		spent, _ := wire.NewSpentOutput(point, amount(3000), funding.Outputs()[4].Script(), &status.BlockHash)
		authorization, e := mercaweave.NewMember(0, group.Record().PublicKey, member.Nonce())
		if e != nil {
			t.Fatal(e)
		}
		prepared, e := mercaweave.Construct(ctx, library, profile, []wire.Input{input}, []wire.Recipient{recipient}, []wire.SpentOutput{spent}, []mercaweave.Member{authorization}, mercaweave.ConstructOptions{CandidateHeight: status.Height + 1, Change: &changeRecipient})
		if e != nil {
			t.Fatal(e)
		}
		container, e := psbt.PrepareGrouped(prepared.Transaction(), []wire.Transaction{funding}, []mercaweave.Member{authorization}, [][]byte{nil})
		if e != nil {
			t.Fatal(e)
		}
		options := PSBTApproveOptions{Limits: limits, ChangeIndexes: []int{1}}
		watchController, e := NewGroupPSBTController(g, status.Height+1)
		if e != nil {
			t.Fatal(e)
		}
		if watchController.base.wallet != nil || watchController.groups.wallet != nil {
			t.Fatal("watch retained private custody")
		}
		ticket, e := watchController.Approve(ctx, "grouped-offline-handoff", container, []wire.Recipient{recipient}, options, true)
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
			t.Fatal("watch obtained group signing authority", e)
		}
		offlineController, e := NewGroupPSBTController(source, status.Height+1)
		if e != nil {
			t.Fatal(e)
		}
		privateTicket, e := offlineController.Approve(ctx, "offline-group-explicit-consent", exported, []wire.Recipient{recipient}, options, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_candidate_height", fmt.Sprint(status.Height+1))
		checkpoint("stage", "BEFORE_OFFLINE_GROUP_SIGN")
		signed, e := offlineController.Sign(ctx, privateTicket, true, false)
		if e != nil {
			t.Fatal(e)
		}
		payload, e = signed.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_signed_psbt", hex.EncodeToString(payload))
		original, e := watchController.Accept(ctx, ticket, signed, true)
		if e != nil {
			t.Fatal(e)
		}
		transaction, e := wire.Decode(original, wire.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("offline_signed", transaction.Hex())
		checkpoint("offline_txid", transaction.ID().String())
		checkpoint("offline_fee", "6")
		if e = offline.Lock(); e != nil {
			t.Fatal(e)
		}
		submitter, e := NewSubmitter(watch, provider, journal)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("stage", "BEFORE_OFFLINE_GROUP_BROADCAST")
		result, e := submitter.Broadcast(ctx, ticket.Operation, ticket.Claim, true)
		if e != nil || result.State != "SUBMITTED" {
			t.Fatal("owned pure-group Core acceptance", result.State, e)
		}
		checkpoint("stage", "OFFLINE_SUBMITTED")
		return
	}
	if mode == "confirm" {
		if state["stage"] != "OFFLINE_SUBMITTED" && state["stage"] != "CONFIRMED" {
			t.Fatal("group confirmation state rejected")
		}
		for _, spec := range []struct {
			db        *Database
			op, claim string
		}{{online.state.database, "grouped-mixed-ordered-payment", state["online_claim"]}, {watch, "grouped-offline-handoff", state["offline_watch_claim"]}} {
			submitter, e := NewSubmitter(spec.db, provider, journal)
			if e != nil {
				t.Fatal(e)
			}
			result, e := submitter.Reconcile(ctx, spec.op, spec.claim)
			if e != nil || result.State != "CONFIRMED" || result.Confirmations == nil || *result.Confirmations < 1 {
				t.Fatal("confirmed original grouped submission", result, e)
			}
		}
		balance := synchronize(online.state.database)
		watchBalance := synchronize(watch)
		if balance.Confirmed.String() != "11483" || watchBalance.Confirmed.String() != "3494" {
			t.Fatal("exact grouped balances", balance.Confirmed.String(), watchBalance.Confirmed.String())
		}
		checkpoint("online_balance", balance.Confirmed.String())
		checkpoint("watch_balance", watchBalance.Confirmed.String())
		checkpoint("stage", "CONFIRMED")
		liveWalletSave(t, filepath.Join(cfg.Root, "RESULT.json"), map[string]any{"status": "PASS", "scope": "independent native MercaWeave mixed repeated-output transaction and pure-group offline/watch-only PSBT; original bytes accepted by pinned Core; permanent one-time public submission and positive confirmation", "online_txid": state["online_txid"], "offline_txid": state["offline_txid"], "online_fee": state["online_fee"], "offline_fee": state["offline_fee"], "online_balance": state["online_balance"], "watch_balance": state["watch_balance"], "application_runtime": "Go/native/SQLite only; PATH=/nonexistent"})
		return
	}
	if mode == "restore" {
		if state["stage"] != "CONFIRMED" {
			t.Fatal("group restoration requires confirmed originals")
		}
		if e = online.Unlock(ctx, password); e != nil {
			t.Fatal(e)
		}
		source := groupManager(online)
		sourceGroups, e := source.Page(ctx, GroupPageOptions{Limit: 128})
		if e != nil {
			t.Fatal(e)
		}
		digests := make(map[string]string)
		for _, group := range sourceGroups {
			digests[group.RecordID()], e = GroupIssuanceDigest(ctx, source, group)
			if e != nil {
				t.Fatal(e)
			}
		}
		receipt, e := CreateBackup(ctx, online, filepath.Join(cfg.Root, "confirmed.backup"), password, BackupOptions{Journal: journal}, true)
		if e != nil {
			t.Fatal(e)
		}
		checkpoint("backup_sha256", receipt.SHA256)
		path, e := RestoreBackup(ctx, receipt.Path, filepath.Join(cfg.Root, "restored"), password, profile, library, RestoreBackupOptions{}, true)
		if e != nil {
			t.Fatal(e)
		}
		database, e := OpenDatabase(ctx, filepath.Join(path, "wallet.sqlite"), StoragePolicy{})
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
		groups := groupManager(custody)
		if _, e = groups.Create(ctx, "unattested-restored-group", GroupCreateOptions{Authorize: true}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
			t.Fatal("restore granted issuance", e)
		}
		restoredJournal, e := transactions.NewJournal(ctx, filepath.Join(path, "journal.sqlite"), transactions.JournalPolicy{})
		if e != nil {
			t.Fatal(e)
		}
		defer restoredJournal.Close()
		recovery, e := NewGroupRecovery(groups, GroupRecoveryOptions{Provider: provider, Journal: restoredJournal, SyncPolicy: SyncPolicy{EventsPerStep: 128}})
		if e != nil {
			t.Fatal(e)
		}
		proof := shaHex([]byte("independently current original group namespace issuance and full confirmed financial journal verified against retained source"))
		restoredGroups, e := groups.Page(ctx, GroupPageOptions{Limit: 128})
		if e != nil {
			t.Fatal(e)
		}
		for _, group := range restoredGroups {
			if e = recovery.AttestGroup(ctx, group, digests[group.RecordID()], proof, true); e != nil {
				t.Fatal(e)
			}
		}
		if e = recovery.AttestNamespaces(ctx, []GroupNamespaceRange{{0, 0, 2}, {0, 1, 1}}, 2, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestIssuance(ctx, []IssuanceRange{{Account: 0, Receiving: 1, Change: 0}}, proof, true); e != nil {
			t.Fatal(e)
		}
		if e = recovery.AttestFinancialReconciliation(ctx, proof, true, true); e != nil {
			t.Fatal(e)
		}
		complete := false
		for i := 0; i < 4000; i++ {
			progress, e := recovery.Step(ctx)
			if e != nil {
				t.Fatalf("owned complete group recovery %d: %v", i, e)
			}
			if progress.Complete {
				complete = true
				break
			}
		}
		if !complete {
			t.Fatal("group historical recovery incomplete")
		}
		balance := synchronize(database)
		if balance.Confirmed.String() != state["online_balance"] {
			t.Fatal("restored group balance mismatch", balance.Confirmed.String())
		}
		checkpoint("stage", "RESTORED_RECONCILED")
		liveWalletSave(t, filepath.Join(cfg.Root, "RECOVERY_RESULT.json"), map[string]any{"status": "PASS", "backup_sha256": receipt.SHA256, "complete_at_anchor": balance.CompleteAtAnchor, "exact_balance": balance.Confirmed.String(), "independent_group_and_standard_issuance_attestations": true, "full_history_and_original_submission_journal_verified": true, "automatic_resubmission": false})
		return
	}
}
