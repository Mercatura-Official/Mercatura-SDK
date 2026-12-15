from pathlib import Path
import subprocess
import json

sdk = Path.cwd()
spec = sdk / "specifications"

core = sdk.parent / "mercatura"

cli = (
    core
    / "build-v1.0.4-release"
    / "bin"
    / "mercatura-cli"
)

datadir = sdk / ".regtest"

catalogue = json.loads(
    (spec / "CORE_RPC_RUNTIME_CATALOGUE.json").read_text()
)

base = [
    str(cli),
    "-regtest",
    f"-datadir={datadir}",
    f"-conf={datadir / 'mercatura.conf'}",
    "-rpcconnect=127.0.0.1",
    "-rpcport=29776",
]

expected_genesis = (
    "8e2308efb3a16b126e69444329cc0ed81"
    "bea0596e99db1032ccd750e7028f685"
)

genesis = subprocess.check_output(
    base + ["getblockhash", "0"],
    text=True,
    timeout=30,
).strip()

if genesis != expected_genesis:
    raise RuntimeError("Unexpected regtest genesis")

commands = catalogue["commands"]
documents = []
failures = []

for number, item in enumerate(commands, start=1):
    name = item["name"]

    try:
        result = subprocess.run(
            base + ["help", name],
            capture_output=True,
            text=True,
            timeout=30,
        )

        documentation = result.stdout.strip()

        if result.returncode != 0 or not documentation:
            failures.append(name)
            print(f"FAIL: {name}")
            continue

        documents.append({
            "name": name,
            "category": item["category"],
            "synopsis": item["synopsis"],
            "help": documentation,
        })

    except subprocess.TimeoutExpired:
        failures.append(name)
        print(f"TIMEOUT: {name}")

    if number % 20 == 0 or number == len(commands):
        print(f"Processed {number}/{len(commands)}")

print("\nRPC documentation summary")
print("Requested:", len(commands))
print("Successful:", len(documents))
print("Failed:", len(failures))

if failures:
    for name in failures:
        print("FAILED:", name)

    raise SystemExit(
        "Documentation extraction incomplete"
    )

report = {
    "core_reference": catalogue["core_reference"],
    "core_version": catalogue["core_version"],
    "network": "regtest",
    "genesis": genesis,
    "commands": documents,
}

json_out = spec / "CORE_RPC_DOCUMENTATION.json"

json_out.write_text(
    json.dumps(report, indent=2) + "\n",
    encoding="utf-8",
)

lines = [
    "# Mercatura Core RPC documentation",
    f"Core reference: {catalogue['core_reference']}",
    f"Genesis: {genesis}",
    f"Commands: {len(documents)}",
]

for item in documents:
    lines.extend([
        "",
        "=" * 72,
        f"RPC: {item['name']}",
        f"Category: {item['category']}",
        "=" * 72,
        item["help"],
    ])

text_out = spec / "CORE_RPC_DOCUMENTATION.txt"

text_out.write_text(
    "\n".join(line.rstrip(" \t") for line in "\n".join(lines).split("\n")) + "\n",
    encoding="utf-8",
)

print("JSON:", json_out)
print("Text:", text_out)
print("Documentation extraction passed")
