// SPDX-License-Identifier: MIT
package mercaweave

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/binary"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

const (
	MaximumRecords             = 4096
	MaximumRecordFileBytes     = 8179815
	MonitoringSignatureContext = "Mercatura/PQGroupMonitoring/v1"
)

// Entry contains one immutable public issued group record. Coordinates are
// account/purpose/group/position; each deterministic group has64positions.
type Entry struct {
	account, purpose, group, position uint32
	public, nonce                     []byte
}

func NewEntry(account, purpose, group, position uint32, public, nonce []byte) (Entry, error) {
	if purpose > 2 || position > 63 || len(public) != native.PublicKeyBytes || len(nonce) != 32 {
		return Entry{}, failure.New(sdk.INVALID_PARAMETER)
	}
	return Entry{account, purpose, group, position, bytes.Clone(public), bytes.Clone(nonce)}, nil
}
func (e Entry) Account() uint32   { return e.account }
func (e Entry) Purpose() uint32   { return e.purpose }
func (e Entry) Group() uint32     { return e.group }
func (e Entry) Position() uint32  { return e.position }
func (e Entry) PublicKey() []byte { return bytes.Clone(e.public) }
func (e Entry) Nonce() []byte     { return bytes.Clone(e.nonce) }
func (e Entry) valid() bool {
	return e.purpose <= 2 && e.position < 64 && len(e.public) == native.PublicKeyBytes && len(e.nonce) == 32
}
func (e Entry) Encode() ([]byte, error) {
	if !e.valid() {
		return nil, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	v := binary.LittleEndian.AppendUint32(nil, e.account)
	v = append(v, byte(e.purpose))
	v = binary.LittleEndian.AppendUint32(v, e.group)
	v = binary.LittleEndian.AppendUint32(v, e.position)
	v = append(v, e.public...)
	v = append(v, e.nonce...)
	return v, nil
}

// Records is immutable canonical public metadata plus its native master MAC.
// Successful parsing establishes format only, not authentication, ownership,
// completeness, freshness, current history or financial readiness. Zero is invalid.
type Records struct {
	profile network.Parameters
	entries []Entry
	mac     []byte
}

// NewRecords checks bounded sequential namespace ordering and permanent-script
// uniqueness. Canonical export controllers must order their bounded record sample
// by original group reservation/member order before invoking this constructor.
func NewRecords(profile network.Parameters, entries []Entry, mac []byte) (Records, error) {
	if !profile.Valid() || len(entries) < 1 || len(entries) > MaximumRecords || len(mac) != 48 {
		return Records{}, failure.New(sdk.INVALID_PARAMETER)
	}
	next := make(map[[2]uint32]uint64)
	keys := make(map[[3]uint32]string)
	scripts := make(map[string]bool)
	for _, e := range entries {
		if !e.valid() {
			return Records{}, failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		namespace := [2]uint32{e.account, e.purpose}
		position := next[namespace]
		if uint64(e.group) != position/64 || uint64(e.position) != position%64 {
			return Records{}, failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		next[namespace] = position + 1
		group := [3]uint32{e.account, e.purpose, e.group}
		if key, found := keys[group]; found && key != string(e.public) {
			return Records{}, failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		keys[group] = string(e.public)
		identity := string(e.public) + string(e.nonce)
		if scripts[identity] {
			return Records{}, failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		scripts[identity] = true
	}
	return Records{profile, append([]Entry(nil), entries...), bytes.Clone(mac)}, nil
}
func (r Records) Valid() bool                 { return r.profile.Valid() && len(r.entries) > 0 && len(r.mac) == 48 }
func (r Records) Network() network.Parameters { return r.profile }
func (r Records) Entries() []Entry            { return append([]Entry(nil), r.entries...) }
func (r Records) MAC() []byte                 { return bytes.Clone(r.mac) }
func (r Records) Metadata() ([]byte, error) {
	if !r.Valid() {
		return nil, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	raw := binary.LittleEndian.AppendUint32(nil, 1)
	raw = binary.LittleEndian.AppendUint32(raw, 1)
	raw = append(raw, r.profile.GenesisBytes()...)
	raw = append(raw, wire.Compact(uint64(len(r.entries)))...)
	for _, e := range r.entries {
		value, err := e.Encode()
		if err != nil {
			return nil, err
		}
		raw = append(raw, value...)
	}
	return raw, nil
}
func (r Records) Serialized() ([]byte, error) {
	metadata, e := r.Metadata()
	if e != nil {
		return nil, e
	}
	return append(metadata, r.mac...), nil
}
func (r Records) Encode() ([]byte, error) {
	serialized, e := r.Serialized()
	if e != nil {
		return nil, e
	}
	raw := binary.LittleEndian.AppendUint32([]byte("MCAPQGRP"), 1)
	return append(raw, serialized...), nil
}

// ParseRecords accepts only the exact version1 portable record grammar, bound to
// the explicit canonical genesis. The maximum file size is a per-object bound.
func ParseRecords(raw []byte, profile network.Parameters) (Records, error) {
	var zero Records
	if !profile.Valid() || len(raw) < 2098 || len(raw) > MaximumRecordFileBytes {
		return zero, failure.New(sdk.INVALID_RESPONSE_FIELD)
	}
	reader, e := wire.NewReader(raw, MaximumRecordFileBytes)
	if e != nil {
		return zero, e
	}
	magic, e := reader.Take(8)
	if e != nil || string(magic) != "MCAPQGRP" {
		return zero, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	for i := 0; i < 3; i++ {
		version, e := reader.Integer(4)
		if e != nil || version != 1 {
			return zero, failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	genesis, e := reader.Take(32)
	if e != nil || !bytes.Equal(genesis, profile.GenesisBytes()) {
		return zero, failure.New(sdk.RECOVERY_NETWORK_MISMATCH)
	}
	count, e := reader.Compact(MaximumRecords)
	if e != nil || count == 0 || uint64(reader.Remaining()) != count*1997+48 {
		return zero, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	entries := make([]Entry, int(count))
	for i := range entries {
		account, e := reader.Integer(4)
		if e != nil {
			return zero, e
		}
		purpose, e := reader.Integer(1)
		if e != nil {
			return zero, e
		}
		group, e := reader.Integer(4)
		if e != nil {
			return zero, e
		}
		position, e := reader.Integer(4)
		if e != nil {
			return zero, e
		}
		public, e := reader.Take(native.PublicKeyBytes)
		if e != nil {
			return zero, e
		}
		nonce, e := reader.Take(32)
		if e != nil {
			return zero, e
		}
		entries[i], e = NewEntry(uint32(account), uint32(purpose), uint32(group), uint32(position), public, nonce)
		if e != nil {
			return zero, e
		}
	}
	mac, e := reader.Take(48)
	if e != nil || reader.Remaining() != 0 {
		return zero, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	records, e := NewRecords(profile, entries, mac)
	if e != nil {
		return zero, e
	}
	encoded, e := records.Encode()
	if e != nil || !bytes.Equal(encoded, raw) {
		return zero, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	return records, nil
}

// VerifyPublic checks every native v3 commitment and rejects duplicate scripts.
// It cannot authenticate ownership or the completeness of this bounded object.
func (r Records) VerifyPublic(ctx context.Context, library *native.Library) error {
	if ctx == nil || library == nil || !r.Valid() {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	genesis, e := native.GenesisFromNetwork(r.profile)
	if e != nil {
		return e
	}
	scripts := make(map[string]bool, len(r.entries))
	for _, entry := range r.entries {
		public, e := library.ImportPublicKey(ctx, entry.public)
		if e != nil {
			return e
		}
		program, e := public.MercaWeaveCommitment(ctx, genesis, entry.nonce)
		public.Close()
		if e != nil {
			return e
		}
		if scripts[string(program)] {
			return failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		scripts[string(program)] = true
	}
	return nil
}

type PrivateRecordOptions struct {
	MaximumGroups int
	RequireLock   bool
}

// VerifyPrivate delegates MAC and deterministic key/nonce checks to the existing
// native master. The master remains caller-owned; successful authentication does
// not establish complete issuance, fresh financial state or recovery readiness.
func (r Records) VerifyPrivate(ctx context.Context, master *native.MasterSeed, options PrivateRecordOptions) error {
	maximum := options.MaximumGroups
	if maximum == 0 {
		maximum = 64
	}
	if ctx == nil || master == nil || !r.Valid() || maximum < 1 || maximum > MaximumRecords {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	groups := make(map[[3]uint32]bool)
	for _, entry := range r.entries {
		groups[[3]uint32{entry.account, entry.purpose, entry.group}] = true
	}
	if len(groups) > maximum {
		return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	genesis, e := native.GenesisFromNetwork(r.profile)
	if e != nil {
		return e
	}
	metadata, e := r.Metadata()
	if e != nil {
		return e
	}
	mac, e := master.GroupRecordsMAC(ctx, genesis, metadata)
	if e != nil {
		return e
	}
	if subtle.ConstantTimeCompare(mac, r.mac) != 1 {
		return failure.New(sdk.RECOVERY_AUTHENTICATION_FAILED)
	}
	expected := make(map[[3]uint32][]byte, len(groups))
	for _, entry := range r.entries {
		coordinate := [3]uint32{entry.account, entry.purpose, entry.group}
		publicBytes, found := expected[coordinate]
		if !found {
			secret, public, e := master.DeriveMercaWeave(ctx, genesis, entry.account, entry.purpose, entry.group, native.SecretOptions{RequireLock: options.RequireLock})
			if e != nil {
				return e
			}
			publicBytes, e = public.Export(ctx)
			secret.Close()
			public.Close()
			if e != nil {
				return e
			}
			expected[coordinate] = publicBytes
		}
		if !bytes.Equal(publicBytes, entry.public) {
			return failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
		nonce, e := master.AddressNonce(ctx, genesis, entry.account, entry.purpose, entry.group, entry.position)
		if e != nil {
			return e
		}
		if subtle.ConstantTimeCompare(nonce, entry.nonce) != 1 {
			return failure.New(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	return nil
}

// MonitoringCertificate is copied public signature evidence. Verification always
// requires an independently trusted Standard PQ signer commitment.
type MonitoringCertificate struct{ public, signature []byte }

func NewMonitoringCertificate(public, signature []byte) (MonitoringCertificate, error) {
	if len(public) != native.PublicKeyBytes || len(signature) != native.SignatureBytes {
		return MonitoringCertificate{}, failure.New(sdk.INVALID_PARAMETER)
	}
	return MonitoringCertificate{bytes.Clone(public), bytes.Clone(signature)}, nil
}
func (c MonitoringCertificate) PublicKey() []byte { return bytes.Clone(c.public) }
func (c MonitoringCertificate) Signature() []byte { return bytes.Clone(c.signature) }
func (c MonitoringCertificate) Encode() ([]byte, error) {
	if len(c.public) != native.PublicKeyBytes || len(c.signature) != native.SignatureBytes {
		return nil, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	v := binary.LittleEndian.AppendUint32(nil, 1)
	v = append(v, c.public...)
	return append(v, c.signature...), nil
}
func ParseMonitoringCertificate(raw []byte) (MonitoringCertificate, error) {
	if len(raw) != 5265 || binary.LittleEndian.Uint32(raw[:4]) != 1 {
		return MonitoringCertificate{}, failure.New(sdk.INVALID_RECOVERY_RECORD)
	}
	return NewMonitoringCertificate(raw[4:1956], raw[1956:])
}
func (c MonitoringCertificate) Verify(ctx context.Context, records Records, library *native.Library, trustedCommitment []byte) error {
	if ctx == nil || library == nil || !records.Valid() || len(trustedCommitment) != 32 {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	if _, e := c.Encode(); e != nil {
		return e
	}
	if e := library.ValidateProtocolContext(ctx, 10, []byte(MonitoringSignatureContext)); e != nil {
		return e
	}
	serialized, e := records.Serialized()
	if e != nil {
		return e
	}
	public, e := library.ImportPublicKey(ctx, c.public)
	if e != nil {
		return e
	}
	defer public.Close()
	commitment, e := public.StandardCommitment(ctx)
	if e != nil {
		return e
	}
	if subtle.ConstantTimeCompare(commitment, trustedCommitment) != 1 {
		return failure.New(sdk.RECOVERY_AUTHENTICATION_FAILED)
	}
	valid, e := public.Verify(ctx, serialized, c.signature, []byte(MonitoringSignatureContext))
	if e != nil {
		return e
	}
	if !valid {
		return failure.New(sdk.RECOVERY_AUTHENTICATION_FAILED)
	}
	return records.VerifyPublic(ctx, library)
}
