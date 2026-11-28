#!/usr/bin/env bash
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PLUGIN_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ -n "${MCP_INSPECTOR_PYTHON:-}" ]; then
  exec "$MCP_INSPECTOR_PYTHON" "$SCRIPT_DIR/server.py"
elif [ -x "$PLUGIN_ROOT/.venv/bin/python3" ] && "$PLUGIN_ROOT/.venv/bin/python3" -c "import mcp" >/dev/null 2>&1; then
  exec "$PLUGIN_ROOT/.venv/bin/python3" "$SCRIPT_DIR/server.py"
elif command -v python3 >/dev/null 2>&1 && python3 -c "import mcp" >/dev/null 2>&1; then
  exec python3 "$SCRIPT_DIR/server.py"
elif command -v uv >/dev/null 2>&1; then
  exec uv run --quiet --with "mcp>=1.10.0" python3 "$SCRIPT_DIR/server.py"
else
  echo "mcp-skills-inspector: Python 3 with 'mcp' package (or 'uv') is required. Re-run install.sh or install via: pip install 'mcp>=1.10.0'" >&2
  exit 1
fi
