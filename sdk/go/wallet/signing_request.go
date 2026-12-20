// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"math"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func requestAmount(v map[string]any, key string) (amounts.Amount, error) {
	n, e := cursorNumber(v, key)
	if e != nil {
		return amounts.Amount{}, e
	}
	a, e := amounts.New(n)
	if e != nil {
		return amounts.Amount{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return a, nil
}
func requestMap(v map[string]any, key string) (map[string]any, error) {
	m, ok := v[key].(map[string]any)
	if !ok {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return m, nil
}
func requestArray(v map[string]any, key string) ([]any, error) {
	a, ok := v[key].([]any)
	if !ok || len(a) > 4096 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return a, nil
}
func requestRate(v any) (amounts.FeeRate, error) {
	a, ok := v.([]any)
	if !ok || len(a) != 2 {
		return amounts.FeeRate{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	n, ok := jsonInt(a[0])
	d, dok := jsonInt(a[1])
	if !ok || !dok {
		return amounts.FeeRate{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	r, e := amounts.NewFeeRate(n, d)
	if e != nil {
		return amounts.FeeRate{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return r, nil
}
func selectedRecord(item map[string]any) (StoredOutput, []byte, error) {
	return selectedNativeRecord(item, false)
}
func selectedNativeRecord(item map[string]any, grouped bool) (StoredOutput, []byte, error) {
	sequence, e := cursorNumber(item, "sequence")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	version, e := cursorNumber(item, "version")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	txidText, e := cursorString(item, "txid")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	txid, e := id.ParseTransactionID(txidText)
	if e != nil {
		return StoredOutput{}, nil, e
	}
	vout, e := cursorNumber(item, "vout")
	if e != nil || vout > math.MaxUint32 {
		return StoredOutput{}, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	amount, e := requestAmount(item, "units")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	address, e := cursorNumber(item, "address_sequence")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	state, e := cursorString(item, "state")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	coinbase, ok := item["coinbase"].(bool)
	if !ok {
		return StoredOutput{}, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	var height *int64
	var block *id.BlockHash
	var spending *id.TransactionID
	if item["height"] != nil {
		n, e := cursorNumber(item, "height")
		if e != nil {
			return StoredOutput{}, nil, e
		}
		height = &n
	}
	if item["block_hash"] != nil {
		h, e := cursorHash(item, "block_hash")
		if e != nil {
			return StoredOutput{}, nil, e
		}
		block = &h
	}
	if item["spending_txid"] != nil {
		text, e := cursorString(item, "spending_txid")
		if e != nil {
			return StoredOutput{}, nil, e
		}
		h, e := id.ParseTransactionID(text)
		if e != nil {
			return StoredOutput{}, nil, e
		}
		spending = &h
	}
	observation, e := NewOutputObservation(id.Outpoint{Transaction: txid, Index: uint32(vout)}, amount, address, OutputState(state), height, block, coinbase, spending)
	if e != nil {
		return StoredOutput{}, nil, e
	}
	scriptText, e := cursorString(item, "script")
	if e != nil {
		return StoredOutput{}, nil, e
	}
	script, e := hex.DecodeString(scriptText)
	if e != nil || len(script) != 34 || script[0] != 0x52 && (!grouped || script[0] != 0x53) || script[1] != 32 || sequence < 1 {
		return StoredOutput{}, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return StoredOutput{sequence, observation, version}, script, nil
}
func selectionFromRequest(saved map[string]any, outputs []StoredOutput) (SelectionPlan, error) {
	return selectionRequestFields(saved, outputs, false)
}
func selectionRequestFields(saved map[string]any, outputs []StoredOutput, grouped bool) (SelectionPlan, error) {
	var p SelectionPlan
	var e error
	p.walletID, e = cursorString(saved, "wallet_id")
	if e != nil {
		return p, e
	}
	p.genesis, e = cursorString(saved, "genesis_hash")
	if e != nil {
		return p, e
	}
	p.target, e = requestAmount(saved, "target")
	if e != nil {
		return p, e
	}
	p.fee, e = requestAmount(saved, "estimated_fee")
	if e != nil {
		return p, e
	}
	p.maximumFee, e = requestAmount(saved, "maximum_fee")
	if e != nil {
		return p, e
	}
	p.size, e = cursorNumber(saved, "estimated_signed_size")
	if e != nil {
		return p, e
	}
	p.base, e = cursorNumber(saved, "base_size")
	if e != nil {
		return p, e
	}
	p.height, e = cursorNumber(saved, "height")
	if e != nil {
		return p, e
	}
	p.revision, e = cursorNumber(saved, "revision")
	if e != nil {
		return p, e
	}
	p.rate, e = requestRate(saved["rate"])
	if e != nil {
		return p, e
	}
	p.hash, e = cursorHash(saved, "block_hash")
	if e != nil {
		return p, e
	}
	p.strategy, e = cursorString(saved, "strategy")
	if e != nil {
		return p, e
	}
	strategyValid := p.strategy == "largest_first" || p.strategy == "oldest_first"
	if grouped {
		strategyValid = groupStrategy(p.strategy)
	}
	if !uuidPattern.MatchString(p.walletID) || !commitmentPattern.MatchString(p.genesis) || p.target.Units() < 1 || p.base < 10 || p.base > 400000 || p.size < 1 || p.size > 8388608 || p.height > 2147483647 || p.revision == math.MaxInt64 || !strategyValid || len(outputs) < 1 || len(outputs) > 1000 {
		return p, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	p.outputs = append([]StoredOutput(nil), outputs...)
	for _, o := range outputs {
		p.total, e = p.total.Add(o.Observation.amount)
		if e != nil {
			return p, e
		}
	}
	if grouped {
		return p, nil
	}
	if !canonicalEqual(p.Approval(), saved, 1048576) {
		return p, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	size, fee, e := standardSelectionEstimate(p.base, len(outputs), p.rate)
	if e != nil || size != p.size || fee != p.fee {
		return p, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return p, nil
}
func (s *StandardSigner) request(ctx context.Context, p FundingPreview, changeRecord any) (map[string]any, error) {
	selected := make([]any, 0, len(p.selection.outputs))
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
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
	identity, e := s.database.state.identity.Record()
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
func (s *StandardSigner) previewFromRequest(ctx context.Context, c ApprovedConstruction) (FundingPreview, error) {
	var result FundingPreview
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
	record, e := s.database.state.identity.Record()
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
		outputs[i], scripts[i], e = selectedRecord(item)
		if e != nil {
			return result, e
		}
	}
	saved, e := requestMap(request, "selection")
	if e != nil {
		return result, e
	}
	selection, e := selectionFromRequest(saved, outputs)
	if e != nil {
		return result, e
	}
	if selection.walletID != s.database.state.identity.WalletID() || selection.genesis != s.database.state.identity.Network().GenesisHash() {
		return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	recipientData, e := requestArray(request, "recipients")
	if e != nil {
		return result, e
	}
	recipients := make([]wire.Recipient, len(recipientData))
	profile := s.database.state.identity.Network()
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
		record, found, e := s.database.AddressLookup(ctx, changeAddress.ScriptPubKey())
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
		changeAddress, e = addresses.New(profile, 2, scripts[0][2:])
		if e != nil {
			return result, e
		}
	}
	preview, e := FundStandard(profile, selection, recipients, FundingOptions{ChangeAddress: changeAddress, Limits: limits, DustRate: s.dust, ChangePosition: position, Locktime: uint32(locktime), AllowFeeRemainder: allow, Resources: resources, Sequences: sequences})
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
