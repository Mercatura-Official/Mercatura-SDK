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
    "src/crypto/mercatura_mldsa.c",
    "src/crypto/mercatura_pqderive.cpp",
    "src/crypto/mercatura_pqhash.cpp",
    "src/crypto/mercatura_pqkey.cpp",
    "src/crypto/sha3.h",
    "src/crypto/sha3.cpp",
    "src/key_io.cpp",
    "src/addresstype.h",
    "src/addresstype.cpp",
    "src/kernel/chainparams.cpp",
    "src/chainparamsbase.cpp",
    "src/policy/feerate.cpp",
    "src/policy/policy.h",
    "src/consensus/consensus.h",
    "src/primitives/transaction.h",
    "src/primitives/transaction.cpp",
]

lines = [
    "# Mercatura SDK implementation audit",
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

out = sdk / "specifications/CORE_IMPLEMENTATIONS.txt"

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
