# Merchant quickstart

Configure an existing verified network provider, SQLiteExchangeStore and
ExchangeIdentity. Construct MerchantStore over that same store; register the
merchant with explicit trusted administration. Bind an existing qualified wallet
using MerchantWalletBinding or the exact issuer's binding. Wallet identity, actual
source and permanent maximum capabilities must agree; monitoring cannot upgrade
a binding to spending. Preserve the wallet's established backup and custody policy.

1. Configure MerchantProcessor and ProcessorPolicy. Assign the existing wallet's
   required subset of roles, with `authorize=True` from trusted setup.
2. Grant an authenticated checkout actor READ, ISSUE and MUTATE_INVOICE using
   MerchantAccessAdmin. Give the monitoring actor READ and MONITOR separately.
3. Construct IndependentMerchantIssuer from the existing AddressManager, or a
   GroupAddressManager and qualified group. RPCMerchantIssuer reuses SDK4 allocation
   and its required backup path. Use MerchantAddressAllocator then InvoiceService.
4. Create using stable invoice/order identities, Amount(integer_base_units) and
   explicit `authorize=True`. Return the original invoice and payment_request URI.
   Retry with identical terms; conflicting identities fail rather than changing
   the obligation or assigning a replacement address.
5. Give the public worker its qualified NativeReceiptSource or CoreReceiptSource.
   Advance `client.monitor(source).step(maximum_rows=32)` within a bounded job.
   Read payment_totals and settlement; persist unfinished scheduling externally.
6. Deliver durable notification events through independent consumers. Your
   application decides fulfillment from current authoritative accounting and its
   business policy. A webhook never authorizes a refund or payment.

See the injected [executable example](../../examples/python_merchant_checkout.py).
Its default offline execution does not set up a wallet or contact a node. Its
functions require existing qualified services rather than accepting arbitrary
request-provided custody handles. A read-only deployment uses InvoiceReader or
READ-granted MerchantClient without any issuer.

One MCA equals100 base units. Amount(1250) is12.50MCA. Never pass financial floats.
Merchant settlement defaults to6confirmations, configurable per original invoice;
the exchange default stays24. At150seconds per target block these estimate15 and
60minutes, not guarantees. Mempool observation, confirmation, settlement,
consensus maturity and future instant finality are separate. Ordinary confirmations
do not guarantee finality; candidate coinbase maturity100 differs from normal
wallet selection101.

For MercaWeave, select MERCAWEAVE explicitly with a qualified group issuer.
Eligible shared authorization may lower signature fees, storage and network
congestion. Preserve group custody, permanent address assignment, current
namespace/distribution and backup/recovery evidence. Never pool unrelated merchant
ownership. Standard PQ remains the default alternative. Configure group selection,
consolidation and confirmation policies before creating obligations.
