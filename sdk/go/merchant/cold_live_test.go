// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func merchantLiveManifest(t *testing.T, path string, profile network.Parameters) exchange.OfflineCustodyManifest {
	t.Helper()
	record := merchantLiveRead(t, path)
	parse := func(v any) addresses.Address {
		text, ok := v.(string)
		if !ok {
			t.Fatal("manifest address type")
		}
		a, e := addresses.Parse(text, profile)
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	texts, ok := record["addresses"].([]any)
	if !ok {
		t.Fatal("manifest address list")
	}
	values := []addresses.Address{}
	for _, text := range texts {
		values = append(values, parse(text))
	}
	height, e := integer(record["snapshot_height"])
	if e != nil {
		t.Fatal(e)
	}
	text := func(key string) string {
		v, ok := record[key].(string)
		if !ok {
			t.Fatal("manifest text", key)
		}
		return v
	}
	manifest, e := exchange.NewOfflineCustodyManifest(exchange.OfflineManifestOptions{CustodyID: text("custody_id"), OwnerAnchor: parse(record["owner_anchor"]), Addresses: values, BackupSHA256: text("backup_sha256"), RecoveryTestID: text("recovery_test_id"), SnapshotTip: text("snapshot_tip"), SnapshotHeight: height})
	if e != nil {
		t.Fatal(e)
	}
	expected, e := manifest.Record()
	if e != nil || !same(expected, record) {
		t.Fatal("complete original manifest grammar", e)
	}
	return manifest
}

func TestOwnedLiveMerchantCold(t *testing.T) {
	path := os.Getenv("SDK10_MERCHANT_COLD_CONFIG")
	if path == "" {
		t.Skip("owned cold merchant fixture explicitly opt-in")
	}
	var cfg struct {
		Owner, Core, Root, Cookie, FixtureNonce, HotAnchor string
		Port                                               uint16
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &cfg); e != nil {
		t.Fatal(e)
	}
	project, e := filepath.Abs(filepath.Join("..", ".."))
	if e != nil {
		t.Fatal(e)
	}
	fixture := filepath.Join(project, ".qualification", "sdk8", "fixtures", "merchant-cold")
	owner := merchantLiveRead(t, filepath.Join(fixture, "owner.json"))
	port, e := integer(owner["rpc_port"])
	if e != nil || cfg.Owner != "SDK10_GO_MERCHANT_COLD" || cfg.Core != "a2e485bfa85c621a9dbace3e6a587544ac3fafdd" || owner["core_commit"] != cfg.Core || owner["nonce"] != cfg.FixtureNonce || port != int64(cfg.Port) || cfg.Root != filepath.Join(project, ".qualification", "sdk10", "merchant", "live", "cold") || cfg.Cookie != filepath.Join(fixture, "node", "regtest", ".cookie") {
		t.Fatal("owned cold identity rejected", e)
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
	scoped, e := client.ForWallet("sdk10-go-cold-original")
	if e != nil {
		t.Fatal(e)
	}
	defer scoped.Close()
	hot, e := addresses.Parse(cfg.HotAnchor, profile)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := exchange.NewOfflineCoreSigner(scoped, journal, []addresses.Address{hot}, true)
	if e != nil {
		t.Fatal(e)
	}
	public := filepath.Join(filepath.Dir(cfg.Root), "application", "cold-public")
	manifestPath := filepath.Join(public, "manifest.json")
	mode := os.Getenv("SDK10_MERCHANT_LIVE_MODE")
	if mode == "cold-prepare" {
		if _, e = os.Stat(manifestPath); !os.IsNotExist(e) {
			t.Fatal("retain original cold preparation")
		}
		// Accepted SDK10.11 original ownership is retained; this phase independently
		// backs up/restores the actual same keys and verifies all addresses again.
		accepted := merchantLiveRead(t, filepath.Join(project, ".qualification", "sdk10", "exchange", "treasury-live", "public", "cold-addresses.json"))
		values := []addresses.Address{}
		for _, key := range []string{"anchor", "group0", "group1"} {
			text, ok := accepted[key].(string)
			if !ok {
				t.Fatal(key)
			}
			a, e := addresses.Parse(text, profile)
			if e != nil {
				t.Fatal(e)
			}
			values = append(values, a)
		}
		custody, e := CustodyIdentity("sdk10-owned-merchant", "merchant-a", "owned-cold")
		if e != nil {
			t.Fatal(e)
		}
		backup := filepath.Join(cfg.Root, "original-manifest-backup.sqlite")
		manifest, e := signer.ExportManifest(ctx, exchange.ExportManifestOptions{CustodyID: custody, Anchor: values[0], Addresses: values, BackupPath: backup, RecoveryTestID: "sdk10-merchant-actual-backup-restore", OperationID: "merchant-cold-original-backup", Authorize: true})
		if e != nil {
			t.Fatal("original cold manifest", e)
		}
		core, e := transactions.NewCoreWallet(client, journal)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = core.Restore(ctx, "sdk10-go-merchant-cold-restored", backup, true, transactions.WalletOperation{Authorize: true, OperationID: "merchant-cold-restore-original"}); e != nil {
			t.Fatal("actual original backup restore", e)
		}
		restored, e := core.ForWallet("sdk10-go-merchant-cold-restored")
		if e != nil {
			t.Fatal(e)
		}
		defer restored.Close()
		if _, e = restored.Rescan(ctx, 0, nil, 60*time.Second, transactions.WalletOperation{Authorize: true, OperationID: "merchant-cold-restored-full-rescan"}); e != nil {
			t.Fatal(e)
		}
		for _, a := range values {
			info, e := restored.AddressInfo(ctx, a)
			if e != nil || info["ismine"] != true || info["scriptPubKey"] != hex.EncodeToString(a.ScriptPubKey()) {
				t.Fatal("actual restored original ownership", e)
			}
		}
		record, e := manifest.Record()
		if e != nil {
			t.Fatal(e)
		}
		merchantLiveWrite(t, manifestPath, record)
		merchantLiveWrite(t, filepath.Join(public, "COLD_PREPARATION.json"), map[string]any{"status": "PASS", "actual_current_backup_restore_and_rescan": true, "original_std_and_group_ownership": true, "manifest_digest": manifest.Digest(), "physical_isolation_proven_by_sdk": false})
		return
	}
	if mode == "cold-sign" {
		if _, e = os.Stat(filepath.Join(public, "signed-psbt.json")); !os.IsNotExist(e) {
			t.Fatal("retain original offline response; no resign")
		}
		manifest := merchantLiveManifest(t, manifestPath, profile)
		requestBytes, e := os.ReadFile(filepath.Join(public, "request.json"))
		if e != nil {
			t.Fatal(e)
		}
		request, e := exchange.ParseTreasuryEnvelope(requestBytes)
		if e != nil {
			t.Fatal(e)
		}
		rate, _ := amounts.NewFeeRate(1, 1000)
		signed, e := signer.SignReplenishment(ctx, request, manifest, exchange.OfflineReplenishmentOptions{Rate: rate, BackupPath: filepath.Join(cfg.Root, "original-manifest-backup.sqlite"), Authorize: true})
		if e != nil {
			t.Fatal("original offline merchant PSBT", e)
		}
		record, e := signed.Record()
		if e != nil {
			t.Fatal(e)
		}
		merchantLiveWrite(t, filepath.Join(public, "signed-psbt.json"), record)
		return
	}
	t.Fatal("unknown owned cold merchant stage")
}
