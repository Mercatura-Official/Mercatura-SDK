// SPDX-License-Identifier: MIT
package crypto

import (
	"bytes"
	"context"
	"encoding/binary"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// StandardSignatureContext is the frozen ML-DSA-65 transaction context. No NUL
// terminator or implicit prehash is appended by the SDK.
const StandardSignatureContext = "Mercatura/PQAuth/v1"

// StandardAuthorization caches the five public component commitments using the
// existing native PQH384 engine. It contains no secret or financial authority.
// Close belongs to the borrowed native Library owner; zero is invalid.
type StandardAuthorization struct {
	library  *native.Library
	prefix   []byte
	standard []bool
}

func nativeScript(script []byte) bool {
	return len(script) == 34 && (script[0] == 0x52 || script[0] == 0x53) && script[1] == 32
}

// NewStandardAuthorization validates exact ordered prevout identities and native
// scripts. Supplied prevouts are context, not proof that an output is unspent.
// Financial controllers must independently verify provenance and authorization.
func NewStandardAuthorization(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput) (*StandardAuthorization, error) {
	if ctx == nil || library == nil || !profile.Valid() || !transaction.Valid() || transaction.Version() != 2 {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	inputs, outputs := transaction.Inputs(), transaction.Outputs()
	if len(inputs) < 1 || len(inputs) > 1000 || len(outputs) < 1 || len(outputs) > 1000 {
		return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	if len(spent) != len(inputs) {
		return nil, failure.New(sdk.MISSING_PREVOUT)
	}
	if e := library.ValidateProtocolContext(ctx, 4, []byte(StandardSignatureContext)); e != nil {
		return nil, e
	}
	var parts [5][]byte
	standard := make([]bool, len(inputs))
	for i, input := range inputs {
		output := spent[i]
		script := output.Script()
		if input.Coinbase() || len(input.ScriptSig()) != 0 || output.Outpoint() != input.Outpoint() || !nativeScript(script) {
			return nil, failure.New(sdk.MISSING_PREVOUT)
		}
		standard[i] = script[0] == 0x52
		parts[0] = append(parts[0], input.Outpoint().Transaction.WireBytes()...)
		parts[0] = binary.LittleEndian.AppendUint32(parts[0], input.Outpoint().Index)
		parts[1] = binary.LittleEndian.AppendUint64(parts[1], uint64(output.Amount().Units()))
		parts[2] = append(parts[2], wire.Compact(uint64(len(script)))...)
		parts[2] = append(parts[2], script...)
		parts[3] = binary.LittleEndian.AppendUint32(parts[3], input.Sequence())
	}
	for _, output := range outputs {
		script := output.Script()
		if !nativeScript(script) {
			return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		parts[4] = binary.LittleEndian.AppendUint64(parts[4], uint64(output.Amount().Units()))
		parts[4] = append(parts[4], wire.Compact(uint64(len(script)))...)
		parts[4] = append(parts[4], script...)
	}
	payload := binary.LittleEndian.AppendUint32(nil, transaction.Version())
	payload = binary.LittleEndian.AppendUint32(payload, transaction.Locktime())
	payload = binary.LittleEndian.AppendUint64(payload, uint64(len(inputs)))
	payload = binary.LittleEndian.AppendUint64(payload, uint64(len(outputs)))
	payload = append(payload, profile.GenesisBytes()...)
	for i, part := range parts {
		domain, e := library.Domain(ctx, uint32(11+i))
		if e != nil {
			return nil, e
		}
		hash, e := library.PQH384(ctx, domain, part)
		if e != nil {
			return nil, e
		}
		if len(hash) != 48 {
			return nil, failure.New(sdk.INTERNAL_ERROR)
		}
		payload = append(payload, hash...)
	}
	if len(payload) != 296 {
		return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	return &StandardAuthorization{library, payload, standard}, nil
}
func (a *StandardAuthorization) Digest(ctx context.Context, index int) ([]byte, error) {
	if a == nil || a.library == nil || index < 0 || index >= len(a.standard) {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if !a.standard[index] {
		return nil, failure.New(sdk.MISSING_PREVOUT)
	}
	payload := binary.LittleEndian.AppendUint32(bytes.Clone(a.prefix), uint32(index))
	domain, e := a.library.Domain(ctx, 16)
	if e != nil {
		return nil, e
	}
	return a.library.PQH384(ctx, domain, payload)
}

// StandardAuthDigest calculates the frozen public transaction context. It grants
// neither trust in the prevouts nor permission to sign.
func StandardAuthDigest(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput, index int) ([]byte, error) {
	a, e := NewStandardAuthorization(ctx, library, profile, transaction, spent)
	if e != nil {
		return nil, e
	}
	return a.Digest(ctx, index)
}

// VerifyStandardInput checks one exact two-item witness and its commitment. Mixed
// transactions may call this for their Standard PQ inputs; group verification is
// a separate authorization capability. Malformed inputs return structured errors.
func VerifyStandardInput(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput, index int) (bool, error) {
	a, e := NewStandardAuthorization(ctx, library, profile, transaction, spent)
	if e != nil {
		return false, e
	}
	return a.verify(ctx, transaction, spent, index)
}
func (a *StandardAuthorization) verify(ctx context.Context, transaction wire.Transaction, spent []wire.SpentOutput, index int) (bool, error) {
	digest, e := a.Digest(ctx, index)
	if e != nil {
		return false, e
	}
	witness := transaction.Inputs()[index].Witness()
	if len(witness) != 2 || len(witness[0]) != native.SignatureBytes || len(witness[1]) != native.PublicKeyBytes {
		return false, failure.New(sdk.INVALID_SIGNATURE)
	}
	public, e := a.library.ImportPublicKey(ctx, witness[1])
	if e != nil {
		return false, e
	}
	defer public.Close()
	commitment, e := public.StandardCommitment(ctx)
	if e != nil {
		return false, e
	}
	if !bytes.Equal(spent[index].Script()[2:], commitment) {
		return false, nil
	}
	return public.Verify(ctx, digest, witness[0], []byte(StandardSignatureContext))
}

// VerifyStandardTransaction requires every input to carry Standard PQ authority.
// It verifies signatures and format, not chain eligibility or spending consent.
func VerifyStandardTransaction(ctx context.Context, library *native.Library, profile network.Parameters, transaction wire.Transaction, spent []wire.SpentOutput) (bool, error) {
	a, e := NewStandardAuthorization(ctx, library, profile, transaction, spent)
	if e != nil {
		return false, e
	}
	for i := range a.standard {
		valid, e := a.verify(ctx, transaction, spent, i)
		if e != nil || !valid {
			return false, e
		}
	}
	return true, nil
}
