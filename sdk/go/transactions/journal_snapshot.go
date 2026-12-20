// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/sqlite"
)

// SnapshotOptions bounds a consistent private offline journal copy. Zero selects
// a 1 GiB limit, 128 pages per copy step and 64 MiB free-space reserve.
type SnapshotOptions = sqlite.SnapshotOptions

// Snapshot creates a new private offline evidence file. It drains already
// accepted journal work and copies through the qualified SQLite engine; the
// caller must protect this financial metadata. This does not authorize spending.
func (j *Journal) Snapshot(ctx context.Context, destination string, options SnapshotOptions) error {
	release, e := j.retain()
	if e != nil {
		return e
	}
	defer release()
	return j.db.Snapshot(ctx, destination, options)
}
