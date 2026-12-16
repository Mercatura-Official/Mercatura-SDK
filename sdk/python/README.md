# Mercatura Python SDK

Distribution: `mercatura-sdk`. Import: `mercatura`. Requires Python 3.10+.
Original SDK code is MIT licensed. There are no third-party runtime dependencies.

SDK3.1 exports `mercatura.__version__` only. RPC, financial and cryptographic
interfaces are not yet implemented. Importing requires no Core installation,
credentials or native library, and starts no connections or background workers.

Root `VERSION` is the authoritative distribution version; Setuptools normalizes
`1.0.0-dev` to `1.0.0.dev0`. The version module is checked against it during tests.

With the qualified build artifact available in a local wheelhouse:

```sh
.venv/bin/python -m pip install --no-index --find-links=/path/to/wheelhouse -r packaging/python-build-requirements.txt
.venv/bin/python -m pip install --no-index --no-build-isolation --no-deps -e .
.venv/bin/python -m unittest discover -s sdk/python/tests -v
.venv/bin/python -m pip wheel --no-index --no-build-isolation --no-deps . -w /tmp/mercatura-wheels
```

Run these commands from the repository root. Build tools are development-only.
No stable release or cross-platform qualification is claimed.
