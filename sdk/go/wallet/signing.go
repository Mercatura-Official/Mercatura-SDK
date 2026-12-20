// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/binary"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	crypto "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/crypto"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// StandardSigner borrows independent encrypted custody and a public provider.
// Approval, signing and broadcast are distinct explicitly authorized operations.
// Its zero value is invalid; Close belongs to the wallet/provider owners.
type StandardSigner struct {
	wallet   *Encrypted
	database *Database
	provider BlockchainProvider
	store    *StateStore
	signing  *SigningStore
	selector *CoinSelector
	dust     amounts.FeeRate
}

func NewStandardSigner(wallet *Encrypted, provider BlockchainProvider, dust amounts.FeeRate) (*StandardSigner, error) {
	if wallet == nil || wallet.state == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	identity, e := wallet.Identity()
	if e != nil {
		return nil, e
	}
	if provider == nil || !provider.Network().Equal(identity.Network()) {
		return nil, walletError(sdk.NETWORK_MISMATCH)
	}
	if !dust.Valid() {
		if dust.Denominator() != 0 || dust.Numerator() != 0 {
			return nil, walletError(sdk.INVALID_PARAMETER)
		}
		dust = DefaultDustRate()
	}
	selector, e := NewCoinSelector(wallet.state.database, provider, SelectionPolicy{})
	if e != nil {
		return nil, e
	}
	signing, e := NewSigningStore(wallet.state.database)
	if e != nil {
		return nil, e
	}
	return &StandardSigner{wallet, wallet.state.database, provider, selector.store, signing, selector, dust}, nil
}
func (w *Encrypted) withOwnedStandardKey(ctx context.Context, use custodyUse, addressSequence int64, script []byte, work func(context.Context, *native.SecretKey, *native.PublicKey) error) error {
	if len(script) != 34 || script[0] != 0x52 || script[1] != 32 || work == nil {
		return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	var record KeyRecord
	e := w.state.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT k.sequence,k.record_id,k.operation,k.origin,k.account,k.branch,k.child_index,k.state,CASE WHEN typeof(k.public_key)='blob' AND length(k.public_key)=1952 THEN k.public_key ELSE NULL END,k.commitment,a.script,a.origin FROM wallet_addresses a JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.sequence=?", addressSequence)
		if e != nil {
			return e
		}
		if len(row) != 12 {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		stored, ok := row[10].([]byte)
		if !ok || !bytes.Equal(stored, script) || row[11] != row[3] {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		record, e = keyRecord(row[:10])
		if e != nil {
			return e
		}
		if record.State != "READY" {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return nil
	})
	if e != nil {
		return e
	}
	execute := func(ctx context.Context, seed *native.MasterSeed, derived bool) error {
		if e := use.current(ctx); e != nil {
			return e
		}
		var secret *native.SecretKey
		var public *native.PublicKey
		var e error
		if derived {
			genesis, e := native.GenesisFromNetwork(w.state.identity.Network())
			if e != nil {
				return e
			}
			secret, public, e = seed.DeriveStandard(ctx, genesis, record.Account, record.Branch, record.Index, native.SecretOptions{RequireLock: w.state.requireLock})
		} else {
			secret, public, e = seed.Keypair(ctx, native.SecretOptions{RequireLock: w.state.requireLock})
		}
		if e != nil {
			return e
		}
		defer secret.Close()
		defer public.Close()
		exported, e := public.Export(ctx)
		if e != nil {
			return e
		}
		commitment, e := public.StandardCommitment(ctx)
		if e != nil {
			return e
		}
		if !bytes.Equal(exported, record.PublicKey) || !bytes.Equal(commitment, script[2:]) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		return work(ctx, secret, public)
	}
	if record.Origin == Derived {
		return use.session.withMaster(ctx, func(ctx context.Context, seed *native.MasterSeed, session sessionUse) error {
			if e := session.current(ctx); e != nil {
				return e
			}
			return execute(ctx, seed, true)
		})
	}
	if record.Origin == Imported {
		return w.withImported(ctx, use, record, func(ctx context.Context, seed *native.MasterSeed) error { return execute(ctx, seed, false) })
	}
	return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
}
func (s *StandardSigner) validatePreview(ctx context.Context, p FundingPreview) (FundingPreview, any, error) {
	if s == nil || s.database == nil || p.selection.walletID != s.database.state.identity.WalletID() || !p.prepared.Network().Equal(s.database.state.identity.Network()) {
		return FundingPreview{}, nil, walletError(sdk.INVALID_PARAMETER)
	}
	var changeRecord any
	options := FundingOptions{Limits: p.limits, DustRate: s.dust, ChangePosition: p.prepared.ChangeIndex(), Locktime: p.prepared.Transaction().Locktime(), AllowFeeRemainder: p.remainder, Resources: p.resources}
	inputs := p.prepared.Transaction().Inputs()
	options.Sequences = make([]uint32, len(inputs))
	for i, v := range inputs {
		options.Sequences[i] = v.Sequence()
	}
	if p.change != nil {
		record, found, e := s.database.AddressLookup(ctx, p.change.Address().ScriptPubKey())
		if e != nil {
			return FundingPreview{}, nil, e
		}
		if !found {
			return FundingPreview{}, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			key, e := dbOne(tx, "SELECT branch,origin,state FROM wallet_keys WHERE sequence=?", record.KeySequence)
			if e != nil {
				return e
			}
			if len(key) != 3 || key[0] != int64(1) || key[1] != "DERIVED" || key[2] != "READY" {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			return nil
		})
		if e != nil {
			return FundingPreview{}, nil, e
		}
		changeRecord = record.RecordID
		options.ChangeAddress = p.change.Address()
	} else {
		if len(p.selection.outputs) == 0 {
			return FundingPreview{}, nil, walletError(sdk.INVALID_PARAMETER)
		}
		var script []byte
		e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", p.selection.outputs[0].Observation.address)
			if e != nil {
				return e
			}
			if len(row) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			var ok bool
			script, ok = row[0].([]byte)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			return nil
		})
		if e != nil {
			return FundingPreview{}, nil, e
		}
		if len(script) != 34 || script[0] != 0x52 || script[1] != 32 {
			return FundingPreview{}, nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		a, e := addresses.New(s.database.state.identity.Network(), 2, script[2:])
		if e != nil {
			return FundingPreview{}, nil, e
		}
		options.ChangeAddress = a
	}
	rebuilt, e := FundStandard(s.database.state.identity.Network(), p.selection, p.recipients, options)
	if e != nil {
		return FundingPreview{}, nil, e
	}
	if !bytes.Equal(rebuilt.prepared.Transaction().Raw(), p.prepared.Transaction().Raw()) || rebuilt.encodedFee != p.encodedFee || rebuilt.requiredFee != p.requiredFee {
		return FundingPreview{}, nil, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	return rebuilt, changeRecord, nil
}

// Approve retains immutable payment intent and obtains one durable reservation.
// It proves owned change with opaque custody but performs no transaction signing.
func (s *StandardSigner) Approve(ctx context.Context, operation string, preview FundingPreview, authorize bool) (InputReservation, error) {
	var result InputReservation
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.wallet == nil || !operationPattern.MatchString(operation) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	// Approval's custody scope ends before the selector starts its own serialized
	// scope; no controller recursively enters an encrypted-wallet admission gate.
	e := s.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		validated, changeID, e := s.validatePreview(ctx, preview)
		if e != nil {
			return e
		}
		if validated.change != nil {
			record, found, e := s.database.AddressLookup(ctx, validated.change.Address().ScriptPubKey())
			if e != nil {
				return e
			}
			if !found {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if e = s.wallet.withOwnedStandardKey(ctx, use, record.Sequence, record.Script, func(context.Context, *native.SecretKey, *native.PublicKey) error { return nil }); e != nil {
				return e
			}
		}
		request, e := s.request(ctx, validated, changeID)
		if e != nil {
			return e
		}
		envelope, e := ApprovalEnvelope(s.database, validated.prepared.Transaction().Raw(), request)
		if e != nil {
			return e
		}
		if _, e = s.store.RecordOperation(ctx, operation, "PAYMENT", map[string]any{"intent": envelope, "selection": validated.selection.Approval()}); e != nil {
			return e
		}
		if e = s.signing.retainRequest(ctx, operation, validated.prepared.Transaction().Raw(), request, use.generation); e != nil {
			return e
		}
		return use.current(ctx)
	})
	if e != nil {
		return result, e
	}
	request, _, e := s.store.Operation(ctx, operation)
	if e != nil {
		return result, e
	}
	approval, e := request.Approval()
	if e != nil {
		return result, e
	}
	intent, e := requestMap(approval, "intent")
	if e != nil {
		return result, e
	}
	reservation, e := s.selector.Reserve(ctx, operation, preview.selection, s.wallet, intent, true)
	if e != nil {
		return result, e
	}
	e = s.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		if e := s.signing.completeReservation(ctx, operation, reservation.Claim, use.generation); e != nil {
			return e
		}
		var e error
		result, e = s.selector.Reservation(ctx, operation, reservation.Claim)
		return e
	})
	return result, e
}
func (s *StandardSigner) trustedContext(ctx context.Context, c ApprovedConstruction, p FundingPreview) ([]wire.SpentOutput, []StoredOutput, []wire.Transaction, error) {
	return s.trustedOutputs(ctx, c, p.selection.outputs)
}
func (s *StandardSigner) trustedOutputs(ctx context.Context, c ApprovedConstruction, selected []StoredOutput) ([]wire.SpentOutput, []StoredOutput, []wire.Transaction, error) {
	balance, e := s.selector.synchronizer.Balances(ctx)
	if e != nil {
		return nil, nil, nil, e
	}
	if !balance.CompleteAtAnchor {
		return nil, nil, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	status, e := s.selector.synchronizer.status(ctx)
	if e != nil {
		return nil, nil, nil, e
	}
	op, found, e := s.store.Operation(ctx, c.operation)
	if e != nil {
		return nil, nil, nil, e
	}
	if !found || op.State != "CONSTRUCTED" || op.Claim != c.claim {
		return nil, nil, nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	spent := make([]wire.SpentOutput, 0, len(selected))
	current := make([]StoredOutput, 0, len(selected))
	previous := make([]wire.Transaction, 0, len(selected))
	for _, saved := range selected {
		row, found, e := s.store.Output(ctx, saved.Observation.point)
		if e != nil {
			return nil, nil, nil, e
		}
		v := row.Observation
		if !found || v.state != OutputConfirmed || v.amount != saved.Observation.amount || v.address != saved.Observation.address {
			return nil, nil, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		var script []byte
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			reservation, e := dbOne(tx, "SELECT 1 FROM wallet_reservations WHERE output_sequence=? AND operation_sequence=? AND active=1", row.Sequence, op.Sequence)
			if e != nil {
				return e
			}
			if reservation == nil {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			r, e := dbOne(tx, "SELECT script FROM wallet_addresses WHERE sequence=?", v.address)
			if e != nil {
				return e
			}
			if len(r) != 1 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			var ok bool
			script, ok = r[0].([]byte)
			if !ok {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			return nil
		})
		if e != nil {
			return nil, nil, nil, e
		}
		observed, e := s.provider.Unspent(ctx, v.point)
		if e != nil {
			return nil, nil, nil, e
		}
		minimum := int64(1)
		if v.coinbase {
			minimum = 101
		}
		if observed.State != blockchain.Unspent || observed.BestBlockHash != status.BlockHash || observed.Amount == nil || *observed.Amount != v.amount || observed.Script == nil || !bytes.Equal(observed.Script.Raw(), script) || observed.Coinbase == nil || *observed.Coinbase != v.coinbase || observed.Confirmations == nil || *observed.Confirmations < minimum || v.height == nil || status.Height-*observed.Confirmations+1 != *v.height {
			return nil, nil, nil, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		historical, e := s.provider.PreviousOutput(ctx, v.point, v.block)
		if e != nil {
			return nil, nil, nil, e
		}
		if historical.Availability != Present || !historical.Transaction.Valid() || historical.Transaction.ID() != v.point.Transaction || int64(v.point.Index) >= int64(len(historical.Transaction.Outputs())) {
			return nil, nil, nil, walletError(sdk.MISSING_PREVOUT)
		}
		past, e := wire.Decode(historical.Transaction.Raw(), wire.Limits{MaximumBytes: 8388608, MaximumInputs: 100000, MaximumOutputs: 100000})
		if e != nil {
			return nil, nil, nil, e
		}
		if past.ID() != v.point.Transaction || int64(v.point.Index) >= int64(len(past.Outputs())) || !past.Outputs()[v.point.Index].Equal(historical.Output) || historical.Output.Amount() != v.amount || !bytes.Equal(historical.Output.Script(), script) || len(past.Inputs()) == 0 || past.Inputs()[0].Coinbase() != v.coinbase {
			return nil, nil, nil, walletError(sdk.MISSING_PREVOUT)
		}
		output, e := wire.NewSpentOutput(v.point, v.amount, script, &status.BlockHash)
		if e != nil {
			return nil, nil, nil, e
		}
		spent = append(spent, output)
		current = append(current, row)
		previous = append(previous, past)
	}
	if e = s.selector.synchronizer.anchored(ctx, status); e != nil {
		return nil, nil, nil, e
	}
	return spent, current, previous, nil
}

// SignedPayment retains exact original bytes. Even when Sign returns an error,
// nonempty Raw is completed financial evidence that must remain under a hold.
type SignedPayment struct {
	operation, state string
	transaction      wire.Transaction
	fee              amounts.Amount
}

func (p SignedPayment) Operation() string                  { return p.operation }
func (p SignedPayment) State() string                      { return p.state }
func (p SignedPayment) TransactionID() id.TransactionID    { return p.transaction.ID() }
func (p SignedPayment) WitnessID() id.WitnessTransactionID { return p.transaction.WitnessID() }
func (p SignedPayment) EncodedFee() amounts.Amount         { return p.fee }
func (p SignedPayment) Raw() []byte                        { return p.transaction.Raw() }
func completedSigningError(cause error) error {
	e, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Outcome: m.Completed, Cause: cause, FinanciallySensitive: true})
	return e
}
func signingPSBT(transaction wire.Transaction, previous []wire.Transaction) (psbt.Container, error) {
	inputs := make([][]psbt.Entry, len(previous))
	for i, past := range previous {
		point := transaction.Inputs()[i].Outpoint()
		out := past.Outputs()[point.Index]
		value := binary.LittleEndian.AppendUint64(nil, uint64(out.Amount().Units()))
		value = append(value, wire.Compact(uint64(len(out.Script())))...)
		value = append(value, out.Script()...)
		inputs[i] = []psbt.Entry{{Key: []byte{0}, Value: past.Raw()}, {Key: []byte{1}, Value: value}}
	}
	return psbt.New([]psbt.Entry{{Key: []byte{0}, Value: transaction.Raw()}}, inputs, make([][]psbt.Entry, len(transaction.Outputs())))
}

// Sign is a one-time explicitly authorized private operation. Any incomplete
// return leaves the durable signing claim and reservations under a hold. Completed
// native signatures are retained before another private input is dispatched.
func (s *StandardSigner) Sign(ctx context.Context, operation, claim string, authorize bool) (SignedPayment, error) {
	var result SignedPayment
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.wallet == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	e := s.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		construction, e := s.signing.Construction(ctx, operation, claim)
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
		if _, _, e = s.validatePreview(ctx, preview); e != nil {
			return e
		}
		spent, current, previous, e := s.trustedContext(ctx, construction, preview)
		if e != nil {
			return e
		}
		artifact, e := signingPSBT(preview.prepared.Transaction(), previous)
		if e != nil {
			return e
		}
		// Reserve the exact maximum proprietary-field framing before any native
		// signing. A nearly full previous-transaction PSBT must fail before a
		// completed signature could exceed the durable artifact bound.
		artifactBytes, e := artifact.Bytes()
		if e != nil {
			return e
		}
		perInput := 0
		for _, length := range []int{1952, 3309} {
			keyLength := len(psbt.StandardPublicKeyField())
			perInput += len(wire.Compact(uint64(keyLength))) + keyLength + len(wire.Compact(uint64(length))) + length
		}
		if int64(len(artifactBytes))+int64(len(current))*int64(perInput) > psbt.MaximumBytes {
			return walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		authority, e := crypto.NewStandardAuthorization(ctx, s.wallet.state.library, s.database.state.identity.Network(), preview.prepared.Transaction(), spent)
		if e != nil {
			return e
		}
		digests := make([][]byte, len(current))
		for i := range digests {
			digests[i], e = authority.Digest(ctx, i)
			if e != nil {
				return e
			}
		}
		if e = use.current(ctx); e != nil {
			return e
		}
		owner, e := s.signing.beginSigning(ctx, construction, use.generation)
		if e != nil {
			return e
		}
		witnesses := make([][][]byte, len(current))
		completed := false
		var interrupted error
		for i, row := range current {
			var signature, publicBytes []byte
			e = s.wallet.withOwnedStandardKey(ctx, use, row.Observation.address, spent[i].Script(), func(privateCtx context.Context, secret *native.SecretKey, public *native.PublicKey) error {
				var e error
				publicBytes, e = public.Export(privateCtx)
				if e != nil {
					return e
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
			witnesses[i] = [][]byte{signature, publicBytes}
			artifact, interrupted = artifact.WithStandardSignature(i, publicBytes, signature)
			if interrupted != nil {
				return completedSigningError(interrupted)
			}
			payload, encodeError := artifact.Bytes()
			if encodeError != nil {
				return completedSigningError(encodeError)
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			retainError := s.signing.retainPartial(cleanup, operation, claim, owner, payload)
			cancel()
			if e != nil {
				interrupted = e
			}
			if retainError != nil {
				interrupted = retainError
			}
			if interrupted != nil && i+1 < len(current) {
				return completedSigningError(interrupted)
			}
		}
		raw, e := wire.Serialize(preview.prepared.Transaction(), witnesses, int(preview.resources.Options().MaximumBytes))
		if e != nil {
			return completedSigningError(e)
		}
		signed, e := wire.Decode(raw, wire.Limits{})
		if e != nil {
			return completedSigningError(e)
		}
		result = SignedPayment{operation, "RECONCILIATION", signed, preview.encodedFee}
		forceHold := interrupted != nil
		if _, e = VerifySignedFees(preview, raw); e != nil {
			forceHold = true
			interrupted = e
		}
		// Only public verification uses an independent bounded context after private
		// completion. No private operation is dispatched through this context.
		verifyCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		valid, verifyError := crypto.VerifyStandardTransaction(verifyCtx, s.wallet.state.library, s.database.state.identity.Network(), signed, spent)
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
		held, persistError := s.store.persistSigned(cleanup, operation, claim, owner, raw, use.generation, current, forceHold)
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

// Evidence verifies the retained immutable construction and exact signed fees
// without reopening private custody. It does not authorize a submission.
func (s *StandardSigner) Evidence(ctx context.Context, operation, claim string) (SignedPayment, error) {
	var result SignedPayment
	if s == nil || s.signing == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	construction, e := s.signing.Construction(ctx, operation, claim)
	if e != nil {
		return result, e
	}
	evidence, found, e := s.store.SignedEvidence(ctx, operation)
	if e != nil {
		return result, e
	}
	if !found {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	preview, e := s.previewFromRequest(ctx, construction)
	if e != nil {
		return result, e
	}
	fee, e := VerifySignedFees(preview, evidence.Raw())
	if e != nil {
		return result, e
	}
	transaction, e := wire.Decode(evidence.Raw(), wire.Limits{})
	if e != nil {
		return result, e
	}
	return SignedPayment{operation, construction.state, transaction, fee}, nil
}
