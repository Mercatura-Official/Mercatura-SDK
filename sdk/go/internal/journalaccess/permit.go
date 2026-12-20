// SPDX-License-Identifier: MIT
// Package journalaccess seals evidence transitions to qualified SDK controllers.
// A permit carries no wallet state and performs no financial operation.
package journalaccess

type Permit struct{ marker *byte }

func Controller() Permit     { return Permit{new(byte)} }
func (p Permit) Valid() bool { return p.marker != nil }
