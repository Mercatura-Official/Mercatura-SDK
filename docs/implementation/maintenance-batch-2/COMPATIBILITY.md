# SDK 1.0.1 compatibility with Core Maintenance Batch 2

The initial nine Core corrections preserve the Python, TypeScript, Go, and native SDK contracts. The initial source boundary is Core `b445895d59850f346e247ecdc904361c332b4e42`, a descendant of the approved Core 1.0.5 maintenance baseline. The SDK implementation used for qualification is `7ce6054b846e4a542de5496feac797845a8d7fcf`. SDK metadata remains 1.0.1. Each binding continues to apply the existing exact Core version admission policy for 1.0.4 and 1.0.5.

| Core changes | SDK impact |
| --- | --- |
| BP-012 descriptor key durability | Successful import and signing use the existing wallet and PSBT formats and RPC results. The existing error path now leaves the key unpublished and retryable after a failed database operation. This protects the same persistence boundary for both plaintext and encrypted descriptors. |
| BP-014 standalone dump | Core’s standalone tool reports output failures and removes the incomplete file it created. Existing dump checksum, record encoding and restore flow apply. SDK wallet exports, custody backups and recovery interfaces use their established formats. |
| BP-016 pruned startup | The startup path preserves the block index and coins formats. Wallet recovery and deposit monitors still reconcile through the existing block, transaction and wallet RPC contracts. |
| BP-022 and BP-026 build and connection startup | The changes affect target symbol selection and operator configuration. Connection counts remain integers in the existing network RPC models. |
| BP-027 IPv6 documentation range | `addpeeraddress` can return the existing `failed-adding-to-new` result for addresses in `3fff::/20`, which are excluded from `getnodeaddresses`. Network names, result fields and parsing contracts stay the same. |
| BP-028 Tor proxy help | The documented `onion` selector matches the existing parser. RPC client endpoints and SDK HTTPS behavior follow the existing configuration contracts. |
| BP-032 private session isolation | Existing submission, inspection, abort, and exact error contracts still apply. Address-wide peer discouragement leaves active private sessions at the same address alone. Operators can disconnect those sessions through the existing Core interfaces. |
| BP-038 mapping fallback | The correction affects automatic gateway port mapping. SDK transaction, deposit, recovery and PSBT interfaces rely on the same Core RPC schemas. |

The retained Python, TypeScript and Go compatibility probes passed 12 expected outcomes against the archived Core 1.0.4 Linux release and the local Core 1.0.5 build. SDK 1.0.1 admitted both. SDK 1.0.0 continued to admit Core 1.0.4 and exercised its existing version rejection of Core 1.0.5.

The Core encrypted-wallet qualification dumped and restored a wallet holding both native PQ and MercaWeave outputs and completed signing a mixed-input PSBT. The unchanged SDK transport and custody fixtures remain associated with their original source and artifact hashes. Batch 1 history traversal limitations and external SQLite WAL findings still apply. Conditional private-broadcast RPC changes require their own SDK contract review and joint qualification.
