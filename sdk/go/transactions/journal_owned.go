// SPDX-License-Identifier: MIT
package transactions

import (
	"context"
	"sync"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/journalaccess"
)

// OwnedJournal is a sealed SDK implementation bridge. External applications
// cannot create the required internal permit. Its zero value is closed. Close
// drains scope calls and releases the journal lease; aliases share ownership.
type OwnedJournal struct{ state *ownedJournalState }
type ownedJournalState struct {
	journal *Journal
	release func()
	mu      sync.Mutex
	closed  bool
	calls   sync.WaitGroup
	done    chan struct{}
}

func (j *Journal) LeaseOwned(permit journalaccess.Permit) (*OwnedJournal, error) {
	if !permit.Valid() {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	release, e := j.retain()
	if e != nil {
		return nil, e
	}
	return &OwnedJournal{&ownedJournalState{journal: j, release: release, done: make(chan struct{})}}, nil
}
func (o *OwnedJournal) enter() (func(), error) {
	if o == nil || o.state == nil {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	s := o.state
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	s.calls.Add(1)
	return s.calls.Done, nil
}
func (o *OwnedJournal) Close() error {
	if o == nil || o.state == nil {
		return nil
	}
	s := o.state
	s.mu.Lock()
	if s.closed {
		done := s.done
		s.mu.Unlock()
		<-done
		return nil
	}
	s.closed = true
	s.mu.Unlock()
	s.calls.Wait()
	s.release()
	close(s.done)
	return nil
}
func (o *OwnedJournal) Prepare(ctx context.Context, id, kind string, evidence map[string]any) error {
	release, e := o.enter()
	if e != nil {
		return e
	}
	defer release()
	return o.state.journal.prepareHeld(ctx, id, kind, evidence)
}
func (o *OwnedJournal) Record(ctx context.Context, id, state string) error {
	release, e := o.enter()
	if e != nil {
		return e
	}
	defer release()
	return o.state.journal.recordHeld(ctx, id, state)
}
func (o *OwnedJournal) Evidence(ctx context.Context, id string) (*JournalRecord, error) {
	release, e := o.enter()
	if e != nil {
		return nil, e
	}
	defer release()
	return o.state.journal.evidenceHeld(ctx, id)
}
func (o *OwnedJournal) ReconcileBroadcast(ctx context.Context, id string) error {
	release, e := o.enter()
	if e != nil {
		return e
	}
	defer release()
	return o.state.journal.reconcileBroadcastHeld(ctx, id)
}

// ReconcileAddress records reconciliation by a sealed SDK controller only after
// it independently verifies original permanent issuance identity and current
// Core ownership. This cannot dispatch another issuance or grant financial RPC
// authority. The underlying journal checks the exact original scope and method.
func (o *OwnedJournal) ReconcileAddress(ctx context.Context, id string, scope map[string]any, method string) error {
	release, e := o.enter()
	if e != nil {
		return e
	}
	defer release()
	return o.state.journal.reconcileAddressHeld(ctx, id, scope, method)
}
func (o *OwnedJournal) String() string { return "OwnedJournal([SDK INTERNAL SEALED SCOPE])" }
