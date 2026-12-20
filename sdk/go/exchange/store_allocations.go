// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"slices"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// AddressPolicy selects native authorization. Classical addresses are excluded.
type AddressPolicy string

const (
	StandardPQ AddressPolicy = "STANDARD_PQ"
	MercaWeave AddressPolicy = "MERCAWEAVE"
)

func (p AddressPolicy) valid() bool { return p == StandardPQ || p == MercaWeave }

// AllocationRequest permanently binds an idempotent assignment request. An empty
// customer creates a pool entry; only an explicit customer assignment releases it.
type AllocationRequest struct {
	ID, Alias, Customer, NodeID string
	Policy                      AddressPolicy
	Rotate, UsePreallocated     bool
}

func (r AllocationRequest) details() (map[string]any, error) {
	if identifiers(r.ID, r.Alias, r.NodeID) != nil || r.Customer != "" && identifiers(r.Customer) != nil || !r.Policy.valid() || r.UsePreallocated && r.Customer == "" {
		return nil, invalid()
	}
	var customer any
	if r.Customer != "" {
		customer = r.Customer
	}
	return map[string]any{"kind": "allocation", "alias": r.Alias, "customer": customer, "policy": string(r.Policy), "rotate": r.Rotate, "use_preallocated": r.UsePreallocated, "node": r.NodeID}, nil
}

// Allocation is a copied durable record. Sensitive address/customer contents are
// redacted by formatting. A pool address cannot be released through Address.
type Allocation struct {
	id, alias, customer, label, state, genesis, address, script, groups, backup string
	policy                                                                      AddressPolicy
}

func (a Allocation) ID() string            { return a.id }
func (a Allocation) Alias() string         { return a.alias }
func (a Allocation) Customer() string      { return a.customer }
func (a Allocation) State() string         { return a.state }
func (a Allocation) Policy() AddressPolicy { return a.policy }
func (a Allocation) Label() string         { return a.label }
func (a Allocation) Address() (string, error) {
	if a.state != "READY" || a.customer == "" {
		return "", financial(sdk.AMBIGUOUS_BROADCAST)
	}
	return a.address, nil
}
func (a Allocation) GroupInfo() (any, error) {
	if a.groups == "" {
		return nil, nil
	}
	return decoded(a.groups)
}
func (a Allocation) BackupEvidence() (any, error) {
	if a.backup == "" {
		return nil, nil
	}
	return decoded(a.backup)
}
func (a Allocation) String() string   { return "ExchangeAllocation([CONTENTS REDACTED])" }
func (a Allocation) GoString() string { return a.String() }
func allocationRow(tx *sqlite.Tx, instance, id string) (Allocation, bool, error) {
	r, e := one(tx, "SELECT id,alias,customer,policy,label,state,genesis,script,address,groups,backup FROM ex_allocations WHERE instance=? AND id=?", instance, id)
	if e != nil || r == nil {
		return Allocation{}, false, e
	}
	if len(r) != 11 {
		return Allocation{}, false, invalid()
	}
	fields := make([]string, 11)
	for i, v := range r {
		if v == nil {
			continue
		}
		var ok bool
		fields[i], ok = v.(string)
		if !ok {
			return Allocation{}, false, invalid()
		}
	}
	a := Allocation{id: fields[0], alias: fields[1], customer: fields[2], policy: AddressPolicy(fields[3]), label: fields[4], state: fields[5], genesis: fields[6], script: fields[7], address: fields[8], groups: fields[9], backup: fields[10]}
	if !a.policy.valid() {
		return Allocation{}, false, invalid()
	}
	for _, s := range []string{a.groups, a.backup} {
		if s != "" {
			if _, e = decoded(s); e != nil {
				return Allocation{}, false, e
			}
		}
	}
	return a, true, nil
}
func (s *Store) Allocation(ctx context.Context, instance, request string) (Allocation, bool, error) {
	var a Allocation
	var found bool
	if identifiers(instance, request) != nil {
		return a, false, invalid()
	}
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT target FROM ex_allocation_requests WHERE instance=? AND id=?", instance, request)
		if e != nil || r == nil || r[0] == nil {
			return e
		}
		id, ok := r[0].(string)
		if !ok {
			return invalid()
		}
		a, found, e = allocationRow(tx, instance, id)
		return e
	})
	return a, found, e
}
func (s *Store) CustomerAllocation(ctx context.Context, instance, customer string) (Allocation, bool, error) {
	var a Allocation
	var found bool
	if identifiers(instance, customer) != nil {
		return a, false, invalid()
	}
	e := s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT allocation FROM ex_customer_addresses WHERE instance=? AND customer=?", instance, customer)
		if e != nil || r == nil {
			return e
		}
		id, ok := r[0].(string)
		if !ok {
			return invalid()
		}
		a, found, e = allocationRow(tx, instance, id)
		return e
	})
	return a, found, e
}
func (s *Store) PreallocationRequest(ctx context.Context, instance, request string, details any) error {
	if identifiers(instance, request) != nil {
		return invalid()
	}
	payload, e := Canonical(details)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT details,target FROM ex_allocation_requests WHERE instance=? AND id=?", instance, request)
		if e != nil {
			return e
		}
		if r != nil {
			if r[0] != payload || r[1] != nil {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if e = s.capacity(tx, "ex_allocation_requests"); e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO ex_allocation_requests VALUES (?,?,?,NULL)", instance, request, payload)
		return e
	})
}

// ReserveAllocation commits identity before issuance. New is false for every
// replay, including an interrupted issuance; a replay never authorizes another key.
func (s *Store) ReserveAllocation(ctx context.Context, instance string, request AllocationRequest, label string) (result Allocation, new bool, err error) {
	details, e := request.details()
	if e != nil {
		return result, false, e
	}
	if identifiers(instance) != nil || len(label) > 4096 || label == "" {
		return result, false, invalid()
	}
	payload, e := Canonical(details)
	if e != nil {
		return result, false, e
	}
	err = s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		prior, e := one(tx, "SELECT details,target FROM ex_allocation_requests WHERE instance=? AND id=?", instance, request.ID)
		if e != nil {
			return e
		}
		if prior != nil {
			if prior[0] != payload || prior[1] == nil {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			id, ok := prior[1].(string)
			if !ok {
				return invalid()
			}
			var found bool
			result, found, e = allocationRow(tx, instance, id)
			if e == nil && !found {
				return financial(sdk.RECONCILIATION_REQUIRED)
			}
			return e
		}
		wallet, e := one(tx, "SELECT node FROM ex_wallets WHERE instance=? AND alias=?", instance, request.Alias)
		if e != nil {
			return e
		}
		if len(wallet) != 1 || wallet[0] != request.NodeID {
			return financial(sdk.NETWORK_MISMATCH)
		}
		if e = s.capacity(tx, "ex_allocation_requests"); e != nil {
			return e
		}
		var current Allocation
		if request.Customer != "" {
			r, e := one(tx, "SELECT allocation FROM ex_customer_addresses WHERE instance=? AND customer=?", instance, request.Customer)
			if e != nil {
				return e
			}
			if r != nil {
				id, ok := r[0].(string)
				if !ok {
					return invalid()
				}
				var found bool
				current, found, e = allocationRow(tx, instance, id)
				if e != nil {
					return e
				}
				if !found || current.state != "READY" {
					return financial(sdk.RECONCILIATION_REQUIRED)
				}
			}
		}
		target := request.ID
		if current.id != "" && !request.Rotate {
			if current.alias != request.Alias || current.policy != request.Policy {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			target = current.id
			result = current
		} else {
			if request.UsePreallocated {
				r, e := one(tx, "SELECT id FROM ex_allocations WHERE instance=? AND alias=? AND policy=? AND customer IS NULL AND state='READY' ORDER BY id LIMIT 1", instance, request.Alias, string(request.Policy))
				if e != nil {
					return e
				}
				if r == nil {
					return financial(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
				var ok bool
				target, ok = r[0].(string)
				if !ok {
					return invalid()
				}
				change, e := tx.Exec("UPDATE ex_allocations SET customer=? WHERE instance=? AND id=? AND customer IS NULL", request.Customer, instance, target)
				if e != nil {
					return e
				}
				if change.Changes != 1 {
					return financial(sdk.DUPLICATE_OPERATION)
				}
			} else {
				if e = s.capacity(tx, "ex_allocations"); e != nil {
					return e
				}
				scope, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", instance)
				if e != nil {
					return e
				}
				if len(scope) != 1 {
					return financial(sdk.NETWORK_MISMATCH)
				}
				v, e := decoded(scope[0].(string))
				if e != nil {
					return e
				}
				m, ok := v.(map[string]any)
				if !ok {
					return invalid()
				}
				genesis, ok := m["genesis"].(string)
				if !ok {
					return invalid()
				}
				_, e = tx.Exec("INSERT INTO ex_allocations VALUES (?,?,?,?,?,?,'RESERVED',?,NULL,NULL,NULL,NULL)", instance, target, request.Alias, details["customer"], string(request.Policy), label, genesis)
				if e != nil {
					return e
				}
				new = true
			}
			if request.Customer != "" {
				if _, e = tx.Exec("INSERT INTO ex_customer_addresses VALUES (?,?,?) ON CONFLICT(instance,customer) DO UPDATE SET allocation=excluded.allocation", instance, request.Customer, target); e != nil {
					return e
				}
			}
		}
		if _, e = tx.Exec("INSERT INTO ex_allocation_requests VALUES (?,?,?,?)", instance, request.ID, payload, target); e != nil {
			return e
		}
		var found bool
		result, found, e = allocationRow(tx, instance, target)
		if e == nil && !found {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		return e
	})
	if sqlite.IsConstraint(err) {
		err = financial(sdk.DUPLICATE_OPERATION)
	}
	if err != nil {
		new = false
	}
	return
}
func (s *Store) AssociateAllocation(ctx context.Context, instance, id string, address addresses.Address, groups any) error {
	if identifiers(instance, id) != nil || !address.Valid() {
		return invalid()
	}
	payload, e := Canonical(groups)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		a, found, e := allocationRow(tx, instance, id)
		if e != nil {
			return e
		}
		if !found {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		script := hex.EncodeToString(address.ScriptPubKey())
		version := byte(2)
		if a.policy == MercaWeave {
			version = 3
		}
		if address.Network().GenesisHash() != a.genesis || address.WitnessVersion() != version {
			return financial(sdk.NETWORK_MISMATCH)
		}
		r, e := one(tx, "SELECT 1 FROM ex_internal_anchors WHERE genesis=? AND script=?", a.genesis, script)
		if e != nil {
			return e
		}
		if r != nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		if a.address != "" {
			if a.address != address.String() || a.script != script || a.groups != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		r2, e := tx.Exec("UPDATE ex_allocations SET address=?,script=?,groups=?,state='GENERATED' WHERE instance=? AND id=? AND state='RESERVED'", address.String(), script, payload, instance, id)
		if e == nil && r2.Changes != 1 {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		return e
	})
}
func (s *Store) PlanAllocationBackup(ctx context.Context, instance, id string, plan any) error {
	if identifiers(instance, id) != nil {
		return invalid()
	}
	payload, e := Canonical(plan)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		a, ok, e := allocationRow(tx, instance, id)
		if e != nil {
			return e
		}
		if !ok || a.state != "GENERATED" {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		if a.backup != "" {
			if a.backup != payload {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		_, e = tx.Exec("UPDATE ex_allocations SET backup=? WHERE instance=? AND id=?", payload, instance, id)
		return e
	})
}

// FinishAllocation records controller-verified backup evidence. This low-level
// transition alone cannot establish current wallet or exchange financial readiness.
func (s *Store) FinishAllocation(ctx context.Context, instance, id string, backup any) error {
	if identifiers(instance, id) != nil {
		return invalid()
	}
	payload, e := Canonical(backup)
	if e != nil {
		return e
	}
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		r, e := tx.Exec("UPDATE ex_allocations SET state='READY',backup=? WHERE instance=? AND id=? AND state='GENERATED'", payload, instance, id)
		if e == nil && r.Changes != 1 {
			return financial(sdk.RECONCILIATION_REQUIRED)
		}
		return e
	})
}

type AssignedScript struct{ AllocationID, Customer, Script, State string }

func (s *Store) AssignedScripts(ctx context.Context, instance, alias string) (out []AssignedScript, err error) {
	if identifiers(instance, alias) != nil {
		return nil, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		n := s.state.policy.limits.materialized
		p, e := tx.Query("SELECT id,customer,script,state FROM ex_allocations WHERE instance=? AND alias=? AND customer IS NOT NULL AND script IS NOT NULL ORDER BY id LIMIT ?", n, instance, alias, n+1)
		if e != nil {
			return e
		}
		if p.More {
			return financial(sdk.STORAGE_ERROR)
		}
		for _, r := range p.Rows {
			out = append(out, AssignedScript{r[0].(string), r[1].(string), r[2].(string), r[3].(string)})
		}
		return nil
	})
	return
}

// ProtectInternalDestination permanently separates an explicitly registered
// treasury anchor from customer deposits. Controllers must independently recheck
// current Core ownership before calling this storage transition.
func (s *Store) ProtectInternalDestination(ctx context.Context, instance, alias string, destination addresses.Address) error {
	if identifiers(instance, alias) != nil || !destination.Valid() || destination.WitnessVersion() != 2 {
		return invalid()
	}
	scope, e := NetworkScope(destination.Network())
	if e != nil {
		return e
	}
	payload, e := Canonical(scope)
	if e != nil {
		return e
	}
	script := hex.EncodeToString(destination.ScriptPubKey())
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		identity, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", instance)
		if e != nil {
			return e
		}
		w, e := one(tx, "SELECT anchor,roles FROM ex_wallets WHERE instance=? AND alias=?", instance, alias)
		if e != nil {
			return e
		}
		if len(identity) != 1 || identity[0] != payload || len(w) != 2 || w[0] != destination.String() {
			return financial(sdk.NETWORK_MISMATCH)
		}
		raw, e := decoded(w[1].(string))
		if e != nil {
			return e
		}
		roles, ok := raw.([]any)
		if !ok || !slices.Contains(roles, any("hot")) && !slices.Contains(roles, any("cold")) {
			return financial(sdk.NETWORK_MISMATCH)
		}
		genesis := destination.Network().GenesisHash()
		merchant, e := one(tx, "SELECT 1 FROM m_addresses WHERE genesis=? AND script=?", genesis, script)
		if e != nil {
			return e
		}
		if merchant != nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		r, e := one(tx, "SELECT 1 FROM ex_allocations WHERE genesis=? AND script=?", genesis, script)
		if e != nil {
			return e
		}
		if r != nil {
			return financial(sdk.DUPLICATE_OPERATION)
		}
		old, e := one(tx, "SELECT instance,alias,address FROM ex_internal_anchors WHERE genesis=? AND script=?", genesis, script)
		if e != nil {
			return e
		}
		if old != nil {
			if old[0] != instance || old[1] != alias || old[2] != destination.String() {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		_, e = tx.Exec("INSERT INTO ex_internal_anchors VALUES (?,?,?,?,?)", genesis, script, instance, alias, destination.String())
		return e
	})
}
