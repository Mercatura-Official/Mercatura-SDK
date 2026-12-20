// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// GroupSigner borrows explicit independent custody and a public provider.
// Approval, signing and submission are distinct operations. Each completed
// signature is durably retained before another private operation is dispatched.
// Zero is invalid; resource Close belongs to the configured owners.
type GroupSigner struct {
	groups   *GroupManager
	base     *StandardSigner
	selector *GroupCoinSelector
}

func NewGroupSigner(groups *GroupManager, provider BlockchainProvider, policy GroupSelectionPolicy, resources transactions.TransactionResources, dust amounts.FeeRate) (*GroupSigner, error) {
	if groups == nil || groups.wallet == nil || groups.library == nil {
		return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	base, e := NewStandardSigner(groups.wallet, provider, dust)
	if e != nil {
		return nil, e
	}
	selector, e := NewGroupCoinSelector(groups, provider, policy, resources)
	if e != nil {
		return nil, e
	}
	base.selector = selector.source
	return &GroupSigner{groups, base, selector}, nil
}
func resourcesFromRequest(value map[string]any) (transactions.TransactionResources, error) {
	var o transactions.ResourceOptions
	if len(value) != 5 {
		return transactions.TransactionResources{}, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for name, target := range map[string]*int64{"maximum_bytes": &o.MaximumBytes, "maximum_weight": &o.MaximumWeight, "maximum_verification_cost": &o.MaximumVerificationCost, "maximum_inputs": &o.MaximumInputs, "maximum_outputs": &o.MaximumOutputs} {
		n, e := cursorNumber(value, name)
		if e != nil || n < 1 {
			return transactions.TransactionResources{}, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		*target = n
	}
	return transactions.NewTransactionResources(o)
}
func (s *GroupSigner) selectionFromSaved(ctx context.Context, saved map[string]any, outputs []StoredOutput) (GroupSelectionPlan, error) {
	var zero GroupSelectionPlan
	// Both caller-generated immutable approvals and persisted exact JSON use
	// this decoder. Normalize through integer-preserving canonical JSON once.
	encoded, e := walletJSON(saved, 1048576)
	if e != nil {
		return zero, e
	}
	saved, e = decodeWalletJSON(encoded, 1048576)
	if e != nil {
		return zero, e
	}
	base, e := selectionRequestFields(saved, outputs, true)
	if e != nil {
		return zero, e
	}
	data, e := requestMap(saved, "resources")
	if e != nil {
		return zero, e
	}
	resources, e := resourcesFromRequest(data)
	if e != nil {
		return zero, e
	}
	if resources.Options() != s.selector.resources.Options() || base.strategy != s.selector.policy.Strategy || len(outputs) > s.selector.policy.MaximumInputs {
		return zero, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	var entries []GroupInput
	e = s.base.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for _, row := range outputs {
			entry, e := s.selector.describe(ctx, tx, row)
			if e != nil {
				return e
			}
			if !s.selector.allowed(entry) {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if entry != nil {
				entries = append(entries, *entry)
			}
		}
		return nil
	})
	if e != nil {
		return zero, e
	}
	plan := GroupSelectionPlan{SelectionPlan: base, groups: entries, resources: resources}
	if !canonicalEqual(plan.Approval(), saved, 1048576) {
		return zero, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	metrics, e := plan.Metrics()
	if e != nil {
		return zero, e
	}
	if e = resources.Validate(metrics, metrics.SigopCost()); e != nil {
		return zero, e
	}
	fee, e := base.rate.Fee(metrics.Effective())
	if e != nil || metrics.Serialized() != base.size || fee != base.fee {
		return zero, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return plan, nil
}
func (s *GroupSigner) changeRecord(ctx context.Context, p GroupFundingPreview, use *custodyUse) (any, error) {
	if p.change == nil {
		return nil, nil
	}
	record, found, e := s.base.database.AddressLookup(ctx, p.change.Address().ScriptPubKey())
	if e != nil {
		return nil, e
	}
	if !found {
		return nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	if record.Script[0] == 0x52 {
		e = s.base.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			r, e := dbOne(tx, "SELECT branch,origin,state FROM wallet_keys WHERE sequence=?", record.KeySequence)
			if e != nil {
				return e
			}
			if len(r) != 3 || r[0] != int64(1) || r[1] != "DERIVED" || r[2] != "READY" {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		if use != nil {
			e = s.base.wallet.withOwnedStandardKey(ctx, *use, record.Sequence, record.Script, func(context.Context, *native.SecretKey, *native.PublicKey) error { return nil })
			if e != nil {
				return nil, e
			}
		}
	} else {
		var group StoredGroup
		var operation string
		e = s.base.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			r, e := dbOne(tx, "SELECT g.record_id,i.operation FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence JOIN wallet_group_issuance i ON i.address_sequence=m.address_sequence WHERE m.address_sequence=?", record.Sequence)
			if e != nil {
				return e
			}
			if len(r) != 2 {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			id, ok := r[0].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			operation, ok = r[1].(string)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			var found bool
			group, found, e = s.groups.store.lookupTx(tx, id)
			if e != nil {
				return e
			}
			if !found || group.Purpose != 1 || group.State != "READY" {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		a, _ := NewGroupAddressManager(s.groups)
		address, e := a.record(ctx, group, record, operation)
		if e != nil {
			return nil, e
		}
		public, e := s.groups.library.ImportPublicKey(ctx, group.PublicKey)
		if e != nil {
			return nil, e
		}
		genesis, e := native.GenesisFromNetwork(s.base.database.state.identity.Network())
		if e != nil {
			public.Close()
			return nil, e
		}
		commitment, e := public.MercaWeaveCommitment(ctx, genesis, address.nonce)
		public.Close()
		if e != nil {
			return nil, e
		}
		if !bytes.Equal(commitment, record.Script[2:]) {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if use != nil {
			e = s.groups.withOwnedGroupKey(ctx, *use, group, func(context.Context, *native.MasterSeed, *native.SecretKey, *native.PublicKey) error { return nil })
			if e != nil {
				return nil, e
			}
		}
	}
	return record.RecordID, nil
}
func (s *GroupSigner) validatePreview(ctx context.Context, p GroupFundingPreview, use *custodyUse) (GroupFundingPreview, any, error) {
	var zero GroupFundingPreview
	if s == nil || s.base == nil || p.selection.walletID != s.base.database.state.identity.WalletID() || !p.prepared.Network().Equal(s.base.database.state.identity.Network()) {
		return zero, nil, walletError(sdk.INVALID_PARAMETER)
	}
	selection, e := s.selectionFromSaved(ctx, p.selection.Approval(), p.selection.outputs)
	if e != nil {
		return zero, nil, e
	}
	change, e := s.changeRecord(ctx, p, use)
	if e != nil {
		return zero, nil, e
	}
	spent := make([]wire.SpentOutput, len(selection.outputs))
	e = s.base.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for i, row := range selection.outputs {
			r, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", row.Observation.address)
			if e != nil {
				return e
			}
			if len(r) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			script, ok := r[0].([]byte)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			spent[i], e = wire.NewSpentOutput(row.Observation.point, row.Observation.amount, script, &selection.hash)
			if e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return zero, nil, e
	}
	options := FundingOptions{Limits: p.limits, DustRate: s.base.dust, ChangePosition: p.prepared.ChangeIndex(), Locktime: p.prepared.Transaction().Locktime(), AllowFeeRemainder: p.remainder, Resources: p.resources}
	for _, input := range p.prepared.Transaction().Inputs() {
		options.Sequences = append(options.Sequences, input.Sequence())
	}
	if p.change != nil {
		options.ChangeAddress = p.change.Address()
	} else {
		script := spent[0].Script()
		options.ChangeAddress, e = addresses.New(s.base.database.state.identity.Network(), script[0]-0x50, script[2:])
		if e != nil {
			return zero, nil, e
		}
	}
	rebuilt, e := FundGrouped(ctx, s.groups.library, s.base.database.state.identity.Network(), selection, p.recipients, spent, options)
	if e != nil {
		return zero, nil, e
	}
	if !bytes.Equal(rebuilt.prepared.Transaction().Raw(), p.prepared.Transaction().Raw()) || rebuilt.encodedFee != p.encodedFee || rebuilt.requiredFee != p.requiredFee || rebuilt.prepared.EstimatedSignedMetrics() != p.prepared.EstimatedSignedMetrics() || rebuilt.prepared.VerificationCost() != p.prepared.VerificationCost() {
		return zero, nil, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	left, _ := mercaweave.Manifest(rebuilt.prepared.grouped.Groups())
	right, _ := mercaweave.Manifest(p.prepared.grouped.Groups())
	if !bytes.Equal(left, right) || len(p.spent) != len(spent) {
		return zero, nil, walletError(sdk.MISSING_PREVOUT)
	}
	for i, v := range spent {
		if v.Outpoint() != p.spent[i].Outpoint() || v.Amount() != p.spent[i].Amount() || !bytes.Equal(v.Script(), p.spent[i].Script()) {
			return zero, nil, walletError(sdk.MISSING_PREVOUT)
		}
	}
	return rebuilt, change, nil
}

// Approve verifies owned change and retains immutable intent before claiming
// inputs. It performs no transaction signing and grants no broadcast permission.
func (s *GroupSigner) Approve(ctx context.Context, operation string, preview GroupFundingPreview, authorize bool) (InputReservation, error) {
	var zero InputReservation
	if !authorize {
		return zero, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.base == nil || !operationPattern.MatchString(operation) {
		return zero, walletError(sdk.INVALID_PARAMETER)
	}
	b := s.base
	e := b.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		validated, change, e := s.validatePreview(ctx, preview, &use)
		if e != nil {
			return e
		}
		request, e := s.request(ctx, validated, change)
		if e != nil {
			return e
		}
		envelope, e := ApprovalEnvelope(b.database, validated.prepared.Transaction().Raw(), request)
		if e != nil {
			return e
		}
		if _, e = b.store.RecordOperation(ctx, operation, "PAYMENT", map[string]any{"intent": envelope, "selection": validated.selection.Approval()}); e != nil {
			return e
		}
		if e = b.signing.retainRequest(ctx, operation, validated.prepared.Transaction().Raw(), request, use.generation); e != nil {
			return e
		}
		return use.current(ctx)
	})
	if e != nil {
		return zero, e
	}
	op, _, e := b.store.Operation(ctx, operation)
	if e != nil {
		return zero, e
	}
	approval, e := op.Approval()
	if e != nil {
		return zero, e
	}
	intent, e := requestMap(approval, "intent")
	if e != nil {
		return zero, e
	}
	reservation, e := s.selector.Reserve(ctx, operation, preview.selection, intent, true)
	if e != nil {
		return zero, e
	}
	var result InputReservation
	e = b.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		if e := b.signing.completeReservation(ctx, operation, reservation.Claim, use.generation); e != nil {
			return e
		}
		var e error
		result, e = s.selector.Reservation(ctx, operation, reservation.Claim)
		return e
	})
	return result, e
}

// Sign is a one-time financial operation. A later lock or cancellation cannot
// revoke completed native evidence; partial/original bytes remain durably held.
func (s *GroupSigner) Sign(ctx context.Context, operation, claim string, authorize bool) (SignedPayment, error) {
	var result SignedPayment
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.base == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	b := s.base
	e := b.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		construction, e := b.signing.Construction(ctx, operation, claim)
		if e != nil {
			return e
		}
		if construction.state != "CONSTRUCTED" {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		preview, e := s.previewFromRequest(ctx, construction)
		if e != nil {
			return e
		}
		if _, _, e = s.validatePreview(ctx, preview, &use); e != nil {
			return e
		}
		spent, current, previous, e := b.trustedOutputs(ctx, construction, preview.selection.outputs)
		if e != nil {
			return e
		}
		for i, v := range spent {
			if v.Outpoint() != preview.spent[i].Outpoint() || v.Amount() != preview.spent[i].Amount() || !bytes.Equal(v.Script(), preview.spent[i].Script()) {
				return walletError(sdk.MISSING_PREVOUT)
			}
		}
		status, e := b.selector.synchronizer.status(ctx)
		if e != nil {
			return e
		}
		for _, row := range current {
			if row.Observation.height == nil || status.Height-*row.Observation.height+1 < int64(s.selector.policy.MinimumConfirmations) {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		for _, v := range spent {
			if tip := v.ObservedTip(); tip == nil || *tip != status.BlockHash {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		publics := make([][]byte, len(current))
		var members []mercaweave.Member
		for _, g := range preview.prepared.grouped.Groups() {
			members = append(members, g.Members()...)
		}
		for i, row := range current {
			if spent[i].Script()[0] != 0x52 {
				continue
			}
			e = b.wallet.withOwnedStandardKey(ctx, use, row.Observation.address, spent[i].Script(), func(ctx context.Context, _ *native.SecretKey, public *native.PublicKey) error {
				var e error
				publics[i], e = public.Export(ctx)
				return e
			})
			if e != nil {
				return e
			}
		}
		artifact, e := psbt.PrepareGrouped(preview.prepared.Transaction(), previous, members, publics)
		if e != nil {
			return e
		}
		encoded, e := artifact.Bytes()
		if e != nil {
			return e
		}
		groups := preview.prepared.grouped.Groups()
		extra := 0
		signaturesCount := len(groups)
		for _, public := range publics {
			if public != nil {
				signaturesCount++
			}
		}
		for _, key := range [][]byte{psbt.GroupSignatureField(), psbt.StandardSignatureField()} {
			n := len(key) + len(wire.Compact(uint64(len(key)))) + len(wire.Compact(3309)) + 3309
			if n > extra {
				extra = n
			}
		}
		if int64(len(encoded))+int64(signaturesCount)*int64(extra) > psbt.MaximumBytes {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		var groupDigests crypto.GroupDigests
		if len(groups) > 0 {
			groupDigests, e = crypto.GroupedDigests(ctx, s.groups.library, preview.prepared.grouped)
			if e != nil {
				return e
			}
		}
		standard, e := crypto.NewStandardAuthorization(ctx, s.groups.library, b.database.state.identity.Network(), preview.prepared.Transaction(), spent)
		if e != nil {
			return e
		}
		standardDigests := make([][]byte, len(current))
		for i, public := range publics {
			if public != nil {
				standardDigests[i], e = standard.Digest(ctx, i)
				if e != nil {
					return e
				}
			}
		}
		if e = b.selector.synchronizer.anchored(ctx, status); e != nil {
			return e
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		owner, e := b.signing.beginSigning(ctx, construction, use.generation)
		if e != nil {
			return e
		}
		completed := false
		remaining := signaturesCount
		var interrupted error
		signatures := make([][]byte, len(groups))
		witnesses := make([][][]byte, len(current))
		retain := func(candidate psbt.Container, privateError error) error {
			artifact = candidate
			payload, e := artifact.Bytes()
			if e != nil {
				return completedSigningError(e)
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			e = b.signing.retainPartial(cleanup, operation, claim, owner, payload)
			cancel()
			if privateError != nil {
				interrupted = privateError
			}
			if e != nil {
				interrupted = e
			}
			remaining--
			if interrupted != nil && remaining > 0 {
				return completedSigningError(interrupted)
			}
			return nil
		}
		failure := func(e error) error {
			if e == nil {
				e = walletError(sdk.SIGNING_FAILED)
			}
			if completed {
				return completedSigningError(e)
			}
			return e
		}
		for i, group := range groups {
			var groupID string
			for _, entry := range preview.selection.groups {
				if bytes.Equal(entry.public, group.PublicKey()) {
					groupID = entry.group
					break
				}
			}
			stored, found, e := s.groups.store.lookup(ctx, groupID)
			if e != nil {
				return failure(e)
			}
			if !found {
				return failure(walletError(sdk.INVALID_RECOVERY_RECORD))
			}
			var signature []byte
			e = s.groups.withOwnedGroupKey(ctx, use, stored, func(ctx context.Context, _ *native.MasterSeed, secret *native.SecretKey, _ *native.PublicKey) error {
				var e error
				signature, e = secret.Sign(ctx, groupDigests.Authorization()[i], []byte(crypto.GroupSignatureContext))
				return e
			})
			if len(signature) != 3309 {
				return failure(e)
			}
			completed = true
			signatures[i] = signature
			candidate, fieldError := artifact.WithGroupSignature(int(group.Anchor()), signature)
			if fieldError != nil {
				return completedSigningError(fieldError)
			}
			if e = retain(candidate, e); e != nil {
				return e
			}
		}
		for i, row := range current {
			if publics[i] == nil {
				continue
			}
			var signature []byte
			e = b.wallet.withOwnedStandardKey(ctx, use, row.Observation.address, spent[i].Script(), func(ctx context.Context, secret *native.SecretKey, _ *native.PublicKey) error {
				var e error
				signature, e = secret.Sign(ctx, standardDigests[i], []byte(crypto.StandardSignatureContext))
				return e
			})
			if len(signature) != 3309 {
				return failure(e)
			}
			completed = true
			witnesses[i] = [][]byte{signature, publics[i]}
			candidate, fieldError := artifact.WithGroupedStandardSignature(i, publics[i], signature)
			if fieldError != nil {
				return completedSigningError(fieldError)
			}
			if e = retain(candidate, e); e != nil {
				return e
			}
		}
		var raw []byte
		if len(groups) > 0 {
			raw, e = mercaweave.AttachSignatures(preview.prepared.grouped, signatures, witnesses)
		} else {
			raw, e = wire.Serialize(preview.prepared.Transaction(), witnesses, int(preview.resources.Options().MaximumBytes))
		}
		if e != nil {
			return completedSigningError(e)
		}
		signed, e := wire.Decode(raw, wire.Limits{})
		if e != nil {
			return completedSigningError(e)
		}
		result = SignedPayment{operation, "RECONCILIATION", signed, preview.encodedFee}
		forceHold := interrupted != nil
		if _, e = VerifyGroupedFees(preview, raw); e != nil {
			forceHold = true
			interrupted = e
		}
		verifyCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		var valid bool
		var verifyError error
		if len(groups) > 0 {
			valid, verifyError = crypto.VerifyGrouped(verifyCtx, s.groups.library, preview.prepared.grouped, raw)
		} else {
			valid, verifyError = crypto.VerifyStandardTransaction(verifyCtx, s.groups.library, b.database.state.identity.Network(), signed, spent)
		}
		cancel()
		if verifyError != nil || !valid {
			forceHold = true
			if verifyError != nil {
				interrupted = verifyError
			} else {
				interrupted = walletError(sdk.TRANSACTION_POLICY_REJECTED)
			}
		}
		if e = use.current(ctx); e != nil {
			forceHold = true
			interrupted = e
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		held, persistError := b.store.persistSigned(cleanup, operation, claim, owner, raw, use.generation, current, forceHold)
		cancel()
		if persistError != nil {
			return completedSigningError(persistError)
		}
		if held || forceHold {
			return completedSigningError(interrupted)
		}
		result.state = "SIGNED"
		return nil
	})
	return result, e
}
func (s *GroupSigner) Evidence(ctx context.Context, operation, claim string) (SignedPayment, error) {
	var zero SignedPayment
	if s == nil || s.base == nil {
		return zero, walletError(sdk.INVALID_CONFIGURATION)
	}
	c, e := s.base.signing.Construction(ctx, operation, claim)
	if e != nil {
		return zero, e
	}
	evidence, found, e := s.base.store.SignedEvidence(ctx, operation)
	if e != nil {
		return zero, e
	}
	if !found {
		return zero, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	preview, e := s.previewFromRequest(ctx, c)
	if e != nil {
		return zero, e
	}
	fee, e := VerifyGroupedFees(preview, evidence.Raw())
	if e != nil {
		return zero, e
	}
	signed, e := wire.Decode(evidence.Raw(), wire.Limits{})
	if e != nil {
		return zero, e
	}
	return SignedPayment{operation, c.state, signed, fee}, nil
}
