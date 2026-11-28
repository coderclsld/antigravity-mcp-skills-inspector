#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/coderclsld/antigravity-mcp-skills-inspector"
INSTALL_DIR="${HOME}/.gemini/config/plugins/mcp-skills-inspector"

echo "Installing MCP & Skills Inspector for Antigravity..."
mkdir -p "$(dirname "$INSTALL_DIR")"

if [ -d "$INSTALL_DIR/.git" ]; then
  echo "Existing git install detected. Updating $INSTALL_DIR..."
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

chmod +x "$INSTALL_DIR/bin/run.sh" "$INSTALL_DIR/bin/server.py"

if command -v python3 >/dev/null 2>&1 && python3 -c "import mcp" >/dev/null 2>&1; then
  echo "Using system python3 with mcp already installed."
elif command -v uv >/dev/null 2>&1; then
  echo "Using uv runtime for mcp dependencies."
elif command -v python3 >/dev/null 2>&1; then
  echo "Creating isolated virtualenv at $INSTALL_DIR/.venv and installing mcp>=1.10.0..."
  python3 -m venv "$INSTALL_DIR/.venv"
  "$INSTALL_DIR/.venv/bin/pip" install --quiet --upgrade "mcp>=1.10.0"
else
  echo "Error: Python 3.10+ (or 'uv') is required to run mcp-skills-inspector." >&2
  echo "Please install Python 3 or uv and re-run this script." >&2
  exit 1
fi

echo ""
echo "Installed successfully to: $INSTALL_DIR"
echo "Open Antigravity and launch 'MCP & Skills' from:"
echo "  - Left sidebar (Full-page view)"
echo "  - Side pane '+' menu (Auxiliary panel)"
echo "  - Or ask in chat: 'What MCP servers are connected?'"
