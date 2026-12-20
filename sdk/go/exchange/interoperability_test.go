// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/events"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"os"
	"path/filepath"
	"testing"
)

func TestExchangePortableThreeLanguageExport(t *testing.T) {
	root := os.Getenv("SDK10_EXCHANGE_INTEROP_ROOT")
	if root == "" {
		t.Skip("owned exchange interchange not configured")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("owned interchange directory required")
	}
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	value := func(n int64) amounts.Amount {
		v, e := amounts.New(n)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	policy := ConfirmationPolicy{}
	record, e := policy.Record()
	if e != nil {
		t.Fatal(e)
	}
	vectors := []any{}
	for _, method := range []string{"equal", "proportional"} {
		for _, fee := range []int64{0, 17, 100000000000000000} {
			members := []FeeMember{{"a", value(9007199254740993)}, {"b", value(9007199254740992)}, {"c", value(211)}}
			shares, e := AllocateNetworkFee(value(fee), members, method)
			if e != nil {
				t.Fatal(e)
			}
			weights := []any{}
			for _, m := range members {
				weights = append(weights, map[string]any{"operation_id": m.OperationID, "units": m.Amount.Units()})
			}
			out := map[string]any{}
			for id, amount := range shares {
				out[id] = amount.Units()
			}
			vectors = append(vectors, map[string]any{"method": method, "fee": fee, "members": weights, "shares": out})
		}
	}
	evaluations := []any{}
	for _, n := range []int64{-1, 0, 23, 24, 100, 101} {
		for _, coin := range []bool{false, true} {
			active := n > 0
			status := "UNCONFIRMED"
			if n < 0 {
				status = "CONFLICTED"
			} else if n > 0 {
				status = "CONFIRMED"
			}
			result, e := policy.Evaluate(value(1000), DepositObservation{Status: status, Confirmations: &n, ActiveChain: &active}, coin, true)
			if e != nil {
				t.Fatal(e)
			}
			r, e := result.record()
			if e != nil {
				t.Fatal(e)
			}
			evaluations = append(evaluations, map[string]any{"confirmations": n, "coinbase": coin, "observation": map[string]any{"status": status, "confirmations": n, "active_chain": active}, "evaluation": r})
		}
	}
	manifest, e := manifestFrom(treasuryLiveRead(t, filepath.Join(root, "manifest.json")), profile)
	if e != nil {
		t.Fatal(e)
	}
	original := treasuryLiveRead(t, filepath.Join(root, "imported-original.json"))
	bytes, e := hex.DecodeString(original["raw"].(string))
	if e != nil {
		t.Fatal(e)
	}
	parsed, e := transactions.Decode(bytes, transactions.Limits{})
	if e != nil || parsed.ID().String() != original["txid"] {
		t.Fatal("original native transaction", e)
	}
	envelopeBytes, e := os.ReadFile(filepath.Join(root, "signed-psbt.json"))
	if e != nil {
		t.Fatal(e)
	}
	envelope, e := ParseTreasuryEnvelope(envelopeBytes)
	if e != nil {
		t.Fatal(e)
	}
	artifact, e := envelope.Record()
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.Parse(artifact["psbt"].(string))
	if e != nil {
		t.Fatal(e)
	}
	if container.Unsigned().ID() != parsed.ID() {
		t.Fatal("portable unsigned transaction differs")
	}
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{PrivateTunnel: true})
	if e != nil {
		t.Fatal(e)
	}
	identity, e := events.StreamIdentity(endpoint, "sdk10-public-source", "exchange")
	if e != nil {
		t.Fatal(e)
	}
	eventStore, e := events.OpenStore(ctx, filepath.Join(root, "events.sqlite"), identity, events.StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer eventStore.Close()
	if e = eventStore.Subscribe(ctx, "reference-consumer"); e != nil {
		t.Fatal(e)
	}
	snapshot, e := eventStore.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = eventStore.Commit(ctx, snapshot, []events.PendingEvent{{Type: "BLOCK_CONNECTED", Payload: map[string]any{"exact_units": json.Number("9007199254740993"), "note": "MercaWeave café 🌐 <>&\n", "height": 214}}}); e != nil {
		t.Fatal(e)
	}
	rows, e := eventStore.Read(ctx, "reference-consumer", 1)
	if e != nil || len(rows) != 1 {
		t.Fatal(e)
	}
	treasuryLiveWrite(t, filepath.Join(root, "GO_PUBLIC.json"), map[string]any{"schema_version": 1, "policy": record, "fee_vectors": vectors, "evaluations": evaluations, "manifest_digest": manifest.Digest(), "original_txid": parsed.ID().String(), "original_wtxid": parsed.WitnessID().String(), "original_serialized_bytes": parsed.Metrics().Serialized(), "original_weight": parsed.Metrics().Weight(), "unsigned_psbt_txid": container.Unsigned().ID().String(), "treasury_envelope_canonical": string(envelope.JSON()), "event_body": string(rows[0].ExactBody())})
}

func TestExchangePortableReferenceResultsImported(t *testing.T) {
	root := os.Getenv("SDK10_EXCHANGE_INTEROP_ROOT")
	if root == "" {
		t.Skip("owned reference output not configured")
	}
	original := treasuryLiveRead(t, filepath.Join(root, "GO_PUBLIC.json"))
	for _, producer := range []string{"PYTHON", "TYPESCRIPT"} {
		t.Run(producer, func(t *testing.T) {
			peer := treasuryLiveRead(t, filepath.Join(root, producer+"_PUBLIC.json"))
			if peer["status"] != "PASS" || peer["manifest_digest"] != original["manifest_digest"] || peer["original_txid"] != original["original_txid"] {
				t.Fatal("reference original identity differs")
			}
			record, e := (ConfirmationPolicy{}).Record()
			if e != nil {
				t.Fatal(e)
			}
			if !sameCanonical(record, peer["policy"]) {
				t.Fatal("reference policy differs")
			}
			vector := peer["reverse_fee"].(map[string]any)
			fee, e := number(vector["fee"])
			if e != nil {
				t.Fatal(e)
			}
			total, _ := amounts.New(fee)
			members := []FeeMember{}
			for _, item := range vector["members"].([]any) {
				m := item.(map[string]any)
				units, e := number(m["units"])
				if e != nil {
					t.Fatal(e)
				}
				amount, _ := amounts.New(units)
				members = append(members, FeeMember{m["operation_id"].(string), amount})
			}
			shares, e := AllocateNetworkFee(total, members, "proportional")
			if e != nil {
				t.Fatal(e)
			}
			for key, amount := range shares {
				expected, e := number(vector["shares"].(map[string]any)[key])
				if e != nil || amount.Units() != expected {
					t.Fatal("reverse fee differs", e)
				}
			}
			envelope, e := ParseTreasuryEnvelope([]byte(peer["reverse_envelope"].(string)))
			if e != nil || string(envelope.JSON()) != peer["reverse_envelope"] {
				t.Fatal("reverse exact canonical envelope differs", e)
			}
			value, e := envelope.Record()
			if e != nil || value["exact_units"] != json.Number("9007199254740993") || value["financial_authorization"] != false {
				t.Fatal("reverse integer or authority differs", e)
			}
			if peer["event_body"] != original["event_body"] {
				t.Fatal("original event body was reencoded differently")
			}
		})
	}
}
