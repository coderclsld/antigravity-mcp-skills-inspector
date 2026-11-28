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

- **Zero Runtime Dependencies**: Ships as a single prebuilt static Go binary with the HTML UI embedded (`go:embed`) — **no Python, no Node.js, no `pip`/`venv` required**.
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

Run in your terminal (macOS Apple Silicon / Intel & Linux x86_64 / arm64). Downloads the prebuilt static Go binary into `~/.gemini/config/plugins/mcp-skills-inspector` with zero Python or Node.js dependencies:

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/install.sh | bash
```

### Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/uninstall.sh | bash
```

### Manual / Build from Source

- **Antigravity** (Desktop App or IDE)
- **Go 1.24+** (only needed if building from source instead of using `install.sh`)

```bash
git clone https://github.com/coderclsld/antigravity-mcp-skills-inspector.git \
  ~/.gemini/config/plugins/mcp-skills-inspector
cd ~/.gemini/config/plugins/mcp-skills-inspector
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/mcp-skills-inspector .
```

Antigravity automatically discovers plugins placed under `~/.gemini/config/plugins/` — no manual config editing required.

---

## Usage

Once installed and discovered:

1. **Left Sidebar (Full-Page View)**: Click **MCP & Skills** in Antigravity's left sidebar.
2. **Side Pane (`+` Menu)**: Click **`+`** in the auxiliary side pane and choose **MCP & Skills**.
3. **Chat Prompt (Companion Skill)**: Ask the agent in chat, e.g. *"What MCP servers are connected?"* or *"Open MCP & Skills Inspector"*.

> **Tip**: To restart or reconnect an MCP server without consuming tokens, use Antigravity's built-in **Skills & Customizations** panel in the left sidebar (or **Additional Options (`...`) > MCP Servers** in Antigravity IDE).

---

## Development

The UI bundle (`ui/dist/app.html`) is pre-built and embedded directly into the Go binary via `//go:embed ui/dist/app.html`.

If you modify the frontend (`ui/src/app.ts` or `ui/template.html`) or backend (`main.go`):

```bash
cd ui && npm install && npm run build && cd ..
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/mcp-skills-inspector .
```

For fast UI iteration without rebuilding the Go binary, set `INSPECTOR_APP_HTML=/path/to/ui/dist/app.html` in the environment.

---

## Security & Privacy

- **Read-Only**: Never modifies `config.json`, `mcp_config.json`, or any Skill files.
- **Credential Masking**: Masks Bearer/Basic/API key headers and environment variables (retaining only the scheme prefix and short prefix/suffix).
- **Path Validation**: `app_read_skill` resolves symlinks and strictly restricts reads to `SKILL.md` files inside the four standard Antigravity skill directories.

---

## License

[MIT](LICENSE)
