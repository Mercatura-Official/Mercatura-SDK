// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func TestOwnedPythonTypeScriptWalletInterchangeImport(t *testing.T) {
	directory := os.Getenv("SDK10_WALLET_INTEROP_DIR")
	if directory == "" {
		t.Skip("maintainer-owned persistent reverse interchange not requested")
	}
	var manifest struct {
		Identity  string `json:"identity"`
		Password  string `json:"password"`
		Root      string `json:"root_commitment"`
		Raw       string `json:"signed_raw"`
		Operation string `json:"psbt_operation"`
		Claim     string `json:"psbt_claim"`
		Unsigned  string `json:"unsigned_txid"`
		Addresses []struct {
			Sequence  int64  `json:"sequence"`
			Record    string `json:"record_id"`
			Operation string `json:"operation"`
			Address   string `json:"address"`
			Script    string `json:"script"`
			Origin    string `json:"origin"`
		} `json:"addresses"`
	}
	data, e := os.ReadFile(filepath.Join(directory, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, &manifest); e != nil {
		t.Fatal(e)
	}
	library := walletNative(t)
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{})
	maximum, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	unsigned, e := id.ParseTransactionID(manifest.Unsigned)
	if e != nil {
		t.Fatal(e)
	}
	ticket := PSBTApproval{manifest.Operation, manifest.Claim, unsigned}
	for _, producer := range []string{"python", "typescript"} {
		t.Run(producer, func(t *testing.T) {
			output := filepath.Join(directory, "go-import-"+producer+"-"+os.Getenv("SDK10_WALLET_INTEROP_ATTEMPT"))
			restored, e := RestoreBackup(ctx, filepath.Join(directory, producer+".backup"), output, []byte(manifest.Password), profile, library, RestoreBackupOptions{}, true)
			if e != nil {
				t.Fatal(e)
			}
			database, e := OpenDatabase(ctx, filepath.Join(restored, "wallet.sqlite"), StoragePolicy{})
			if e != nil {
				t.Fatal(e)
			}
			identity, e := database.Identity()
			if e != nil {
				t.Fatal(e)
			}
			encoded, e := identity.Encode()
			if e != nil || encoded != manifest.Identity {
				t.Fatal("identity", e)
			}
			wallet, e := OpenEncrypted(ctx, database, library, EncryptedOptions{})
			if e != nil {
				database.Close()
				t.Fatal(e)
			}
			defer wallet.Close()
			if _, e = wallet.Derive(ctx, "must-stay-locked", DeriveOptions{}); !errors.Is(e, sdk.WALLET_LOCKED) {
				t.Fatal("unlocked restore", e)
			}
			if e = wallet.Unlock(ctx, []byte(manifest.Password)); e != nil {
				t.Fatal(e)
			}
			if _, e = wallet.Derive(ctx, "must-retain-recovery-hold", DeriveOptions{}); !errors.Is(e, sdk.ACCOUNTING_INCOMPLETE) {
				t.Fatal("lost recovery hold", e)
			}
			fresh, e := BackupFreshness(ctx, database)
			if e != nil || fresh != "UNKNOWN" {
				t.Fatal(fresh, e)
			}
			owners, e := database.AddressPage(ctx, 0, 128)
			if e != nil || len(owners) != len(manifest.Addresses) {
				t.Fatal("ownership count", e)
			}
			for i, v := range owners {
				expected := manifest.Addresses[i]
				if v.Sequence != expected.Sequence || v.RecordID != expected.Record || v.OperationID != expected.Operation || v.Address != expected.Address || hex.EncodeToString(v.Script) != expected.Script || string(v.Origin) != expected.Origin {
					t.Fatal("permanent ownership", i)
				}
			}
			controller, e := NewPSBTController(database, wallet)
			if e != nil {
				t.Fatal(e)
			}
			container, e := controller.Result(ctx, ticket)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := container.FinalizeStandard(ctx, library, profile, psbt.FinalizeOptions{Limits: limits})
			if e != nil || hex.EncodeToString(raw) != manifest.Raw {
				t.Fatal("archive PSBT", e)
			}
			store, _ := NewStateStore(database)
			evidence, found, e := store.SignedEvidence(ctx, ticket.Operation)
			if e != nil || !found || hex.EncodeToString(evidence.Raw()) != manifest.Raw {
				t.Fatal("archive signed evidence", e)
			}
			for _, format := range []native.PortableFormat{native.PortableSeed, native.PortableKey} {
				extension := ".pqseed"
				if format == native.PortableKey {
					extension = ".pqkey"
				}
				record, e := os.ReadFile(filepath.Join(directory, producer+extension))
				if e != nil {
					t.Fatal(e)
				}
				genesis, _ := native.GenesisFromNetwork(profile)
				seed, metadata, e := library.ImportPortable(ctx, record, genesis, format, native.SecretOptions{})
				if e != nil {
					t.Fatal(e)
				}
				var secret *native.SecretKey
				var public *native.PublicKey
				if format == native.PortableSeed {
					if metadata != (native.SeedMetadata{Account: 0, NextReceiving: 3, NextChange: 1}) {
						seed.Close()
						t.Fatal("portable highwaters", metadata)
					}
					secret, public, e = seed.DeriveStandard(ctx, genesis, 0, 0, 0, native.SecretOptions{})
				} else {
					secret, public, e = seed.Keypair(ctx, native.SecretOptions{})
				}
				seed.Close()
				if e != nil {
					t.Fatal(e)
				}
				commitment, e := public.StandardCommitment(ctx)
				secret.Close()
				public.Close()
				if e != nil {
					t.Fatal(e)
				}
				expected := manifest.Root
				if format == native.PortableKey {
					expected = manifest.Addresses[len(manifest.Addresses)-1].Script[4:]
				}
				if hex.EncodeToString(commitment) != expected {
					t.Fatal("portable key commitment")
				}
			}
			encodedPSBT, e := os.ReadFile(filepath.Join(directory, producer+"-signed.psbt"))
			if e != nil {
				t.Fatal(e)
			}
			independent, e := psbt.ParseBytes(encodedPSBT)
			if e != nil {
				t.Fatal(e)
			}
			raw, e = independent.FinalizeStandard(ctx, library, profile, psbt.FinalizeOptions{Limits: limits})
			if e != nil {
				t.Fatal(e)
			}
			expected, e := os.ReadFile(filepath.Join(directory, producer+"-signed.raw"))
			if e != nil || !bytes.Equal(raw, expected) {
				t.Fatal("producer PSBT finalization", e)
			}
			if independent.Unsigned().ID() != ticket.UnsignedTransactionID {
				t.Fatal("producer changed unsigned transaction")
			}
		})
	}
}

// This maintainer export is opt-in, requires a new owned persistent directory and
// contains only explicitly public synthetic seeds/passwords and encrypted state.
// It never connects to Core or authorizes real funds.
func TestOwnedWalletInterchangeExport(t *testing.T) {
	directory := os.Getenv("SDK10_WALLET_INTEROP_DIR")
	if directory == "" {
		t.Skip("maintainer-owned persistent interchange export not requested")
	}
	if e := privatePath(filepath.Join(directory, "manifest.json")); e != nil {
		t.Fatal(e)
	}
	library := walletNative(t)
	ctx := context.Background()
	profile, _ := network.New(network.Regtest, network.Options{})
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}
	master, e := library.ImportMasterSeed(ctx, seed, native.SecretOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer master.Close()
	source := filepath.Join(directory, "go-source")
	if e = os.Mkdir(source, 0700); e != nil {
		t.Fatal("preserve previous interchange attempts", e)
	}
	password := []byte("SDK10 public synthetic wallet interoperability password")
	wallet, e := encryptedFromMaster(ctx, filepath.Join(source, "wallet.sqlite"), master, profile, password, library, Private, EncryptedOptions{})
	if e != nil {
		t.Fatal(e)
	}
	defer wallet.Close()
	if e = wallet.Unlock(ctx, password); e != nil {
		t.Fatal(e)
	}
	manager, e := NewAddressManager(wallet.state.database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	records := []AddressRecord{}
	for _, o := range []DeriveOptions{{0, 0}, {0, 0}, {0, 0}, {0, 1}, {7, 0}} {
		record, e := manager.Allocate(ctx, "interop-address-"+string(rune('A'+len(records))), o)
		if e != nil {
			t.Fatal(e)
		}
		records = append(records, record)
	}
	child, e := wallet.ImportChildSeed(ctx, "interop-import", bytes.Repeat([]byte{0x42}, 32), true)
	if e != nil {
		t.Fatal(e)
	}
	imported, e := manager.AllocateImported(ctx, "interop-imported-address", child)
	if e != nil {
		t.Fatal(e)
	}
	records = append(records, imported)
	if _, e = ExportSeedRecord(ctx, wallet, filepath.Join(directory, "go.pqseed"), 0, true); e != nil {
		t.Fatal(e)
	}
	if _, e = ExportPrivateRecord(ctx, wallet, child, filepath.Join(directory, "go.pqkey"), true); e != nil {
		t.Fatal(e)
	}
	receive, e := addresses.Parse(records[0].Address, profile)
	if e != nil {
		t.Fatal(e)
	}
	foreign, _ := id.ParseTransactionID("7c0b65e40a19dc118554adfa9ce6bc38e9cb63d7ff641c5a64958419ab31be32")
	previous := syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, receive, 10000)
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{0x73}, 32))
	amount, _ := amounts.New(4997)
	recipient, _ := wire.NewRecipient(destination, amount)
	input, _ := wire.NewInput(id.Outpoint{Transaction: previous.ID()}, 0xffffffff, nil, nil)
	unsigned, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient, recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.PrepareStandard(unsigned, []wire.Transaction{previous}, nil)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	controller, e := NewPSBTController(wallet.state.database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := controller.Approve(ctx, "interop-offline-payment", container, []wire.Recipient{recipient, recipient}, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := controller.Sign(ctx, ticket, true, false)
	if e != nil {
		t.Fatal(e)
	}
	signedBytes, e := signed.Bytes()
	if e != nil {
		t.Fatal(e)
	}
	signedFile, e := createPrivateFile(filepath.Join(directory, "go-signed.psbt"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = signedFile.Write(signedBytes); e == nil {
		e = signedFile.Sync()
	}
	closeError := signedFile.Close()
	if e != nil || closeError != nil {
		t.Fatal(e, closeError)
	}
	raw, e := signed.FinalizeStandard(ctx, library, profile, psbt.FinalizeOptions{Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	receipt, e := CreateBackup(ctx, wallet, filepath.Join(directory, "go.backup"), password, BackupOptions{}, true)
	if e != nil {
		t.Fatal(e)
	}
	identity, e := wallet.state.identity.Encode()
	if e != nil {
		t.Fatal(e)
	}
	publicAddresses := make([]any, len(records))
	for i, v := range records {
		publicAddresses[i] = map[string]any{"sequence": v.Sequence, "record_id": v.RecordID, "operation": v.OperationID, "address": v.Address, "script": hex.EncodeToString(v.Script), "origin": string(v.Origin)}
	}
	manifest := map[string]any{"scope": "Explicitly public synthetic seed/password; encrypted archives and offline-only signatures, no real funds or live DB sharing", "seed": hex.EncodeToString(seed), "password": string(password), "identity": identity, "addresses": publicAddresses, "root_commitment": wallet.state.identity.RootCommitment(), "backup_sha256": receipt.SHA256, "signed_raw": hex.EncodeToString(raw), "unsigned_raw": unsigned.Hex(), "psbt_operation": ticket.Operation, "psbt_claim": ticket.Claim, "unsigned_txid": ticket.UnsignedTransactionID.String()}
	file, e := createPrivateFile(filepath.Join(directory, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.NewEncoder(file).Encode(manifest); e == nil {
		e = file.Sync()
	}
	closeError = file.Close()
	if e != nil || closeError != nil {
		t.Fatal(e, closeError)
	}
}
