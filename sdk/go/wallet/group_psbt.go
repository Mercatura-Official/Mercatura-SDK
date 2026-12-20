// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// GroupPSBTController applies grouped authorization to the shared durable offline
// approval/reservation lifecycle. Watch-only groups retain no private wallet.
// No provider, subprocess, worker or submission is created. All owners are borrowed.
type GroupPSBTController struct {
	groups *GroupManager
	base   *PSBTController
	height int64
}

func NewGroupPSBTController(groups *GroupManager, candidateHeight int64) (*GroupPSBTController, error) {
	if groups == nil || groups.database == nil || candidateHeight < 0 || candidateHeight > 2147483647 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if groups.library == nil {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	base, e := NewPSBTController(groups.database, groups.wallet)
	if e != nil {
		return nil, e
	}
	p := &GroupPSBTController{groups, base, candidateHeight}
	base.group = p
	return p, nil
}
func (p *GroupPSBTController) resources() wire.TransactionResources {
	r, _ := wire.NewTransactionResources(wire.ResourceOptions{MaximumBytes: int64(p.groups.database.Policy().MaximumTransactionBytes())})
	return r
}
func (p *GroupPSBTController) inspection(ctx context.Context, c psbt.Container, library *native.Library) (psbt.GroupInspection, error) {
	return c.InspectGrouped(ctx, library, p.groups.database.state.identity.Network(), p.height, p.resources())
}
func (p *GroupPSBTController) finalize(ctx context.Context, c psbt.Container, library *native.Library, limits amounts.FeeLimits) ([]byte, error) {
	return c.FinalizeGrouped(ctx, library, p.groups.database.state.identity.Network(), p.height, psbt.FinalizeOptions{Limits: limits, Resources: p.resources()})
}
func (p *GroupPSBTController) verifyExpected(ctx context.Context, c psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions) ([]wire.SpentOutput, amounts.Amount, error) {
	var zero amounts.Amount
	if p == nil || p.groups == nil || !c.Valid() || len(recipients) < 1 || len(recipients) > 1000 || !options.Limits.Valid() {
		return nil, zero, walletError(sdk.INVALID_PARAMETER)
	}
	inspection, e := p.inspection(ctx, c, p.groups.library)
	if e != nil {
		return nil, zero, e
	}
	prepared := inspection.Prepared()
	transaction := prepared.Transaction()
	spent := prepared.PreviousOutputs()
	outputs := transaction.Outputs()
	if len(spent) > p.groups.database.Policy().MutationBatch() {
		return nil, zero, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	changes := map[int]bool{}
	for _, index := range options.ChangeIndexes {
		if index < 0 || index >= len(outputs) || changes[index] {
			return nil, zero, walletError(sdk.INVALID_PARAMETER)
		}
		changes[index] = true
	}
	n := 0
	for i, out := range outputs {
		if changes[i] {
			continue
		}
		if n >= len(recipients) || !recipients[n].Address().Valid() || !recipients[n].Address().Network().Equal(p.groups.database.state.identity.Network()) || out.Amount() != recipients[n].Amount() || !bytes.Equal(out.Script(), recipients[n].Address().ScriptPubKey()) {
			return nil, zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		n++
	}
	if n != len(recipients) {
		return nil, zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	e = p.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for index := range changes {
			script := outputs[index].Script()
			if script[0] == 0x52 {
				r, e := dbOne(tx, "SELECT a.origin,k.branch FROM wallet_addresses a LEFT JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.script=?", script)
				if e != nil {
					return e
				}
				if len(r) != 2 || p.groups.wallet != nil && (r[0] != "DERIVED" || r[1] != int64(1)) {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
			} else {
				r, e := dbOne(tx, "SELECT g.purpose,g.state,g.origin,i.operation FROM wallet_addresses a JOIN wallet_group_members m ON m.address_sequence=a.sequence JOIN wallet_groups g ON g.sequence=m.group_sequence LEFT JOIN wallet_group_issuance i ON i.address_sequence=a.sequence WHERE a.script=?", script)
				if e != nil {
					return e
				}
				if len(r) != 4 || r[0] != int64(1) || r[1] != "READY" || p.groups.wallet != nil && (r[2] != "DERIVED" && r[2] != "RECOVERED" || r[3] == nil) {
					return walletError(sdk.ACCOUNTING_INCOMPLETE)
				}
			}
		}
		if p.groups.wallet == nil {
			for _, out := range spent {
				r, e := dbOne(tx, "SELECT 1 FROM wallet_addresses WHERE script=?", out.Script())
				if e != nil {
					return e
				}
				if r == nil {
					return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
				}
			}
		}
		return nil
	})
	if e != nil {
		return nil, zero, e
	}
	var input, output amounts.Amount
	for _, v := range spent {
		input, e = input.Add(v.Amount())
		if e != nil {
			return nil, zero, e
		}
	}
	for _, v := range outputs {
		output, e = output.Add(v.Amount())
		if e != nil {
			return nil, zero, e
		}
	}
	fee, e := input.Subtract(output)
	if e != nil {
		return nil, zero, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = options.Limits.Validate(fee, prepared.EstimatedSignedMetrics().Effective()); e != nil {
		return nil, zero, e
	}
	return spent, fee, nil
}

func (p *GroupPSBTController) ownedInputs(ctx context.Context, spent []wire.SpentOutput) ([]int64, error) {
	owned := make([]int64, len(spent))
	e := p.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for i, out := range spent {
			r, e := dbOne(tx, "SELECT a.sequence,a.key_sequence,g.origin FROM wallet_addresses a LEFT JOIN wallet_group_members m ON m.address_sequence=a.sequence LEFT JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE a.script=?", out.Script())
			if e != nil {
				return e
			}
			if r == nil {
				continue
			}
			if len(r) != 3 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if out.Script()[0] == 0x52 && r[1] != nil || out.Script()[0] == 0x53 && (r[2] == "DERIVED" || r[2] == "RECOVERED") {
				owned[i], e = rowNumber(r, 0)
				if e != nil {
					return e
				}
			}
		}
		return nil
	})
	return owned, e
}
func (p *GroupPSBTController) groupForAddress(ctx context.Context, sequence int64) (StoredGroup, error) {
	var group StoredGroup
	e := p.groups.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := dbOne(tx, "SELECT g.record_id FROM wallet_group_members m JOIN wallet_groups g ON g.sequence=m.group_sequence WHERE m.address_sequence=?", sequence)
		if e != nil {
			return e
		}
		if len(r) != 1 {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		id, ok := r[0].(string)
		if !ok {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		var found bool
		group, found, e = p.groups.store.lookupTx(tx, id)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		return nil
	})
	return group, e
}
func (p *GroupPSBTController) verifyChange(ctx context.Context, use custodyUse, c psbt.Container, indexes []int) error {
	for _, index := range indexes {
		script := c.Unsigned().Outputs()[index].Script()
		address, found, e := p.groups.database.AddressLookup(ctx, script)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if script[0] == 0x52 {
			e = p.groups.wallet.withOwnedStandardKey(ctx, use, address.Sequence, script, func(context.Context, *native.SecretKey, *native.PublicKey) error { return nil })
			if e != nil {
				return e
			}
		} else {
			group, e := p.groupForAddress(ctx, address.Sequence)
			if e != nil {
				return e
			}
			if e = p.groups.withOwnedGroupKey(ctx, use, group, func(context.Context, *native.MasterSeed, *native.SecretKey, *native.PublicKey) error { return nil }); e != nil {
				return e
			}
		}
	}
	return nil
}
func (p *GroupPSBTController) Approve(ctx context.Context, operation string, c psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions, authorize bool) (PSBTApproval, error) {
	if p == nil || p.base == nil {
		return PSBTApproval{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.base.Approve(ctx, operation, c, recipients, options, authorize)
}
func (p *GroupPSBTController) Export(ctx context.Context, ticket PSBTApproval, authorize bool) (psbt.Container, error) {
	if p == nil || p.base == nil {
		return psbt.Container{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.base.Export(ctx, ticket, authorize)
}
func (p *GroupPSBTController) Result(ctx context.Context, ticket PSBTApproval) (psbt.Container, error) {
	if p == nil || p.base == nil {
		return psbt.Container{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.base.Result(ctx, ticket)
}
func (p *GroupPSBTController) CancelUnsigned(ctx context.Context, ticket PSBTApproval, authorize bool) error {
	if p == nil || p.base == nil {
		return walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.base.CancelUnsigned(ctx, ticket, authorize)
}
func (p *GroupPSBTController) Accept(ctx context.Context, ticket PSBTApproval, result psbt.Container, authorize bool) ([]byte, error) {
	if p == nil || p.base == nil {
		return nil, walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.base.Accept(ctx, ticket, result, p.groups.library, authorize)
}
func (p *GroupPSBTController) Sign(ctx context.Context, ticket PSBTApproval, authorize, allowPartial bool) (psbt.Container, error) {
	if p == nil || p.base == nil {
		return psbt.Container{}, walletError(sdk.INVALID_CONFIGURATION)
	}
	return p.sign(ctx, ticket, authorize, allowPartial)
}

type groupPSBTWork struct {
	index          int
	group          *StoredGroup
	address        int64
	digest, public []byte
}

func (p *GroupPSBTController) sign(ctx context.Context, ticket PSBTApproval, authorize, allowPartial bool) (psbt.Container, error) {
	var result psbt.Container
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if p == nil || p.groups == nil || p.groups.wallet == nil {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	b := p.base
	g := p.groups
	e := g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		if e := g.database.atomic(ctx, false, requireIssuance); e != nil {
			return e
		}
		loaded, e := b.load(ctx, ticket)
		if e != nil {
			return e
		}
		op := loaded.operation
		if op.State != "CONSTRUCTED" || loaded.started || loaded.exported {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		container := loaded.container
		inspection, e := p.inspection(ctx, container, g.library)
		if e != nil {
			return e
		}
		prepared := inspection.Prepared()
		spent := prepared.PreviousOutputs()
		owned, e := p.ownedInputs(ctx, spent)
		if e != nil {
			return e
		}
		ownedCount := 0
		for _, v := range owned {
			if v > 0 {
				ownedCount++
			} else if !allowPartial {
				return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
			}
		}
		if ownedCount == 0 {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		if e = p.verifyChange(ctx, use, container, loaded.options.ChangeIndexes); e != nil {
			return e
		}
		groupDigests, e := crypto.GroupedDigests(ctx, g.library, prepared)
		if e != nil {
			return e
		}
		standard, e := crypto.NewStandardAuthorization(ctx, g.library, g.database.state.identity.Network(), container.Unsigned(), spent)
		if e != nil {
			return e
		}
		var work []groupPSBTWork
		complete := inspection.Complete()
		for i, group := range prepared.Groups() {
			if complete[group.Anchor()] {
				continue
			}
			address := int64(0)
			for _, member := range group.Members() {
				if owned[member.InputIndex()] > 0 {
					address = owned[member.InputIndex()]
					break
				}
			}
			if address == 0 {
				continue
			}
			stored, e := p.groupForAddress(ctx, address)
			if e != nil {
				return e
			}
			if !bytes.Equal(stored.PublicKey, group.PublicKey()) {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if e = g.withOwnedGroupKey(ctx, use, stored, func(context.Context, *native.MasterSeed, *native.SecretKey, *native.PublicKey) error { return nil }); e != nil {
				return e
			}
			work = append(work, groupPSBTWork{index: int(group.Anchor()), group: &stored, digest: groupDigests.Authorization()[i]})
		}
		for i, address := range owned {
			if address == 0 || spent[i].Script()[0] != 0x52 || complete[i] {
				continue
			}
			public, _, e := container.GroupedStandardAuthority(i)
			if e != nil {
				return e
			}
			digest, e := standard.Digest(ctx, i)
			if e != nil {
				return e
			}
			if e = g.wallet.withOwnedStandardKey(ctx, use, address, spent[i].Script(), func(ctx context.Context, _ *native.SecretKey, pub *native.PublicKey) error {
				actual, e := pub.Export(ctx)
				if e != nil {
					return e
				}
				if !bytes.Equal(actual, public) {
					return walletError(sdk.INVALID_TRANSACTION_BALANCE)
				}
				return nil
			}); e != nil {
				return e
			}
			work = append(work, groupPSBTWork{index: i, address: address, digest: digest, public: public})
		}
		encoded, e := container.Bytes()
		if e != nil {
			return e
		}
		additional := int64(0)
		for _, w := range work {
			key := psbt.StandardSignatureField()
			if w.group != nil {
				key = psbt.GroupSignatureField()
			}
			additional += int64(len(key) + len(wire.Compact(uint64(len(key)))) + len(wire.Compact(3309)) + 3309)
		}
		if int64(len(encoded))+additional > psbt.MaximumBytes {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := requireIssuance(tx); e != nil {
				return e
			}
			if e := requireGeneration(tx, use.generation); e != nil {
				return e
			}
			r, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", op.Sequence)
			if e != nil {
				return e
			}
			if len(r) != 2 || r[0] != "CONSTRUCTED" || r[1] != op.Version {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			if _, e = tx.Exec("UPDATE wallet_psbt_operations SET sign_started=1 WHERE operation_sequence=?", op.Sequence); e != nil {
				return e
			}
			_, e = tx.Exec("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?", op.Sequence)
			return e
		})
		if e != nil {
			return e
		}
		result = container
		completed := false
		var interrupted error
		for _, w := range work {
			var signature []byte
			if w.group != nil {
				e = g.withOwnedGroupKey(ctx, use, *w.group, func(ctx context.Context, _ *native.MasterSeed, secret *native.SecretKey, _ *native.PublicKey) error {
					var e error
					signature, e = secret.Sign(ctx, w.digest, []byte(crypto.GroupSignatureContext))
					return e
				})
			} else {
				e = g.wallet.withOwnedStandardKey(ctx, use, w.address, spent[w.index].Script(), func(ctx context.Context, secret *native.SecretKey, _ *native.PublicKey) error {
					var e error
					signature, e = secret.Sign(ctx, w.digest, []byte(crypto.StandardSignatureContext))
					return e
				})
			}
			if len(signature) != 3309 {
				if e == nil {
					e = walletError(sdk.SIGNING_FAILED)
				}
				if completed {
					return completedSigningError(e)
				}
				return e
			}
			completed = true
			signError := e
			if w.group != nil {
				result, e = result.WithGroupSignature(w.index, signature)
			} else {
				result, e = result.WithGroupedStandardSignature(w.index, w.public, signature)
			}
			if e != nil {
				return completedSigningError(e)
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			retainError := b.retainResult(cleanup, op, "PARTIAL", result)
			cancel()
			if retainError != nil {
				interrupted = retainError
			}
			if signError != nil {
				interrupted = signError
			}
			if e = use.current(ctx); e != nil {
				interrupted = e
			}
			if interrupted != nil {
				break
			}
		}
		// Native verification is public and may finish under a separate bounded
		// context after private authority has been revoked. No key is used here.
		verifyCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		after, verifyError := p.inspection(verifyCtx, result, g.library)
		cancel()
		if verifyError != nil {
			if completed {
				return completedSigningError(verifyError)
			}
			return verifyError
		}
		all := true
		for _, v := range after.Complete() {
			all = all && v
		}
		if !all {
			if interrupted != nil {
				return completedSigningError(interrupted)
			}
			return nil
		}
		transaction, e := result.GroupedTransaction(g.database.Policy().MaximumTransactionBytes())
		if e != nil {
			return completedSigningError(e)
		}
		forceHold := interrupted != nil
		verifyCtx, cancel = context.WithTimeout(context.Background(), cleanupTimeout)
		verified, verifyError := p.finalize(verifyCtx, result, g.library, loaded.options.Limits)
		cancel()
		if verifyError != nil || !bytes.Equal(verified, transaction.Raw()) {
			forceHold = true
			if verifyError != nil {
				interrupted = verifyError
			} else {
				interrupted = walletError(sdk.INVALID_TRANSACTION_BALANCE)
			}
		}
		if e = use.current(ctx); e != nil {
			forceHold = true
			interrupted = e
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		held, persistError := b.persistSigned(cleanup, op, result, transaction, &use.generation, forceHold)
		cancel()
		if persistError != nil {
			return completedSigningError(persistError)
		}
		if held || forceHold {
			return completedSigningError(interrupted)
		}
		return nil
	})
	return result, e
}
