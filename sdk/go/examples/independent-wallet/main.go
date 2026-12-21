// SPDX-License-Identifier: MIT
// This regtest-only example creates new encrypted custody and one receiving
// address. It performs no RPC, transaction signing or spending.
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
	directory := flag.String("directory", "", "new wallet file's existing owned 0700 directory")
	libraryPath := flag.String("library", "", "absolute qualified libmercatura path")
	libraryDigest := flag.String("library-sha256", "", "expected digest from a verified artifact manifest, or empty for the reference build")
	flag.Parse()
	password := []byte(os.Getenv("SDK_EXAMPLE_PASSWORD"))
	if !filepath.IsAbs(*directory) || !filepath.IsAbs(*libraryPath) || len(password) == 0 {
		return fmt.Errorf("absolute -directory, absolute -library and SDK_EXAMPLE_PASSWORD are required")
	}
	defer clear(password)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	library, e := native.Open(ctx, native.Config{Path: *libraryPath, ExpectedSHA256: *libraryDigest})
	if e != nil {
		return e
	}
	defer library.Close()
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		return e
	}
	owned, e := wallet.CreateEncrypted(ctx, filepath.Join(*directory, "example.sqlite"), profile, password, library, wallet.Private, wallet.EncryptedOptions{})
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
	addresses, e := wallet.NewAddressManager(database, owned)
	if e != nil {
		return e
	}
	receive, e := addresses.Allocate(ctx, "example-first-receive", wallet.DeriveOptions{})
	if e != nil {
		return e
	}
	if e = owned.Lock(); e != nil {
		return e
	}
	fmt.Println("Regtest receiving address:", receive.Address)
	fmt.Println("Encrypted wallet is locked. Chain discovery and financial readiness are separate steps.")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
