// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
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
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func multiInputPSBT(t *testing.T, profiles []addresses.Address) (psbt.Container, []wire.Recipient, amounts.FeeLimits) {
	t.Helper()
	profile := profiles[0].Network()
	inputs := make([]wire.Input, len(profiles))
	previous := make([]wire.Transaction, len(profiles))
	for i, address := range profiles {
		foreign, _ := id.ParseTransactionID(fmt.Sprintf("%064x", i+100))
		previous[i] = syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, address, 10000)
		inputs[i], _ = wire.NewInput(id.Outpoint{Transaction: previous[i].ID()}, 0xffffffff, nil, nil)
	}
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{83}, 32))
	fee := (int64(len(inputs))*5310 + 100 + 999) / 1000
	amount, _ := amounts.New(int64(len(inputs))*10000 - fee)
	recipient, _ := wire.NewRecipient(destination, amount)
	unsigned, e := wire.Unsigned(profile, inputs, []wire.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.PrepareStandard(unsigned, previous, nil)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(10000)
	rate, _ := amounts.NewFeeRate(1, 10)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	return container, []wire.Recipient{recipient}, limits
}

func TestMultiOwnerPartialPSBTRequiresEachExplicitCustodyApproval(t *testing.T) {
	library := walletNative(t)
	first, _, a := offlineFixture(t, library)
	second, _, b := offlineFixture(t, library)
	container, recipients, limits := multiInputPSBT(t, []addresses.Address{a, b})
	ctx := context.Background()
	one, _ := NewPSBTController(first.state.database, first)
	two, _ := NewPSBTController(second.state.database, second)
	ticket, e := one.Approve(ctx, "first-owner", container, recipients, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = one.Sign(ctx, ticket, true, false); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("foreign authority accepted", e)
	}
	partial, e := one.Sign(ctx, ticket, true, true)
	if e != nil {
		t.Fatal(e)
	}
	if complete, e := completeStandardPSBT(partial); e != nil || complete {
		t.Fatal("partial unexpectedly complete", e)
	}
	if _, e = one.Sign(ctx, ticket, true, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("partial replay", e)
	}
	other, e := two.Approve(ctx, "second-owner", partial, recipients, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	full, e := two.Sign(ctx, other, true, true)
	if e != nil {
		t.Fatal(e)
	}
	beforePublic, beforeSignature, _ := partial.StandardAuthority(0)
	afterPublic, afterSignature, _ := full.StandardAuthority(0)
	if !bytes.Equal(beforePublic, afterPublic) || !bytes.Equal(beforeSignature, afterSignature) {
		t.Fatal("first completed authorization replaced")
	}
	raw, e := one.Accept(ctx, ticket, full, library, true)
	if e != nil {
		t.Fatal(e)
	}
	expected, e := full.FinalizeStandard(ctx, library, first.state.identity.Network(), psbt.FinalizeOptions{Limits: limits})
	if e != nil || !bytes.Equal(raw, expected) {
		t.Fatal("partial import exact bytes", e)
	}
}

func TestCompletedSigningGenerationRevocationRetainsOriginalRawAndReservations(t *testing.T) {
	wallet, _, signer, preview, _ := independentSigningFixture(t)
	ctx := context.Background()
	reservation, e := signer.Approve(ctx, "generation-at-completion", preview, true)
	if e != nil {
		t.Fatal(e)
	}
	// A second custody owner changing the password increments this same durable
	// epoch. Inject that exact fence at the first completed-signature commit.
	e = wallet.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_generation AFTER INSERT ON wallet_psbt_artifacts WHEN NEW.kind='PARTIAL' BEGIN UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1; END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	result, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	var typed *sdk.Error
	if len(result.Raw()) == 0 || !errors.As(e, &typed) || typed.Outcome() != m.Completed || result.State() != "RECONCILIATION" {
		t.Fatal("completed evidence/outcome lost", result.State(), e)
	}
	evidence, found, e := signer.store.SignedEvidence(ctx, reservation.Operation)
	if e != nil || !found || !bytes.Equal(result.Raw(), evidence.Raw()) {
		t.Fatal("original signed bytes missing", e)
	}
	operation, found, e := signer.store.Operation(ctx, reservation.Operation)
	if e != nil || !found || operation.State != "RECONCILIATION" {
		t.Fatal("fence reopened readiness", operation.State, e)
	}
	e = wallet.state.database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT count(*) FROM wallet_reservations WHERE active=1")
		if e == nil && (len(row) != 1 || row[0] != int64(1)) {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
}

func TestPartialStandardSignatureGenerationRevocationReportsCompleted(t *testing.T) {
	owned, provider, _, original, library := independentSigningFixture(t)
	ctx := context.Background()
	// Obtain the permanent receiving script from its actual original transaction.
	first, e := provider.blocks[0].Transaction(0)
	if e != nil {
		t.Fatal(e)
	}
	address, e := addresses.New(provider.network, 2, first.Outputs()[0].Script()[2:])
	if e != nil {
		t.Fatal(e)
	}
	foreign, _ := id.ParseTransactionID(fmt.Sprintf("%064x", 9876))
	second := syntheticTransaction(t, provider.network, id.Outpoint{Transaction: foreign}, address, 123)
	provider.appendBlock(t, "second distinct owned input", second)
	syncToCompletion(t, owned.state.database, provider, 2, 80)
	selector, e := NewCoinSelector(owned.state.database, provider, SelectionPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	target, _ := amounts.New(200)
	maximum, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 1000)
	plan, e := selector.Plan(ctx, SelectionRequest{Target: target, FeeRate: rate, MaximumFee: maximum, BaseSize: 150})
	if e != nil || len(plan.Outputs()) != 2 {
		t.Fatal("two independently eligible inputs", e)
	}
	change, found, e := owned.state.database.AddressLookup(ctx, original.Change().Address().ScriptPubKey())
	if e != nil || !found {
		t.Fatal(e)
	}
	planner, _ := NewFeePlanner(owned)
	units, _ := amounts.New(100)
	recipient, _ := wire.NewRecipient(original.recipients[0].Address(), units)
	maxRate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, maxRate)
	preview, e := planner.Preview(ctx, plan, []wire.Recipient{recipient, recipient}, change, FundingOptions{Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	signer, e := NewStandardSigner(owned, provider, amounts.FeeRate{})
	if e != nil {
		t.Fatal(e)
	}
	reservation, e := signer.Approve(ctx, "partial-generation-fence", preview, true)
	if e != nil {
		t.Fatal(e)
	}
	e = owned.state.database.atomic(ctx, true, func(tx *sqlite.Tx) error {
		_, e := tx.Exec("CREATE TRIGGER qualification_partial_generation AFTER INSERT ON wallet_psbt_artifacts WHEN NEW.kind='PARTIAL' BEGIN UPDATE encrypted_vault SET generation=generation+1 WHERE singleton=1; END")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	result, e := signer.Sign(ctx, reservation.Operation, reservation.Claim, true)
	var typed *sdk.Error
	if len(result.Raw()) != 0 || !errors.As(e, &typed) || typed.Outcome() != m.Completed {
		t.Fatal("first completed signature classified as unperformed", e)
	}
	artifacts, e := signer.signing.ArtifactPage(ctx, reservation.Operation, reservation.Claim, 0, 128)
	if e != nil || len(artifacts) != 1 {
		t.Fatal("first original partial not retained", e)
	}
	partial, e := psbt.ParseBytes(artifacts[0].Bytes())
	if e != nil {
		t.Fatal(e)
	}
	if e = partial.VerifySuppliedStandard(ctx, library, provider.network); e != nil {
		t.Fatal(e)
	}
	_, firstSignature, e := partial.StandardAuthority(0)
	if e != nil || len(firstSignature) != 3309 {
		t.Fatal("completed first native signature lost", e)
	}
	_, secondSignature, e := partial.StandardAuthority(1)
	if e != nil || len(secondSignature) != 0 {
		t.Fatal("revoked second authority dispatched", e)
	}
	operation, found, e := signer.store.Operation(ctx, reservation.Operation)
	if e != nil || !found || operation.State != "EXTERNAL_SIGNING" {
		t.Fatal("partial claim reopened", operation.State, e)
	}
}

func waitForDurablePartial(t *testing.T, database *Database, done <-chan error) {
	t.Helper()
	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case e := <-done:
			t.Fatal("private work finished before interruption boundary", e)
		case <-deadline.C:
			t.Fatal("no completed durable partial evidence")
		case <-tick.C:
		}
		found := false
		e := database.atomic(context.Background(), false, func(tx *sqlite.Tx) error {
			row, e := dbOne(tx, "SELECT 1 FROM wallet_psbt_artifacts WHERE kind='PARTIAL' LIMIT 1")
			found = row != nil
			return e
		})
		if e != nil {
			t.Fatal(e)
		}
		if found {
			return
		}
	}
}

func TestInterruptedMultiInputSigningRetainsPartialAndRevokesFurtherAuthority(t *testing.T) {
	for _, action := range []string{"cancel", "lock", "close"} {
		t.Run(action, func(t *testing.T) {
			library := walletNative(t)
			wallet, _, address := offlineFixture(t, library)
			profiles := make([]addresses.Address, 64)
			for i := range profiles {
				profiles[i] = address
			}
			container, recipients, limits := multiInputPSBT(t, profiles)
			controller, _ := NewPSBTController(wallet.state.database, wallet)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ticket, e := controller.Approve(ctx, "interrupted-signing", container, recipients, PSBTApproveOptions{Limits: limits}, true)
			if e != nil {
				t.Fatal(e)
			}
			done := make(chan error, 1)
			var returned psbt.Container
			go func() { var e error; returned, e = controller.Sign(ctx, ticket, true, false); done <- e }()
			waitForDurablePartial(t, wallet.state.database, done)
			path := wallet.state.database.state.db.Path()
			switch action {
			case "cancel":
				cancel()
			case "lock":
				if e = wallet.Lock(); e != nil {
					t.Fatal(e)
				}
			case "close":
				if e = wallet.Close(); e != nil {
					t.Fatal(e)
				}
			}
			e = <-done
			var typed *sdk.Error
			if !errors.As(e, &typed) || typed.Outcome() != m.Completed {
				t.Fatal("partial execution reported unperformed", e)
			}
			if _, sig, e := returned.StandardAuthority(0); e != nil || len(sig) != 3309 {
				t.Fatal("completed signature return lost", e)
			}
			database := wallet.state.database
			if action == "close" {
				database, e = OpenDatabase(context.Background(), path, StoragePolicy{})
				if e != nil {
					t.Fatal(e)
				}
				defer database.Close()
			}
			checkPartialHold(t, database, ticket, library)
		})
	}
}

func checkPartialHold(t *testing.T, database *Database, ticket PSBTApproval, library *native.Library) {
	t.Helper()
	ctx := context.Background()
	store, _ := NewStateStore(database)
	operation, found, e := store.Operation(ctx, ticket.Operation)
	if e != nil || !found || operation.State != "EXTERNAL_SIGNING" {
		t.Fatal("missing durable signing hold", operation.State, e)
	}
	var payload []byte
	e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT payload FROM wallet_psbt_artifacts WHERE kind='PARTIAL' ORDER BY sequence DESC LIMIT 1")
		if e == nil && len(row) == 1 {
			payload, _ = row[0].([]byte)
		}
		return e
	})
	if e != nil || len(payload) == 0 {
		t.Fatal("no durable completed evidence", e)
	}
	partial, e := psbt.ParseBytes(payload)
	if e != nil {
		t.Fatal(e)
	}
	identity, _ := database.Identity()
	if e = partial.VerifySuppliedStandard(ctx, library, identity.Network()); e != nil {
		t.Fatal(e)
	}
	count := 0
	for i := range partial.Unsigned().Inputs() {
		_, signature, _ := partial.StandardAuthority(i)
		if len(signature) > 0 {
			count++
		}
	}
	if count < 1 || count >= len(partial.Unsigned().Inputs()) {
		t.Fatal("qualification did not interrupt actual partial signing", count)
	}
	e = database.atomic(ctx, false, func(tx *sqlite.Tx) error {
		row, e := dbOne(tx, "SELECT count(*) FROM wallet_psbt_reservations WHERE active=1")
		if e == nil && (len(row) != 1 || row[0] != int64(len(partial.Unsigned().Inputs()))) {
			return walletError(sdk.ACCOUNTING_INCOMPLETE)
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
}

func TestSigningProcessKillPreservesOriginalCompletedPartial(t *testing.T) {
	if !native.Available() {
		t.Skip("actual native signing interruption requires cgo")
	}
	if directory := os.Getenv("SDK10_SIGNING_KILL_CHILD"); directory != "" {
		library := walletNative(t)
		profileWallet, _, _ := offlineFixture(t, library)
		profile := profileWallet.state.identity.Network()
		wallet, e := CreateEncrypted(context.Background(), filepath.Join(directory, "wallet.sqlite"), profile, []byte("owned kill fixture password"), library, OfflineSigner, EncryptedOptions{})
		if e != nil {
			t.Fatal(e)
		}
		defer wallet.Close()
		if e = wallet.Unlock(context.Background(), []byte("owned kill fixture password")); e != nil {
			t.Fatal(e)
		}
		manager, _ := NewAddressManager(wallet.state.database, wallet)
		record, e := manager.Allocate(context.Background(), "kill-receive", DeriveOptions{})
		if e != nil {
			t.Fatal(e)
		}
		address, e := addresses.Parse(record.Address, profile)
		if e != nil {
			t.Fatal(e)
		}
		profiles := make([]addresses.Address, 64)
		for i := range profiles {
			profiles[i] = address
		}
		container, recipients, limits := multiInputPSBT(t, profiles)
		controller, _ := NewPSBTController(wallet.state.database, wallet)
		ticket, e := controller.Approve(context.Background(), "kill-signing", container, recipients, PSBTApproveOptions{Limits: limits}, true)
		if e != nil {
			t.Fatal(e)
		}
		data := []byte(ticket.Claim + "\n" + ticket.UnsignedTransactionID.String())
		if e = os.WriteFile(filepath.Join(directory, "approved"), data, 0600); e != nil {
			t.Fatal(e)
		}
		_, e = controller.Sign(context.Background(), ticket, true, false)
		t.Fatal("parent failed to interrupt owned signing", e)
	}
	directory := t.TempDir()
	if e := os.Chmod(directory, 0700); e != nil {
		t.Fatal(e)
	}
	executable, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	command := exec.Command(executable, "-test.run=^TestSigningProcessKillPreservesOriginalCompletedPartial$", "-test.timeout=60s")
	command.Env = append(os.Environ(), "SDK10_SIGNING_KILL_CHILD="+directory)
	var log bytes.Buffer
	command.Stdout = &log
	command.Stderr = &log
	if e = command.Start(); e != nil {
		t.Fatal(e)
	}
	killed := false
	defer func() {
		if !killed {
			command.Process.Kill()
			command.Wait()
		}
	}()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, e = os.Stat(filepath.Join(directory, "approved")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child initialization", log.String())
		}
		time.Sleep(time.Millisecond)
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
	killed = true
	if e == nil {
		t.Fatal("child was not killed")
	}
	if e = database.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := OpenDatabase(context.Background(), filepath.Join(directory, "wallet.sqlite"), StoragePolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	store, _ := NewStateStore(reopened)
	operation, found, e := store.Operation(context.Background(), "kill-signing")
	if e != nil || !found {
		t.Fatal(e)
	}
	// The claim remains a permanent one-time ownership fence after SIGKILL.
	data, e := os.ReadFile(filepath.Join(directory, "approved"))
	if e != nil {
		t.Fatal(e)
	}
	parts := bytes.Split(data, []byte("\n"))
	unsigned, e := id.ParseTransactionID(string(parts[1]))
	if e != nil {
		t.Fatal(e)
	}
	if operation.Claim != string(parts[0]) {
		t.Fatal("claim changed after SIGKILL")
	}
	checkPartialHold(t, reopened, PSBTApproval{"kill-signing", string(parts[0]), unsigned}, walletNative(t))
}
