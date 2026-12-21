// SPDX-License-Identifier: MIT

package reference

// SupportsCoreVersion admits the pinned release and the reviewed maintenance
// candidate. Their protocol and persisted network scope are identical.
func SupportsCoreVersion(version int64) bool {
	return version == 10004 || version == 10005
}
