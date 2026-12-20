// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"

	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func completeStandardPSBT(container psbt.Container) (bool, error) {
	for i := range container.Unsigned().Inputs() {
		public, signature, e := container.StandardAuthority(i)
		if e != nil {
			return false, e
		}
		if len(public) != 1952 || len(signature) != 3309 {
			return false, nil
		}
	}
	return true, nil
}
func (p *PSBTController) ownedInputs(ctx context.Context, spent []wire.SpentOutput) ([]int64, error) {
	owned := make([]int64, len(spent))
	e := p.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for i, output := range spent {
			row, e := dbOne(tx, "SELECT sequence FROM wallet_addresses WHERE script=? AND key_sequence IS NOT NULL", output.Script())
			if e != nil {
				return e
			}
			if row != nil {
				owned[i], e = rowNumber(row, 0)
				if e != nil {
					return e
				}
			}
		}
		return nil
	})
	return owned, e
}
func (p *PSBTController) retainResult(ctx context.Context, op StoredOperation, kind string, result psbt.Container) error {
	return p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,claim FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != "EXTERNAL_SIGNING" || row[1] != op.Claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		return storePSBTArtifact(tx, op.Sequence, kind, result)
	})
}
func (p *PSBTController) persistSigned(ctx context.Context, op StoredOperation, result psbt.Container, transaction wire.Transaction, generation *int64, forceHold bool) (bool, error) {
	raw := transaction.Raw()
	if len(raw) < 1 || len(raw) > p.database.Policy().MaximumTransactionBytes() || transaction.ID() != result.Unsigned().ID() {
		return false, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	digest := shaHex(raw)
	held := forceHold
	e := p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		current, e := p.store.storedOperation(row)
		if e != nil {
			return e
		}
		if current.Kind != "PSBT" || current.Claim != op.Claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		prior, e := dbOne(tx, "SELECT txid,sha256 FROM wallet_signed_evidence WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if prior != nil {
			if prior[0] != transaction.ID().String() || prior[1] != digest {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			held = current.State == "RECONCILIATION"
			return nil
		}
		flags, e := dbOne(tx, "SELECT exported,sign_started FROM wallet_psbt_operations WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if current.State != "EXTERNAL_SIGNING" || len(flags) != 2 || flags[0] != int64(1) && flags[1] != int64(1) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if generation != nil {
			vault, e := dbOne(tx, "SELECT generation FROM encrypted_vault WHERE singleton=1")
			if e != nil {
				return e
			}
			held = held || len(vault) != 1 || vault[0] != *generation
		}
		other, e := dbOne(tx, "SELECT 1 FROM wallet_operations WHERE sequence!=? AND state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED') LIMIT 1", op.Sequence)
		if e != nil {
			return e
		}
		held = held || other != nil
		if e = storePSBTArtifact(tx, op.Sequence, "SIGNED", result); e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO wallet_signed_evidence VALUES(?,?,?,?)", op.Sequence, transaction.ID().String(), raw, digest); e != nil {
			return e
		}
		state := "SIGNED"
		if held {
			state = "RECONCILIATION"
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?", state, op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "SIGNED_EVIDENCE_PERSISTED", map[string]any{"txid": transaction.ID().String(), "sha256": digest, "quarantined": held}, op.Sequence)
	})
	return held, e
}

// Sign performs a one-time private offline action under the durable approval.
// No blockchain provider, broadcast or automatic spending authorization is used.
// Partial results and completed bytes survive cancellation or custody revocation.
func (p *PSBTController) Sign(ctx context.Context, ticket PSBTApproval, authorize, allowPartial bool) (psbt.Container, error) {
	if p != nil && p.group != nil {
		return p.group.sign(ctx, ticket, authorize, allowPartial)
	}
	var result psbt.Container
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if p == nil || p.wallet == nil {
		return result, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	e := p.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		if e := p.database.atomic(ctx, false, requireIssuance); e != nil {
			return e
		}
		loaded, e := p.load(ctx, ticket)
		if e != nil {
			return e
		}
		op := loaded.operation
		if op.State != "CONSTRUCTED" || loaded.started || loaded.exported {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		container := loaded.container
		spent, e := container.PreviousOutputs(true)
		if e != nil {
			return e
		}
		if e = container.VerifySuppliedStandard(ctx, p.wallet.state.library, p.database.state.identity.Network()); e != nil {
			return e
		}
		owned, e := p.ownedInputs(ctx, spent)
		if e != nil {
			return e
		}
		ownedCount := 0
		for _, value := range owned {
			if value > 0 {
				ownedCount++
			} else if !allowPartial {
				return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
			}
		}
		if ownedCount == 0 {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		for _, index := range loaded.options.ChangeIndexes {
			script := container.Unsigned().Outputs()[index].Script()
			address, found, e := p.database.AddressLookup(ctx, script)
			if e != nil {
				return e
			}
			if !found {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if e = p.wallet.withOwnedStandardKey(ctx, use, address.Sequence, script, func(context.Context, *native.SecretKey, *native.PublicKey) error { return nil }); e != nil {
				return e
			}
		}
		// Validate conflicts and capacity before any private signature is dispatched.
		size, e := container.Bytes()
		if e != nil {
			return e
		}
		additional := int64(0)
		for i, address := range owned {
			if address == 0 {
				continue
			}
			public, signature, e := container.StandardAuthority(i)
			if e != nil {
				return e
			}
			if signature != nil {
				continue
			}
			if public == nil {
				additional += 1968
			}
			additional += 3325
		}
		if int64(len(size))+additional > psbt.MaximumBytes {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		authority, e := crypto.NewStandardAuthorization(ctx, p.wallet.state.library, p.database.state.identity.Network(), container.Unsigned(), spent)
		if e != nil {
			return e
		}
		digests := make([][]byte, len(owned))
		for i, value := range owned {
			if value != 0 {
				digests[i], e = authority.Digest(ctx, i)
				if e != nil {
					return e
				}
			}
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		e = p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := requireGeneration(tx, use.generation); e != nil {
				return e
			}
			row, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", op.Sequence)
			if e != nil {
				return e
			}
			if len(row) != 2 || row[0] != "CONSTRUCTED" || row[1] != op.Version {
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
		for i, address := range owned {
			if address == 0 {
				continue
			}
			existingPublic, existingSignature, e := result.StandardAuthority(i)
			if e != nil {
				return e
			}
			if existingSignature != nil {
				continue
			}
			var signature, publicBytes []byte
			e = p.wallet.withOwnedStandardKey(ctx, use, address, spent[i].Script(), func(privateCtx context.Context, secret *native.SecretKey, public *native.PublicKey) error {
				var e error
				publicBytes, e = public.Export(privateCtx)
				if e != nil {
					return e
				}
				if existingPublic != nil && !bytes.Equal(existingPublic, publicBytes) {
					return walletError(sdk.INVALID_TRANSACTION_BALANCE)
				}
				signature, e = secret.Sign(privateCtx, digests[i], []byte(crypto.StandardSignatureContext))
				return e
			})
			if len(signature) != 3309 || len(publicBytes) != 1952 {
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
			result, e = result.WithStandardSignature(i, publicBytes, signature)
			if e != nil {
				return completedSigningError(e)
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			retainError := p.retainResult(cleanup, op, "PARTIAL", result)
			cancel()
			if retainError != nil {
				interrupted = retainError
			}
			if signError != nil {
				interrupted = signError
			}
			if currentError := use.current(ctx); currentError != nil {
				interrupted = currentError
			}
			if interrupted != nil {
				break
			}
		}
		complete, e := completeStandardPSBT(result)
		if e != nil {
			return e
		}
		if !complete {
			if interrupted != nil {
				return completedSigningError(interrupted)
			}
			return nil
		}
		transaction, e := result.StandardTransaction(p.database.Policy().MaximumTransactionBytes())
		if e != nil {
			return completedSigningError(e)
		}
		forceHold := interrupted != nil
		verification, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		verified, verifyError := result.FinalizeStandard(verification, p.wallet.state.library, p.database.state.identity.Network(), psbt.FinalizeOptions{Limits: loaded.options.Limits})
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
		held, persistError := p.persistSigned(cleanup, op, result, transaction, &use.generation, forceHold)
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

// Accept verifies an externally signed PSBT against exact original approval and
// retains original bytes. It borrows the native engine for public verification
// only; a watch-only controller retains no private owner after the call.
func (p *PSBTController) Accept(ctx context.Context, ticket PSBTApproval, result psbt.Container, library *native.Library, authorize bool) ([]byte, error) {
	if !authorize {
		return nil, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if p == nil || p.database == nil || library == nil || !result.Valid() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	ctx, release, e := p.database.leaseContext(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	loaded, e := p.load(ctx, ticket)
	if e != nil {
		return nil, e
	}
	if loaded.operation.State != "EXTERNAL_SIGNING" || !loaded.exported && !loaded.started {
		return nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	merged, e := loaded.container.Merge(result)
	if e != nil {
		return nil, e
	}
	if _, _, e = p.verifyExpected(ctx, merged, loaded.recipients, loaded.options); e != nil {
		return nil, e
	}
	var raw []byte
	if p.group != nil {
		raw, e = p.group.finalize(ctx, merged, library, loaded.options.Limits)
	} else {
		raw, e = merged.FinalizeStandard(ctx, library, p.database.state.identity.Network(), psbt.FinalizeOptions{Limits: loaded.options.Limits})
	}
	if e != nil {
		return nil, e
	}
	transaction, e := wire.Decode(raw, wire.Limits{})
	if e != nil {
		return nil, e
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	held, e := p.persistSigned(cleanup, loaded.operation, merged, transaction, nil, ctx.Err() != nil)
	if e != nil {
		return raw, completedSigningError(e)
	}
	if held {
		return raw, completedSigningError(ctx.Err())
	}
	return raw, nil
}
