#!/usr/bin/env bash
set -euo pipefail

image="${1:?usage: smoke-image.sh IMAGE}"

version_out="$(docker run --rm "$image" --version)"
if [[ "$version_out" != cloudflare-dyndns* ]]; then
  echo "unexpected --version output: $version_out" >&2
  exit 1
fi

set +e
err_out="$(docker run --rm "$image" 2>&1)"
status=$?
set -e

if [ "$status" -eq 0 ]; then
  echo "expected non-zero exit when CFDD_TOKEN is unset" >&2
  exit 1
fi

if [[ "$err_out" != *"CFDD_TOKEN is required"* ]]; then
  echo "unexpected error output: $err_out" >&2
  exit 1
fi

echo "smoke test passed: $version_out"
