// SPDX-License-Identifier: MIT
// Safe local notification example. The published key is test material only.
package main

import (
	"context"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/merchant"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"os"
	"path/filepath"
	"strings"
)

func run() error {
	ctx := context.Background()
	p, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		return e
	}
	secret, e := merchant.NewWebhookSecret([]byte(strings.Repeat("public example notification key!", 2)))
	if e != nil {
		return e
	}
	body := []byte(fmt.Sprintf(`{"schema_version":1,"event_id":"example-event","source_id":"owned-sender","stream_id":"public-merchant","genesis_hash":"%s","payload":{"merchant_id":"public-merchant","amount_base_units":"9007199254740993","note":"MercaWeave groups require shared recovery"}}`, p.GenesisHash()))
	headers, e := merchant.WebhookHeaders(secret, 1700000000, "example-event", body)
	if e != nil {
		return e
	}
	observation, e := merchant.VerifyWebhook(secret, headers, body, 1700000300)
	if e != nil || string(observation.ExactBody()) != string(body) {
		return fmt.Errorf("authentication failed: %w", e)
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "storage" {
			return fmt.Errorf("usage: notifications [storage OWNED_PARENT_DIRECTORY]")
		}
		dir, e := os.MkdirTemp(os.Args[2], "owned-notification-")
		if e != nil {
			return e
		}
		owner, e := exchange.OpenStore(ctx, filepath.Join(dir, "notification.sqlite"), exchange.StoragePolicy{})
		if e != nil {
			return e
		}
		defer owner.Close()
		identity, e := exchange.NewIdentity("owned-receiver", p)
		if e != nil {
			return e
		}
		store, e := merchant.NewStore(ctx, owner, identity)
		if e != nil {
			return e
		}
		if e = store.Register(ctx, "public-merchant", nil, true); e != nil {
			return e
		}
		secrets, e := merchant.NewNotificationSecrets(map[string]*merchant.WebhookSecret{"dedicated": secret})
		if e != nil {
			return e
		}
		inbox, e := merchant.NewWebhookInbox(ctx, store, "public-merchant", "owned-sender", "dedicated", secrets, true)
		if e != nil {
			return e
		}
		now := int64(1700000000)
		first, e := inbox.Accept(ctx, headers, body, &now)
		if e != nil {
			return e
		}
		second, e := inbox.Accept(ctx, headers, body, &now)
		if e != nil || !second.Duplicate() || first.Sequence() != second.Sequence() {
			return fmt.Errorf("permanent deduplication failed: %w", e)
		}
		if e = inbox.Acknowledge(ctx, first.Sequence()); e != nil {
			return e
		}
		third, e := inbox.Accept(ctx, headers, body, &now)
		if e != nil || !third.Duplicate() || !third.Acknowledged() {
			return fmt.Errorf("acknowledgement lost permanent identity: %w", e)
		}
	}
	fmt.Println("PASS exact authenticated notification; financial_authorization=false; no network dispatch")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
