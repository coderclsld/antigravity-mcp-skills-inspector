<p align="center">
  <img src="assets/logo.svg" width="80" height="80" alt="MCP & Skills Inspector Logo" />
</p>

<h1 align="center">MCP &amp; Skills Inspector for Antigravity</h1>

<p align="center">
  <a href="README.md">English</a> | <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  An interactive Antigravity MCP App plugin to inspect connected MCP servers, tool schemas, installed Skills (with full <code>SKILL.md</code> preview), and plugins from the sidebar or side pane.
</p>

---

## Features

- **MCP Servers & Tool Schemas**: Aggregates servers configured in `~/.gemini/config/mcp_config.json`, plugin `mcp_config.json` files, and runtime-synced schemas under `~/.gemini/antigravity/mcp/`. Filter by status (`Connected`, `Configured`, `Disabled`), inspect transport/endpoints, and expand any server to view its tools and required/optional parameters.
- **4-Source Skills Browser**: Scans `~/.gemini/config/skills/`, `~/.agents/skills/`, `~/.gemini/config/plugins/*/skills/`, and Antigravity built-in skills. Click any Skill card to preview its `SKILL.md` content in a modal.
- **Plugins Overview**: Lists installed plugins under `~/.gemini/config/plugins/` with enabled/disabled state, version, description, and bundled MCP/Skill counts.
- **Automatic Secret Masking**: Automatically masks `headers`, `env`, and `--header` / `-H` CLI token values before returning data to the UI or model.
- **Theme-Aware Single-File UI**: Built with `@modelcontextprotocol/ext-apps` into a self-contained HTML bundle (`ui/dist/app.html`) that adapts to Antigravity's light and dark themes.
- **Read-Only & Lightweight**: Pure inspection tool with zero extra chat messages or token burn.

---

## Screenshots

### Side Pane: MCP Servers & Tool Overview
![MCP Overview](docs/images/mcp-overview.jpg)

<!-- Optional: add a Skills preview screenshot as docs/images/skills-viewer.png
### Skills Browser & `SKILL.md` Preview
![Skills Viewer](docs/images/skills-viewer.png)
-->

---

## Installation

### One-Line Install (Recommended)

Run in your terminal (works on macOS and Linux; automatically clones/updates into `~/.gemini/config/plugins/mcp-skills-inspector` and sets up an isolated `.venv` for `mcp` if needed):

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/install.sh | bash
```

### Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/uninstall.sh | bash
```

### Prerequisites & Manual Install

- **Antigravity** (Desktop App or IDE)
- **Python 3.10+** (with `mcp>=1.10.0`, or [`uv`](https://docs.astral.sh/uv/); `install.sh` handles this automatically)

If you prefer manual installation:

```bash
git clone https://github.com/coderclsld/antigravity-mcp-skills-inspector.git \
  ~/.gemini/config/plugins/mcp-skills-inspector
```

Antigravity automatically discovers plugins placed under `~/.gemini/config/plugins/` — no manual config editing required.

If your `mcp` package lives in a custom Python virtual environment (not on the default `PATH` and not using `.venv`), you can point `MCP_INSPECTOR_PYTHON` to that interpreter in `mcp_config.json`:

```json
{
  "mcpServers": {
    "inspector": {
      "command": "bash",
      "args": ["${PLUGIN_ROOT}/bin/run.sh"],
      "env": {
        "MCP_INSPECTOR_PYTHON": "/path/to/your/venv/bin/python3"
      }
    }
  }
}
```

---

## Usage

Once installed and discovered:

1. **Left Sidebar (Full-Page View)**: Click **MCP & Skills** in Antigravity's left sidebar.
2. **Side Pane (`+` Menu)**: Click **`+`** in the auxiliary side pane and choose **MCP & Skills**.
3. **Chat Prompt (Companion Skill)**: Ask the agent in chat, e.g. *"What MCP servers are connected?"* or *"Open MCP & Skills Inspector"*.

> **Tip**: To restart or reconnect an MCP server without consuming tokens, use Antigravity's built-in **Skills & Customizations** panel in the left sidebar (or **Additional Options (`...`) > MCP Servers** in Antigravity IDE).

---

## Development

The UI bundle (`ui/dist/app.html`) is pre-built and checked into the repository so users do not need Node.js to install the plugin.

If you want to modify the frontend (`ui/src/app.ts` or `ui/template.html`):

```bash
cd ui
npm install
npm run build
```

This bundles everything into a single CSP-compliant `ui/dist/app.html` using `esbuild`.

---

## Security & Privacy

- **Read-Only**: Never modifies `config.json`, `mcp_config.json`, or any Skill files.
- **Credential Masking**: Masks Bearer/Basic/API key headers and environment variables (retaining only the scheme prefix and short prefix/suffix).
- **Path Validation**: `app_read_skill` resolves symlinks and strictly restricts reads to `SKILL.md` files inside the four standard Antigravity skill directories.

---

## License

[MIT](LICENSE)
