// SPDX-License-Identifier: MIT
package wallet

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

type providerFixture struct {
	mu                                  sync.Mutex
	profile                             network.Parameters
	tip                                 string
	sequence                            uint64
	dependencies                        map[string][]string
	unavailable, cycle, changed, pruned bool
	privateRequests                     int
}

func providerFixtureClient(t *testing.T) (*CoreBlockchainProvider, *providerFixture) {
	t.Helper()
	profile, _ := network.New(network.Regtest, network.Options{})
	f := &providerFixture{profile: profile, tip: strings.Repeat("ab", 32), sequence: 9007199254740993, dependencies: map[string][]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if e := decoder.Decode(&request); e != nil {
			t.Error(e)
			return
		}
		method, _ := request["method"].(string)
		f.mu.Lock()
		defer f.mu.Unlock()
		var result any
		var errorValue any
		switch method {
		case "getblockchaininfo":
			result = map[string]any{"chain": "regtest", "blocks": 1, "headers": 1, "bestblockhash": f.tip, "initialblockdownload": false, "pruned": f.pruned}
			if f.pruned {
				result.(map[string]any)["pruneheight"] = 1
			}
		case "getblockhash":
			var height json.Number
			switch params := request["params"].(type) {
			case []any:
				height = params[0].(json.Number)
			case map[string]any:
				height = params["height"].(json.Number)
			}
			if height.String() == "0" {
				result = profile.GenesisHash()
			} else {
				result = f.tip
				if f.changed {
					result = strings.Repeat("cd", 32)
				}
			}
		case "getnetworkinfo":
			result = map[string]any{"version": 10004, "subversion": "owned fixture", "protocolversion": 70016, "networkactive": true, "connections": 0}
		case "getblockheader":
			result = map[string]any{"hash": f.tip, "height": 1, "confirmations": 1, "previousblockhash": profile.GenesisHash()}
		case "getrawtransaction":
			errorValue = map[string]any{"code": -5, "message": "owned pruned or unavailable fixture"}
		case "getblock":
			errorValue = map[string]any{"code": -1, "message": "owned pruned fixture"}
		case "gettxout":
			result = nil
		case "getrawmempool":
			params := request["params"].([]any)
			if params[0] == true {
				verbose := map[string]any{}
				for txid, parents := range f.dependencies {
					p := make([]any, len(parents))
					for i, v := range parents {
						p[i] = v
					}
					verbose[txid] = map[string]any{"depends": p}
				}
				result = verbose
			} else {
				ids := make([]string, 0, len(f.dependencies))
				for txid := range f.dependencies {
					ids = append(ids, txid)
				}
				result = map[string]any{"txids": ids, "mempool_sequence": f.sequence}
			}
		default:
			f.privateRequests++
			errorValue = map[string]any{"code": -32601, "message": "unsupported"}
		}
		response := map[string]any{"jsonrpc": "2.0", "id": request["id"]}
		if errorValue != nil {
			response["error"] = errorValue
		} else {
			response["result"] = result
		}
		if e := json.NewEncoder(w).Encode(response); e != nil {
			t.Error(e)
		}
	}))
	t.Cleanup(server.Close)
	u, _ := url.Parse(server.URL)
	port, _ := strconv.Atoi(u.Port())
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{Host: u.Hostname(), Port: uint16(port)})
	if e != nil {
		t.Fatal(e)
	}
	credentials, _ := rpc.NewCredentials("owned", "synthetic")
	auth, _ := rpc.StaticCredentials(credentials)
	client, e := rpc.New(endpoint, auth, rpc.Config{Connections: 1})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { client.Close() })
	provider, e := NewCoreBlockchainProvider(client, profile, ProviderPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	return provider, f
}
func TestIndependentProviderIdentityUnknownEvidencePruningAndHeaderPage(t *testing.T) {
	p, f := providerFixtureClient(t)
	ctx := context.Background()
	status, e := p.Status(ctx)
	if e != nil || !status.CanScanFrom(1) || status.FinanciallyReady() {
		t.Fatal(status, e)
	}
	page, e := p.HeaderPage(ctx, nil, 1)
	if e != nil || len(page.Headers) != 1 || !page.CompleteAtObservedTip {
		t.Fatal(page, e)
	}
	txid, _ := id.ParseTransactionID(strings.Repeat("12", 32))
	evidence, e := p.Transaction(ctx, txid, nil)
	if e != nil || evidence.Availability != Unknown || evidence.Transaction.Valid() {
		t.Fatal(evidence, e)
	}
	previous, e := p.PreviousOutput(ctx, id.Outpoint{Transaction: txid}, nil)
	if e != nil || previous.Availability != Unknown {
		t.Fatal(previous, e)
	}
	tip, _ := id.ParseBlockHash(f.tip)
	if _, e = p.Block(ctx, tip); !errors.Is(e, sdk.RECOVERY_HISTORY_UNAVAILABLE) {
		t.Fatal(e)
	}
	f.mu.Lock()
	f.pruned = true
	f.mu.Unlock()
	status, e = p.Status(ctx)
	if e != nil || status.CanScanFrom(0) || !status.CanScanFrom(1) {
		t.Fatal(status, e)
	}
	f.mu.Lock()
	f.changed = true
	f.mu.Unlock()
	if _, e = p.Status(ctx); !errors.Is(e, sdk.REORGANIZATION_DETECTED) {
		t.Fatal("unanchored tip", e)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.privateRequests != 0 {
		t.Fatal("provider dispatched financial call")
	}
}
func TestMempoolSnapshotDeterministicDependencyOrderingExactSequenceAndCycle(t *testing.T) {
	p, f := providerFixtureClient(t)
	parent := strings.Repeat("ff", 32)
	child := strings.Repeat("00", 32)
	independent := strings.Repeat("88", 32)
	f.mu.Lock()
	f.dependencies = map[string][]string{child: {parent}, parent: {}, independent: {}}
	f.mu.Unlock()
	s, e := p.MempoolSnapshot(context.Background(), 3)
	if e != nil {
		t.Fatal(e)
	}
	if s.NodeSequence != 9007199254740993 || len(s.TransactionIDs) != 3 || s.TransactionIDs[0].String() != independent || s.TransactionIDs[1].String() != parent || s.TransactionIDs[2].String() != child {
		t.Fatal(s)
	}
	again, e := p.MempoolSnapshot(context.Background(), 3)
	if e != nil || s.Fingerprint != again.Fingerprint {
		t.Fatal(again, e)
	}
	if _, e = p.MempoolSnapshot(context.Background(), 2); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("mempool bound", e)
	}
	f.mu.Lock()
	f.dependencies[parent] = []string{child}
	f.mu.Unlock()
	if _, e = p.MempoolSnapshot(context.Background(), 3); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("cycle", e)
	}
	f.mu.Lock()
	f.dependencies[parent] = []string{strings.Repeat("ab", 32)}
	f.mu.Unlock()
	if _, e = p.MempoolSnapshot(context.Background(), 3); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
		t.Fatal("missing parent", e)
	}
}
func TestProviderRejectsWrongNetworkWalletRoutingAndZeroPolicy(t *testing.T) {
	p, _ := providerFixtureClient(t)
	other, _ := network.New(network.Mainnet, network.Options{})
	if _, e := NewCoreBlockchainProvider(p.client, other, ProviderPolicy{}); !errors.Is(e, sdk.NETWORK_MISMATCH) {
		t.Fatal(e)
	}
	if _, e := NewCoreBlockchainProvider(p.client, p.network, ProviderPolicy{HeaderBatch: 129}); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal(e)
	}
	var zero CoreBlockchainProvider
	if _, e := zero.Status(context.Background()); e == nil {
		t.Fatal("zero provider accepted")
	}
	if _, e := p.HeaderPage(context.Background(), nil, 129); !errors.Is(e, sdk.INVALID_PARAMETER) {
		t.Fatal(e)
	}
}
