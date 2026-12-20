// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func treasuryLiveWrite(t *testing.T, path string, value any) {
	t.Helper()
	raw, e := canonical.Encode(value, 32<<20)
	if e != nil {
		t.Fatal(e)
	}
	temporary := path + ".writing"
	f, e := os.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = os.Rename(temporary, path); e != nil {
		t.Fatal(e)
	}
	dir, e := os.Open(filepath.Dir(path))
	if e != nil {
		t.Fatal(e)
	}
	if e = dir.Sync(); e != nil {
		t.Fatal(e)
	}
	dir.Close()
}
func treasuryLiveRead(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	value, e := (rpc.Codec{ResponseLimit: 32 << 20, DepthLimit: 32, NumericLimit: 256}).Decode(raw)
	if e != nil {
		t.Fatal(e)
	}
	m, e := rpc.Object(value)
	if e != nil {
		t.Fatal(e)
	}
	return m
}

// Cold and online invocations receive separate node configurations. The online
// TreasuryService receives only public manifest/PSBT artifacts, never cold RPC.
func TestOwnedLiveTreasury(t *testing.T) {
	path := os.Getenv("SDK10_TREASURY_LIVE_CONFIG")
	if path == "" {
		t.Skip("owned offline treasury qualification not requested")
	}
	var config struct {
		Owner, Core, Root, Public, Cookie, HotAnchor, Source, SourceUnits, Change string
		Port                                                                      uint16
		Cold                                                                      bool
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &config); e != nil || config.Owner != "SDK10_GO_TREASURY" || config.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || !filepath.IsAbs(config.Root) || !filepath.IsAbs(config.Public) {
		t.Fatal("owned treasury configuration rejected", e)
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
	core, e := transactions.NewCoreWallet(client, journal)
	if e != nil {
		t.Fatal(e)
	}
	mode := os.Getenv("SDK10_TREASURY_LIVE_MODE")
	amount := func(n int64) amounts.Amount {
		v, e := amounts.New(n)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	address := func(s string) addresses.Address {
		v, e := addresses.Parse(s, profile)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	rate, _ := amounts.NewFeeRate(1, 1000)
	maxRate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(amount(100), maxRate)
	manifestPath := filepath.Join(config.Public, "manifest.json")
	coldName := "sdk10-go-cold-original"
	if config.Cold {
		walletRPC, e := client.ForWallet(coldName)
		if e != nil {
			t.Fatal(e)
		}
		defer walletRPC.Close()
		wallet, e := transactions.NewCoreWallet(walletRPC, journal)
		if e != nil {
			t.Fatal(e)
		}
		signer, e := NewOfflineCoreSigner(walletRPC, journal, []addresses.Address{address(config.HotAnchor)}, true)
		if e != nil {
			t.Fatal(e)
		}
		switch mode {
		case "cold-prepare":
			if _, e = os.Stat(manifestPath); !os.IsNotExist(e) {
				t.Fatal("cold preparation already attempted")
			}
			if _, e = core.Create(ctx, coldName, "", transactions.WalletOperation{Authorize: true, OperationID: "cold-create"}); e != nil {
				t.Fatal(e)
			}
			values := []addresses.Address{}
			for i, group := range []bool{false, true, true} {
				v, e := wallet.Receive(ctx, transactions.ReceiveOptions{WalletOperation: transactions.WalletOperation{Authorize: true, OperationID: "cold-address-" + strconv.Itoa(i)}, MercaWeave: group, Label: "SDK10 owned cold"})
				if e != nil {
					t.Fatal(e)
				}
				values = append(values, v)
			}
			treasuryLiveWrite(t, filepath.Join(config.Public, "cold-addresses.json"), map[string]any{"anchor": values[0].String(), "group0": values[1].String(), "group1": values[2].String()})
			original := filepath.Join(config.Root, "original-backup.sqlite")
			if _, e = wallet.Backup(ctx, original, transactions.WalletOperation{Authorize: true, OperationID: "cold-original-backup"}); e != nil {
				t.Fatal(e)
			}
			if _, e = core.Restore(ctx, "sdk10-go-cold-restored", original, true, transactions.WalletOperation{Authorize: true, OperationID: "cold-restore-original"}); e != nil {
				t.Fatal("actual native restore", e)
			}
			restored, e := core.ForWallet("sdk10-go-cold-restored")
			if e != nil {
				t.Fatal(e)
			}
			defer restored.Close()
			if _, e = restored.Rescan(ctx, 0, nil, 60*time.Second, transactions.WalletOperation{Authorize: true, OperationID: "cold-restored-full-scan"}); e != nil {
				t.Fatal("actual restored full history", e)
			}
			for _, v := range values {
				proof, e := restored.AddressInfo(ctx, v)
				if e != nil || proof["ismine"] != true || proof["scriptPubKey"] != hex.EncodeToString(v.ScriptPubKey()) {
					t.Fatal("restored original issuance", e)
				}
			}
			manifest, e := signer.ExportManifest(ctx, ExportManifestOptions{CustodyID: "sdk10-go-offline-custody", Anchor: values[0], Addresses: values, BackupPath: filepath.Join(config.Root, "manifest-backup.sqlite"), RecoveryTestID: "sdk10-go-actual-original-restore", OperationID: "cold-manifest-backup", Authorize: true})
			if e != nil {
				t.Fatal(e)
			}
			record, e := manifest.Record()
			if e != nil {
				t.Fatal(e)
			}
			treasuryLiveWrite(t, manifestPath, record)
			treasuryLiveWrite(t, filepath.Join(config.Public, "COLD_PREPARATION.json"), map[string]any{"status": "PASS", "manifest_digest": manifest.Digest(), "actual_core_backup_restore_and_full_rescan": true, "restored_standard_and_group_ownership": true, "physical_isolation_proven_by_sdk": false})
			return
		case "cold-sign":
			manifest, e := manifestFrom(treasuryLiveRead(t, manifestPath), profile)
			if e != nil {
				t.Fatal(e)
			}
			requestBytes, e := os.ReadFile(filepath.Join(config.Public, "request.json"))
			if e != nil {
				t.Fatal(e)
			}
			request, e := ParseTreasuryEnvelope(requestBytes)
			if e != nil {
				t.Fatal(e)
			}
			signed, e := signer.SignReplenishment(ctx, request, manifest, OfflineReplenishmentOptions{Rate: rate, BackupPath: filepath.Join(config.Root, "manifest-backup.sqlite"), InputAddresses: manifest.options.Addresses[1:], Authorize: true})
			if e != nil {
				t.Fatal("actual isolated original PSBT", e)
			}
			record, e := signed.Record()
			if e != nil {
				t.Fatal(e)
			}
			treasuryLiveWrite(t, filepath.Join(config.Public, "signed-psbt.json"), record)
			return
		default:
			t.Fatal("unknown cold stage")
		}
	}
	manifest, e := manifestFrom(treasuryLiveRead(t, manifestPath), profile)
	if e != nil {
		t.Fatal(e)
	}
	if mode == "online-fund" {
		if _, e = os.Stat(filepath.Join(config.Public, "funding.json")); !os.IsNotExist(e) {
			t.Fatal("funding already attempted")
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
		hash, e := transactions.ParseTransactionID(config.Source)
		if e != nil {
			t.Fatal(e)
		}
		input, _ := transactions.NewInput(transactions.Outpoint{Transaction: hash}, math.MaxUint32, nil, nil)
		total, e := strconv.ParseInt(config.SourceUnits, 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		recipients := []transactions.Recipient{}
		for i, units := range []int64{2000, 3000, 3000} {
			r, _ := transactions.NewRecipient(manifest.options.Addresses[i], amount(units))
			recipients = append(recipients, r)
		}
		change, _ := transactions.NewRecipient(address(config.Change), amount(total-8020))
		recipients = append(recipients, change)
		draft, e := tx.ConstructOrdered(ctx, []transactions.Input{input}, recipients, 0)
		if e != nil {
			t.Fatal(e)
		}
		var signed transactions.SigningResult
		prior, e := journal.Evidence(ctx, "cold-funding-sign")
		if e != nil {
			t.Fatal(e)
		}
		if prior == nil {
			signed, e = tx.Sign(ctx, draft.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "cold-funding-sign", Limits: limits})
			if e != nil || !signed.Complete {
				t.Fatal(e)
			}
		} else {
			// The first fixture write failed after signing completed. Reuse only
			// the exact durable original response; never ask Core to sign again.
			if prior.Kind != "sign" || prior.State != "COMPLETED" || prior.Evidence()["raw"] != draft.Hex() {
				t.Fatal("original funding signature evidence differs")
			}
			wallet, e := transactions.NewCoreWallet(faucet, journal)
			if e != nil {
				t.Fatal(e)
			}
			_, scope, e := wallet.PublicBinding()
			if e != nil || !sameCanonical(prior.Evidence()["scope"], scope) {
				t.Fatal("original funding scope differs", e)
			}
			if sent, e := journal.Evidence(ctx, "cold-funding-send"); e != nil || sent != nil {
				t.Fatal("original publication already attempted", e)
			}
			artifact, e := journal.ResultEvidence(ctx, "cold-funding-sign")
			if e != nil || artifact["complete"] != true {
				t.Fatal("original complete signature unavailable", e)
			}
			bytes, e := rpc.HexBytes(artifact["hex"], transactions.MaxRawBytes)
			if e != nil {
				t.Fatal(e)
			}
			transaction, e := transactions.Decode(bytes, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
			if e != nil || transaction.ID() != draft.ID() {
				t.Fatal("original signed transaction differs", e)
			}
			signed = transactions.SigningResult{Transaction: transaction, Complete: true}
			t.Log("recovered the exact completed original funding signature; no resign")
		}
		treasuryLiveWrite(t, filepath.Join(config.Public, "funding.json"), map[string]any{"stage": "SIGNED", "raw": signed.Transaction.Hex(), "txid": signed.Transaction.ID().String()})
		if _, e = tx.Broadcast(ctx, signed.Transaction.Raw(), transactions.FinancialOptions{Authorize: true, OperationID: "cold-funding-send", Limits: limits}); e != nil {
			t.Fatal("retain original funding, no replay", e)
		}
		return
	}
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
	eventIdentity, e := DepositEventIdentity(ctx, registry, "hot", "deposit")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(config.Root, "events.sqlite"), eventIdentity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	monitor, e := NewDepositMonitor(ctx, registry, "hot", eventStore, DepositMonitorOptions{})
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
		for range 1000 {
			v, e := accounting.Reconcile(ctx, 128)
			if e != nil {
				t.Fatal(e)
			}
			if v.Ready() {
				return v
			}
			record, _ := v.Record()
			if record["status"] == "RECONCILIATION_REQUIRED" {
				t.Fatal("independent treasury reconciliation", record["reasons"])
			}
		}
		t.Fatal("incomplete current accounting")
		return ReconciliationReport{}
	}
	verifier, e := NewConfiguredOfflineVerifier(manifest.Digest(), "owned-qualification-operator", "sdk10-go-actual-original-restore", true)
	if e != nil {
		t.Fatal(e)
	}
	treasury, e := NewTreasuryService(ctx, registry, accounting, TreasuryOptions{CustodyVerifier: verifier, AllowedDestinations: []addresses.Address{manifest.options.OwnerAnchor}})
	if e != nil {
		t.Fatal(e)
	}
	switch mode {
	case "online-request":
		drain()
		if e = treasury.RegisterCustody(ctx, manifest, true); e != nil {
			t.Fatal("no online cold ownership", e)
		}
		request, e := treasury.RequestReplenishment(ctx, ReplenishmentRequest{OperationID: "live-cold-in", CustodyID: manifest.options.CustodyID, Amount: amount(4500), FeeLimits: limits, Authorize: true})
		if e != nil {
			t.Fatal(e)
		}
		record, e := request.Record()
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Public, "request.json"), record)
	case "online-import":
		drain()
		claim, e := treasury.ClaimReplenishment(ctx, "live-cold-in")
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Root, "TREASURY_IN_CLAIM.json"), map[string]any{"operation": claim.OperationID(), "token": claim.Token()})
		encoded, e := os.ReadFile(filepath.Join(config.Public, "signed-psbt.json"))
		if e != nil {
			t.Fatal(e)
		}
		envelope, e := ParseTreasuryEnvelope(encoded)
		if e != nil {
			t.Fatal(e)
		}
		view, e := treasury.ImportReplenishment(ctx, claim, envelope, true)
		if e != nil || view.State != "VALIDATED" {
			t.Fatal("signed original import", e)
		}
		row, _, e := store.Withdrawal(ctx, identity.InstanceID(), claim.operation)
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Public, "imported-original.json"), map[string]any{"raw": row.raw, "txid": row.txid, "wtxid": row.wtxid, "fee": *row.fee})
	case "online-send":
		value := treasuryLiveRead(t, filepath.Join(config.Root, "TREASURY_IN_CLAIM.json"))
		claim, e := NewOperationClaim(value["operation"].(string), value["token"].(string))
		if e != nil {
			t.Fatal(e)
		}
		view, e := treasury.BroadcastReplenishment(ctx, claim, true)
		if e != nil || view.State != "SUBMITTED" {
			t.Fatal("original offline publication; never replay", e)
		}
	case "online-confirm":
		value := treasuryLiveRead(t, filepath.Join(config.Root, "TREASURY_IN_CLAIM.json"))
		claim, e := NewOperationClaim(value["operation"].(string), value["token"].(string))
		if e != nil {
			t.Fatal(e)
		}
		view, e := treasury.Reconcile(ctx, claim)
		if e != nil || view.State != "CONFIRMED" {
			t.Fatal("offline original confirmation", e)
		}
		drain()
	case "online-out":
		drain()
		// The earlier final exchange backup intentionally reported only copying.
		// Outbound private work requires a new independently hash-verified backup.
		verifier, e := NewLocalBackupVerifier(true, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = registry.Backup(ctx, "hot", filepath.Join(config.Root, "treasury-out-verified-backup.sqlite"), "treasury-out-verified-backup", true, verifier); e != nil {
			t.Fatal("explicit verified backup", e)
		}
		if _, e = treasury.Authorize(ctx, TreasuryAuthorization{OperationID: "live-cold-out", CustodyID: manifest.options.CustodyID, Destination: manifest.options.OwnerAnchor, Amount: amount(200), FeeLimits: limits, Authorize: true}); e != nil {
			health, he := registry.Health(ctx, "hot", HealthOptions{})
			liquid, le := treasury.liquidity.Observe(ctx)
			available := int64(-1)
			if liquid.Available != nil {
				available = liquid.Available.Units()
			}
			t.Log("owned nonsecret treasury readiness", health.CoreSignerReady, health.MonitoringReady, health.WithdrawalReady, health.BackupStatus, health.Reasons, he, liquid.Status, available, le)
			t.Fatal(e)
		}
		claim, e := treasury.Claim(ctx, "live-cold-out")
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Root, "TREASURY_OUT_CLAIM.json"), map[string]any{"operation": claim.OperationID(), "token": claim.Token()})
		if _, e = treasury.Reserve(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = treasury.Construct(ctx, claim); e != nil {
			t.Fatal(e)
		}
		if _, e = treasury.Fund(ctx, claim, rate, true); e != nil {
			t.Fatal(e)
		}
		if _, e = treasury.Sign(ctx, claim, true); e != nil {
			t.Fatal(e)
		}
		if _, e = treasury.Validate(ctx, claim); e != nil {
			t.Fatal(e)
		}
		row, _, e := store.Withdrawal(ctx, identity.InstanceID(), claim.operation)
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Public, "out-original.json"), map[string]any{"raw": row.raw, "txid": row.txid, "fee": *row.fee})
		if _, e = treasury.Broadcast(ctx, claim, true); e != nil {
			t.Fatal("original cold recipient; never replay", e)
		}
	case "online-final":
		value := treasuryLiveRead(t, filepath.Join(config.Root, "TREASURY_OUT_CLAIM.json"))
		claim, e := NewOperationClaim(value["operation"].(string), value["token"].(string))
		if e != nil {
			t.Fatal(e)
		}
		view, e := treasury.Reconcile(ctx, claim)
		if e != nil || view.State != "CONFIRMED" {
			t.Fatal(e)
		}
		report := drain()
		record, e := report.Record()
		if e != nil {
			t.Fatal(e)
		}
		treasuryLiveWrite(t, filepath.Join(config.Public, "RESULT.json"), map[string]any{"status": "PASS", "actual_offline_core_psbt": true, "actual_original_backup_restore": true, "online_has_cold_keys": false, "original_in_and_out_bytes_retained": true, "application_subprocess_dependencies": []any{}, "report": record})
	default:
		t.Fatal("unknown online treasury stage")
	}
}
