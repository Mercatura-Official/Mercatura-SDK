// SPDX-License-Identifier: MIT
package transactions

import (
	"bytes"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
)

// VerifyOrderedOutputs returns one independently mapped index per original
// recipient, including repeated destinations. It validates identity/accounting;
// cryptographic verification, policy acceptance and submission remain separate.
func VerifyOrderedOutputs(transaction Transaction, recipients []Recipient, funded FundedTransaction, change addresses.Address, limits amounts.FeeLimits) ([]uint32, error) {
	if !transaction.Valid() || !funded.Transaction.Valid() || !change.Valid() || !limits.Valid() || len(recipients) < 1 || len(recipients) > 1000 {
		return nil, bad()
	}
	for _, r := range recipients {
		if !r.Address().Network().Equal(change.Network()) {
			return nil, failure.New(sdk.NETWORK_MISMATCH)
		}
	}
	original := funded.Transaction
	position := funded.ChangePosition
	if transaction.ID() != original.ID() || !sameInputs(transaction.Inputs(), original.Inputs()) || transaction.Version() != original.Version() || transaction.Locktime() != original.Locktime() || position < -1 || position >= int64(len(transaction.Outputs())) {
		return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if position >= 0 && !bytes.Equal(transaction.Outputs()[position].Script(), change.ScriptPubKey()) {
		return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if !sameRecipients(transaction.Outputs(), recipients, position) {
		return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e := limits.Validate(funded.Fee, transaction.Metrics().Serialized()); e != nil {
		return nil, e
	}
	indexes := make([]uint32, 0, len(recipients))
	for _, output := range transaction.Outputs() {
		if int64(output.Index()) != position {
			indexes = append(indexes, output.Index())
		}
	}
	return indexes, nil
}
