// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// StoredGroup contains copied permanent public group evidence. It is not private
// authority, distribution completeness, retirement freshness or financial readiness.
type StoredGroup struct {
	Sequence                            int64
	RecordID, Operation                 string
	Account, Purpose, GroupIndex        uint32
	PublicKey                           []byte
	Origin, VaultRecordID, State, Label string
	Retired                             bool
	Version                             int64
}

const groupColumns = "sequence,record_id,operation,account,purpose,group_index,CASE WHEN typeof(public_key)='blob' AND length(public_key)=1952 THEN public_key ELSE NULL END,origin,vault_record_id,state,CASE WHEN typeof(label)='text' AND length(label)<=256 THEN label ELSE NULL END,retired,version"

type groupStore struct{ database *Database }

func groupLabel(label string) error {
	if !utf8.ValidString(label) || len(label) > 256 || strings.ContainsRune(label, 0) {
		return walletError(sdk.INVALID_PARAMETER)
	}
	return nil
}
func storedGroup(row []any) (StoredGroup, error) {
	var g StoredGroup
	bad := func() (StoredGroup, error) { return StoredGroup{}, walletError(sdk.INVALID_RECOVERY_RECORD) }
	if len(row) != 13 {
		return bad()
	}
	sequence, e := rowNumber(row, 0)
	if e != nil || sequence < 1 {
		return bad()
	}
	g.Sequence = sequence
	var ok bool
	g.RecordID, ok = row[1].(string)
	if !ok || !uuidPattern.MatchString(g.RecordID) {
		return bad()
	}
	g.Operation, ok = row[2].(string)
	if !ok || !operationPattern.MatchString(g.Operation) {
		return bad()
	}
	for i, destination := range []*uint32{&g.Account, &g.Purpose, &g.GroupIndex} {
		v, e := rowNumber(row, i+3)
		if e != nil || v < 0 || v > math.MaxUint32 || i == 1 && v > 2 {
			return bad()
		}
		*destination = uint32(v)
	}
	public, ok := row[6].([]byte)
	if !ok || len(public) != 1952 {
		return bad()
	}
	g.PublicKey = bytes.Clone(public)
	g.Origin, ok = row[7].(string)
	if !ok || g.Origin != "DERIVED" && g.Origin != "RECOVERED" && g.Origin != "WATCH_ONLY" && g.Origin != "CORE_BACKED" {
		return bad()
	}
	if row[8] != nil {
		g.VaultRecordID, ok = row[8].(string)
		if !ok || !uuidPattern.MatchString(g.VaultRecordID) {
			return bad()
		}
	}
	if (g.Origin == "DERIVED" || g.Origin == "RECOVERED") != (g.VaultRecordID != "") {
		return bad()
	}
	g.State, ok = row[9].(string)
	if !ok || g.State != "PREPARING" && g.State != "READY" {
		return bad()
	}
	g.Label, ok = row[10].(string)
	if !ok || groupLabel(g.Label) != nil {
		return bad()
	}
	retired, e := rowNumber(row, 11)
	if e != nil || retired < 0 || retired > 1 {
		return bad()
	}
	g.Retired = retired == 1
	g.Version, e = rowNumber(row, 12)
	if e != nil || g.Version < 0 {
		return bad()
	}
	return g, nil
}
func (s *groupStore) lookupTx(tx *sqlite.Tx, record string) (StoredGroup, bool, error) {
	row, e := dbOne(tx, "SELECT "+groupColumns+" FROM wallet_groups WHERE record_id=?", record)
	if e != nil || row == nil {
		return StoredGroup{}, false, e
	}
	g, e := storedGroup(row)
	return g, e == nil, e
}
func (s *groupStore) lookup(ctx context.Context, record string) (StoredGroup, bool, error) {
	var group StoredGroup
	found := false
	if !uuidPattern.MatchString(record) {
		return group, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; group, found, e = s.lookupTx(tx, record); return e })
	return group, found, e
}
func (s *groupStore) byOperation(ctx context.Context, operation string) (StoredGroup, bool, error) {
	var group StoredGroup
	found := false
	if !operationPattern.MatchString(operation) {
		return group, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+groupColumns+" FROM wallet_groups WHERE operation=?", operation)
		if e != nil || row == nil {
			return e
		}
		group, e = storedGroup(row)
		found = e == nil
		return e
	})
	return group, found, e
}
func (s *groupStore) byCoordinates(ctx context.Context, account, purpose, index uint32) (StoredGroup, bool, error) {
	var group StoredGroup
	found := false
	if purpose > 2 {
		return group, false, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT "+groupColumns+" FROM wallet_groups WHERE account=? AND purpose=? AND group_index=?", account, purpose, index)
		if e != nil || row == nil {
			return e
		}
		group, e = storedGroup(row)
		found = e == nil
		return e
	})
	return group, found, e
}
func groupImportContext(tx *sqlite.Tx, recovery bool) error {
	if !recovery {
		return requireIssuance(tx)
	}
	state, e := recoveryState(tx)
	if e != nil {
		return e
	}
	if state == nil || state["category"] != "MERCAWEAVE_RECORDS" || state["phase"] == "COMPLETE" || state["phase"] == "OFFLINE_CUSTODY_READY" {
		return walletError(sdk.ACCOUNTING_INCOMPLETE)
	}
	return nil
}
func (s *groupStore) next(ctx context.Context, account, purpose uint32) (uint64, error) {
	if purpose > 2 {
		return 0, walletError(sdk.INVALID_PARAMETER)
	}
	next := uint64(0)
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?", account, purpose)
		if e != nil || row == nil {
			return e
		}
		v, e := rowNumber(row, 0)
		if e != nil || v < 0 || v > 4294967296 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		next = uint64(v)
		return nil
	})
	return next, e
}

type GroupPageOptions struct {
	After            int64
	Limit            int
	Account, Purpose *uint32
	ActiveOnly       bool
}

func (s *groupStore) page(ctx context.Context, options GroupPageOptions) ([]StoredGroup, error) {
	limit, e := s.database.page(options.After, options.Limit)
	if e != nil {
		return nil, e
	}
	if (options.Account == nil) != (options.Purpose == nil) || options.Purpose != nil && *options.Purpose > 2 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	where := "sequence>?"
	values := []any{options.After}
	if options.Account != nil {
		where += " AND account=? AND purpose=?"
		values = append(values, *options.Account, *options.Purpose)
	}
	if options.ActiveOnly {
		where += " AND retired=0 AND state='READY'"
	}
	values = append(values, limit)
	var result []StoredGroup
	e = s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT "+groupColumns+" FROM wallet_groups WHERE "+where+" ORDER BY sequence LIMIT ?", limit, values...)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			g, e := storedGroup(row)
			if e != nil {
				return e
			}
			result = append(result, g)
		}
		return nil
	})
	return result, e
}

type groupReservationOptions struct {
	Origin     string
	Generation int64
	Label      string
	Recovery   bool
}

func (s *groupStore) reserve(ctx context.Context, operation string, account, purpose, index uint32, public []byte, options groupReservationOptions) (StoredGroup, error) {
	var result StoredGroup
	if !operationPattern.MatchString(operation) || purpose > 2 || len(public) != 1952 || groupLabel(options.Label) != nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	origin := options.Origin
	if origin == "" {
		origin = "DERIVED"
	}
	if origin != "DERIVED" && origin != "RECOVERED" && origin != "WATCH_ONLY" && origin != "CORE_BACKED" {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := groupImportContext(tx, options.Recovery); e != nil {
			return e
		}
		if options.Recovery && origin == "DERIVED" {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		var vault any
		kind := s.database.state.identity.Kind()
		if origin == "DERIVED" || origin == "RECOVERED" {
			if kind != Private && kind != OfflineSigner {
				return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
			}
			row, e := dbOne(tx, "SELECT record_id,generation FROM encrypted_vault WHERE singleton=1")
			if e != nil {
				return e
			}
			if len(row) != 2 || row[1] != options.Generation {
				return walletError(sdk.WALLET_LOCKED)
			}
			vault = row[0]
		} else if origin == "WATCH_ONLY" && kind != WatchOnly || origin == "CORE_BACKED" && kind != RPCBacked {
			return walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
		}
		prior, e := dbOne(tx, "SELECT "+groupColumns+" FROM wallet_groups WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if prior != nil {
			old, e := storedGroup(prior)
			if e != nil {
				return e
			}
			vaultID := ""
			if vault != nil {
				vaultID, _ = vault.(string)
			}
			if old.Account != account || old.Purpose != purpose || old.GroupIndex != index || !bytes.Equal(old.PublicKey, public) || old.Origin != origin || old.VaultRecordID != vaultID {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			result = old
			return nil
		}
		counter, e := dbOne(tx, "SELECT next_group FROM wallet_group_counters WHERE account=? AND purpose=?", account, purpose)
		if e != nil {
			return e
		}
		next := int64(0)
		if counter != nil {
			next, e = rowNumber(counter, 0)
			if e != nil || next < 0 || next > 4294967296 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
		}
		if int64(index) != next {
			return walletError(sdk.RECOVERY_RECORD_CONFLICT)
		}
		if counter == nil {
			_, e = tx.Exec("INSERT INTO wallet_group_counters VALUES(?,?,1)", account, purpose)
		} else {
			_, e = tx.Exec("UPDATE wallet_group_counters SET next_group=next_group+1 WHERE account=? AND purpose=?", account, purpose)
		}
		if e != nil {
			return e
		}
		record, e := uuid()
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO wallet_groups(record_id,operation,account,purpose,group_index,public_key,origin,vault_record_id,state,label,retired,version) VALUES(?,?,?,?,?,?,?,?,'PREPARING',?,0,0)", record, operation, account, purpose, index, public, origin, vault, options.Label); e != nil {
			return e
		}
		if e = walletAudit(tx, "GROUP_RESERVED", map[string]any{"group": record}, nil); e != nil {
			return e
		}
		result, _, e = s.lookupTx(tx, record)
		return e
	})
	return result, e
}

type preparedGroupMember struct {
	Position uint32
	Nonce    []byte
	Address  addresses.Address
}

func (s *groupStore) finish(ctx context.Context, record string, members []preparedGroupMember, generation int64, recovery bool) (StoredGroup, error) {
	var result StoredGroup
	if !uuidPattern.MatchString(record) {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	if len(members) < 1 || len(members) > 64 || len(members) > s.database.Policy().MutationBatch() {
		return result, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	for i, m := range members {
		if m.Position != uint32(i) || len(m.Nonce) != 32 || !m.Address.Valid() || !m.Address.Network().Equal(s.database.state.identity.Network()) || m.Address.Kind() != addresses.MercaWeave {
			return result, walletError(sdk.INVALID_PARAMETER)
		}
	}
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := groupImportContext(tx, recovery); e != nil {
			return e
		}
		group, found, e := s.lookupTx(tx, record)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		if group.Origin == "DERIVED" || group.Origin == "RECOVERED" {
			vault, e := dbOne(tx, "SELECT record_id,generation FROM encrypted_vault WHERE singleton=1")
			if e != nil {
				return e
			}
			if len(members) != 64 || len(vault) != 2 || vault[0] != group.VaultRecordID || vault[1] != generation {
				return walletError(sdk.WALLET_LOCKED)
			}
		}
		prior, e := tx.Query("SELECT m.address_index,m.nonce,a.address FROM wallet_group_members m JOIN wallet_addresses a ON a.sequence=m.address_sequence WHERE m.group_sequence=? ORDER BY m.address_index LIMIT 65", 65, group.Sequence)
		if e != nil {
			return e
		}
		if prior.More || len(prior.Rows) > 64 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		equal := len(prior.Rows) == len(members)
		prefix := len(prior.Rows) <= len(members)
		for i, row := range prior.Rows {
			if i >= len(members) {
				prefix = false
				equal = false
				break
			}
			nonce, ok := row[1].([]byte)
			same := row[0] == int64(members[i].Position) && ok && bytes.Equal(nonce, members[i].Nonce) && row[2] == members[i].Address.String()
			equal = equal && same
			prefix = prefix && same
		}
		if group.State == "READY" {
			if equal {
				result = group
				return nil
			}
			if group.Origin != "WATCH_ONLY" && group.Origin != "CORE_BACKED" || !prefix || len(members) <= len(prior.Rows) {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
		} else if len(prior.Rows) > 0 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		sync, e := dbOne(tx, "SELECT state,height,block_hash FROM wallet_sync WHERE singleton=1")
		if e != nil {
			return e
		}
		height := int64(0)
		var anchor any
		if group.Origin == "DERIVED" && len(sync) == 3 && sync[0] != "RECONCILIATION" && sync[2] != nil {
			v, e := rowNumber(sync, 1)
			if e != nil {
				return e
			}
			if v > 0 {
				height = v
				anchor = sync[2]
			}
		}
		for _, member := range members[len(prior.Rows):] {
			id, e := uuid()
			if e != nil {
				return e
			}
			operation := "mw:" + record + ":" + decimalPosition(member.Position)
			insert, e := tx.Exec("INSERT INTO wallet_addresses(record_id,operation,key_sequence,address,script,origin) VALUES(?,?,NULL,?,?,'MERCAWEAVE')", id, operation, member.Address.String(), member.Address.ScriptPubKey())
			if e != nil {
				return e
			}
			sequence := insert.LastInsertID
			if _, e = tx.Exec("INSERT INTO wallet_group_members VALUES(?,?,?,?)", sequence, group.Sequence, member.Position, member.Nonce); e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_address_scan VALUES(?,?,?,1)", sequence, height, anchor); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("UPDATE wallet_groups SET state='READY',version=version+1 WHERE sequence=?", group.Sequence); e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE wallet_sync SET state=CASE WHEN state='RECONCILIATION' THEN state ELSE 'UNSYNCED' END,revision=revision+1 WHERE singleton=1"); e != nil {
			return e
		}
		if e = walletAudit(tx, "GROUP_MEMBERS_READY", map[string]any{"group": record, "count": len(members)}, nil); e != nil {
			return e
		}
		result, _, e = s.lookupTx(tx, record)
		return e
	})
	return result, e
}
func decimalPosition(v uint32) string {
	if v < 10 {
		return string(rune('0' + v))
	}
	return string([]byte{byte('0' + v/10), byte('0' + v%10)})
}

type storedGroupMember struct {
	Position uint32
	Nonce    []byte
	Address  AddressRecord
}

func (s *groupStore) members(ctx context.Context, record string, after int, limit int) ([]storedGroupMember, error) {
	if !uuidPattern.MatchString(record) || after < -1 || after > 63 {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if limit == 0 {
		limit = s.database.Policy().PageSize()
	}
	if limit < 1 || limit > s.database.Policy().MaximumPageSize() {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	var result []storedGroupMember
	e := s.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query("SELECT m.address_index,CASE WHEN typeof(m.nonce)='blob' AND length(m.nonce)=32 THEN m.nonce ELSE NULL END,a.sequence,a.record_id,a.operation,a.key_sequence,CASE WHEN typeof(a.address)='text' AND length(a.address)<=90 THEN a.address ELSE NULL END,CASE WHEN typeof(a.script)='blob' AND length(a.script)=34 THEN a.script ELSE NULL END,a.origin FROM wallet_groups g JOIN wallet_group_members m ON m.group_sequence=g.sequence JOIN wallet_addresses a ON a.sequence=m.address_sequence WHERE g.record_id=? AND m.address_index>? ORDER BY m.address_index LIMIT ?", limit, record, after, limit)
		if e != nil {
			return e
		}
		for _, row := range page.Rows {
			position, e := rowNumber(row, 0)
			if e != nil || position < 0 || position > 63 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			nonce, ok := row[1].([]byte)
			if !ok || len(nonce) != 32 {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			address, e := s.database.addressRecord(row[2:])
			if e != nil || address.Origin != MercaWeaveOrigin {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			result = append(result, storedGroupMember{uint32(position), bytes.Clone(nonce), address})
		}
		return nil
	})
	return result, e
}

func (s *groupStore) issue(ctx context.Context, operation, record string) (AddressRecord, error) {
	var address AddressRecord
	if !operationPattern.MatchString(operation) || !uuidPattern.MatchString(record) {
		return address, walletError(sdk.INVALID_PARAMETER)
	}
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if e := requireIssuance(tx); e != nil {
			return e
		}
		group, found, e := s.lookupTx(tx, record)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		prior, e := dbOne(tx, "SELECT group_sequence,address_sequence FROM wallet_group_issuance WHERE operation=?", operation)
		if e != nil {
			return e
		}
		var sequence int64
		if prior != nil {
			if len(prior) != 2 || prior[0] != group.Sequence {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			sequence, e = rowNumber(prior, 1)
			if e != nil {
				return e
			}
		} else {
			if group.Retired || group.State != "READY" {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			row, e := dbOne(tx, "SELECT m.address_sequence FROM wallet_group_members m WHERE m.group_sequence=? AND NOT EXISTS(SELECT 1 FROM wallet_group_issuance i WHERE i.address_sequence=m.address_sequence) ORDER BY m.address_index LIMIT 1", group.Sequence)
			if e != nil {
				return e
			}
			if row == nil {
				return walletError(sdk.ACCOUNTING_INCOMPLETE)
			}
			sequence, e = rowNumber(row, 0)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_group_issuance(operation,group_sequence,address_sequence) VALUES(?,?,?)", operation, group.Sequence, sequence); e != nil {
				return e
			}
			if e = walletAudit(tx, "GROUP_ADDRESS_DISTRIBUTED", map[string]any{"group": record, "address_sequence": sequence}, nil); e != nil {
				return e
			}
		}
		row, e := dbOne(tx, "SELECT "+addressColumns+" FROM wallet_addresses WHERE sequence=?", sequence)
		if e != nil {
			return e
		}
		address, e = s.database.addressRecord(row)
		return e
	})
	return address, e
}
func (s *groupStore) metadata(ctx context.Context, operation, record string, label *string, retire bool) (StoredGroup, error) {
	var result StoredGroup
	if !operationPattern.MatchString(operation) || !uuidPattern.MatchString(record) || (label == nil) == (!retire) || label != nil && groupLabel(*label) != nil {
		return result, walletError(sdk.INVALID_PARAMETER)
	}
	kind := "LABEL"
	if retire {
		kind = "RETIRE"
	}
	var labelValue any
	if label != nil {
		labelValue = *label
	}
	e := s.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if retire {
			if e := requireIssuance(tx); e != nil {
				return e
			}
		}
		group, found, e := s.lookupTx(tx, record)
		if e != nil {
			return e
		}
		if !found {
			return walletError(sdk.RECOVERY_INCOMPLETE)
		}
		prior, e := dbOne(tx, "SELECT group_sequence,kind,label FROM wallet_group_actions WHERE operation=?", operation)
		if e != nil {
			return e
		}
		if prior != nil {
			if len(prior) != 3 || prior[0] != group.Sequence || prior[1] != kind || prior[2] != labelValue {
				return walletError(sdk.RECOVERY_RECORD_CONFLICT)
			}
			result = group
			return nil
		}
		if _, e = tx.Exec("INSERT INTO wallet_group_actions(operation,group_sequence,kind,label) VALUES(?,?,?,?)", operation, group.Sequence, kind, labelValue); e != nil {
			return e
		}
		newLabel := group.Label
		if label != nil {
			newLabel = *label
		}
		retired := group.Retired || retire
		if _, e = tx.Exec("UPDATE wallet_groups SET label=?,retired=?,version=version+1 WHERE sequence=?", newLabel, retired, group.Sequence); e != nil {
			return e
		}
		if e = walletAudit(tx, "GROUP_"+kind, map[string]any{"group": record}, nil); e != nil {
			return e
		}
		result, _, e = s.lookupTx(tx, record)
		return e
	})
	return result, e
}
