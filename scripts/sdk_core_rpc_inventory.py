from pathlib import Path
from collections import Counter
import subprocess
import json
import re

sdk = Path.cwd()
core = sdk.parent / "mercatura"

ref = (
    sdk / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()


def git(*args):
    return subprocess.check_output(
        ["git", "-C", str(core), *args],
        text=True,
        encoding="utf-8",
        errors="replace",
    )


if git("rev-parse", ref).strip() != ref:
    raise RuntimeError("Core reference mismatch")

paths = git(
    "ls-tree", "-r", "--name-only", ref
).splitlines()

targets = [
    p for p in paths
    if p.endswith(".cpp")
    and p.startswith((
        "src/rpc/",
        "src/wallet/",
        "src/zmq/",
    ))
]

table_pattern = re.compile(
    r'\bCRPCCommand\s+\w+\s*'
    r'\[\s*\]\s*\{'
)

entry_pattern = re.compile(
    r'^\s*\{\s*"([^"]+)"\s*,'
    r'\s*&\s*([A-Za-z_]\w*)'
    r'\s*\}\s*,?\s*(?://.*)?$'
)

commands = []
unparsed = []
tables = 0

for path in sorted(targets):
    source = git("show", f"{ref}:{path}")
    inside = False
    directives = []

    for number, line in enumerate(
        source.splitlines(), start=1
    ):
        stripped = line.strip()

        if not inside:
            if table_pattern.search(line):
                inside = True
                directives = []
                tables += 1
            continue

        if stripped.startswith("};"):
            inside = False
            continue

        if (
            not stripped
            or stripped.startswith("//")
            or (
                stripped.startswith("/*")
                and stripped.endswith("*/")
            )
        ):
            continue

        if stripped.startswith("#"):
            directives.append(stripped)
            continue

        match = entry_pattern.match(line)

        if not match:
            unparsed.append({
                "source": path,
                "line": number,
                "text": stripped,
            })
            continue

        category, handler = match.groups()

        commands.append({
            "category": category,
            "handler": handler,
            "candidate_rpc_name": handler,
            "hidden": category == "hidden",
            "wallet_table": path.startswith(
                "src/wallet/"
            ),
            "source": path,
            "line": number,
            "preceding_table_directives": (
                directives.copy()
            ),
        })

    if inside:
        raise RuntimeError(
            f"Unterminated RPC table: {path}"
        )

commands.sort(
    key=lambda c: (
        c["category"],
        c["handler"],
        c["source"],
    )
)

if not commands:
    raise RuntimeError("No RPC commands extracted")

counts = Counter(
    c["category"] for c in commands
)

required = {
    "getblockcount",
    "getemissioninfo",
    "getnewaddress",
    "getnewmercaweaveaddress",
    "sendrawtransaction",
    "exportpqseed",
    "importpqseed",
    "exportmercaweave",
    "importmercaweave",
}

discovered = {
    c["handler"] for c in commands
}

missing = sorted(required - discovered)

report = {
    "core_reference": ref,
    "source_files_examined": len(targets),
    "registration_tables": tables,
    "registration_entries": len(commands),
    "categories": dict(sorted(counts.items())),
    "missing_expected_handlers": missing,
    "unparsed_entries": unparsed,
    "commands": commands,
}

json_out = (
    sdk / "specifications/CORE_RPC_CATALOGUE.json"
)

json_out.write_text(
    json.dumps(report, indent=2) + "\n",
    encoding="utf-8",
)

lines = [
    "# Mercatura Core RPC catalogue",
    f"Core reference: {ref}",
    "",
    "Static registration-table extraction.",
    "Handler names require RPC-name verification.",
    "Build-dependent availability is not resolved.",
    "",
]

for category in sorted(counts):
    lines.extend([
        "",
        f"## {category} ({counts[category]})",
        "",
    ])

    for command in commands:
        if command["category"] != category:
            continue

        lines.append(
            f'{command["handler"]:32s} '
            f'{command["source"]}:'
            f'{command["line"]}'
        )

lines.extend([
    "",
    "## Summary",
    f"Source files examined: {len(targets)}",
    f"Registration tables: {tables}",
    f"Registration entries: {len(commands)}",
    f"Unique handlers: {len(discovered)}",
    f"Hidden entries: {counts.get('hidden', 0)}",
    f"Unparsed entries: {len(unparsed)}",
    f"Missing expected handlers: {len(missing)}",
])

for item in unparsed:
    lines.append(
        f'UNPARSED {item["source"]}:'
        f'{item["line"]}: {item["text"]}'
    )

for name in missing:
    lines.append(f"MISSING: {name}")

text_out = (
    sdk / "specifications/CORE_RPC_INVENTORY.txt"
)

text_out.write_text(
    "\n".join(lines) + "\n",
    encoding="utf-8",
)

print("\n".join(lines[-(
    8 + len(unparsed) + len(missing)
):]))

print(f"Text catalogue: {text_out}")
print(f"JSON catalogue: {json_out}")

if unparsed or missing:
    raise SystemExit(
        "RPC catalogue requires further review"
    )

print("RPC registration extraction passed")
