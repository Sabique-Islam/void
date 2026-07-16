#!/usr/bin/env bash
# void/scripts/setup-tools.sh — Interactive security toolchain bootstrap
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VOID_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [[ -t 1 ]] && [[ "${NO_COLOR:-}" != "1" ]]; then
  R="\033[0m" B="\033[1m" D="\033[2m"
  CYN="\033[36m" MAG="\033[35m" GRN="\033[32m" YEL="\033[33m"
else
  R="" B="" D="" CYN="" MAG="" GRN="" YEL=""
fi

banner() {
  echo -e "${CYN}${B}"
  echo "  ██╗   ██╗ ██████╗ ██╗██████╗ "
  echo "  ██║   ██║██╔═══██╗██║██╔══██╗"
  echo "  ██║   ██║██║   ██║██║██║  ██║"
  echo "  ╚██╗ ██╔╝██║   ██║██║██║  ██║"
  echo "   ╚████╔╝ ╚██████╔╝██║██████╔╝"
  echo "    ╚═══╝   ╚═════╝ ╚═╝╚═════╝ "
  echo -e "${R}"
  echo -e "${MAG}  toolchain setup${R} ${D}— install the essentials${R}"
  echo ""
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

# Bash 3.2 (macOS default) has no associative arrays — using a function instead (idk if there's a better way, gonna check later)
essentials_for_category() {
  case "$1" in
    general)   echo "git python3 curl jq tmux" ;;
    recon)     echo "nmap" ;;
    web)       echo "ffuf gobuster sqlmap" ;;
    forensics) echo "exiftool binwalk" ;;
    passwords) echo "hashcat john" ;;
    network)   echo "tcpdump" ;;
    *)         echo "" ;;
  esac
}

is_yes() {
  case "$(echo "$1" | tr '[:upper:]' '[:lower:]')" in
    y|yes) return 0 ;;
    *)     return 1 ;;
  esac
}

install_pkg() {
  local tool="$1"
  local os="$2"
  echo -e "${CYN}→ Installing ${B}${tool}${R}${CYN}...${R}"
  case "$os" in
    macos)
      if command -v brew &>/dev/null; then
        brew install "$tool" 2>/dev/null && return 0
      fi
      ;;
    debian)
      sudo apt-get update -qq && sudo apt-get install -y "$tool" 2>/dev/null && return 0
      ;;
    arch)
      sudo pacman -S --noconfirm "$tool" 2>/dev/null && return 0
      ;;
  esac
  return 1
}

void_cmd() {
  if command -v void &>/dev/null; then void "$@"
  elif [[ -x "$VOID_ROOT/bin/void" ]]; then "$VOID_ROOT/bin/void" "$@"
  else
    (cd "$VOID_ROOT" && go run ./cmd/void "$@")
  fi
}

banner

OS="$(detect_os)"
echo -e "${D}Detected OS: ${OS}${R}\n"

echo -e "${B}Phase 1: Check current toolchain${R}"
void_cmd tools doctor || true
echo ""

echo -e "${B}Phase 2: Install missing essentials${R}"
echo -e "${D}This will attempt to install core tools via your package manager.${R}"
echo -e "${YEL}Go-based tools (nuclei, httpx, subfinder) need: go install ...${R}"
echo ""

read -r -p "$(echo -e "${CYN}Install essential packages? [y/N]${R} ")" confirm
if is_yes "$confirm"; then
  for cat in general recon web forensics passwords network; do
    echo -e "\n${B}${cat}${R}"
    # shellcheck disable=SC2046
    for tool in $(essentials_for_category "$cat"); do
      if void_cmd tools check "$tool" &>/dev/null; then
        echo -e "  ${GRN}✓${R} ${tool} already installed"
      else
        install_pkg "$tool" "$OS" || \
          echo -e "  ${YEL}⚠${R} ${tool} — run: void tools install ${tool}"
      fi
    done
  done
fi

echo ""
echo -e "${B}Phase 3: Go security tools (ProjectDiscovery stack)${R}"
if command -v go &>/dev/null; then
  GO_TOOLS=(
    "github.com/projectdiscovery/httpx/cmd/httpx@latest"
    "github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest"
    "github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest"
    "github.com/ffuf/ffuf/v2@latest"
    "github.com/OJ/gobuster/v3@latest"
  )
  read -r -p "$(echo -e "${CYN}Install ProjectDiscovery tools via go install? [y/N]${R} ")" go_confirm
  if is_yes "$go_confirm"; then
    for pkg in "${GO_TOOLS[@]}"; do
      echo -e "  ${CYN}go install ${pkg}${R}"
      go install -v "$pkg" 2>/dev/null || echo -e "  ${YEL}⚠ failed: ${pkg}${R}"
    done
  fi
else
  echo -e "${YEL}Go not installed — skip ProjectDiscovery tools or: brew install go${R}"
fi

echo ""
echo -e "${GRN}${B}Setup complete!${R}"
echo -e "  ${D}Run:${R} void tools doctor"
echo -e "  ${D}Start learning:${R} void start"
echo ""
