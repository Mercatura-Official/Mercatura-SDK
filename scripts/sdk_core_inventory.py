from pathlib import Path
import subprocess

sdk = Path.cwd()
core = sdk.parent / "mercatura"

ref = (
    sdk / "specifications/CORE_REFERENCE_COMMIT"
).read_text().strip()


def git(*args):
    return subprocess.check_output(
        ["git", "-C", str(core), *args],
        text=True,
        errors="replace",
    )


if git("rev-parse", ref).strip() != ref:
    raise RuntimeError("Core reference commit mismatch")

paths = git(
    "ls-tree", "-r", "--name-only", ref
).splitlines()

sections = {
    "RPC": lambda p: p.startswith(
        ("src/rpc/", "src/wallet/rpc/")
    ),

    "PQ and MercaWeave": lambda p: (
        any(
            x in p.lower()
            for x in (
                "mldsa",
                "mercatura",
                "mercaweave",
                "pq_",
                "pqwallet",
            )
        )
        and "/mldsa_native/" not in p
    ),

    "Transaction and wallet interfaces": lambda p: (
        p.startswith(
            (
                "src/script/",
                "src/primitives/",
                "src/wallet/",
                "src/consensus/",
            )
        )
        and p.endswith((".h", ".cpp"))
    ),

    "Network and monetary parameters": lambda p: any(
        x in p
        for x in (
            "chainparams",
            "amount.h",
            "feerate",
            "policy.h",
            "key_io",
            "bech32",
            "psbt",
            "serialize.h",
        )
    ),

    "Licenses": lambda p: any(
        x in Path(p).name.lower()
        for x in ("license", "copying", "notice")
    ),

    "Tests and documentation": lambda p: (
        p.startswith(
            ("test/functional/", "src/test/", "doc/")
        )
        and any(
            x in p.lower()
            for x in (
                "pq",
                "mercatura",
                "mercaweave",
                "wallet",
                "rpc",
                "psbt",
            )
        )
    ),
}

lines = [
    "# Mercatura Core source inventory",
    "",
    f"Reference: {ref}",
    "Read-only tracked-file inventory.",
    "Not a completed technical audit.",
]

for title, predicate in sections.items():
    matches = [p for p in paths if predicate(p)]

    lines += [
        "",
        f"## {title} ({len(matches)} files)",
        "",
        *matches,
    ]

lines += [
    "",
    "## RPC registration and declarations",
    "",
]

result = subprocess.run(
    [
        "git",
        "-C",
        str(core),
        "grep",
        "-n",
        "-E",
        "RPCHelpMan|Register[A-Za-z]*RPCCommands",
        ref,
        "--",
        "src/rpc",
        "src/wallet/rpc",
    ],
    capture_output=True,
    text=True,
)

if result.returncode not in (0, 1):
    raise RuntimeError(result.stderr)

lines += result.stdout.splitlines()

out = (
    sdk
    / "specifications"
    / "CORE_SOURCE_INVENTORY.txt"
)

out.write_text(
    "\n".join(lines) + "\n",
    encoding="utf-8",
)

print("Mercatura Core inventory complete")
print(f"Core reference: {ref}")
print(f"Tracked files: {len(paths)}")
print(f"Inventory: {out}")
print(f"Inventory lines: {len(lines)}")
