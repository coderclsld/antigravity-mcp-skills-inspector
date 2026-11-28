#!/usr/bin/env bash
set -euo pipefail

REPO="coderclsld/antigravity-mcp-skills-inspector"
REPO_URL="https://github.com/${REPO}"
INSTALL_DIR="${HOME}/.gemini/config/plugins/mcp-skills-inspector"

OS_RAW="$(uname -s)"
ARCH_RAW="$(uname -m)"

case "$OS_RAW" in
  Darwin) OS="darwin" ;;
  Linux)  OS="linux" ;;
  *)
    echo "Unsupported OS: $OS_RAW (supported: macOS, Linux)" >&2
    exit 1
    ;;
esac

case "$ARCH_RAW" in
  arm64|aarch64) ARCH="arm64" ;;
  x86_64|amd64)  ARCH="amd64" ;;
  *)
    echo "Unsupported architecture: $ARCH_RAW (supported: arm64, x86_64)" >&2
    exit 1
    ;;
esac

BIN_NAME="mcp-skills-inspector-${OS}-${ARCH}"
BIN_URL="${REPO_URL}/releases/latest/download/${BIN_NAME}"

echo "Installing MCP & Skills Inspector (${OS}/${ARCH})..."
mkdir -p "$(dirname "$INSTALL_DIR")"

if [ -d "$INSTALL_DIR/.git" ]; then
  echo "Updating existing installation at $INSTALL_DIR..."
  git -C "$INSTALL_DIR" pull --ff-only
elif command -v git >/dev/null 2>&1; then
  if [ -e "$INSTALL_DIR" ]; then
    BACKUP="${INSTALL_DIR}.bak.$(date +%Y%m%d%H%M%S)"
    echo "Backing up existing directory to $BACKUP..."
    mv "$INSTALL_DIR" "$BACKUP"
  fi
  git clone --depth 1 "${REPO_URL}.git" "$INSTALL_DIR"
else
  if [ -e "$INSTALL_DIR" ]; then
    BACKUP="${INSTALL_DIR}.bak.$(date +%Y%m%d%H%M%S)"
    echo "Backing up existing directory to $BACKUP..."
    mv "$INSTALL_DIR" "$BACKUP"
  fi
  TMP_DIR="$(mktemp -d)"
  trap 'rm -rf "$TMP_DIR"' EXIT
  curl -fsSL "${REPO_URL}/archive/refs/heads/main.tar.gz" | tar -xz -C "$TMP_DIR"
  mv "$TMP_DIR"/antigravity-mcp-skills-inspector-* "$INSTALL_DIR"
fi

mkdir -p "$INSTALL_DIR/bin"
TARGET_BIN="$INSTALL_DIR/bin/mcp-skills-inspector"
TMP_BIN="${TARGET_BIN}.tmp"

echo "Downloading prebuilt binary: $BIN_URL"
if curl -fsSL "$BIN_URL" -o "$TMP_BIN"; then
  mv "$TMP_BIN" "$TARGET_BIN"
  chmod +x "$TARGET_BIN"
elif command -v go >/dev/null 2>&1; then
  rm -f "$TMP_BIN"
  echo "Prebuilt binary not available yet; building from source with Go..."
  (cd "$INSTALL_DIR" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$TARGET_BIN" .)
  chmod +x "$TARGET_BIN"
else
  rm -f "$TMP_BIN"
  echo "Error: failed to download binary from $BIN_URL and 'go' is not installed locally." >&2
  exit 1
fi

echo ""
echo "Installed successfully (zero runtime dependencies) to: $INSTALL_DIR"
echo "Open Antigravity and launch 'MCP & Skills' from:"
echo "  - Left sidebar (Full-page view)"
echo "  - Side pane '+' menu (Auxiliary panel)"
echo "  - Or ask in chat: 'What MCP servers are connected?'"
