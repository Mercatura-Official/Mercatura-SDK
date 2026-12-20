// SPDX-License-Identifier: MIT
// Package mining exposes qualified mining observations. Generation, template and
// submission catalogue entries remain explicitly unqualified by pinned Core's
// accepted SDK catalogue; they cannot pass through arbitrary mutation execution.
package mining

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// Client borrows a root RPC scope and starts no workers. Zero is invalid.
type Client struct{ chain *blockchain.Client }

// New performs no network operation or mining and retains no wallet authority.
func New(client *rpc.Client) (*Client, error) {
	chain, e := blockchain.New(client)
	if e != nil {
		return nil, e
	}
	return &Client{chain}, nil
}
func (c *Client) Info(ctx context.Context) (map[string]any, error) {
	if c == nil {
		return (*blockchain.Client)(nil).Mining(ctx)
	}
	return c.chain.Mining(ctx)
}
func (c *Client) Capacity(height int64) (int64, error) {
	if c == nil {
		return (*blockchain.Client)(nil).Capacity(height)
	}
	return c.chain.Capacity(height)
}
func (c *Client) Emission(ctx context.Context) (blockchain.EmissionInfo, error) {
	if c == nil {
		return (*blockchain.Client)(nil).Emission(ctx)
	}
	return c.chain.Emission(ctx)
}
