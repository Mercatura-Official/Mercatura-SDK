# SDK 1.0.1 maintenance candidate

- The restricted offline Python wheel builder stages only approved package inputs and verifies the wheel's exact payload and metadata.
- Python emits portable MercaWeave records in canonical coordinate order, including groups that completed out of order.
- Python and TypeScript can verify retirement evidence using its explicitly named source grammar. Historical default digests remain valid. Go already accepts both grammars.

## Associated Core 1.0.5 development changes

- Normal Core wallet selection follows next-block coinbase maturity at 100 confirmations. The SDK's independent custody and settlement guard remains 101 confirmations.
- Ordered output arrays can represent repeated destinations in supported raw transaction, PSBT and `send` calls. Positional fee subtraction disambiguates repeated destinations.
- `listtransactions` builds JSON only for the requested page. Offset traversal still scales with the preceding history. No additional wallet-history RPC is introduced.

Core 1.0.5 remains a development candidate. Refer to the maintenance qualification evidence for tested combinations and outstanding gates.
