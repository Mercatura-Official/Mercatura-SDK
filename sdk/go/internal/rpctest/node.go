// SPDX-License-Identifier: MIT
// Package rpctest supplies owned in-memory physical HTTP connections for SDK
// qualification. It never dials a node or exposes a financial service.
package rpctest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"
)

type Request struct {
	Method     string
	Parameters []any
	Path       string
	Named      map[string]any
}
type Reply struct {
	Result     any
	Code       int
	Disconnect bool
}
type Node struct {
	Network     network.Parameters
	Handle      func(Request) Reply
	mu          sync.Mutex
	connections []net.Conn
	wg          sync.WaitGroup
	Done        chan struct{}
	once        sync.Once
}

func New(t *testing.T, handle func(Request) Reply) (*Node, *rpc.Client) {
	t.Helper()
	p, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	n := &Node{Network: p, Handle: handle, Done: make(chan struct{})}
	endpoint, e := rpc.NewEndpoint(p, rpc.EndpointOptions{PrivateTunnel: true})
	if e != nil {
		t.Fatal(e)
	}
	credentials, _ := rpc.NewCredentials("owned-synthetic", "owned-synthetic")
	provider, _ := rpc.StaticCredentials(credentials)
	client, e := rpc.New(endpoint, provider, rpc.Config{Dialer: n, DisableRetries: true, Timeout: 3 * time.Second, InactivityTimeout: 2 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { client.Close(); n.Close() })
	return n, client
}
func (n *Node) Close() {
	n.once.Do(func() {
		close(n.Done)
		n.mu.Lock()
		for _, c := range n.connections {
			c.Close()
		}
		n.mu.Unlock()
		n.wg.Wait()
	})
}
func (n *Node) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	client, server := net.Pipe()
	n.mu.Lock()
	select {
	case <-n.Done:
		n.mu.Unlock()
		client.Close()
		server.Close()
		return nil, net.ErrClosed
	default:
	}
	n.connections = append(n.connections, client, server)
	n.wg.Add(1)
	n.mu.Unlock()
	go n.serve(server)
	return client, nil
}
func (n *Node) serve(conn net.Conn) {
	defer n.wg.Done()
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for step := 0; ; step++ {
		request, e := http.ReadRequest(reader)
		if e != nil {
			return
		}
		raw, e := io.ReadAll(io.LimitReader(request.Body, 17<<20))
		request.Body.Close()
		if e != nil {
			return
		}
		var message map[string]any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if decoder.Decode(&message) != nil {
			return
		}
		method, _ := message["method"].(string)
		parameters, _ := message["params"].([]any)
		reply := Reply{}
		if step < 3 {
			if method != []string{"getblockchaininfo", "getblockhash", "getnetworkinfo"}[step] || request.URL.Path != "/" {
				return
			}
			switch method {
			case "getblockchaininfo":
				reply.Result = map[string]any{"chain": n.Network.RPCChain(), "blocks": 178, "headers": 178, "initialblockdownload": false}
			case "getblockhash":
				reply.Result = n.Network.GenesisHash()
			case "getnetworkinfo":
				reply.Result = map[string]any{"version": 10004}
			}
		} else if n.Handle != nil {
			reply = n.Handle(Request{Method: method, Parameters: parameters, Path: request.URL.EscapedPath(), Named: func() map[string]any { v, _ := message["params"].(map[string]any); return v }()})
		}
		if reply.Disconnect {
			return
		}
		envelope := map[string]any{"jsonrpc": "2.0", "id": message["id"], "result": reply.Result}
		if reply.Code != 0 {
			envelope["error"] = map[string]any{"code": reply.Code, "message": "owned fixture failure"}
			delete(envelope, "result")
		}
		body, e := json.Marshal(envelope)
		if e != nil {
			return
		}
		response := http.Response{StatusCode: 200, ProtoMajor: 1, ProtoMinor: 1, Header: http.Header{"Content-Type": []string{"application/json"}, "Content-Length": []string{strconv.Itoa(len(body))}}, ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body))}
		if response.Write(conn) != nil {
			return
		}
	}
}
