from pathlib import Path
from collections import Counter
import json
import re

sdk = Path.cwd()
spec = sdk / "specifications"

static = json.loads(
    (spec / "CORE_RPC_CATALOGUE.json").read_text()
)

runtime_text = (
    spec / "CORE_RPC_RUNTIME_HELP.txt"
).read_text()

runtime = []
category = None

for line in runtime_text.splitlines():
    line = line.strip()

    if not line:
        continue

    heading = re.fullmatch(r"==\s*(.*?)\s*==", line)

    if heading:
        category = heading.group(1)
        continue

    if category is None:
        raise RuntimeError(
            f"Unexpected runtime entry: {line}"
        )

    name = line.split()[0]

    if not re.fullmatch(r"[a-zA-Z_][a-zA-Z0-9_]*", name):
        raise RuntimeError(
            f"Invalid RPC name: {name}"
        )

    runtime.append({
        "name": name,
        "category": category,
        "synopsis": line,
    })

runtime_names = {item["name"] for item in runtime}

if len(runtime_names) != len(runtime):
    raise RuntimeError("Duplicate runtime RPC names")

public_static = {
    item["handler"]
    for item in static["commands"]
    if not item["hidden"]
}

hidden_static = {
    item["handler"]
    for item in static["commands"]
    if item["hidden"]
}

all_static = public_static | hidden_static

required = {
    "getblockcount",
    "getblockchaininfo",
    "getemissioninfo",
    "getnewaddress",
    "getnewmercaweaveaddress",
    "exportpqseed",
    "importpqseed",
    "exportpqprivkey",
    "importpqprivkey",
    "exportmercaweave",
    "importmercaweave",
    "extendpqrecoveryrange",
    "sendrawtransaction",
    "testmempoolaccept",
    "walletcreatefundedpsbt",
    "walletprocesspsbt",
}

missing_required = sorted(required - runtime_names)

report = {
    "core_reference": static["core_reference"],
    "core_version": "1.0.4",
    "network": "regtest",
    "static_handlers": len(all_static),
    "static_public_handlers": len(public_static),
    "static_hidden_handlers": len(hidden_static),
    "runtime_commands": len(runtime_names),
    "matched_public_handlers": sorted(
        public_static & runtime_names
    ),
    "public_static_not_listed": sorted(
        public_static - runtime_names
    ),
    "runtime_without_matching_handler": sorted(
        runtime_names - all_static
    ),
    "hidden_handlers_listed": sorted(
        hidden_static & runtime_names
    ),
    "missing_required": missing_required,
    "runtime_categories": dict(sorted(
        Counter(
            item["category"] for item in runtime
        ).items()
    )),
    "commands": sorted(
        runtime,
        key=lambda item: item["name"]
    ),
}

out = spec / "CORE_RPC_RUNTIME_CATALOGUE.json"

out.write_text(
    json.dumps(report, indent=2) + "\n",
    encoding="utf-8",
)

print("Static handlers:", len(all_static))
print("Static public handlers:", len(public_static))
print("Static hidden handlers:", len(hidden_static))
print("Runtime commands:", len(runtime_names))
print(
    "Matched public handlers:",
    len(public_static & runtime_names)
)

for key in (
    "public_static_not_listed",
    "runtime_without_matching_handler",
    "hidden_handlers_listed",
    "missing_required",
):
    print(f"\n{key}:")
    values = report[key]

    if values:
        for value in values:
            print(" ", value)
    else:
        print("  None")

print("\nRuntime categories:")

for name, count in report["runtime_categories"].items():
    print(f"  {name}: {count}")

print(f"\nOutput: {out}")

if missing_required:
    raise SystemExit("Required RPC commands missing")

print("Required runtime RPC verification passed")
