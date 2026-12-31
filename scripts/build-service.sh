#!/usr/bin/env bash
# Tests the program and builds it into compile/bingo, without sudo. If the
# server watches that file, it installs the new version on its own.
set -euo pipefail
cd "$(dirname "$0")/.."

go test ./...

mkdir -p compile
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o compile/bingo.new .
# Renaming it at the end never leaves a half-written compile/bingo
mv compile/bingo.new compile/bingo
echo "Done: compile/bingo $(compile/bingo -version)"
