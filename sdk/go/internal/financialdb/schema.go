// SPDX-License-Identifier: MIT
// Package financialdb owns accepted SQLite schema lifecycle. It is internal;
// schema access never provides public arbitrary financial mutation authority.
package financialdb

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed schema.json
var schemaJSON string

type schemaObject struct {
	Type, Name string
	SQL        int
}
type storeSchema struct {
	Version, Application int
	Objects              []schemaObject
	Tables               []int
	History              map[string][]int
}
type catalogue struct {
	Statements []string
	Stores     map[string]storeSchema
}
type executor interface {
	Exec(string, ...any) (sqlite.Result, error)
	Query(string, int, ...any) (sqlite.Page, error)
}

func incompatible() error { return failure.New(sdk.UNQUALIFIED_COMPATIBILITY) }
func damaged() error      { return failure.New(sdk.INVALID_RECOVERY_RECORD) }
func one(db executor, sql string, args ...any) ([]any, error) {
	p, e := db.Query(sql, 1, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, damaged()
	}
	if len(p.Rows) == 0 {
		return nil, nil
	}
	return p.Rows[0], nil
}
func scalar(db executor, sql string, args ...any) (int64, error) {
	r, e := one(db, sql, args...)
	if e != nil {
		return 0, e
	}
	if len(r) != 1 {
		return 0, damaged()
	}
	v, ok := r[0].(int64)
	if !ok {
		return 0, damaged()
	}
	return v, nil
}
func exec(db executor, statements ...string) error {
	for _, sql := range statements {
		if _, e := db.Exec(sql); e != nil {
			return e
		}
	}
	return nil
}
func objectName(sql string) string {
	words := strings.Fields(sql)
	if len(words) < 3 {
		return ""
	}
	if words[1] == "UNIQUE" && len(words) > 3 {
		return words[3]
	}
	return words[2]
}
func existing(db executor, kind string) (map[string]string, error) {
	sql := "SELECT name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%'"
	args := []any{}
	if kind != "" {
		sql += " AND type=?"
		args = append(args, kind)
	}
	p, e := db.Query(sql, 1024, args...)
	if e != nil {
		return nil, e
	}
	if p.More {
		return nil, incompatible()
	}
	out := map[string]string{}
	for _, r := range p.Rows {
		if len(r) != 2 {
			return nil, incompatible()
		}
		name, ok := r[0].(string)
		text, good := r[1].(string)
		if !ok || !good || len(text) > 65536 {
			return nil, incompatible()
		}
		out[name] = text
	}
	return out, nil
}
func matches(actual map[string]string, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for _, s := range expected {
		if actual[objectName(s)] != s {
			return false
		}
	}
	return true
}
func texts(c catalogue, ids []int) ([]string, error) {
	out := make([]string, len(ids))
	for i, n := range ids {
		if n < 0 || n >= len(c.Statements) {
			return nil, incompatible()
		}
		out[i] = c.Statements[n]
	}
	return out, nil
}
func finalStatements(c catalogue, s storeSchema) ([]string, error) {
	ids := make([]int, len(s.Objects))
	for i, o := range s.Objects {
		ids[i] = o.SQL
	}
	return texts(c, ids)
}
func ensure(db executor, sql, kind, name string, replace bool) error {
	r, e := one(db, "SELECT sql FROM sqlite_master WHERE type=? AND name=?", kind, name)
	if e != nil {
		return e
	}
	if r != nil {
		if r[0] == sql {
			return nil
		}
		if !replace {
			return incompatible()
		}
		if e = exec(db, "DROP "+kind+" "+name); e != nil {
			return e
		}
	}
	return exec(db, sql)
}

// Open validates exact historical/current objects before exposing a connection.
// Migration uses the existing cgo engine and its cancellation/progress handler;
// no subprocess or reference-language runtime is involved. Identity is canonical
// public JSON for exclusive new wallets, empty for an existing wallet/exchange.
func Open(ctx context.Context, path, kind, identity string, options sqlite.Options, migrationTimeout time.Duration) (*sqlite.DB, error) {
	if ctx == nil || !filepath.IsAbs(path) || (kind != "wallet" && kind != "exchange") || len(identity) > 4096 || migrationTimeout < time.Second || migrationTimeout > 24*time.Hour {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	var c catalogue
	if e := json.Unmarshal([]byte(schemaJSON), &c); e != nil {
		return nil, incompatible()
	}
	s := c.Stores[kind]
	if s.Version == 0 {
		return nil, incompatible()
	}
	if kind == "wallet" {
		if identity == "" {
			options.Mode = sqlite.Existing
		} else {
			options.Mode = sqlite.Exclusive
		}
	} else {
		if identity != "" {
			return nil, failure.New(sdk.INVALID_PARAMETER)
		}
		options.Mode = sqlite.CreateOrOpen
	}
	options.Timeout = migrationTimeout
	db, e := sqlite.Open(ctx, path, options)
	if e != nil {
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			db.Close()
		}
	}()
	initial, e := db.Query(ctx, "PRAGMA user_version", 1)
	if e != nil || len(initial.Rows) != 1 {
		return nil, incompatible()
	}
	old, ok := initial.Rows[0][0].(int64)
	if !ok {
		return nil, incompatible()
	}
	if kind == "wallet" && old > 0 && old < 15 {
		for _, sql := range []string{"PRAGMA foreign_keys=OFF", "PRAGMA legacy_alter_table=ON"} {
			if _, e = db.Exec(ctx, sql); e != nil {
				return nil, e
			}
		}
	}
	if _, e = db.Exec(ctx, "PRAGMA temp_store=FILE"); e != nil {
		return nil, e
	}
	migrationCtx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()
	_, e = db.Transaction(migrationCtx, func(tx *sqlite.Tx) error {
		version, e := scalar(tx, "PRAGMA user_version")
		if e != nil {
			return e
		}
		application, e := scalar(tx, "PRAGMA application_id")
		if e != nil {
			return e
		}
		if version < 0 || version > int64(s.Version) || application != int64(s.Application) && !(version == 0 && application == 0) {
			return incompatible()
		}
		if version != int64(s.Version) {
			if e = db.Space(); e != nil {
				return e
			}
		}
		if kind == "wallet" {
			e = migrateWallet(tx, c, s, int(version), identity)
		} else if version != int64(s.Version) {
			e = migrateExchange(tx, c, s, int(version))
		}
		if e != nil {
			return e
		}
		all, e := existing(tx, "")
		if e != nil {
			return e
		}
		expected, e := finalStatements(c, s)
		if e != nil {
			return e
		}
		if !matches(all, expected) {
			return incompatible()
		}
		if kind == "exchange" {
			if e = validateCounterNames(tx, c, s); e != nil {
				return e
			}
		}
		if version != int64(s.Version) {
			r, e := one(tx, "PRAGMA foreign_key_check")
			if e != nil {
				return e
			}
			if r != nil {
				return damaged()
			}
		}
		if version == int64(s.Version) {
			return nil
		}
		return exec(tx, "PRAGMA application_id="+strconv.Itoa(s.Application), "PRAGMA user_version="+strconv.Itoa(s.Version))
	})
	if e != nil {
		return nil, e
	}
	for _, sql := range []string{"PRAGMA legacy_alter_table=OFF", "PRAGMA foreign_keys=ON"} {
		if _, e = db.Exec(ctx, sql); e != nil {
			return nil, e
		}
	}
	check, e := db.Query(ctx, "PRAGMA foreign_keys", 1)
	if e != nil || len(check.Rows) != 1 || check.Rows[0][0] != int64(1) {
		return nil, damaged()
	}
	success = true
	return db, nil
}

func cursorProof(db executor, name string) error {
	r, e := one(db, "SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,revision FROM wallet_checkpoints WHERE name=?", name)
	if e != nil {
		return e
	}
	if len(r) != 2 {
		return damaged()
	}
	payload, ok := r[0].([]byte)
	revision, good := r[1].(int64)
	if !ok || !good || revision < 0 {
		return damaged()
	}
	id, e := one(db, "SELECT CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(id) != 1 {
		return damaged()
	}
	identity, ok := id[0].(string)
	if !ok {
		return damaged()
	}
	var rev [8]byte
	binary.LittleEndian.PutUint64(rev[:], uint64(revision))
	h := sha256.New()
	h.Write([]byte("Mercatura/SDK6/SyncCursor/v1\x00"))
	h.Write([]byte(identity))
	h.Write([]byte("\x00" + name + "\x00"))
	h.Write(rev[:])
	h.Write(payload)
	_, e = db.Exec("INSERT INTO wallet_cursor_integrity VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET digest=excluded.digest,revision=excluded.revision", name, hex.EncodeToString(h.Sum(nil)), revision)
	return e
}
func bootstrap(db executor, addressTarget, outputTarget int64) error {
	done := addressTarget == 0 && outputTarget == 0
	data, e := canonical.Encode(map[string]any{"address_after": 0, "address_target": addressTarget, "output_after": 0, "output_target": outputTarget, "done": done}, 16384)
	if e != nil {
		return e
	}
	_, e = db.Exec("INSERT INTO wallet_checkpoints VALUES('__sdk6_bootstrap',?,?,0)", data, done)
	return e
}
func migrateWallet(db executor, c catalogue, s storeSchema, version int, identity string) error {
	if version == 0 {
		actual, e := existing(db, "")
		if e != nil {
			return e
		}
		if identity == "" || len(actual) != 0 {
			return damaged()
		}
		for _, kind := range []string{"table", "index", "trigger"} {
			for _, o := range s.Objects {
				if o.Type == kind {
					if e = exec(db, c.Statements[o.SQL]); e != nil {
						return e
					}
				}
			}
		}
		if e = exec(db, "INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)", "INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)"); e != nil {
			return e
		}
		if e = bootstrap(db, 0, 0); e != nil {
			return e
		}
		var record struct {
			WalletID string `json:"wallet_id"`
		}
		if json.Unmarshal([]byte(identity), &record) != nil || len(record.WalletID) != 36 {
			return damaged()
		}
		if _, e = db.Exec("INSERT INTO wallet_identity VALUES(1,?,?)", record.WalletID, identity); e != nil {
			return e
		}
	} else if version < s.Version {
		ids, ok := s.History[strconv.Itoa(version)]
		if !ok {
			return incompatible()
		}
		expected, e := texts(c, ids)
		if e != nil {
			return e
		}
		actual, e := existing(db, "")
		if e != nil {
			return e
		}
		if !matches(actual, expected) {
			return incompatible()
		}
		if version < 15 {
			v14, e := texts(c, s.History["14"])
			if e != nil || len(v14) < len(expected) {
				return incompatible()
			}
			for _, sql := range v14[len(expected):] {
				if e = exec(db, sql); e != nil {
					return e
				}
			}
			high, e := one(db, "SELECT seq FROM sqlite_sequence WHERE name='wallet_addresses'")
			if e != nil {
				return e
			}
			maximum, e := scalar(db, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
			if e != nil {
				return e
			}
			var highValue int64
			if high != nil {
				var ok bool
				highValue, ok = high[0].(int64)
				if !ok || highValue < maximum {
					return damaged()
				}
			} else if maximum != 0 {
				return damaged()
			}
			if e = exec(db, "DROP TRIGGER address_no_update", "DROP TRIGGER address_no_delete", "ALTER TABLE wallet_addresses RENAME TO __sdk7_previous_addresses"); e != nil {
				return e
			}
			found := false
			for _, o := range s.Objects {
				if o.Name == "wallet_addresses" {
					found = true
					if e = exec(db, c.Statements[o.SQL]); e != nil {
						return e
					}
				}
			}
			if !found {
				return incompatible()
			}
			if e = exec(db, "INSERT INTO wallet_addresses SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM __sdk7_previous_addresses ORDER BY sequence", "DROP TABLE __sdk7_previous_addresses"); e != nil {
				return e
			}
			for _, sql := range v14 {
				if strings.HasPrefix(sql, "CREATE TRIGGER address_no_") {
					if e = exec(db, sql); e != nil {
						return e
					}
				}
			}
			if high != nil {
				changed, e := db.Exec("UPDATE sqlite_sequence SET seq=? WHERE name='wallet_addresses'", highValue)
				if e != nil {
					return e
				}
				if changed.Changes == 0 {
					if _, e = db.Exec("INSERT INTO sqlite_sequence(name,seq) VALUES('wallet_addresses',?)", highValue); e != nil {
						return e
					}
				}
			}
		}
		now, e := existing(db, "")
		if e != nil {
			return e
		}
		for _, kind := range []string{"table", "index", "trigger"} {
			for _, o := range s.Objects {
				if o.Type == kind && now[o.Name] == "" {
					if e = exec(db, c.Statements[o.SQL]); e != nil {
						return e
					}
				}
			}
		}
		if version < 6 {
			if version < 5 {
				if e = exec(db, "INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)"); e != nil {
					return e
				}
			}
			if e = exec(db, "UPDATE wallet_sync SET state='UNSYNCED',revision=revision+1 WHERE singleton=1", "INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)"); e != nil {
				return e
			}
			addresses, e := scalar(db, "SELECT coalesce(max(sequence),0) FROM wallet_addresses")
			if e != nil {
				return e
			}
			outputs, e := scalar(db, "SELECT coalesce(max(sequence),0) FROM wallet_outputs")
			if e != nil {
				return e
			}
			if e = bootstrap(db, addresses, outputs); e != nil {
				return e
			}
		}
	}
	r, e := one(db, "SELECT id,CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1")
	if e != nil {
		return e
	}
	if len(r) != 2 {
		return damaged()
	}
	payload, ok := r[1].(string)
	if !ok || identity != "" && payload != identity {
		return damaged()
	}
	if version < 7 {
		for _, name := range []string{"__sdk6_bootstrap", "__sdk6_chain", "__sdk6_reorg", "__sdk6_mempool_transaction"} {
			r, e := one(db, "SELECT 1 FROM wallet_checkpoints WHERE name=?", name)
			if e != nil {
				return e
			}
			if r != nil {
				if e = cursorProof(db, name); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
