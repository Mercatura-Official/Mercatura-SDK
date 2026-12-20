// SPDX-License-Identifier: MIT
package psbt

import (
	"bytes"
	"context"
	"encoding/binary"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// The frozen MercaWeave proprietary namespace is independent of the Standard PQ
// namespace. Every returned key is caller-owned; no private operation occurs.
func GroupNonceField() []byte {
	return append([]byte{252, 10, 'M', 'e', 'r', 'c', 'a', 'W', 'e', 'a', 'v', 'e'}, 1)
}
func GroupReferenceField() []byte { k := GroupNonceField(); k[len(k)-1] = 2; return k }
func GroupPublicKeyField() []byte { k := GroupNonceField(); k[len(k)-1] = 3; return k }
func GroupSignatureField() []byte { k := GroupNonceField(); k[len(k)-1] = 4; return k }

func groupProperty(entry Entry, input bool) (uint64, error) {
	if len(entry.Key) > 4096 || len(entry.Value) > 4194304 {
		return 0, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	kind, data, e := Field(entry.Key)
	if e != nil {
		return 0, e
	}
	if kind != 252 {
		return kind, nil
	}
	r, e := wire.NewReader(data, 4096)
	if e != nil {
		return 0, e
	}
	identifier, e := r.Blob(4096)
	if e != nil {
		return 0, e
	}
	subtype, e := r.Compact(^uint64(0))
	if e != nil {
		return 0, e
	}
	if bytes.Equal(identifier, []byte("MercaWeave")) {
		sizes := map[uint64]int{1: 32, 2: 4, 3: 1952, 4: 3309}
		size, ok := sizes[subtype]
		if !input || r.Remaining() != 0 || !ok || len(entry.Value) != size {
			return 0, invalid()
		}
	}
	if bytes.Equal(identifier, []byte("Mercatura")) && (r.Remaining() != 0 || subtype != 1 && subtype != 2) {
		return 0, invalid()
	}
	return kind, nil
}
func standardAuthorityUnchecked(entries []Entry) (public, signature []byte) {
	public, _ = entryValue(entries, StandardPublicKeyField())
	signature, _ = entryValue(entries, StandardSignatureField())
	return
}

// ValidateGrouped enforces the accepted strict coordinator map/field rules,
// canonical earlier anchors, required witness UTXOs and exact final evidence.
// The shared immutable container has an 8MiB/1000-input operational bound; Core
// coordinator ceilings are not a promise that this wallet supports larger data.
func (c Container) ValidateGrouped() error {
	if !c.valid {
		return invalid()
	}
	total := 0
	scopes := [][][]Entry{{c.globals}, c.inputs, c.outputs}
	for scope, maps := range scopes {
		for _, entries := range maps {
			unknown := 0
			for _, entry := range entries {
				kind, e := groupProperty(entry, scope == 1)
				if e != nil {
					return e
				}
				if kind >= 128 && !(scope == 0 && bytes.Equal(entry.Key, []byte{251})) {
					unknown++
				}
				if scope == 0 && kind < 128 && kind != 0 || scope == 2 && kind < 128 || scope == 1 && kind < 128 && kind != 0 && kind != 1 && kind != 3 && kind != 7 && kind != 8 {
					return invalid()
				}
			}
			if unknown > 256 {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			total += unknown
			if total > 32768 {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
		}
	}
	spent, e := c.PreviousOutputs(true)
	if e != nil {
		return e
	}
	anchors := map[int][]Entry{}
	keys := map[string]bool{}
	for i, entries := range c.inputs {
		for _, entry := range entries {
			kind, data, e := Field(entry.Key)
			if e != nil {
				return e
			}
			if (kind == 0 || kind == 1 || kind == 3 || kind == 7 || kind == 8) && len(data) != 0 {
				return invalid()
			}
		}
		if _, ok := entryValue(entries, []byte{1}); !ok {
			return failure.New(sdk.MISSING_PREVOUT)
		}
		if value, ok := entryValue(entries, []byte{3}); ok && !bytes.Equal(value, make([]byte, 4)) {
			return invalid()
		}
		if value, ok := entryValue(entries, []byte{7}); ok && len(value) != 0 {
			return invalid()
		}
		script := spent[i].Script()
		if len(script) != 34 || script[1] != 32 || script[0] != 0x52 && script[0] != 0x53 {
			return failure.New(sdk.MISSING_PREVOUT)
		}
		public, signature := standardAuthorityUnchecked(entries)
		var expected [][]byte
		complete := false
		if script[0] == 0x52 {
			for _, key := range [][]byte{GroupNonceField(), GroupReferenceField(), GroupPublicKeyField(), GroupSignatureField()} {
				if _, ok := entryValue(entries, key); ok {
					return invalid()
				}
			}
			if len(public) != 1952 {
				return invalid()
			}
			expected = [][]byte{signature, public}
			complete = len(signature) == 3309
		} else {
			nonce, ok := entryValue(entries, GroupNonceField())
			if !ok || public != nil || signature != nil {
				return invalid()
			}
			key, isAnchor := entryValue(entries, GroupPublicKeyField())
			reference, hasReference := entryValue(entries, GroupReferenceField())
			groupSignature, hasSignature := entryValue(entries, GroupSignatureField())
			if isAnchor {
				if hasReference || keys[string(key)] {
					return invalid()
				}
				keys[string(key)] = true
				anchors[i] = entries
				expected = [][]byte{groupSignature, key, nonce}
				complete = hasSignature
			} else {
				if !hasReference || hasSignature || len(reference) != 4 {
					return invalid()
				}
				anchor := binary.LittleEndian.Uint32(reference)
				if uint64(anchor) >= uint64(i) || anchors[int(anchor)] == nil {
					return invalid()
				}
				_, complete = entryValue(anchors[int(anchor)], GroupSignatureField())
				expected = [][]byte{nonce, reference}
			}
		}
		if value, ok := entryValue(entries, []byte{8}); ok {
			w, e := witnessValue(value)
			if e != nil {
				return e
			}
			if !complete || len(w) != len(expected) {
				return invalid()
			}
			for j := range w {
				if !bytes.Equal(w[j], expected[j]) {
					return invalid()
				}
			}
		}
	}
	return nil
}

// PrepareGrouped creates canonical public PSBT metadata from complete previous
// transactions. Standard public keys are required at every Standard PQ input;
// grouped positions require nil Standard keys. No native/private work occurs.
func PrepareGrouped(transaction wire.Transaction, previous []wire.Transaction, members []mercaweave.Member, standardPublicKeys [][]byte) (Container, error) {
	if !transaction.Valid() || len(previous) != len(transaction.Inputs()) || len(standardPublicKeys) != len(previous) {
		return Container{}, invalid()
	}
	byIndex := map[uint32]mercaweave.Member{}
	for _, member := range members {
		i := member.InputIndex()
		if uint64(i) >= uint64(len(previous)) {
			return Container{}, invalid()
		}
		if _, ok := byIndex[i]; ok {
			return Container{}, invalid()
		}
		byIndex[i] = member
	}
	inputs := make([][]Entry, len(previous))
	anchors := map[string]uint32{}
	for i, past := range previous {
		point := transaction.Inputs()[i].Outpoint()
		if !past.Valid() || past.ID() != point.Transaction || uint64(point.Index) >= uint64(len(past.Outputs())) {
			return Container{}, failure.New(sdk.MISSING_PREVOUT)
		}
		out := past.Outputs()[point.Index]
		value := binary.LittleEndian.AppendUint64(nil, uint64(out.Amount().Units()))
		value = append(value, wire.Compact(uint64(len(out.Script())))...)
		value = append(value, out.Script()...)
		// Strip witnesses from previous transactions exactly as the accepted
		// portable producer does; full previous-output identity remains checked.
		stripped, e := wire.Serialize(past, make([][][]byte, len(past.Inputs())), MaximumBytes)
		if e != nil {
			return Container{}, e
		}
		entries := []Entry{{[]byte{0}, stripped}, {[]byte{1}, value}}
		if member, grouped := byIndex[uint32(i)]; grouped {
			if standardPublicKeys[i] != nil {
				return Container{}, invalid()
			}
			key := member.PublicKey()
			entries = append(entries, Entry{GroupNonceField(), member.Nonce()})
			if anchor, ok := anchors[string(key)]; ok {
				entries = append(entries, Entry{GroupReferenceField(), binary.LittleEndian.AppendUint32(nil, anchor)})
			} else {
				anchors[string(key)] = uint32(i)
				entries = append(entries, Entry{GroupPublicKeyField(), key})
			}
		} else {
			if len(standardPublicKeys[i]) != 1952 {
				return Container{}, invalid()
			}
			entries = append(entries, Entry{StandardPublicKeyField(), standardPublicKeys[i]})
		}
		inputs[i] = entries
	}
	c, e := New([]Entry{{[]byte{0}, transaction.Raw()}}, inputs, make([][]Entry, len(transaction.Outputs())))
	if e != nil {
		return Container{}, e
	}
	if e = c.ValidateGrouped(); e != nil {
		return Container{}, e
	}
	return c, nil
}

// PreparedGrouped independently validates all commitments and reconstructs the
// exact original transaction and canonical manifest before public inspection.
func (c Container) PreparedGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, resources wire.TransactionResources) (mercaweave.Prepared, error) {
	var zero mercaweave.Prepared
	if e := c.ValidateGrouped(); e != nil {
		return zero, e
	}
	spent, e := c.PreviousOutputs(true)
	if e != nil {
		return zero, e
	}
	var members []mercaweave.Member
	anchors := map[uint32][]byte{}
	for i, entries := range c.inputs {
		if spent[i].Script()[0] != 0x53 {
			continue
		}
		key, isAnchor := entryValue(entries, GroupPublicKeyField())
		if isAnchor {
			anchors[uint32(i)] = key
		} else {
			reference, _ := entryValue(entries, GroupReferenceField())
			key = anchors[binary.LittleEndian.Uint32(reference)]
		}
		nonce, _ := entryValue(entries, GroupNonceField())
		member, e := mercaweave.NewMember(uint32(i), key, nonce)
		if e != nil {
			return zero, e
		}
		members = append(members, member)
	}
	recipients := make([]wire.Recipient, len(c.unsigned.Outputs()))
	for i, out := range c.unsigned.Outputs() {
		script, e := addresses.NewScriptPubKey(out.Script())
		if e != nil {
			return zero, e
		}
		address, e := script.Address(profile)
		if e != nil {
			return zero, e
		}
		recipients[i], e = wire.NewRecipient(address, out.Amount())
		if e != nil {
			return zero, e
		}
	}
	p, e := mercaweave.Construct(ctx, library, profile, c.unsigned.Inputs(), recipients, spent, members, mercaweave.ConstructOptions{CandidateHeight: candidateHeight, Locktime: c.unsigned.Locktime(), Resources: resources})
	if e != nil {
		return zero, e
	}
	if !bytes.Equal(p.Transaction().Raw(), c.unsigned.Raw()) {
		return zero, invalid()
	}
	for _, g := range p.Groups() {
		for _, m := range g.Members() {
			entries := c.inputs[m.InputIndex()]
			if m.InputIndex() == g.Anchor() {
				key, _ := entryValue(entries, GroupPublicKeyField())
				if !bytes.Equal(key, g.PublicKey()) {
					return zero, invalid()
				}
			} else {
				ref, _ := entryValue(entries, GroupReferenceField())
				if !bytes.Equal(ref, binary.LittleEndian.AppendUint32(nil, g.Anchor())) {
					return zero, invalid()
				}
			}
		}
	}
	return p, nil
}

// GroupInspection holds independently verified supplied signatures; false
// completeness retains unsigned inputs. Placeholder witnesses are public shape
// evidence only and cannot finalize until every completeness bit is true.
type GroupInspection struct {
	prepared  mercaweave.Prepared
	complete  []bool
	witnesses [][][]byte
}

func (v GroupInspection) Prepared() mercaweave.Prepared { return v.prepared }
func (v GroupInspection) Complete() []bool              { return append([]bool(nil), v.complete...) }
func (v GroupInspection) Witnesses() [][][]byte {
	out := make([][][]byte, len(v.witnesses))
	for i, w := range v.witnesses {
		out[i] = make([][]byte, len(w))
		for j, b := range w {
			out[i][j] = bytes.Clone(b)
		}
	}
	return out
}

func (c Container) InspectGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, resources wire.TransactionResources) (GroupInspection, error) {
	var zero GroupInspection
	prepared, e := c.PreparedGrouped(ctx, library, profile, candidateHeight, resources)
	if e != nil {
		return zero, e
	}
	digests, e := crypto.GroupedDigests(ctx, library, prepared)
	if e != nil {
		return zero, e
	}
	result := GroupInspection{prepared, make([]bool, len(c.inputs)), make([][][]byte, len(c.inputs))}
	for i, g := range prepared.Groups() {
		signature, present := entryValue(c.inputs[g.Anchor()], GroupSignatureField())
		if present {
			public, e := library.ImportPublicKey(ctx, g.PublicKey())
			if e != nil {
				return zero, e
			}
			valid, e := public.Verify(ctx, digests.Authorization()[i], signature, []byte(crypto.GroupSignatureContext))
			public.Close()
			if e != nil {
				return zero, e
			}
			if !valid {
				return zero, failure.New(sdk.TRANSACTION_POLICY_REJECTED)
			}
		} else {
			signature = make([]byte, 3309)
		}
		for _, m := range g.Members() {
			index := m.InputIndex()
			result.complete[index] = present
			if index == g.Anchor() {
				result.witnesses[index] = [][]byte{bytes.Clone(signature), g.PublicKey(), m.Nonce()}
			} else {
				result.witnesses[index] = [][]byte{m.Nonce(), binary.LittleEndian.AppendUint32(nil, g.Anchor())}
			}
		}
	}
	spent := prepared.PreviousOutputs()
	authority, e := crypto.NewStandardAuthorization(ctx, library, profile, c.unsigned, spent)
	if e != nil {
		return zero, e
	}
	for i, entries := range c.inputs {
		if spent[i].Script()[0] != 0x52 {
			continue
		}
		publicBytes, signature := standardAuthorityUnchecked(entries)
		public, e := library.ImportPublicKey(ctx, publicBytes)
		if e != nil {
			return zero, e
		}
		commitment, e := public.StandardCommitment(ctx)
		if e != nil {
			public.Close()
			return zero, e
		}
		if !bytes.Equal(commitment, spent[i].Script()[2:]) {
			public.Close()
			return zero, failure.New(sdk.MISSING_PREVOUT)
		}
		present := signature != nil
		if present {
			digest, e := authority.Digest(ctx, i)
			if e != nil {
				public.Close()
				return zero, e
			}
			valid, e := public.Verify(ctx, digest, signature, []byte(crypto.StandardSignatureContext))
			if e != nil {
				public.Close()
				return zero, e
			}
			if !valid {
				public.Close()
				return zero, failure.New(sdk.TRANSACTION_POLICY_REJECTED)
			}
		} else {
			signature = make([]byte, 3309)
		}
		public.Close()
		result.complete[i] = present
		result.witnesses[i] = [][]byte{bytes.Clone(signature), bytes.Clone(publicBytes)}
	}
	return result, nil
}

// WithGroupSignature adds original public evidence at an anchor. Conflicts never
// overwrite earlier evidence; callers inspect before adding private authority.
func (c Container) WithGroupSignature(anchor int, signature []byte) (Container, error) {
	if len(signature) != 3309 {
		return Container{}, invalid()
	}
	candidate, e := c.WithInputFields(anchor, []Entry{{GroupSignatureField(), signature}})
	if e != nil {
		return Container{}, e
	}
	if e = candidate.ValidateGrouped(); e != nil {
		return Container{}, e
	}
	return candidate, nil
}
func (c Container) WithGroupedStandardSignature(index int, public, signature []byte) (Container, error) {
	if len(public) != 1952 || len(signature) != 3309 {
		return Container{}, invalid()
	}
	candidate, e := c.WithInputFields(index, []Entry{{StandardPublicKeyField(), public}, {StandardSignatureField(), signature}})
	if e != nil {
		return Container{}, e
	}
	if e = candidate.ValidateGrouped(); e != nil {
		return Container{}, e
	}
	return candidate, nil
}

// GroupedStandardAuthority exposes copied Standard PQ evidence within a strict
// mixed container, including containers carrying completed group final witnesses.
func (c Container) GroupedStandardAuthority(index int) (public, signature []byte, err error) {
	if index < 0 || index >= len(c.inputs) {
		return nil, nil, invalid()
	}
	if e := c.ValidateGrouped(); e != nil {
		return nil, nil, e
	}
	public, signature = standardAuthorityUnchecked(c.inputs[index])
	return bytes.Clone(public), bytes.Clone(signature), nil
}

// GroupedTransaction assembles complete public evidence without verifying
// signatures, fees or chain eligibility. Financial callers must independently
// finalize/verify it; assembling bytes grants no spending/submission authority.
func (c Container) GroupedTransaction(maximumBytes int) (wire.Transaction, error) {
	if e := c.ValidateGrouped(); e != nil {
		return wire.Transaction{}, e
	}
	spent, e := c.PreviousOutputs(true)
	if e != nil {
		return wire.Transaction{}, e
	}
	witnesses := make([][][]byte, len(c.inputs))
	for i, entries := range c.inputs {
		if spent[i].Script()[0] == 0x52 {
			public, signature := standardAuthorityUnchecked(entries)
			if len(signature) != 3309 {
				return wire.Transaction{}, failure.New(sdk.MISSING_PREVOUT)
			}
			witnesses[i] = [][]byte{signature, public}
		} else {
			nonce, _ := entryValue(entries, GroupNonceField())
			public, anchor := entryValue(entries, GroupPublicKeyField())
			if anchor {
				signature, ok := entryValue(entries, GroupSignatureField())
				if !ok {
					return wire.Transaction{}, failure.New(sdk.MISSING_PREVOUT)
				}
				witnesses[i] = [][]byte{signature, public, nonce}
			} else {
				ref, _ := entryValue(entries, GroupReferenceField())
				if _, ok := entryValue(c.inputs[binary.LittleEndian.Uint32(ref)], GroupSignatureField()); !ok {
					return wire.Transaction{}, failure.New(sdk.MISSING_PREVOUT)
				}
				witnesses[i] = [][]byte{nonce, ref}
			}
		}
	}
	raw, e := wire.Serialize(c.unsigned, witnesses, maximumBytes)
	if e != nil {
		return wire.Transaction{}, e
	}
	return wire.Decode(raw, wire.Limits{MaximumBytes: maximumBytes})
}

// FinalizeGrouped verifies full previous transactions, every native signature,
// exact accounting and configured resources. It performs no signing or broadcast.
func (c Container) FinalizeGrouped(ctx context.Context, library *native.Library, profile network.Parameters, candidateHeight int64, options FinalizeOptions) ([]byte, error) {
	if !options.Limits.Valid() {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	inspection, e := c.InspectGrouped(ctx, library, profile, candidateHeight, options.Resources)
	if e != nil {
		return nil, e
	}
	for _, complete := range inspection.complete {
		if !complete {
			return nil, failure.New(sdk.MISSING_PREVOUT)
		}
	}
	raw, e := wire.Serialize(c.unsigned, inspection.witnesses, int(options.Resources.Options().MaximumBytes))
	if e != nil {
		return nil, e
	}
	valid, e := crypto.VerifyGrouped(ctx, library, inspection.prepared, raw)
	if e != nil {
		return nil, e
	}
	if !valid {
		return nil, failure.New(sdk.TRANSACTION_POLICY_REJECTED)
	}
	var input, output amounts.Amount
	for _, v := range inspection.prepared.PreviousOutputs() {
		input, e = input.Add(v.Amount())
		if e != nil {
			return nil, e
		}
	}
	for _, v := range c.unsigned.Outputs() {
		output, e = output.Add(v.Amount())
		if e != nil {
			return nil, e
		}
	}
	fee, e := input.Subtract(output)
	if e != nil {
		return nil, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = options.Limits.Validate(fee, inspection.prepared.EstimatedSignedMetrics().Effective()); e != nil {
		return nil, e
	}
	return raw, nil
}
