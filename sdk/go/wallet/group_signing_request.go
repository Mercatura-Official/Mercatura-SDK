// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
	"math"
)

func (s *GroupSigner) request(ctx context.Context, p GroupFundingPreview, changeRecord any) (map[string]any, error) {
	selected := make([]any, 0, len(p.selection.outputs))
	e := s.base.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for _, row := range p.selection.outputs {
			v := row.Observation
			script, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", v.address)
			if e != nil {
				return e
			}
			if len(script) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			raw, ok := script[0].([]byte)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			selected = append(selected, map[string]any{"sequence": row.Sequence, "version": row.Version, "txid": v.point.Transaction.String(), "vout": v.point.Index, "units": v.amount.Units(), "address_sequence": v.address, "state": string(v.state), "height": nullableHeight(v.height), "block_hash": nullableBlock(v.block), "coinbase": v.coinbase, "spending_txid": nullableTransaction(v.spending), "script": hex.EncodeToString(raw)})
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	identity, e := s.base.database.state.identity.Record()
	if e != nil {
		return nil, e
	}
	recipients := make([]any, len(p.recipients))
	for i, v := range p.recipients {
		recipients[i] = map[string]any{"address": v.Address().String(), "units": v.Amount().Units()}
	}
	var change any
	if p.change != nil {
		change = map[string]any{"address": p.change.Address().String(), "units": p.change.Amount().Units(), "index": *p.prepared.ChangeIndex(), "record_id": changeRecord}
	}
	resources := p.resources.Options()
	inputs := p.prepared.Transaction().Inputs()
	sequences := make([]any, len(inputs))
	for i, input := range inputs {
		sequences[i] = input.Sequence()
	}
	return map[string]any{"format": 1, "identity": identity, "selection": p.selection.Approval(), "selected": selected, "recipients": recipients, "change": change, "fee": p.encodedFee.Units(), "rate": []any{p.selection.rate.Numerator(), p.selection.rate.Denominator()}, "limits": map[string]any{"fee": p.limits.MaximumFee().Units(), "rate": []any{p.limits.MaximumRate().Numerator(), p.limits.MaximumRate().Denominator()}}, "resources": map[string]any{"maximum_bytes": resources.MaximumBytes, "maximum_weight": resources.MaximumWeight, "maximum_verification_cost": resources.MaximumVerificationCost, "maximum_inputs": resources.MaximumInputs, "maximum_outputs": resources.MaximumOutputs}, "allow_fee_remainder": p.remainder, "locktime": p.prepared.Transaction().Locktime(), "sequences": sequences}, nil
}
func (s *GroupSigner) previewFromRequest(ctx context.Context, c ApprovedConstruction) (GroupFundingPreview, error) {
	var result GroupFundingPreview
	request, e := c.Request()
	if e != nil {
		return result, e
	}
	format, e := cursorNumber(request, "format")
	if e != nil || format != 1 {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	identity, e := requestMap(request, "identity")
	if e != nil {
		return result, e
	}
	record, e := s.base.database.state.identity.Record()
	if e != nil {
		return result, e
	}
	if !canonicalEqual(identity, record, 4096) {
		return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	items, e := requestArray(request, "selected")
	if e != nil {
		return result, e
	}
	outputs := make([]StoredOutput, len(items))
	scripts := make([][]byte, len(items))
	for i, v := range items {
		item, ok := v.(map[string]any)
		if !ok {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		outputs[i], scripts[i], e = selectedNativeRecord(item, true)
		if e != nil {
			return result, e
		}
	}
	saved, e := requestMap(request, "selection")
	if e != nil {
		return result, e
	}
	selection, e := s.selectionFromSaved(ctx, saved, outputs)
	if e != nil {
		return result, e
	}
	if selection.walletID != s.base.database.state.identity.WalletID() || selection.genesis != s.base.database.state.identity.Network().GenesisHash() {
		return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	recipientData, e := requestArray(request, "recipients")
	if e != nil {
		return result, e
	}
	recipients := make([]wire.Recipient, len(recipientData))
	profile := s.base.database.state.identity.Network()
	for i, v := range recipientData {
		item, ok := v.(map[string]any)
		if !ok {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		text, e := cursorString(item, "address")
		if e != nil {
			return result, e
		}
		address, e := addresses.Parse(text, profile)
		if e != nil {
			return result, e
		}
		amount, e := requestAmount(item, "units")
		if e != nil {
			return result, e
		}
		recipients[i], e = wire.NewRecipient(address, amount)
		if e != nil {
			return result, e
		}
	}
	limitsData, e := requestMap(request, "limits")
	if e != nil {
		return result, e
	}
	maximum, e := requestAmount(limitsData, "fee")
	if e != nil {
		return result, e
	}
	maximumRate, e := requestRate(limitsData["rate"])
	if e != nil {
		return result, e
	}
	limits, e := amounts.NewFeeLimits(maximum, maximumRate)
	if e != nil {
		return result, e
	}
	r, e := requestMap(request, "resources")
	if e != nil {
		return result, e
	}
	var o transactions.ResourceOptions
	for name, target := range map[string]*int64{"maximum_bytes": &o.MaximumBytes, "maximum_weight": &o.MaximumWeight, "maximum_verification_cost": &o.MaximumVerificationCost, "maximum_inputs": &o.MaximumInputs, "maximum_outputs": &o.MaximumOutputs} {
		*target, e = cursorNumber(r, name)
		if e != nil || *target < 1 {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	resources, e := transactions.NewTransactionResources(o)
	if e != nil {
		return result, e
	}
	locktime, e := cursorNumber(request, "locktime")
	if e != nil || locktime > math.MaxUint32 {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	allow, ok := request["allow_fee_remainder"].(bool)
	if !ok {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	sequenceData, e := requestArray(request, "sequences")
	if e != nil {
		return result, e
	}
	sequences := make([]uint32, len(sequenceData))
	for i, v := range sequenceData {
		n, ok := jsonInt(v)
		if !ok || n < 0 || n > math.MaxUint32 {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		sequences[i] = uint32(n)
	}
	var changeAddress addresses.Address
	var position *int
	if request["change"] != nil {
		change, e := requestMap(request, "change")
		if e != nil {
			return result, e
		}
		text, e := cursorString(change, "address")
		if e != nil {
			return result, e
		}
		changeAddress, e = addresses.Parse(text, profile)
		if e != nil {
			return result, e
		}
		n, e := cursorNumber(change, "index")
		if e != nil || n > 1000 {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		index := int(n)
		position = &index
		_, e = requestAmount(change, "units")
		if e != nil {
			return result, e
		}
		record, found, e := s.base.database.AddressLookup(ctx, changeAddress.ScriptPubKey())
		if e != nil {
			return result, e
		}
		if !found || change["record_id"] != record.RecordID {
			return result, walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
	} else {
		if len(scripts) == 0 {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		changeAddress, e = addresses.New(profile, scripts[0][0]-0x50, scripts[0][2:])
		if e != nil {
			return result, e
		}
	}
	spent := make([]wire.SpentOutput, len(outputs))
	for i, row := range outputs {
		spent[i], e = wire.NewSpentOutput(row.Observation.point, row.Observation.amount, scripts[i], &selection.hash)
		if e != nil {
			return result, e
		}
	}
	preview, e := FundGrouped(ctx, s.groups.library, profile, selection, recipients, spent, FundingOptions{ChangeAddress: changeAddress, Limits: limits, DustRate: s.base.dust, ChangePosition: position, Locktime: uint32(locktime), AllowFeeRemainder: allow, Resources: resources, Sequences: sequences})
	if e != nil {
		return result, e
	}
	requestRateValue, e := requestRate(request["rate"])
	if e != nil {
		return result, e
	}
	if requestRateValue != selection.rate {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	if request["change"] != nil {
		change, _ := requestMap(request, "change")
		amount, e := requestAmount(change, "units")
		if e != nil {
			return result, e
		}
		if preview.change == nil || preview.change.Amount() != amount || preview.prepared.ChangeIndex() == nil || position == nil || *preview.prepared.ChangeIndex() != *position {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	} else if preview.change != nil {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	fee, e := requestAmount(request, "fee")
	if e != nil {
		return result, e
	}
	if !bytes.Equal(preview.prepared.Transaction().Raw(), c.raw) || preview.encodedFee != fee {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return preview, nil
}
