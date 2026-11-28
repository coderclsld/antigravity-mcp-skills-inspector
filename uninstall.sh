#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${HOME}/.gemini/config/plugins/mcp-skills-inspector"

if [ -d "$INSTALL_DIR" ] || [ -L "$INSTALL_DIR" ]; then
  rm -rf "$INSTALL_DIR"
  echo "Uninstalled MCP & Skills Inspector from $INSTALL_DIR."
else
  echo "MCP & Skills Inspector is not installed at $INSTALL_DIR."
fi
