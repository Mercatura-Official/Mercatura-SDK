# Approved native dependencies

mldsa-nativev2.0.0,834a90d5e846ffa1e1611bd24e160bb2e9b86d35, is vendored
from the owner-approved upstream commit. All110 imported code/support files match
pinned Core and carry Apache-2.0 OR ISC OR MIT; MIT is selected. Full upstream
LICENSE and original per-file notices remain. Documentation under different terms
and upstream tests/proofs/CI/examples are not imported. Parameter65/core-only with
upstream portable C and constant-time/zeroization defaults; no randombytes provider
or runtime downloads.

Core crypto/support files are copied froma2e485b under original MIT/Bitcoin Core
notices and COPYING. SHA3 files omit unused256/512 interfaces/implementations only;
KeccakF/SHA3_384 are unchanged. SHA256 builds with DISABLE_OPTIMIZED_SHA256.
No Core source or binary is modified. See maintained SDK5 dependency provenance
for exact source hashes and patch dispositions; adoption is not production audit
or platform/cryptographic qualification.
