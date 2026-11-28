# GitHub 发布与图片接入指南

本指南帮助你安全、规范地将 `antigravity-mcp-skills-inspector` 发布到 GitHub，并在双语 README 中接入高质量截图。

---

## 第 1 步：截图脱敏与图片接入

### 1.1 重要隐私提醒（必读）

> [!WARNING]
> **切勿直接上传包含公司内网域名、内网 IP 或真实 Token 的截图！**
> 例如面板中若出现类似内网地址（如 `testdev.xxx.com`、局域网 IP `192.168.x.x`）或私人项目名称，上传到公开 GitHub 仓库前务必先处理：
> - **方案 A（推荐）**：截图前在搜索框过滤只展示通用开源 MCP（如 `context7`），或临时只保留脱敏演示配置截图；
> - **方案 B**：使用 macOS 自带「预览」或截图工具对敏感域名、IP、对话历史侧边栏进行马赛克/裁剪（只截取插件主体区域，不要把左侧私人会话列表截进去）。

### 1.2 推荐截图清单与命名

建议截取 **2～3 张**清晰图片，统一保存到仓库的 `docs/images/` 目录：

| 建议文件名 | 展示内容 | 建议尺寸 / 格式 |
| :--- | :--- | :--- |
| `docs/images/mcp-overview.png` | MCP Servers 列表页（含顶部统计徽章 + 展开某一个服务的工具参数视图） | 宽度 1200～1600px，PNG 或 WebP |
| `docs/images/skills-viewer.png` | Skills 列表页 + 点击后打开的 `SKILL.md` 预览弹窗 | 宽度 1200～1600px，PNG 或 WebP |
| `docs/images/side-pane.png`（可选） | 在右侧边栏 `+ > MCP & Skills` 打开的紧凑面板效果 | 宽度 800～1000px，PNG 或 WebP |

### 1.3 如何在 README 中引用图片

`README.md` 和 `README.zh-CN.md` 已经预先写好了相对路径引用：

```markdown
![MCP Overview](docs/images/mcp-overview.png)
![Skills Viewer](docs/images/skills-viewer.png)
```

- 只要你把图片文件按上述文件名放进 `docs/images/`，推送到 GitHub 后就会自动渲染。
- 如果你想调整图片宽度、居中显示或增加第 3 张图，可以使用标准 HTML 标签（GitHub 原生支持）：

```html
<p align="center">
  <img src="docs/images/mcp-overview.png" width="90%" alt="MCP Overview" />
</p>
```

- 如需使用动画演示（GIF / WebP），推荐用 macOS `QuickTime` 或 `Kap` 录制 5～10 秒操作流程，控制体积在 **5 MB 以内**，同样放到 `docs/images/` 引用即可。

---

## 第 2 步：确认仓库信息

以下 4 个文件中的仓库地址与版权作者已配置为 `coderclsld`（如需修改可直接编辑）：

1. [plugin.json](../plugin.json)
2. [README.md](../README.md) & [README.zh-CN.md](../README.zh-CN.md)
3. [LICENSE](../LICENSE)

---

## 第 3 步：发布前安全与完整性自检

在项目根目录运行以下命令，确认没有残留本机绝对路径、依赖缓存或敏感信息：

```bash
cd ~/.gemini/antigravity/scratch/antigravity-mcp-skills-inspector

# 1. 检查是否残留本机用户名路径（应无输出）
grep -rn "/Users/" . || echo "OK: no hardcoded user path"

# 2. 确认没有把 node_modules 或 .DS_Store 纳入追踪
ls -la ui/

# 3. 验证脚本与 Python 语法
bash -n bin/run.sh && python3 -m py_compile bin/server.py && echo "Syntax OK"
```

---

## 第 4 步：初始化 Git 并推送到 GitHub

### 方式 A：使用 GitHub CLI（`gh`，最快捷）

```bash
cd ~/.gemini/antigravity/scratch/antigravity-mcp-skills-inspector
git init
git add .
git commit -m "feat: initial release of Antigravity MCP & Skills Inspector"

# 创建公开仓库并推送（交互确认或直接执行）
gh repo create antigravity-mcp-skills-inspector --public --source=. --remote=origin --push
```

### 方式 B：在 GitHub 网页手动建仓后推送

1. 打开 https://github.com/new 创建一个空仓库（例如 `antigravity-mcp-skills-inspector`），**不要**勾选初始化 README / License（我们本地已经建好了）。
2. 在本地执行：

```bash
cd ~/.gemini/antigravity/scratch/antigravity-mcp-skills-inspector
git init
git branch -M main
git add .
git commit -m "feat: initial release of Antigravity MCP & Skills Inspector"
git remote add origin https://github.com/coderclsld/antigravity-mcp-skills-inspector.git
git push -u origin main
```

---

## 第 5 步：打版本 Tag 与分享

打一个语义化版本标签，方便其他人锁定版本或你在 GitHub Releases 中发布更新日志：

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

### 其他用户如何接入你的插件

把你仓库 README 中的这行命令分享出去即可（用户无需 Node.js，只要有 Python 3 + `mcp` 或 `uv`）：

```bash
git clone https://github.com/coderclsld/antigravity-mcp-skills-inspector.git \
  ~/.gemini/config/plugins/mcp-skills-inspector
```
