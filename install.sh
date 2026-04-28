#!/usr/bin/env bash
# Valpero CLI installer
# Usage: curl -sSL https://valpero.com/cli/install.sh | bash
set -euo pipefail

RED='\033[0;31m'; GREEN='\033[0;32m'; CYAN='\033[0;36m'; NC='\033[0m'
info()    { echo -e "${CYAN}[valpero]${NC} $*"; }
success() { echo -e "${GREEN}[valpero]${NC} $*"; }
error()   { echo -e "${RED}[valpero] ERROR:${NC} $*" >&2; exit 1; }

BASE_URL="https://valpero.com/static/cli"
INSTALL_DIR="/usr/local/bin"
BIN="valpero"

# ── Detect OS / arch ─────────────────────────────────────────────────────────
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) error "Unsupported architecture: $ARCH" ;;
esac

case "$OS" in
  linux|darwin) ;;
  *) error "Unsupported OS: $OS. Download manually from https://valpero.com/cli" ;;
esac

FILENAME="${BIN}-${OS}-${ARCH}"
URL="${BASE_URL}/${FILENAME}"
SUMS_URL="${BASE_URL}/SHA256SUMS"

info "Detected: ${OS}/${ARCH}"
info "Downloading ${URL} ..."

TMP="$(mktemp)"
TMP_SUMS="$(mktemp)"

fetch() {
  if command -v curl &>/dev/null; then curl -fsSL "$1" -o "$2"
  elif command -v wget &>/dev/null; then wget -qO "$2" "$1"
  else error "curl or wget is required"
  fi
}

fetch "$URL" "$TMP"

# ── Verify SHA256 checksum (M-1) ──────────────────────────────────────────────
# A CDN compromise or DNS hijack could otherwise replace the binary
# silently. We download SHA256SUMS separately and compare. If missing
# (initial rollout window before the file is published), warn-and-continue;
# once published, every install enforces it. macOS uses `shasum -a 256`,
# Linux uses `sha256sum` — handle both.
sha256_of() {
  if command -v sha256sum &>/dev/null; then sha256sum "$1" | awk '{print $1}'
  elif command -v shasum &>/dev/null;  then shasum -a 256 "$1" | awk '{print $1}'
  else echo ""
  fi
}

if fetch "$SUMS_URL" "$TMP_SUMS" 2>/dev/null; then
  EXPECTED_SHA="$(grep " ${FILENAME}\$" "$TMP_SUMS" | awk '{print $1}')"
  if [ -z "$EXPECTED_SHA" ]; then
    rm -f "$TMP" "$TMP_SUMS"
    error "SHA256SUMS does not contain an entry for ${FILENAME}"
  fi
  ACTUAL_SHA="$(sha256_of "$TMP")"
  if [ -z "$ACTUAL_SHA" ]; then
    rm -f "$TMP" "$TMP_SUMS"
    error "Cannot compute sha256 (need sha256sum or shasum)"
  fi
  if [ "$EXPECTED_SHA" != "$ACTUAL_SHA" ]; then
    rm -f "$TMP" "$TMP_SUMS"
    error "SHA256 mismatch! Expected ${EXPECTED_SHA}, got ${ACTUAL_SHA}. Refusing to install."
  fi
  success "Checksum verified (sha256 ok)"
else
  echo "[valpero] WARN: SHA256SUMS not available — skipping integrity check"
fi
rm -f "$TMP_SUMS"

chmod +x "$TMP"

# ── Install ───────────────────────────────────────────────────────────────────
if [ -w "$INSTALL_DIR" ]; then
  mv "$TMP" "${INSTALL_DIR}/${BIN}"
else
  info "Installing to ${INSTALL_DIR} (sudo required) ..."
  sudo mv "$TMP" "${INSTALL_DIR}/${BIN}"
fi

success "Installed to ${INSTALL_DIR}/${BIN}"
echo ""
echo "  Get started:"
echo "    valpero check https://yoursite.com"
echo "    valpero login --token=val_key_xxx"
echo "    valpero monitors"
echo ""
echo "  Get your API key at https://valpero.com/dashboard/api"
echo ""
