// SPDX-License-Identifier: MIT
package rpc

import (
	"context"
	"errors"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
)

const PrivateBroadcastQueueFullCode int32 = -37

// IsPrivateBroadcastQueueFull identifies an explicit admission rejection.
// Applications retain their existing policy for authorizing a resubmission.
func IsPrivateBroadcastQueueFull(err error) bool {
	var rpcErr *sdk.Error
	if !errors.As(err, &rpcErr) {
		return false
	}
	code, present := rpcErr.CoreRPCCode()
	return present && code == PrivateBroadcastQueueFullCode
}

type PrivateBroadcastOptions struct {
	Limit  *int64
	Cursor string
}

type PrivateBroadcastPeer struct {
	Address  string
	Sent     int64
	Received *int64
}

type PrivateBroadcastEntry struct {
	TxID, WTxID       id.Hash256
	RawHex            string
	Peers             []PrivateBroadcastPeer
	TimeAdded         *int64
	Status            string
	AttemptsRemaining *int64
}

type PrivateBroadcastPage struct {
	Transactions []PrivateBroadcastEntry
	NextCursor   string
}

func optionalBroadcastInteger(value map[string]any, key string) (*int64, error) {
	if _, present := value[key]; !present {
		return nil, nil
	}
	n, err := IntegerField(value, key)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func parsePrivateBroadcastEntry(value any) (result PrivateBroadcastEntry, err error) {
	o, err := Object(value)
	if err != nil {
		return result, err
	}
	if result.TxID, err = requiredHash(o, "txid"); err != nil {
		return result, err
	}
	if result.WTxID, err = requiredHash(o, "wtxid"); err != nil {
		return result, err
	}
	if result.RawHex, err = StringField(o, "hex"); err != nil {
		return result, err
	}
	if _, err = HexBytes(result.RawHex, 16*1024*1024); err != nil {
		return result, err
	}
	if result.TimeAdded, err = optionalBroadcastInteger(o, "time_added"); err != nil {
		return result, err
	}
	if result.AttemptsRemaining, err = optionalBroadcastInteger(o, "attempts_remaining"); err != nil {
		return result, err
	}
	if result.AttemptsRemaining != nil && *result.AttemptsRemaining < 0 {
		return result, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	if _, present := o["status"]; present {
		if result.Status, err = StringField(o, "status"); err != nil {
			return result, err
		}
	}
	peers, err := ArrayField(o, "peers")
	if err != nil {
		return result, err
	}
	result.Peers = make([]PrivateBroadcastPeer, 0, len(peers))
	for _, value := range peers {
		fields, err := Object(value)
		if err != nil {
			return result, err
		}
		address, err := StringField(fields, "address")
		if err != nil {
			return result, err
		}
		sent, err := IntegerField(fields, "sent")
		if err != nil {
			return result, err
		}
		received, err := optionalBroadcastInteger(fields, "received")
		if err != nil {
			return result, err
		}
		result.Peers = append(result.Peers, PrivateBroadcastPeer{address, sent, received})
	}
	return result, nil
}

func ParsePrivateBroadcastPage(value any) (result PrivateBroadcastPage, err error) {
	o, err := Object(value)
	if err != nil {
		return result, err
	}
	if _, present := o["next_cursor"]; present {
		if result.NextCursor, err = StringField(o, "next_cursor"); err != nil {
			return result, err
		}
		if len(result.NextCursor) < 1 || len(result.NextCursor) > 85 {
			return result, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
		}
	}
	rows, err := ArrayField(o, "transactions")
	if err != nil {
		return result, err
	}
	if result.NextCursor != "" && len(rows) == 0 {
		return result, failure(sdk.INVALID_RESPONSE_FIELD, m.Ambiguous)
	}
	result.Transactions = make([]PrivateBroadcastEntry, 0, len(rows))
	for _, row := range rows {
		tx, err := parsePrivateBroadcastEntry(row)
		if err != nil {
			return result, err
		}
		result.Transactions = append(result.Transactions, tx)
	}
	return result, nil
}

// PrivateBroadcastInfo uses the argument-free Core 1.0.4 form when options are empty.
func (t *TypedClient) PrivateBroadcastInfo(ctx context.Context, options PrivateBroadcastOptions) (PrivateBroadcastPage, error) {
	request := Request{Method: "getprivatebroadcastinfo"}
	if options.Limit != nil || options.Cursor != "" {
		named := make(map[string]any)
		if options.Limit != nil {
			if *options.Limit < 1 || *options.Limit > 512 {
				return PrivateBroadcastPage{}, failure(sdk.INVALID_PARAMETER, m.NotSubmitted)
			}
			named["limit"] = *options.Limit
		}
		if options.Cursor != "" {
			if len(options.Cursor) > 85 {
				return PrivateBroadcastPage{}, failure(sdk.INVALID_PARAMETER, m.NotSubmitted)
			}
			named["cursor"] = options.Cursor
		}
		request.Parameters = named
	}
	return Execute(ctx, t.connection(), request, ParsePrivateBroadcastPage)
}
