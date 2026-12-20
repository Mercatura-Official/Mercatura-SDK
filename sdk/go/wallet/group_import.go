// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
)

type GroupImportOptions struct {
	Certificate *mercaweave.MonitoringCertificate
	Authorize   bool
}

func groupImportWork(value map[string]any, groups int) (string, int, bool, error) {
	if value == nil {
		return "", 0, false, nil
	}
	if len(value) != 3 {
		return "", 0, false, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	fingerprint, e := cursorString(value, "fingerprint")
	if e != nil || !commitmentPattern.MatchString(fingerprint) {
		return "", 0, false, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	after, e := cursorNumber(value, "after")
	if e != nil || after > int64(groups) {
		return "", 0, false, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	done, ok := value["done"].(bool)
	if !ok || done && after != int64(groups) {
		return "", 0, false, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	return fingerprint, int(after), done, nil
}
func monitoringTrust(tx *sqlite.Tx) (map[string]any, error) {
	value, e := internalCheckpoint(tx, "__sdk7_monitor_signer")
	if e != nil || value == nil {
		return value, e
	}
	if len(value) != 2 {
		return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
	}
	for _, key := range []string{"commitment", "evidence"} {
		v, ok := value[key].(string)
		if !ok || !commitmentPattern.MatchString(v) {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
	}
	return value, nil
}

// ImportRecords authenticates exact portable evidence, preserves every existing
// owned address, records original proof bytes and resumes bounded group work.
// Even valid native MACs/certificates establish no fresh issuance/financial state:
// a separate MercaWeave recovery hold is installed before new ownership appears.
func (g *GroupManager) ImportRecords(ctx context.Context, operation string, data []byte, options GroupImportOptions) ([]WalletGroup, error) {
	if !options.Authorize {
		return nil, walletError(sdk.AMBIGUOUS_BROADCAST)
	}
	if g == nil || g.database == nil || ctx == nil || !operationPattern.MatchString(operation) {
		return nil, walletError(sdk.INVALID_PARAMETER)
	}
	if g.library == nil || g.database.state.identity.Kind() == RPCBacked {
		return nil, walletError(sdk.CAPABILITY_UNAVAILABLE)
	}
	if g.wallet == nil && g.database.state.identity.Kind() != WatchOnly {
		return nil, walletError(sdk.WALLET_CAPABILITY_UNAVAILABLE)
	}
	records, e := mercaweave.ParseRecords(data, g.database.state.identity.Network())
	if e != nil {
		return nil, e
	}
	if len(records.Entries()) > g.policy.MaximumImportRecords {
		return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	entries := records.Entries()
	coordinates := make([][3]uint32, 0)
	grouped := make(map[[3]uint32][]mercaweave.Entry)
	for _, entry := range entries {
		key := [3]uint32{entry.Account(), entry.Purpose(), entry.Group()}
		if _, found := grouped[key]; !found {
			coordinates = append(coordinates, key)
		}
		grouped[key] = append(grouped[key], entry)
	}
	if len(coordinates) > g.policy.MaximumImportGroups {
		return nil, walletError(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	var certificate mercaweave.MonitoringCertificate
	var certificateBytes []byte
	if options.Certificate != nil {
		certificate = *options.Certificate
		certificateBytes, e = certificate.Encode()
		if e != nil {
			return nil, e
		}
	}
	fingerprintBytes := append(bytes.Clone(data), certificateBytes...)
	fingerprint := shaHex(fingerprintBytes)
	name := "__sdk7_group_import_" + shaHex([]byte(operation))
	base := "mwi:" + shaHex([]byte(operation)) + ":"
	var work, trust map[string]any
	e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		var e error
		work, e = internalCheckpoint(tx, name)
		if e != nil {
			return e
		}
		if g.wallet == nil {
			trust, e = monitoringTrust(tx)
		}
		return e
	})
	if e != nil {
		return nil, e
	}
	oldFingerprint, after, done, e := groupImportWork(work, len(coordinates))
	if e != nil {
		return nil, e
	}
	if work != nil && oldFingerprint != fingerprint {
		return nil, walletError(sdk.RECOVERY_RECORD_CONFLICT)
	}
	if done {
		valid := false
		e = g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT fingerprint FROM wallet_group_proofs WHERE operation=?", operation)
			valid = len(row) == 1 && row[0] == fingerprint
			return e
		})
		if e != nil {
			return nil, e
		}
		if !valid {
			return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		result := make([]WalletGroup, 0, len(coordinates))
		for _, key := range coordinates {
			group, found, e := g.store.byCoordinates(ctx, key[0], key[1], key[2])
			if e != nil {
				return nil, e
			}
			if !found || group.State != "READY" {
				return nil, walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			result = append(result, g.bound(group))
		}
		return result, nil
	}
	var result []WalletGroup
	perform := func(ctx context.Context, master *native.MasterSeed, generation int64, current func(context.Context) error) error {
		if master != nil {
			if options.Certificate != nil {
				return walletError(sdk.INVALID_PARAMETER)
			}
			if e := records.VerifyPrivate(ctx, master, mercaweave.PrivateRecordOptions{MaximumGroups: g.policy.MaximumImportGroups, RequireLock: g.wallet.state.requireLock}); e != nil {
				return e
			}
			if e := records.VerifyPublic(ctx, g.library); e != nil {
				return e
			}
		} else {
			if options.Certificate == nil || trust == nil {
				return walletError(sdk.RECOVERY_AUTHENTICATION_FAILED)
			}
			commitment, e := hex.DecodeString(trust["commitment"].(string))
			if e != nil {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			if e = certificate.Verify(ctx, records, g.library, commitment); e != nil {
				return e
			}
		}
		// Reject authoritative shorter replacement before installing any new hold.
		for _, key := range coordinates {
			old, found, e := g.store.byCoordinates(ctx, key[0], key[1], key[2])
			if e != nil {
				return e
			}
			if found {
				part := grouped[key]
				if !bytes.Equal(old.PublicKey, part[0].PublicKey()) {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				known, e := g.store.members(ctx, old.RecordID, -1, 65)
				if e != nil {
					return e
				}
				internal := base + fmt.Sprintf("%d:%d:%d", key[0], key[1], key[2])
				if len(known) > len(part) && old.Operation != internal {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
			}
		}
		if work == nil {
			if e := current(ctx); e != nil {
				return e
			}
			if e := initializeRecovery(ctx, g.database, "MERCAWEAVE_RECORDS", map[string]any{"operation": operation, "fingerprint": fingerprint}); e != nil {
				return e
			}
			e := g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
				if master != nil {
					if e := requireGeneration(tx, generation); e != nil {
						return e
					}
				}
				// A concurrently replaced monitoring pin cannot authenticate a newly
				// committed import. Existing original proof identities remain intact.
				if master == nil {
					latest, e := monitoringTrust(tx)
					if e != nil {
						return e
					}
					if !canonicalEqual(latest, trust, 4096) {
						return walletError(sdk.RECOVERY_RECORD_CONFLICT)
					}
				}
				if e := saveInternalCheckpoint(tx, name, map[string]any{"fingerprint": fingerprint, "after": 0, "done": false}, false); e != nil {
					return e
				}
				var encoded, commitment any
				authentication := "PRIVATE_DERIVATION"
				if master == nil {
					encoded = certificateBytes
					b, e := hex.DecodeString(trust["commitment"].(string))
					if e != nil {
						return walletError(sdk.INVALID_RECOVERY_RECORD)
					}
					commitment = b
					authentication = "MONITORING_CERTIFICATE"
				}
				_, e := tx.Exec("INSERT INTO wallet_group_proofs(operation,fingerprint,records,certificate,trusted_commitment,authentication) VALUES(?,?,?,?,?,?)", operation, fingerprint, data, encoded, commitment, authentication)
				return e
			})
			if e != nil {
				return e
			}
		}
		var proof int64
		e := g.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT sequence,fingerprint FROM wallet_group_proofs WHERE operation=?", operation)
			if e != nil {
				return e
			}
			if len(row) != 2 || row[1] != fingerprint {
				return walletError(sdk.INVALID_RECOVERY_RECORD)
			}
			proof, e = rowNumber(row, 0)
			return e
		})
		if e != nil {
			return e
		}
		genesis, e := native.GenesisFromNetwork(records.Network())
		if e != nil {
			return e
		}
		for ordinal, key := range coordinates {
			old, found, e := g.store.byCoordinates(ctx, key[0], key[1], key[2])
			if e != nil {
				return e
			}
			if ordinal < after {
				if !found || old.State != "READY" {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				result = append(result, g.bound(old))
				continue
			}
			if e = current(ctx); e != nil {
				return e
			}
			part := grouped[key]
			group := old
			if !found {
				origin := "WATCH_ONLY"
				if master != nil {
					origin = "RECOVERED"
				}
				group, e = g.store.reserve(ctx, base+fmt.Sprintf("%d:%d:%d", key[0], key[1], key[2]), key[0], key[1], key[2], part[0].PublicKey(), groupReservationOptions{Origin: origin, Generation: generation, Recovery: true})
				if e != nil {
					return e
				}
			}
			members := make([]preparedGroupMember, 0, 64)
			if master != nil {
				secret, public, e := master.DeriveMercaWeave(ctx, genesis, key[0], key[1], key[2], native.SecretOptions{RequireLock: g.wallet.state.requireLock})
				if e != nil {
					return e
				}
				secret.Close()
				for position := uint32(0); position < 64; position++ {
					if e = current(ctx); e != nil {
						public.Close()
						return e
					}
					nonce, e := master.AddressNonce(ctx, genesis, key[0], key[1], key[2], position)
					if e != nil {
						public.Close()
						return e
					}
					program, e := public.MercaWeaveCommitment(ctx, genesis, nonce)
					if e != nil {
						public.Close()
						return e
					}
					address, e := addresses.New(records.Network(), 3, program)
					if e != nil {
						public.Close()
						return e
					}
					members = append(members, preparedGroupMember{position, nonce, address})
				}
				public.Close()
			} else {
				public, e := g.library.ImportPublicKey(ctx, part[0].PublicKey())
				if e != nil {
					return e
				}
				for _, entry := range part {
					program, e := public.MercaWeaveCommitment(ctx, genesis, entry.Nonce())
					if e != nil {
						public.Close()
						return e
					}
					address, e := addresses.New(records.Network(), 3, program)
					if e != nil {
						public.Close()
						return e
					}
					members = append(members, preparedGroupMember{entry.Position(), entry.Nonce(), address})
				}
				public.Close()
			}
			if e = current(ctx); e != nil {
				return e
			}
			group, e = g.store.finish(ctx, group.RecordID, members, generation, true)
			if e != nil {
				return e
			}
			result = append(result, g.bound(group))
			e = g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
				if _, e := tx.Exec("INSERT OR IGNORE INTO wallet_group_proof_links VALUES(?,?)", group.Sequence, proof); e != nil {
					return e
				}
				value, e := internalCheckpoint(tx, name)
				if e != nil {
					return e
				}
				saved, position, _, e := groupImportWork(value, len(coordinates))
				if e != nil || saved != fingerprint {
					return walletError(sdk.INVALID_RECOVERY_RECORD)
				}
				if position < ordinal+1 {
					return saveInternalCheckpoint(tx, name, map[string]any{"fingerprint": fingerprint, "after": ordinal + 1, "done": false}, false)
				}
				return nil
			})
			if e != nil {
				return e
			}
		}
		return g.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
			if e := saveInternalCheckpoint(tx, name, map[string]any{"fingerprint": fingerprint, "after": len(coordinates), "done": true}, true); e != nil {
				return e
			}
			return walletAudit(tx, "GROUP_RECORDS_IMPORTED", map[string]any{"operation": operation, "fingerprint": fingerprint, "groups": len(coordinates)}, nil)
		})
	}
	if g.wallet != nil {
		e = g.wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
			return use.session.withMaster(ctx, func(ctx context.Context, master *native.MasterSeed, session sessionUse) error {
				return perform(ctx, master, use.generation, use.current)
			})
		})
	} else {
		ctx, release, err := g.database.leaseContext(ctx)
		if err != nil {
			return nil, err
		}
		defer release()
		e = perform(ctx, nil, 0, func(ctx context.Context) error {
			if ctx.Err() != nil {
				return walletContextError(ctx)
			}
			return nil
		})
	}
	return result, e
}

func (g *GroupManager) RestoreGroups(ctx context.Context, operation string, data []byte, options GroupImportOptions) ([]WalletGroup, error) {
	return g.ImportRecords(ctx, operation, data, options)
}
