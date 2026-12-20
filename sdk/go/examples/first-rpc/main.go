// SPDX-License-Identifier: MIT
// Read-only regtest example. Connection requires explicit -read and owned cookie.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"os"
	"time"
)

func run() error {
	read := flag.Bool("read", false, "explicitly connect to the owned loopback regtest node")
	cookiePath := flag.String("cookie", "", "absolute owned private regtest cookie")
	port := flag.Uint("port", 27773, "owned regtest RPC port")
	mw := flag.Int64("mercaweave-height", -1, "explicit activation override; -1 retains network default")
	flag.Parse()
	if *port == 0 || *port > 65535 {
		return fmt.Errorf("invalid port")
	}
	options := network.Options{}
	if *mw >= 0 {
		options.MercaWeave = &network.Activation{Scheduled: true, Height: *mw}
	}
	profile, e := network.New(network.Regtest, options)
	if e != nil {
		return e
	}
	endpoint, e := rpc.NewEndpoint(profile, rpc.EndpointOptions{Host: "127.0.0.1", Port: uint16(*port)})
	if e != nil {
		return e
	}
	if !*read {
		fmt.Println("Regtest configuration valid; no connection requested. MercaWeave activation must match the node; shared authorization requires group custody and recovery. Standard PQ remains available.")
		return nil
	}
	cookie, e := rpc.NewCookieCredentials(*cookiePath)
	if e != nil {
		return e
	}
	client, e := rpc.New(endpoint, cookie, rpc.Config{DisableRetries: true})
	if e != nil {
		return e
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	value, e := client.Call(ctx, "getblockcount", nil)
	if e != nil {
		return e
	}
	height, ok := value.(json.Number)
	if !ok {
		return fmt.Errorf("non-exact block height")
	}
	fmt.Println("Verified owned regtest height:", height.String())
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
