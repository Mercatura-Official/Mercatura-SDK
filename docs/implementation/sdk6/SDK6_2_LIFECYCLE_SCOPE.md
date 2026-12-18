# SDK6.2 lifecycle acceptance boundary

WalletSession and WalletIdentity implement public UUID identity, explicit full
NetworkParameters binding, role separation and deterministic native root commitment
checking. Successful private/offline opening transfers the native master lifetime;
failed opens retain caller ownership. Closed sessions cannot be reused. Watch-only
and Core-backed descriptors never accept native private handles. Existing Core
creation/loading/selection and authorized mutations remain WalletClient's qualified
responsibility; the new session is not a replacement RPC wallet implementation.

WalletDatabase creates one immutable public identity in each new private SQLite
file, with version/application/schema checks and transactional initialization.
It never overwrites existing paths or stores plaintext private material. Locked
reopening requires the explicit expected identity and full network configuration.
Native material can be attached only with matching root proof. Identity persistence
is neither a seed backup nor synchronization evidence. Encrypted durable private
custody and complete financial tables are SDK6.5/6.6 gates; financial readiness,
derivation/transaction signing/broadcast capabilities remain disabled in this stage.
The one-identity constraint defines a wallet file, not a lifetime history ceiling.

The existing Core-backed wallet API and RPC transport retain their independently
qualified node/wallet readiness and authorization requirements. No Core connection,
wallet unlock or financial mutation is initiated by a new independent session.

Standard PQ uses independent post-quantum authorization. Eligible MercaWeave groups
can reduce repeated signature overhead, transaction size, fees, block-space use
and congestion pressure, particularly for batching/consolidation. Session role or
root metadata does not prove group eligibility, backup or recovery readiness. SDK6
retains explicit scheme boundaries while independent MercaWeave wallet/grouped
spending and recovery belong to SDK7. See the [comprehensive specification](../../../specifications/SDK_MERCAWEAVE_SPECIFICATION.md).
