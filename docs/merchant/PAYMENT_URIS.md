# Merchant payment URIs and QR adapters

Use the explicit network and existing native address types. A payment request describes where and how much to pay; it does not establish ownership, activation, custody or recovery readiness. Invoice issuance is qualified separately. Amount constructors take integer base units (100units/MCA); never use floats.

```python
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.merchant import PaymentURI, parse_payment_uri
from mercatura.network import network_parameters

network = network_parameters('regtest')
# Descriptive synthetic address only; obtain real addresses from qualified wallet issuance.
address = Address(network, 2, bytes(32))
request = PaymentURI(address, Amount(1250), label='Order 1001', message='Checkout')
uri = request.text                       # amount=12.50, canonical percent encoding
restored = parse_payment_uri(uri, network)
assert restored == request
payload = request.qr_payload()           # exact UTF-8 bytes, max255, never truncated
```

PaymentURI(destination:Address, amount:Amount|None=None, label:str='', message:str='', required:tuple[str,...]=()) is immutable. Amount absence is preserved. Generic Core-compatible requests may specify zero; issued invoices separately require positive immutable amounts. `required=('amount',)` generates req-amount. The parser accepts recognized required aliases and rejects duplicates even when one uses req- or percent-encoded names. Unknown required parameters fail; unknown optional parameters are ignored after bounded structural/UTF-8 validation. Literal `+` remains plus. Negative, exponent, whitespace, leading-zero, fractional-unit and malformed amounts fail; output always has two fractional digits.

Only mercatura: is generated. Double slash, fragments, invalid native addresses, wrong explicit network prefix, malformed UTF-8/percent escapes, control characters and ambiguous query structure fail. Address interpretation uses the explicit qualified network; testnet/signet can share HRP, so an address alone is not proof of source genesis. The existing verification/readiness boundaries remain required. SDK duplicate/amount/address validation is deliberately stricter than Core's URI-only Qt parser. Core internally uppercases Bech32 during formatting; both cases represent the same destination and SDK normalizes lowercase. Decoded labels/messages are untrusted application text: escape appropriately for HTML, terminals and storage. Core Qt PrettyDecoded retains some reserved escapes in internal labels; SDK returns strict UTF-8 decoded semantic text, and canonical generation percent-encodes it.

URI parsing has operational limits:8192UTF-8bytes,32query fields,2048UTF-8bytes per decoded label/message/unknown field. These are SDK budgets, not consensus or general URI limits. The initial QR payload profile is stricter:255UTF-8bytes, error correctionL, byte mode8. Core Qt's255character display constraint is distinct. A longer URI can be valid while its QR payload is rejected; never truncate requests to fit.

Implement the trusted QRRenderer protocol in your application:

```python
class ApplicationRenderer:
    def __init__(self, approved_encoder):
        self.encoder = approved_encoder
    def render(self, payload: bytes, *, error_correction: str, mode: str) -> object:
        return self.encoder(payload, error_correction=error_correction, mode=mode)

# image = payload.render(ApplicationRenderer(your_qualified_encoder))
```

The SDK qualifies the exact renderer call contract and payload bytes. It adds no QR/image dependency and makes no scanner, image-rendering or cross-platform certification claim. Qualify your chosen renderer, display and scanner separately.

MercaWeave requests use an explicitly issued version3 address through SDK7 group controllers. Standard PQ version2 is the default alternative. MercaWeave shared-authorization fee/storage savings and reduced network congestion depend on eligible grouped receipt inputs and actual transaction structure, not on URI encoding. Configure group/address and consolidation policies explicitly; maintain group ownership, issuance freshness, full backup and recovery responsibilities. Monitoring/QR display needs no private spending key. URI parsing cannot establish shared authorization or authorize consolidation/refunds. See [SDK7 groups](../mercaweave/GROUPS_ADDRESSES.md) and the [SDK8 architecture](../implementation/sdk8/SDK8_ARCHITECTURE.md).
