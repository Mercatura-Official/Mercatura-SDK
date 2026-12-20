// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
)

func (s *Store) BindInstance(ctx context.Context, identity Identity) error {
	if !identity.Valid() {
		return invalid()
	}
	scope, e := NetworkScope(identity.Network())
	if e != nil {
		return e
	}
	payload, e := Canonical(scope)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", identity.InstanceID())
		if e != nil {
			return e
		}
		if r != nil && r[0] != payload {
			return financial(sdk.NETWORK_MISMATCH)
		}
		if r == nil {
			n, e := integer(tx, "SELECT count(*) FROM ex_instances")
			if e != nil {
				return e
			}
			if n >= int64(s.state.policy.limits.instances) {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		_, e = tx.Exec("INSERT OR IGNORE INTO ex_instances VALUES (?,?)", identity.InstanceID(), payload)
		return e
	})
}
func (s *Store) BindNode(ctx context.Context, instance string, node NodeBinding) error {
	if e := identifiers(instance); e != nil {
		return e
	}
	record, e := node.record()
	if e != nil {
		return e
	}
	payload, e := Canonical(record)
	if e != nil {
		return e
	}
	scope, e := Canonical(record["scope"])
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		owner, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", instance)
		if e != nil {
			return e
		}
		if len(owner) != 1 || owner[0] != scope {
			return financial(sdk.NETWORK_MISMATCH)
		}
		r, e := one(tx, "SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?", instance, node.NodeID)
		if e != nil {
			return e
		}
		if r != nil && r[0] != payload {
			return financial(sdk.NETWORK_MISMATCH)
		}
		if r == nil {
			n, e := integer(tx, "SELECT count(*) FROM ex_nodes WHERE instance=?", instance)
			if e != nil {
				return e
			}
			if n >= int64(s.state.policy.limits.nodes) {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		_, e = tx.Exec("INSERT OR IGNORE INTO ex_nodes VALUES (?,?,?)", instance, node.NodeID, payload)
		return e
	})
}

type WalletRegistration struct {
	Alias, NodeID, Wallet, Anchor, Custody string
	Roles                                  []string
}
type WalletBinding struct {
	Alias, NodeID, Wallet, Anchor, Custody string
	Roles                                  []string
	Backup                                 any
}

func (s *Store) BindWallet(ctx context.Context, instance string, binding WalletRegistration) error {
	if e := identifiers(instance, binding.Alias, binding.NodeID); e != nil {
		return e
	}
	if !coreWalletPattern.MatchString(binding.Wallet) || len(binding.Anchor) > 90 || len(binding.Roles) == 0 || len(binding.Roles) > 4096 || (binding.Custody != "online_signer" && binding.Custody != "watch_only" && binding.Custody != "separately_controlled_online") {
		return invalid()
	}
	roles := slices.Clone(binding.Roles)
	for _, r := range roles {
		if r != "deposit" && r != "hot" && r != "cold" && r != "monitoring" {
			return invalid()
		}
	}
	slices.Sort(roles)
	roles = slices.Compact(roles)
	payload, e := Canonical(roles)
	if e != nil {
		return e
	}
	e = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		endpoint, e := one(tx, "SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?", instance, binding.NodeID)
		if e != nil {
			return e
		}
		if len(endpoint) != 1 {
			return financial(sdk.NETWORK_MISMATCH)
		}
		expected := []any{binding.NodeID, binding.Wallet, binding.Anchor, payload, binding.Custody, endpoint[0]}
		existing, e := one(tx, "SELECT node,wallet,anchor,roles,custody,endpoint FROM ex_wallets WHERE instance=? AND alias=?", instance, binding.Alias)
		if e != nil {
			return e
		}
		if existing != nil {
			for i, v := range expected {
				if existing[i] != v {
					return financial(sdk.DUPLICATE_OPERATION)
				}
			}
			return nil
		}
		if maximum := s.state.policy.limits.wallets; maximum != 0 {
			n, e := integer(tx, "SELECT count(*) FROM ex_wallets WHERE instance=?", instance)
			if e != nil {
				return e
			}
			if n >= maximum {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		args := append([]any{instance, binding.Alias}, expected...)
		_, e = tx.Exec("INSERT INTO ex_wallets VALUES(?,?,?,?,?,?,?,?,NULL)", args...)
		return e
	})
	if sqlite.IsConstraint(e) {
		return financial(sdk.DUPLICATE_OPERATION)
	}
	return e
}
func walletBinding(r []any) (WalletBinding, error) {
	if len(r) != 7 {
		return WalletBinding{}, invalid()
	}
	fields := [6]string{}
	for i := range 6 {
		v, ok := r[i].(string)
		if !ok {
			return WalletBinding{}, invalid()
		}
		fields[i] = v
	}
	v, e := decoded(fields[4])
	if e != nil {
		return WalletBinding{}, e
	}
	list, ok := v.([]any)
	if !ok {
		return WalletBinding{}, invalid()
	}
	roles := make([]string, len(list))
	for i, v := range list {
		var ok bool
		roles[i], ok = v.(string)
		if !ok {
			return WalletBinding{}, invalid()
		}
	}
	var backup any
	if r[6] != nil {
		text, ok := r[6].(string)
		if !ok {
			return WalletBinding{}, invalid()
		}
		backup, e = decoded(text)
		if e != nil {
			return WalletBinding{}, e
		}
	}
	return WalletBinding{Alias: fields[0], NodeID: fields[1], Wallet: fields[2], Anchor: fields[3], Roles: roles, Custody: fields[5], Backup: backup}, nil
}
func (s *Store) Wallets(ctx context.Context, instance, alias string) ([]WalletBinding, error) {
	if e := identifiers(instance); e != nil {
		return nil, e
	}
	if alias != "" {
		if e := identifiers(alias); e != nil {
			return nil, e
		}
	}
	var records []WalletBinding
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		sql := "SELECT alias,node,wallet,anchor,roles,custody,backup FROM ex_wallets WHERE instance=?"
		args := []any{instance}
		if alias != "" {
			sql += " AND alias=?"
			args = append(args, alias)
		}
		maximum := s.state.policy.limits.materialized
		sql += " ORDER BY alias LIMIT ?"
		args = append(args, maximum+1)
		p, e := tx.Query(sql, maximum, args...)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		records = make([]WalletBinding, 0, len(p.Rows))
		for _, r := range p.Rows {
			binding, e := walletBinding(r)
			if e != nil {
				return e
			}
			records = append(records, binding)
		}
		return nil
	})
	return records, e
}

// RecordBackup stores verification evidence supplied by the approved backup
// controller. Recording an arbitrary object alone never enables financial readiness.
func (s *Store) RecordBackup(ctx context.Context, instance, alias string, evidence any) error {
	if e := identifiers(instance, alias); e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		payload, e := Canonical(evidence)
		if e != nil {
			return e
		}
		r, e := tx.Exec("UPDATE ex_wallets SET backup=? WHERE instance=? AND alias=?", payload, instance, alias)
		if e != nil {
			return e
		}
		if r.Changes != 1 {
			return financial(sdk.UNQUALIFIED_COMPATIBILITY)
		}
		return nil
	})
}
