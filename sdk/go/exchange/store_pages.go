// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"strings"
)

type PageKind string

const (
	WalletBindings      PageKind = "wallet_bindings"
	AccountingConsumers PageKind = "accounting_consumers"
	Operations          PageKind = "operations"
	Allocations         PageKind = "allocations"
	Deposits            PageKind = "deposits"
	FinancialOperations PageKind = "financial_operations"
)

type pageDefinition struct {
	table   string
	keys    []string
	columns string
	scoped  bool
}

var pageDefinitions = map[PageKind]pageDefinition{
	WalletBindings:      {"ex_wallets", []string{"alias"}, "alias,node,wallet,anchor,roles,custody,backup", false},
	AccountingConsumers: {"ex_event_consumers", []string{"id"}, "id", false},
	Operations:          {"ex_operations", []string{"id"}, "id,node,kind,details,state,owner", false},
	Allocations:         {"ex_allocations", []string{"id"}, "id,alias,customer,policy,label,state,genesis,script,address,groups,backup", true},
	Deposits:            {"ex_deposits", []string{"txid", "vout"}, "txid,vout,genesis,alias,allocation,units,coinbase,observation", true},
	FinancialOperations: {"ex_financial_ops", []string{"id"}, "id,alias,kind,details,state,receipt,txid,network_fee,customer_charge", true},
}

// PageCursor resumes an indexed scan; zero is before the first row. Index is used
// only for deposit outpoints. Multi-page exports do not prove financial readiness.
type PageCursor struct {
	Present bool
	Key     string
	Index   int64
}
type PageOptions struct {
	After PageCursor
	Limit int
}
type PageRecord struct {
	Values map[string]any
	Cursor PageCursor
}

// Page returns bounded copied SQL values using a closed catalogue of indexed
// read-only views. It never accepts application SQL or changes durable state.
func (s *Store) Page(ctx context.Context, kind PageKind, instance, alias string, options PageOptions) ([]PageRecord, error) {
	if e := identifiers(instance); e != nil {
		return nil, e
	}
	if alias != "" {
		if e := identifiers(alias); e != nil {
			return nil, e
		}
	}
	def, ok := pageDefinitions[kind]
	if !ok || def.scoped != (alias != "") {
		return nil, invalid()
	}
	limit := options.Limit
	p := s.Policy().normalized()
	if limit == 0 {
		limit = p.limits.page
	}
	if limit < 1 || limit > p.limits.maximumPage {
		return nil, invalid()
	}
	after := options.After
	if after.Present && (len(after.Key) > 128 || after.Index < 0) {
		return nil, invalid()
	}
	sql := "SELECT " + def.columns + " FROM " + def.table + " WHERE instance=?"
	args := []any{instance}
	if def.scoped {
		sql += " AND alias=?"
		args = append(args, alias)
	}
	if after.Present {
		sql += " AND (" + strings.Join(def.keys, ",") + ")>(?"
		args = append(args, after.Key)
		if len(def.keys) == 2 {
			sql += ",?"
			args = append(args, after.Index)
		}
		sql += ")"
	}
	sql += " ORDER BY " + strings.Join(def.keys, ",") + " LIMIT ?"
	args = append(args, limit)
	var records []PageRecord
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		page, e := tx.Query(sql, limit, args...)
		if e != nil {
			return e
		}
		if page.More {
			return financial(sdk.STORAGE_ERROR)
		}
		columns := strings.Split(def.columns, ",")
		records = make([]PageRecord, 0, len(page.Rows))
		for _, row := range page.Rows {
			if len(row) != len(columns) {
				return invalid()
			}
			values := make(map[string]any, len(columns))
			for i, name := range columns {
				values[name] = row[i]
			}
			key, ok := values[def.keys[0]].(string)
			if !ok {
				return invalid()
			}
			cursor := PageCursor{Present: true, Key: key}
			if len(def.keys) == 2 {
				var ok bool
				cursor.Index, ok = values[def.keys[1]].(int64)
				if !ok || cursor.Index < 0 {
					return invalid()
				}
			}
			records = append(records, PageRecord{values, cursor})
		}
		return nil
	})
	return records, e
}
