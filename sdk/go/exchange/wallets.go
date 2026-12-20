// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/blockchain"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions"
	"slices"
)

type UnlockPolicy struct {
	AllowUnlock    bool
	MaximumSeconds uint32
}

func (p UnlockPolicy) normalized() (UnlockPolicy, error) {
	if p.MaximumSeconds == 0 {
		p.MaximumSeconds = 300
	}
	if p.MaximumSeconds > 86400 {
		return p, invalid()
	}
	return p, nil
}

// WalletRegistry borrows the Exchange and permanent submission journal. It retains
// no independent private wallet/key handle, creates no workers and owns no RPC
// connections. Each operation uses an explicit temporary wallet scope.
type WalletRegistry struct {
	exchange *Exchange
	journal  *transactions.Journal
	root     *transactions.CoreWallet
	unlock   UnlockPolicy
}

func NewWalletRegistry(ctx context.Context, exchange *Exchange, journal *transactions.Journal, policy UnlockPolicy) (*WalletRegistry, error) {
	ctx, release, e := exchange.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	policy, e = policy.normalized()
	if e != nil {
		return nil, e
	}
	root, e := transactions.NewCoreWallet(exchange.state.rpc, journal)
	if e != nil {
		return nil, e
	}
	return &WalletRegistry{exchange, journal, root, policy}, nil
}
func (r *WalletRegistry) lease(ctx context.Context) (context.Context, func(), error) {
	if r == nil || r.exchange == nil || r.journal == nil || r.root == nil {
		return nil, nil, invalid()
	}
	return r.exchange.lease(ctx)
}
func (r *WalletRegistry) operationID(operation string) (string, error) {
	if identifiers(operation) != nil {
		return "", invalid()
	}
	digest, e := recordDigest([]any{r.exchange.Identity().InstanceID(), r.exchange.NodeID(), operation})
	return "sdk4-" + digest, e
}
func (r *WalletRegistry) binding(ctx context.Context, alias string) (WalletBinding, *transactions.CoreWallet, *rpc.Client, func(), error) {
	empty := func() {}
	if identifiers(alias) != nil {
		return WalletBinding{}, nil, nil, empty, invalid()
	}
	if _, e := r.exchange.Observe(ctx); e != nil {
		return WalletBinding{}, nil, nil, empty, e
	}
	bindings, e := r.exchange.state.store.Wallets(ctx, r.exchange.Identity().InstanceID(), alias)
	if e != nil {
		return WalletBinding{}, nil, nil, empty, e
	}
	if len(bindings) != 1 || bindings[0].NodeID != r.exchange.NodeID() {
		return WalletBinding{}, nil, nil, empty, financial(sdk.NETWORK_MISMATCH)
	}
	binding := bindings[0]
	client, e := r.exchange.state.rpc.ForWallet(binding.Wallet)
	if e != nil {
		return WalletBinding{}, nil, nil, empty, e
	}
	close := func() { client.Close() }
	wallet, e := transactions.NewCoreWallet(client, r.journal)
	if e != nil {
		close()
		return WalletBinding{}, nil, nil, empty, e
	}
	info, e := wallet.Info(ctx)
	if e != nil {
		close()
		return WalletBinding{}, nil, nil, empty, e
	}
	anchor, e := addresses.Parse(binding.Anchor, r.exchange.Identity().Network())
	if e != nil {
		close()
		return WalletBinding{}, nil, nil, empty, e
	}
	proof, e := wallet.AddressInfo(ctx, anchor)
	if e != nil {
		close()
		return WalletBinding{}, nil, nil, empty, e
	}
	if info.WalletName != binding.Wallet || proof["ismine"] != true || proof["scriptPubKey"] != hex.EncodeToString(anchor.ScriptPubKey()) || binding.Custody == "watch_only" && info.AdditionalFields()["private_keys_enabled"] != false {
		close()
		return WalletBinding{}, nil, nil, empty, financial(sdk.NETWORK_MISMATCH)
	}
	return binding, wallet, client, close, nil
}
func (r *WalletRegistry) Create(ctx context.Context, name, operation, passphrase string, authorize bool) (any, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if _, e = r.exchange.Observe(ctx); e != nil {
		return nil, e
	}
	id, e := r.operationID(operation)
	if e != nil {
		return nil, e
	}
	return r.root.Create(ctx, name, passphrase, transactions.WalletOperation{Authorize: authorize, OperationID: id})
}
func (r *WalletRegistry) Load(ctx context.Context, name, operation string, authorize bool) (any, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if _, e = r.exchange.Observe(ctx); e != nil {
		return nil, e
	}
	id, e := r.operationID(operation)
	if e != nil {
		return nil, e
	}
	return r.root.Load(ctx, name, transactions.WalletOperation{Authorize: authorize, OperationID: id})
}
func (r *WalletRegistry) Register(ctx context.Context, registration WalletRegistration, authorize bool) error {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return e
	}
	defer release()
	if !authorize {
		return financial(sdk.AMBIGUOUS_BROADCAST)
	}
	if identifiers(registration.Alias) != nil || !coreWalletPattern.MatchString(registration.Wallet) || registration.NodeID != "" && registration.NodeID != r.exchange.NodeID() || len(registration.Roles) < 1 || len(registration.Roles) > 4 {
		return invalid()
	}
	for _, role := range registration.Roles {
		if role != "deposit" && role != "hot" && role != "cold" && role != "monitoring" {
			return invalid()
		}
	}
	if registration.Custody == "" {
		registration.Custody = "online_signer"
	}
	registration.NodeID = r.exchange.NodeID()
	anchor, e := addresses.Parse(registration.Anchor, r.exchange.Identity().Network())
	if e != nil {
		return e
	}
	if anchor.WitnessVersion() != 2 {
		return invalid()
	}
	if _, e = r.exchange.Observe(ctx); e != nil {
		return e
	}
	client, e := r.exchange.state.rpc.ForWallet(registration.Wallet)
	if e != nil {
		return e
	}
	defer client.Close()
	wallet, e := transactions.NewCoreWallet(client, r.journal)
	if e != nil {
		return e
	}
	info, e := wallet.Info(ctx)
	if e != nil {
		return e
	}
	proof, e := wallet.AddressInfo(ctx, anchor)
	if e != nil {
		return e
	}
	if info.WalletName != registration.Wallet || proof["ismine"] != true || proof["scriptPubKey"] != hex.EncodeToString(anchor.ScriptPubKey()) {
		return financial(sdk.NETWORK_MISMATCH)
	}
	if registration.Custody == "watch_only" && info.AdditionalFields()["private_keys_enabled"] != false {
		return financial(sdk.UNQUALIFIED_COMPATIBILITY)
	}
	return r.exchange.state.store.BindWallet(ctx, r.exchange.Identity().InstanceID(), registration)
}
func (r *WalletRegistry) Select(ctx context.Context, role, alias string) (WalletBinding, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return WalletBinding{}, e
	}
	defer release()
	if role != "deposit" && role != "hot" && role != "cold" && role != "monitoring" {
		return WalletBinding{}, invalid()
	}
	binding, _, _, close, e := r.binding(ctx, alias)
	if e != nil {
		return WalletBinding{}, e
	}
	defer close()
	if !slices.Contains(binding.Roles, role) {
		return WalletBinding{}, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return binding, nil
}
func (r *WalletRegistry) WalletsForRole(ctx context.Context, role string) ([]WalletBinding, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	if role != "deposit" && role != "hot" && role != "cold" && role != "monitoring" {
		return nil, invalid()
	}
	rows, e := r.exchange.state.store.Wallets(ctx, r.exchange.Identity().InstanceID(), "")
	if e != nil {
		return nil, e
	}
	out := []WalletBinding{}
	for _, row := range rows {
		if row.NodeID == r.exchange.NodeID() && slices.Contains(row.Roles, role) {
			out = append(out, row)
		}
	}
	return out, nil
}
func (r *WalletRegistry) Unlock(ctx context.Context, alias, passphrase, operation string, seconds uint32, authorize bool) (any, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	binding, wallet, _, close, e := r.binding(ctx, alias)
	if e != nil {
		return nil, e
	}
	defer close()
	if !r.unlock.AllowUnlock || seconds < 1 || seconds > r.unlock.MaximumSeconds || binding.Custody != "online_signer" || len(binding.Roles) == 1 && binding.Roles[0] == "monitoring" {
		return nil, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	id, e := r.operationID(operation)
	if e != nil {
		return nil, e
	}
	return wallet.Unlock(ctx, passphrase, seconds, transactions.WalletOperation{Authorize: authorize, OperationID: id})
}
func (r *WalletRegistry) Lock(ctx context.Context, alias, operation string, authorize bool) (any, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return nil, e
	}
	defer release()
	_, wallet, _, close, e := r.binding(ctx, alias)
	if e != nil {
		return nil, e
	}
	defer close()
	id, e := r.operationID(operation)
	if e != nil {
		return nil, e
	}
	return wallet.Lock(ctx, transactions.WalletOperation{Authorize: authorize, OperationID: id})
}
func (r *WalletRegistry) Backup(ctx context.Context, alias, path, operation string, authorize bool, verifier BackupVerifier) (BackupEvidence, error) {
	ctx, release, e := r.lease(ctx)
	if e != nil {
		return BackupEvidence{}, e
	}
	defer release()
	if !authorize {
		return BackupEvidence{}, financial(sdk.AMBIGUOUS_BROADCAST)
	}
	_, wallet, _, close, e := r.binding(ctx, alias)
	if e != nil {
		return BackupEvidence{}, e
	}
	defer close()
	if verifier != nil {
		if e = verifier.Preflight(ctx, path); e != nil {
			return BackupEvidence{}, e
		}
	}
	id, e := r.operationID(operation)
	if e != nil {
		return BackupEvidence{}, e
	}
	if _, e = wallet.Backup(ctx, path, transactions.WalletOperation{Authorize: true, OperationID: id}); e != nil {
		return BackupEvidence{}, e
	}
	evidence := BackupEvidence{Status: "COPY_REPORTED"}
	if verifier != nil {
		evidence, e = verifier.Verify(ctx, path)
		if e != nil {
			return BackupEvidence{}, e
		}
	}
	if e = evidence.valid(); e != nil {
		return BackupEvidence{}, e
	}
	kind := "external"
	var maximum any
	if v, ok := verifier.(*LocalBackupVerifier); ok {
		kind = "local"
		maximum = v.maximum
	}
	record := map[string]any{"status": evidence.Status, "digest": nullable(evidence.Digest), "bytes_verified": evidence.BytesVerified, "node_path": path, "verifier": kind, "maximum_bytes": maximum}
	if e = r.exchange.state.store.RecordBackup(ctx, r.exchange.Identity().InstanceID(), alias, record); e != nil {
		return evidence, e
	}
	return evidence, nil
}

type ExchangeBalances struct{ Confirmed, Trusted, UnconfirmedPending, UnconfirmedObserved, Immature, Locked, Available *amounts.Amount }
type WalletHealth struct {
	Alias                                             string
	MonitoringReady, CoreSignerReady, WithdrawalReady bool
	BackupStatus                                      string
	ColdIsolationProven                               bool
	Reasons                                           []string
	Balances                                          ExchangeBalances
	Capabilities                                      map[string]any
	UTXOViewComplete                                  bool
}

func (h WalletHealth) String() string   { return "ExchangeWalletHealth([CONTENTS REDACTED])" }
func (h WalletHealth) GoString() string { return h.String() }

type HealthOptions struct {
	MercaWeave     bool
	MaximumOutputs int
	BackupVerifier BackupVerifier
}

func (r *WalletRegistry) Health(ctx context.Context, alias string, options HealthOptions) (out WalletHealth, err error) {
	ctx, release, err := r.lease(ctx)
	if err != nil {
		return out, err
	}
	defer release()
	if options.MaximumOutputs == 0 {
		options.MaximumOutputs = 1000
	}
	if options.MaximumOutputs < 1 || options.MaximumOutputs > 1000 {
		return out, invalid()
	}
	binding, wallet, client, close, err := r.binding(ctx, alias)
	if err != nil {
		return out, err
	}
	defer close()
	out.Alias = alias
	chainValue, err := client.Call(ctx, "getblockchaininfo", nil)
	if err != nil {
		return out, err
	}
	chain, err := rpc.Object(chainValue)
	if err != nil {
		return out, err
	}
	readiness, err := wallet.Readiness(ctx, options.MercaWeave)
	if err != nil {
		return out, err
	}
	out.CoreSignerReady = readiness.Ready
	out.Capabilities, err = wallet.Capabilities(ctx)
	if err != nil {
		return out, err
	}
	out.Reasons = slices.Clone(readiness.Reasons)
	info, err := wallet.Info(ctx)
	if err != nil {
		return out, err
	}
	fields := info.AdditionalFields()
	processed, _ := fields["lastprocessedblock"].(map[string]any)
	tip, err := rpc.HashIdentifier(chain["bestblockhash"])
	if err != nil {
		return out, err
	}
	height, err := number(chain["blocks"])
	if err != nil {
		return out, err
	}
	processedHeight, pe := number(processed["height"])
	headers, he := number(chain["headers"])
	_, scope, err := wallet.PublicBinding()
	if err != nil {
		return out, err
	}
	recovery, err := r.journal.HasRecoveryScope(ctx, scope)
	if err != nil {
		return out, err
	}
	scan := info.Scanning()
	out.MonitoringReady = chain["initialblockdownload"] == false && he == nil && headers == height && pe == nil && processedHeight == height && processed["hash"] == tip.String() && scan.Present && scan.Value == false && fields["accounting_complete"] == true && !recovery
	for _, reason := range readiness.Reasons {
		if reason != "signer_unavailable" && reason != "pq_signer_unavailable" {
			out.MonitoringReady = false
		}
	}
	out.BackupStatus = "MISSING"
	if binding.Backup != nil {
		backup, ok := binding.Backup.(map[string]any)
		if !ok {
			return out, invalid()
		}
		out.BackupStatus, _ = backup["status"].(string)
		if out.BackupStatus == "HASH_VERIFIED" {
			verifier := options.BackupVerifier
			if backup["verifier"] == "local" {
				maximum, e := number(backup["maximum_bytes"])
				if e != nil {
					return out, e
				}
				verifier, e = NewLocalBackupVerifier(true, maximum)
				if e != nil {
					return out, e
				}
			}
			if verifier == nil {
				out.BackupStatus = "REVERIFICATION_REQUIRED"
			} else {
				path, ok := backup["node_path"].(string)
				if !ok {
					return out, invalid()
				}
				evidence, e := verifier.Verify(ctx, path)
				if e != nil {
					out.BackupStatus = "UNAVAILABLE"
				} else {
					count, e := number(backup["bytes_verified"])
					if e != nil {
						return out, e
					}
					if evidence.valid() != nil || evidence.Status != "HASH_VERIFIED" || evidence.Digest != backup["digest"] || evidence.BytesVerified != count {
						out.BackupStatus = "MISMATCH"
					}
				}
			}
		}
	}
	unresolved, err := r.journal.HasUnresolved(ctx)
	if err != nil {
		return out, err
	}
	out.WithdrawalReady = readiness.Ready && !unresolved && out.BackupStatus == "HASH_VERIFIED" && slices.Contains(binding.Roles, "hot") && binding.Custody == "online_signer"
	if out.BackupStatus != "HASH_VERIFIED" {
		out.Reasons = append(out.Reasons, "backup_not_verified")
	}
	if unresolved {
		out.Reasons = append(out.Reasons, "journal_reconciliation_required")
	}
	if !out.MonitoringReady {
		out.WithdrawalReady = false
		return out, nil
	}
	balances, err := wallet.Balances(ctx)
	if err != nil {
		return out, err
	}
	if !balances.Available {
		out.MonitoringReady = false
		out.CoreSignerReady = false
		out.WithdrawalReady = false
		out.Reasons = []string{"accounting_unavailable"}
		return out, nil
	}
	utxo, err := blockchain.NewUTXO(client)
	if err != nil {
		return out, err
	}
	minimum := int64(0)
	page, err := utxo.WalletCandidates(ctx, blockchain.UTXOOptions{MinimumConfirmations: &minimum, IncludeImmature: true, MaximumOutputs: options.MaximumOutputs})
	if err != nil {
		return out, err
	}
	out.UTXOViewComplete = page.Complete
	points := map[id.Outpoint]bool{}
	unconfirmed, locked, available := amounts.Amount{}, amounts.Amount{}, amounts.Amount{}
	for _, v := range page.Outputs {
		points[v.Outpoint] = true
		if v.Confirmations == 0 {
			unconfirmed, err = unconfirmed.Add(v.Amount)
			if err != nil {
				return out, err
			}
		}
		if v.Eligible() {
			available, err = available.Add(v.Amount)
			if err != nil {
				return out, err
			}
		}
	}
	locks, err := utxo.WalletLocks(ctx)
	if err != nil {
		return out, err
	}
	for _, point := range locks {
		observed, e := utxo.Lookup(ctx, point, true)
		if e != nil {
			return out, e
		}
		if observed.State != blockchain.Unspent || observed.Amount == nil || observed.Script == nil || observed.Confirmations == nil {
			return out, financial(sdk.RECONCILIATION_REQUIRED)
		}
		address, e := observed.Script.Address(r.exchange.Identity().Network())
		if e != nil {
			return out, e
		}
		proof, e := wallet.AddressInfo(ctx, address)
		if e != nil {
			return out, e
		}
		if proof["ismine"] != true {
			return out, financial(sdk.MISSING_PREVOUT)
		}
		locked, e = locked.Add(*observed.Amount)
		if e != nil {
			return out, e
		}
		if *observed.Confirmations == 0 && !points[point] {
			unconfirmed, e = unconfirmed.Add(*observed.Amount)
			if e != nil {
				return out, e
			}
		}
	}
	currentLocks, err := utxo.WalletLocks(ctx)
	if err != nil {
		return out, err
	}
	currentTip, err := client.Call(ctx, "getbestblockhash", nil)
	if err != nil {
		return out, err
	}
	currentHash, err := rpc.HashIdentifier(currentTip)
	if err != nil {
		return out, err
	}
	if !slices.Equal(currentLocks, locks) || currentHash != tip {
		return out, financial(sdk.REORGANIZATION_DETECTED)
	}
	out.Balances = ExchangeBalances{Confirmed: balances.Confirmed, Trusted: balances.Trusted, UnconfirmedPending: balances.UnconfirmedPending, Immature: balances.Immature, Locked: &locked}
	if page.Complete {
		out.Balances.UnconfirmedObserved = &unconfirmed
		if out.WithdrawalReady {
			out.Balances.Available = &available
		}
	}
	return out, nil
}
