// SPDX-License-Identifier: MIT
package financialdb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"strconv"
	"strings"
)

var accountingFields = []string{"incoming", "outgoing", "credits", "network_fees", "customer_charges", "customer_network", "internal_incoming", "internal_outgoing", "withdrawal_fees", "consolidation_fees", "treasury_fees"}

func validateCounterNames(db executor, c catalogue, s storeSchema) error {
	expected := map[string]bool{}
	for _, id := range s.Tables {
		name := objectName(c.Statements[id])
		if name != "ex_storage_counts" {
			expected[name] = true
		}
	}
	p, e := db.Query("SELECT name,records FROM ex_storage_counts ORDER BY name", 1024)
	if e != nil {
		return e
	}
	if p.More || len(p.Rows) != len(expected) {
		return incompatible()
	}
	for _, r := range p.Rows {
		if len(r) != 2 {
			return incompatible()
		}
		name, ok := r[0].(string)
		n, good := r[1].(int64)
		if !ok || !good || n < 0 || !expected[name] {
			return incompatible()
		}
	}
	return nil
}

func digest(value any) (string, error) {
	raw, e := canonical.Encode(value, 32768)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:]), nil
}
func migrateExchange(db executor, c catalogue, s storeSchema, version int) error {
	actual, e := existing(db, "table")
	if e != nil {
		return e
	}
	tables, e := texts(c, s.Tables)
	if e != nil {
		return e
	}
	if version == 0 {
		if len(actual) != 0 {
			return incompatible()
		}
		for _, sql := range tables {
			if e = exec(db, sql); e != nil {
				return e
			}
		}
	} else {
		ids := s.Tables
		if version != s.Version {
			var ok bool
			ids, ok = s.History[strconv.Itoa(version)]
			if !ok {
				return incompatible()
			}
		}
		expected, e := texts(c, ids)
		if e != nil {
			return e
		}
		if !matches(actual, expected) {
			return incompatible()
		}
		for _, sql := range tables {
			if actual[objectName(sql)] == "" {
				if e = exec(db, sql); e != nil {
					return e
				}
			}
		}
		if version >= 6 && version <= 10 {
			if e = exec(db, "ALTER TABLE ex_financial_ops ADD COLUMN reconciliation_epoch INTEGER NOT NULL DEFAULT 0"); e != nil {
				return e
			}
		}
	}
	current, e := existing(db, "table")
	if e != nil {
		return e
	}
	if !matches(current, tables) {
		return incompatible()
	}
	for _, o := range s.Objects {
		if o.Type == "index" {
			if e = ensure(db, c.Statements[o.SQL], o.Type, o.Name, false); e != nil {
				return e
			}
		}
	}
	oldNames := map[string]bool{}
	if version != 0 {
		ids := s.Tables
		if version != s.Version {
			ids = s.History[strconv.Itoa(version)]
		}
		old, e := texts(c, ids)
		if e != nil {
			return e
		}
		for _, sql := range old {
			oldNames[objectName(sql)] = true
		}
	}
	for _, sql := range tables {
		name := objectName(sql)
		if name == "ex_storage_counts" {
			continue
		}
		if version < 9 || version < s.Version && !oldNames[name] {
			if _, e = db.Exec("INSERT INTO ex_storage_counts VALUES (?,(SELECT count(*) FROM "+name+"))", name); e != nil {
				return e
			}
		} else {
			r, e := one(db, "SELECT 1 FROM ex_storage_counts WHERE name=?", name)
			if e != nil {
				return e
			}
			if r == nil {
				return incompatible()
			}
		}
	}
	for _, o := range s.Objects {
		if o.Type == "trigger" && strings.HasPrefix(o.Name, "ex_count_") {
			if e = ensure(db, c.Statements[o.SQL], o.Type, o.Name, false); e != nil {
				return e
			}
		}
	}
	if version < 10 {
		if e = exec(db, "INSERT INTO ex_event_sequence_guard VALUES (1,0,'READY')"); e != nil {
			return e
		}
	}
	if version < 11 {
		if e = exec(db, "INSERT INTO ex_wallet_financial_epochs SELECT instance,alias,0 FROM ex_wallets"); e != nil {
			return e
		}
	}
	zero := map[string]string{}
	for _, field := range accountingFields {
		zero[field] = "0"
	}
	encoded, e := canonical.Encode(zero, 16384)
	if e != nil {
		return e
	}
	if version < 12 {
		if _, e = db.Exec("INSERT INTO ex_recon_state(instance,alias,phase,cursor,digest,totals) SELECT instance,alias,'UNINITIALIZED','null','',? FROM ex_wallets", string(encoded)); e != nil {
			return e
		}
	}
	if version < 17 {
		if e = upgradeTotals(db); e != nil {
			return e
		}
	}
	for _, o := range s.Objects {
		if o.Type == "trigger" {
			replace := version < 17 && (o.Name == "ex_recon_wallet" || o.Name == "ex_recon_financial_update")
			if e = ensure(db, c.Statements[o.SQL], o.Type, o.Name, replace); e != nil {
				return e
			}
		}
	}
	if version < 10 {
		if e = exec(db, "INSERT INTO ex_event_positions(sequence,event,instance) SELECT rowid,id,instance FROM ex_deposit_events ORDER BY rowid"); e != nil {
			return e
		}
		if e = upgradeConsumers(db); e != nil {
			return e
		}
		if e = exec(db, "INSERT INTO ex_replay_pending SELECT d.instance,d.event,p.sequence,count(*) FROM ex_event_delivery d JOIN ex_event_positions p ON d.event=p.event WHERE d.acknowledged=0 GROUP BY d.instance,d.event,p.sequence"); e != nil {
			return e
		}
	}
	return nil
}

// Historical data conversion uses indexed keyset pages; histories are never
// materialized into Go memory. SQL engine copying/counting remains deadline bound.
func upgradeTotals(db executor) error {
	instance, alias := "", ""
	for {
		p, e := db.Query("SELECT instance,alias,phase,CASE WHEN typeof(totals)='text' AND length(totals)<=16384 THEN totals ELSE NULL END FROM ex_recon_state WHERE (instance,alias)>(?,?) ORDER BY instance,alias LIMIT 128", 128, instance, alias)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			var ok bool
			instance, ok = r[0].(string)
			if !ok {
				return incompatible()
			}
			alias, ok = r[1].(string)
			if !ok {
				return incompatible()
			}
			phase, ok := r[2].(string)
			if !ok {
				return incompatible()
			}
			text, ok := r[3].(string)
			if !ok {
				return incompatible()
			}
			var totals map[string]string
			if json.Unmarshal([]byte(text), &totals) != nil {
				return incompatible()
			}
			encoded, e := canonical.Encode(totals, 16384)
			if e != nil || string(encoded) != text {
				return incompatible()
			}
			count := len(totals)
			if count != 6 && count != len(accountingFields) {
				return incompatible()
			}
			for i, field := range accountingFields {
				value, found := totals[field]
				if i < 6 || count == len(accountingFields) {
					if !found || len(value) == 0 {
						return incompatible()
					}
					for _, n := range value {
						if n < '0' || n > '9' {
							return incompatible()
						}
					}
				} else if found {
					return incompatible()
				}
			}
			if count == len(accountingFields) {
				continue
			}
			for _, field := range accountingFields {
				if _, ok := totals[field]; !ok {
					totals[field] = "0"
				}
			}
			if phase != "UNINITIALIZED" {
				phase = "DEPOSITS"
			}
			proof := ""
			if phase != "UNINITIALIZED" {
				proof, e = digest([]any{instance, alias, phase, nil, totals})
				if e != nil {
					return e
				}
			}
			encoded, e = canonical.Encode(totals, 16384)
			if e != nil {
				return e
			}
			if _, e = db.Exec("UPDATE ex_recon_state SET phase=?,cursor='null',digest=?,totals=?,processed_revision=-1 WHERE instance=? AND alias=?", phase, proof, string(encoded), instance, alias); e != nil {
				return e
			}
		}
		if len(p.Rows) < 128 {
			return nil
		}
	}
}
func upgradeConsumers(db executor) error {
	instance, consumer := "", ""
	for {
		p, e := db.Query("SELECT instance,id FROM ex_event_consumers WHERE (instance,id)>(?,?) ORDER BY instance,id LIMIT 128", 128, instance, consumer)
		if e != nil {
			return e
		}
		for _, r := range p.Rows {
			var ok bool
			instance, ok = r[0].(string)
			if !ok {
				return incompatible()
			}
			consumer, ok = r[1].(string)
			if !ok {
				return incompatible()
			}
			cursor, e := scalar(db, "SELECT coalesce(max(p.sequence),0) FROM ex_event_delivery d JOIN ex_event_positions p ON d.event=p.event WHERE d.instance=? AND d.consumer=?", instance, consumer)
			if e != nil {
				return e
			}
			gap, e := one(db, "SELECT 1 FROM ex_event_positions p LEFT JOIN ex_event_delivery d ON p.instance=d.instance AND p.event=d.event AND d.consumer=? WHERE p.instance=? AND p.sequence<=? AND d.event IS NULL LIMIT 1", consumer, instance, cursor)
			if e != nil {
				return e
			}
			if gap != nil {
				return incompatible()
			}
			proof, e := digest([]any{instance, consumer, cursor})
			if e != nil {
				return e
			}
			if _, e = db.Exec("INSERT INTO ex_consumer_offsets VALUES (?,?,?,?)", instance, consumer, cursor, proof); e != nil {
				return e
			}
		}
		if len(p.Rows) < 128 {
			return nil
		}
	}
}
