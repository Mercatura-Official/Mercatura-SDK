// SPDX-License-Identifier: MIT
package wallet

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	id "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/identifiers"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/psbt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/transactions/wire"
)

func offlineFixture(t *testing.T, library *native.Library) (*Encrypted, AddressRecord, addresses.Address) {
	t.Helper()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	profile, _ := network.New(network.Regtest, network.Options{})
	timeout := time.Duration(0)
	wallet, e := CreateEncrypted(context.Background(), filepath.Join(dir, "offline.sqlite"), profile, []byte("owned offline password"), library, OfflineSigner, EncryptedOptions{AutomaticLock: &timeout})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { wallet.Close() })
	if e = wallet.Unlock(context.Background(), []byte("owned offline password")); e != nil {
		t.Fatal(e)
	}
	manager, e := NewAddressManager(wallet.state.database, wallet)
	if e != nil {
		t.Fatal(e)
	}
	receive, e := manager.Allocate(context.Background(), "offline-receive", DeriveOptions{})
	if e != nil {
		t.Fatal(e)
	}
	address, e := addresses.Parse(receive.Address, profile)
	if e != nil {
		t.Fatal(e)
	}
	return wallet, receive, address
}
func offlinePSBTFixture(t *testing.T) (*Encrypted, *PSBTController, *PSBTController, psbt.Container, []wire.Recipient, amounts.FeeLimits, *native.Library) {
	t.Helper()
	library := walletNative(t)
	offline, _, receive := offlineFixture(t, library)
	profile := offline.state.identity.Network()
	foreign, _ := id.ParseTransactionID(strings.Repeat("55", 32))
	previous := syntheticTransaction(t, profile, id.Outpoint{Transaction: foreign}, receive, 50000)
	destination, _ := addresses.New(profile, 2, bytes.Repeat([]byte{0x99}, 32))
	amount, _ := amounts.New(49994)
	recipient, _ := wire.NewRecipient(destination, amount)
	input, _ := wire.NewInput(id.Outpoint{Transaction: previous.ID()}, 0xffffffff, nil, nil)
	unsigned, e := wire.Unsigned(profile, []wire.Input{input}, []wire.Recipient{recipient}, 0)
	if e != nil {
		t.Fatal(e)
	}
	container, e := psbt.PrepareStandard(unsigned, []wire.Transaction{previous}, nil)
	if e != nil {
		t.Fatal(e)
	}
	globals := container.Global()
	globals = append(globals, psbt.Entry{Key: []byte{0x5a, 1}, Value: []byte{0, 1, 255}})
	container, e = psbt.New(globals, container.Inputs(), container.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	offlineController, e := NewPSBTController(offline.state.database, offline)
	if e != nil {
		t.Fatal(e)
	}
	watchDB := databaseFixture(t, WatchOnly)
	manager, e := NewAddressManager(watchDB, nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = manager.Watch(context.Background(), "permanent-watch-receive", receive, true); e != nil {
		t.Fatal(e)
	}
	watch, e := NewPSBTController(watchDB, nil)
	if e != nil {
		t.Fatal(e)
	}
	maximum, _ := amounts.New(100)
	rate, _ := amounts.NewFeeRate(1, 100)
	limits, _ := amounts.NewFeeLimits(maximum, rate)
	return offline, offlineController, watch, container, []wire.Recipient{recipient}, limits, library
}
func TestWatchOnlyOfflinePSBTHandoffNativeSigningAndExactSignedImport(t *testing.T) {
	offline, signer, watch, container, recipients, limits, library := offlinePSBTFixture(t)
	ctx := context.Background()
	if watch.wallet != nil {
		t.Fatal("watch-only controller retained private owner")
	}
	watchTicket, e := watch.Approve(ctx, "watch-handoff", container, recipients, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	exported, e := watch.Export(ctx, watchTicket, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = watch.CancelUnsigned(ctx, watchTicket, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("exposed unsigned transaction canceled", e)
	}
	if _, e = watch.Sign(ctx, watchTicket, true, false); !errors.Is(e, sdk.WALLET_CAPABILITY_UNAVAILABLE) {
		t.Fatal("watch-only signing", e)
	}
	offlineTicket, e := signer.Approve(ctx, "offline-explicit-approval", exported, recipients, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	signed, e := signer.Sign(ctx, offlineTicket, true, false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = signer.Sign(ctx, offlineTicket, true, false); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal("offline signing replay", e)
	}
	if e = offline.Lock(); e != nil {
		t.Fatal(e)
	}
	raw, e := watch.Accept(ctx, watchTicket, signed, library, true)
	if e != nil {
		t.Fatal(e)
	}
	expected, e := signed.StandardTransaction(400000)
	if e != nil || !bytes.Equal(raw, expected.Raw()) {
		t.Fatal(e)
	}
	stored, found, e := watch.store.SignedEvidence(ctx, watchTicket.Operation)
	if e != nil || !found || !bytes.Equal(stored.Raw(), raw) {
		t.Fatal(found, e)
	}
	result, e := watch.Result(ctx, watchTicket)
	if e != nil {
		t.Fatal(e)
	}
	present := false
	for _, entry := range result.Global() {
		if bytes.Equal(entry.Key, []byte{0x5a, 1}) && bytes.Equal(entry.Value, []byte{0, 1, 255}) {
			present = true
		}
	}
	if !present {
		t.Fatal("original unknown global evidence lost")
	}
}
func TestOfflinePSBTWrongRecipientsAndOnlyUnexposedCancellation(t *testing.T) {
	_, signer, watch, container, recipients, limits, _ := offlinePSBTFixture(t)
	ctx := context.Background()
	amount, _ := amounts.New(49993)
	wrong, _ := wire.NewRecipient(recipients[0].Address(), amount)
	if _, e := watch.Approve(ctx, "wrong-recipient", container, []wire.Recipient{wrong}, PSBTApproveOptions{Limits: limits}, true); !errors.Is(e, sdk.INVALID_TRANSACTION_BALANCE) {
		t.Fatal(e)
	}
	ticket, e := watch.Approve(ctx, "cancel-before-export", container, recipients, PSBTApproveOptions{Limits: limits}, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = watch.CancelUnsigned(ctx, ticket, false); !errors.Is(e, sdk.SPENDING_LIMIT_EXCEEDED) {
		t.Fatal(e)
	}
	if e = watch.CancelUnsigned(ctx, ticket, true); e != nil {
		t.Fatal(e)
	}
	if _, e = watch.Export(ctx, ticket, true); !errors.Is(e, sdk.RECOVERY_RECORD_CONFLICT) {
		t.Fatal(e)
	}
	if _, e = watch.Approve(ctx, "new-after-cancel", container, recipients, PSBTApproveOptions{Limits: limits}, true); e != nil {
		t.Fatal("cancellation retained active reservation", e)
	}
	globals := container.Global()
	inputs := container.Inputs()
	inputs[0] = append(inputs[0], psbt.Entry{Key: []byte{2, 1}, Value: []byte{1}})
	ecdsa, e := psbt.New(globals, inputs, container.Outputs())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = signer.Approve(ctx, "prohibited-substitution", ecdsa, recipients, PSBTApproveOptions{Limits: limits}, true); !errors.Is(e, sdk.INVALID_PSBT) {
		t.Fatal("ECDSA substitution", e)
	}
}
