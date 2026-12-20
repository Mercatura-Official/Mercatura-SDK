// SPDX-License-Identifier: MIT
package financialdb

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network"
	"strings"
	"testing"
	"time"
)

func TestActualConstructorDeadlineUnderDatabaseLock(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	fixture, path := crashFixture(t, "exchange")
	blocker, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
	if e != nil {
		t.Fatal(e)
	}
	defer blocker.Close()
	if _, e = blocker.Exec(context.Background(), "BEGIN EXCLUSIVE"); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	attempt, e := Open(ctx, path, "exchange", "", sqlite.Options{}, time.Minute)
	if e == nil {
		attempt.Close()
		t.Fatal("locked native constructor ignored deadline")
	}
	if !errors.Is(e, sdk.REQUEST_DEADLINE_EXCEEDED) {
		t.Fatal("native lock deadline lost context", e)
	}
	if _, e = blocker.Exec(context.Background(), "ROLLBACK"); e != nil {
		t.Fatal(e)
	}
	p, e := blocker.Query(context.Background(), "PRAGMA user_version", 1)
	if e != nil || p.Rows[0][0] != int64(fixture.Version) {
		t.Fatal("cancelled lock changed historical state", e)
	}
	blocker.Close()
	restarted, e := Open(context.Background(), path, "exchange", "", sqlite.Options{}, time.Minute)
	if e != nil {
		t.Fatal("deadline prevented owned restart", e)
	}
	restarted.Close()
}
func TestNativeInterruptionDuringHistoricalAddressCopy(t *testing.T) {
	if !sqlite.Available() {
		t.Skip("SQLite requires cgo")
	}
	fixture, path := crashFixture(t, "wallet")
	db, e := sqlite.Open(context.Background(), path, sqlite.Options{Mode: sqlite.Existing})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	profile, e := network.New(network.Regtest, network.Options{})
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Transaction(context.Background(), func(tx *sqlite.Tx) error {
		for i := range 5000 {
			program := make([]byte, 32)
			binary.LittleEndian.PutUint32(program, uint32(i))
			program[31] = 0x99
			address, e := addresses.New(profile, 2, program)
			if e != nil {
				return e
			}
			if _, e = tx.Exec("INSERT INTO wallet_addresses(record_id,operation,key_sequence,address,script,origin) VALUES(?,?,NULL,?,?,'WATCH_ONLY')", fmt.Sprintf("70000000-0000-4000-8000-%012x", i), fmt.Sprintf("owned-copy-%d", i), address.String(), address.ScriptPubKey()); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := schemaCatalogue(t)
	fired := make(chan struct{})
	scheduled := false
	result, e := executeMigration(ctx, db, c, c.Stores["wallet"], "wallet", fixture.Version, func(_ executor, sql string) error {
		if strings.HasPrefix(sql, "CREATE TABLE wallet_addresses ") {
			scheduled = true
			go func() { time.Sleep(time.Millisecond); cancel(); close(fired) }()
		}
		return nil
	})
	if scheduled {
		<-fired
	}
	var engine *sqlite.EngineError
	if !scheduled || !errors.As(e, &engine) || engine.Code()&255 != 9 || !errors.Is(e, sdk.REQUEST_CANCELLED) || result.Committed {
		t.Fatal("actual native copy interruption/rollback not established", result, e)
	}
	// SQLite may automatically roll back an interrupted write. A failed explicit
	// ROLLBACK must not fabricate proof; establish actual recovery by inspecting
	// original schema, version and every retained row below instead.
	_, e = db.ReadTransaction(context.Background(), func(tx *sqlite.Tx) error {
		actual, e := existing(tx, "")
		if e != nil {
			return e
		}
		expected, e := texts(c, c.Stores["wallet"].History[fmt.Sprint(fixture.Version)])
		if e != nil {
			return e
		}
		if !matches(actual, expected) {
			return incompatible()
		}
		return nil
	})
	if e != nil {
		t.Fatal("interrupted copy did not recover original objects", e)
	}
	t.Log("SQLITE_INTERRUPT observed during write; committed=false; explicit rollback proof", result.RolledBack, "; original schema and data independently checked")
	p, e := db.Query(context.Background(), "SELECT count(*) FROM wallet_addresses", 1)
	if e != nil || len(p.Rows) != 1 || p.Rows[0][0] != int64(5001) {
		t.Fatal("interruption lost permanent owned addresses", e)
	}
	p, e = db.Query(context.Background(), "PRAGMA user_version", 1)
	if e != nil || p.Rows[0][0] != int64(fixture.Version) {
		t.Fatal("cancelled copy changed schema version", e)
	}
	db.Close()
	completed, e := Open(context.Background(), path, "wallet", "", sqlite.Options{}, time.Minute)
	if e != nil {
		t.Fatal("interrupted populated copy failed restart", e)
	}
	completed.Close()
}
