# Founder-only SDK 1.0.1 publication checklist

Nothing in this checklist has been executed remotely. No release tag has been created. The founder supplies the release notes and performs the manual release.

## Local handoff

- Working clone: `/home/gwestcot/projects/mercatura/work/sdk-v1.0.1-final`
- Branch: `release-preparation/sdk-v1.0.1`
- Exact packaged source: `20cd34db2cbb1b8f3b36f87cc6c3cd9064e065c4`
- Final documentation commit: obtain with `git rev-parse HEAD`; the local release-readiness report records its exact value.
- Official remote `origin`: `https://git.mercaturacore.com/Mercatura-Core/Mercatura-SDK`
- Bundle: `/home/gwestcot/projects/mercatura/release-artifacts/sdk-v1.0.1-local`
- Raw qualification: `/home/gwestcot/projects/mercatura/work/sdk-v1.0.1-evidence`

Review [qualification and exclusions](QUALIFICATION.md), [classified attempts](FAILED_ATTEMPTS.json), [artifact provenance](ARTIFACTS.json) and [current notices](DISTRIBUTION-NOTICES.md). The original SDK repository and Core production source remain unchanged. All owned test nodes are stopped. No credentials or synthetic custody fixtures are in the bundle.

## Founder preflight

```sh
cd /home/gwestcot/projects/mercatura/work/sdk-v1.0.1-final
git status --short
git diff --check
git rev-parse HEAD
git remote -v
git tag -l v1.0.1 sdk/go/v1.0.1
cd /home/gwestcot/projects/mercatura/release-artifacts/sdk-v1.0.1-local
sha256sum -c SHA256SUMS
```

The two new tag names were absent locally at handoff. This local-only campaign did not contact the server to inspect remote tags or branch state. Before creating either tag, the founder must check the authoritative server and confirm neither name already exists. Do not overwrite tags or force-push. Confirm the target branch remains compatible with a normal fast-forward push; if the server rejects it, reconcile the changes first.

## Prepared Git commands — founder execution only

Run these from the reviewed handoff clone, with the clean final handoff commit checked out. The nested module tag allows Go consumers to resolve the release from `sdk/go`.

```sh
cd /home/gwestcot/projects/mercatura/work/sdk-v1.0.1-final
git ls-remote --tags origin refs/tags/v1.0.1 refs/tags/sdk/go/v1.0.1
# Continue only after a successful server check shows neither tag exists.
git push origin HEAD:refs/heads/v1.0.1
git tag -a v1.0.1 HEAD -m 'Mercatura SDK v1.0.1'
git tag -a sdk/go/v1.0.1 HEAD -m 'Mercatura Go SDK v1.0.1'
git push origin refs/tags/v1.0.1 refs/tags/sdk/go/v1.0.1
```

Use the literal final commit from the local report instead of `HEAD` if working from another branch. These commands have no force option. If a tag exists or a branch push fails, stop and inspect the discrepancy. Signing, if desired, belongs to the founder; the local artifacts and checksum manifest are unsigned.

## Manual Forgejo release

1. Open the SDK repository in the authoritative Forgejo web UI and confirm the pushed commit and root tag `v1.0.1` identify the reviewed handoff. Do not alter the Core repository or Core release.
2. Create the SDK release against that existing tag. Supply the founder-written title and notes, preserving the qualified scope and limitations. No release notes were drafted by this campaign, following the founder's instruction.
3. Attach the five package files and `SHA256SUMS`, `ARTIFACT-INVENTORY.json`, `PROVENANCE.json`, `DISTRIBUTION-NOTICES.md` and `LICENSE` from the prepared bundle. Do not upload the ignored qualification directories, TLS keys, cookies, wallets, installed test environments or raw custody fixtures.
4. Review the release before publishing. Verify displayed filenames and sizes, then download the published payloads and verify their hashes against the local manifest. Optional publisher signing/authentication is separate from SHA-256 byte checks.

No package-registry publication is prepared: the Node package intentionally remains private, and the Go module is nested. No token creation or repository-setting change is needed for this local handoff.
