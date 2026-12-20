// SPDX-License-Identifier: MIT
// Package wallet provides explicit wallet controllers. CoreClient keeps custody
// in the selected Core node; independent local custody is a separate capability.
package wallet

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

type CoreClient = transactions.CoreWallet
type CoreOperation = transactions.WalletOperation
type CoreReceiveOptions = transactions.ReceiveOptions
type CoreBalances = transactions.WalletBalances
type CoreHistoryEntry = transactions.WalletHistoryEntry

// NewCore borrows the selected RPC scope and concrete permanent submission journal.
func NewCore(client *rpc.Client, journal *transactions.Journal) (*CoreClient, error) {
	return transactions.NewCoreWallet(client, journal)
}
