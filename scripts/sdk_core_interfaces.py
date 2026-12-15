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
        encoding="utf-8",
        errors="replace",
    )


paths = set(
    git("ls-tree", "-r", "--name-only", ref).splitlines()
)

targets = [
    "COPYING",
    "src/consensus/amount.h",
    "src/consensus/mercaweave.h",
    "src/crypto/mercatura_mldsa.h",
    "src/crypto/mercatura_pqderive.h",
    "src/crypto/mercatura_pqhash.h",
    "src/crypto/mercatura_pqkey.h",
    "src/wallet/mercatura_pqwallet.h",
    "src/script/pqgroup.h",
    "src/script/pqgroup_context.h",
    "src/script/pqgroup_psbt.h",
    "src/key_io.h",
    "src/bech32.h",
    "src/policy/feerate.h",
    "src/rpc/protocol.h",
]

lines = [
    "# Mercatura SDK interface audit",
    f"Core reference: {ref}",
    "",
]

found = 0
missing = []

for path in targets:
    if path not in paths:
        missing.append(path)
        continue

    source = git("show", f"{ref}:{path}")

    lines.extend([
        "",
        "=" * 72,
        f"SOURCE: {path}",
        "=" * 72,
        "",
    ])

    lines.extend(
        f"{i:5d}: {line}"
        for i, line in enumerate(
            source.splitlines(), start=1
        )
    )

    found += 1

lines.extend([
    "",
    "=" * 72,
    "EXTRACTION SUMMARY",
    "=" * 72,
    f"Requested files: {len(targets)}",
    f"Extracted files: {found}",
    f"Missing files: {len(missing)}",
    *missing,
])

out = sdk / "specifications/CORE_INTERFACES.txt"

out.write_text(
    "\n".join(line.rstrip(" \t") for line in "\n".join(lines).split("\n")) + "\n",
    encoding="utf-8",
)

print(f"Core reference: {ref}")
print(f"Extracted: {found}/{len(targets)}")
print(f"Missing: {len(missing)}")
print(f"Output lines: {len(lines)}")
print(f"Output: {out}")

if missing:
    print("Missing paths:")
    for path in missing:
        print(path)
