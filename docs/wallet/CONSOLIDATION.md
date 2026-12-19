# Independent group consolidation and management transfers

Development1.0.0-dev; pinned Core1.0.4; Linux x86-64 qualification. Consolidation is an explicitly approved payment into an owned destination, with fewer outputs and exact fee accounting. It grants no authority to move funds automatically. Core-backed exchange wallets retain the existing [SDK4 consolidation service](../exchange/CONSOLIDATION.md); the independent helper reuses wallet selection, funding, signing, PSBT and journal components.

`GroupConsolidationPlanner(groups: GroupManager, provider, *, policy: GroupConsolidationPolicy | None = None, selection_policy: GroupSelectionPolicy | None = None, resources: TransactionResources | None = None)` provides `preview(destination: Address, *, rate: FeeRate, limits: FeeLimits, explicit_inputs: tuple[OutPoint,...] | None = None) -> GroupConsolidationPreview`.

The default `GroupConsolidationPolicy` requires at least2 inputs, at least1 base unit of eligible input value, at least1 unit of payout and an already owned/issued destination. Dust, bytes, weight, verification cost and fee rules remain separate mandatory checks. Use the existing configurable selection candidate/input/page/confirmation budgets. A bounded candidate subset does not establish a complete lifetime UTXO inventory; `funding.selection.candidate_limit_reached` reports that limit. Reconcile incomplete wallet history before planning.

Default selection uses the existing economical `consolidation` strategy; explicit manual input tuples preserve every input and its order or fail. The helper rejects unrelated selection strategies instead of silently overriding them. To consolidate selected groups or UTXOs, obtain their qualified public observations and pass the exact input tuple with `GroupSelectionPolicy(strategy='manual')`. Immature, reserved, unknown and unavailable inputs remain excluded. Normal coinbase selection requires101 confirmations, separately from100-confirmation next-candidate consensus eligibility.

The preview has `financial_authorization=False` and `reservation_created=False`. Its `funding` has one output, no change and an exact payout equal to selected input total minus the verified full-byte fee. Its `comparison` quotes eligible grouped authorization against a same-container Standard PQ counterfactual. Quotes are not mempool approval, measured signature validity or universal savings.

Use the same selection policy and resources for the existing signer:

```python
from mercatura.wallet.group_signing import GroupWalletSigner
from mercatura.wallet.submission import WalletSubmitter

def explicitly_execute(groups, provider, planner, preview, journal, operation):
    signer = GroupWalletSigner(groups, provider,
                              selection_policy=planner.selection_policy,
                              resources=planner.resources)
    ticket = signer.approve(operation, preview.funding, authorize=True)
    signer.sign(operation, claim=ticket.claim, authorize=True)
    submitter = WalletSubmitter(groups.database, provider, journal)
    return submitter.broadcast(operation, claim=ticket.claim, authorize=True)
```

This function is a deliberately authorized financial operation, not an automatic scheduler. The caller must verify the preview and approval requirements before calling it. Persist the operation identifier and shared journal; an ambiguous result must reconcile that original, never rerun this function blindly. Signed bytes and reservations survive restart. Watch-only services can preview using qualified public group records and complete accounting; signing must use the existing offline PSBT handoff or a private/offline signer with explicit approval.

A transfer to another owned group uses an already issued address from that group; retirement does not delete historical custody. External treasury destinations require explicit `allow_external_destinations=True` policy and normal exact recipient authorization. This switch grants no signing/broadcast authority and is disabled by default. Preserve custody separation and verify destination/network independently. No automatic sweep, cold transfer or replenishment is introduced.

## MercaWeave for consolidation operators

Standard PQ pays an individual authorization cost for each input. MercaWeave can share authorization only among inputs with verified common group material and valid address commitments. Consolidating eligible groups can reduce signatures, total transaction bytes, full-byte fees and block-space/congestion pressure. Different groups still require separate authorizations; a single grouped input may cost more than a Standard input. Paying a MercaWeave destination affects future eligibility, not the current input's authorization.

Choose target groups according to custody risk, privacy and future spending workload. Concentrating funds under compromised group material increases their shared exposure. Protect master/imported custody, nonce/membership records, permanent issuance identities and the current external recovery ledger. Preserve signed evidence and the journal before distribution or submission. See [group recovery](BACKUP_RECOVERY.md), [submission safety](SUBMISSION_RECOVERY.md) and [comprehensive MercaWeave guidance](../native/MERCAWEAVE.md).

Exchange customer deposit identities belong to the existing exchange accounting layer and are never rewritten by this wallet helper. The SDK4 Core-backed consolidation service preserves its registered internal-transfer accounting. An integrator connecting independent custody to an external ledger must classify the durable operation as its own internal transfer, preserve every original customer deposit identity and avoid treating self outputs as new external customer credits. No external exactly-once accounting or complete trading ledger is provided.

Four inherited maintenance findings, restricted builds and Core internal-history resource limitations remain applicable. Functional regtest evidence does not establish unrestricted production readiness, an independent audit or certified airgap security.
