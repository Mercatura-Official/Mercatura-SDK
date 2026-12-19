# @mercatura/sdk

Development version1.0.0-dev. SDK9 is being implemented against accepted Python
SDK3–SDK8 and pinned Mercatura Core1.0.4. This package currently exports exact monetary/fee primitives, explicit network
profiles and activation/identity rules, Standard PQ/MercaWeave address and script
encoding, all 124 stable error identifiers, safe error categories and execution
outcome metadata, version/pin constants and typed representation contracts. It does not
yet claim RPC, wallet, exchange or merchant parity. Availability is defined by actual public
exports and recorded acceptance evidence, never by planned interfaces.

Qualified build/runtime baselines are Node22.24.0 and24.24.0 on Linuxx86-64,
TypeScript7.1.2 and pinned build-only Node declarations. Run the controlled local
build with the qualified Node runtime and `npm run build`. ESM and CommonJS are
consumed independently through the package exports. Declaration information is
shipped with each format. No third-party runtime package is required at this
foundation stage. Native crypto and SQLite provider qualification remain open;
no application should infer their availability from importing this package.

Imports perform no network, financial, wallet or native loading operation.
Public representation types are not financial authorization, custody evidence or
readiness proof. Do not publish this private development package. Production,
additional-platform, native and financial integration qualification remain open.

MercaWeave functionality will be exposed only after its implementation gates pass.
Its applicable use is eligible shared authorization under approved custody;
transaction-size, fee, storage and congestion benefits depend on actual inputs.
Preserve group distribution, retirement, backup and recovery evidence, configure
policies explicitly, and retain Standard PQ as the separate-authorization
alternative. An invoice, preview or notification never authorizes spending.
