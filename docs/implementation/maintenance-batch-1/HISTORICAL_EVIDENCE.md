# SDK10-EVIDENCE-001

The historical SDK10 checkpoint is `61b72aedec16386d680207325967587403a147b8`.
The [SDK11.1 qualification receipt](../sdk11/SDK11_1_QUALIFICATION.json)
recorded 617 matching inputs and excluded three mismatches. Maintenance Batch
1 independently recomputed the three observed hashes from the retained local
files. The same three paths remain excluded from verified historical evidence.

Paths below are relative to the SDK checkout.

| Path | SDK10 manifest SHA-256 | Retained SHA-256 |
| --- | --- | --- |
| `.qualification/sdk10/baseline/INPUT_AUDIT.json` | `5924754cd670006f49f313f90d37ea26c1a59c47ec63c608d376ceaf39586661` | `1a3293608c49cbb8dde97edba6084665fbfa9d993549d0376545b18e9f34ce30` |
| `.qualification/sdk10/native/CONSOLIDATION-attempt1.txt` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | `eecc8563022c89228a977065f29ceca434e9e5af1441b78d049fd638cf59a6be` |
| `.qualification/sdk10/storage/CONSOLIDATION-attempt1.txt` | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` | `c364ba5b69b72b4be2085d4eefd4a47e57a39403e1f9864cf825adcea9a3d75c` |

The retained baseline is a different revision of the audit summary. The
expected hash for each first-attempt log identifies the empty file. The
retained files contain output, which is consistent with hashing before log
completion. The exact time and process responsible for each change, and the
original baseline-summary bytes, remain unverified. The retained logs keep
their provenance as current observations of historical artifacts.

The maintenance qualification manifest is generated separately from the
historical material and binds each new artifact to its candidate or baseline
revision. The historical files and qualification receipt were preserved.

The Go native interoperability vectors identify the original SDK10 library
by SHA-256 `d1a9045178cb86fc408885e88a63addbbe0740e336d826f18cca7c5564f413e2`.
The current native tests use the later qualified artifact
`b861ac0fd6187204a7948e8b156807ea9b806aa9877e926f1dd627310250eb15`.
Use `SDK10_NATIVE_INTEROP_LIBRARY` to supply the historical artifact for
the exact-vector test while keeping the current artifact in
`SDK10_NATIVE_TEST_LIBRARY`. The test checks the original hash before
loading. The vectors and both artifact identities are preserved.
