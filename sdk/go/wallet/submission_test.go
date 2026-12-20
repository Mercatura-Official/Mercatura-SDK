// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

type submissionFixture struct {
	mu           sync.Mutex
	provider     *ownedWalletProvider
	sent         int
	disconnect   bool
	estimate     bool
	transactions map[id.TransactionID]wire.Transaction
	sockets      map[string]int
	violation    bool
}

func fixtureParameters(request map[string]any, name string, index int) any {
	switch params := request["params"].(type) {
	case []any:
		if index < len(params) {
			return params[index]
		}
	case map[string]any:
		return params[name]
	}
	return nil
}
func (f *submissionFixture) transaction(ctx context.Context, txid id.TransactionID) (wire.Transaction, *id.BlockHash, bool) {
	f.provider.mu.Lock()
	defer f.provider.mu.Unlock()
	for _, block := range f.provider.blocks {
		for i := 0; i < block.TransactionCount(); i++ {
			transaction, e := block.Transaction(i)
			if e == nil && transaction.ID() == txid {
				hash := block.header.Hash
				return transaction, &hash, true
			}
		}
	}
	transaction, ok := f.transactions[txid]
	return transaction, nil, ok
}
func submissionFixtureClient(t *testing.T, provider *ownedWalletProvider) (*CoreBlockchainProvider, *submissionFixture) {
	t.Helper()
	f := &submissionFixture{provider: provider, transactions: map[id.TransactionID]wire.Transaction{}, sockets: map[string]int{}}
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
		step := f.sockets[r.RemoteAddr]
		if step < 3 {
			expected := []string{"getblockchaininfo", "getblockhash", "getnetworkinfo"}[step]
			if method != expected {
				f.violation = true
			}
			f.sockets[r.RemoteAddr] = step + 1
		}
		ctx := r.Context()
		status, e := provider.Status(ctx)
		if e != nil {
			t.Error(e)
			return
		}
		var result any
		var errorValue any
		switch method {
		case "getblockchaininfo":
			result = map[string]any{"chain": provider.network.RPCChain(), "blocks": status.Height, "headers": status.Height, "bestblockhash": status.BlockHash.String(), "initialblockdownload": false, "pruned": false}
		case "getblockhash":
			height, _ := fixtureParameters(request, "height", 0).(json.Number).Int64()
			hash, e := provider.BlockHash(ctx, height)
			if e != nil {
				errorValue = map[string]any{"code": -8, "message": "owned height unavailable"}
			} else {
				result = hash.String()
			}
		case "getnetworkinfo":
			result = map[string]any{"version": 10004, "subversion": "owned Go independent submission fixture", "protocolversion": 70016, "networkactive": true, "connections": 0, "relayfee": json.Number("0.01")}
		case "getmempoolinfo":
			result = map[string]any{"mempoolminfee": json.Number("0.01")}
		case "estimatesmartfee":
			result = map[string]any{"errors": []string{"owned unavailable estimator"}}
			if f.estimate {
				result = map[string]any{"feerate": json.Number("0.01")}
			}
		case "decoderawtransaction":
			text, _ := fixtureParameters(request, "hexstring", 0).(string)
			raw, e := hex.DecodeString(text)
			if e != nil {
				t.Error(e)
				return
			}
			transaction, e := wire.Decode(raw, wire.Limits{})
			if e != nil {
				t.Error(e)
				return
			}
			result = transactionRPC(transaction)
		case "getrawtransaction":
			text, _ := fixtureParameters(request, "txid", 0).(string)
			txid, e := id.ParseTransactionID(text)
			if e != nil {
				t.Error(e)
				return
			}
			transaction, block, ok := f.transaction(ctx, txid)
			if !ok {
				errorValue = map[string]any{"code": -5, "message": "owned raw transaction unavailable"}
			} else {
				result = transactionRPC(transaction)
				if block != nil {
					result.(map[string]any)["blockhash"] = block.String()
				}
			}
		case "gettxout":
			text, _ := fixtureParameters(request, "txid", 0).(string)
			index, _ := fixtureParameters(request, "n", 1).(json.Number).Int64()
			txid, e := id.ParseTransactionID(text)
			if e != nil {
				t.Error(e)
				return
			}
			point := id.Outpoint{Transaction: txid, Index: uint32(index)}
			observation, e := provider.Unspent(ctx, point)
			if e != nil {
				t.Error(e)
				return
			}
			if observation.Amount != nil && observation.Script != nil {
				result = map[string]any{"bestblock": status.BlockHash.String(), "confirmations": *observation.Confirmations, "value": json.Number(observation.Amount.String()), "coinbase": *observation.Coinbase, "scriptPubKey": map[string]any{"hex": hex.EncodeToString(observation.Script.Raw())}}
			}
		case "testmempoolaccept":
			texts := fixtureParameters(request, "rawtxs", 0).([]any)
			raw, _ := hex.DecodeString(texts[0].(string))
			transaction, e := wire.Decode(raw, wire.Limits{})
			if e != nil {
				t.Error(e)
				return
			}
			var input, output amounts.Amount
			for _, in := range transaction.Inputs() {
				past, _, ok := f.transaction(ctx, in.Outpoint().Transaction)
				if !ok {
					t.Error("owned previous transaction missing")
					return
				}
				input, _ = input.Add(past.Outputs()[in.Outpoint().Index].Amount())
			}
			for _, out := range transaction.Outputs() {
				output, _ = output.Add(out.Amount())
			}
			fee, _ := input.Subtract(output)
			result = []any{map[string]any{"txid": transaction.ID().String(), "wtxid": transaction.WitnessID().String(), "allowed": true, "vsize": len(raw), "fee_size": len(raw), "fees": map[string]any{"base": json.Number(fee.String())}}}
		case "sendrawtransaction":
			text, _ := fixtureParameters(request, "hexstring", 0).(string)
			raw, _ := hex.DecodeString(text)
			transaction, e := wire.Decode(raw, wire.Limits{})
			if e != nil {
				t.Error(e)
				return
			}
			f.sent++
			f.transactions[transaction.ID()] = transaction
			provider.mu.Lock()
			provider.mempool = []wire.Transaction{transaction}
			provider.sequence++
			provider.mu.Unlock()
			if f.disconnect {
				connection, _, e := w.(http.Hijacker).Hijack()
				if e == nil {
					connection.Close()
				}
				return
			}
			result = transaction.ID().String()
		case "getrawmempool":
			verbose := fixtureParameters(request, "verbose", 0) == true
			if verbose {
				result = map[string]any{}
				for txid := range f.transactions {
					result.(map[string]any)[txid.String()] = map[string]any{"depends": []any{}}
				}
			} else {
				ids := make([]string, 0, len(f.transactions))
				for txid := range f.transactions {
					ids = append(ids, txid.String())
				}
				result = map[string]any{"txids": ids, "mempool_sequence": json.Number(fmt.Sprint(provider.sequence))}
			}
		case "getblockheader":
			text, _ := fixtureParameters(request, "blockhash", 0).(string)
			hash, _ := id.ParseBlockHash(text)
			header, e := provider.Header(ctx, hash)
			if e != nil {
				t.Error(e)
				return
			}
			result = map[string]any{"hash": hash.String(), "height": header.Height, "confirmations": int64(header.Confirmations)}
			if header.Previous != nil {
				result.(map[string]any)["previousblockhash"] = header.Previous.String()
			}
		default:
			errorValue = map[string]any{"code": -32601, "message": "unsupported owned fixture operation"}
		}
		response := map[string]any{"jsonrpc": "2.0", "id": request["id"]}
		if errorValue != nil {
			response["error"] = errorValue
		} else {
			response["result"] = result
		}
		if e = json.NewEncoder(w).Encode(response); e != nil {
			t.Error(e)
		}
	}))
	t.Cleanup(server.Close)
	u, _ := url.Parse(server.URL)
	port, _ := strconv.Atoi(u.Port())
	endpoint, e := rpc.NewEndpoint(provider.network, rpc.EndpointOptions{Host: u.Hostname(), Port: uint16(port)})
	if e != nil {
		t.Fatal(e)
	}
	credentials, _ := rpc.NewCredentials("owned", "synthetic")
	authentication, _ := rpc.StaticCredentials(credentials)
	client, e := rpc.New(endpoint, authentication, rpc.Config{Connections: 1, DisableRetries: true})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { client.Close() })
	core, e := NewCoreBlockchainProvider(client, provider.network, ProviderPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	return core, f
}
func TestIndependentPublicSubmissionAmbiguityReconcilesExactOriginalWithoutReplay(t *testing.T) {
	wallet, provider, signer, preview, library := independentSigningFixture(t)
	ctx := context.Background()
	reservation, e := signer.Approve(ctx, "owned-ambiguous-payment", preview, true)
	if e != nil {
		t.Fatal(e)
	}
	payment, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	if e != nil {
		t.Fatal(e)
	}
	core, fixture := submissionFixtureClient(t, provider)
	fixture.disconnect = true
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	journal, e := transactions.NewJournal(ctx, filepath.Join(dir, "journal.sqlite"), transactions.JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer journal.Close()
	submitter, e := NewSubmitter(wallet.state.database, core, journal)
	if e != nil {
		t.Fatal(e)
	}
	if e = wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	if e = library.Close(); e != nil {
		t.Fatal(e)
	} // Submission uses only retained public evidence.
	status, e := submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true)
	if !errors.Is(e, sdk.RECONCILIATION_REQUIRED) || status.State != "AMBIGUOUS" {
		t.Fatal(status, e)
	}
	var structured *sdk.Error
	if !errors.As(e, &structured) || structured.Outcome() != m.Ambiguous {
		t.Fatal("uncertain dispatch lost ambiguity", e)
	}
	if _, e = submitter.Broadcast(ctx, reservation.Operation, reservation.Claim, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("ambiguous replay", e)
	}
	status, e = submitter.Reconcile(ctx, reservation.Operation, reservation.Claim)
	if e != nil || status.State != "SUBMITTED" || status.Confirmations == nil || *status.Confirmations != 0 {
		t.Fatal(status, e)
	}
	fixture.mu.Lock()
	sent, sockets, violation := fixture.sent, len(fixture.sockets), fixture.violation
	fixture.mu.Unlock()
	if sent != 1 || sockets < 2 || violation {
		t.Fatal("replay or replacement connection bypass", sent, sockets, violation)
	}
	evidence, found, e := submitter.store.SignedEvidence(ctx, reservation.Operation)
	if e != nil || !found || !bytes.Equal(evidence.Raw(), payment.Raw()) {
		t.Fatal(found, e)
	}
}
func TestProviderExactFeeQuotePreservesUnavailableAndExplicitMinimumPolicy(t *testing.T) {
	_, provider, _, _, _ := independentSigningFixture(t)
	core, fixture := submissionFixtureClient(t, provider)
	maximum, _ := amounts.New(100)
	maximumRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maximumRate)
	request := FeeQuoteRequest{SerializedBytes: 5362, VerificationCost: 4, Limits: limits}
	quote, e := core.FeeQuote(context.Background(), request)
	if e != nil || quote.Available || quote.Rate != nil || quote.NetworkFee != nil {
		t.Fatal(quote, e)
	}
	fixture.mu.Lock()
	fixture.estimate = true
	fixture.mu.Unlock()
	quote, e = core.FeeQuote(context.Background(), request)
	if e != nil || !quote.Available || quote.NetworkFee == nil || quote.NetworkFee.Units() != 6 {
		t.Fatal(quote, e)
	}
	zero, _ := amounts.NewFeeRate(0, 1)
	request.Rate = &zero
	if _, e = core.FeeQuote(context.Background(), request); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal("under-minimum explicit rate silently raised", e)
	}
}
