#!/usr/bin/env bash
# void/scripts/web-recon.sh — Quick web recon wrapper
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <url>"
  echo "   or: void ctf web headers <url>"
  exit 1
fi

URL="$1"
[[ "$URL" != http* ]] && URL="https://$URL"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VOID_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

run_void() {
  if [[ -x "$VOID_ROOT/bin/void" ]]; then "$VOID_ROOT/bin/void" "$@"
  elif command -v void &>/dev/null; then void "$@"
  else go run "$VOID_ROOT/cmd/void/main.go" "$@"; fi
}

echo "=== Headers ==="
run_void ctf web headers "$URL"

echo ""
echo "=== Cookies ==="
run_void ctf web cookies "$URL"

for tool in whatweb nikto nuclei; do
  if command -v "$tool" &>/dev/null; then
    echo ""
    echo "=== $tool ==="
    case "$tool" in
      whatweb) whatweb -a 1 "$URL" 2>/dev/null | head -20 ;;
      nikto)   nikto -h "$URL" 2>/dev/null | head -30 ;;
      nuclei)  nuclei -u "$URL" -silent 2>/dev/null | head -20 ;;
    esac
  else
    echo "(skip $tool — void tools install $tool)"
  fi
done
