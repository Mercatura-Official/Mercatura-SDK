// SPDX-License-Identifier: MIT
package rpc

import (
	"context"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpcauthority"
)

// ExecuteControlled is a sealed SDK-controller boundary. Applications cannot
// construct its internal authority type. A zero value cannot authorize anything;
// arbitrary method strings are never accepted here. Typed controllers enforce
// spending policy, readiness and permanent journals before constructing authority.
func (c *Client) ExecuteControlled(ctx context.Context, operation rpcauthority.Operation) (Response, error) {
	if !operation.Valid() {
		return Response{}, failure(sdk.UNQUALIFIED_COMPATIBILITY, m.NotSubmitted)
	}
	responses, e := c.invoke(ctx, []Request{{Method: operation.Method(), Parameters: operation.Parameters()}}, true)
	if e != nil {
		return Response{}, e
	}
	return responses[0], responses[0].Error()
}
