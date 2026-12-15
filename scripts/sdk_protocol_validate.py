#!/usr/bin/env python3

import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CORE = ROOT.parent / "mercatura"
SPEC = ROOT / "specifications"

REF = (SPEC / "CORE_REFERENCE_COMMIT").read_text().strip()
DATA = json.loads((SPEC / "PROTOCOL_CONSTANTS.json").read_text())

passed = 0
failed = []


def check(name, condition):
    global passed

    if condition:
        passed += 1
        print(f"PASS: {name}")
    else:
        failed.append(name)
        print(f"FAIL: {name}")


def source(path):
    return subprocess.check_output(
        ["git", "-C", str(CORE), "show", f"{REF}:{path}"],
        text=True,
    )


def numeric(text, name):
    pattern = (
        rf"\b{re.escape(name)}\s*"
        r"(?:=\s*|\{\s*)"
        r"([0-9][0-9']*)\s*[;}]"
    )

    match = re.search(pattern, text)

    if not match:
        raise ValueError(f"Constant not found: {name}")

    return int(match.group(1).replace("'", ""))


def compare(name, actual, expected):
    check(
        f"{name}: SDK={actual}, Core={expected}",
        actual == expected,
    )


head = subprocess.check_output(
    ["git", "-C", str(CORE), "rev-parse", "HEAD"],
    text=True,
).strip()

compare("Pinned Core HEAD", head, REF)
compare("JSON Core reference", DATA["core_reference"]["commit"], REF)

amount = source("src/consensus/amount.h")
consensus = source("src/consensus/consensus.h")
policy = source("src/policy/policy.h")
witness = source("src/consensus/witness_limits.h")
emission = source("src/consensus/mercatura_emission.h")
controller = source("src/consensus/mercatura_controller.h")
chainparams = source("src/kernel/chainparams.cpp")
chainbase = source("src/chainparamsbase.cpp")
bech32 = source("src/bech32.cpp")

print("\n=== Monetary constants ===")

currency = DATA["currency"]

compare(
    "Base units per MCA",
    currency["base_units_per_coin"],
    numeric(amount, "COIN"),
)

compare(
    "MAX_MONEY",
    int(currency["max_money_base_units"]),
    numeric(amount, "MAX_MONEY"),
)

check("Signed 64-bit amount", "typedef int64_t CAmount" in amount)

compare(
    "Decimal precision",
    10 ** currency["decimal_places"],
    currency["base_units_per_coin"],
)

print("\n=== Network identities ===")

classes = {
    "mainnet": "CMainParams",
    "testnet": "CTestNetParams",
    "signet": "SigNetParams",
    "regtest": "CRegTestParams",
}

for name, net in DATA["networks"].items():
    pattern = (
        rf"\bclass\s+{classes[name]}\b"
        r"([\s\S]*?)(?=\nclass\s+|\Z)"
    )

    match = re.search(pattern, chainparams)

    if not match:
        check(f"{name} source section located", False)
        continue

    section = match.group(1)

    check(f"{name} genesis", net["genesis_hash"] in section)

    check(
        f"{name} HRP",
        bool(re.search(
            rf'bech32_hrp\s*=\s*"{net["bech32_hrp"]}"',
            section,
        )),
    )

    compare(
        f"{name} P2P port",
        net["p2p_port"],
        numeric(section, "nDefaultPort"),
    )

    magic = re.findall(
        r"pchMessageStart\[(\d)\]\s*=\s*0x([0-9a-fA-F]{2})",
        section,
    )

    if len(magic) >= 4:
        actual_magic = "".join(
            value.lower()
            for _, value in sorted(magic[:4])
        )
        compare(
            f"{name} network magic",
            net["message_start_hex"],
            actual_magic,
        )
    else:
        check(f"{name} network magic extraction", False)

    for key, constant in (
        ("base58_pubkey", "PUBKEY_ADDRESS"),
        ("base58_script", "SCRIPT_ADDRESS"),
        ("base58_secret", "SECRET_KEY"),
    ):
        match = re.search(
            rf"base58Prefixes\[{constant}\]"
            r"\s*=\s*std::vector<unsigned char>"
            r"\(\s*1\s*,\s*(\d+)\s*\)",
            section,
        )

        if match:
            compare(f"{name} {key}", net[key], int(match.group(1)))
        else:
            check(f"{name} {key} extraction", False)

    for key, constant in (
        ("mercahash_v2_height", "nMercaHashV2Height"),
        ("mercaweave_height", "nMercaWeaveHeight"),
        ("witness_resource_height", "nWitnessResourceHeight"),
    ):
        if net[key] is not None:
            compare(
                f"{name} {key}",
                net[key],
                numeric(section, constant),
            )

    compare(
        f"{name} target spacing",
        DATA["consensus"]["target_block_seconds"],
        numeric(section, "nPowTargetSpacing"),
    )

    for key, constant in (
        ("lookback_blocks", "nDGWPastBlocks"),
        ("target_timespan_seconds", "nDGWTargetTimespan"),
        ("minimum_timespan_seconds", "nDGWMinTimespan"),
        ("maximum_timespan_seconds", "nDGWMaxTimespan"),
    ):
        compare(
            f"{name} DGW {key}",
            DATA["consensus"]["difficulty"][key],
            numeric(section, constant),
        )

print("\n=== Consensus constants ===")

c = DATA["consensus"]

for key, constant in (
    ("coinbase_maturity", "COINBASE_MATURITY"),
    ("witness_scale_factor", "WITNESS_SCALE_FACTOR"),
):
    compare(key, c[key], numeric(consensus, constant))

compare(
    "Maximum block sigop cost",
    c["verification"]["maximum_block_sigop_cost"],
    numeric(consensus, "MAX_BLOCK_SIGOPS_COST"),
)

compare(
    "Standard PQ sigop cost",
    c["verification"]["standard_pq_sigop_cost"],
    numeric(consensus, "MERCATURA_PQ_SIGOPS_COST"),
)

capacity = c["block_capacity"]

for key, constant in (
    ("doubling_interval_blocks",
     "MERCATURA_BLOCK_CAPACITY_DOUBLING_INTERVAL"),
    ("maximum_initial_schedule_doublings",
     "MERCATURA_BLOCK_CAPACITY_MAX_DOUBLINGS"),
    ("maximum_legacy_schedule_doublings",
     "MERCATURA_LEGACY_BLOCK_CAPACITY_MAX_DOUBLINGS"),
):
    compare(key, capacity[key], numeric(consensus, constant))

for key, constant in (
    ("initial_bytes", "MERCATURA_INITIAL_BLOCK_CAPACITY_BYTES"),
    ("legacy_initial_bytes",
     "MERCATURA_LEGACY_INITIAL_BLOCK_CAPACITY_BYTES"),
    ("maximum_bytes", "MERCATURA_MAX_BLOCK_CAPACITY_BYTES"),
):
    match = re.search(
        rf"{constant}\s*\{{\s*(\d+)ULL\s*<<\s*(\d+)\s*\}}",
        consensus,
    )

    if match:
        expected = int(match.group(1)) << int(match.group(2))
        compare(key, capacity[key], expected)
    else:
        check(f"{key} extraction", False)

print("\n=== Witness resource constants ===")

for key, constant in (
    ("maximum_stack_items", "MAX_WITNESS_STACK_ITEMS"),
    ("maximum_item_bytes", "MAX_WITNESS_ITEM_BYTES"),
    ("block_capacity_divisor", "WITNESS_ITEM_CAPACITY_DIVISOR"),
):
    compare(
        key,
        c["witness_resources"][key],
        numeric(witness, constant),
    )

print("\n=== Policy constants ===")

p = DATA["policy_defaults"]

for key, constant in (
    ("maximum_standard_transaction_weight", "MAX_STANDARD_TX_WEIGHT"),
    ("minimum_standard_nonwitness_bytes",
     "MIN_STANDARD_TX_NONWITNESS_SIZE"),
    ("minimum_standard_transaction_version", "TX_MIN_STANDARD_VERSION"),
    ("maximum_standard_transaction_version", "TX_MAX_STANDARD_VERSION"),
    ("bytes_per_sigop", "DEFAULT_BYTES_PER_SIGOP"),
    ("minimum_relay_fee_base_units_per_k", "DEFAULT_MIN_RELAY_TX_FEE"),
    ("incremental_relay_fee_base_units_per_k",
     "DEFAULT_INCREMENTAL_RELAY_FEE"),
    ("minimum_mining_fee_base_units_per_k", "DEFAULT_BLOCK_MIN_TX_FEE"),
    ("dust_relay_fee_base_units_per_k", "DUST_RELAY_TX_FEE"),
):
    compare(key, p[key], numeric(policy, constant))

print("\n=== Emission constants ===")

e = DATA["emission"]

for key, constant in (
    ("bootstrap_first_height", "MERCATURA_BOOTSTRAP_FIRST_HEIGHT"),
    ("bootstrap_half_blocks", "MERCATURA_BOOTSTRAP_HALF_BLOCKS"),
    ("bootstrap_last_height", "MERCATURA_BOOTSTRAP_LAST_HEIGHT"),
    ("bootstrap_edge_subsidy_base_units",
     "MERCATURA_BOOTSTRAP_EDGE_SUBSIDY"),
    ("bootstrap_half_issuance_base_units",
     "MERCATURA_BOOTSTRAP_HALF_ISSUANCE"),
    ("bootstrap_total_issuance_base_units",
     "MERCATURA_BOOTSTRAP_TOTAL_ISSUANCE"),
):
    compare(key, int(e[key]), numeric(emission, constant))

for key, constant in (
    ("adaptive_activation_height",
     "MERCATURA_ADAPTIVE_ACTIVATION_HEIGHT"),
    ("perpetual_subsidy_floor_base_units",
     "MERCATURA_PERPETUAL_SUBSIDY_FLOOR"),
    ("short_ema_divisor", "MERCATURA_SHORT_EMA_DIVISOR"),
    ("long_ema_divisor", "MERCATURA_LONG_EMA_DIVISOR"),
    ("controller_divisor", "MERCATURA_CONTROLLER_DIVISOR"),
):
    compare(key, int(e[key]), numeric(controller, constant))

print("\n=== Cryptographic domain identifiers ===")

crypto_sources = "\n".join(
    source(path)
    for path in (
        "src/crypto/mercatura_pqkey.cpp",
        "src/crypto/mercatura_pqderive.cpp",
        "src/script/interpreter.cpp",
        "src/script/pqgroup.cpp",
        "src/script/pqgroup.h",
    )
)


def validate_domains(obj):
    for key, value in obj.items():
        if isinstance(value, dict):
            validate_domains(value)
        elif isinstance(value, str) and value.startswith("Mercatura/"):
            check(f"Domain {value}", f'"{value}"' in crypto_sources)


validate_domains(DATA["cryptography"])


print("\n=== RPC network parameters ===")

chaintype = source("src/util/chaintype.cpp")

chain_types = {
    "mainnet": "MAIN",
    "testnet": "TESTNET",
    "signet": "SIGNET",
    "regtest": "REGTEST",
}

for name, net in DATA["networks"].items():
    chain = chain_types[name]

    match = re.search(
        rf"case ChainType::{chain}:\s*"
        r'return std::make_unique<CBaseChainParams>'
        r'\("[^"]*",\s*(\d+)\);',
        chainbase,
    )

    check(f"{name} RPC port extraction", match is not None)

    if match:
        compare(
            f"{name} RPC port",
            net["rpc_port"],
            int(match.group(1)),
        )

    check(
        f"{name} RPC chain name",
        bool(re.search(
            rf"case ChainType::{chain}:\s*"
            rf'return "{net["rpc_chain"]}";',
            chaintype,
        )),
    )

print("\n=== ML-DSA-65 parameters ===")

mldsa = source("src/crypto/mercatura_mldsa.h")
crypto = DATA["cryptography"]

for key, constant in (
    ("seed_bytes", "MERCATURA_MLDSA65_SEED_SIZE"),
    ("signing_randomness_bytes", "MERCATURA_MLDSA65_RANDOM_SIZE"),
    ("public_key_bytes", "MERCATURA_MLDSA65_PUBLIC_KEY_SIZE"),
    ("secret_key_bytes", "MERCATURA_MLDSA65_SECRET_KEY_SIZE"),
    ("signature_bytes", "MERCATURA_MLDSA65_SIGNATURE_SIZE"),
):
    match = re.search(
        rf"^#define\s+{constant}\s+(\d+)\s*$",
        mldsa,
        re.MULTILINE,
    )

    check(f"{constant} extraction", match is not None)

    if match:
        compare(key, crypto[key], int(match.group(1)))

pqkey = source("src/crypto/mercatura_pqkey.h")

compare(
    "PQ commitment bytes",
    crypto["commitment_bytes"],
    numeric(pqkey, "MERCATURA_PQ_KEY_COMMITMENT_SIZE"),
)

print("\n=== MercaWeave limits ===")

pqgroup = source("src/script/pqgroup.h")

for key, constant in (
    ("maximum_grouped_inputs", "MAX_INPUTS"),
    ("maximum_groups", "MAX_GROUPS"),
    ("maximum_members_per_group", "MAX_MEMBERS"),
):
    compare(
        key,
        crypto["mercaweave"][key],
        numeric(pqgroup, constant),
    )

print("\n=== Bech32m parameters ===")

address = DATA["address_encoding"]

match = re.search(
    r'const char\*\s+CHARSET\s*=\s*"([^"]+)"',
    bech32,
)

check("Bech32 charset extraction", match is not None)

if match:
    compare("Bech32 charset", address["charset"], match.group(1))

match = re.search(
    r"Encoding::BECH32\s*\?\s*1\s*:\s*(0x[0-9a-fA-F]+)",
    bech32,
)

check("Bech32m checksum extraction", match is not None)

if match:
    compare(
        "Bech32m checksum",
        address["bech32m_checksum_constant"],
        int(match.group(1), 16),
    )

print("\n=== Consensus parameter defaults ===")

params = source("src/consensus/params.h")

for constant in (
    "nMercaHashV2Height",
    "nMercaWeaveHeight",
):
    check(
        f"{constant} optional default",
        bool(re.search(
            rf"std::optional<int>\s+{constant}\s*\{{\s*\}}",
            params,
        )),
    )

check(
    "Witness resource disabled default",
    bool(re.search(
        r"nWitnessResourceHeight\s*\{\s*-1\s*\}",
        params,
    )),
)

check(
    "Minimum difficulty disable-height default",
    bool(re.search(
        r"nMinDifficultyDisableHeight\s*\{\s*-1\s*\}",
        params,
    )),
)

print("\n=== Alternative regtest genesis identities ===")

for name, genesis in DATA["networks"]["regtest"][
    "alternative_genesis"
].items():
    check(f"Regtest {name} genesis", genesis in chainparams)


print("\n=== Capacity and activation boundaries ===")

nets = DATA["networks"]
cap = DATA["consensus"]["block_capacity"]


def reference_capacity(network, height):
    if height < 0:
        raise ValueError("Negative block height")

    net = nets[network]
    initial = net["initial_capacity_bytes"]
    activation = net["capacity_4mib_height"]

    if activation is not None and height >= activation:
        initial = cap["initial_bytes"]

    doublings = min(
        height // cap["doubling_interval_blocks"],
        cap["maximum_legacy_schedule_doublings"],
    )

    return min(
        initial * 2**doublings,
        cap["maximum_bytes"],
    )


def reference_active(network, feature, height):
    activation = nets[network][feature]

    return (
        height >= 0
        and activation is not None
        and height >= activation
    )


capacity_cases = [
    ("mainnet", 0, 4),
    ("mainnet", 1051199, 4),
    ("mainnet", 1051200, 8),
    ("mainnet", 2102400, 16),
    ("mainnet", 8409599, 512),
    ("mainnet", 8409600, 1024),
    ("mainnet", 8409601, 1024),
    ("mainnet", 2**63 - 1, 1024),
    ("testnet", 0, 1),
    ("testnet", 7999, 1),
    ("testnet", 8000, 4),
    ("testnet", 8001, 4),
    ("testnet", 1051199, 4),
    ("testnet", 1051200, 8),
    ("signet", 0, 1),
    ("signet", 1051200, 2),
    ("signet", 10512000, 1024),
    ("regtest", 0, 4),
    ("regtest", 1051200, 8),
]

for network, height, expected in capacity_cases:
    compare(
        f"{network} capacity at {height}",
        reference_capacity(network, height),
        expected * 1024**2,
    )

activation_cases = [
    ("mainnet", "mercahash_v2_height", 0, True),
    ("mainnet", "mercaweave_height", 0, True),
    ("mainnet", "witness_resource_height", 0, True),
    ("testnet", "mercahash_v2_height", 16999, False),
    ("testnet", "mercahash_v2_height", 17000, True),
    ("testnet", "mercahash_v2_height", 17001, True),
    ("testnet", "mercaweave_height", 22999, False),
    ("testnet", "mercaweave_height", 23000, True),
    ("testnet", "mercaweave_height", 23001, True),
    ("testnet", "witness_resource_height", 1000000, False),
    ("signet", "mercaweave_height", 1000000, False),
    ("regtest", "mercaweave_height", 1000000, False),
    ("regtest", "mercahash_v2_height", 1000000, False),
    ("mainnet", "mercaweave_height", -1, False),
]

for network, feature, height, expected in activation_cases:
    compare(
        f"{network} {feature} at {height}",
        reference_active(network, feature, height),
        expected,
    )

try:
    reference_capacity("mainnet", -1)
except ValueError:
    check("Negative capacity height rejected", True)
else:
    check("Negative capacity height rejected", False)


print("\n=== Network-specific consensus configuration ===")

for name, net in DATA["networks"].items():
    match = re.search(
        rf"\bclass\s+{classes[name]}\b"
        r"([\s\S]*?)(?=\nclass\s+|\Z)",
        chainparams,
    )

    if not match:
        check(f"{name} consensus section", False)
        continue

    section = match.group(1)

    def assignment(constant):
        result = re.search(
            rf"consensus\.{constant}\s*=\s*([^;]+);",
            section,
        )
        return result.group(1).strip() if result else None

    initial = assignment("nInitialBlockCapacityBytes")

    if initial is None:
        expected = capacity["legacy_initial_bytes"]
    elif initial == "MERCATURA_INITIAL_BLOCK_CAPACITY_BYTES":
        expected = capacity["initial_bytes"]
    else:
        raise ValueError(f"Unexpected initial capacity: {initial}")

    compare(
        f"{name} initial capacity",
        net["initial_capacity_bytes"],
        expected,
    )

    transition = assignment("nBlockCapacity4MiBHeight")

    compare(
        f"{name} capacity transition",
        net["capacity_4mib_height"],
        int(transition.replace("'", "")) if transition else None,
    )

    for key, constant in (
        ("mercahash_v2_height", "nMercaHashV2Height"),
        ("mercaweave_height", "nMercaWeaveHeight"),
        ("witness_resource_height", "nWitnessResourceHeight"),
    ):
        value = assignment(constant)

        if name == "regtest" and key in (
            "mercahash_v2_height",
            "mercaweave_height",
        ):
            option = {
                "mercahash_v2_height": "opts.mercahash_v2_height",
                "mercaweave_height": "opts.mercaweave_height",
            }[key]

            compare(f"regtest {key} override", value, option)
            check(f"regtest {key} default profile", net[key] is None)
            continue

        expected = (
            int(value.replace("'", ""))
            if value is not None else None
        )

        if expected == -1:
            expected = None

        compare(f"{name} {key}", net[key], expected)

    compare(
        f"{name} minimum difficulty flag",
        assignment("fPowAllowMinDifficultyBlocks"),
        str(net["minimum_difficulty_allowed"]).lower(),
    )

    compare(
        f"{name} no-retarget flag",
        assignment("fPowNoRetargeting"),
        str(not net["difficulty_retargeting"]).lower(),
    )

    disable = assignment("nMinDifficultyDisableHeight")

    compare(
        f"{name} minimum difficulty disable height",
        net.get("minimum_difficulty_disable_height"),
        int(disable.replace("'", "")) if disable else None,
    )


print("\n=== Summary ===")
print(f"Passed: {passed}")
print(f"Failed: {len(failed)}")

if failed:
    print("\nFailed checks:")
    for name in failed:
        print(f"  {name}")
    raise SystemExit(1)

print("PASS: Protocol source-parity validation")
