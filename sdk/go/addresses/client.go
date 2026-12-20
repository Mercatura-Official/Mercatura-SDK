// SPDX-License-Identifier: MIT
package addresses

import (
	"context"
	"encoding/hex"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// Observation separates address syntax, Core recognition and unknown ownership.
type Observation struct {
	Address                Address
	SyntaxValid, CoreValid bool
	Owned, Spendable       *bool
}

// Client borrows RPC and retains no private wallet handle. Zero is invalid.
type Client struct{ rpc *rpc.Client }

func NewClient(client *rpc.Client) (*Client, error) {
	if client == nil || client.State() == rpc.Closed {
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	return &Client{client}, nil
}
func (c *Client) Validate(ctx context.Context, address Address) (Observation, error) {
	if c == nil || c.rpc == nil {
		return Observation{}, failure.New(sdk.INVALID_CONFIGURATION)
	}
	if !address.Valid() || !address.Network().Equal(c.rpc.Endpoint().Network()) {
		return Observation{}, failure.New(sdk.NETWORK_MISMATCH)
	}
	value, e := c.rpc.Call(ctx, "validateaddress", []any{address.String()})
	if e != nil {
		return Observation{}, e
	}
	valid, e := rpc.BooleanField(value, "isvalid")
	if e != nil {
		return Observation{}, e
	}
	if valid {
		script, e := rpc.StringField(value, "scriptPubKey")
		if e != nil {
			return Observation{}, e
		}
		if script != hex.EncodeToString(address.ScriptPubKey()) {
			return Observation{}, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
	}
	return Observation{Address: address, SyntaxValid: true, CoreValid: valid}, nil
}
