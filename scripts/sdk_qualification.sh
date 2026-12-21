#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
set -euo pipefail

sdk_root="$(cd -- "$(dirname -- "$0")/.." && pwd)"
cd "$sdk_root"
: "${MCA_PYTHON:?Set MCA_PYTHON to the approved Python virtual environment launcher}"
: "${MCA_NODE:?Set MCA_NODE to the approved Node 22 executable}"
: "${MCA_GO:?Set MCA_GO to the approved Go executable}"
: "${MCA_NPM_CACHE:?Set MCA_NPM_CACHE to the preverified offline npm cache}"
: "${MCA_QUALIFICATION_OUTPUT:?Set MCA_QUALIFICATION_OUTPUT to a fresh absolute evidence directory}"
[[ "$MCA_QUALIFICATION_OUTPUT" = /* ]]
mkdir -- "$MCA_QUALIFICATION_OUTPUT"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off PIP_NO_INDEX=1
export PATH="$(dirname "$MCA_NODE"):$PATH"
export NPM_CONFIG_USERCONFIG=/dev/null
export NPM_CONFIG_CACHE="$MCA_NPM_CACHE"
export NPM_CONFIG_OFFLINE=true
unset PYTHONHOME

sdk_log="$MCA_QUALIFICATION_OUTPUT"
sdk_reference=eac0f15d8ed1335920a5459d06ed9dc27978a9a7
"$MCA_PYTHON" - "$sdk_reference" <<'PY' > "$sdk_log/frozen.log"
import hashlib
from pathlib import Path
import subprocess
import sys
def at_reference(path):
    return subprocess.check_output(['git', 'show', sys.argv[1] + ':' + path])
manifest = 'specifications/SDK_SPECIFICATION_BASELINE.sha256'
assert at_reference(manifest) == Path(manifest).read_bytes()
lines = Path(manifest).read_text().splitlines()
assert len(lines) == 110
for line in lines:
    digest, name = line.split(maxsplit=1)
    payload = at_reference(name) if name in ('README.md', 'VERSION') else Path(name).read_bytes()
    assert hashlib.sha256(payload).hexdigest() == digest, name
    print(name)
PY
"$MCA_PYTHON" scripts/sdk_developer_docs_validate.py > "$sdk_log/links.json"
"$MCA_PYTHON" scripts/sdk_protocol_generate.py --check > "$sdk_log/protocol.log"
"$MCA_PYTHON" scripts/sdk_errors_generate.py --check > "$sdk_log/errors.log"
"$MCA_PYTHON" scripts/sdk_rpc_registry_generate.py --check > "$sdk_log/rpc-registry.log"
git diff --check
test "$("$MCA_NODE" --version)" = v22.24.0
test "$("$MCA_GO" env GOVERSION)" = go1.27.5
"$MCA_PYTHON" -c 'import importlib.metadata as m; assert m.version("setuptools") == "84.2.1"'
PYTHONPATH="$sdk_root/sdk/python/src" "$MCA_PYTHON" -m unittest discover -s sdk/python/tests -p 'test_amounts.py' > "$sdk_log/python.log" 2>&1
sdk_compiler_src="$sdk_log/source/sdk/typescript"
mkdir -p -- "$sdk_log/source"
git archive HEAD sdk/typescript docs/implementation/sdk8/SDK8_WEBHOOK_REFERENCE_VECTORS.json | tar -x -C "$sdk_log/source"
(
  cd "$sdk_compiler_src"
  npm ci --offline --ignore-scripts --no-audit --no-fund
  npm run build
  "$MCA_NODE" --test tests/errors.test.mjs tests/blockchain-vectors.test.mjs tests/merchant-webhook-auth.test.mjs
) > "$sdk_log/node.log" 2>&1
(
  cd sdk/go
  CGO_ENABLED=0 "$MCA_GO" test -count=1 ./amounts ./network ./rpc
) > "$sdk_log/go.log" 2>&1
"$MCA_GO" run scripts/sdk10_api_inventory.go > "$sdk_log/go-api.json"

case "${1:-routine}" in
  routine) ;;
  release)
    : "${MCA_CMAKE:?Set MCA_CMAKE to the approved CMake executable}"
    : "${MCA_CORE:?Set MCA_CORE to the pinned mercaturad executable}"
    for sdk_build in first second; do
      "$MCA_PYTHON" scripts/sdk_release_candidate.py --revision HEAD --output "$sdk_log/$sdk_build" \
        --python "$MCA_PYTHON" --node "$MCA_NODE" --npm-cache "$MCA_NPM_CACHE" --cmake "$MCA_CMAKE"
    done
    cmp "$sdk_log/first/ARTIFACTS.json" "$sdk_log/second/ARTIFACTS.json"
    "$MCA_PYTHON" scripts/sdk_qualify_candidate_examples.py --artifacts "$sdk_log/first/artifacts" \
      --output "$sdk_log/installed" --native-prefix "$sdk_log/first/linux-x86-64-install" \
      --python "$MCA_PYTHON" --node "$MCA_NODE" --go "$MCA_GO" --core "$MCA_CORE" \
      --typescript-compiler "$sdk_compiler_src/node_modules/typescript/bin/tsc"
    sdk_lib="$sdk_log/first/linux-x86-64-install/lib/libmercatura.so"
    sdk_race_cases='^Test(CompetingExchangeWorkersClaimExactlyOneOwner|MerchantRefundAmbiguityRotatesClaimWithoutReplayingFinancialDispatch|WebhookInboxAuthenticatesBeforeParsingPermanentDedupAndRestart|EventPermanentIdentityReplayAcknowledgementAndRestart)$'
    (
      cd sdk/go
      CGO_ENABLED=1 "$MCA_GO" test -count=1 -timeout 45s -p 1 -race \
        -ldflags='-linkmode=external -extldflags=-no-pie' -run "$sdk_race_cases" \
        ./exchange ./merchant ./events
    ) > "$sdk_log/go-race.log" 2>&1
    CC=/usr/bin/gcc CXX=/usr/bin/g++ "$MCA_CMAKE" -S native -B "$sdk_log/sanitizers" -G Ninja \
      -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTING=ON -DMCA_SANITIZERS=ON \
      > "$sdk_log/sanitizers-build.log" 2>&1
    "$MCA_CMAKE" --build "$sdk_log/sanitizers" --parallel 2 >> "$sdk_log/sanitizers-build.log" 2>&1
    ASAN_OPTIONS=detect_leaks=1 "$(dirname "$MCA_CMAKE")/ctest" --test-dir "$sdk_log/sanitizers" \
      --output-on-failure -E '^native_(domains|hash_kdf|public_symbol_inventory)$' \
      > "$sdk_log/sanitizers-runtime.log" 2>&1
    {
      "$MCA_PYTHON" native/tests/domains.py "$sdk_lib"
      "$MCA_PYTHON" native/tests/hashes.py "$sdk_lib"
      "$MCA_PYTHON" native/tests/symbols.py "$sdk_lib" docs/implementation/sdk7/SDK7_CURRENT_ABI.json
    } > "$sdk_log/production-native-python.log" 2>&1
    SDK6_NATIVE_LIBRARY="$sdk_lib" SDK7_NATIVE_LIBRARY="$sdk_lib" PYTHONPATH="$sdk_root/sdk/python/src" \
      "$MCA_PYTHON" -m unittest discover -s sdk/python/tests -p 'test_exchange_submission_holds.py' \
      > "$sdk_log/python-financial.log" 2>&1
    ;;
  *) printf '%s\n' 'Select routine or release' >&2; exit 2 ;;
esac
