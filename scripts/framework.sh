#!/bin/sh
# Copies go.laravel.com v0.2.0 from the module cache into .framework/ and applies
# patches/go.laravel.com-v0.2.0-js-wasm.patch, which go.mod's replace points at.
set -eu
cd "$(dirname "$0")/.."
version=v0.2.0
patch=patches/go.laravel.com-$version-js-wasm.patch
stamp=.framework/.patched-$(shasum "$patch" | cut -c1-12)
[ -f "$stamp" ] && exit 0
GOFLAGS=-mod=mod go mod download go.laravel.com@$version
source=$(GOFLAGS=-mod=mod go mod download -json go.laravel.com@$version | sed -n 's/.*"Dir": "\(.*\)".*/\1/p')
rm -rf .framework
cp -R "$source" .framework
chmod -R u+w .framework
patch -s -p1 -d .framework < "$patch"
touch "$stamp"
