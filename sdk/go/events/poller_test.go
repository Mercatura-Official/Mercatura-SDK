// SPDX-License-Identifier: MIT
package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpctest"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func pollStore(t *testing.T, client *rpc.Client) *Store {
	t.Helper()
	if !sqlite.Available() {
		t.Skip("owned event SQLite requires cgo")
	}
	identity, e := StreamIdentity(client.Endpoint(), "owned-source", "owned-stream")
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	store, e := OpenStore(context.Background(), filepath.Join(dir, "events.sqlite"), identity, StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { store.Close() })
	if e = store.Subscribe(context.Background(), "consumer"); e != nil {
		t.Fatal(e)
	}
	return store
}
func TestChainPollerBoundedCatchupAndReorganizationIdentity(t *testing.T) {
	var mu sync.Mutex
	fork := false
	var genesis string
	hash := func(height int64) string {
		if height == 0 {
			return genesis
		}
		offset := int64(0)
		if fork && height >= 2 {
			offset = 100
		}
		return fmt.Sprintf("%064x", height+offset)
	}
	node, client := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		mu.Lock()
		defer mu.Unlock()
		switch request.Method {
		case "getblockchaininfo":
			return rpctest.Reply{Result: map[string]any{"blocks": 3, "bestblockhash": hash(3)}}
		case "getblockhash":
			height, _ := request.Parameters[0].(json.Number).Int64()
			return rpctest.Reply{Result: hash(height)}
		case "getbestblockhash":
			return rpctest.Reply{Result: hash(3)}
		case "getblockheader":
			for height := int64(1); height <= 3; height++ {
				if hash(height) == request.Parameters[0] {
					return rpctest.Reply{Result: map[string]any{"hash": hash(height), "height": height, "confirmations": 4 - height, "previousblockhash": hash(height - 1)}}
				}
			}
			return rpctest.Reply{Code: -5}
		default:
			return rpctest.Reply{Code: -32601}
		}
	})
	genesis = node.Network.GenesisHash()
	store := pollStore(t, client)
	poller, e := NewPoller(client, store, PollerOptions{SourceID: "owned-source", StreamID: "owned-stream", MaximumBlocksPerPoll: 2})
	if e != nil {
		t.Fatal(e)
	}
	defer poller.Close()
	ctx := context.Background()
	checkpoint, e := poller.Poll(ctx)
	if e != nil || checkpoint.Ready() {
		t.Fatal("bounded catch-up marked ready early", e)
	}
	checkpoint, e = poller.Poll(ctx)
	if e != nil || !checkpoint.Ready() {
		t.Fatal("chain catch-up failed", e)
	}
	before, e := store.Read(ctx, "consumer", 100)
	if e != nil {
		t.Fatal(e)
	}
	for _, event := range before {
		if e = store.Acknowledge(ctx, "consumer", event.Sequence); e != nil {
			t.Fatal(e)
		}
	}
	mu.Lock()
	fork = true
	mu.Unlock()
	checkpoint, e = poller.Poll(ctx)
	if e != nil || !checkpoint.Ready() {
		t.Fatal("owned reorganization", e)
	}
	rows, e := store.Read(ctx, "consumer", 100)
	if e != nil {
		t.Fatal(e)
	}
	kinds := []string{}
	for _, event := range rows {
		kinds = append(kinds, event.Type)
	}
	expected := []string{"BLOCK_DISCONNECTED", "BLOCK_DISCONNECTED", "BLOCK_CONNECTED", "BLOCK_CONNECTED", "CHAIN_REORGANIZED", "CHAIN_TIP_CHANGED"}
	if !slices.Equal(kinds, expected) {
		t.Fatal(kinds)
	}
	value, e := rows[4].Payload()
	if e != nil || value["common_ancestor"].(json.Number).String() != "1" {
		t.Fatal(e)
	}
	again, e := store.Read(ctx, "consumer", 100)
	if e != nil || again[0].ID != rows[0].ID || !again[0].Replay {
		t.Fatal("reorganization retry identity changed", e)
	}
}
func TestPollerWalletThresholdLossAndUnknownAreNotExecutionFailure(t *testing.T) {
	var mu sync.Mutex
	count := int64(0)
	unknown := false
	var genesis string
	tip := strings.Repeat("a", 64)
	txid := strings.Repeat("b", 64)
	node, root := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		mu.Lock()
		defer mu.Unlock()
		switch request.Method {
		case "getblockchaininfo":
			return rpctest.Reply{Result: map[string]any{"blocks": 1, "bestblockhash": tip}}
		case "getblockhash":
			height, _ := request.Parameters[0].(json.Number).Int64()
			if height == 0 {
				return rpctest.Reply{Result: genesis}
			}
			return rpctest.Reply{Result: tip}
		case "getblockheader":
			return rpctest.Reply{Result: map[string]any{"hash": tip, "height": 1, "confirmations": 1, "previousblockhash": genesis}}
		case "getbestblockhash":
			return rpctest.Reply{Result: tip}
		case "getwalletinfo":
			return rpctest.Reply{Result: map[string]any{"lastprocessedblock": map[string]any{"hash": tip, "height": 1}}}
		case "listsinceblock":
			return rpctest.Reply{Result: map[string]any{"transactions": []any{map[string]any{"txid": txid}}, "removed": []any{}, "lastblock": tip}}
		case "gettransaction":
			if unknown {
				return rpctest.Reply{Code: -5}
			}
			value := map[string]any{"txid": txid, "confirmations": count}
			if count > 0 {
				value["blockhash"] = tip
			}
			return rpctest.Reply{Result: value}
		default:
			return rpctest.Reply{Code: -32601}
		}
	})
	genesis = node.Network.GenesisHash()
	client, e := root.ForWallet("owned-wallet")
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	store := pollStore(t, client)
	poller, e := NewPoller(client, store, PollerOptions{SourceID: "owned-source", StreamID: "owned-stream"})
	if e != nil {
		t.Fatal(e)
	}
	defer poller.Close()
	ctx := context.Background()
	for _, observation := range []struct {
		count   int64
		unknown bool
	}{{0, false}, {6, false}, {0, true}} {
		mu.Lock()
		count, unknown = observation.count, observation.unknown
		mu.Unlock()
		if _, e = poller.Poll(ctx); e != nil {
			t.Fatal(e)
		}
	}
	rows, e := store.Read(ctx, "consumer", 100)
	if e != nil {
		t.Fatal(e)
	}
	kinds := []string{}
	for _, event := range rows {
		kinds = append(kinds, event.Type)
	}
	for _, kind := range []string{"TRANSACTION_DETECTED", "CONFIRMATION_THRESHOLD_REACHED", "TRANSACTION_STATUS_UNKNOWN", "TRANSACTION_REORGANIZED", "CONFIRMATION_THRESHOLD_LOST"} {
		if !slices.Contains(kinds, kind) {
			t.Fatal("missing lifecycle event", kind, kinds)
		}
	}
	snapshot, e := store.Snapshot(ctx)
	if e != nil {
		t.Fatal(e)
	}
	current := snapshot.State["transactions"].(map[string]any)[txid].(map[string]any)
	if current["confirmations"] != nil {
		t.Fatal("unknown interpreted as failure")
	}
}
func TestPollerCloseCancelsReadAndConcurrentPollIsBounded(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	once := sync.Once{}
	_, client := rpctest.New(t, func(request rpctest.Request) rpctest.Reply {
		if request.Method == "getblockchaininfo" {
			once.Do(func() { close(entered) })
			<-release
			return rpctest.Reply{Result: map[string]any{"blocks": 0, "bestblockhash": strings.Repeat("1", 64)}}
		}
		return rpctest.Reply{Code: -32601}
	})
	store := pollStore(t, client)
	poller, e := NewPoller(client, store, PollerOptions{SourceID: "owned-source", StreamID: "owned-stream"})
	if e != nil {
		t.Fatal(e)
	}
	defer close(release)
	result := make(chan error, 1)
	go func() { _, e := poller.Poll(context.Background()); result <- e }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("owned read not dispatched")
	}
	if _, e = poller.Poll(context.Background()); !errors.Is(e, sdk.RESOURCE_LIMIT_EXCEEDED) {
		t.Fatal("unbounded concurrent polling", e)
	}
	closed := make(chan error, 1)
	go func() { closed <- poller.Close() }()
	select {
	case e = <-closed:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close failed to cancel/drain owned read")
	}
	select {
	case e = <-result:
		if e == nil {
			t.Fatal("interrupted read claimed success")
		}
	case <-time.After(time.Second):
		t.Fatal("poll worker leaked")
	}
	if _, e = poller.Poll(context.Background()); !errors.Is(e, sdk.CLIENT_CLOSED) {
		t.Fatal("closed poller restarted", e)
	}
}
