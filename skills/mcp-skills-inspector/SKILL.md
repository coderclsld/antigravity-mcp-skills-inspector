---
name: mcp-skills-inspector
description: Inspect connected MCP servers, MCP tools, installed Skills, and Antigravity plugins. Use when the user asks what MCP servers are connected, wants to see MCP tools or status, or wants to browse installed Skills and plugins.
---

# MCP & Skills Inspector

When the user asks to view, list, or inspect connected MCP servers, their tools, installed Skills, or plugins:

1. Call the `open_inspector` tool from the `mcp-skills-inspector_inspector` MCP server.
   - Pass `tab="mcp"` (default) for MCP server queries, `tab="skills"` for Skill queries, or `tab="plugins"` for plugin queries.
   - Pass `query` if the user wants to filter by a keyword.
2. Calling `open_inspector` opens the interactive **MCP & Skills** UI in the side pane (or updates it if already open).
3. In your reply, briefly summarize the connected MCP servers, tool counts, and Skills count returned by `open_inspector` (never leak or guess credentials; the tool already masks secrets).
