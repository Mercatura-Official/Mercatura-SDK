// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// PSBTApproval is a durable explicit claim reference. Its fields are not by
// themselves signing authority; every controller boundary verifies stored scope.
type PSBTApproval struct {
	Operation, Claim      string
	UnsignedTransactionID id.TransactionID
}

// PSBTController borrows a database and optionally exact independent custody.
// A watch-only controller retains no encrypted wallet or native private handles.
// It starts no workers and requires no blockchain provider for offline workflows.
type PSBTController struct {
	database *Database
	wallet   *Encrypted
	store    *StateStore
	group    *GroupPSBTController
}

func NewPSBTController(database *Database, wallet *Encrypted) (*PSBTController, error) {
	store, e := NewStateStore(database)
	if e != nil {
		return nil, e
	}
	identity, e := database.Identity()
	if e != nil {
		return nil, e
	}
	if wallet == nil {
		if identity.Kind() != WatchOnly {
			return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
	} else if wallet.state == nil || wallet.state.database.state != database.state || identity.Kind() == WatchOnly {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	return &PSBTController{database, wallet, store, nil}, nil
}

// PSBTApproveOptions names every recipient and every change output. Limits must
// be explicit. Repeated destinations are checked by position and never merged.
type PSBTApproveOptions struct {
	ChangeIndexes []int
	Limits        amounts.FeeLimits
}

func (p *PSBTController) verifyExpected(ctx context.Context, container psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions) ([]wire.SpentOutput, amounts.Amount, error) {
	if p != nil && p.group != nil {
		return p.group.verifyExpected(ctx, container, recipients, options)
	}
	if p == nil || p.database == nil || !container.Valid() || len(recipients) < 1 || len(recipients) > 1000 || !options.Limits.Valid() {
		return nil, amounts.Amount{}, walletError(sdk.INVALID_PARAMETER)
	}
	if e := container.ValidateStandard(); e != nil {
		return nil, amounts.Amount{}, e
	}
	transaction := container.Unsigned()
	spent, e := container.PreviousOutputs(true)
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	if len(transaction.Inputs()) > p.database.Policy().MutationBatch() {
		return nil, amounts.Amount{}, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	changes := map[int]bool{}
	outputs := transaction.Outputs()
	for _, index := range options.ChangeIndexes {
		if index < 0 || index >= len(outputs) || changes[index] {
			return nil, amounts.Amount{}, walletError(sdk.INVALID_PARAMETER)
		}
		changes[index] = true
	}
	index := 0
	for i, output := range outputs {
		if changes[i] {
			continue
		}
		if index >= len(recipients) || !recipients[index].Address().Valid() || !recipients[index].Address().Network().Equal(p.database.state.identity.Network()) || output.Amount() != recipients[index].Amount() || !bytes.Equal(output.Script(), recipients[index].Address().ScriptPubKey()) {
			return nil, amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
		}
		index++
	}
	if index != len(recipients) {
		return nil, amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	e = p.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		for change := range changes {
			row, e := dbOne(tx, "SELECT a.origin,k.branch FROM wallet_addresses a LEFT JOIN wallet_keys k ON k.sequence=a.key_sequence WHERE a.script=?", outputs[change].Script())
			if e != nil {
				return e
			}
			if len(row) != 2 || p.wallet != nil && (row[0] != "DERIVED" || row[1] != int64(1)) {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		if p.wallet == nil {
			for _, output := range spent {
				row, e := dbOne(tx, "SELECT 1 FROM wallet_addresses WHERE script=?", output.Script())
				if e != nil {
					return e
				}
				if row == nil {
					return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
				}
			}
		}
		return nil
	})
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	witness, e := amounts.AuthorizationWitnessSize(int64(len(spent)), 0, 0)
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	cost, e := amounts.AuthorizationCost(int64(len(spent)), 0, 0)
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	base := transaction.Metrics().Serialized()
	metrics, e := amounts.NewFeeSize(base+2+witness, base, cost, 20)
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	resources, e := wire.NewTransactionResources(wire.ResourceOptions{MaximumBytes: int64(p.database.Policy().MaximumTransactionBytes())})
	if e != nil {
		return nil, amounts.Amount{}, e
	}
	if e = resources.Validate(metrics, cost); e != nil {
		return nil, amounts.Amount{}, e
	}
	var input, output amounts.Amount
	for _, v := range spent {
		input, e = input.Add(v.Amount())
		if e != nil {
			return nil, amounts.Amount{}, e
		}
	}
	for _, v := range outputs {
		output, e = output.Add(v.Amount())
		if e != nil {
			return nil, amounts.Amount{}, e
		}
	}
	fee, e := input.Subtract(output)
	if e != nil {
		return nil, amounts.Amount{}, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = options.Limits.Validate(fee, metrics.Effective()); e != nil {
		return nil, amounts.Amount{}, e
	}
	return spent, fee, nil
}
func (p *PSBTController) Approve(ctx context.Context, operation string, container psbt.Container, recipients []wire.Recipient, options PSBTApproveOptions, authorize bool) (PSBTApproval, error) {
	var result PSBTApproval
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if p == nil || p.database == nil || !operationPattern.MatchString(operation) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if e := p.database.atomic(ctx, false, requireIssuance); e != nil {
		return result, e
	}
	spent, fee, e := p.verifyExpected(ctx, container, recipients, options)
	if e != nil {
		return result, e
	}
	if p.wallet != nil && p.group == nil {
		if e = container.VerifySuppliedStandard(ctx, p.wallet.state.library, p.database.state.identity.Network()); e != nil {
			return result, e
		}
	}
	original, e := container.Bytes()
	if e != nil {
		return result, e
	}
	identity, e := p.database.state.identity.Record()
	if e != nil {
		return result, e
	}
	recipientData := make([]any, len(recipients))
	for i, v := range recipients {
		recipientData[i] = map[string]any{"address": v.Address().String(), "units": v.Amount().Units()}
	}
	approval := map[string]any{"identity": identity, "recipients": recipientData, "change_indexes": append([]int{}, options.ChangeIndexes...), "maximum_fee": options.Limits.MaximumFee().Units(), "maximum_rate": []any{options.Limits.MaximumRate().Numerator(), options.Limits.MaximumRate().Denominator()}, "fee": fee.Units()}
	if p.group != nil {
		approval["authorization"] = "MercaWeave"
		approval["candidate_height"] = p.group.height
	}
	payload, e := walletJSON(approval, 1048576)
	if e != nil {
		return result, e
	}
	originalHash, approvalHash := shaHex(original), shaHex(payload)
	intent := map[string]any{"original_hash": originalHash, "approval_hash": approvalHash}
	if _, e = p.store.RecordOperation(ctx, operation, "PSBT", intent); e != nil {
		return result, e
	}
	claim, e := uuid()
	if e != nil {
		return result, e
	}
	e = p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireIssuance(tx); e != nil {
			return e
		}
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", operation)
		if e != nil {
			return e
		}
		op, e := p.store.storedOperation(row)
		if e != nil {
			return e
		}
		saved, e := op.Approval()
		if e != nil {
			return e
		}
		if op.State != "APPROVED" || op.Claim != "" || !canonicalEqual(saved, intent, 4096) {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE state IN ('EXTERNAL_SIGNING','AMBIGUOUS','SUBMITTING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')")
		if e != nil {
			return e
		}
		if holds != nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if _, e = tx.Exec("INSERT INTO wallet_psbt_operations VALUES(?,?,?,?,?,0,0)", op.Sequence, original, payload, originalHash, approvalHash); e != nil {
			return e
		}
		for _, output := range spent {
			point := output.Outpoint()
			reserved, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_psbt_reservations WHERE txid=? AND vout=? AND active=1) OR EXISTS(SELECT 1 FROM wallet_outputs o JOIN wallet_reservations r ON r.output_sequence=o.sequence WHERE o.txid=? AND o.vout=? AND r.active=1)", point.Transaction.String(), point.Index, point.Transaction.String(), point.Index)
			if e != nil {
				return e
			}
			if reserved != nil {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			if _, e = tx.Exec("INSERT INTO wallet_psbt_reservations(txid,vout,operation_sequence,active) VALUES(?,?,?,1)", point.Transaction.String(), point.Index, op.Sequence); e != nil {
				return e
			}
			known, e := dbOne(tx, "SELECT sequence FROM wallet_outputs WHERE txid=? AND vout=?", point.Transaction.String(), point.Index)
			if e != nil {
				return e
			}
			if known != nil {
				sequence, e := rowNumber(known, 0)
				if e != nil {
					return e
				}
				if e = refreshOutputBucket(tx, sequence); e != nil {
					return e
				}
			}
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='CONSTRUCTED',claim=?,version=version+1 WHERE sequence=?", claim, op.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		return walletAudit(tx, "OFFLINE_PSBT_APPROVED", map[string]any{"unsigned_txid": container.Unsigned().ID().String()}, op.Sequence)
	})
	if e != nil {
		return result, e
	}
	return PSBTApproval{operation, claim, container.Unsigned().ID()}, nil
}

type loadedPSBT struct {
	operation         StoredOperation
	container         psbt.Container
	approval          map[string]any
	options           PSBTApproveOptions
	recipients        []wire.Recipient
	exported, started bool
}

func (p *PSBTController) load(ctx context.Context, ticket PSBTApproval) (loadedPSBT, error) {
	var result loadedPSBT
	if p == nil || p.database == nil || !operationPattern.MatchString(ticket.Operation) || !uuidPattern.MatchString(ticket.Claim) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := p.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+operationColumns+" FROM wallet_operations WHERE operation=?", ticket.Operation)
		if e != nil {
			return e
		}
		op, e := p.store.storedOperation(row)
		if e != nil {
			return e
		}
		if op.Kind != "PSBT" || op.Claim != ticket.Claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		row, e = dbOne(tx, "SELECT CASE WHEN typeof(original)='blob' AND length(original)<=8388608 THEN original ELSE NULL END,CASE WHEN typeof(approval)='blob' AND length(approval)<=1048576 THEN approval ELSE NULL END,original_hash,approval_hash,exported,sign_started FROM wallet_psbt_operations WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 6 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		raw, ok := row[0].([]byte)
		payload, pok := row[1].([]byte)
		exported, exok := row[4].(int64)
		started, sok := row[5].(int64)
		if !ok || !pok || !exok || !sok || exported < 0 || exported > 1 || started < 0 || started > 1 || shaHex(raw) != row[2] || shaHex(payload) != row[3] {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		intent, e := op.Approval()
		if e != nil {
			return e
		}
		if !canonicalEqual(intent, map[string]any{"original_hash": row[2], "approval_hash": row[3]}, 4096) {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result.operation = op
		result.exported = exported == 1
		result.started = started == 1
		result.container, e = psbt.ParseBytes(raw)
		if e != nil {
			return e
		}
		result.approval, e = decodeWalletJSON(payload, 1048576)
		return e
	})
	if e != nil {
		return result, e
	}
	identity, e := requestMap(result.approval, "identity")
	if e != nil {
		return result, e
	}
	record, e := p.database.state.identity.Record()
	if e != nil {
		return result, e
	}
	if !canonicalEqual(identity, record, 4096) || result.container.Unsigned().ID() != ticket.UnsignedTransactionID {
		return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	if p.group != nil {
		height, e := cursorNumber(result.approval, "candidate_height")
		if e != nil || result.approval["authorization"] != "MercaWeave" || height != p.group.height {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	} else if _, present := result.approval["authorization"]; present {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	maximum, e := requestAmount(result.approval, "maximum_fee")
	if e != nil {
		return result, e
	}
	rate, e := requestRate(result.approval["maximum_rate"])
	if e != nil {
		return result, e
	}
	result.options.Limits, e = amounts.NewFeeLimits(maximum, rate)
	if e != nil {
		return result, e
	}
	changes, e := requestArray(result.approval, "change_indexes")
	if e != nil {
		return result, e
	}
	for _, v := range changes {
		n, ok := jsonInt(v)
		if !ok || n < 0 || n > 1000 {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result.options.ChangeIndexes = append(result.options.ChangeIndexes, int(n))
	}
	recipients, e := requestArray(result.approval, "recipients")
	if e != nil {
		return result, e
	}
	for _, v := range recipients {
		item, ok := v.(map[string]any)
		if !ok {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		text, e := cursorString(item, "address")
		if e != nil {
			return result, e
		}
		address, e := addresses.Parse(text, p.database.state.identity.Network())
		if e != nil {
			return result, e
		}
		amount, e := requestAmount(item, "units")
		if e != nil {
			return result, e
		}
		recipient, e := wire.NewRecipient(address, amount)
		if e != nil {
			return result, e
		}
		result.recipients = append(result.recipients, recipient)
	}
	_, fee, e := p.verifyExpected(ctx, result.container, result.recipients, result.options)
	if e != nil {
		return result, e
	}
	approvedFee, e := requestAmount(result.approval, "fee")
	if e != nil {
		return result, e
	}
	if approvedFee != fee {
		return result, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return result, nil
}
func storePSBTArtifact(tx *sqlite.Tx, sequence int64, kind string, container psbt.Container) error {
	payload, e := container.Bytes()
	if e != nil {
		return e
	}
	_, e = tx.Exec("INSERT INTO wallet_psbt_artifacts(operation_sequence,kind,payload,sha256) VALUES(?,?,?,?)", sequence, kind, payload, shaHex(payload))
	return e
}

// Export makes external signing exposure durable before returning any bytes.
// Exposed operations cannot be canceled as provably unsigned.
func (p *PSBTController) Export(ctx context.Context, ticket PSBTApproval, authorize bool) (psbt.Container, error) {
	if !authorize {
		return psbt.Container{}, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	loaded, e := p.load(ctx, ticket)
	if e != nil {
		return psbt.Container{}, e
	}
	op := loaded.operation
	e = p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != op.State || row[1] != op.Version || op.State != "CONSTRUCTED" || loaded.exported || loaded.started {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("UPDATE wallet_psbt_operations SET exported=1 WHERE operation_sequence=?", op.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='EXTERNAL_SIGNING',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		return storePSBTArtifact(tx, op.Sequence, "EXPORTED", loaded.container)
	})
	if e != nil {
		return psbt.Container{}, e
	}
	return loaded.container, nil
}
func (p *PSBTController) Result(ctx context.Context, ticket PSBTApproval) (psbt.Container, error) {
	loaded, e := p.load(ctx, ticket)
	if e != nil {
		return psbt.Container{}, e
	}
	var result psbt.Container
	e = p.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT CASE WHEN typeof(payload)='blob' AND length(payload) BETWEEN 5 AND 8388608 THEN payload ELSE NULL END,sha256 FROM wallet_psbt_artifacts WHERE operation_sequence=? ORDER BY sequence DESC LIMIT 1", loaded.operation.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		payload, ok := row[0].([]byte)
		if !ok || shaHex(payload) != row[1] {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result, e = psbt.ParseBytes(payload)
		return e
	})
	return result, e
}
func (p *PSBTController) CancelUnsigned(ctx context.Context, ticket PSBTApproval, authorize bool) error {
	if !authorize {
		return walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	loaded, e := p.load(ctx, ticket)
	if e != nil {
		return e
	}
	op := loaded.operation
	return p.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != op.State || row[1] != op.Version || op.State != "CONSTRUCTED" || loaded.exported || loaded.started {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		signed, e := dbOne(tx, "SELECT 1 FROM wallet_signed_evidence WHERE operation_sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if signed != nil {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		points, e := tx.Query("SELECT txid,vout FROM wallet_psbt_reservations WHERE operation_sequence=? AND active=1 ORDER BY sequence LIMIT 1001", 1000, op.Sequence)
		if e != nil {
			return e
		}
		if points.More {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		if _, e = tx.Exec("UPDATE wallet_psbt_reservations SET active=0 WHERE operation_sequence=?", op.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='CANCELLED',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		for _, point := range points.Rows {
			known, e := dbOne(tx, "SELECT sequence FROM wallet_outputs WHERE txid=? AND vout=?", point[0], point[1])
			if e != nil {
				return e
			}
			if known != nil {
				sequence, e := rowNumber(known, 0)
				if e != nil {
					return e
				}
				if e = refreshOutputBucket(tx, sequence); e != nil {
					return e
				}
			}
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		return walletAudit(tx, "UNEXPORTED_PSBT_CANCELLED", map[string]any{}, op.Sequence)
	})
}
