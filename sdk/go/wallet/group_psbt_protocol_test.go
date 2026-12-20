// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	crypt "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func preparedGroupPSBT(t *testing.T, g *GroupManager, provider BlockchainProvider, p GroupFundingPreview) psbt.Container {
	t.Helper()
	ctx := context.Background()
	previous := make([]wire.Transaction, len(p.spent))
	publics := make([][]byte, len(p.spent))
	var members []mercaweave.Member
	for _, group := range p.prepared.grouped.Groups() {
		members = append(members, group.Members()...)
	}
	for i, v := range p.spent {
		evidence, e := provider.PreviousOutput(ctx, v.Outpoint(), nil)
		if e != nil {
			t.Fatal(e)
		}
		previous[i] = evidence.Transaction
		if v.Script()[0] == 0x52 {
			row := p.selection.outputs[i]
			e = g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
				return g.wallet.withOwnedStandardKey(ctx, use, row.Observation.address, v.Script(), func(ctx context.Context, _ *native.SecretKey, pub *native.PublicKey) error {
					var e error
					publics[i], e = pub.Export(ctx)
					return e
				})
			})
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	c, e := psbt.PrepareGrouped(p.prepared.Transaction(), previous, members, publics)
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func TestNativeGroupedPSBTCanonicalPartialSignaturesFinalizationAndUnknownFields(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t)
	ctx := context.Background()
	container := preparedGroupPSBT(t, g, provider, preview)
	container, e := container.WithInputFields(0, []psbt.Entry{{Key: []byte{252, 1, 'x', 1}, Value: []byte("owned preserved application metadata")}})
	if e != nil {
		t.Fatal(e)
	}
	inspection, e := container.InspectGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	for _, complete := range inspection.Complete() {
		if complete {
			t.Fatal("unsigned PSBT claims completed authority")
		}
	}
	if _, e = container.FinalizeGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, psbt.FinalizeOptions{Limits: preview.limits, Resources: preview.resources}); !errors.Is(e, sdk.MISSING_PREVOUT) {
		t.Fatal("incomplete finalization", e)
	}
	digests, e := crypt.GroupedDigests(ctx, g.library, preview.prepared.grouped)
	if e != nil {
		t.Fatal(e)
	}
	var groupSignature []byte
	group, found, e := g.store.lookup(ctx, preview.selection.groups[0].group)
	if e != nil || !found {
		t.Fatal(e)
	}
	e = g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return g.withOwnedGroupKey(ctx, use, group, func(ctx context.Context, _ *native.MasterSeed, secret *native.SecretKey, _ *native.PublicKey) error {
			var e error
			groupSignature, e = secret.Sign(ctx, digests.Authorization()[0], []byte(crypt.GroupSignatureContext))
			return e
		})
	})
	if e != nil {
		t.Fatal(e)
	}
	partial, e := container.WithGroupSignature(0, groupSignature)
	if e != nil {
		t.Fatal(e)
	}
	inspection, e = partial.InspectGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	complete := inspection.Complete()
	if !complete[0] || complete[1] || !complete[2] {
		t.Fatal("group signature did not cover exact members", complete)
	}
	authority, e := crypt.NewStandardAuthorization(ctx, g.library, g.database.state.identity.Network(), preview.prepared.Transaction(), preview.spent)
	if e != nil {
		t.Fatal(e)
	}
	digest, e := authority.Digest(ctx, 1)
	if e != nil {
		t.Fatal(e)
	}
	var signature, public []byte
	e = g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return g.wallet.withOwnedStandardKey(ctx, use, preview.selection.outputs[1].Observation.address, preview.spent[1].Script(), func(ctx context.Context, secret *native.SecretKey, pub *native.PublicKey) error {
			var e error
			public, e = pub.Export(ctx)
			if e != nil {
				return e
			}
			signature, e = secret.Sign(ctx, digest, []byte(crypt.StandardSignatureContext))
			return e
		})
	})
	if e != nil {
		t.Fatal(e)
	}
	other, e := container.WithGroupedStandardSignature(1, public, signature)
	if e != nil {
		t.Fatal(e)
	}
	merged, e := partial.Merge(other)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := merged.FinalizeGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, psbt.FinalizeOptions{Limits: preview.limits, Resources: preview.resources})
	if e != nil {
		t.Fatal(e)
	}
	if valid, e := crypt.VerifyGrouped(ctx, g.library, preview.prepared.grouped, raw); e != nil || !valid {
		t.Fatal("native mixed signatures", e)
	}
	if _, e = VerifyGroupedFees(preview, raw); e != nil {
		t.Fatal(e)
	}
	encoded, e := merged.Bytes()
	if e != nil {
		t.Fatal(e)
	}
	reopened, e := psbt.ParseBytes(encoded)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(encoded, []byte("owned preserved application metadata")) {
		t.Fatal("unknown field lost")
	}
	if final, e := reopened.FinalizeGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, psbt.FinalizeOptions{Limits: preview.limits, Resources: preview.resources}); e != nil || !bytes.Equal(final, raw) {
		t.Fatal("portable original bytes changed", e)
	}
	changed := bytes.Clone(groupSignature)
	changed[0] ^= 1
	if _, e = partial.WithGroupSignature(0, changed); e == nil {
		t.Fatal("signature conflict overwritten")
	}
	if _, e = container.WithGroupSignature(2, groupSignature); e == nil {
		t.Fatal("member became anchor")
	}
	inputs := container.Inputs()
	for i, entry := range inputs[2] {
		if bytes.Equal(entry.Key, psbt.GroupReferenceField()) {
			inputs[2][i].Value = binary.LittleEndian.AppendUint32(nil, 2)
		}
	}
	bad, e := psbt.New(container.Global(), inputs, container.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if e = bad.ValidateGrouped(); e == nil {
		t.Fatal("self/forward group anchor accepted")
	}
	inputs = container.Inputs()
	inputs[0] = append(inputs[0], psbt.Entry{Key: []byte{8}, Value: []byte{0}})
	bad, e = psbt.New(container.Global(), inputs, container.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if e = bad.ValidateGrouped(); e == nil {
		t.Fatal("conflicting final witness")
	}
	inputs = container.Inputs()
	inputs[0] = append(inputs[0], psbt.Entry{Key: append(psbt.GroupNonceField(), 0), Value: make([]byte, 32)})
	bad, e = psbt.New(container.Global(), inputs, container.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if e = bad.ValidateGrouped(); e == nil {
		t.Fatal("noncanonical known namespace")
	}
}
