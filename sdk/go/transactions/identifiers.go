// SPDX-License-Identifier: MIT
package transactions

import "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"

// Identifier aliases preserve the transaction API while allowing RPC models and
// blockchain queries to share types without a transport/transaction import cycle.
type Hash256 = identifiers.Hash256
type TransactionID = identifiers.TransactionID
type WitnessTransactionID = identifiers.WitnessTransactionID
type BlockHash = identifiers.BlockHash
type Outpoint = identifiers.Outpoint
type BlockHeight = identifiers.BlockHeight
type Confirmations = identifiers.Confirmations

func ParseHash256(text string) (Hash256, error) { return identifiers.ParseHash256(text) }
func ParseTransactionID(text string) (TransactionID, error) {
	return identifiers.ParseTransactionID(text)
}
func ParseWitnessTransactionID(text string) (WitnessTransactionID, error) {
	return identifiers.ParseWitnessTransactionID(text)
}
func ParseBlockHash(text string) (BlockHash, error)    { return identifiers.ParseBlockHash(text) }
func ParseOutpoint(text string) (Outpoint, error)      { return identifiers.ParseOutpoint(text) }
func NewBlockHeight(height int64) (BlockHeight, error) { return identifiers.NewBlockHeight(height) }
