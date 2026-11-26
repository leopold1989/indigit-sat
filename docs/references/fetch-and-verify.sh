#!/usr/bin/env bash
# Check the SHA-256 manifest for files stored in this directory.
# With --fetch-external, re-download stable publications that are not
# stored in git and check them against EXTERNAL.tsv.
set -euo pipefail

cd "$(dirname "$0")"

if [[ ! -f SHA256SUMS ]]; then
  echo "SHA256SUMS is missing" >&2
  exit 1
fi

echo "Checking stored files against SHA256SUMS"
sha256sum -c SHA256SUMS

if [[ "${1:-}" != "--fetch-external" ]]; then
  echo "Stored files match SHA256SUMS."
  echo "Stable external publications are listed in EXTERNAL.tsv."
  echo "Re-download and check them with: $0 --fetch-external"
  exit 0
fi

if [[ ! -f EXTERNAL.tsv ]]; then
  echo "EXTERNAL.tsv is missing" >&2
  exit 1
fi

mkdir -p .cache
echo "Downloading stable external files into .cache/"

while IFS=$'\t' read -r class hash bytes retrieved name url; do
  [[ -z "${class:-}" || "$class" == \#* ]] && continue
  if [[ "$class" != "stable" ]]; then
    echo "skip ${name:-?} class=${class:-?} (not re-fetched)"
    continue
  fi
  if [[ -z "$hash" || -z "$bytes" || -z "$name" || -z "$url" ]]; then
    echo "malformed EXTERNAL.tsv row for ${name:-?}" >&2
    exit 1
  fi
  dest=".cache/$name"
  echo "GET $name"
  curl -fL --retry 3 --retry-delay 2 \
    -A "indigit-sat-ref-register/1.0" \
    -o "$dest" \
    "$url"
  echo "$hash  $dest" | sha256sum -c -
  actual="$(wc -c < "$dest" | tr -d ' ')"
  if [[ "$actual" != "$bytes" ]]; then
    echo "size mismatch for $name: manifest $bytes, download $actual" >&2
    exit 1
  fi
done < EXTERNAL.tsv

echo "Stable external files match EXTERNAL.tsv."
