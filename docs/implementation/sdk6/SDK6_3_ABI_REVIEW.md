# SDK6.3 reviewed additive native seed operation

Add uint32_t mca_master_seed_keypair(const mca_master_seed_t* seed,uint32_t flags,
mca_secret_key_t** secret,mca_public_key_t** public_key) noexcept to the public C ABI.
A master-seed handle is the existing protected32-byte container; using it as an
imported child seed performs raw ML-DSA key generation, not wallet-child derivation.
Wallet record kind and authenticated provenance remain the orchestrator's policy.

This reuses the qualified SDK5 keypair routine with the seed's owned native bytes,
without managed-language secret export. Flags and pointer/null/slot/exception/ownership
rules remain unchanged. Required-lock policy is inherited. Output handles are published
together only on success. The caller synchronizes C handle destruction; Python holds
the seed's existing per-handle lock during the call. No new algorithm, domain or Core
semantics are introduced. Private wallets must not release expanded key handles outside
controlled signing/export lifetimes merely because this primitive exists.

Capability bit32 advertises this optional function. ABI1.0 and all existing34 function
signatures/values stay compatible; clients must treat capability bits as a set rather
than assuming no future bits. Python binds the optional symbol only when advertised;
older qualified libraries remain usable for prior operations and fail5004 for this
new operation. Existing public-key/secret destruction and export contracts apply.
The current exact dynamic inventory grows to35 functions; historical SDK5 inventory
remains immutable. This is an implementation review under the approved SDK6 work order,
not independent audit or stable-release approval.
