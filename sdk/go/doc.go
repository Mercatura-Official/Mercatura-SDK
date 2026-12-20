// SPDX-License-Identifier: MIT
// Package mercatura defines shared SDK identity and explicit resource contracts.
//
// Importing the SDK performs no network access, native loading, wallet opening or
// financial action. There is no global wallet or selected network. Subpackages
// expose capabilities independently; availability never grants financial authority
// or establishes production qualification. Resource owners require explicit Close.
//
// Development qualification is limited to the compiler and platform documented in
// the repository SDK10 records. Stable release compatibility begins at 1.0.0.
package mercatura

// Version is the development SDK version, independent of Core or the native ABI.
const Version = "1.0.0-dev"

// CoreVersion identifies the pinned development compatibility target.
const CoreVersion = "1.0.4"

// CoreReference identifies the immutable Core source used for qualification.
const CoreReference = "a2e485bfa85c621a9dbace3e6a587544ac3fafdd"
