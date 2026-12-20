// SPDX-License-Identifier: MIT
package merchant

import (
	"context"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/merchantaccess"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"slices"
)

type ProcessorMode string

const (
	SingleMerchant               ProcessorMode = "SINGLE_MERCHANT"
	NoncustodialProcessor        ProcessorMode = "NONCUSTODIAL_PROCESSOR"
	AuthorizedCustodialProcessor ProcessorMode = "AUTHORIZED_CUSTODIAL_PROCESSOR"
	WatchOnlyGateway             ProcessorMode = "WATCH_ONLY_GATEWAY"
)

// ProcessorPolicy is explicit deployment intent. Zero is invalid; a configured
// financial role still grants no operation, signature or submission authority.
type ProcessorPolicy struct {
	Mode                                     ProcessorMode
	SpendingPolicyID, CustodyAuthorizationID string
}

func (p ProcessorPolicy) validate() error {
	switch p.Mode {
	case SingleMerchant, NoncustodialProcessor, AuthorizedCustodialProcessor, WatchOnlyGateway:
	default:
		return invalid()
	}
	for _, v := range []string{p.SpendingPolicyID, p.CustodyAuthorizationID} {
		if v != "" && identifiers(v) != nil {
			return invalid()
		}
	}
	if (p.Mode == NoncustodialProcessor || p.Mode == WatchOnlyGateway) && (p.SpendingPolicyID != "" || p.CustodyAuthorizationID != "") {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if p.Mode == AuthorizedCustodialProcessor && (p.SpendingPolicyID == "" || p.CustodyAuthorizationID == "") {
		return financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return nil
}
func (p ProcessorPolicy) FinancialRoleAvailable() bool {
	return (p.Mode == SingleMerchant || p.Mode == AuthorizedCustodialProcessor) && p.SpendingPolicyID != ""
}
func (p ProcessorPolicy) Record() (map[string]any, error) {
	if e := p.validate(); e != nil {
		return nil, e
	}
	var spending, custody any
	if p.SpendingPolicyID != "" {
		spending = p.SpendingPolicyID
	}
	if p.CustodyAuthorizationID != "" {
		custody = p.CustodyAuthorizationID
	}
	return map[string]any{"mode": string(p.Mode), "spending_policy_id": spending, "custody_authorization_id": custody}, nil
}
func policyFrom(v any) (ProcessorPolicy, error) {
	m, ok := v.(map[string]any)
	if !ok || len(m) != 3 {
		return ProcessorPolicy{}, invalid()
	}
	mode, ok := m["mode"].(string)
	if !ok {
		return ProcessorPolicy{}, invalid()
	}
	p := ProcessorPolicy{Mode: ProcessorMode(mode)}
	for key, target := range map[string]*string{"spending_policy_id": &p.SpendingPolicyID, "custody_authorization_id": &p.CustodyAuthorizationID} {
		value, present := m[key]
		if !present {
			return p, invalid()
		}
		if value != nil {
			t, ok := value.(string)
			if !ok || identifiers(t) != nil {
				return p, invalid()
			}
			*target = t
		}
	}
	return p, p.validate()
}
func profileName(deployment string) (string, error) {
	if identifiers(deployment) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{deployment})
	return "merchant-processor-" + digest, e
}
func roleName(deployment, wallet string) (string, error) {
	if identifiers(deployment, wallet) != nil {
		return "", invalid()
	}
	digest, e := recordHash([]any{deployment, wallet})
	return "merchant-processor-wallet-" + digest, e
}

// Processor borrows only public scoped storage. It starts no server or worker,
// retains no wallet and does not create financial authority during construction.
type Processor struct {
	store      *Store
	deployment string
}

func NewProcessor(store *Store, deployment string) (*Processor, error) {
	if e := store.valid(); e != nil {
		return nil, e
	}
	if identifiers(deployment) != nil {
		return nil, invalid()
	}
	return &Processor{store, deployment}, nil
}
func (p *Processor) valid() error {
	if p == nil || p.store == nil || identifiers(p.deployment) != nil {
		return invalid()
	}
	return p.store.valid()
}
func (p *Processor) Configure(ctx context.Context, merchant string, policy ProcessorPolicy, authorize bool) (*Scope, error) {
	if e := p.valid(); e != nil {
		return nil, e
	}
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(merchant) != nil {
		return nil, invalid()
	}
	pr, e := policy.Record()
	if e != nil {
		return nil, e
	}
	name, e := profileName(p.deployment)
	if e != nil {
		return nil, e
	}
	scope, e := exchange.NetworkScope(p.store.identity.Network())
	if e != nil {
		return nil, e
	}
	value := map[string]any{"schema_version": int64(1), "deployment": p.deployment, "merchant": merchant, "scope": scope, "policy": pr}
	e = p.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := p.store.merchant(tx, merchant, true); e != nil {
			return e
		}
		first, e := one(tx, "SELECT merchant,value FROM m_checkpoints WHERE instance=? AND name=? ORDER BY merchant LIMIT 1", p.store.instance, name)
		if e != nil {
			return e
		}
		if first != nil {
			text, ok := first[1].(string)
			if !ok {
				return invalid()
			}
			prior, e := object(text)
			if e != nil {
				return e
			}
			original, e := policyFrom(prior["policy"])
			if e != nil {
				return e
			}
			if original.Mode != policy.Mode {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			if policy.Mode == SingleMerchant && first[0] != merchant {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
		}
		rev, old, e := p.store.checkpoint(tx, merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev >= 0 {
			if !same(old, value) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		return p.store.saveCheckpoint(tx, merchant, name, -1, value)
	})
	if e != nil {
		return nil, e
	}
	return p.Scope(ctx, merchant)
}
func (p *Processor) Scope(ctx context.Context, merchant string) (*Scope, error) {
	if e := p.valid(); e != nil {
		return nil, e
	}
	if identifiers(merchant) != nil {
		return nil, invalid()
	}
	s := &Scope{store: p.store, deployment: p.deployment, merchant: merchant}
	e := p.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		policy, e := s.profile(tx)
		if e != nil {
			return e
		}
		s.policy = policy
		return nil
	})
	if e != nil {
		return nil, e
	}
	return s, nil
}
func (p *Processor) AssignWallet(ctx context.Context, merchant, wallet string, roles []string, authorize bool) ([]string, error) {
	if e := p.valid(); e != nil {
		return nil, e
	}
	if !authorize {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	scope, e := p.Scope(ctx, merchant)
	if e != nil {
		return nil, e
	}
	binding, e := p.store.Wallet(ctx, merchant, wallet)
	if e != nil {
		return nil, e
	}
	if len(roles) < 1 || len(roles) > 4 {
		return nil, invalid()
	}
	seen := map[string]bool{}
	for _, role := range roles {
		if !contains(binding.capabilities, role) || seen[role] {
			return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		seen[role] = true
	}
	canonicalRoles := []string{}
	for _, r := range []string{"monitor", "issue", "spend", "offline_sign"} {
		if seen[r] {
			canonicalRoles = append(canonicalRoles, r)
		}
	}
	if (seen["spend"] || seen["offline_sign"]) && !scope.policy.FinancialRoleAvailable() {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if scope.policy.Mode == WatchOnlyGateway && (len(canonicalRoles) != 1 || canonicalRoles[0] != "monitor") {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	pr, e := scope.policy.Record()
	if e != nil {
		return nil, e
	}
	value := map[string]any{"schema_version": int64(1), "deployment": p.deployment, "wallet": wallet, "binding": binding.source, "roles": canonicalRoles, "policy": pr}
	name, e := roleName(p.deployment, wallet)
	if e != nil {
		return nil, e
	}
	e = p.store.atomic(ctx, true, func(tx *sqlite.Tx) error {
		if _, e := p.store.merchant(tx, merchant, true); e != nil {
			return e
		}
		current, e := scope.profile(tx)
		if e != nil {
			return e
		}
		if current != scope.policy {
			return financial(sdk.NETWORK_MISMATCH)
		}
		actual, e := p.store.binding(tx, merchant, wallet, false)
		if e != nil {
			return e
		}
		if actual.record != binding.record {
			return financial(sdk.NETWORK_MISMATCH)
		}
		rev, old, e := p.store.checkpoint(tx, merchant, name, map[string]any{})
		if e != nil {
			return e
		}
		if rev >= 0 {
			if !same(old, value) {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		return p.store.saveCheckpoint(tx, merchant, name, -1, value)
	})
	return slices.Clone(canonicalRoles), e
}
func (Processor) String() string      { return "MerchantProcessor([PUBLIC SCOPE REDACTED])" }
func (p *Processor) GoString() string { return p.String() }

// Scope is recovered from an actual durable profile. Its fields are private;
// callers cannot supply a replacement policy or cross-merchant storage identity.
type Scope struct {
	store                *Store
	deployment, merchant string
	policy               ProcessorPolicy
}

func (s *Scope) MerchantID() string {
	if s == nil {
		return ""
	}
	return s.merchant
}
func (s *Scope) DeploymentID() string {
	if s == nil {
		return ""
	}
	return s.deployment
}
func (s *Scope) Policy() ProcessorPolicy {
	if s == nil {
		return ProcessorPolicy{}
	}
	return s.policy
}
func (s *Scope) valid() error {
	if s == nil || s.store == nil || identifiers(s.deployment, s.merchant) != nil || s.policy.validate() != nil {
		return invalid()
	}
	return s.store.valid()
}
func (s *Scope) profile(tx *sqlite.Tx) (ProcessorPolicy, error) {
	if _, e := s.store.merchant(tx, s.merchant, false); e != nil {
		return ProcessorPolicy{}, e
	}
	name, e := profileName(s.deployment)
	if e != nil {
		return ProcessorPolicy{}, e
	}
	rev, v, e := s.store.checkpoint(tx, s.merchant, name, map[string]any{})
	if e != nil {
		return ProcessorPolicy{}, e
	}
	if rev < 0 {
		return ProcessorPolicy{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	scope, e := exchange.NetworkScope(s.store.identity.Network())
	if e != nil {
		return ProcessorPolicy{}, e
	}
	if !same(v["schema_version"], int64(1)) || v["deployment"] != s.deployment || v["merchant"] != s.merchant || !same(v["scope"], scope) {
		return ProcessorPolicy{}, financial(sdk.NETWORK_MISMATCH)
	}
	return policyFrom(v["policy"])
}
func (s *Scope) roles(tx *sqlite.Tx, wallet string) ([]string, error) {
	current, e := s.profile(tx)
	if e != nil {
		return nil, e
	}
	if current != s.policy {
		return nil, financial(sdk.NETWORK_MISMATCH)
	}
	binding, e := s.store.binding(tx, s.merchant, wallet, false)
	if e != nil {
		return nil, e
	}
	name, e := roleName(s.deployment, wallet)
	if e != nil {
		return nil, e
	}
	revision, v, e := s.store.checkpoint(tx, s.merchant, name, map[string]any{})
	if e != nil {
		return nil, e
	}
	if revision < 0 {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	pr, e := s.policy.Record()
	if e != nil {
		return nil, e
	}
	if !same(v["schema_version"], int64(1)) || v["deployment"] != s.deployment || v["wallet"] != wallet || v["binding"] != binding.source || !same(v["policy"], pr) {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	values, ok := v["roles"].([]any)
	if !ok || len(values) < 1 || len(values) > 4 {
		return nil, invalid()
	}
	roles := []string{}
	for _, v := range values {
		role, ok := v.(string)
		if !ok || !contains(binding.capabilities, role) || contains(roles, role) {
			return nil, invalid()
		}
		roles = append(roles, role)
	}
	if s.policy.Mode == WatchOnlyGateway && (len(roles) != 1 || roles[0] != "monitor") {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return roles, nil
}
func (s *Scope) WalletRoles(ctx context.Context, wallet string) (out []string, err error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	err = s.store.atomic(ctx, false, func(tx *sqlite.Tx) error { var e error; out, e = s.roles(tx, wallet); return e })
	return
}
func (s *Scope) RequireWalletRole(ctx context.Context, wallet, role string, active bool) error {
	if e := s.valid(); e != nil {
		return e
	}
	if !slices.Contains([]string{"monitor", "issue", "spend", "offline_sign"}, role) {
		return invalid()
	}
	return s.store.atomic(ctx, false, func(tx *sqlite.Tx) error {
		if _, e := s.store.merchant(tx, s.merchant, active); e != nil {
			return e
		}
		roles, e := s.roles(tx, wallet)
		if e != nil {
			return e
		}
		if !contains(roles, role) || (role == "spend" || role == "offline_sign") && !s.policy.FinancialRoleAvailable() {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		return nil
	})
}
func (s *Scope) Invoices(ctx context.Context) (*InvoiceReader, error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	return NewInvoiceReader(ctx, s.store, s.merchant)
}
func (s *Scope) Payments(ctx context.Context) (*PaymentReader, error) {
	if e := s.valid(); e != nil {
		return nil, e
	}
	return NewPaymentReader(ctx, s.store, s.merchant)
}
func (s *Scope) source(ctx context.Context, source ReceiptSource) error {
	if e := s.valid(); e != nil {
		return e
	}
	if source == nil {
		return invalid()
	}
	if e := s.RequireWalletRole(ctx, source.WalletID(), "monitor", false); e != nil {
		return e
	}
	if s.policy.Mode == NoncustodialProcessor || s.policy.Mode == WatchOnlyGateway {
		switch v := source.(type) {
		case *NativeReceiptSource:
			if v.identity.Kind() != "WATCH_ONLY" {
				return financial(sdk.FINANCIAL_READINESS_FAILED)
			}
			return v.backend.Atomic(ctx, false, func(tx *sqlite.Tx) error {
				row, e := one(tx, "SELECT 1 FROM encrypted_vault LIMIT 1")
				if e != nil {
					return e
				}
				if row != nil {
					return financial(sdk.FINANCIAL_READINESS_FAILED)
				}
				return nil
			})
		case *CoreReceiptSource:
			return v.monitor.MerchantWatchOnly(ctx, merchantaccess.Controller())
		default:
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
	}
	return nil
}
func (s *Scope) Monitor(ctx context.Context, source ReceiptSource) (*PaymentMonitor, error) {
	if e := s.source(ctx, source); e != nil {
		return nil, e
	}
	return NewPaymentMonitor(ctx, s.store, s.merchant, source)
}
func (s *Scope) Settlement(ctx context.Context, source ReceiptSource) (*SettlementEngine, error) {
	monitor, e := s.Monitor(ctx, source)
	if e != nil {
		return nil, e
	}
	return NewSettlementEngine(monitor)
}
func (Scope) String() string      { return "MerchantScope([PUBLIC IDENTITIES REDACTED])" }
func (s *Scope) GoString() string { return s.String() }
