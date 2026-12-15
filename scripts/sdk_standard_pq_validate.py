#!/usr/bin/env python3
"""Standard PQ architecture and public synthetic reference checks."""

import hashlib
import hmac
import json
import struct
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CORE = Path.home() / "projects/mercatura"

passed = 0
failed = 0


def check(name, condition):
    global passed, failed
    if condition:
        passed += 1
        print(f"PASS: {name}")
    else:
        failed += 1
        print(f"FAIL: {name}")


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"Duplicate JSON key: {key}")
        result[key] = value
    return result


def reject_constant(value):
    raise ValueError(f"Invalid JSON constant: {value}")


def load(path):
    return json.loads(
        (ROOT / path).read_text(encoding="utf-8"),
        object_pairs_hook=unique_object,
        parse_constant=reject_constant
    )


def compactsize(n):
    if type(n) is not int or not 0 <= n <= 2**64 - 1:
        raise ValueError("Invalid CompactSize integer")
    if n < 253:
        return bytes([n])
    if n <= 65535:
        return b"\xfd" + struct.pack("<H", n)
    if n <= 4294967295:
        return b"\xfe" + struct.pack("<I", n)
    return b"\xff" + struct.pack("<Q", n)


def core_show(ref, path):
    return subprocess.check_output(
        ["git", "-C", str(CORE), "show", f"{ref}:{path}"],
        text=True
    )


def validate():
    c = load("specifications/STANDARD_PQ_CONSTANTS.json")
    v = load("test-vectors/standard-pq-v1.json")
    wallet = load("schemas/standard-pq-wallet.schema.json")
    tx = load("schemas/standard-pq-transaction.schema.json")

    ref = (
        ROOT / "specifications/CORE_REFERENCE_COMMIT"
    ).read_text().strip()

    actual_ref = subprocess.check_output(
        ["git", "-C", str(CORE), "rev-parse", "HEAD"],
        text=True
    ).strip()

    check("Pinned Core HEAD", actual_ref == ref)
    check("Constants Core reference", c["core_reference"] == ref)
    check("Vectors Core reference", v["core_reference"] == ref)
    check("Reference-only qualification",
          v["qualification"] == "reference_only")

    expected = {
        "master_seed_bytes": 32,
        "child_seed_bytes": 32,
        "hkdf_prk_bytes": 48,
        "public_key_bytes": 1952,
        "expanded_secret_key_bytes": 4032,
        "signature_bytes": 3309,
        "signing_randomness_bytes": 32,
        "digest_bytes": 48,
        "commitment_bytes": 32,
        "witness_version": 2,
        "script_bytes": 34,
        "witness_elements": 2,
        "serialized_witness_bytes": 5268,
        "verification_cost_per_input": 4
    }

    for key, value in expected.items():
        check(f"Constant {key}", c[key] == value)

    check("Native qualification pending",
          c["qualification"]["native_crypto_qualified"] is False)

    check("Wallet qualification pending",
          c["qualification"]["wallet_qualified"] is False)

    check("Production readiness not asserted",
          c["qualification"]["production_ready"] is False)

    # Read-only pinned source consistency checks.

    derive = core_show(ref, "src/crypto/mercatura_pqderive.cpp")
    derive_h = core_show(ref, "src/crypto/mercatura_pqderive.h")
    pqhash = core_show(ref, "src/crypto/mercatura_pqhash.cpp")
    pqkey = core_show(ref, "src/crypto/mercatura_pqkey.cpp")
    interpreter = core_show(ref, "src/script/interpreter.cpp")
    psbt_h = core_show(ref, "src/psbt.h")
    psbt_cpp = core_show(ref, "src/psbt.cpp")
    crypto_tests = core_show(ref, "src/test/crypto_tests.cpp")

    source_checks = [
        ("Derivation salt", derive, c["derivation"]["salt"]),
        ("Derivation tag", derive, c["derivation"]["info_tag"]),
        ("Branch rejection", derive, "if (branch > 1)"),
        ("Derivation separator", derive, "info.push_back(0x00)"),
        ("Account serialization", derive, "WriteLE32(account_le.data(), account)"),
        ("Index serialization", derive, "WriteLE32(index_le.data(), index)"),
        ("Raw genesis begin", derive, "genesis_hash.begin()"),
        ("Raw genesis end", derive, "genesis_hash.end()"),
        ("Master seed dimension", derive_h,
         "MERCATURA_PQ_MASTER_SEED_SIZE = 32"),
        ("Child seed dimension", derive_h,
         "MERCATURA_PQ_CHILD_SEED_SIZE = 32"),
        ("Hash domain length", pqhash, "WriteCompactSize"),
        ("Commitment tag", pqkey, c["commitment"]["tag"]),
        ("PSBT public key subtype", psbt_h,
         "PSBT_MERCATURA_PQ_PUBLIC_KEY = 1"),
        ("PSBT signature subtype", psbt_h,
         "PSBT_MERCATURA_PQ_SIGNATURE = 2"),
        ("PSBT identifier", psbt_h, 'Identifier: "Mercatura"'),
        ("PSBT conflict detection", psbt_cpp,
         "MercaturaPQPSBTFieldsConflict"),
        ("PSBT fixed signing mode", psbt_cpp,
         "*sighash != SIGHASH_DEFAULT"),
        ("PSBT witness verification", psbt_cpp,
         "candidate_witness"),
        ("Signing context", interpreter,
         '"Mercatura/PQAuth/v1"')
    ]

    for name, source, marker in source_checks:
        check(f"Core source: {name}", marker in source)

    for domain in c["authorization"]["component_domains"]:
        check(f"Core authorization domain {domain}",
              domain in interpreter)

    check("Core final domain",
          c["authorization"]["final_domain"] in interpreter)

    # Exact final payload field ordering in production source.

    start = interpreter.index(
        'MercaturaPQHashWriter ss{"Mercatura/PQAuth/v1/Final"}'
    )
    end = interpreter.index("hash_out = ss.GetHash()", start)
    body = interpreter[start:end]

    fields = [
        "ss << tx_to.version;",
        "ss << tx_to.nLockTime;",
        "ss << static_cast<uint64_t>(tx_to.vin.size());",
        "ss << static_cast<uint64_t>(tx_to.vout.size());",
        "ss << genesis_hash;",
        "ss << cache.m_pq_prevouts_hash;",
        "ss << cache.m_pq_amounts_hash;",
        "ss << cache.m_pq_scriptpubkeys_hash;",
        "ss << cache.m_pq_sequences_hash;",
        "ss << cache.m_pq_outputs_hash;",
        "ss << in_pos;"
    ]

    positions = [body.find(field) for field in fields]

    check("Final digest field presence",
          all(p >= 0 for p in positions))

    check("Final digest field ordering",
          positions == sorted(set(positions)))

    offset = 0
    for field in c["authorization"]["final_fields"]:
        check(f"Payload offset {field['name']}",
              field["offset"] == offset)
        offset += field["bytes"]

    check("Final payload length",
          offset == c["authorization"]["final_payload_bytes"] == 300)

    # Executed mathematical known-answer tests.
    # All input secrets in this section are public synthetic fixtures.

    for i, item in enumerate(v["hkdf"]):
        master = bytes.fromhex(item["master_seed_hex"])
        genesis = bytes.fromhex(item["genesis_raw_hex"])

        salt = c["derivation"]["salt"].encode("ascii")

        info = (
            c["derivation"]["info_tag"].encode("ascii")
            + b"\x00"
            + genesis
            + struct.pack("<I", item["account"])
            + bytes([item["branch"]])
            + struct.pack("<I", item["index"])
        )

        prk = hmac.digest(salt, master, "sha3_384")
        child = hmac.digest(prk, info + b"\x01", "sha3_384")[:32]

        check(f"HKDF fixture {i}: PRK known answer",
              prk.hex() == item["expected_prk_hex"])

        check(f"HKDF fixture {i}: child known answer",
              child.hex() == item["expected_child_hex"])

        check(f"HKDF fixture {i}: Core child vector",
              item["expected_child_hex"] in crypto_tests)

    for i, item in enumerate(v["pqh384"]):
        tag = item["tag"].encode("ascii")
        data = bytes.fromhex(item["data_hex"])

        digest = hashlib.sha3_384(
            compactsize(len(tag)) + tag + data
        ).hexdigest()

        check(f"PQH384 fixture {i}: known answer",
              digest == item["expected"])

        check(f"PQH384 fixture {i}: Core vector",
              item["expected"] in crypto_tests)

    # Architecture and boundary reference vectors.

    for i, item in enumerate(v["branches"]):
        valid = type(item["value"]) is int and item["value"] in (0, 1)
        check(f"Branch vector {i}", valid == item["valid"])

    for category, maximum in [
        ("indexes", 4294967295),
        ("issuance_indexes", 4294967296)
    ]:
        for i, item in enumerate(v[category]):
            n = item["value"]
            valid = type(n) is int and 0 <= n <= maximum
            check(f"{category} vector {i}", valid == item["valid"])

    for i, item in enumerate(v["witness_dimensions"]):
        valid = (
            item["elements"] == 2
            and item["signature_bytes"] == 3309
            and item["public_key_bytes"] == 1952
        )
        check(f"Witness dimension vector {i}",
              valid == item["valid"])

    witness_size = (
        len(compactsize(2))
        + len(compactsize(3309))
        + 3309
        + len(compactsize(1952))
        + 1952
    )

    check("Serialized witness size",
          witness_size == c["serialized_witness_bytes"])

    for i, item in enumerate(v["psbt_fields"]):
        sizes = {1: 1952, 2: 3309}
        valid = (
            item["subtype"] in sizes
            and item["key_data_bytes"] == 0
            and item["value_bytes"] == sizes[item["subtype"]]
        )
        check(f"Recognized PSBT field vector {i}",
              valid == item["valid"])

    identifier = c["psbt"]["identifier"].encode("ascii")

    for subtype, key in [
        (1, "public_key_key_hex"),
        (2, "signature_key_hex")
    ]:
        encoded = (
            compactsize(252)
            + compactsize(len(identifier))
            + identifier
            + compactsize(subtype)
        )
        check(f"PSBT key body subtype {subtype}",
              encoded.hex() == c["psbt"][key])

    for i, item in enumerate(v["sighash"]):
        value = item["value"]
        valid = value is None or (
            type(value) is int and value == 0
        )
        check(f"Sighash vector {i}", valid == item["valid"])

    for i, item in enumerate(v["output_dimensions"]):
        recognized = (
            item["version"] == 2
            and item["program_bytes"] == 32
        )
        check(f"Output recognition vector {i}",
              recognized == item["standard_pq"])

    for i, item in enumerate(v["compactsize"]):
        check(f"CompactSize vector {i}",
              compactsize(item["value"]).hex() == item["expected"])

    # Structural schema checks, not full metaschema validation.

    for name, schema in [
        ("Wallet", wallet),
        ("Authorization", tx)
    ]:
        check(f"{name} schema draft",
              schema["$schema"].endswith("2020-12/schema"))
        check(f"{name} schema closed properties",
              schema["additionalProperties"] is False)
        check(f"{name} required fields declared",
              set(schema["required"]) <= set(schema["properties"]))
        check(f"{name} Standard PQ scheme",
              schema["properties"]["scheme"]["const"] == "STANDARD_PQ")

    for name in [
        "master_seed", "child_seed", "private_key",
        "expanded_secret_key", "passphrase"
    ]:
        check(f"Wallet metadata excludes {name}",
              name not in wallet["properties"])

    check("Wallet account index limit",
          wallet["$defs"]["account"]["properties"]
          ["account"]["maximum"] == 4294967295)

    for branch in ["receive", "change"]:
        check(f"Wallet {branch} exhaustion sentinel",
              wallet["$defs"]["account"]["properties"]
              [f"{branch}_next_index"]["maximum"] == 4294967296)

    for name, n in [
        ("public_key", 1952),
        ("signature", 3309),
        ("commitment", 32),
        ("authorization_digest", 48)
    ]:
        check(f"Authorization schema {name} dimension",
              tx["properties"][name]["pattern"]
              == f"^[0-9a-f]{{{2*n}}}$")

    print()
    print("Qualification: architecture and mathematical reference only")
    print("Native ML-DSA execution: pending")
    print("Full JSON Schema conformance: pending")
    print(f"Passed: {passed}")
    print(f"Failed: {failed}")

    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(validate())
