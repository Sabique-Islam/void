#!/usr/bin/env bash
# void/scripts/ctf-decode.sh — Multi-format CTF string decoder
set -euo pipefail

if [[ -t 1 ]] && [[ "${NO_COLOR:-}" != "1" ]]; then
  R="\033[0m" B="\033[1m" CYN="\033[36m" GRN="\033[32m" YEL="\033[33m" D="\033[2m"
else
  R="" B="" CYN="" GRN="" YEL="" D=""
fi

usage() {
  echo -e "${B}void ctf-decode${R} — try common CTF decodings"
  echo "Usage: $0 <string>"
  echo "   or: void ctf decode <string>"
  exit 1
}

[[ $# -lt 1 ]] && usage

INPUT="$1"

echo -e "${CYN}${B}╭──────────────────────────────────────────────────────────╮${R}"
echo -e "${CYN}${B}│  VOID CTF DECODER                                        │${R}"
echo -e "${CYN}╰──────────────────────────────────────────────────────────╯${R}"
echo -e "${D}Input:${R} $INPUT"
echo ""

# Prefer void CLI if built
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VOID_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
if [[ -x "$VOID_ROOT/bin/void" ]]; then
  exec "$VOID_ROOT/bin/void" ctf decode "$INPUT"
fi
if command -v void &>/dev/null; then
  exec void ctf decode "$INPUT"
fi

# Fallback: python one-liner decoders
python3 - "$INPUT" <<'PY'
import sys, base64, binascii, codecs, urllib.parse

s = sys.argv[1]
print("Attempts:")

for name, fn in [
    ("base64", lambda x: base64.b64decode(x + "==")),
    ("base64 url", lambda x: base64.urlsafe_b64decode(x + "==")),
    ("hex", lambda x: binascii.unhexlify(x.replace(" ", ""))),
]:
    try:
        out = fn(s)
        if out and all(32 <= b < 127 or b in (10, 13, 9) for b in out):
            print(f"  ✓ {name}: {out.decode()!r}")
    except Exception:
        pass

for rot in range(1, 26):
    out = codecs.encode(s, "rot_" + str(rot))
    if any(w in out.lower() for w in ("flag", "the", "ctf", "hello")):
        print(f"  ? ROT{rot}: {out!r}")

if "%" in s:
    print(f"  ✓ url: {urllib.parse.unquote(s)!r}")
PY

echo ""
echo -e "${D}Tip: install void CLI for more formats — make build${R}"
