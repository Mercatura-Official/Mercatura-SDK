// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

// The owned RPC fixture provides structural witness bytes, never claims native
// signature validity or consensus acceptance. Live Core qualification is separate.
type withdrawalControllerFixture struct {
	f                    *exchangeControllerFixture
	service              *WithdrawalService
	funding              transactions.Transaction
	address              addresses.Address
	request              WithdrawalAuthorization
	sent, signed, funded int
	disconnectSend       bool
	tamperSign           bool
	submitted            transactions.Transaction
}

func decodeFixture(t *testing.T, value any) transactions.Transaction {
	t.Helper()
	raw, e := hex.DecodeString(value.(string))
	if e != nil {
		t.Fatal(e)
	}
	tx, e := transactions.Decode(raw, transactions.Limits{MaximumBytes: transactions.MaxRawBytes})
	if e != nil {
		t.Fatal(e)
	}
	return tx
}
func fixtureDecoded(tx transactions.Transaction) map[string]any {
	inputs := make([]any, len(tx.Inputs()))
	for i, input := range tx.Inputs() {
		witness := []any{}
		for _, part := range input.Witness() {
			witness = append(witness, hex.EncodeToString(part))
		}
		inputs[i] = map[string]any{"txid": input.Outpoint().Transaction.String(), "vout": input.Outpoint().Index, "sequence": input.Sequence(), "scriptSig": map[string]any{"hex": hex.EncodeToString(input.ScriptSig())}, "txinwitness": witness}
	}
	outputs := make([]any, len(tx.Outputs()))
	for i, output := range tx.Outputs() {
		outputs[i] = map[string]any{"n": output.Index(), "value": json.Number(output.Amount().String()), "scriptPubKey": map[string]any{"hex": hex.EncodeToString(output.Script())}}
	}
	return map[string]any{"txid": tx.ID().String(), "hash": tx.WitnessID().String(), "version": tx.Version(), "locktime": tx.Locktime(), "size": tx.Metrics().Serialized(), "vsize": tx.Metrics().Serialized(), "weight": tx.Metrics().Weight(), "vin": inputs, "vout": outputs}
}
func withdrawalControllers(t *testing.T, policies ...Policy) *withdrawalControllerFixture {
	return withdrawalControllersSetup(t, false, policies...)
}
func withdrawalControllersSetup(t *testing.T, split bool, policies ...Policy) *withdrawalControllerFixture {
	t.Helper()
	ctx := context.Background()
	f := exchangeControllers(t, policies...)
	allocated, e := f.allocator.Allocate(ctx, AllocateOptions{Request: AllocationRequest{ID: "funding-address", Alias: "hot", Customer: "customer", Policy: StandardPQ}, BackupPath: filepath.Join(f.root, "funding-backup.sqlite"), Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	addr, e := addresses.Parse(allocated.address, f.anchor.Network())
	if e != nil {
		t.Fatal(e)
	}
	point, _ := transactions.ParseTransactionID(strings.Repeat("9", 64))
	input, _ := transactions.NewInput(transactions.Outpoint{Transaction: point}, math.MaxUint32, nil, nil)
	amount, _ := amounts.New(10000)
	recipient, _ := transactions.NewRecipient(addr, amount)
	recipients := []transactions.Recipient{recipient}
	if split {
		half, _ := amounts.New(5000)
		part, _ := transactions.NewRecipient(addr, half)
		recipients = []transactions.Recipient{part, part}
	}
	funding, e := transactions.Unsigned(f.anchor.Network(), []transactions.Input{input}, recipients, 0)
	if e != nil {
		t.Fatal(e)
	}
	f.mu.Lock()
	f.balance = 10000
	f.transactions[funding.ID().String()] = map[string]any{"txid": funding.ID().String(), "hex": funding.Hex(), "confirmations": 24, "blockhash": f.blockHash(155), "walletconflicts": []any{}}
	f.mu.Unlock()
	_, accounting := accountingControllers(t, f)
	drainAccounting(t, accounting)
	service, e := NewWithdrawalService(ctx, f.registry, accounting, WithdrawalOptions{})
	if e != nil {
		t.Fatal(e)
	}
	destination, _ := addresses.New(f.anchor.Network(), 2, append([]byte{99}, make([]byte, 31)...))
	payout, _ := amounts.New(1000)
	maximum, _ := amounts.New(50)
	rate, _ := amounts.NewFeeRate(1, 1)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	w := &withdrawalControllerFixture{f: f, service: service, funding: funding, address: addr, request: WithdrawalAuthorization{OperationID: "withdrawal", WalletAlias: "hot", Destination: destination, Amount: payout, FeeLimits: limits, Authorize: true}}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handler = func(r rpctest.Request) (rpctest.Reply, bool) {
		if r.Method == "gettxout" && r.Named != nil {
			r.Parameters = []any{r.Named["txid"], r.Named["n"], r.Named["include_mempool"]}
		}
		// Capability probes deliberately omit parameters. They prove method
		// presence without performing a financial action.
		switch r.Method {
		case "validateaddress", "gettxout", "getrawtransaction", "decoderawtransaction", "createrawtransaction", "fundrawtransaction", "signrawtransactionwithwallet", "testmempoolaccept", "sendrawtransaction":
			if len(r.Parameters) == 0 {
				return rpctest.Reply{Code: -1}, true
			}
		}
		switch r.Method {
		case "validateaddress":
			validated, e := addresses.Parse(r.Parameters[0].(string), f.anchor.Network())
			if e != nil {
				return rpctest.Reply{Code: -5}, true
			}
			return rpctest.Reply{Result: map[string]any{"isvalid": true, "address": r.Parameters[0], "scriptPubKey": hex.EncodeToString(validated.ScriptPubKey()), "iswitness": true, "witness_version": 2, "witness_program": strings.Repeat("00", 32)}}, true
		case "listunspent":
			rows := []any{}
			for _, output := range funding.Outputs() {
				rows = append(rows, map[string]any{"txid": funding.ID().String(), "vout": output.Index(), "amount": json.Number(output.Amount().String()), "scriptPubKey": hex.EncodeToString(addr.ScriptPubKey()), "confirmations": 24, "spendable": true, "solvable": true, "safe": true, "coinbase": false})
			}
			return rpctest.Reply{Result: rows}, true
		case "gettxout":
			if r.Parameters[0] != funding.ID().String() {
				return rpctest.Reply{Result: nil}, true
			}
			index, e := number(r.Parameters[1])
			if e != nil || index < 0 || index >= int64(len(funding.Outputs())) {
				return rpctest.Reply{Result: nil}, true
			}
			output := funding.Outputs()[index]
			return rpctest.Reply{Result: map[string]any{"bestblock": f.blockHash(178), "confirmations": 24, "coinbase": false, "value": json.Number(output.Amount().String()), "scriptPubKey": map[string]any{"hex": hex.EncodeToString(addr.ScriptPubKey())}}}, true
		case "getrawtransaction":
			if r.Parameters[0] == funding.ID().String() {
				return rpctest.Reply{Result: funding.Hex()}, true
			}
			return rpctest.Reply{Code: -5}, true
		case "decoderawtransaction":
			return rpctest.Reply{Result: fixtureDecoded(decodeFixture(t, r.Parameters[0]))}, true
		case "createrawtransaction":
			inputs := []transactions.Input{}
			for _, value := range r.Parameters[0].([]any) {
				in := value.(map[string]any)
				hash, _ := transactions.ParseTransactionID(in["txid"].(string))
				vout, _ := number(in["vout"])
				sequence, _ := number(in["sequence"])
				input, _ := transactions.NewInput(transactions.Outpoint{Transaction: hash, Index: uint32(vout)}, uint32(sequence), nil, nil)
				inputs = append(inputs, input)
			}
			outputs := []transactions.Recipient{}
			for _, v := range r.Parameters[1].([]any) {
				for text, value := range v.(map[string]any) {
					a, e := addresses.Parse(text, f.anchor.Network())
					if e != nil {
						t.Fatal(e)
					}
					token, e := moneyToken(value)
					if e != nil {
						t.Fatal(e)
					}
					units, e := amounts.FromRPC(token)
					if e != nil {
						t.Fatal(e)
					}
					out, _ := transactions.NewRecipient(a, units)
					outputs = append(outputs, out)
				}
			}
			tx, e := transactions.Unsigned(f.anchor.Network(), inputs, outputs, 0)
			if e != nil {
				t.Fatal(e)
			}
			return rpctest.Reply{Result: tx.Hex()}, true
		case "fundrawtransaction":
			w.funded++
			tx := decodeFixture(t, r.Parameters[0])
			outputs := []transactions.Recipient{}
			total := int64(0)
			for _, o := range tx.Outputs() {
				script, _ := addresses.NewScriptPubKey(o.Script())
				a, e := script.Address(f.anchor.Network())
				if e != nil {
					t.Fatal(e)
				}
				recipient, _ := transactions.NewRecipient(a, o.Amount())
				outputs = append(outputs, recipient)
				total += o.Amount().Units()
			}
			inputTotal := int64(0)
			for _, input := range tx.Inputs() {
				inputTotal += funding.Outputs()[input.Outpoint().Index].Amount().Units()
			}
			change, _ := amounts.New(inputTotal - total - 5)
			recipient, _ := transactions.NewRecipient(f.anchor, change)
			outputs = append(outputs, recipient)
			funded, e := transactions.Unsigned(f.anchor.Network(), tx.Inputs(), outputs, 0)
			if e != nil {
				t.Fatal(e)
			}
			return rpctest.Reply{Result: map[string]any{"hex": funded.Hex(), "fee": json.Number("0.05"), "changepos": len(outputs) - 1}}, true
		case "signrawtransactionwithwallet":
			w.signed++
			tx := decodeFixture(t, r.Parameters[0])
			witness := make([][][]byte, len(tx.Inputs()))
			for i := range witness {
				witness[i] = [][]byte{make([]byte, 3309), make([]byte, 1952)}
			}
			raw, e := transactions.Serialize(tx, witness, transactions.MaxRawBytes)
			if e != nil {
				t.Fatal(e)
			}
			if w.tamperSign {
				raw = []byte{1, 2, 3}
			}
			return rpctest.Reply{Result: map[string]any{"hex": hex.EncodeToString(raw), "complete": true}}, true
		case "testmempoolaccept":
			tx := decodeFixture(t, r.Parameters[0].([]any)[0])
			return rpctest.Reply{Result: []any{map[string]any{"txid": tx.ID().String(), "wtxid": tx.WitnessID().String(), "allowed": true, "fees": map[string]any{"base": json.Number("0.05")}, "fee_size": tx.Metrics().Serialized()}}}, true
		case "sendrawtransaction":
			w.sent++
			w.submitted = decodeFixture(t, r.Parameters[0])
			tx := w.submitted
			f.transactions[tx.ID().String()] = map[string]any{"txid": tx.ID().String(), "hex": tx.Hex(), "confirmations": 0, "amount": json.Number("-10.00"), "fee": json.Number("-0.05"), "walletconflicts": []any{}}
			if w.disconnectSend {
				return rpctest.Reply{Disconnect: true}, true
			}
			return rpctest.Reply{Result: tx.ID().String()}, true
		case "getrawmempool":
			ids := []any{}
			if w.submitted.Valid() {
				ids = append(ids, w.submitted.ID().String())
			}
			return rpctest.Reply{Result: ids}, true
		}
		return rpctest.Reply{}, false
	}
	return w
}
func prepareWithdrawal(t *testing.T, w *withdrawalControllerFixture) OperationClaim {
	t.Helper()
	ctx := context.Background()
	s := w.service
	if _, e := s.Authorize(ctx, w.request); e != nil {
		var typed *sdk.Error
		if errors.As(e, &typed) {
			code, _ := typed.CoreRPCCode()
			t.Log("synthetic authorization RPC code", code)
		}
		t.Fatal("authorize", e)
	}
	claim, e := s.Claim(ctx, w.request.OperationID)
	if e != nil {
		t.Fatal("claim", e)
	}
	if _, e = s.Reserve(ctx, claim); e != nil {
		t.Fatal("reserve", e)
	}
	if _, e = s.Construct(ctx, claim); e != nil {
		t.Fatal("construct", e)
	}
	rate, _ := amounts.NewFeeRate(1, 1)
	if _, e = s.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal("fund", e)
	}
	if _, e = s.Sign(ctx, claim, true); e != nil {
		t.Fatal("sign", e)
	}
	if _, e = s.Validate(ctx, claim); e != nil {
		t.Fatal("validate", e)
	}
	return claim
}
func TestExchangeWithdrawalControllerOriginalEvidenceAndPositiveReconciliation(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	claim := prepareWithdrawal(t, w)
	view, e := w.service.Broadcast(ctx, claim, true)
	if e != nil || view.State != "SUBMITTED" {
		t.Fatal("broadcast", e)
	}
	row, _, e := w.f.store.Withdrawal(ctx, w.service.instance, claim.OperationID())
	if e != nil || row.raw != w.submitted.Hex() || row.submission == "" {
		t.Fatal("originals", e)
	}
	if _, e = w.service.Broadcast(ctx, claim, true); e == nil {
		t.Fatal("broadcast replay")
	}
	view, e = w.service.Reconcile(ctx, claim)
	if e != nil || view.State != "SUBMITTED" {
		t.Fatal("positive mempool", e)
	}
	w.f.mu.Lock()
	w.f.transactions[row.txid]["confirmations"] = 1
	w.f.transactions[row.txid]["blockhash"] = w.f.blockHash(178)
	w.submitted = transactions.Transaction{}
	w.f.mu.Unlock()
	view, e = w.service.Reconcile(ctx, claim)
	if e != nil || view.State != "CONFIRMED" {
		t.Fatal("positive block", e)
	}
	if w.sent != 1 || w.signed != 1 || w.funded != 1 {
		t.Fatal("duplicate financial execution")
	}
	mapping, e := view.OutputMapping()
	if e != nil || len(mapping.([]any)) != 1 {
		t.Fatal("mapping", e)
	}
	if _, e = w.service.Cancel(ctx, claim, true); e == nil {
		t.Fatal("cancelled confirmed")
	}
}
func TestExchangeAmbiguousWithdrawalRotatesWorkerWithoutReplay(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	claim := prepareWithdrawal(t, w)
	w.f.mu.Lock()
	w.disconnectSend = true
	w.f.mu.Unlock()
	if _, e := w.service.Broadcast(ctx, claim, true); e == nil {
		t.Fatal("lost response reported completed")
	}
	row, _, e := w.f.store.Withdrawal(ctx, w.service.instance, claim.OperationID())
	if e != nil || row.state != "RECONCILIATION_REQUIRED" || row.raw == "" || row.submission == "" {
		t.Fatal("lost evidence", e)
	}
	recovery, e := NewRecoveryService(w.service)
	if e != nil {
		t.Fatal(e)
	}
	review, e := recovery.Review(ctx, "", 10)
	if e != nil || len(review.Records) != 1 || review.Records[0].RequiredAction != "RECONCILE_ORIGINAL_SUBMISSION" || !review.FinancialHold || !review.JournalHold || review.FinanciallyReady() {
		t.Fatal("review", e)
	}
	if _, e = recovery.RecoverSubmission(ctx, claim.OperationID(), false); e == nil {
		t.Fatal("implicit recovery")
	}
	next, e := recovery.RecoverSubmission(ctx, claim.OperationID(), true)
	if e != nil {
		t.Fatal("recover original", e)
	}
	if _, e = w.service.Reconcile(ctx, claim); !errors.Is(e, sdk.DUPLICATE_OPERATION) {
		t.Fatal("stale worker", e)
	}
	view, e := recovery.Reconcile(ctx, next)
	if e != nil || view.State != "SUBMITTED" {
		t.Fatal("reconcile original", e)
	}
	if w.sent != 1 || w.signed != 1 || w.funded != 1 {
		t.Fatal("financial replay")
	}
}
func TestExchangeMalformedSignatureKeepsOriginalArtifactAndReservation(t *testing.T) {
	w := withdrawalControllers(t)
	ctx := context.Background()
	s := w.service
	if _, e := s.Authorize(ctx, w.request); e != nil {
		t.Fatal(e)
	}
	claim, e := s.Claim(ctx, w.request.OperationID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Reserve(ctx, claim); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Construct(ctx, claim); e != nil {
		t.Fatal(e)
	}
	rate, _ := amounts.NewFeeRate(1, 1)
	if _, e = s.Fund(ctx, claim, rate, true); e != nil {
		t.Fatal(e)
	}
	w.f.mu.Lock()
	w.tamperSign = true
	w.f.mu.Unlock()
	if _, e = s.Sign(ctx, claim, true); e == nil {
		t.Fatal("malformed signature accepted")
	}
	operation, _ := s.journalID(claim.OperationID(), "sign")
	artifact, e := w.f.journal.ResultEvidence(ctx, operation)
	if e != nil || artifact["hex"] != "010203" {
		t.Fatal("original malformed response lost", e)
	}
	row, _, e := w.f.store.Withdrawal(ctx, s.instance, claim.OperationID())
	if e != nil || row.state != "RECONCILIATION_REQUIRED" || row.ReservedUnits() == 0 {
		t.Fatal("unsafe release", e)
	}
	if _, e = s.Cancel(ctx, claim, true); e == nil {
		t.Fatal("ambiguous sign cancellation")
	}
	if w.sent != 0 || w.signed != 1 {
		t.Fatal("replayed malformed sign")
	}
}
