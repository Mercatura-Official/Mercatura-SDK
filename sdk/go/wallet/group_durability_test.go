// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/mercaweave"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func groupInterruptionFixture(t *testing.T, directory string) (*GroupManager, *GroupPSBTController, PSBTApproval) {
	t.Helper()
	ctx := context.Background()
	library := walletNative(t)
	if directory == "" {
		directory = t.TempDir()
	}
	if e := os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		t.Fatal(e)
	}
	zero := time.Duration(0)
	wallet, e := CreateEncrypted(ctx, filepath.Join(directory, "wallet.sqlite"), profile, []byte("owned interrupted group password"), library, OfflineSigner, EncryptedOptions{AutomaticLock: &zero})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	if e = wallet.Unlock(ctx, []byte("owned interrupted group password")); e != nil {
		t.Fatal(e)
	}
	g, e := NewGroupManager(wallet.state.database, GroupManagerOptions{Wallet: wallet})
	if e != nil {
		t.Fatal(e)
	}
	group, e := g.Create(ctx, "interruption-group", GroupCreateOptions{Authorize: true})
	if e != nil {
		t.Fatal(e)
	}
	manager, _ := NewGroupAddressManager(g)
	member, e := manager.Allocate(ctx, "interruption-member", group, true)
	if e != nil {
		t.Fatal(e)
	}
	groupAddress, e := addresses.Parse(member.Address(), profile)
	if e != nil {
		t.Fatal(e)
	}
	standardManager, _ := NewAddressManager(g.database, wallet)
	standardRecord, e := standardManager.Allocate(ctx, "interruption-standard", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	standardAddress, e := addresses.Parse(standardRecord.Address, profile)
	if e != nil {
		t.Fatal(e)
	}
	var public []byte
	e = wallet.withCustody(ctx, func(ctx context.Context, use custodyUse) error {
		return wallet.withOwnedStandardKey(ctx, use, standardRecord.Sequence, standardRecord.Script, func(ctx context.Context, _ *native.SecretKey, pub *native.PublicKey) error {
			var e error
			public, e = pub.Export(ctx)
			return e
		})
	})
	if e != nil {
		t.Fatal(e)
	}
	inputs := make([]wire.Input, 65)
	previous := make([]wire.Transaction, 65)
	publics := make([][]byte, 65)
	for i := range inputs {
		address := standardAddress
		if i == 0 {
			address = groupAddress
		} else {
			publics[i] = public
		}
		foreign, _ := id.ParseTransactionID(fmt.Sprintf("%064x", i+89100))
		previous[i] = syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, address, 10000)
		inputs[i], e = wire.NewInput(id.Outpoint{Transaction: previous[i].ID()}, 0xffffffff, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
	}
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{0x93}, 32))
	value, _ := amounts.New(650000 - 346)
	recipient, _ := wire.NewRecipient(destination, value)
	unsigned, e := wire.Unsigned(profile, inputs, []wire.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	authorization, e := mercaweave.NewMember(0, group.Record().PublicKey, member.Nonce())
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.PrepareGrouped(unsigned, previous, []mercaweave.Member{authorization}, publics)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(10000)
	rate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	controller, e := NewGroupPSBTController(g, 100)
	if e != nil {
		t.Fatal(e)
	}
	ticket, e := controller.Approve(ctx, "interrupted-group-signing", container, []wire.Recipient{recipient}, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	return g, controller, ticket
}
func inspectGroupPartialHold(t *testing.T, database *Database, ticket PSBTApproval, library *native.Library) {
	t.Helper()
	ctx := context.Background()
	var payload []byte
	e := database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT state,claim FROM wallet_operations WHERE operation=?", ticket.Operation)
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != "EXTERNAL_SIGNING" || row[1] != ticket.Claim {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		row, e = dbOne(tx, "SELECT p.payload,p.sha256 FROM wallet_psbt_artifacts p JOIN wallet_operations o ON o.sequence=p.operation_sequence WHERE o.operation=? AND p.kind='PARTIAL' ORDER BY p.sequence DESC LIMIT 1", ticket.Operation)
		if e != nil {
			return e
		}
		if len(row) != 2 {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		var ok bool
		payload, ok = row[0].([]byte)
		if !ok || shaHex(payload) != row[1] {
			return walletError(sdk.INVALID_RECOVERY_RECORD)
		}
		row, e = dbOne(tx, "SELECT (SELECT count(*) FROM wallet_psbt_reservations WHERE active=1),(SELECT count(*) FROM wallet_signed_evidence)")
		if e != nil {
			return e
		}
		if len(row) != 2 || row[0] != int64(65) || row[1] != int64(0) {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return nil
	})
	if e != nil {
		t.Fatal("partial durable hold", e)
	}
	container, e := psbt.ParseBytes(payload)
	if e != nil {
		t.Fatal(e)
	}
	identity, e := database.Identity()
	if e != nil {
		t.Fatal(e)
	}
	inspection, e := container.InspectGrouped(ctx, library, identity.Network(), 100, wire.TransactionResources{})
	if e != nil {
		t.Fatal(e)
	}
	complete := inspection.Complete()
	if !complete[0] {
		t.Fatal("completed native group signature lost")
	}
	unfinished := false
	for _, v := range complete[1:] {
		unfinished = unfinished || !v
	}
	if !unfinished {
		t.Fatal("interruption did not precede later private work")
	}
}

func TestActualGroupedSigningCancelLockAndCloseRetainCompletedAuthority(t *testing.T) {
	for _, action := range []string{"cancel", "lock", "close"} {
		t.Run(action, func(t *testing.T) {
			g, controller, ticket := groupInterruptionFixture(t, "")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			var result psbt.Container
			go func() { var e error; result, e = controller.Sign(ctx, ticket, true, false); done <- e }()
			waitForDurablePartial(t, g.database, done)
			path := g.database.state.db.Path()
			switch action {
			case "cancel":
				cancel()
			case "lock":
				if e := g.wallet.Lock(); e != nil {
					t.Fatal(e)
				}
			case "close":
				if e := g.wallet.Close(); e != nil {
					t.Fatal(e)
				}
			}
			e := <-done
			var typed *sdk.Error
			if !errors.As(e, &typed) || typed.Outcome() != m.Completed || !result.Valid() {
				t.Fatal("completed group work misclassified", e)
			}
			db := g.database
			if action == "close" {
				db, e = OpenDatabase(context.Background(), path, StoragePolicy{})
				if e != nil {
					t.Fatal(e)
				}
				defer db.Close()
			}
			inspectGroupPartialHold(t, db, ticket, g.library)
		})
	}
}

func TestActualGroupedSigningProcessKillRetainsPermanentPartialAndClaims(t *testing.T) {
	if !native.Available() {
		t.Skip("actual native grouped process interruption requires cgo")
	}
	if directory := os.Getenv("SDK10_GROUP_SIGNING_CHILD"); directory != "" {
		_, controller, ticket := groupInterruptionFixture(t, directory)
		encoded, e := json.Marshal(ticket)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(directory, "approved.json"), encoded, 0600); e != nil {
			t.Fatal(e)
		}
		_, e = controller.Sign(context.Background(), ticket, true, false)
		t.Fatal("parent failed to interrupt owned grouped signing", e)
	}
	directory := t.TempDir()
	if root := os.Getenv("SDK10_GROUP_PROCESS_DIRECTORY"); root != "" {
		if e := os.MkdirAll(root, 0700); e != nil {
			t.Fatal(e)
		}
		var e error
		directory, e = os.MkdirTemp(root, "group-process-")
		if e != nil {
			t.Fatal(e)
		}
	}
	if e := os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	executable, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	command := exec.Command(executable, "-test.run=^TestActualGroupedSigningProcessKillRetainsPermanentPartialAndClaims$", "-test.timeout=60s")
	command.Env = append(os.Environ(), "SDK10_GROUP_SIGNING_CHILD="+directory)
	log, e := os.OpenFile(filepath.Join(directory, "child.log"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	command.Stdout = log
	command.Stderr = log
	if e = command.Start(); e != nil {
		t.Fatal(e)
	}
	collected := false
	defer func() {
		if !collected {
			command.Process.Kill()
			command.Wait()
		}
	}()
	deadline := time.Now().Add(30 * time.Second)
	var encoded []byte
	for {
		encoded, e = os.ReadFile(filepath.Join(directory, "approved.json"))
		if e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("owned group child initialization", directory)
		}
		time.Sleep(time.Millisecond)
	}
	var ticket PSBTApproval
	if e = json.Unmarshal(encoded, &ticket); e != nil {
		t.Fatal(e)
	}
	database, e := OpenDatabase(context.Background(), filepath.Join(directory, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer database.Close()
	never := make(chan error)
	waitForDurablePartial(t, database, never)
	if e = command.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	e = command.Wait()
	collected = true
	if e == nil {
		t.Fatal("owned child was not killed")
	}
	if e = database.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenDatabase(context.Background(), filepath.Join(directory, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	inspectGroupPartialHold(t, reopened, ticket, walletNative(t))
	proof, _ := json.MarshalIndent(map[string]any{"status": "PASS", "actual_sigkill": true, "pid": command.Process.Pid, "operation": ticket.Operation, "claim": ticket.Claim, "unsigned_txid": ticket.UnsignedTransactionID.String(), "original_partial_native_verified": true, "active_input_reservations": 65, "automatic_replay": false}, "", "  ")
	if e = os.WriteFile(filepath.Join(directory, "RESULT.json"), append(proof, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
