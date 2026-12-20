// SPDX-License-Identifier: MIT
package exchange

import (
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/canonical"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/rpc"
)

// TreasuryEnvelope is an immutable bounded portable public intent or signed PSBT
// handoff. Zero is invalid. Parsing an envelope grants no financial authority.
type TreasuryEnvelope struct{ record string }

func NewTreasuryEnvelope(value map[string]any) (TreasuryEnvelope, error) {
	raw, e := canonical.Encode(value, 32<<20)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	parsed, e := (rpc.Codec{ResponseLimit: 32 << 20, DepthLimit: 16, NumericLimit: 256}).Decode(raw)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	if _, ok := parsed.(map[string]any); !ok {
		return TreasuryEnvelope{}, invalid()
	}
	return TreasuryEnvelope{string(raw)}, nil
}
func ParseTreasuryEnvelope(raw []byte) (TreasuryEnvelope, error) {
	if len(raw) > 32<<20 {
		return TreasuryEnvelope{}, invalid()
	}
	value, e := (rpc.Codec{ResponseLimit: 32 << 20, DepthLimit: 16, NumericLimit: 256}).Decode(raw)
	if e != nil {
		return TreasuryEnvelope{}, e
	}
	m, ok := value.(map[string]any)
	if !ok {
		return TreasuryEnvelope{}, invalid()
	}
	return NewTreasuryEnvelope(m)
}
func (e TreasuryEnvelope) Record() (map[string]any, error) {
	value, err := (rpc.Codec{ResponseLimit: 32 << 20, DepthLimit: 16, NumericLimit: 256}).Decode([]byte(e.record))
	if err != nil {
		return nil, err
	}
	return rpc.Object(value)
}
func (e TreasuryEnvelope) JSON() []byte     { return []byte(e.record) }
func (e TreasuryEnvelope) String() string   { return "ExchangeTreasuryEnvelope([CONTENTS REDACTED])" }
func (e TreasuryEnvelope) GoString() string { return e.String() }
func manifestFrom(record map[string]any, profile network.Parameters) (OfflineCustodyManifest, error) {
	scope, e := NetworkScope(profile)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	if !sameCanonical(record["scope"], scope) || record["native_core_recovery_ready"] != true {
		return OfflineCustodyManifest{}, financial(sdk.NETWORK_MISMATCH)
	}
	custody, ok := record["custody_id"].(string)
	if !ok {
		return OfflineCustodyManifest{}, invalid()
	}
	anchorText, ok := record["owner_anchor"].(string)
	if !ok {
		return OfflineCustodyManifest{}, invalid()
	}
	anchor, e := addresses.Parse(anchorText, profile)
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	list, ok := record["addresses"].([]any)
	if !ok || len(list) < 1 || len(list) > 1000 {
		return OfflineCustodyManifest{}, invalid()
	}
	values := make([]addresses.Address, 0, len(list))
	for _, v := range list {
		text, ok := v.(string)
		if !ok {
			return OfflineCustodyManifest{}, invalid()
		}
		address, e := addresses.Parse(text, profile)
		if e != nil {
			return OfflineCustodyManifest{}, e
		}
		values = append(values, address)
	}
	backup, ok := record["backup_sha256"].(string)
	if !ok {
		return OfflineCustodyManifest{}, invalid()
	}
	recovery, ok := record["recovery_test_id"].(string)
	if !ok {
		return OfflineCustodyManifest{}, invalid()
	}
	tip, ok := record["snapshot_tip"].(string)
	if !ok {
		return OfflineCustodyManifest{}, invalid()
	}
	height, e := number(record["snapshot_height"])
	if e != nil {
		return OfflineCustodyManifest{}, e
	}
	return NewOfflineCustodyManifest(OfflineManifestOptions{CustodyID: custody, OwnerAnchor: anchor, Addresses: values, BackupSHA256: backup, RecoveryTestID: recovery, SnapshotTip: tip, SnapshotHeight: height})
}
