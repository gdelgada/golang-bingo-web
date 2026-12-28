#!/usr/bin/env bash
# Builds the downloads into dist/, with their checksums. Their version is the
# one of the VERSION file, followed by the optional argument (such as -pr.3.4f94603).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -e dist ]; then
	echo "dist/ already exists: remove it first" >&2
	exit 1
fi
mkdir dist

suffix=${1:-}
version=$(cat VERSION)$suffix

export CGO_ENABLED=0
for target in linux/amd64 linux/arm64 windows/amd64; do
	os=${target%/*}
	arch=${target#*/}
	name=bingo-$version-$os-$arch
	program=bingo
	[ "$os" = windows ] && program=bingo.exe

	mkdir "dist/$name"
	GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.versionSuffix=$suffix" \
		-o "dist/$name/$program" .
	cp LICENSE THIRD_PARTY_LICENSES.txt .env.example "dist/$name/"
	if [ "$os" = windows ]; then
		(cd dist && zip -qr "$name.zip" "$name")
	else
		tar -C dist -czf "dist/$name.tar.gz" "$name"
	fi
	rm -r "dist/$name"
done
(cd dist && sha256sum -- * > checksums.txt)
