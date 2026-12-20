// SPDX-License-Identifier: MIT
// Package transactions provides transaction identifiers and authorized workflows.
package transactions

import (
	"encoding/hex"
	"encoding/json"
	sdkerrors "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"strconv"
	"strings"
)

// Hash256 holds display-order bytes by value. Its zero value is the all-zero hash.
type Hash256 [32]byte

func ParseHash256(text string) (Hash256, error) {
	var h Hash256
	if len(text) != 64 || text != strings.ToLower(text) {
		return h, failure.New(sdkerrors.INVALID_HASH)
	}
	b, e := hex.DecodeString(text)
	if e != nil {
		return h, failure.New(sdkerrors.INVALID_HASH)
	}
	copy(h[:], b)
	return h, nil
}
func (h Hash256) String() string { return hex.EncodeToString(h[:]) }
func (h Hash256) WireBytes() []byte {
	b := make([]byte, 32)
	for i := range 32 {
		b[i] = h[31-i]
	}
	return b
}
func (h Hash256) MarshalJSON() ([]byte, error) { return json.Marshal(h.String()) }
func (h *Hash256) UnmarshalJSON(raw []byte) error {
	var text string
	if e := json.Unmarshal(raw, &text); e != nil {
		return e
	}
	n, e := ParseHash256(text)
	if e == nil {
		*h = n
	}
	return e
}

type TransactionID Hash256
type WitnessTransactionID Hash256
type BlockHash Hash256

func ParseTransactionID(text string) (TransactionID, error) {
	h, e := ParseHash256(text)
	return TransactionID(h), e
}
func ParseWitnessTransactionID(text string) (WitnessTransactionID, error) {
	h, e := ParseHash256(text)
	return WitnessTransactionID(h), e
}
func ParseBlockHash(text string) (BlockHash, error) {
	h, e := ParseHash256(text)
	return BlockHash(h), e
}
func (h TransactionID) String() string               { return Hash256(h).String() }
func (h TransactionID) WireBytes() []byte            { return Hash256(h).WireBytes() }
func (h TransactionID) MarshalJSON() ([]byte, error) { return Hash256(h).MarshalJSON() }
func (h *TransactionID) UnmarshalJSON(raw []byte) error {
	var n Hash256
	if e := n.UnmarshalJSON(raw); e != nil {
		return e
	}
	*h = TransactionID(n)
	return nil
}
func (h WitnessTransactionID) String() string               { return Hash256(h).String() }
func (h WitnessTransactionID) WireBytes() []byte            { return Hash256(h).WireBytes() }
func (h WitnessTransactionID) MarshalJSON() ([]byte, error) { return Hash256(h).MarshalJSON() }
func (h *WitnessTransactionID) UnmarshalJSON(raw []byte) error {
	var n Hash256
	if e := n.UnmarshalJSON(raw); e != nil {
		return e
	}
	*h = WitnessTransactionID(n)
	return nil
}
func (h BlockHash) String() string               { return Hash256(h).String() }
func (h BlockHash) WireBytes() []byte            { return Hash256(h).WireBytes() }
func (h BlockHash) MarshalJSON() ([]byte, error) { return Hash256(h).MarshalJSON() }
func (h *BlockHash) UnmarshalJSON(raw []byte) error {
	var n Hash256
	if e := n.UnmarshalJSON(raw); e != nil {
		return e
	}
	*h = BlockHash(n)
	return nil
}

// Outpoint identifies one exact output. Output ordering is never merged by address.
type Outpoint struct {
	Transaction TransactionID
	Index       uint32
}

func (o Outpoint) String() string {
	return o.Transaction.String() + ":" + strconv.FormatUint(uint64(o.Index), 10)
}
func ParseOutpoint(text string) (Outpoint, error) {
	if len(text) > 75 {
		return Outpoint{}, failure.New(sdkerrors.INVALID_OUTPOINT)
	}
	id, n, ok := strings.Cut(text, ":")
	if !ok {
		return Outpoint{}, failure.New(sdkerrors.INVALID_OUTPOINT)
	}
	tx, e := ParseTransactionID(id)
	if e != nil {
		return Outpoint{}, e
	}
	index, e := strconv.ParseUint(n, 10, 32)
	if e != nil || strconv.FormatUint(index, 10) != n {
		return Outpoint{}, failure.New(sdkerrors.INVALID_OUTPOINT)
	}
	return Outpoint{tx, uint32(index)}, nil
}

// BlockHeight is a validated nonnegative signed64 height. Its zero value is zero.
type BlockHeight struct{ height int64 }

func NewBlockHeight(n int64) (BlockHeight, error) {
	if n < 0 {
		return BlockHeight{}, failure.New(sdkerrors.INVALID_BLOCK_HEIGHT)
	}
	return BlockHeight{n}, nil
}
func (h BlockHeight) Int64() int64 { return h.height }
func (h BlockHeight) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatInt(h.height, 10))
}

// Confirmations permits Core's negative conflicted observations; zero is unconfirmed.
type Confirmations int64

func (c Confirmations) Confirmed() bool  { return c > 0 }
func (c Confirmations) Conflicted() bool { return c < 0 }

// WalletEligible preserves normal Core wallet selection policy (101 confirmations
// for coinbase) separately from 100-confirmation candidate consensus eligibility.
func (c Confirmations) WalletEligible(coinbase bool) bool { return c > 0 && (!coinbase || c >= 101) }
func (c Confirmations) CandidateEligible(coinbase bool) bool {
	return c >= 0 && (!coinbase || c >= 100)
}
