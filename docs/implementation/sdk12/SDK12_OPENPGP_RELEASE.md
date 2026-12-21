# Stable SDK 1.0.0 detached signature

The owner approved OpenPGP detached release signing for this candidate.
The release identity and its public fingerprint remain owner-controlled.
Use the exact manifest in the stable signing bundle alongside its five
distributions, SPDX document, provenance and distribution notices.

## Owner-controlled signing

In the stable bundle directory, compare the manifest SHA-256 to the
qualified handoff and check all eight files. On the owner's signing
machine, select the established release identity by its full primary
fingerprint. GnuPG may use its designated signing subkey.

```sh
sha256sum SHA256SUMS
sha256sum --strict --check SHA256SUMS
gpg --no-textmode --local-user "$MCA_RELEASE_FINGERPRINT" \
  --armor --output SHA256SUMS.asc --detach-sign SHA256SUMS
gpg --armor --export "$MCA_RELEASE_FINGERPRINT" > mercatura-release-public.asc
```

Return the detached signature and the exported public certificate. Confirm
the complete primary fingerprint through an independently trusted channel.
Keep the secret key and any passphrase under the owner's control.

## Independent verification

Before running the verifier, obtain the approved primary fingerprint
independently of the bundle. Set `MCA_STABLE_MANIFEST_SHA256` to the exact
digest from the qualified handoff and `MCA_STABLE_BUNDLE` to the bundle path.
Run from the reviewed SDK checkout:

```sh
python3 scripts/sdk_verify_release.py --bundle "$MCA_STABLE_BUNDLE" \
  --signature "$MCA_STABLE_BUNDLE/SHA256SUMS.asc" \
  --public-key "$MCA_STABLE_BUNDLE/mercatura-release-public.asc" \
  --fingerprint "$MCA_RELEASE_FINGERPRINT" \
  --manifest-sha256 "$MCA_STABLE_MANIFEST_SHA256"
```

The verifier uses an isolated public keyring, checks the primary
fingerprint and the signature status, then verifies every payload digest.
Record the successful result, actual signing fingerprint and manifest
hash in the release evidence. Keep DEF-024 pending until this independent
check passes for the stable candidate. A fresh manifest requires a fresh
signature. Final acceptance and publication both require the applicable
owner authorization.

## SDK 1.0.0 verification result

The owner's detached signature and all eight payloads passed independent
verification. The approved primary and actual signing fingerprint both
matched `98817427305D6753C53D0C1A6F906F46E40B2E37`. The
[signing record](SDK12_STABLE_SIGNING_VERIFICATION.json) identifies the
exact manifest and closes DEF-024.
