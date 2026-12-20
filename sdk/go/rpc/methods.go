// SPDX-License-Identifier: MIT
package rpc

import "sort"

// Method describes audited availability/classification, never financial authority.
// Unknown, financial and broadcast methods cannot use ordinary raw Call or Batch.
type Method struct {
	Name, Category, WalletScope, ExecutionClass, Source string
	SourceLine                                          int
	TypedResult                                         bool
}

func (m Method) Domain() string {
	if m.Category == "wallet" {
		return "wallet"
	}
	if m.Category == "mining" {
		return "mining"
	}
	if m.Category == "control" || m.Name == "ping" || m.Name == "setnetworkactive" {
		return "administrative"
	}
	return "node"
}
func (m Method) Operational() bool {
	return m.ExecutionClass == "read_only" || m.ExecutionClass == "mutation"
}
func MethodInfo(name string) (Method, bool) { v, ok := catalogue[name]; return v, ok }
func Catalogue() []Method {
	out := make([]Method, 0, len(catalogue))
	for _, v := range catalogue {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
