#!/bin/sh
# SPDX-License-Identifier: MIT
# Maintainer-only pinned development toolchain; no installation or download.
set -eu
sdk10_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
export GOTOOLCHAIN=local
export GOCACHE="$sdk10_root/.qualification/sdk10/go-cache"
export GOMODCACHE="$sdk10_root/.qualification/sdk10/go-mod-cache"
export CC=/usr/bin/gcc
export CXX=/usr/bin/g++
export GOMAXPROCS=4
exec "$sdk10_root/.qualification/sdk10/toolchains/go1.27.5/go/bin/go" "$@"
