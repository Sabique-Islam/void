#!/usr/bin/env bash
# void/scripts/check-tool.sh — Check if a security tool is installed with install guidance
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VOID_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# ─── Colors ───
if [[ -t 1 ]] && [[ "${NO_COLOR:-}" != "1" ]]; then
  R="\033[0m" B="\033[1m" D="\033[2m"
  RED="\033[31m" GRN="\033[32m" YEL="\033[33m" CYN="\033[36m" MAG="\033[35m"
else
  R="" B="" D="" RED="" GRN="" YEL="" CYN="" MAG=""
fi

box() {
  local title="$1" body="$2"
  local w=58
  echo -e "${CYN}╭$(printf '─%.0s' $(seq 1 $((w-2))))╮${R}"
  echo -e "${CYN}│${R} ${B}${title}${R}$(printf ' %.0s' $(seq 1 $((w - ${#title} - 4))))${CYN}│${R}"
  echo -e "${CYN}$(printf '─%.0s' $(seq 1 $w))${R}"
  while IFS= read -r line; do
    printf "${CYN}│${R} %-${w}s${CYN}│${R}\n" "$line"
  done <<< "$body"
  echo -e "${CYN}╰$(printf '─%.0s' $(seq 1 $((w-2))))╯${R}"
}

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "macos" ;;
    Linux)
      if [[ -f /etc/arch-release ]]; then echo "arch"
      elif grep -qi fedora /etc/os-release 2>/dev/null; then echo "fedora"
      else echo "debian"
      fi ;;
    *) echo "unknown" ;;
  esac
}

usage() {
  echo -e "${B}void check-tool${R} — verify a security CLI tool is installed"
  echo ""
  echo "Usage: $0 <tool-name> [check-command]"
  echo ""
  echo "Examples:"
  echo "  $0 nmap"
  echo "  $0 ffuf 'ffuf -V'"
  echo "  $0 custom-tool 'mytool --version'"
  exit 1
}

[[ $# -lt 1 ]] && usage

TOOL="$1"
CHECK_CMD="${2:-$TOOL --version}"
OS="$(detect_os)"

if eval "$CHECK_CMD" &>/dev/null; then
  VERSION=$(eval "$CHECK_CMD" 2>&1 | head -1)
  echo -e "${GRN}${B} ✓ ${TOOL} is installed${R}"
  echo -e "   ${D}${VERSION}${R}"
  exit 0
fi

# Not installed — install guidance
echo ""
box "MISSING: ${TOOL}" "$(cat <<EOF

This tool is not installed on your system.

Your OS appears to be: ${OS}

Common install commands:
EOF
)"

case "$TOOL" in
  nmap)
    echo -e "  ${GRN}macos:${R}   brew install nmap"
    echo -e "  ${GRN}debian:${R} sudo apt install nmap"
    ;;
  ffuf|gobuster|nuclei|subfinder|httpx|katana|dalfox)
    echo -e "  ${GRN}go:${R}     go install github.com/projectdiscovery/${TOOL}@latest"
    echo -e "  ${GRN}macos:${R}   brew install ${TOOL} 2>/dev/null || echo 'try go install'"
    ;;
  sqlmap|mitmproxy|pwntools|volatility3|impacket)
    echo -e "  ${GRN}pip:${R}    pip install ${TOOL}"
    ;;
  hashcat|john|hydra|wireshark|binwalk|exiftool|steghide|gdb|radare2)
    echo -e "  ${GRN}macos:${R}   brew install ${TOOL}"
    echo -e "  ${GRN}debian:${R} sudo apt install ${TOOL}"
    ;;
  sherlock)
    echo -e "  ${GRN}pip:${R}    pip install sherlock-project"
    ;;
  *)
    echo -e "  ${YEL}?${R}       void tools install ${TOOL}"
    echo -e "  ${YEL}?${R}       void resources search ${TOOL}"
    ;;
esac

echo ""
echo -e "${D}  After installing, verify with:${R}"
echo -e "  ${B}void tools check ${TOOL}${R}"
echo -e "  ${B}$0 ${TOOL}${R}"
echo ""

# Offer void CLI if available
if command -v void &>/dev/null; then
  void tools install "$TOOL" 2>/dev/null || true
elif [[ -x "$VOID_ROOT/bin/void" ]]; then
  "$VOID_ROOT/bin/void" tools install "$TOOL" 2>/dev/null || true
fi

exit 1
