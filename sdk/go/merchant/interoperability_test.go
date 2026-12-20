// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func TestOwnedMerchantPublicInterchange(t *testing.T) {
	root := os.Getenv("SDK10_MERCHANT_INTEROP_DIRECTORY")
	if root == "" {
		t.Skip("owned public interchange explicitly opt-in")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("absolute owned directory required")
	}
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	pointer := func(value amounts.Amount) *amounts.Amount { return &value }
	address := testAddress(t, profile, 42)
	group, e := addresses.New(profile, 3, address.ScriptPubKey()[2:])
	if e != nil {
		t.Fatal(e)
	}
	rows := []any{}
	for _, v := range []struct {
		amount         *amounts.Amount
		address        addresses.Address
		label, message string
		required       []string
	}{
		{nil, address, "", "", nil}, {pointer(testAmount(t, 0)), address, "", "", nil}, {pointer(testAmount(t, 9007199254740993)), address, "MCA + €", "注文 😀", []string{"message", "amount"}}, {pointer(testAmount(t, amounts.MaxMoney)), group, "MercaWeave shared custody", "eligible groups only", nil}, {pointer(testAmount(t, 100)), group, strings.Repeat("a", 200), "", nil},
	} {
		uri, e := NewPaymentURI(v.address, v.amount, v.label, v.message, v.required)
		if e != nil {
			t.Fatal(e)
		}
		var units any
		if amount, present := uri.Amount(); present {
			units = strconv.FormatInt(amount.Units(), 10)
		}
		_, qrError := uri.QRPayload()
		required := uri.Required()
		if required == nil {
			required = []string{}
		}
		rows = append(rows, map[string]any{"text": uri.Text(), "destination": v.address.String(), "amount_base_units": units, "label": uri.Label(), "message": uri.Message(), "required": required, "qr_valid": qrError == nil})
	}
	prefix := "mercatura:" + address.String()
	invalid := []string{prefix + "?amount=-1.00", prefix + "?amount=1e3", prefix + "?amount=0.001", prefix + "?amount=1&req-amount=2", prefix + "?req-unknown=x", prefix + "?label=%GG", prefix + "?label=%00", prefix + "?label=%FF", prefix + "#x", "mercatura://" + address.String(), prefix + "?amount", prefix + "?message=" + strings.Repeat("a", 2049)}
	for _, text := range invalid {
		if _, e = ParsePaymentURI(text, profile); e == nil {
			t.Fatal("invalid Go URI fixture")
		}
	}
	binding, e := NewWalletBinding("public-watch", profile, WatchOnlyWallet, "qualified-public-owner", []string{"issue", "monitor"})
	if e != nil {
		t.Fatal(e)
	}
	bindingRecord, e := binding.Record()
	if e != nil {
		t.Fatal(e)
	}
	policy, _ := (InvoicePolicy{}).normalized()
	confirmation, _ := policy.SettlementPolicy()
	confirmationRecord, e := confirmation.Record()
	if e != nil {
		t.Fatal(e)
	}
	handling := []any{}
	for _, p := range []HandlingPolicy{{}, {LatePayments: "ACCEPT", ExcessPayments: "ACCEPT"}} {
		r, e := p.Record()
		if e != nil {
			t.Fatal(e)
		}
		handling = append(handling, r)
	}
	processors := []any{}
	for _, p := range []ProcessorPolicy{{Mode: SingleMerchant}, {Mode: NoncustodialProcessor}, {Mode: WatchOnlyGateway}, {Mode: AuthorizedCustodialProcessor, SpendingPolicyID: "owner-policy", CustodyAuthorizationID: "owner-custody"}} {
		r, e := p.Record()
		if e != nil {
			t.Fatal(e)
		}
		processors = append(processors, map[string]any{"record": r, "financial_role": p.FinancialRoleAvailable()})
	}
	hash := strings.Repeat("1", 64)
	pointHash, _ := id.ParseTransactionID(strings.Repeat("2", 64))
	height, count := int64(123), int64(6)
	yes, no := true, false
	zero := int64(0)
	observations := []any{}
	for _, o := range []ReceiptObservation{{Outpoint: id.Outpoint{Transaction: pointHash, Index: 3}, Amount: testAmount(t, 9007199254740993), Script: address.ScriptPubKey(), Coinbase: false, Status: "CONFIRMED", Height: &height, BlockHash: hash, Confirmations: &count, ActiveChain: &yes, Tip: hash, IssuanceOperation: "original-issuance"}, {Outpoint: id.Outpoint{Transaction: pointHash, Index: 4}, Amount: testAmount(t, 100), Script: group.ScriptPubKey(), Coinbase: false, Status: "UNCONFIRMED", Confirmations: &zero, ActiveChain: &no, Tip: hash}, {Outpoint: id.Outpoint{Transaction: pointHash, Index: 5}, Amount: testAmount(t, 100), Script: address.ScriptPubKey(), Status: "UNKNOWN", Tip: hash}} {
		observed, e := o.Observation()
		if e != nil {
			t.Fatal(e)
		}
		var block, issuance any
		if o.BlockHash != "" {
			block = o.BlockHash
		}
		if o.IssuanceOperation != "" {
			issuance = o.IssuanceOperation
		}
		observations = append(observations, map[string]any{"outpoint": map[string]any{"txid": o.Outpoint.Transaction.String(), "vout": int64(o.Outpoint.Index)}, "amount_base_units": strconv.FormatInt(o.Amount.Units(), 10), "script": hex.EncodeToString(o.Script), "coinbase": o.Coinbase, "status": o.Status, "height": o.Height, "block_hash": block, "confirmations": o.Confirmations, "active_chain": o.ActiveChain, "tip": o.Tip, "issuance_operation": issuance, "observation": observed})
	}
	snapshots := []any{}
	for _, v := range []ReceiptSourceSnapshot{{Ready: true, Height: 128, Tip: hash, Revision: 9007199254740993, HighWater: 9007199254740994}, {Height: 0, Revision: 0, HighWater: 0}} {
		stamp, e := v.Stamp()
		if e != nil {
			t.Fatal(e)
		}
		var tip any
		if v.Tip != "" {
			tip = v.Tip
		}
		snapshots = append(snapshots, map[string]any{"ready": v.Ready, "height": v.Height, "tip": tip, "revision": v.Revision, "high_water": v.HighWater, "stamp": stamp})
	}
	enormous := "11999999999999999988"
	current := "600"
	settled := "500"
	refunded := "60"
	late := "50"
	zeroText := "0"
	totals := []any{}
	for _, v := range []PaymentTotals{{Requested: testAmount(t, 500), KnownObserved: enormous, SDKAccounted: enormous, KnownConfirmed: "500", CurrentConfirmed: &current, Settled: &settled, Refunded: &refunded, SourceCurrent: true, RecordedTip: hash}, {Requested: testAmount(t, 500), KnownObserved: enormous, SDKAccounted: enormous, KnownConfirmed: "500", UnknownReceipts: 1}} {
		r, e := v.Record()
		if e != nil {
			t.Fatal(e)
		}
		totals = append(totals, r)
	}
	funding := []any{}
	for _, v := range []InvoiceFunding{{Requested: testAmount(t, 500), EverObserved: enormous, KnownActive: "600", EverLate: "50", CurrentActive: &current, CurrentLate: &late, CurrentSettled: &settled, Funding: "EXCESS", Timing: "LATE_DISCOVERY", Expired: true, SourceCurrent: true, ReviewReasons: []string{"LATE_PAYMENT_REVIEW", "EXCESS_PAYMENT_REVIEW"}}, {Requested: testAmount(t, 500), EverObserved: enormous, KnownActive: "600", EverLate: "50", Funding: "UNKNOWN", Timing: "TIMELY", ReviewReasons: []string{"SOURCE_NOT_CURRENT"}}} {
		r, e := v.Record()
		if e != nil {
			t.Fatal(e)
		}
		funding = append(funding, r)
	}
	settlements := []any{}
	for _, v := range []Settlement{{KnownEligible: "500", CurrentEligible: &settled, RequiredConfirmations: 6, Current: true, RecordedTip: hash}, {KnownEligible: enormous, CurrentEligible: nil, RequiredConfirmations: 6}, {KnownEligible: "0", CurrentEligible: &zeroText, RequiredConfirmations: 6, Current: true, RecordedTip: hash}} {
		r, e := v.Record()
		if e != nil {
			t.Fatal(e)
		}
		settlements = append(settlements, r)
	}
	s, service, _, _ := invoiceFixture(t, exchange.StoragePolicy{})
	invoice := createEventInvoice(t, service, "public-original")
	invoiceRecord, e := invoice.CanonicalRecord()
	if e != nil {
		t.Fatal(e)
	}
	request, e := invoice.PaymentRequest("", "")
	if e != nil {
		t.Fatal(e)
	}
	stream, _, _ := eventFixture(t, s, events.StoragePolicy{})
	if e = stream.Subscribe(context.Background(), "public-format"); e != nil {
		t.Fatal(e)
	}
	if _, e = stream.Publish(context.Background(), 128); e != nil {
		t.Fatal(e)
	}
	notifications, e := stream.Read(context.Background(), "public-format", 1)
	if e != nil || len(notifications) != 1 {
		t.Fatal(e)
	}
	project, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	app := filepath.Join(project, ".qualification", "sdk10", "merchant", "live", "application")
	originals := []any{}
	for _, key := range []string{"partial-refund", "full-refund", "payout-batch", "group-consolidation", "merchant-cold-in", "merchant-cold-out"} {
		record := merchantLiveRead(t, filepath.Join(app, key+"-original.json"))
		raw, e := hex.DecodeString(record["raw"].(string))
		if e != nil {
			t.Fatal(e)
		}
		tx, e := transactions.Decode(raw, transactions.Limits{})
		if e != nil {
			t.Fatal(e)
		}
		originals = append(originals, map[string]any{"name": key, "raw": tx.Hex(), "txid": tx.ID().String(), "wtxid": tx.WitnessID().String(), "serialized_bytes": tx.Metrics().Serialized(), "weight": tx.Metrics().Weight()})
	}
	manifest := merchantLiveManifest(t, filepath.Join(app, "cold-public", "manifest.json"), profile)
	manifestRecord, e := manifest.Record()
	if e != nil {
		t.Fatal(e)
	}
	signed := merchantLiveRead(t, filepath.Join(app, "cold-public", "signed-psbt.json"))
	envelope, e := exchange.NewTreasuryEnvelope(signed)
	if e != nil {
		t.Fatal(e)
	}
	signedText := string(envelope.JSON())
	custody, e := CustodyIdentity("sdk10-owned-merchant", "merchant-a", "owned-cold")
	if e != nil {
		t.Fatal(e)
	}
	merchantLiveWrite(t, filepath.Join(root, "GO_PUBLIC.json"), map[string]any{"status": "PASS", "uris": rows, "invalid_uris": invalid, "binding": bindingRecord, "binding_source_key": binding.SourceKey(), "invoice_policy": map[string]any{"lifetime_seconds": policy.LifetimeSeconds, "required_confirmations": policy.RequiredConfirmations, "settlement_policy": confirmationRecord}, "handling_policies": handling, "processor_policies": processors, "receipt_observations": observations, "snapshots": snapshots, "totals": totals, "funding": funding, "settlements": settlements, "custody_identity": custody, "invoice": invoiceRecord, "invoice_payment_request": request.Text(), "event_body": string(notifications[0].ExactBody()), "transactions": originals, "manifest": manifestRecord, "manifest_digest": manifest.Digest(), "treasury_signed": signedText})
}

func TestMerchantReferencePublicReverseInterchange(t *testing.T) {
	root := os.Getenv("SDK10_MERCHANT_INTEROP_DIRECTORY")
	if root == "" {
		t.Skip("owned public reverse interchange explicitly opt-in")
	}
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	for _, name := range []string{"PYTHON_PUBLIC.json", "TYPESCRIPT_PUBLIC.json"} {
		t.Run(name, func(t *testing.T) {
			record := merchantLiveRead(t, filepath.Join(root, name))
			if record["status"] != "PASS" {
				t.Fatal("reference not qualified")
			}
			uri, e := ParsePaymentURI(record["reverse_uri"].(string), profile)
			if e != nil || uri.Text() != record["reverse_uri"] || uri.Label() != "MercaWeave + €" || uri.Message() != "注文 😀" {
				t.Fatal("reference URI", e)
			}
			amount, present := uri.Amount()
			if !present || amount.Units() != 37 {
				t.Fatal("reference exact amount")
			}
			r := record["reverse_binding"].(map[string]any)
			caps := []string{}
			for _, v := range r["capabilities"].([]any) {
				caps = append(caps, v.(string))
			}
			binding, e := NewWalletBinding(r["wallet_id"].(string), profile, WalletMode(r["mode"].(string)), r["source_identity"].(string), caps)
			if e != nil || binding.SourceKey() != record["reverse_binding_source_key"] {
				t.Fatal("reference source identity", e)
			}
			b, e := binding.Record()
			if e != nil || !same(b, r) {
				t.Fatal("reference binding", e)
			}
			values := record["reverse_totals"].(map[string]any)
			one := int64(1)
			totals := PaymentTotals{Requested: testAmount(t, 37), KnownObserved: "9007199254740993001", SDKAccounted: "9007199254740993001", KnownConfirmed: "0", UnknownReceipts: one}
			want, e := totals.Record()
			if e != nil || !same(want, values) {
				t.Fatal("reference aggregate or unknown became zero", e)
			}
			body, e := object(record["event_body"].(string))
			if e != nil || body["source_type"] != "LOCAL_OPERATION" {
				t.Fatal("reference exact original merchant body", e)
			}
		})
	}
}
