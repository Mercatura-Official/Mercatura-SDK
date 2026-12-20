// SPDX-License-Identifier: MIT
package merchant

import (
	"bytes"
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
	"math"
)

// ReceiptObservation is copied chain evidence, never spending or refund authority.
// Nil optional fields mean unavailable evidence. Sources validate each snapshot.
type ReceiptObservation struct {
	Outpoint               id.Outpoint
	Amount                 amounts.Amount
	Script                 []byte
	Coinbase               bool
	Status                 string
	Height                 *int64
	BlockHash              string
	Confirmations          *int64
	ActiveChain            *bool
	Tip, IssuanceOperation string
}

func (o ReceiptObservation) validate() error {
	if len(o.Script) != 34 || o.Script[1] != 32 || o.Script[0] != 0x52 && o.Script[0] != 0x53 {
		return invalid()
	}
	if _, e := id.ParseBlockHash(o.Tip); e != nil {
		return e
	}
	if o.BlockHash != "" {
		if _, e := id.ParseBlockHash(o.BlockHash); e != nil {
			return e
		}
	}
	if o.Height != nil && (*o.Height < 0 || *o.Height > math.MaxInt32) || o.Confirmations != nil && (*o.Confirmations < math.MinInt32 || *o.Confirmations > math.MaxInt32) {
		return invalid()
	}
	switch o.Status {
	case "CONFIRMED":
		if o.Height == nil || o.BlockHash == "" || o.ActiveChain == nil || !*o.ActiveChain || o.Confirmations == nil || *o.Confirmations < 1 {
			return invalid()
		}
	case "UNCONFIRMED":
		if o.ActiveChain == nil || *o.ActiveChain || o.Confirmations == nil || *o.Confirmations != 0 {
			return invalid()
		}
	case "UNKNOWN", "CONFLICTED", "REPLACED":
	default:
		return invalid()
	}
	if o.IssuanceOperation != "" && identifiers(o.IssuanceOperation) != nil {
		return invalid()
	}
	return nil
}
func (o ReceiptObservation) Observation() (map[string]any, error) {
	if e := o.validate(); e != nil {
		return nil, e
	}
	var height, block, count, active any
	if o.Height != nil {
		height = *o.Height
	}
	if o.BlockHash != "" {
		block = o.BlockHash
	}
	if o.Confirmations != nil {
		count = *o.Confirmations
	}
	if o.ActiveChain != nil {
		active = *o.ActiveChain
	}
	return map[string]any{"status": o.Status, "height": height, "block_hash": block, "confirmations": count, "active_chain": active, "verified_tip": o.Tip}, nil
}
func (ReceiptObservation) String() string     { return "MerchantReceiptObservation([CONTENTS REDACTED])" }
func (o ReceiptObservation) GoString() string { return o.String() }

type ReceiptSourceSnapshot struct {
	Ready               bool
	Height              int64
	Tip                 string
	Revision, HighWater int64
}

func (s ReceiptSourceSnapshot) Stamp() (map[string]any, error) {
	if s.Height < -1 || s.Height > math.MaxInt32 || s.Revision < 0 || s.HighWater < 0 || s.Ready && s.Height < 0 {
		return nil, invalid()
	}
	var tip any
	if s.Tip != "" {
		if _, e := id.ParseBlockHash(s.Tip); e != nil {
			return nil, e
		}
		tip = s.Tip
	}
	if s.Ready && tip == nil {
		return nil, invalid()
	}
	return map[string]any{"height": s.Height, "tip": tip, "revision": s.Revision, "high_water": s.HighWater}, nil
}

type receiptEvent struct {
	sequence    int64
	proof, kind string
	payload     map[string]any
}
type receiptPageRow struct {
	cursor any
	record *ReceiptObservation
}

// ReceiptSource is sealed to qualified read-only native audit or Core monitor
// adapters. It cannot sign or select a refund destination.
type ReceiptSource interface {
	Network() network.Parameters
	WalletID() string
	SourceIdentity() string
	Key() string
	Advance(context.Context) error
	Snapshot(context.Context) (ReceiptSourceSnapshot, error)
	Outpoint(context.Context, id.Outpoint, ReceiptSourceSnapshot) (*ReceiptObservation, error)
	events(context.Context, int64, string, int) ([]receiptEvent, error)
	eventObservation(context.Context, receiptEvent, ReceiptSourceSnapshot) (*ReceiptObservation, error)
	acknowledge(*sqlite.Tx, receiptEvent) error
	invoicePage(context.Context, map[string]any, any, int, ReceiptSourceSnapshot, []byte) ([]receiptPageRow, error)
}

func eventPoint(event receiptEvent) (id.Outpoint, bool, error) {
	text, present := event.payload["txid"]
	if !present {
		return id.Outpoint{}, false, nil
	}
	vout, present := event.payload["vout"]
	if !present {
		return id.Outpoint{}, false, nil
	}
	tx, ok := text.(string)
	if !ok {
		return id.Outpoint{}, false, invalid()
	}
	hash, e := id.ParseTransactionID(tx)
	if e != nil {
		return id.Outpoint{}, false, e
	}
	index, e := integer(vout)
	if e != nil || index < 0 || index > math.MaxUint32 {
		return id.Outpoint{}, false, invalid()
	}
	return id.Outpoint{Transaction: hash, Index: uint32(index)}, true, nil
}
func auditEvent(row wallet.AuditRecord) (receiptEvent, error) {
	var operation any
	if row.OperationSequence != nil {
		operation = *row.OperationSequence
	}
	record := map[string]any{"sequence": row.Sequence, "operation_sequence": operation, "kind": row.Kind, "data": row.Data}
	proof, e := recordHash(record)
	return receiptEvent{row.Sequence, proof, row.Kind, row.Data}, e
}

// NativeReceiptSource borrows a public synchronizer and audit storage. The
// synchronizer and this adapter retain no private wallet or signing handle.
type NativeReceiptSource struct {
	synchronizer *wallet.Synchronizer
	database     *wallet.Database
	provider     wallet.BlockchainProvider
	state        *wallet.StateStore
	backend      *merchantaccess.Backend
	identity     wallet.Identity
	key          string
}

func NewNativeReceiptSource(synchronizer *wallet.Synchronizer) (*NativeReceiptSource, error) {
	db, provider, state, e := synchronizer.MerchantSource(merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	identity, e := db.Identity()
	if e != nil {
		return nil, e
	}
	backend, e := db.MerchantBackend(merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	key, e := recordHash([]any{identity.Network().GenesisHash(), "NATIVE_WALLET_AUDIT", identity.WalletID()})
	if e != nil {
		return nil, e
	}
	return &NativeReceiptSource{synchronizer, db, provider, state, backend, identity, key}, nil
}
func (s *NativeReceiptSource) Network() network.Parameters {
	if s == nil {
		return network.Parameters{}
	}
	return s.identity.Network()
}
func (s *NativeReceiptSource) WalletID() string {
	if s == nil {
		return ""
	}
	return s.identity.WalletID()
}
func (s *NativeReceiptSource) SourceIdentity() string { return s.WalletID() }
func (s *NativeReceiptSource) Key() string {
	if s == nil {
		return ""
	}
	return s.key
}
func (s *NativeReceiptSource) valid() error {
	if s == nil || s.database == nil || s.backend == nil || s.synchronizer == nil || s.state == nil || s.provider == nil || s.database.Closed() {
		return invalid()
	}
	return nil
}
func (s *NativeReceiptSource) Advance(ctx context.Context) error {
	if e := s.valid(); e != nil {
		return e
	}
	_, e := s.synchronizer.Step(ctx)
	return e
}
func (s *NativeReceiptSource) Snapshot(ctx context.Context) (out ReceiptSourceSnapshot, err error) {
	if e := s.valid(); e != nil {
		return out, e
	}
	balance, e := s.synchronizer.Balances(ctx)
	if e != nil {
		return out, e
	}
	err = s.backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT state,height,block_hash,revision FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		if len(row) != 4 {
			return invalid()
		}
		height, e := integer(row[1])
		if e != nil {
			return e
		}
		revision, e := integer(row[3])
		if e != nil {
			return e
		}
		high, e := counter(tx, "SELECT coalesce(max(sequence),0) FROM wallet_audit")
		if e != nil {
			return e
		}
		tip := ""
		if row[2] != nil {
			var ok bool
			tip, ok = row[2].(string)
			if !ok {
				return invalid()
			}
		}
		ready := balance.CompleteAtAnchor && balance.Unknown.String() == "0" && row[0] == "READY" && balance.Height == height && balance.BlockHash != nil && balance.BlockHash.String() == tip
		out = ReceiptSourceSnapshot{ready, height, tip, revision, high}
		_, e = out.Stamp()
		return e
	})
	return
}
func (s *NativeReceiptSource) events(ctx context.Context, after int64, proof string, limit int) (out []receiptEvent, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	if after < 0 || after == 0 && proof != "" || after > 0 && proof == "" {
		return nil, invalid()
	}
	if after > 0 {
		rows, e := s.state.AuditPage(ctx, after-1, 1)
		if e != nil {
			return nil, e
		}
		if len(rows) != 1 || rows[0].Sequence != after {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		event, e := auditEvent(rows[0])
		if e != nil {
			return nil, e
		}
		if event.proof != proof {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	rows, e := s.state.AuditPage(ctx, after, limit)
	if e != nil {
		return nil, e
	}
	for i, row := range rows {
		if after > math.MaxInt64-int64(i)-1 || row.Sequence != after+int64(i)+1 {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		event, e := auditEvent(row)
		if e != nil {
			return nil, e
		}
		out = append(out, event)
	}
	return out, nil
}
func (s *NativeReceiptSource) eventObservation(ctx context.Context, event receiptEvent, snapshot ReceiptSourceSnapshot) (*ReceiptObservation, error) {
	if event.kind != "OUTPUT_OBSERVED" {
		return nil, nil
	}
	point, present, e := eventPoint(event)
	if e != nil {
		return nil, e
	}
	if !present {
		return nil, invalid()
	}
	record, e := s.Outpoint(ctx, point, snapshot)
	if e != nil {
		return nil, e
	}
	if record == nil {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return record, nil
}
func (s *NativeReceiptSource) acknowledge(tx *sqlite.Tx, event receiptEvent) error { return nil }
func (s *NativeReceiptSource) Outpoint(ctx context.Context, point id.Outpoint, snapshot ReceiptSourceSnapshot) (out *ReceiptObservation, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	if _, e := snapshot.Stamp(); e != nil {
		return nil, e
	}
	stored, found, e := s.state.Output(ctx, point)
	if e != nil || !found {
		return nil, e
	}
	v := stored.Observation
	var script []byte
	operation := ""
	e = s.backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT script,operation,origin FROM wallet_addresses WHERE sequence=?", v.AddressSequence())
		if e != nil {
			return e
		}
		if len(row) != 3 {
			return invalid()
		}
		raw, ok := row[0].([]byte)
		if !ok {
			return invalid()
		}
		script = bytes.Clone(raw)
		operation, ok = row[1].(string)
		if !ok {
			return invalid()
		}
		if row[2] == "MERCAWEAVE" {
			issued, e := one(tx, "SELECT operation FROM wallet_group_issuance WHERE address_sequence=?", v.AddressSequence())
			if e != nil {
				return e
			}
			operation = ""
			if issued != nil {
				operation, ok = issued[0].(string)
				if !ok {
					return invalid()
				}
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	record := &ReceiptObservation{Outpoint: point, Amount: v.Amount(), Script: script, Coinbase: v.Coinbase(), Status: "UNKNOWN", Height: v.Height(), Tip: snapshot.Tip, IssuanceOperation: operation}
	if block := v.BlockHash(); block != nil {
		record.BlockHash = block.String()
	}
	if record.Height != nil && record.BlockHash != "" {
		if *record.Height > snapshot.Height {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
		active, e := s.provider.BlockHash(ctx, *record.Height)
		if e != nil {
			return nil, e
		}
		if active.String() != record.BlockHash {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
		count := snapshot.Height - *record.Height + 1
		yes := true
		record.Confirmations = &count
		record.ActiveChain = &yes
		record.Status = "CONFIRMED"
	} else if v.State() == wallet.OutputUnconfirmed || v.State() == wallet.OutputConflicted {
		count := int64(0)
		no := false
		record.Status = "UNCONFIRMED"
		if v.State() == wallet.OutputConflicted {
			count = -1
			record.Status = "CONFLICTED"
		}
		record.Confirmations = &count
		record.ActiveChain = &no
	}
	if e = record.validate(); e != nil {
		return nil, e
	}
	return record, nil
}
func (s *NativeReceiptSource) invoicePage(ctx context.Context, evidence map[string]any, after any, limit int, snapshot ReceiptSourceSnapshot, expected []byte) (out []receiptPageRow, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	seq, e := integer(evidence["sequence"])
	if e != nil || seq < 1 || evidence["wallet"] != s.WalletID() {
		return nil, invalid()
	}
	lower := int64(0)
	if after != nil {
		lower, e = integer(after)
		if e != nil || lower < 1 {
			return nil, invalid()
		}
	}
	var rows [][]any
	err = s.backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
		owner, e := one(tx, "SELECT script,record_id FROM wallet_addresses WHERE sequence=?", seq)
		if e != nil {
			return e
		}
		if len(owner) != 2 {
			return invalid()
		}
		script, ok := owner[0].([]byte)
		if !ok || !bytes.Equal(script, expected) || owner[1] != evidence["record_id"] {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		page, e := tx.Query("SELECT sequence,txid,vout FROM wallet_outputs WHERE address_sequence=? AND sequence>? ORDER BY sequence LIMIT ?", limit, seq, lower, limit)
		rows = page.Rows
		return e
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		tx, ok := row[1].(string)
		if !ok {
			return nil, invalid()
		}
		vout, e := integer(row[2])
		if e != nil || vout < 0 || vout > math.MaxUint32 {
			return nil, invalid()
		}
		hash, e := id.ParseTransactionID(tx)
		if e != nil {
			return nil, e
		}
		record, e := s.Outpoint(ctx, id.Outpoint{Transaction: hash, Index: uint32(vout)}, snapshot)
		if e != nil {
			return nil, e
		}
		if record == nil {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out = append(out, receiptPageRow{row[0], record})
	}
	return
}
func (NativeReceiptSource) String() string {
	return "MerchantNativeReceiptSource([PUBLIC CONTENTS REDACTED])"
}
func (s *NativeReceiptSource) GoString() string { return s.String() }

// CoreReceiptSource composes the qualified full-history deposit monitor with an
// independent durable accounting consumer. It owns no client or monitor lifetime.
type CoreReceiptSource struct {
	monitor                                 *exchange.DepositMonitor
	store                                   *Store
	merchant, wallet, source, key, consumer string
	provider                                wallet.BlockchainProvider
}

func NewCoreReceiptSource(ctx context.Context, monitor *exchange.DepositMonitor, store *Store, merchant string) (*CoreReceiptSource, error) {
	if e := store.valid(); e != nil {
		return nil, e
	}
	if identifiers(merchant) != nil {
		return nil, invalid()
	}
	owner, identity, alias, source, client, e := monitor.MerchantSource(ctx, merchantaccess.Controller())
	if e != nil {
		return nil, e
	}
	if owner != store.owner || identity.InstanceID() != store.instance || !identity.Network().Equal(store.identity.Network()) {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	key, e := recordHash([]any{identity.Network().GenesisHash(), "CORE_DEPOSIT_MONITOR", source})
	if e != nil {
		return nil, e
	}
	digest, e := recordHash([]any{store.instance, merchant, alias})
	if e != nil {
		return nil, e
	}
	consumer := "sdk8-" + digest
	provider, e := wallet.NewCoreBlockchainProvider(client, identity.Network(), wallet.ProviderPolicy{})
	if e != nil {
		return nil, e
	}
	if e = owner.SubscribeAccounting(ctx, store.instance, consumer); e != nil {
		return nil, e
	}
	return &CoreReceiptSource{monitor, store, merchant, alias, source, key, consumer, provider}, nil
}
func (s *CoreReceiptSource) Network() network.Parameters {
	if s == nil || s.store == nil {
		return network.Parameters{}
	}
	return s.store.identity.Network()
}
func (s *CoreReceiptSource) WalletID() string {
	if s == nil {
		return ""
	}
	return s.wallet
}
func (s *CoreReceiptSource) SourceIdentity() string {
	if s == nil {
		return ""
	}
	return s.source
}
func (s *CoreReceiptSource) Key() string {
	if s == nil {
		return ""
	}
	return s.key
}
func (s *CoreReceiptSource) valid() error {
	if s == nil || s.monitor == nil || s.store == nil || s.provider == nil {
		return invalid()
	}
	return s.store.valid()
}
func (s *CoreReceiptSource) Advance(ctx context.Context) error {
	if e := s.valid(); e != nil {
		return e
	}
	_, e := s.monitor.Poll(ctx)
	return e
}
func (s *CoreReceiptSource) Snapshot(ctx context.Context) (out ReceiptSourceSnapshot, err error) {
	if e := s.valid(); e != nil {
		return out, e
	}
	status, e := s.provider.Status(ctx)
	if e != nil {
		return out, e
	}
	monitor, e := s.store.owner.Monitor(ctx, s.store.instance, s.wallet)
	if e != nil {
		return out, e
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT revision FROM ex_history_state WHERE instance=? AND alias=?", s.store.instance, s.wallet)
		if e != nil {
			return e
		}
		revision := int64(0)
		if row != nil {
			revision, e = integer(row[0])
			if e != nil {
				return e
			}
		}
		high, e := counter(tx, "SELECT coalesce(max(sequence),0) FROM ex_event_positions WHERE instance=?", s.store.instance)
		if e != nil {
			return e
		}
		out = ReceiptSourceSnapshot{status.Synchronized && status.Network.Equal(s.Network()) && monitor.Status == "READY" && monitor.Tip == status.BlockHash.String(), status.Height, status.BlockHash.String(), revision, high}
		_, e = out.Stamp()
		return e
	})
	return
}
func (s *CoreReceiptSource) events(ctx context.Context, after int64, proof string, limit int) (out []receiptEvent, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	if limit > 1000 {
		limit = 1000
	}
	rows, e := s.store.owner.AccountingEvents(ctx, s.store.instance, s.consumer, limit)
	if e != nil {
		return nil, e
	}
	for _, row := range rows {
		value, e := row.Payload()
		if e != nil {
			return nil, e
		}
		payload, ok := value.(map[string]any)
		if !ok {
			return nil, invalid()
		}
		out = append(out, receiptEvent{row.Sequence, row.ID, row.Kind, payload})
	}
	return out, nil
}
func (s *CoreReceiptSource) eventObservation(ctx context.Context, event receiptEvent, snapshot ReceiptSourceSnapshot) (*ReceiptObservation, error) {
	point, present, e := eventPoint(event)
	if e != nil || !present {
		return nil, e
	}
	return s.Outpoint(ctx, point, snapshot)
}
func (s *CoreReceiptSource) acknowledge(tx *sqlite.Tx, event receiptEvent) error {
	// The enclosing Store.atomic already owns the lifecycle read lease. Taking
	// Closed's read lock again could deadlock against a pending concurrent Close.
	if s == nil || s.store == nil || s.store.backend == nil || s.store.backend.Acknowledge == nil || tx == nil {
		return invalid()
	}
	return s.store.backend.Acknowledge(tx, s.store.instance, s.consumer, event.proof)
}
func (s *CoreReceiptSource) Outpoint(ctx context.Context, point id.Outpoint, snapshot ReceiptSourceSnapshot) (out *ReceiptObservation, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	if _, e := snapshot.Stamp(); e != nil {
		return nil, e
	}
	var row []any
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		row, e = one(tx, "SELECT d.units,d.coinbase,d.observation,a.script,d.allocation FROM ex_deposits d JOIN ex_allocations a ON a.instance=d.instance AND a.id=d.allocation WHERE d.instance=? AND d.alias=? AND d.genesis=? AND d.txid=? AND d.vout=?", s.store.instance, s.wallet, s.Network().GenesisHash(), point.Transaction.String(), int64(point.Index))
		return e
	})
	if err != nil || row == nil {
		return nil, err
	}
	units, e := integer(row[0])
	if e != nil {
		return nil, e
	}
	value, e := amounts.New(units)
	if e != nil {
		return nil, e
	}
	coinbase, e := integer(row[1])
	if e != nil || coinbase < 0 || coinbase > 1 {
		return nil, invalid()
	}
	text, ok := row[2].(string)
	if !ok {
		return nil, invalid()
	}
	observation, e := object(text)
	if e != nil {
		return nil, e
	}
	script, ok := row[3].(string)
	if !ok {
		return nil, invalid()
	}
	raw, e := hex.DecodeString(script)
	if e != nil || len(raw) != 34 {
		return nil, invalid()
	}
	operation, ok := row[4].(string)
	if !ok {
		return nil, invalid()
	}
	status, ok := observation["status"].(string)
	if !ok {
		return nil, invalid()
	}
	record := &ReceiptObservation{Outpoint: point, Amount: value, Script: raw, Coinbase: coinbase == 1, Status: status, Tip: snapshot.Tip, IssuanceOperation: operation}
	if observation["block_hash"] != nil {
		record.BlockHash, ok = observation["block_hash"].(string)
		if !ok {
			return nil, invalid()
		}
	}
	if observation["active_chain"] != nil {
		v, ok := observation["active_chain"].(bool)
		if !ok {
			return nil, invalid()
		}
		record.ActiveChain = &v
	}
	if observation["confirmations"] != nil {
		v, e := number(observation["confirmations"])
		if e != nil {
			return nil, e
		}
		record.Confirmations = &v
	}
	if record.BlockHash != "" && record.ActiveChain != nil && *record.ActiveChain {
		hash, e := id.ParseBlockHash(record.BlockHash)
		if e != nil {
			return nil, e
		}
		header, e := s.provider.Header(ctx, hash)
		if e != nil {
			return nil, e
		}
		height := header.Height
		if height > snapshot.Height {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
		active, e := s.provider.BlockHash(ctx, height)
		if e != nil {
			return nil, e
		}
		if active.String() != record.BlockHash {
			return nil, financial(sdk.RECONCILIATION_REQUIRED)
		}
		count := snapshot.Height - height + 1
		record.Height = &height
		record.Confirmations = &count
		record.Status = "CONFIRMED"
	}
	switch record.Status {
	case "CONFIRMED", "UNCONFIRMED", "CONFLICTED", "REPLACED":
	default:
		record.Status = "UNKNOWN"
	}
	if e = record.validate(); e != nil {
		return nil, e
	}
	return record, nil
}
func (s *CoreReceiptSource) invoicePage(ctx context.Context, evidence map[string]any, after any, limit int, snapshot ReceiptSourceSnapshot, expected []byte) (out []receiptPageRow, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	allocation, ok := evidence["allocation_id"].(string)
	if !ok || identifiers(allocation) != nil || evidence["wallet"] != s.wallet {
		return nil, invalid()
	}
	lowerTx := ""
	lowerIndex := int64(-1)
	if after != nil {
		values, ok := after.([]any)
		if !ok || len(values) != 2 {
			return nil, invalid()
		}
		lowerTx, ok = values[0].(string)
		if !ok {
			return nil, invalid()
		}
		if _, e := id.ParseTransactionID(lowerTx); e != nil {
			return nil, e
		}
		var e error
		lowerIndex, e = integer(values[1])
		if e != nil || lowerIndex < 0 || lowerIndex > math.MaxUint32 {
			return nil, invalid()
		}
	}
	var rows [][]any
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := one(tx, "SELECT script FROM ex_allocations WHERE instance=? AND id=? AND alias=?", s.store.instance, allocation, s.wallet)
		if e != nil {
			return e
		}
		if len(row) != 1 || row[0] != hex.EncodeToString(expected) {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		page, e := tx.Query("SELECT txid,vout FROM ex_history_outputs WHERE instance=? AND alias=? AND script=? AND (txid,vout)>(?,?) ORDER BY txid,vout LIMIT ?", limit, s.store.instance, s.wallet, row[0], lowerTx, lowerIndex, limit)
		rows = page.Rows
		return e
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		tx, ok := row[0].(string)
		if !ok {
			return nil, invalid()
		}
		index, e := integer(row[1])
		if e != nil || index < 0 || index > math.MaxUint32 {
			return nil, invalid()
		}
		hash, e := id.ParseTransactionID(tx)
		if e != nil {
			return nil, e
		}
		record, e := s.Outpoint(ctx, id.Outpoint{Transaction: hash, Index: uint32(index)}, snapshot)
		if e != nil {
			return nil, e
		}
		if record == nil {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		out = append(out, receiptPageRow{[]any{tx, index}, record})
	}
	return
}
func (CoreReceiptSource) String() string {
	return "MerchantCoreReceiptSource([PUBLIC CONTENTS REDACTED])"
}
func (s *CoreReceiptSource) GoString() string { return s.String() }
