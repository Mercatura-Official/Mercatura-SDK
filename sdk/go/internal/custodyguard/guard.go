// SPDX-License-Identifier: MIT
// Package custodyguard carries local wallet authority to native dispatch. It
// holds no secret, wallet or network state and never grants financial permission.
package custodyguard

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type key struct{}
type Guard struct {
	mu       sync.RWMutex
	revoked  atomic.Bool
	deadline time.Time
}
type Scope struct{ guards []*Guard }

func New(deadline time.Time) *Guard { return &Guard{deadline: deadline} }
func WithContext(ctx context.Context, g *Guard) context.Context {
	if g == nil {
		return ctx
	}
	guards := []*Guard{}
	if before := FromContext(ctx); before != nil {
		for _, old := range before.guards {
			if old == g {
				return ctx
			}
			guards = append(guards, old)
		}
	}
	guards = append(guards, g)
	return context.WithValue(ctx, key{}, &Scope{guards})
}
func FromContext(ctx context.Context) *Scope {
	if ctx == nil {
		return nil
	}
	g, _ := ctx.Value(key{}).(*Scope)
	return g
}
func (s *Scope) Revoked() bool {
	if s == nil {
		return false
	}
	for _, g := range s.guards {
		if g.Revoked() {
			return true
		}
	}
	return false
}
func (s *Scope) Enter() (func(), bool) {
	if s == nil {
		return func() {}, true
	}
	releases := make([]func(), 0, len(s.guards))
	release := func() {
		for i := len(releases) - 1; i >= 0; i-- {
			releases[i]()
		}
	}
	for _, g := range s.guards {
		done, ok := g.Enter()
		if !ok {
			release()
			return nil, false
		}
		releases = append(releases, done)
	}
	if s.Revoked() {
		release()
		return nil, false
	}
	return release, true
}
func (g *Guard) Revoked() bool {
	return g != nil && (g.revoked.Load() || !g.deadline.IsZero() && !time.Now().Before(g.deadline))
}
func (g *Guard) Enter() (func(), bool) {
	if g == nil {
		return func() {}, true
	}
	if g.Revoked() {
		return nil, false
	}
	g.mu.RLock()
	if g.Revoked() {
		g.mu.RUnlock()
		return nil, false
	}
	return g.mu.RUnlock, true
}

// Revoke closes future dispatch immediately. Already accepted native work keeps
// its lease and completes; Drain is a separate explicit resource-lifetime step.
func (g *Guard) Revoke() {
	if g != nil {
		g.revoked.Store(true)
	}
}
func (g *Guard) Drain() {
	if g != nil {
		g.mu.Lock()
		g.mu.Unlock()
	}
}
