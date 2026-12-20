// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/journalaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/rpcauthority"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

// SubmissionStatus records public observations of the original exact transaction.
// UNKNOWN is retained under reconciliation; it is never proof of failed execution.
type SubmissionStatus struct {
	Operation     string
	TransactionID id.TransactionID
	State         string
	Confirmations *int64
	ObservedTip   id.BlockHash
}

// Submitter borrows only public data and durable evidence. It retains no private
// wallet, native library or secret handle. Broadcasting requires explicit consent
// and fresh independent wallet/Core eligibility. Reconcile never broadcasts.
type Submitter struct {
	database     *Database
	provider     *CoreBlockchainProvider
	journal      *transactions.Journal
	store        *StateStore
	client       *transactions.Client
	synchronizer *Synchronizer
}

func NewSubmitter(database *Database, provider *CoreBlockchainProvider, journal *transactions.Journal) (*Submitter, error) {
	if provider == nil || provider.client == nil || journal == nil {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	sync, e := NewSynchronizer(database, provider, SyncPolicy{})
	if e != nil {
		return nil, e
	}
	client, e := transactions.New(provider.client, journal)
	if e != nil {
		return nil, e
	}
	return &Submitter{database, provider, journal, sync.store, client, sync}, nil
}

type originalSubmission struct {
	operation   StoredOperation
	transaction wire.Transaction
	raw         []byte
	digest      string
	limits      amounts.FeeLimits
}

func retainedWitnessLayout(transaction wire.Transaction, scripts [][]byte) error {
	inputs := transaction.Inputs()
	if len(inputs) != len(scripts) {
		return walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	anchors := map[int]bool{}
	keys := map[string]bool{}
	for i, input := range inputs {
		script := scripts[i]
		if len(script) != 34 || script[1] != 32 || len(input.ScriptSig()) != 0 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		w := input.Witness()
		if script[0] == 0x52 {
			if len(w) != 2 || len(w[0]) != 3309 || len(w[1]) != 1952 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		} else if script[0] == 0x53 {
			if len(w) == 3 && len(w[0]) == 3309 && len(w[1]) == 1952 && len(w[2]) == 32 {
				key := string(w[1])
				if keys[key] {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				keys[key] = true
				anchors[i] = true
			} else if len(w) == 2 && len(w[0]) == 32 && len(w[1]) == 4 {
				reference := binary.LittleEndian.Uint32(w[1])
				if uint64(reference) >= uint64(i) || !anchors[int(reference)] {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			} else {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		} else {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	return nil
}
func (s *Submitter) original(ctx context.Context, operation, claim string) (originalSubmission, error) {
	var result originalSubmission
	if s == nil || s.database == nil || !operationPattern.MatchString(operation) || !uuidPattern.MatchString(claim) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	op, found, e := s.store.Operation(ctx, operation)
	if e != nil {
		return result, e
	}
	if !found || op.Claim != claim {
		return result, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	evidence, found, e := s.store.SignedEvidence(ctx, operation)
	if e != nil {
		return result, e
	}
	if !found {
		return result, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	raw := evidence.Raw()
	signed, e := wire.Decode(raw, wire.Limits{MaximumBytes: s.database.Policy().MaximumTransactionBytes()})
	if e != nil {
		return result, e
	}
	var original []byte
	var limits amounts.FeeLimits
	var scripts [][]byte
	if op.Kind == "PAYMENT" {
		store, e := NewSigningStore(s.database)
		if e != nil {
			return result, e
		}
		construction, e := store.Construction(ctx, operation, claim)
		if e != nil {
			return result, e
		}
		original = construction.Raw()
		request, e := construction.Request()
		if e != nil {
			return result, e
		}
		value, e := requestMap(request, "limits")
		if e != nil {
			return result, e
		}
		maximum, e := requestAmount(value, "fee")
		if e != nil {
			return result, e
		}
		rate, e := requestRate(value["rate"])
		if e != nil {
			return result, e
		}
		limits, e = amounts.NewFeeLimits(maximum, rate)
		if e != nil {
			return result, e
		}
		selected, e := requestArray(request, "selected")
		if e != nil {
			return result, e
		}
		inputs := signed.Inputs()
		if len(selected) != len(inputs) {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		selection, e := requestMap(request, "selection")
		if e != nil {
			return result, e
		}
		grouped := false
		if value, present := selection["group_inputs_sha256"]; present {
			digest, ok := value.(string)
			if !ok || !commitmentPattern.MatchString(digest) {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if _, e := requestMap(selection, "resources"); e != nil {
				return result, e
			}
			grouped = true
		}
		for i, v := range selected {
			item, ok := v.(map[string]any)
			if !ok {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			row, script, e := selectedNativeRecord(item, grouped)
			if e != nil {
				return result, e
			}
			if row.Observation.point != inputs[i].Outpoint() {
				return result, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			scripts = append(scripts, script)
		}
	} else {
		var originalPSBT []byte
		var approval map[string]any
		e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT CASE WHEN typeof(original)='blob' AND length(original)<=8388608 THEN original ELSE NULL END,CASE WHEN typeof(approval)='blob' AND length(approval)<=1048576 THEN approval ELSE NULL END,original_hash,approval_hash FROM wallet_psbt_operations WHERE operation_sequence=?", op.Sequence)
			if e != nil {
				return e
			}
			if len(row) != 4 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			raw, ok := row[0].([]byte)
			payload, pok := row[1].([]byte)
			if !ok || !pok || shaHex(raw) != row[2] || shaHex(payload) != row[3] {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			intent, e := op.Approval()
			if e != nil {
				return e
			}
			if !canonicalEqual(intent, map[string]any{"original_hash": row[2], "approval_hash": row[3]}, 4096) {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			originalPSBT = raw
			approval, e = decodeWalletJSON(payload, 1048576)
			return e
		})
		if e != nil {
			return result, e
		}
		identity, e := requestMap(approval, "identity")
		if e != nil {
			return result, e
		}
		record, e := s.database.state.identity.Record()
		if e != nil {
			return result, e
		}
		if !canonicalEqual(identity, record, 4096) {
			return result, walletError(sdk.RECOVERY_NETWORK_MISMATCH)
		}
		if authorization := approval["authorization"]; authorization != nil && authorization != "MercaWeave" {
			return result, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		container, e := psbt.ParseBytes(originalPSBT)
		if e != nil {
			return result, e
		}
		original = container.Unsigned().Raw()
		previous, e := container.PreviousOutputs(true)
		if e != nil {
			return result, e
		}
		for _, v := range previous {
			scripts = append(scripts, v.Script())
		}
		maximum, e := requestAmount(approval, "maximum_fee")
		if e != nil {
			return result, e
		}
		rate, e := requestRate(approval["maximum_rate"])
		if e != nil {
			return result, e
		}
		limits, e = amounts.NewFeeLimits(maximum, rate)
		if e != nil {
			return result, e
		}
	}
	stripped, e := wire.Serialize(signed, make([][][]byte, len(signed.Inputs())), s.database.Policy().MaximumTransactionBytes())
	if e != nil {
		return result, e
	}
	if !bytes.Equal(stripped, original) {
		return result, walletError(sdk.INVALID_TRANSACTION_BALANCE)
	}
	if e = retainedWitnessLayout(signed, scripts); e != nil {
		return result, e
	}
	return originalSubmission{op, signed, raw, evidence.SHA256(), limits}, nil
}
func (s *Submitter) journalID(operation string) (string, error) {
	encoded, e := s.database.state.identity.Encode()
	if e != nil {
		return "", e
	}
	return "mca6:" + shaHex([]byte(encoded+"\x00"+operation)), nil
}
func (s *Submitter) evidence(original originalSubmission) (map[string]any, error) {
	identity := s.database.state.identity
	encoded, e := identity.Encode()
	if e != nil {
		return nil, e
	}
	return map[string]any{"scope": map[string]any{"wallet_id": identity.WalletID(), "identity_sha256": shaHex([]byte(encoded))}, "operation": original.operation.Operation, "raw": hex.EncodeToString(original.raw), "txid": original.transaction.ID().String(), "wtxid": original.transaction.WitnessID().String()}, nil
}
func (s *Submitter) transition(ctx context.Context, op StoredOperation, state, kind string, data map[string]any) error {
	return s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,version,claim FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 3 || row[0] != op.State || row[1] != op.Version || row[2] != op.Claim {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state=?,version=version+1 WHERE sequence=?", state, op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, kind, data, op.Sequence)
	})
}
func sameProviderStatus(a, b ProviderStatus) bool {
	return a.Network.Equal(b.Network) && a.Height == b.Height && a.BlockHash == b.BlockHash && a.Synchronized == b.Synchronized && a.Pruned == b.Pruned && a.AvailableFromHeight == b.AvailableFromHeight && a.CoreVersion == b.CoreVersion
}
func submissionError(cause error, outcome m.ExecutionOutcome) error {
	e, _ := sdk.New(sdk.RECONCILIATION_REQUIRED, sdk.Options{Cause: cause, Outcome: outcome, FinanciallySensitive: true})
	return e
}

// Broadcast dispatches the original retained bytes once. It never rebuilds a
// payment or retries an uncertain financial request. Cancellation after possible
// dispatch remains ambiguous; durable intent/claims/reservations remain intact.
func (s *Submitter) Broadcast(ctx context.Context, operation, claim string, authorize bool) (SubmissionStatus, error) {
	var result SubmissionStatus
	if !authorize {
		return result, walletError(sdk.SPENDING_LIMIT_EXCEEDED)
	}
	if s == nil || s.database == nil {
		return result, walletError(sdk.INVALID_CONFIGURATION)
	}
	ctx, release, e := s.database.leaseContext(ctx)
	if e != nil {
		return result, e
	}
	defer release()
	journal, e := s.journal.LeaseOwned(journalaccess.Controller())
	if e != nil {
		return result, e
	}
	defer journal.Close()
	original, e := s.original(ctx, operation, claim)
	if e != nil {
		return result, e
	}
	op := original.operation
	if op.State != "SIGNED" {
		return result, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	status, e := s.provider.Status(ctx)
	if e != nil {
		return result, e
	}
	balance, e := s.synchronizer.Balances(ctx)
	if e != nil {
		return result, e
	}
	if !status.Synchronized || !balance.CompleteAtAnchor || balance.BlockHash == nil || *balance.BlockHash != status.BlockHash {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	for _, input := range original.transaction.Inputs() {
		observed, e := s.provider.Unspent(ctx, input.Outpoint())
		if e != nil {
			return result, e
		}
		if observed.State != blockchain.Unspent || observed.BestBlockHash != status.BlockHash || observed.Coinbase == nil || observed.Confirmations == nil || *observed.Confirmations < 1 || *observed.Coinbase && *observed.Confirmations < 101 {
			return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
	}
	accepted, e := s.client.TestAcceptance(ctx, original.raw, original.limits)
	if e != nil {
		return result, e
	}
	if accepted["allowed"] != true {
		return result, walletError(sdk.TRANSACTION_POLICY_REJECTED)
	}
	after, e := s.provider.Status(ctx)
	if e != nil {
		return result, e
	}
	if !sameProviderStatus(status, after) {
		return result, walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	journalID, e := s.journalID(operation)
	if e != nil {
		return result, e
	}
	e = s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,version FROM wallet_operations WHERE sequence=?", op.Sequence)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != "SIGNED" || row[1] != op.Version {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		holds, e := dbOne(tx, "SELECT 1 WHERE EXISTS(SELECT 1 FROM wallet_operations WHERE sequence!=? AND state IN ('SUBMITTING','AMBIGUOUS','EXTERNAL_SIGNING','RECONCILIATION','CONFLICTED')) OR EXISTS(SELECT 1 FROM wallet_signing_claims WHERE phase='STARTED')", op.Sequence)
		if e != nil {
			return e
		}
		if holds != nil {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		sync, e := dbOne(tx, "SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(sync) != 3 || sync[0] != "READY" || sync[1] != status.Height || sync[2] != status.BlockHash.String() {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if _, e = tx.Exec("INSERT INTO wallet_submissions VALUES(?,?,?,?)", op.Sequence, journalID, original.digest, status.BlockHash.String()); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_operations SET state='SUBMITTING',version=version+1 WHERE sequence=?", op.Sequence); e != nil {
			return e
		}
		return walletAudit(tx, "SUBMISSION_INTENT", map[string]any{"txid": original.transaction.ID().String(), "journal_id": journalID}, op.Sequence)
	})
	if e != nil {
		return result, e
	}
	outcome := m.NotSubmitted
	evidence, e := s.evidence(original)
	if e == nil {
		e = journal.Prepare(ctx, journalID, "broadcast", evidence)
	}
	if e == nil {
		current, found, readError := s.store.Operation(ctx, operation)
		if readError != nil {
			e = readError
		} else if !found || current.State != "SUBMITTING" || current.Version != op.Version+1 {
			e = walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		if e == nil {
			after, e = s.provider.Status(ctx)
			if e == nil && !sameProviderStatus(status, after) {
				e = walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
		}
		if e == nil {
			token, tokenError := rpcauthority.New("sendrawtransaction", []any{hex.EncodeToString(original.raw)})
			if tokenError != nil {
				e = tokenError
			} else {
				response, rpcError := s.provider.client.ExecuteControlled(ctx, token)
				if rpcError != nil {
					e = rpcError
					outcome = m.Ambiguous
					var structured *sdk.Error
					if errors.As(rpcError, &structured) {
						outcome = structured.Outcome()
					}
				} else {
					outcome = m.Completed
					hash, decodeError := rpc.HashIdentifier(response.Result())
					if decodeError != nil || id.TransactionID(hash) != original.transaction.ID() {
						e = walletError(sdk.RECONCILIATION_REQUIRED)
						outcome = m.Ambiguous
					}
				}
			}
		}
	}
	if e == nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		recordError := journal.Record(cleanup, journalID, "COMPLETED")
		if recordError == nil {
			current, found, currentError := s.store.Operation(cleanup, operation)
			if currentError != nil {
				recordError = currentError
			} else if !found {
				recordError = walletError(sdk.INVALID_RECOVERY_RECORD)
			} else {
				recordError = s.transition(cleanup, current, "SUBMITTED", "SUBMISSION_RESPONSE", map[string]any{"txid": original.transaction.ID().String()})
			}
		}
		cancel()
		e = recordError
	}
	result = SubmissionStatus{Operation: operation, TransactionID: original.transaction.ID(), State: "SUBMITTED", ObservedTip: status.BlockHash}
	zero := int64(0)
	result.Confirmations = &zero
	if e != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
		defer cancel()
		saved, readError := journal.Evidence(cleanup, journalID)
		if readError == nil && saved != nil && saved.State == "PREPARED" {
			state := "AMBIGUOUS"
			if outcome == m.NotSubmitted {
				state = "NOT_SUBMITTED"
			}
			_ = journal.Record(cleanup, journalID, state)
		}
		current, found, readError := s.store.Operation(cleanup, operation)
		if readError == nil && found && current.State == "SUBMITTING" {
			_ = s.transition(cleanup, current, "AMBIGUOUS", "SUBMISSION_UNCERTAIN", map[string]any{"txid": original.transaction.ID().String()})
		}
		result.State = "AMBIGUOUS"
		result.Confirmations = nil
		return result, submissionError(e, outcome)
	}
	return result, nil
}
