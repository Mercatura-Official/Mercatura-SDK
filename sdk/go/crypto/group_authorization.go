// SPDX-License-Identifier: MIT
package crypto

import (
	"bytes"
	"context"
	"encoding/binary"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

const GroupSignatureContext = "Mercatura/PQGroupAuth/v1"

// GroupDigests contains copied public commitments from the existing native engine.
// Accessors expose no mutable internal state. Zero is invalid transaction context.
type GroupDigests struct {
	components            [][]byte
	transaction, manifest []byte
	authorization         [][]byte
}

func (d GroupDigests) Components() [][]byte {
	v := make([][]byte, len(d.components))
	for i, b := range d.components {
		v[i] = bytes.Clone(b)
	}
	return v
}
func (d GroupDigests) Transaction() []byte { return bytes.Clone(d.transaction) }
func (d GroupDigests) Manifest() []byte    { return bytes.Clone(d.manifest) }
func (d GroupDigests) Authorization() [][]byte {
	v := make([][]byte, len(d.authorization))
	for i, b := range d.authorization {
		v[i] = bytes.Clone(b)
	}
	return v
}

// GroupedDigests implements only the frozen public serialization/composition over
// qualified native PQH384 domains17–24. It establishes no previous-output trust,
// key ownership, chain eligibility or financial consent.
func GroupedDigests(ctx context.Context, library *native.Library, prepared mercaweave.Prepared) (GroupDigests, error) {
	var zero GroupDigests
	if ctx == nil || library == nil || !prepared.Valid() {
		return zero, failure.New(sdk.INVALID_PARAMETER)
	}
	if e := library.ValidateProtocolContext(ctx, 9, []byte(GroupSignatureContext)); e != nil {
		return zero, e
	}
	transaction := prepared.Transaction()
	inputs, outputs := transaction.Inputs(), transaction.Outputs()
	spent := prepared.PreviousOutputs()
	groups := prepared.Groups()
	var parts [5][]byte
	for i, input := range inputs {
		parts[0] = append(parts[0], input.Outpoint().Transaction.WireBytes()...)
		parts[0] = binary.LittleEndian.AppendUint32(parts[0], input.Outpoint().Index)
		parts[1] = binary.LittleEndian.AppendUint64(parts[1], uint64(spent[i].Amount().Units()))
		script := spent[i].Script()
		parts[2] = append(parts[2], wire.Compact(uint64(len(script)))...)
		parts[2] = append(parts[2], script...)
		parts[3] = binary.LittleEndian.AppendUint32(parts[3], input.Sequence())
	}
	for _, output := range outputs {
		script := output.Script()
		parts[4] = binary.LittleEndian.AppendUint64(parts[4], uint64(output.Amount().Units()))
		parts[4] = append(parts[4], wire.Compact(uint64(len(script)))...)
		parts[4] = append(parts[4], script...)
	}
	d := GroupDigests{components: make([][]byte, 5), authorization: make([][]byte, len(groups))}
	for i, part := range parts {
		domain, e := library.Domain(ctx, uint32(17+i))
		if e != nil {
			return zero, e
		}
		d.components[i], e = library.PQH384(ctx, domain, part)
		if e != nil {
			return zero, e
		}
	}
	payload := binary.LittleEndian.AppendUint32(nil, transaction.Version())
	payload = binary.LittleEndian.AppendUint32(payload, transaction.Locktime())
	payload = binary.LittleEndian.AppendUint64(payload, uint64(len(inputs)))
	payload = binary.LittleEndian.AppendUint64(payload, uint64(len(outputs)))
	payload = append(payload, prepared.Network().GenesisBytes()...)
	for _, component := range d.components {
		payload = append(payload, component...)
	}
	if len(payload) != 296 {
		return zero, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	domain, e := library.Domain(ctx, 22)
	if e != nil {
		return zero, e
	}
	d.transaction, e = library.PQH384(ctx, domain, payload)
	if e != nil {
		return zero, e
	}
	manifest, e := mercaweave.Manifest(groups)
	if e != nil {
		return zero, e
	}
	domain, e = library.Domain(ctx, 23)
	if e != nil {
		return zero, e
	}
	d.manifest, e = library.PQH384(ctx, domain, manifest)
	if e != nil {
		return zero, e
	}
	domain, e = library.Domain(ctx, 24)
	if e != nil {
		return zero, e
	}
	for i, g := range groups {
		final := append([]byte{1}, prepared.Network().GenesisBytes()...)
		final = append(final, d.transaction...)
		final = append(final, d.manifest...)
		final = binary.LittleEndian.AppendUint32(final, g.Anchor())
		final = append(final, g.PublicKey()...)
		if len(final) != 2085 {
			return zero, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		d.authorization[i], e = library.PQH384(ctx, domain, final)
		if e != nil {
			return zero, e
		}
	}
	return d, nil
}

// VerifyGrouped verifies every group and Standard PQ input of the original exact
// prepared transaction. No callback may bypass a non-v3 input. A successful
// result still requires independent chain, custody and financial-readiness gates.
func VerifyGrouped(ctx context.Context, library *native.Library, prepared mercaweave.Prepared, raw []byte) (bool, error) {
	digests, e := GroupedDigests(ctx, library, prepared)
	if e != nil {
		return false, e
	}
	limits := prepared.Resources().Options()
	signed, e := wire.Decode(raw, wire.Limits{MaximumBytes: int(limits.MaximumBytes), MaximumInputs: int(limits.MaximumInputs), MaximumOutputs: int(limits.MaximumOutputs)})
	if e != nil {
		return false, e
	}
	inputs := signed.Inputs()
	witnesses := make([][][]byte, len(inputs))
	empty := make([][][]byte, len(inputs))
	for i, input := range inputs {
		witnesses[i] = input.Witness()
	}
	unsigned, e := wire.Serialize(signed, empty, int(limits.MaximumBytes))
	if e != nil || !bytes.Equal(unsigned, prepared.Transaction().Raw()) {
		return false, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	groups := prepared.Groups()
	assigned := make([]bool, len(inputs))
	for _, g := range groups {
		for _, m := range g.Members() {
			index := m.InputIndex()
			if int(index) >= len(inputs) || assigned[index] {
				return false, failure.New(sdk.INVALID_RESPONSE_FIELD)
			}
			assigned[index] = true
			witness := witnesses[index]
			if index == g.Anchor() {
				if len(witness) != 3 || len(witness[0]) != native.SignatureBytes || !bytes.Equal(witness[1], g.PublicKey()) || !bytes.Equal(witness[2], m.Nonce()) {
					return false, failure.New(sdk.INVALID_RESPONSE_FIELD)
				}
			} else {
				if len(witness) != 2 || !bytes.Equal(witness[0], m.Nonce()) || !bytes.Equal(witness[1], binary.LittleEndian.AppendUint32(nil, g.Anchor())) {
					return false, failure.New(sdk.INVALID_RESPONSE_FIELD)
				}
			}
		}
	}
	metrics := prepared.EstimatedSignedMetrics()
	if signed.Metrics().Serialized() != metrics.Serialized() || signed.Metrics().Weight() != metrics.Weight() {
		return false, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = prepared.Resources().Validate(metrics, prepared.VerificationCost()); e != nil {
		return false, e
	}
	for i, g := range groups {
		public, e := library.ImportPublicKey(ctx, g.PublicKey())
		if e != nil {
			return false, e
		}
		valid, err := public.Verify(ctx, digests.authorization[i], witnesses[g.Anchor()][0], []byte(GroupSignatureContext))
		public.Close()
		if err != nil || !valid {
			return false, err
		}
	}
	spent := prepared.PreviousOutputs()
	var standard *StandardAuthorization
	for i, grouped := range assigned {
		if grouped {
			continue
		}
		if standard == nil {
			standard, e = NewStandardAuthorization(ctx, library, prepared.Network(), prepared.Transaction(), spent)
			if e != nil {
				return false, e
			}
		}
		valid, e := standard.verify(ctx, signed, spent, i)
		if e != nil || !valid {
			return false, e
		}
	}
	return true, nil
}
