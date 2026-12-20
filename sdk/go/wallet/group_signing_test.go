// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"testing"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypt "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
)

func TestIndependentGroupedSignerOneTimeMixedEvidenceAndLockedPublicInspection(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t)
	ctx := context.Background()
	signer, e := NewGroupSigner(g, provider, GroupSelectionPolicy{Strategy: "manual"}, transactions.TransactionResources{}, amounts.FeeRate{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = signer.Approve(ctx, "denied", preview, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	reservation, e := signer.Approve(ctx, "approved-mixed", preview, true)
	if e != nil {
		t.Fatal("approval", e)
	}
	if _, e = signer.Sign(ctx, reservation.Operation, reservation.Claim, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	signed, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	if e != nil {
		t.Fatal("signing", e)
	}
	if signed.State() != "SIGNED" || signed.TransactionID() != preview.prepared.Transaction().ID() || signed.EncodedFee() != preview.encodedFee {
		t.Fatal("original signed identity", signed.State())
	}
	valid, e := crypt.VerifyGrouped(ctx, g.library, preview.prepared.grouped, signed.Raw())
	if e != nil || !valid {
		t.Fatal("actual native mixed verification", e)
	}
	if _, e = signer.Sign(ctx, reservation.Operation, reservation.Claim, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("financial operation replayed", e)
	}
	artifacts, e := signer.base.signing.ArtifactPage(ctx, reservation.Operation, reservation.Claim, 0, 8)
	if e != nil || len(artifacts) != 2 {
		t.Fatal("completed signatures not independently durable", len(artifacts), e)
	}
	partial, e := psbt.ParseBytes(artifacts[0].Bytes())
	if e != nil {
		t.Fatal(e)
	}
	inspection, e := partial.InspectGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	if bits := inspection.Complete(); !bits[0] || bits[1] || !bits[2] {
		t.Fatal("first permanent partial lost grouped authorization", bits)
	}
	if e = g.wallet.Lock(); e != nil {
		t.Fatal(e)
	}
	evidence, e := signer.Evidence(ctx, reservation.Operation, reservation.Claim)
	if e != nil || !bytes.Equal(evidence.Raw(), signed.Raw()) {
		t.Fatal("locked public evidence changed", e)
	}
	submitter := &Submitter{database: g.database, store: signer.base.store}
	original, e := submitter.original(ctx, reservation.Operation, reservation.Claim)
	if e != nil || !bytes.Equal(original.raw, signed.Raw()) {
		t.Fatal("typed grouped submission authorization", e)
	}
}

func TestGroupedPartialSignatureGenerationRevocationRetainsOriginalArtifactAndClaim(t *testing.T) {
	g, provider, _, preview, _ := groupFundingFixture(t)
	ctx := context.Background()
	signer, e := NewGroupSigner(g, provider, GroupSelectionPolicy{Strategy: "manual"}, transactions.TransactionResources{}, amounts.FeeRate{})
	if e != nil {
		t.Fatal(e)
	}
	reservation, e := signer.Approve(ctx, "group-generation-revocation", preview, true)
	if e != nil {
		t.Fatal(e)
	}
	e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_group_generation AFTER INSERT ON wallet_psbt_artifacts WHEN NEW.kind='PARTIAL' BEGIN UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1; END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	returned, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	var typed *sdk.Error
	if !errors.As(e, &typed) || typed.Outcome() != m.Completed || len(returned.Raw()) != 0 {
		t.Fatal("completed partial misclassified", e)
	}
	artifacts, e := signer.base.signing.ArtifactPage(ctx, reservation.Operation, reservation.Claim, 0, 8)
	if e != nil || len(artifacts) != 1 {
		t.Fatal("group partial not retained", len(artifacts), e)
	}
	partial, e := psbt.ParseBytes(artifacts[0].Bytes())
	if e != nil {
		t.Fatal(e)
	}
	inspection, e := partial.InspectGrouped(ctx, g.library, g.database.state.identity.Network(), preview.selection.height+1, preview.resources)
	if e != nil {
		t.Fatal(e)
	}
	if bits := inspection.Complete(); !bits[0] || bits[1] || !bits[2] {
		t.Fatal("later Standard authority survived revocation", bits)
	}
	op, found, e := signer.base.store.Operation(ctx, reservation.Operation)
	if e != nil || !found || op.State != "EXTERNAL_SIGNING" {
		t.Fatal("partial reopened financial operation", op.State, e)
	}
	e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT count(*) FROM wallet_reservations WHERE active=1")
		if e == nil && (len(row) != 1 || row[0] != int64(3)) {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return e
	})
	if e != nil {
		t.Fatal("reservations lost", e)
	}
}
