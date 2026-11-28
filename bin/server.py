#!/usr/bin/env python3
"""Antigravity MCP & Skills Inspector MCP App server."""

from __future__ import annotations

import json
import os
import re
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

from mcp.server.fastmcp import FastMCP

APP_URI = "ui://mcp-skills-inspector/app.html"
MAX_SKILL_BYTES = 100 * 1024

HOME = Path.home()
CONFIG_DIR = HOME / ".gemini" / "config"
ANTIGRAVITY_DIR = HOME / ".gemini" / "antigravity"
AGENTS_SKILLS_DIR = HOME / ".agents" / "skills"
PLUGINS_DIR = CONFIG_DIR / "plugins"
SYNCED_MCP_DIR = ANTIGRAVITY_DIR / "mcp"
BUILTIN_SKILLS_DIR = ANTIGRAVITY_DIR / "builtin" / "skills"

PLUGIN_ROOT = Path(__file__).resolve().parent.parent
UI_HTML_PATH = PLUGIN_ROOT / "ui" / "dist" / "app.html"

ALLOWED_SKILL_ROOTS = [
    (CONFIG_DIR / "skills").resolve(),
    AGENTS_SKILLS_DIR.resolve(),
    PLUGINS_DIR.resolve(),
    BUILTIN_SKILLS_DIR.resolve(),
]

mcp = FastMCP("mcp-skills-inspector")


def _read_json(path: Path) -> dict[str, Any]:
    """Read a JSON/JSONC-like file safely, returning {} on failure."""
    if not path.is_file():
        return {}
    try:
        raw = path.read_text(encoding="utf-8")
        return json.loads(raw)
    except Exception:
        # Fallback: strip trailing commas and // line comments for JSONC plugin.json
        try:
            raw = path.read_text(encoding="utf-8")
            no_comments = re.sub(r"^\s*//.*$", "", raw, flags=re.MULTILINE)
            no_trailing = re.sub(r",(\s*[}\]])", r"\1", no_comments)
            return json.loads(no_trailing)
        except Exception:
            return {}


def _mask_token(value: str) -> str:
    """Mask secret tokens while keeping auth scheme prefixes readable."""
    text = value.strip()
    if not text:
        return "***"
    scheme_match = re.match(r"^(Bearer|Basic|Token|ApiKey)\s+(.+)$", text, flags=re.IGNORECASE)
    if scheme_match:
        scheme = scheme_match.group(1)
        secret = scheme_match.group(2).strip()
        return f"{scheme} {_mask_core(secret)}"
    return _mask_core(text)


def _mask_core(secret: str) -> str:
    if len(secret) <= 10:
        return "***"
    return f"{secret[:4]}...{secret[-4:]}"


def _mask_headers(headers: Any) -> dict[str, str]:
    if not isinstance(headers, dict):
        return {}
    return {str(k): _mask_token(str(v)) for k, v in headers.items()}


def _mask_args(args: Any) -> list[str]:
    if not isinstance(args, list):
        return []
    masked: list[str] = []
    i = 0
    while i < len(args):
        arg = str(args[i])
        if arg in ("--header", "-H") and i + 1 < len(args):
            masked.append(arg)
            masked.append(_mask_header_kv(str(args[i + 1])))
            i += 2
            continue
        if arg.startswith("--header="):
            _, val = arg.split("=", 1)
            masked.append(f"--header={_mask_header_kv(val)}")
            i += 1
            continue
        masked.append(arg)
        i += 1
    return masked


def _mask_header_kv(raw_header: str) -> str:
    if ":" in raw_header:
        key, val = raw_header.split(":", 1)
        return f"{key.strip()}: {_mask_token(val)}"
    return _mask_token(raw_header)


def _mask_env(env: Any) -> dict[str, str]:
    if not isinstance(env, dict):
        return {}
    return {str(k): _mask_core(str(v)) for k, v in env.items()}


def _parse_frontmatter(text: str) -> dict[str, str]:
    """Extract name and description from YAML frontmatter using stdlib only."""
    lines = text.splitlines()
    if not lines or lines[0].strip() != "---":
        return {}
    end_idx = None
    for idx in range(1, len(lines)):
        if lines[idx].strip() == "---":
            end_idx = idx
            break
    if end_idx is None:
        return {}

    fm_lines = lines[1:end_idx]
    result: dict[str, str] = {}
    i = 0
    while i < len(fm_lines):
        line = fm_lines[i]
        match = re.match(r"^([A-Za-z0-9_-]+):\s*(.*)$", line)
        if not match:
            i += 1
            continue
        key, rest = match.group(1), match.group(2).strip()
        if rest in (">-", ">", "|-", "|"):
            block_lines: list[str] = []
            i += 1
            while i < len(fm_lines):
                nxt = fm_lines[i]
                if nxt.strip() == "" or nxt.startswith((" ", "\t")):
                    block_lines.append(nxt.strip())
                    i += 1
                else:
                    break
            sep = " " if rest.startswith(">") else "\n"
            result[key] = sep.join(part for part in block_lines if part).strip()
            continue
        if len(rest) >= 2 and ((rest[0] == '"' and rest[-1] == '"') or (rest[0] == "'" and rest[-1] == "'")):
            rest = rest[1:-1]
        result[key] = rest
        i += 1
    return result


def _scan_synced_mcp() -> dict[str, dict[str, Any]]:
    """Scan runtime-synced MCP tool schemas under ~/.gemini/antigravity/mcp/."""
    synced: dict[str, dict[str, Any]] = {}
    if not SYNCED_MCP_DIR.is_dir():
        return synced

    for entry in sorted(SYNCED_MCP_DIR.iterdir(), key=lambda p: p.name.lower()):
        if not entry.is_dir():
            continue
        tools: list[dict[str, Any]] = []
        for f in sorted(entry.iterdir(), key=lambda p: p.name.lower()):
            if not f.is_file() or f.suffix != ".json":
                continue
            schema = _read_json(f)
            tool_name = str(schema.get("name") or f.stem)
            description = str(schema.get("description") or "")
            params_obj = schema.get("parameters") if isinstance(schema.get("parameters"), dict) else {}
            props = params_obj.get("properties") if isinstance(params_obj.get("properties"), dict) else {}
            req = params_obj.get("required") if isinstance(params_obj.get("required"), list) else []
            req_set = {str(r) for r in req}
            params = [
                {"name": str(pname), "required": str(pname) in req_set}
                for pname in props.keys()
            ]
            tools.append(
                {
                    "name": tool_name,
                    "description": description,
                    "parameters": params,
                }
            )
        try:
            mtime = entry.stat().st_mtime
            last_synced = datetime.fromtimestamp(mtime, tz=timezone.utc).astimezone().isoformat(timespec="seconds")
        except Exception:
            last_synced = None

        synced[entry.name] = {
            "tools": tools,
            "toolCount": len(tools),
            "lastSyncedAt": last_synced,
        }
    return synced


def _plugin_enabled_map(config_data: dict[str, Any]) -> dict[str, bool]:
    """Determine enabled state per plugin directory from config.json and plugin.json."""
    cfg_plugins = config_data.get("plugins") if isinstance(config_data.get("plugins"), dict) else {}
    enabled_map: dict[str, bool] = {}
    if not PLUGINS_DIR.is_dir():
        return enabled_map

    for pdir in sorted(PLUGINS_DIR.iterdir(), key=lambda p: p.name.lower()):
        if not pdir.is_dir():
            continue
        manifest = _read_json(pdir / "plugin.json")
        cfg_entry = cfg_plugins.get(pdir.name) if isinstance(cfg_plugins.get(pdir.name), dict) else {}
        if "enabled" in cfg_entry:
            enabled_map[pdir.name] = bool(cfg_entry["enabled"])
        elif manifest.get("disabled") is True:
            enabled_map[pdir.name] = False
        else:
            enabled_map[pdir.name] = True
    return enabled_map


def _build_server_record(
    *,
    runtime_id: str,
    display_name: str,
    source: str,
    srv_cfg: dict[str, Any],
    disabled: bool,
    synced_info: dict[str, Any] | None,
) -> dict[str, Any]:
    url = srv_cfg.get("url") or srv_cfg.get("serverUrl")
    command = srv_cfg.get("command")
    if url:
        transport = "sse" if str(url).rstrip("/").endswith("/sse") else "http"
        endpoint = str(url)
    elif command:
        transport = "stdio"
        masked_args = _mask_args(srv_cfg.get("args"))
        endpoint = " ".join([str(command), *masked_args]).strip()
    else:
        transport = "unknown"
        endpoint = ""

    if disabled:
        status = "disabled"
    elif synced_info is not None:
        status = "connected"
    else:
        status = "configured"

    tools = synced_info["tools"] if synced_info else []
    return {
        "id": runtime_id,
        "name": display_name,
        "source": source,
        "status": status,
        "transport": transport,
        "endpoint": endpoint,
        "headers": _mask_headers(srv_cfg.get("headers")),
        "env": _mask_env(srv_cfg.get("env")),
        "toolCount": len(tools),
        "tools": tools,
        "lastSyncedAt": synced_info["lastSyncedAt"] if synced_info else None,
    }


def _scan_mcp_servers(
    config_data: dict[str, Any],
    plugin_enabled: dict[str, bool],
) -> list[dict[str, Any]]:
    synced_map = _scan_synced_mcp()
    matched_synced: set[str] = set()
    servers: list[dict[str, Any]] = []

    # 1. Global ~/.gemini/config/mcp_config.json
    global_mcp = _read_json(CONFIG_DIR / "mcp_config.json")
    global_servers = global_mcp.get("mcpServers") if isinstance(global_mcp.get("mcpServers"), dict) else {}
    for srv_name, srv_cfg in global_servers.items():
        if not isinstance(srv_cfg, dict):
            continue
        synced_info = synced_map.get(srv_name)
        if synced_info is not None:
            matched_synced.add(srv_name)
        servers.append(
            _build_server_record(
                runtime_id=srv_name,
                display_name=srv_name,
                source="global",
                srv_cfg=srv_cfg,
                disabled=bool(srv_cfg.get("disabled", False)),
                synced_info=synced_info,
            )
        )

    # 2. Plugin ~/.gemini/config/plugins/*/mcp_config.json
    if PLUGINS_DIR.is_dir():
        for pdir in sorted(PLUGINS_DIR.iterdir(), key=lambda p: p.name.lower()):
            if not pdir.is_dir():
                continue
            plugin_mcp = _read_json(pdir / "mcp_config.json")
            pm_servers = plugin_mcp.get("mcpServers") if isinstance(plugin_mcp.get("mcpServers"), dict) else {}
            p_enabled = plugin_enabled.get(pdir.name, True)
            for srv_name, srv_cfg in pm_servers.items():
                if not isinstance(srv_cfg, dict):
                    continue
                runtime_id = f"{pdir.name}_{srv_name}"
                synced_info = synced_map.get(runtime_id)
                if synced_info is not None:
                    matched_synced.add(runtime_id)
                is_disabled = (not p_enabled) or bool(srv_cfg.get("disabled", False))
                servers.append(
                    _build_server_record(
                        runtime_id=runtime_id,
                        display_name=f"{pdir.name} / {srv_name}",
                        source=f"plugin:{pdir.name}",
                        srv_cfg=srv_cfg,
                        disabled=is_disabled,
                        synced_info=synced_info,
                    )
                )

    # 3. Any synced runtime folder without a matching config entry
    for runtime_id, synced_info in synced_map.items():
        if runtime_id in matched_synced:
            continue
        servers.append(
            _build_server_record(
                runtime_id=runtime_id,
                display_name=runtime_id,
                source="runtime",
                srv_cfg={},
                disabled=False,
                synced_info=synced_info,
            )
        )

    order = {"connected": 0, "configured": 1, "disabled": 2}
    servers.sort(key=lambda s: (order.get(s["status"], 9), s["id"].lower()))
    return servers


def _collect_skills_from_dir(root: Path, source: str) -> list[dict[str, Any]]:
    items: list[dict[str, Any]] = []
    if not root.is_dir():
        return items
    for sub in sorted(root.iterdir(), key=lambda p: p.name.lower()):
        if not sub.is_dir():
            continue
        skill_md = sub / "SKILL.md"
        if not skill_md.is_file():
            continue
        try:
            text = skill_md.read_text(encoding="utf-8", errors="replace")
        except Exception:
            text = ""
        fm = _parse_frontmatter(text)
        items.append(
            {
                "name": fm.get("name") or sub.name,
                "description": fm.get("description") or "",
                "source": source,
                "path": str(skill_md),
            }
        )
    return items


def _scan_skills() -> list[dict[str, Any]]:
    skills: list[dict[str, Any]] = []
    skills.extend(_collect_skills_from_dir(CONFIG_DIR / "skills", "global"))
    skills.extend(_collect_skills_from_dir(AGENTS_SKILLS_DIR, "shared"))
    if PLUGINS_DIR.is_dir():
        for pdir in sorted(PLUGINS_DIR.iterdir(), key=lambda p: p.name.lower()):
            if pdir.is_dir():
                skills.extend(_collect_skills_from_dir(pdir / "skills", f"plugin:{pdir.name}"))
    skills.extend(_collect_skills_from_dir(BUILTIN_SKILLS_DIR, "builtin"))
    return skills


def _scan_plugins(plugin_enabled: dict[str, bool]) -> list[dict[str, Any]]:
    plugins: list[dict[str, Any]] = []
    if not PLUGINS_DIR.is_dir():
        return plugins
    for pdir in sorted(PLUGINS_DIR.iterdir(), key=lambda p: p.name.lower()):
        if not pdir.is_dir():
            continue
        manifest = _read_json(pdir / "plugin.json")
        mcp_cfg = _read_json(pdir / "mcp_config.json")
        mcp_servers = mcp_cfg.get("mcpServers") if isinstance(mcp_cfg.get("mcpServers"), dict) else {}
        skills_dir = pdir / "skills"
        skill_count = (
            sum(1 for sub in skills_dir.iterdir() if sub.is_dir() and (sub / "SKILL.md").is_file())
            if skills_dir.is_dir()
            else 0
        )
        plugins.append(
            {
                "dir": pdir.name,
                "name": str(manifest.get("name") or pdir.name),
                "displayName": str(manifest.get("displayName") or manifest.get("name") or pdir.name),
                "version": str(manifest.get("version") or ""),
                "description": str(manifest.get("description") or ""),
                "enabled": plugin_enabled.get(pdir.name, True),
                "mcpCount": len(mcp_servers),
                "skillCount": skill_count,
            }
        )
    return plugins


def build_inventory() -> dict[str, Any]:
    config_data = _read_json(CONFIG_DIR / "config.json")
    plugin_enabled = _plugin_enabled_map(config_data)
    mcp_servers = _scan_mcp_servers(config_data, plugin_enabled)
    skills = _scan_skills()
    plugins = _scan_plugins(plugin_enabled)

    connected_count = sum(1 for s in mcp_servers if s["status"] == "connected")
    total_tools = sum(s["toolCount"] for s in mcp_servers)

    return {
        "generatedAt": datetime.now().astimezone().isoformat(timespec="seconds"),
        "summary": {
            "mcpTotal": len(mcp_servers),
            "mcpConnected": connected_count,
            "mcpToolsTotal": total_tools,
            "skillsTotal": len(skills),
            "pluginsTotal": len(plugins),
        },
        "mcpServers": mcp_servers,
        "skills": skills,
        "plugins": plugins,
    }


@mcp.resource(
    APP_URI,
    name="MCP & Skills Inspector",
    mime_type="text/html;profile=mcp-app",
    meta={"ui": {"prefersBorder": False}},
)
def app_html() -> str:
    """Serve the self-contained MCP App UI HTML."""
    html_override = os.environ.get("INSPECTOR_APP_HTML")
    target = Path(html_override) if html_override else UI_HTML_PATH
    if not target.is_file():
        return (
            "<!DOCTYPE html><html><body>"
            "<h3>UI bundle missing</h3>"
            f"<p>Expected file at: {target}</p>"
            "</body></html>"
        )
    return target.read_text(encoding="utf-8")


@mcp.tool(
    name="open_inspector",
    title="MCP & Skills Inspector",
    description=(
        "Open the interactive MCP & Skills Inspector UI showing connected MCP servers, "
        "their synced tools, installed Skills, and Antigravity plugins."
    ),
    meta={
        "ui": {"resourceUri": APP_URI},
        "com.google.antigravity/ui": {
            "entrypoints": [
                {"type": "aux_pane", "title": "MCP & Skills"},
                {"type": "global", "title": "MCP & Skills"},
            ]
        },
    },
    structured_output=True,
)
def open_inspector(tab: str = "mcp", query: str = "") -> dict[str, Any]:
    """Return initial inventory and open the Inspector UI."""
    valid_tab = tab if tab in ("mcp", "skills", "plugins") else "mcp"
    inventory = build_inventory()
    return {
        "initialTab": valid_tab,
        "initialQuery": query or "",
        **inventory,
    }


@mcp.tool(
    name="app_get_inventory",
    title="Refresh MCP & Skills Inventory",
    description="App-only tool to refresh MCP servers, Skills, and Plugins inventory.",
    meta={"ui": {"visibility": ["app"]}},
    structured_output=True,
)
def app_get_inventory() -> dict[str, Any]:
    """Fetch fresh inventory data for the UI."""
    return build_inventory()


@mcp.tool(
    name="app_read_skill",
    title="Read Skill Markdown",
    description="App-only tool to read the SKILL.md content for an installed skill.",
    meta={"ui": {"visibility": ["app"]}},
    structured_output=True,
)
def app_read_skill(path: str) -> dict[str, Any]:
    """Safely read a SKILL.md under one of the allowed skill root directories."""
    if not path:
        raise ValueError("path is required")
    resolved = Path(path).resolve()
    if resolved.name != "SKILL.md":
        raise ValueError("Only SKILL.md files may be read")
    if not any(resolved.is_relative_to(root) for root in ALLOWED_SKILL_ROOTS):
        raise ValueError("Path is outside allowed skill directories")
    if not resolved.is_file():
        raise FileNotFoundError(f"Skill file not found: {resolved}")

    raw = resolved.read_bytes()
    truncated = len(raw) > MAX_SKILL_BYTES
    content = raw[:MAX_SKILL_BYTES].decode("utf-8", errors="replace")
    if truncated:
        content += "\n\n... [truncated at 100 KB]"
    return {
        "path": str(resolved),
        "content": content,
    }


if __name__ == "__main__":
    mcp.run()
