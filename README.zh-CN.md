<p align="center">
  <img src="assets/logo.svg" width="80" height="80" alt="MCP & Skills Inspector Logo" />
</p>

<h1 align="center">MCP &amp; Skills Inspector for Antigravity</h1>

<p align="center">
  <a href="README.md">English</a> | <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  一款适用于 Antigravity 的交互式 MCP App 插件：在左侧边栏或右侧辅助面板中，一站式查看已连接的 MCP 服务、工具参数 Schema、已安装的 Skills（支持预览 <code>SKILL.md</code> 原文）以及 Plugins 状态。
</p>

---

## 核心特性

- **MCP 服务与工具参数检视**：自动聚合全局 `~/.gemini/config/mcp_config.json`、插件 `mcp_config.json` 以及运行态已同步工具目录 `~/.gemini/antigravity/mcp/`。支持按状态筛选（`已连接` / `未同步` / `已禁用`）、关键字搜索，并展开查看每个工具的描述与必填/选填参数。
- **四源 Skills 浏览与原文预览**：自动扫描 `~/.gemini/config/skills/`、`~/.agents/skills/`、`~/.gemini/config/plugins/*/skills/` 与 Antigravity 内置 Skills 目录，点击即可弹窗阅读完整 `SKILL.md`。
- **Plugins 总览**：展示 `~/.gemini/config/plugins/` 下所有插件的启用状态、版本、描述及包含的 MCP / Skill 数量。
- **自动密钥脱敏**：所有 `headers`、`env` 及命令行 `--header` / `-H` 中的认证凭据在返回前都会自动打码，避免 Token 泄露。
- **自适应主题的单文件前端**：基于 `@modelcontextprotocol/ext-apps` 打包为自包含 HTML（`ui/dist/app.html`），自动跟随 Antigravity 浅色/深色主题。
- **纯只读、零额外 Token 消耗**：专注于检视与检索，不会向对话窗口发送额外消息。

---

## 效果预览

### 侧边栏面板：MCP 服务与工具总览
![MCP Overview](docs/images/mcp-overview.jpg)

<!-- 可选：补充 Skills 预览截图后保存为 docs/images/skills-viewer.png 并取消注释
### Skills 浏览与 `SKILL.md` 预览
![Skills Viewer](docs/images/skills-viewer.png)
-->

---

## 安装方法

### 一键安装 / 更新（推荐）

在终端中执行下面这一行命令即可完成安装或更新（支持 macOS / Linux，若系统缺少 `mcp` 依赖会自动创建插件独立 `.venv` 虚拟环境，不污染全局环境）：

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/install.sh | bash
```

### 一键卸载

```bash
curl -fsSL https://raw.githubusercontent.com/coderclsld/antigravity-mcp-skills-inspector/main/uninstall.sh | bash
```

### 环境要求与手动安装

- **Antigravity**（桌面端 App 或 IDE）
- **Python 3.10+**（已安装 `mcp>=1.10.0` 或 [`uv`](https://docs.astral.sh/uv/)；使用上方一键脚本时会自动处理依赖）

如需手动克隆安装：

```bash
git clone https://github.com/coderclsld/antigravity-mcp-skills-inspector.git \
  ~/.gemini/config/plugins/mcp-skills-inspector
```

Antigravity 会自动发现 `~/.gemini/config/plugins/` 下的插件，无需修改其他配置。

如果你的 `mcp` 库安装在独立的 Python 虚拟环境中（不在默认 `PATH` 下且未使用 `.venv`），可以在 `mcp_config.json` 中通过 `MCP_INSPECTOR_PYTHON` 指定解释器路径：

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

## 使用方式

安装完成后，可通过以下任意方式打开：

1. **左侧边栏（全屏视图）**：点击 Antigravity 左侧边栏中的 **MCP & Skills**。
2. **右侧边栏（侧边面板）**：点击右侧边栏的 **`+`** 菜单，选择 **MCP & Skills**。
3. **对话触发（配套 Skill）**：直接在对话中提问，例如“查看当前已经连接的 MCP 服务和工具列表”或“打开 MCP & Skills 面板”。

> **提示**：如需重启或重连某个 MCP 服务，建议直接使用 Antigravity 左侧边栏的 **Skills & Customizations** 管理页（Antigravity IDE 中位于右上角 **`...` > MCP Servers**），无需消耗额外对话 token。

---

## 二次开发

仓库中已预编译好 `ui/dist/app.html`，普通用户安装插件无需 Node.js 环境。

如果你修改了前端源码（`ui/src/app.ts` 或 `ui/template.html`），可按如下步骤重新打包：

```bash
cd ui
npm install
npm run build
```

打包脚本会通过 `esbuild` 生成符合 MCP App CSP 规范的单文件 `ui/dist/app.html`。

---

## 安全与隐私说明

- **纯只读操作**：不会修改 `config.json`、`mcp_config.json` 或任何 Skill 文件。
- **凭据脱敏**：自动对请求头、环境变量中的密钥执行打码处理。
- **路径越权校验**：`app_read_skill` 工具会校验真实解析路径，仅允许读取四大标准 Skills 目录下的 `SKILL.md` 文件。

---

## 开源协议

[MIT](LICENSE)
