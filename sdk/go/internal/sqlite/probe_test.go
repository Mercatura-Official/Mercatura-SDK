// SPDX-License-Identifier: MIT
package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLitePrivateDirectoryPolicy(t *testing.T) {
	if !Available() {
		t.Skip("native SQLite qualification is separate")
	}
	dir := t.TempDir()
	if e := os.Chmod(dir, 0755); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(context.Background(), filepath.Join(dir, "untrusted-parent.sqlite"), Options{}); e == nil {
		t.Fatal("public direct parent accepted")
	}
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := Open(context.Background(), filepath.Join(dir, "owned.sqlite"), Options{})
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if Version() != "3.37.2" || SourceID() == "" {
		t.Fatal("unqualified engine")
	}
}
