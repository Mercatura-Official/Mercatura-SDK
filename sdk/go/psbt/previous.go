// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// PreviousOutputs validates every supplied full previous transaction and witness
// UTXO. requireFull is mandatory for independent offline signing; a witness UTXO
// alone is permitted only when another authority independently verifies it.
func (c Container) PreviousOutputs(requireFull bool) ([]wire.SpentOutput, error) {
	if !c.valid {
		return nil, invalid()
	}
	points := c.unsigned.Inputs()
	result := make([]wire.SpentOutput, len(points))
	for i, entries := range c.inputs {
		var full, witness *wire.Output
		for _, entry := range entries {
			kind, data, e := Field(entry.Key)
			if e != nil {
				return nil, e
			}
			if kind != 0 && kind != 1 {
				continue
			}
			if len(data) != 0 {
				return nil, invalid()
			}
			if kind == 0 {
				tx, e := wire.Decode(entry.Value, wire.Limits{MaximumBytes: MaximumBytes, MaximumInputs: 100000, MaximumOutputs: 100000})
				if e != nil {
					return nil, e
				}
				if tx.ID() != points[i].Outpoint().Transaction || uint64(points[i].Outpoint().Index) >= uint64(len(tx.Outputs())) {
					return nil, failure.New(sdk.MISSING_PREVOUT)
				}
				o := tx.Outputs()[points[i].Outpoint().Index]
				full = &o
			} else {
				r, e := wire.NewReader(entry.Value, MaximumBytes)
				if e != nil {
					return nil, e
				}
				units, e := r.Integer(8)
				if e != nil || units > uint64(amounts.MaxMoney) {
					return nil, invalid()
				}
				amount, e := amounts.New(int64(units))
				if e != nil {
					return nil, e
				}
				script, e := r.Blob(MaximumBytes)
				if e != nil || r.Remaining() != 0 {
					return nil, invalid()
				}
				o, e := wire.NewOutput(points[i].Outpoint().Index, amount, script)
				if e != nil {
					return nil, e
				}
				witness = &o
			}
		}
		if full != nil && witness != nil && (full.Amount() != witness.Amount() || !bytes.Equal(full.Script(), witness.Script())) {
			return nil, failure.New(sdk.MISSING_PREVOUT)
		}
		selected := full
		if selected == nil {
			selected = witness
		}
		if selected == nil || requireFull && full == nil {
			return nil, failure.New(sdk.MISSING_PREVOUT)
		}
		var e error
		result[i], e = wire.NewSpentOutput(points[i].Outpoint(), selected.Amount(), selected.Script(), nil)
		if e != nil {
			return nil, e
		}
	}
	return result, nil
}
