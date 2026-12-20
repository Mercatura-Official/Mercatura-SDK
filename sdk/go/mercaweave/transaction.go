// SPDX-License-Identifier: MIT
// Package mercaweave provides the established public MercaWeave transaction
// format. Parsing or construction establishes no custody or spending authority.
package mercaweave

import (
	"bytes"
	"context"
	"encoding/binary"
	"sort"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

const (
	MaximumGroupedInputs = 4096
	MaximumGroups        = 256
	MaximumGroupMembers  = 1024
)

// Member is an immutable input/key/nonce assignment. Zero is invalid; all byte
// arguments and returned slices are copied. A public assignment is not ownership.
type Member struct {
	index         uint32
	public, nonce []byte
}

func NewMember(index uint32, public, nonce []byte) (Member, error) {
	if index >= MaximumGroupedInputs || len(public) != native.PublicKeyBytes || len(nonce) != 32 {
		return Member{}, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	return Member{index, bytes.Clone(public), bytes.Clone(nonce)}, nil
}
func (m Member) InputIndex() uint32 { return m.index }
func (m Member) PublicKey() []byte  { return bytes.Clone(m.public) }
func (m Member) Nonce() []byte      { return bytes.Clone(m.nonce) }
func (m Member) valid() bool {
	return m.index < MaximumGroupedInputs && len(m.public) == native.PublicKeyBytes && len(m.nonce) == 32
}

// AuthorizationGroup is an immutable ordered group, whose anchor is its first
// member. NewAuthorizationGroup validates format, not previous-output provenance.
type AuthorizationGroup struct {
	anchor  uint32
	public  []byte
	members []Member
}

func NewAuthorizationGroup(anchor uint32, public []byte, members []Member) (AuthorizationGroup, error) {
	if anchor >= MaximumGroupedInputs || len(public) != native.PublicKeyBytes || len(members) < 1 || len(members) > MaximumGroupMembers {
		return AuthorizationGroup{}, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	for i, m := range members {
		if !m.valid() || !bytes.Equal(m.public, public) || i == 0 && m.index != anchor || i > 0 && m.index <= members[i-1].index {
			return AuthorizationGroup{}, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
	}
	return AuthorizationGroup{anchor, bytes.Clone(public), append([]Member(nil), members...)}, nil
}
func (g AuthorizationGroup) Anchor() uint32    { return g.anchor }
func (g AuthorizationGroup) PublicKey() []byte { return bytes.Clone(g.public) }
func (g AuthorizationGroup) Members() []Member { return append([]Member(nil), g.members...) }

// Manifest encodes the frozen canonical Core manifest. It rejects duplicate
// assignments and keys; its bounded sort is over one transaction, never history.
func Manifest(groups []AuthorizationGroup) ([]byte, error) {
	if len(groups) < 1 || len(groups) > MaximumGroups {
		return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	indexes := make(map[uint32]bool)
	keys := make(map[string]bool)
	raw := wire.Compact(uint64(len(groups)))
	for i, g := range groups {
		if _, e := NewAuthorizationGroup(g.anchor, g.public, g.members); e != nil {
			return nil, e
		}
		if i > 0 && g.anchor <= groups[i-1].anchor || keys[string(g.public)] {
			return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		keys[string(g.public)] = true
		raw = binary.LittleEndian.AppendUint32(raw, g.anchor)
		raw = append(raw, g.public...)
		raw = append(raw, wire.Compact(uint64(len(g.members)))...)
		for _, m := range g.members {
			if indexes[m.index] || len(indexes) >= MaximumGroupedInputs {
				return nil, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			indexes[m.index] = true
			raw = binary.LittleEndian.AppendUint32(raw, m.index)
			raw = append(raw, m.nonce...)
		}
	}
	return raw, nil
}

// Prepared is immutable public transaction context. Native commitment matching
// is checked at construction; the supplied prevouts still require independent
// provenance/unspentness checks at a financial boundary. Zero is invalid.
type Prepared struct {
	valid       bool
	profile     network.Parameters
	transaction wire.Transaction
	recipients  []int
	change      *int
	metrics     amounts.FeeSize
	cost        int64
	groups      []AuthorizationGroup
	spent       []wire.SpentOutput
	height      int64
	resources   wire.TransactionResources
}

func (p Prepared) Valid() bool                   { return p.valid }
func (p Prepared) Network() network.Parameters   { return p.profile }
func (p Prepared) Transaction() wire.Transaction { return p.transaction }
func (p Prepared) RecipientIndexes() []int       { return append([]int(nil), p.recipients...) }
func (p Prepared) ChangeIndex() *int {
	if p.change == nil {
		return nil
	}
	i := *p.change
	return &i
}
func (p Prepared) EstimatedSignedMetrics() amounts.FeeSize { return p.metrics }
func (p Prepared) VerificationCost() int64                 { return p.cost }
func (p Prepared) Groups() []AuthorizationGroup {
	return append([]AuthorizationGroup(nil), p.groups...)
}
func (p Prepared) PreviousOutputs() []wire.SpentOutput {
	return append([]wire.SpentOutput(nil), p.spent...)
}
func (p Prepared) CandidateHeight() int64               { return p.height }
func (p Prepared) Resources() wire.TransactionResources { return p.resources }

type ConstructOptions struct {
	CandidateHeight int64
	Change          *wire.Recipient
	ChangePosition  *int
	Locktime        uint32
	Resources       wire.TransactionResources
}

// Construct validates bounded native v2/v3 inputs and exact ordered recipients,
// groups by actual equal public keys, and checks every v3 commitment. It performs
// public native work only and requires explicit candidate-height activation.
func Construct(ctx context.Context, library *native.Library, profile network.Parameters, inputs []wire.Input, recipients []wire.Recipient, spent []wire.SpentOutput, members []Member, options ConstructOptions) (Prepared, error) {
	var zero Prepared
	limits := options.Resources.Options()
	if ctx == nil || library == nil || !profile.Valid() || options.CandidateHeight < 0 || options.CandidateHeight > 2147483647 {
		return zero, failure.New(sdk.INVALID_PARAMETER)
	}
	active, e := profile.Activation("mercaweave", options.CandidateHeight)
	if e != nil {
		return zero, e
	}
	if !active {
		return zero, failure.New(sdk.CAPABILITY_UNAVAILABLE)
	}
	if len(inputs) < 1 || int64(len(inputs)) > limits.MaximumInputs || len(recipients) < 1 || len(spent) != len(inputs) || len(members) < 1 || len(members) > min(MaximumGroupedInputs, len(inputs)) || options.Change == nil && options.ChangePosition != nil {
		return zero, failure.New(sdk.INVALID_PARAMETER)
	}
	positions := make(map[uint32]Member, len(members))
	ordered := append([]Member(nil), members...)
	for _, m := range ordered {
		if !m.valid() || int(m.index) >= len(inputs) {
			return zero, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		if _, found := positions[m.index]; found {
			return zero, failure.New(sdk.MISSING_PREVOUT)
		}
		positions[m.index] = m
	}
	for i, input := range inputs {
		script := spent[i].Script()
		_, grouped := positions[uint32(i)]
		if input.Coinbase() || len(input.ScriptSig()) != 0 || len(input.Witness()) != 0 || spent[i].Outpoint() != input.Outpoint() || len(script) != 34 || script[1] != 32 || script[0] != 0x52 && script[0] != 0x53 || grouped != (script[0] == 0x53) {
			return zero, failure.New(sdk.MISSING_PREVOUT)
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].index < ordered[j].index })
	byKey := make(map[string]int)
	groups := make([]AuthorizationGroup, 0)
	for _, m := range ordered {
		key := string(m.public)
		index, found := byKey[key]
		if !found {
			if len(groups) >= MaximumGroups {
				return zero, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			index = len(groups)
			byKey[key] = index
			groups = append(groups, AuthorizationGroup{m.index, bytes.Clone(m.public), nil})
		}
		groups[index].members = append(groups[index].members, m)
		if len(groups[index].members) > MaximumGroupMembers {
			return zero, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	if _, e = Manifest(groups); e != nil {
		return zero, e
	}
	outputs := append([]wire.Recipient(nil), recipients...)
	var change *int
	if options.Change != nil {
		index := len(outputs)
		if options.ChangePosition != nil {
			index = *options.ChangePosition
		}
		if index < 0 || index > len(outputs) {
			return zero, failure.New(sdk.INVALID_PARAMETER)
		}
		outputs = append(outputs, wire.Recipient{})
		copy(outputs[index+1:], outputs[index:])
		outputs[index] = *options.Change
		change = &index
	}
	if int64(len(outputs)) > limits.MaximumOutputs {
		return zero, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	transaction, e := wire.Unsigned(profile, inputs, outputs, options.Locktime)
	if e != nil {
		return zero, e
	}
	pqCount := int64(len(inputs) - len(members))
	cost, e := amounts.AuthorizationCost(pqCount, int64(len(groups)), int64(len(members)))
	if e != nil {
		return zero, e
	}
	witness, e := amounts.AuthorizationWitnessSize(pqCount, int64(len(groups)), int64(len(members)))
	if e != nil {
		return zero, e
	}
	base := transaction.Metrics().Serialized()
	metrics, e := amounts.NewFeeSize(base+2+witness, base, cost, 20)
	if e != nil {
		return zero, e
	}
	if e = options.Resources.Validate(metrics, cost); e != nil {
		return zero, e
	}
	inValues := make([]amounts.Amount, len(spent))
	outValues := make([]amounts.Amount, len(outputs))
	for i, v := range spent {
		inValues[i] = v.Amount()
	}
	for i, v := range outputs {
		outValues[i] = v.Amount()
	}
	inputTotal, e := amounts.CheckedTotal(inValues, 1000)
	if e != nil {
		return zero, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	outputTotal, e := amounts.CheckedTotal(outValues, 1000)
	if e != nil || outputTotal.Units() > inputTotal.Units() {
		return zero, failure.New(sdk.INVALID_TRANSACTION_BALANCE)
	}
	genesis, e := native.GenesisFromNetwork(profile)
	if e != nil {
		return zero, e
	}
	for _, g := range groups {
		public, e := library.ImportPublicKey(ctx, g.public)
		if e != nil {
			return zero, e
		}
		for _, m := range g.members {
			commitment, err := public.MercaWeaveCommitment(ctx, genesis, m.nonce)
			if err != nil {
				public.Close()
				return zero, err
			}
			if !bytes.Equal(commitment, spent[m.index].Script()[2:]) {
				public.Close()
				return zero, failure.New(sdk.MISSING_PREVOUT)
			}
		}
		if e = public.Close(); e != nil {
			return zero, e
		}
	}
	indexes := make([]int, 0, len(recipients))
	for i := range outputs {
		if change == nil || i != *change {
			indexes = append(indexes, i)
		}
	}
	return Prepared{true, profile, transaction, indexes, change, metrics, cost, groups, append([]wire.SpentOutput(nil), spent...), options.CandidateHeight, options.Resources}, nil
}

// AttachSignatures assembles copied public witness bytes only after every group
// and Standard PQ witness is available. It does not verify or grant authority.
func AttachSignatures(prepared Prepared, signatures [][]byte, standard [][][]byte) ([]byte, error) {
	if !prepared.Valid() || len(signatures) != len(prepared.groups) || standard != nil && len(standard) != len(prepared.transaction.Inputs()) {
		return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	witnesses := make([][][]byte, len(prepared.transaction.Inputs()))
	for i, witness := range standard {
		if witness == nil {
			continue
		}
		if len(witness) != 2 || len(witness[0]) != native.SignatureBytes || len(witness[1]) != native.PublicKeyBytes {
			return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		witnesses[i] = [][]byte{bytes.Clone(witness[0]), bytes.Clone(witness[1])}
	}
	for i, g := range prepared.groups {
		if len(signatures[i]) != native.SignatureBytes {
			return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
		}
		for _, m := range g.members {
			if witnesses[m.index] != nil {
				return nil, failure.New(sdk.INVALID_RESPONSE_FIELD)
			}
			if m.index == g.anchor {
				witnesses[m.index] = [][]byte{bytes.Clone(signatures[i]), bytes.Clone(g.public), bytes.Clone(m.nonce)}
			} else {
				witnesses[m.index] = [][]byte{bytes.Clone(m.nonce), binary.LittleEndian.AppendUint32(nil, g.anchor)}
			}
		}
	}
	for _, witness := range witnesses {
		if witness == nil {
			return nil, failure.New(sdk.CAPABILITY_UNAVAILABLE)
		}
	}
	return wire.Serialize(prepared.transaction, witnesses, int(prepared.resources.Options().MaximumBytes))
}
