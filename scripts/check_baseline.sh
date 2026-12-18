#!/bin/sh
# Verify the checkpoint without touching the caller's checkout or index.
set -eu
base=ad37c65cc7712df5af9807dab74d4ebf3147131f
blob=c57085054e5796f9da76bc7cd676816cc8839f82
expected=2408d280ee36ce3b898e8c103bb21c304cc8b796
patch=$(realpath "${2:?Usage: check_baseline.sh SCRIPTGO_REPO CHECKPOINT_PATCH}")
actual=$(git hash-object --no-filters "$patch")
echo "Patch blob $actual"
if [ "$actual" != "$blob" ]; then
    echo "Expected patch blob $blob" >&2
    exit 1
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --no-checkout --no-local "$1" "$work/scriptgo"
cd "$work/scriptgo"
git checkout -q --detach "$base"
git rev-parse HEAD
git apply --index "$patch"
tree=$(git write-tree)
echo "Runtime tree $tree"
if [ "$tree" != "$expected" ]; then
    echo "Expected runtime tree $expected" >&2
    exit 1
fi
