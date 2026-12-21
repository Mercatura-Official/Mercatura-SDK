// SPDX-License-Identifier: MIT
// Regtest-only group creation/distribution. No RPC, signing or spending occurs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/native"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/wallet"
)

func run() error {
	directory := flag.String("directory", "", "new wallet file's existing owned0700 directory")
	libraryPath := flag.String("library", "", "absolute qualified libmercatura path")
	libraryDigest := flag.String("library-sha256", "", "expected digest from a verified artifact manifest, or empty for the reference build")
	flag.Parse()
	password := []byte(os.Getenv("SDK_EXAMPLE_PASSWORD"))
	defer clear(password)
	if !filepath.IsAbs(*directory) || !filepath.IsAbs(*libraryPath) || len(password) == 0 {
		return fmt.Errorf("absolute -directory, absolute -library and SDK_EXAMPLE_PASSWORD are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	library, e := native.Open(ctx, native.Config{Path: *libraryPath, ExpectedSHA256: *libraryDigest})
	if e != nil {
		return e
	}
	defer library.Close()
	profile, e := network.New(network.Regtest, network.Options{MercaWeave: &network.Activation{Scheduled: true, Height: 0}})
	if e != nil {
		return e
	}
	owned, e := wallet.CreateEncrypted(ctx, filepath.Join(*directory, "mercaweave.sqlite"), profile, password, library, wallet.Private, wallet.EncryptedOptions{})
	if e != nil {
		return e
	}
	defer owned.Close()
	if e = owned.Unlock(ctx, password); e != nil {
		return e
	}
	database, e := owned.Database()
	if e != nil {
		return e
	}
	groups, e := wallet.NewGroupManager(database, wallet.GroupManagerOptions{Wallet: owned})
	if e != nil {
		return e
	}
	group, e := groups.Create(ctx, "example-receiving-group", wallet.GroupCreateOptions{Authorize: true})
	if e != nil {
		return e
	}
	addresses, e := wallet.NewGroupAddressManager(groups)
	if e != nil {
		return e
	}
	first, e := addresses.Allocate(ctx, "example-customer-1", group, true)
	if e != nil {
		return e
	}
	second, e := addresses.Allocate(ctx, "example-customer-2", group, true)
	if e != nil {
		return e
	}
	if e = owned.Lock(); e != nil {
		return e
	}
	fmt.Println("Regtest MercaWeave receiving addresses:", first.Address(), second.Address())
	fmt.Println("These addresses share group custody. Keep the issuance ledger and authenticated backups.")
	fmt.Println("Wallet locked. Eligible grouped inputs can share authorization; savings depend on transaction structure.")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
