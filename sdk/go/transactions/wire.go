// SPDX-License-Identifier: MIT
package transactions

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

const MaxRawBytes = wire.MaxRawBytes

type State = wire.State

const (
	Draft                      = wire.Draft
	Funded                     = wire.Funded
	Signed                     = wire.Signed
	LocallyValidated           = wire.LocallyValidated
	BroadcastSubmitted         = wire.BroadcastSubmitted
	MempoolObserved            = wire.MempoolObserved
	Confirmed                  = wire.Confirmed
	ConfirmationRequirementMet = wire.ConfirmationRequirementMet
	Rejected                   = wire.Rejected
	Ambiguous                  = wire.Ambiguous
	Conflicted                 = wire.Conflicted
	Replaced                   = wire.Replaced
	Evicted                    = wire.Evicted
	Reorganized                = wire.Reorganized
	Unknown                    = wire.Unknown
)

type Input = wire.Input
type Recipient = wire.Recipient
type Output = wire.Output
type SpentOutput = wire.SpentOutput
type Transaction = wire.Transaction
type Limits = wire.Limits
type WireReader = wire.Reader

func Compact(n uint64) []byte           { return wire.Compact(n) }
func Vector(raw []byte) ([]byte, error) { return wire.Vector(raw) }
func NewInput(point Outpoint, sequence uint32, script []byte, witness [][]byte) (Input, error) {
	return wire.NewInput(point, sequence, script, witness)
}
func NewRecipient(address addresses.Address, amount amounts.Amount) (Recipient, error) {
	return wire.NewRecipient(address, amount)
}
func NewOutput(index uint32, amount amounts.Amount, script []byte) (Output, error) {
	return wire.NewOutput(index, amount, script)
}
func NewSpentOutput(point Outpoint, amount amounts.Amount, script []byte, tip *BlockHash) (SpentOutput, error) {
	return wire.NewSpentOutput(point, amount, script, tip)
}
func NewWireReader(raw []byte, maximum int) (*WireReader, error) { return wire.NewReader(raw, maximum) }
func Encode(version uint32, inputs []Input, outputs []Output, locktime uint32, witnesses [][][]byte, maximum int) ([]byte, []byte, error) {
	return wire.Encode(version, inputs, outputs, locktime, witnesses, maximum)
}
func Decode(raw []byte, limits Limits) (Transaction, error) { return wire.Decode(raw, limits) }
func Serialize(transaction Transaction, witnesses [][][]byte, maximum int) ([]byte, error) {
	return wire.Serialize(transaction, witnesses, maximum)
}
func Unsigned(params network.Parameters, inputs []Input, recipients []Recipient, locktime uint32) (Transaction, error) {
	return wire.Unsigned(params, inputs, recipients, locktime)
}
func FromRPC(value any, raw []byte) (Transaction, error) { return wire.FromRPC(value, raw) }
