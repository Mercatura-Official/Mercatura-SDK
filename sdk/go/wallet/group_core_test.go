// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func TestGroupCoreDelegationPermanentScopeAndPublicBindingCredentialExclusion(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("Core permanent scope journal requires cgo SQLite")
	}
	ctx := context.Background()
	var issuance atomic.Int32
	var selected addresses.Address
	tip := strings.Repeat("12", 32)
	node, root := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		switch request.Method {
		case "getblockchaininfo":
			return rpctest.Reply{Result: map[string]any{"bestblockhash": tip, "blocks": 178, "headers": 178, "initialblockdownload": false}}
		case "getbestblockhash":
			return rpctest.Reply{Result: tip}
		case "getwalletinfo":
			return rpctest.Reply{Result: map[string]any{"lastprocessedblock": map[string]any{"hash": tip, "height": 178}, "private_keys_enabled": true, "scanning": false, "accounting_complete": true, "pq_group_authentication_pending": false, "pq_group_catchup_pending": false, "pq_recovery_pending": false, "pq_group_catchup_error": "", "mercaweave_recovery": map[string]any{"status": "complete", "error": "", "authentication_pending": false, "authentication_failed": false, "catchup_pending": false, "catchup_in_progress": false}, "pq_capabilities": map[string]any{"native_wallet_initialized": true, "locked": false, "signature_algorithm": "ML-DSA-65", "standard_pq_available": true, "standard_pq_requires_unlock": false, "mercaweave_active": true, "mercaweave_available": true, "mercaweave_requires_unlock": false}}}
		case "getnewmercaweaveaddress":
			issuance.Add(1)
			if request.Path != "/wallet/owned-group" || len(request.Parameters) != 3 || request.Parameters[1] != json.Number("3") || request.Parameters[2] != "change" {
				t.Error("incorrect delegated group scope/coordinates", request.Path, request.Parameters)
			}
			return rpctest.Reply{Result: selected.String()}
		}
		return rpctest.Reply{Code: -32601}
	})
	selected, e := addresses.New(node.Network, 3, bytes.Repeat([]byte{19}, 32))
	if e != nil {
		t.Fatal(e)
	}
	directory := t.TempDir()
	if e = os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	journal, e := transactions.NewJournal(ctx, filepath.Join(directory, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	scoped, e := root.ForWallet("owned-group")
	if e != nil {
		t.Fatal(e)
	}
	defer scoped.Close()
	core, e := NewCore(scoped, journal)
	if e != nil {
		t.Fatal(e)
	}
	endpoint, scope, e := core.PublicBinding()
	if e != nil || endpoint.Scheme() != "http" || endpoint.Wallet() != "owned-group" {
		t.Fatal("public binding", e)
	}
	encoded, e := json.Marshal(scope)
	if e != nil || bytes.Contains(encoded, []byte("owned-synthetic")) {
		t.Fatal("credentials exposed by public binding", e)
	}
	scope["caller_mutation"] = "must remain private"
	_, second, e := core.PublicBinding()
	if e != nil || second["caller_mutation"] != nil {
		t.Fatal("binding map aliases caller memory", e)
	}
	id, e := uuid()
	if e != nil {
		t.Fatal(e)
	}
	identity, e := NewIdentity(id, RPCBacked, node.Network, "")
	if e != nil {
		t.Fatal(e)
	}
	database, e := CreateDatabase(ctx, filepath.Join(directory, "wallet.sqlite"), identity, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer database.Close()
	groups, e := NewGroupManager(database, GroupManagerOptions{Core: core})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = groups.ReceiveCore(ctx, "denied", CoreReceiveOptions{}); !errors.Is(e, sdk.AMBIGUOUS_BROADCAST) || issuance.Load() != 0 {
		t.Fatal("implicit Core group issuance", e)
	}
	options := CoreReceiveOptions{WalletOperation: CoreOperation{Authorize: true}, Account: 3, Purpose: "change"}
	issued, e := groups.ReceiveCore(ctx, "original-core-group", options)
	if e != nil || !issued.Equal(selected) || issuance.Load() != 1 {
		t.Fatal("typed delegated group issuance", e)
	}
	if _, e = groups.ReceiveCore(ctx, "original-core-group", options); !errors.Is(e, sdk.DUPLICATE_OPERATION) || issuance.Load() != 1 {
		t.Fatal("delegated operation replay", e)
	}
	otherRPC, e := root.ForWallet("other-wallet")
	if e != nil {
		t.Fatal(e)
	}
	defer otherRPC.Close()
	otherCore, e := NewCore(otherRPC, journal)
	if e != nil {
		t.Fatal(e)
	}
	other, e := NewGroupManager(database, GroupManagerOptions{Core: otherCore})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = other.ReceiveCore(ctx, "scope-replacement", options); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) || issuance.Load() != 1 {
		t.Fatal("permanent custody scope changed", e)
	}
	capabilities, e := groups.Capabilities(ctx)
	if e != nil || !capabilities["core_receive"] || capabilities["private_custody"] || capabilities["public_inspection"] || capabilities["group_recovery_complete"] {
		t.Fatal("Core scope capabilities", capabilities, e)
	}
}
