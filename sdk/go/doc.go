// SPDX-License-Identifier: MIT
// Package mercatura defines shared SDK identity and explicit resource contracts.
//
// Importing the SDK performs no network access, native loading, wallet opening or
// financial action. There is no global wallet or selected network. Subpackages
// expose capabilities independently; availability never grants financial authority
// or establishes production qualification. Resource owners require explicit Close.
//
// Qualification is limited to the compiler and platform profiles documented
// in the repository compatibility matrix.
package mercatura

// Version is the SDK version, independent of Core or the native ABI.
const Version = "1.0.0"

// CoreVersion identifies the pinned compatibility target.
const CoreVersion = "1.0.4"

// CoreReference identifies the immutable Core source used for qualification.
const CoreReference = "a2e485bfa85c621a9dbace3e6a587544ac3fafdd"
