#!/bin/bash
#
# sign-firefox.sh - Build a Mozilla-signed .xpi of the companion extension for release Firefox.
#
# Usage:
#   scripts/sign-firefox.sh
#   scripts/sign-firefox.sh --dry-run
#   scripts/sign-firefox.sh [-h|--help] [-v|--version]
#
# Reads WEB_EXT_API_KEY and WEB_EXT_API_SECRET (addons.mozilla.org API credentials)
# from the environment or from a .env file in the repository root.
# Uploads extension/ to addons.mozilla.org on the unlisted channel and writes the
# signed file to dist/.

VERSION="1.0.22"

set -euo pipefail

usage() {
  sed -n '3,12p' "$0" | sed 's/^# \{0,1\}//'
}

dry_run=0
for arg in "$@"; do
  case "$arg" in
    -h|--help) usage; exit 0 ;;
    -v|--version) echo "sign-firefox.sh ${VERSION}"; exit 0 ;;
    --dry-run) dry_run=1 ;;
    *) echo "Unknown option: ${arg}" >&2; usage >&2; exit 2 ;;
  esac
done

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${repo_root}"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi

missing=()
[[ -n "${WEB_EXT_API_KEY:-}" ]] || missing+=("WEB_EXT_API_KEY")
[[ -n "${WEB_EXT_API_SECRET:-}" ]] || missing+=("WEB_EXT_API_SECRET")
if (( ${#missing[@]} > 0 )); then
  echo "Missing credentials: ${missing[*]}. Set them in the environment or in .env." >&2
  exit 1
fi

cmd=(npx --yes web-ext sign --channel=unlisted --source-dir=extension --artifacts-dir=dist)
if (( dry_run )); then
  echo "[DRY-RUN] Would run: ${cmd[*]}"
  exit 0
fi

mkdir -p dist
"${cmd[@]}"
echo "Signed file(s) in dist/:"
ls -1 dist/*.xpi
