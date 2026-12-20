// SPDX-License-Identifier: MIT
package exchange

import (
	"context"
	"encoding/hex"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"math"
)

type OfflineManifestOptions struct {
	CustodyID                                 string
	OwnerAnchor                               addresses.Address
	Addresses                                 []addresses.Address
	BackupSHA256, RecoveryTestID, SnapshotTip string
	SnapshotHeight                            int64
}

// OfflineCustodyManifest is an immutable public backup/recovery and ownership
// attestation. It contains no private key or credentials and cannot prove physical
// isolation. Construct only after performing the independent recovery procedure.
type OfflineCustodyManifest struct {
	record, digest string
	options        OfflineManifestOptions
}

func NewOfflineCustodyManifest(options OfflineManifestOptions) (OfflineCustodyManifest, error) {
	if identifiers(options.CustodyID, options.RecoveryTestID) != nil || !options.OwnerAnchor.Valid() || options.OwnerAnchor.WitnessVersion() != 2 || options.SnapshotHeight < 0 || options.SnapshotHeight > math.MaxInt32 || len(options.Addresses) < 1 || len(options.Addresses) > 1000 {
		return OfflineCustodyManifest{}, invalid()
	}
	for _, hash := range []string{options.BackupSHA256, options.SnapshotTip} {
		if _, e := id.ParseHash256(hash); e != nil {
			return OfflineCustodyManifest{}, e
		}
	}
	texts := make([]string, len(options.Addresses))
	seen := map[string]bool{}
	options.Addresses = append([]addresses.Address{}, options.Addresses...)
	for i, address := range options.Addresses {
		if !address.Valid() || !address.Network().Equal(options.OwnerAnchor.Network()) || seen[address.String()] {
			return OfflineCustodyManifest{}, financial(sdk.NETWORK_MISMATCH)
		}
		seen[address.String()] = true
		texts[i] = address.String()
	}
	if !seen[options.OwnerAnchor.String()] {
		return OfflineCustodyManifest{}, invalid()
	}
	scope, e := NetworkScope(options.OwnerAnchor.Network())
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	value := map[string]any{"custody_id": options.CustodyID, "scope": scope, "owner_anchor": options.OwnerAnchor.String(), "addresses": texts, "backup_sha256": options.BackupSHA256, "recovery_test_id": options.RecoveryTestID, "snapshot_tip": options.SnapshotTip, "snapshot_height": options.SnapshotHeight, "native_core_recovery_ready": true}
	record, e := Canonical(value)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	digest, e := recordDigest(value)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	return OfflineCustodyManifest{record, digest, options}, nil
}
func (m OfflineCustodyManifest) Valid() bool                     { return m.record != "" && m.digest != "" }
func (m OfflineCustodyManifest) Digest() string                  { return m.digest }
func (m OfflineCustodyManifest) Record() (map[string]any, error) { return asMap(m.record) }
func (m OfflineCustodyManifest) String() string {
	return "ExchangeOfflineCustodyManifest([CONTENTS REDACTED])"
}
func (m OfflineCustodyManifest) GoString() string { return m.String() }

// ConfiguredOfflineVerifier pins an independently reviewed public manifest. The
// online service receives no cold-wallet private keys, backup bytes or RPC access.
type ConfiguredOfflineVerifier struct{ expected, operator, recovery string }

func NewConfiguredOfflineVerifier(expectedDigest, operator, recoveryTest string, assertOfflineIsolationVerified bool) (*ConfiguredOfflineVerifier, error) {
	if !assertOfflineIsolationVerified {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	if identifiers(operator, recoveryTest) != nil {
		return nil, invalid()
	}
	if _, e := id.ParseHash256(expectedDigest); e != nil {
		return nil, e
	}
	return &ConfiguredOfflineVerifier{expectedDigest, operator, recoveryTest}, nil
}
func (v *ConfiguredOfflineVerifier) Verify(manifest OfflineCustodyManifest) (map[string]any, error) {
	if v == nil || !manifest.Valid() || manifest.digest != v.expected || manifest.options.RecoveryTestID != v.recovery {
		return nil, financial(sdk.FINANCIAL_READINESS_FAILED)
	}
	return map[string]any{"status": "OPERATOR_VERIFIED_OFFLINE", "manifest_digest": manifest.digest, "operator_id": v.operator, "recovery_test_id": v.recovery, "physical_isolation_proven_by_sdk": false}, nil
}
func (s *Store) BindCustodyProfile(ctx context.Context, instance string, manifest OfflineCustodyManifest, verifier *ConfiguredOfflineVerifier) error {
	if identifiers(instance) != nil || !manifest.Valid() {
		return invalid()
	}
	verification, e := verifier.Verify(manifest)
	if e != nil {
		return e
	}
	verified, e := Canonical(verification)
	if e != nil {
		return e
	}
	record, e := manifest.Record()
	if e != nil {
		return e
	}
	scope, e := Canonical(record["scope"])
	if e != nil {
		return e
	}
	options := manifest.options
	return s.atomic(ctx, true, func(tx *sqlite.Tx) error {
		identity, e := one(tx, "SELECT identity FROM ex_instances WHERE id=?", instance)
		if e != nil {
			return e
		}
		if len(identity) != 1 || identity[0] != scope {
			return financial(sdk.NETWORK_MISMATCH)
		}
		for _, address := range options.Addresses {
			merchant, e := one(tx, "SELECT 1 FROM m_addresses WHERE genesis=? AND script=?", address.Network().GenesisHash(), hex.EncodeToString(address.ScriptPubKey()))
			if e != nil {
				return e
			}
			if merchant != nil {
				return financial(sdk.DUPLICATE_OPERATION)
			}
		}
		current, e := one(tx, "SELECT digest,record,verification FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1", instance, options.CustodyID)
		if e != nil {
			return e
		}
		original, e := one(tx, "SELECT record FROM ex_custody_profiles WHERE instance=? AND id=? LIMIT 1", instance, options.CustodyID)
		if e != nil {
			return e
		}
		if original != nil {
			m, e := asMap(original[0])
			if e != nil {
				return e
			}
			if m["owner_anchor"] != options.OwnerAnchor.String() {
				return financial(sdk.DUPLICATE_OPERATION)
			}
		}
		if current != nil && current[0] == manifest.digest {
			if current[1] != manifest.record || current[2] != verified {
				return financial(sdk.DUPLICATE_OPERATION)
			}
			return nil
		}
		if current != nil {
			m, e := asMap(current[1])
			if e != nil {
				return e
			}
			if m["owner_anchor"] != options.OwnerAnchor.String() {
				return financial(sdk.DUPLICATE_OPERATION)
			}
		} else {
			limit := s.state.policy.limits.wallets
			if limit == 0 {
				limit = 1000
			}
			n, e := integer(tx, "SELECT count(*) FROM ex_custody_profiles WHERE instance=? AND active=1", instance)
			if e != nil {
				return e
			}
			if n >= limit {
				return financial(sdk.STORAGE_ERROR)
			}
		}
		for _, address := range options.Addresses {
			genesis, script := address.Network().GenesisHash(), hex.EncodeToString(address.ScriptPubKey())
			old, e := one(tx, "SELECT instance,owner_anchor,address FROM ex_custody_addresses WHERE genesis=? AND script=?", genesis, script)
			if e != nil {
				return e
			}
			if old != nil {
				if old[0] != instance || old[1] != options.OwnerAnchor.String() || old[2] != address.String() {
					return financial(sdk.DUPLICATE_OPERATION)
				}
			} else {
				if _, e = tx.Exec("INSERT INTO ex_custody_addresses VALUES (?,?,?,?,?)", genesis, script, instance, options.OwnerAnchor.String(), address.String()); e != nil {
					return e
				}
			}
		}
		if _, e = tx.Exec("UPDATE ex_custody_profiles SET active=0 WHERE instance=? AND id=? AND active=1", instance, options.CustodyID); e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO ex_custody_profiles VALUES (?,?,?,?,?,1)", instance, options.CustodyID, manifest.digest, manifest.record, verified)
		return e
	})
}

type CustodyProfile struct {
	Digest               string
	record, verification string
}

func (p CustodyProfile) Record() (map[string]any, error)       { return asMap(p.record) }
func (p CustodyProfile) Verification() (map[string]any, error) { return asMap(p.verification) }
func (p CustodyProfile) String() string                        { return "ExchangeCustodyProfile([CONTENTS REDACTED])" }
func (p CustodyProfile) GoString() string                      { return p.String() }
func (s *Store) CustodyProfile(ctx context.Context, instance, custodyID string) (out CustodyProfile, found bool, err error) {
	if identifiers(instance, custodyID) != nil {
		return out, false, invalid()
	}
	err = s.atomic(ctx, false, func(tx *sqlite.Tx) error {
		r, e := one(tx, "SELECT record,verification,digest FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1", instance, custodyID)
		if e != nil || r == nil {
			return e
		}
		out = CustodyProfile{Digest: r[2].(string), record: r[0].(string), verification: r[1].(string)}
		value, e := out.Record()
		if e != nil {
			return e
		}
		digest, e := recordDigest(value)
		if e != nil {
			return e
		}
		verification, e := out.Verification()
		if e != nil {
			return e
		}
		if digest != out.Digest || verification["manifest_digest"] != digest || verification["status"] != "OPERATOR_VERIFIED_OFFLINE" {
			return financial(sdk.FINANCIAL_READINESS_FAILED)
		}
		found = true
		return nil
	})
	return
}
