// SPDX-License-Identifier: MIT
package transactions

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpcauthority"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var syntheticTip = strings.Repeat("12", 32)

func readinessEvidence() (map[string]any, map[string]any) {
	chain := map[string]any{"bestblockhash": syntheticTip, "blocks": json.Number("178"), "headers": json.Number("178"), "initialblockdownload": false}
	wallet := map[string]any{"lastprocessedblock": map[string]any{"hash": syntheticTip, "height": json.Number("178")}, "private_keys_enabled": true, "scanning": false, "accounting_complete": true, "pq_group_authentication_pending": false, "pq_group_catchup_pending": false, "pq_recovery_pending": false, "pq_group_catchup_error": "", "mercaweave_recovery": map[string]any{"status": "complete", "error": "", "authentication_pending": false, "authentication_failed": false, "catchup_pending": false, "catchup_in_progress": false}, "pq_capabilities": map[string]any{"native_wallet_initialized": true, "locked": false, "signature_algorithm": "ML-DSA-65", "standard_pq_available": true, "standard_pq_requires_unlock": false, "mercaweave_active": true, "mercaweave_available": true, "mercaweave_requires_unlock": false}}
	return chain, wallet
}
func TestIndependentCoreReadinessGates(t *testing.T) {
	chain, wallet := readinessEvidence()
	if !EvaluateWalletReadiness(chain, wallet, true).Ready {
		t.Fatal("complete evidence rejected")
	}
	for _, key := range []string{"lastprocessedblock", "private_keys_enabled", "scanning", "accounting_complete", "pq_group_authentication_pending", "pq_group_catchup_pending", "pq_recovery_pending", "pq_group_catchup_error", "mercaweave_recovery", "pq_capabilities"} {
		t.Run(key, func(t *testing.T) {
			chain, wallet := readinessEvidence()
			delete(wallet, key)
			if EvaluateWalletReadiness(chain, wallet, true).Ready {
				t.Fatal("missing independent gate allowed")
			}
		})
	}
	for _, key := range []string{"bestblockhash", "blocks", "headers", "initialblockdownload"} {
		t.Run(key, func(t *testing.T) {
			chain, wallet := readinessEvidence()
			delete(chain, key)
			if EvaluateWalletReadiness(chain, wallet, true).Ready {
				t.Fatal("missing chain gate allowed")
			}
		})
	}
	if EvaluateWalletReadiness(nil, nil, false).Ready {
		t.Fatal("zero readiness")
	}
}
func mockTransaction(t *testing.T) (Transaction, []Recipient, amounts.FeeLimits) {
	t.Helper()
	p, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	a, _ := addresses.New(p, 2, make([]byte, 32))
	one, _ := amounts.New(1000)
	two, _ := amounts.New(2000)
	r1, _ := NewRecipient(a, one)
	r2, _ := NewRecipient(a, two)
	txid, _ := ParseTransactionID(strings.Repeat("23", 32))
	input, _ := NewInput(Outpoint{Transaction: txid, Index: 1}, ^uint32(0), nil, nil)
	recipients := []Recipient{r1, r2}
	tx, e := Unsigned(p, []Input{input}, recipients, 0)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(10000)
	rate, _ := amounts.NewFeeRate(100, 1)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	return tx, recipients, limits
}
func coreTransaction(tx Transaction) map[string]any {
	inputs := make([]any, len(tx.Inputs()))
	for i, input := range tx.Inputs() {
		parts := []string{}
		for _, part := range input.Witness() {
			parts = append(parts, hex.EncodeToString(part))
		}
		inputs[i] = map[string]any{"txid": input.Outpoint().Transaction.String(), "vout": input.Outpoint().Index, "sequence": input.Sequence(), "scriptSig": map[string]any{"hex": hex.EncodeToString(input.ScriptSig())}, "txinwitness": parts}
	}
	outputs := make([]any, len(tx.Outputs()))
	for i, output := range tx.Outputs() {
		outputs[i] = map[string]any{"n": output.Index(), "value": output.Amount(), "scriptPubKey": map[string]any{"hex": hex.EncodeToString(output.Script())}}
	}
	return map[string]any{"txid": tx.ID().String(), "hash": tx.WitnessID().String(), "version": tx.Version(), "locktime": tx.Locktime(), "size": tx.Metrics().Serialized(), "vsize": tx.Metrics().Serialized(), "weight": tx.Metrics().Weight(), "vin": inputs, "vout": outputs}
}

// Amount.MarshalJSON uses base units; this synthetic Core response must use MCA
// tokens, matching real Core independently from canonical interchange encoding.
func coreResponse(tx Transaction) map[string]any {
	o := coreTransaction(tx)
	for _, v := range o["vout"].([]any) {
		row := v.(map[string]any)
		units := row["value"].(amounts.Amount)
		row["value"] = json.Number(units.String())
	}
	return o
}
func mockCore(t *testing.T, override func(rpctest.Request) (rpctest.Reply, bool)) (*Client, *Journal, *rpc.Client) {
	t.Helper()
	_, root := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		if override != nil {
			if reply, ok := override(request); ok {
				return reply
			}
		}
		chain, wallet := readinessEvidence()
		switch request.Method {
		case "getblockchaininfo":
			return rpctest.Reply{Result: chain}
		case "getbestblockhash":
			return rpctest.Reply{Result: syntheticTip}
		case "getwalletinfo":
			return rpctest.Reply{Result: wallet}
		case "decoderawtransaction":
			raw, _ := hex.DecodeString(request.Parameters[0].(string))
			tx, e := Decode(raw, Limits{})
			if e != nil {
				return rpctest.Reply{Code: -22}
			}
			return rpctest.Reply{Result: coreResponse(tx)}
		case "gettxout":
			return rpctest.Reply{Result: map[string]any{"bestblock": syntheticTip, "confirmations": 120, "coinbase": false, "value": json.Number("100.00"), "scriptPubKey": map[string]any{"hex": hex.EncodeToString(append([]byte{0x52, 0x20}, make([]byte, 32)...))}}}
		case "getrawmempool":
			return rpctest.Reply{Result: []any{}}
		default:
			return rpctest.Reply{Code: -32601}
		}
	})
	wallet, e := root.ForWallet("owned-controller")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	j := journal(t)
	client, e := New(wallet, j)
	if e != nil {
		t.Fatal(e)
	}
	return client, j, root
}
func TestTypedControllersRequireExplicitFinancialAuthority(t *testing.T) {
	tx, _, limits := mockTransaction(t)
	c, j, root := mockCore(t, nil)
	for _, fn := range []func() error{func() error {
		_, e := c.Sign(context.Background(), tx.Raw(), FinancialOptions{Limits: limits})
		return e
	}, func() error {
		_, e := c.Broadcast(context.Background(), tx.Raw(), FinancialOptions{Limits: limits})
		return e
	}, func() error { _, e := c.Fund(context.Background(), tx.Raw(), FundingOptions{}); return e }, func() error { _, e := c.PSBTProcess(context.Background(), "invalid", FinancialOptions{}); return e }} {
		e := fn()
		var typed *sdk.Error
		if !errors.As(e, &typed) || typed.Outcome() != m.NotSubmitted {
			t.Fatal("missing explicit authority", e)
		}
	}
	if _, e := root.ExecuteControlled(context.Background(), rpcauthority.Operation{}); e == nil {
		t.Fatal("zero sealed authority")
	}
	if _, e := root.Call(context.Background(), "sendrawtransaction", []any{tx.Hex()}); e == nil {
		t.Fatal("raw spending bypass")
	}
	status, e := j.StorageStatus(context.Background())
	if e != nil || status.Operations != 0 {
		t.Fatal("unauthorized mutation created claim", e)
	}
}
func TestCompletedSigningSurvivesCancellationAndReopen(t *testing.T) {
	tx, _, limits := mockTransaction(t)
	raw, e := Serialize(tx, [][][]byte{{make([]byte, 3309), make([]byte, 1952)}}, MaxRawBytes)
	if e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	c, j, _ := mockCore(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "signrawtransactionwithwallet" {
			calls.Add(1)
			return rpctest.Reply{Result: map[string]any{"hex": hex.EncodeToString(raw), "complete": true}}, true
		}
		return rpctest.Reply{}, false
	})
	result, e := c.Sign(context.Background(), tx.Raw(), FinancialOptions{true, "sign:complete", limits})
	if e != nil || !result.Complete || !bytes.Equal(result.Transaction.Raw(), raw) {
		t.Fatal("typed signature result", e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	value, e := operation(ctx, c, "signrawtransactionwithwallet", []any{tx.Hex()}, "sign:cancel-after-response", "sign", map[string]any{"raw": tx.Hex()}, func(v any) (string, error) { cancel(); return rpc.StringField(v, "hex") })
	if e != nil || value != hex.EncodeToString(raw) || ctx.Err() == nil {
		t.Fatal("completed execution lost after cancel", e)
	}
	if calls.Load() != 2 {
		t.Fatal("unexpected replay")
	}
	path := j.db.Path()
	if e = j.Close(); e != nil {
		t.Fatal(e)
	}
	reopen, e := NewJournal(context.Background(), path, JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopen.Close()
	for _, id := range []string{"sign:complete", "sign:cancel-after-response"} {
		evidence, e := reopen.ResultEvidence(context.Background(), id)
		if e != nil || evidence["hex"] != hex.EncodeToString(raw) {
			t.Fatal("durable completed bytes lost", e)
		}
		record, e := reopen.Evidence(context.Background(), id)
		if e != nil || record.State != "COMPLETED" {
			t.Fatal("cancel falsely represented rollback", e)
		}
	}
	if _, e = reopen.db.Exec(context.Background(), "UPDATE operation_results SET evidence='lost'"); e == nil {
		t.Fatal("immutable completed evidence modified")
	}
}
func TestAmbiguousExecutionIsNotReplayedAndHoldsJournal(t *testing.T) {
	tx, _, limits := mockTransaction(t)
	var calls atomic.Int32
	c, j, _ := mockCore(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "signrawtransactionwithwallet" {
			calls.Add(1)
			return rpctest.Reply{Disconnect: true}, true
		}
		return rpctest.Reply{}, false
	})
	_, e := c.Sign(context.Background(), tx.Raw(), FinancialOptions{true, "sign:lost-response", limits})
	var typed *sdk.Error
	if !errors.As(e, &typed) || typed.Outcome() != m.Ambiguous || !typed.ReconciliationRequired() {
		t.Fatal("unknown execution lost", e)
	}
	record, e := j.Evidence(context.Background(), "sign:lost-response")
	if e != nil || record.State != "AMBIGUOUS" {
		t.Fatal("uncertain execution not held", e)
	}
	_, e = c.Sign(context.Background(), tx.Raw(), FinancialOptions{true, "sign:replacement", limits})
	if !errors.Is(e, sdk.RECONCILIATION_REQUIRED) || calls.Load() != 1 {
		t.Fatal("ambiguous financial replay", calls.Load(), e)
	}
}
func TestMalformedCompletedResultRetainsOriginalBytes(t *testing.T) {
	tx, _, limits := mockTransaction(t)
	c, j, _ := mockCore(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "signrawtransactionwithwallet" {
			return rpctest.Reply{Result: map[string]any{"hex": "010203", "complete": true}}, true
		}
		return rpctest.Reply{}, false
	})
	_, e := c.Sign(context.Background(), tx.Raw(), FinancialOptions{true, "sign:malformed", limits})
	if !errors.Is(e, sdk.AMBIGUOUS_PAYMENT) {
		t.Fatal("post-execution failure overstated", e)
	}
	record, _ := j.Evidence(context.Background(), "sign:malformed")
	artifact, _ := j.ResultEvidence(context.Background(), "sign:malformed")
	if record.State != "AMBIGUOUS" || artifact["hex"] != "010203" {
		t.Fatal("original response discarded")
	}
}
func TestJournalCloseDrainsDispatchedController(t *testing.T) {
	tx, _, limits := mockTransaction(t)
	raw, _ := Serialize(tx, [][][]byte{{{1}}}, MaxRawBytes)
	started, release := make(chan struct{}), make(chan struct{})
	c, j, _ := mockCore(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "signrawtransactionwithwallet" {
			close(started)
			<-release
			return rpctest.Reply{Result: map[string]any{"hex": hex.EncodeToString(raw), "complete": true}}, true
		}
		return rpctest.Reply{}, false
	})
	done := make(chan error, 1)
	go func() {
		_, e := c.Sign(context.Background(), tx.Raw(), FinancialOptions{true, "sign:close", limits})
		done <- e
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("financial operation did not dispatch")
	}
	closed := make(chan error, 1)
	go func() { closed <- j.Close() }()
	select {
	case <-closed:
		t.Fatal("journal closed with active private work")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if e := <-closed; e != nil {
		t.Fatal(e)
	}
	reopen, e := NewJournal(context.Background(), j.db.Path(), JournalPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopen.Close()
	artifact, e := reopen.ResultEvidence(context.Background(), "sign:close")
	if e != nil || artifact["hex"] != hex.EncodeToString(raw) {
		t.Fatal("close discarded completion evidence", e)
	}
}
func TestRepeatedDestinationCoreRestrictionPreservesOrderedAlternative(t *testing.T) {
	tx, recipients, _ := mockTransaction(t)
	var construction atomic.Int32
	c, _, _ := mockCore(t, func(request rpctest.Request) (rpctest.Reply, bool) {
		if request.Method == "createrawtransaction" {
			construction.Add(1)
		}
		return rpctest.Reply{}, false
	})
	if _, e := c.Construct(context.Background(), tx.Inputs(), recipients, 0, false); !errors.Is(e, sdk.UNQUALIFIED_COMPATIBILITY) || construction.Load() != 0 {
		t.Fatal("Core repeated destinations not rejected before execution", e)
	}
	ordered, e := c.ConstructOrdered(context.Background(), tx.Inputs(), recipients, 0)
	if e != nil || len(ordered.Outputs()) != 2 || ordered.Outputs()[0].Amount() != recipients[0].Amount() || ordered.Outputs()[1].Amount() != recipients[1].Amount() {
		t.Fatal("repeated payments merged or remapped", e)
	}
	if strings.Contains(fmt.Sprintf("%+v", ordered), ordered.Hex()) {
		t.Fatal("wire diagnostic leak")
	}
}
