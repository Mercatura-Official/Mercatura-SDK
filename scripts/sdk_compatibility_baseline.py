#!/usr/bin/env python3

import hashlib
import json
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CORE = ROOT.parent / "mercatura"
SPEC = ROOT / "specifications"
BIN = CORE / "build-v1.0.4-release" / "bin"

def git(*args):
    return subprocess.check_output(
        ["git", "-C", str(CORE), *args],
        text=True
    ).strip()

def sha256(path):
    digest = hashlib.sha256()

    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1048576), b""):
            digest.update(chunk)

    return digest.hexdigest()

reference = (
    SPEC / "CORE_REFERENCE_COMMIT"
).read_text().strip()

branch = (
    SPEC / "CORE_REFERENCE_BRANCH"
).read_text().strip()

head = git("rev-parse", "HEAD")

if head != reference:
    raise SystemExit("Core HEAD differs from pinned revision")

if git("diff", "HEAD", "--name-only"):
    raise SystemExit("Core contains tracked modifications")

runtime = json.loads(
    (SPEC / "CORE_RPC_RUNTIME_CATALOGUE.json").read_text()
)

documentation = json.loads(
    (SPEC / "CORE_RPC_DOCUMENTATION.json").read_text()
)

runtime_names = sorted(
    item["name"] for item in runtime["commands"]
)

documented_names = sorted(
    item["name"] for item in documentation["commands"]
)

if runtime_names != documented_names:
    raise SystemExit("RPC documentation catalogue mismatch")

if len(runtime_names) != len(set(runtime_names)):
    raise SystemExit("Duplicate runtime RPC names")

if len(runtime_names) != 159:
    raise SystemExit("Unexpected runtime RPC count")

evidence = {}

for path in sorted(SPEC.glob("CORE_*")):
    if path.is_file() and path.name != "CORE_COMPATIBILITY_BASELINE.json":
        evidence[path.name] = {
            "sha256": sha256(path),
            "bytes": path.stat().st_size,
        }

binaries = {}

for name in ("mercaturad", "mercatura-cli"):
    path = BIN / name

    version = subprocess.check_output(
        [str(path), "--version"],
        text=True
    ).splitlines()[0]

    if "v1.0.4" not in version:
        raise SystemExit(f"Unexpected binary version: {version}")

    binaries[name] = {
        "version": version,
        "sha256": sha256(path),
    }

baseline = {
    "baseline_format_version": 1,
    "sdk_version": (ROOT / "VERSION").read_text().strip(),
    "core_version": "1.0.4",
    "core_reference_commit": reference,
    "core_reference_branch": branch,
    "qualification": {
        "source_audit": "completed",
        "runtime_rpc_discovery": "completed",
        "sdk_implementation": "not_yet_qualified",
        "release_compatibility": "not_yet_qualified",
        "binary_source_provenance": "not_independently_reproduced",
    },
    "runtime_profile": {
        "network": "regtest",
        "zmq_enabled": False,
        "rpc_count": len(runtime_names),
        "rpc_methods": runtime_names,
    },
    "binaries": binaries,
    "audit_evidence": evidence,
}

destination = SPEC / "CORE_COMPATIBILITY_BASELINE.json"

destination.write_text(
    json.dumps(baseline, indent=2, sort_keys=True) + "\n"
)

print("Core reference:", reference)
print("SDK version:", baseline["sdk_version"])
print("Runtime RPC methods:", len(runtime_names))
print("Documented RPC methods:", len(documented_names))
print("Evidence files:", len(evidence))
print("Binary fingerprints:", len(binaries))
print("Baseline:", destination.relative_to(ROOT))
print("Compatibility baseline generated successfully")
