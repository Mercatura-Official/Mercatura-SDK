// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"context"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// StandardPublicKeyField and StandardSignatureField return copied, frozen
// Mercatura proprietary keys. Field insertion alone grants no signing authority.
func StandardPublicKeyField() []byte {
	return []byte{252, 9, 'M', 'e', 'r', 'c', 'a', 't', 'u', 'r', 'a', 1}
}
func StandardSignatureField() []byte {
	return []byte{252, 9, 'M', 'e', 'r', 'c', 'a', 't', 'u', 'r', 'a', 2}
}
func entryValue(entries []Entry, key []byte) ([]byte, bool) {
	for _, entry := range entries {
		if bytes.Equal(entry.Key, key) {
			return entry.Value, true
		}
	}
	return nil, false
}
func witnessValue(value []byte) ([][]byte, error) {
	r, e := wire.NewReader(value, MaximumBytes)
	if e != nil {
		return nil, e
	}
	count, e := r.Compact(100000)
	if e != nil {
		return nil, e
	}
	stack := make([][]byte, 0, int(count))
	for i := uint64(0); i < count; i++ {
		v, e := r.Blob(MaximumBytes)
		if e != nil {
			return nil, e
		}
		stack = append(stack, v)
	}
	if r.Remaining() != 0 {
		return nil, invalid()
	}
	return stack, nil
}

// ValidateStandard checks Standard PQ PSBT input semantics while preserving
// unknown fields. It rejects ECDSA partial signatures and conflicting final data.
func (c Container) ValidateStandard() error {
	if !c.valid {
		return invalid()
	}
	for _, entries := range c.inputs {
		for _, entry := range entries {
			kind, data, e := Field(entry.Key)
			if e != nil {
				return e
			}
			if kind == 2 {
				return invalid()
			}
			if (kind == 0 || kind == 1 || kind == 3 || kind == 7 || kind == 8) && len(data) != 0 {
				return invalid()
			}
			if kind == 3 && !bytes.Equal(entry.Value, make([]byte, 4)) {
				return invalid()
			}
			if kind == 7 && len(entry.Value) != 0 {
				return invalid()
			}
		}
		if value, ok := entryValue(entries, []byte{8}); ok {
			witness, e := witnessValue(value)
			if e != nil {
				return e
			}
			if len(witness) != 2 || len(witness[0]) != 3309 || len(witness[1]) != 1952 {
				return invalid()
			}
			if public, ok := entryValue(entries, StandardPublicKeyField()); ok && !bytes.Equal(public, witness[1]) {
				return invalid()
			}
			if signature, ok := entryValue(entries, StandardSignatureField()); ok && !bytes.Equal(signature, witness[0]) {
				return invalid()
			}
		}
	}
	return nil
}

// WithInputFields returns a fully preflighted immutable container. Existing
// values may be repeated identically; conflicting fields never overwrite evidence.
func (c Container) WithInputFields(index int, fields []Entry) (Container, error) {
	if !c.valid || index < 0 || index >= len(c.inputs) {
		return Container{}, invalid()
	}
	inputs := c.Inputs()
	for _, entry := range fields {
		if old, ok := entryValue(inputs[index], entry.Key); ok {
			if !bytes.Equal(old, entry.Value) {
				return Container{}, invalid()
			}
			continue
		}
		inputs[index] = append(inputs[index], Entry{bytes.Clone(entry.Key), bytes.Clone(entry.Value)})
	}
	return New(c.Global(), inputs, c.Outputs())
}

// WithStandardSignature retains supplied public signature evidence. It never
// invokes private custody; FinalizeStandard independently verifies all authority.
func (c Container) WithStandardSignature(index int, public, signature []byte) (Container, error) {
	if len(public) != 1952 || len(signature) != 3309 {
		return Container{}, invalid()
	}
	candidate, e := c.WithInputFields(index, []Entry{{StandardPublicKeyField(), public}, {StandardSignatureField(), signature}})
	if e != nil {
		return Container{}, e
	}
	if e = candidate.ValidateStandard(); e != nil {
		return Container{}, e
	}
	return candidate, nil
}

// FinalizeOptions requires explicit exact fee limits and immutable resource
// bounds. A zero Limits value is invalid. No submission is performed.
type FinalizeOptions struct {
	Limits    amounts.FeeLimits
	Resources wire.TransactionResources
}

// FinalizeStandard verifies every full previous transaction, native commitment,
// Standard PQ signature, fee and resource limit before assembling original bytes.
// This public container operation authorizes no wallet action or broadcast.
func (c Container) FinalizeStandard(ctx context.Context, library *native.Library, profile network.Parameters, options FinalizeOptions) ([]byte, error) {
	if ctx == nil || library == nil || !profile.Valid() || !options.Limits.Valid() {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if e := c.ValidateStandard(); e != nil {
		return nil, e
	}
	previous, e := c.PreviousOutputs(true)
	if e != nil {
		return nil, e
	}
	witnesses := make([][][]byte, len(c.inputs))
	for i, entries := range c.inputs {
		if value, ok := entryValue(entries, []byte{8}); ok {
			witnesses[i], e = witnessValue(value)
			if e != nil {
				return nil, e
			}
		} else {
			signature, _ := entryValue(entries, StandardSignatureField())
			public, _ := entryValue(entries, StandardPublicKeyField())
			witnesses[i] = [][]byte{signature, public}
		}
		if len(witnesses[i]) != 2 || len(witnesses[i][0]) != 3309 || len(witnesses[i][1]) != 1952 {
			return nil, failure.New(sdk.MISSING_PREVOUT)
		}
	}
	resources := options.Resources.Options()
	if int64(len(c.inputs)) > resources.MaximumInputs || int64(len(c.outputs)) > resources.MaximumOutputs {
		return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	raw, e := wire.Serialize(c.unsigned, witnesses, int(resources.MaximumBytes))
	if e != nil {
		return nil, e
	}
	signed, e := wire.Decode(raw, wire.Limits{MaximumBytes: int(resources.MaximumBytes), MaximumInputs: int(resources.MaximumInputs), MaximumOutputs: int(resources.MaximumOutputs)})
	if e != nil {
		return nil, e
	}
	valid, e := crypto.VerifyStandardTransaction(ctx, library, profile, signed, previous)
	if e != nil {
		return nil, e
	}
	if !valid {
		return nil, failure.New(sdk.TRANSACTION_POLICY_REJECTED)
	}
	cost, e := amounts.AuthorizationCost(int64(len(previous)), 0, 0)
	if e != nil {
		return nil, e
	}
	metrics, e := amounts.NewFeeSize(int64(len(raw)), signed.Metrics().Stripped(), cost, 20)
	if e != nil {
		return nil, e
	}
	if e = options.Resources.Validate(metrics, cost); e != nil {
		return nil, e
	}
	var input, output amounts.Amount
	for _, v := range previous {
		input, e = input.Add(v.Amount())
		if e != nil {
			return nil, e
		}
	}
	for _, v := range signed.Outputs() {
		output, e = output.Add(v.Amount())
		if e != nil {
			return nil, e
		}
	}
	fee, e := input.Subtract(output)
	if e != nil {
		return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = options.Limits.Validate(fee, metrics.Effective()); e != nil {
		return nil, e
	}
	return raw, nil
}

// StandardAuthority returns copied public authority fields. Missing authority is
// represented by nil bytes; this observation never grants signing permission.
func (c Container) StandardAuthority(index int) (public, signature []byte, err error) {
	if index < 0 || index >= len(c.inputs) {
		return nil, nil, invalid()
	}
	if e := c.ValidateStandard(); e != nil {
		return nil, nil, e
	}
	entries := c.inputs[index]
	if value, ok := entryValue(entries, []byte{8}); ok {
		witness, e := witnessValue(value)
		if e != nil {
			return nil, nil, e
		}
		return bytes.Clone(witness[1]), bytes.Clone(witness[0]), nil
	}
	public, _ = entryValue(entries, StandardPublicKeyField())
	signature, _ = entryValue(entries, StandardSignatureField())
	return bytes.Clone(public), bytes.Clone(signature), nil
}

// VerifySuppliedStandard checks every supplied public commitment and signature
// before additional authority is added. Unsigned inputs remain unsigned.
func (c Container) VerifySuppliedStandard(ctx context.Context, library *native.Library, profile network.Parameters) error {
	if ctx == nil || library == nil || !profile.Valid() {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	if e := c.ValidateStandard(); e != nil {
		return e
	}
	spent, e := c.PreviousOutputs(true)
	if e != nil {
		return e
	}
	authority, e := crypto.NewStandardAuthorization(ctx, library, profile, c.unsigned, spent)
	if e != nil {
		return e
	}
	for i := range c.inputs {
		publicBytes, signature, e := c.StandardAuthority(i)
		if e != nil {
			return e
		}
		if publicBytes == nil {
			if signature != nil {
				return failure.New(sdk.MISSING_PREVOUT)
			}
			continue
		}
		public, e := library.ImportPublicKey(ctx, publicBytes)
		if e != nil {
			return e
		}
		commitment, e := public.StandardCommitment(ctx)
		if e != nil {
			public.Close()
			return e
		}
		script := spent[i].Script()
		if len(script) != 34 || script[0] != 0x52 || script[1] != 32 || !bytes.Equal(script[2:], commitment) {
			public.Close()
			return failure.New(sdk.MISSING_PREVOUT)
		}
		if signature != nil {
			digest, e := authority.Digest(ctx, i)
			if e != nil {
				public.Close()
				return e
			}
			valid, e := public.Verify(ctx, digest, signature, []byte(crypto.StandardSignatureContext))
			public.Close()
			if e != nil {
				return e
			}
			if !valid {
				return failure.New(sdk.TRANSACTION_POLICY_REJECTED)
			}
		} else {
			public.Close()
		}
	}
	return nil
}

// StandardTransaction assembles complete supplied witness fields without invoking
// cryptography. Use FinalizeStandard to validate signatures, fees and resources.
// This method exists to retain original bytes after interrupted native work.
func (c Container) StandardTransaction(maximum int) (wire.Transaction, error) {
	if e := c.ValidateStandard(); e != nil {
		return wire.Transaction{}, e
	}
	witnesses := make([][][]byte, len(c.inputs))
	for i := range c.inputs {
		public, signature, e := c.StandardAuthority(i)
		if e != nil {
			return wire.Transaction{}, e
		}
		if len(public) != 1952 || len(signature) != 3309 {
			return wire.Transaction{}, failure.New(sdk.MISSING_PREVOUT)
		}
		witnesses[i] = [][]byte{signature, public}
	}
	raw, e := wire.Serialize(c.unsigned, witnesses, maximum)
	if e != nil {
		return wire.Transaction{}, e
	}
	return wire.Decode(raw, wire.Limits{MaximumBytes: maximum})
}

// PrepareStandard creates public PSBT handoff data with canonical stripped full
// previous transactions. It uses no native operations or private custody.
func PrepareStandard(unsigned wire.Transaction, previous []wire.Transaction, publicKeys [][]byte) (Container, error) {
	if !unsigned.Valid() || len(previous) != len(unsigned.Inputs()) || publicKeys != nil && len(publicKeys) != len(previous) {
		return Container{}, failure.New(sdk.MISSING_PREVOUT)
	}
	inputs := make([][]Entry, len(previous))
	for i, tx := range previous {
		empty := make([][][]byte, len(tx.Inputs()))
		raw, e := wire.Serialize(tx, empty, MaximumBytes)
		if e != nil {
			return Container{}, e
		}
		inputs[i] = []Entry{{Key: []byte{0}, Value: raw}}
		if publicKeys != nil && publicKeys[i] != nil {
			inputs[i] = append(inputs[i], Entry{StandardPublicKeyField(), bytes.Clone(publicKeys[i])})
		}
	}
	candidate, e := New([]Entry{{Key: []byte{0}, Value: unsigned.Raw()}}, inputs, make([][]Entry, len(unsigned.Outputs())))
	if e != nil {
		return Container{}, e
	}
	if e = candidate.ValidateStandard(); e != nil {
		return Container{}, e
	}
	if _, e = candidate.PreviousOutputs(true); e != nil {
		return Container{}, e
	}
	return candidate, nil
}
