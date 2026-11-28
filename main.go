package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

//go:embed ui/dist/app.html
var embeddedHTML string

const (
	appURI        = "ui://mcp-skills-inspector/app.html"
	maxSkillBytes = 100 * 1024
	serverName    = "mcp-skills-inspector"
	serverVersion = "2.0.0"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type ToolParam struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
}

type McpToolItem struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  []ToolParam `json:"parameters"`
}

type McpServerItem struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Source       string            `json:"source"`
	Status       string            `json:"status"`
	Transport    string            `json:"transport"`
	Endpoint     string            `json:"endpoint"`
	Headers      map[string]string `json:"headers"`
	Env          map[string]string `json:"env"`
	ToolCount    int               `json:"toolCount"`
	Tools        []McpToolItem     `json:"tools"`
	LastSyncedAt *string           `json:"lastSyncedAt"`
}

type SkillItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
	Path        string `json:"path"`
}

type PluginItem struct {
	Dir         string `json:"dir"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	McpCount    int    `json:"mcpCount"`
	SkillCount  int    `json:"skillCount"`
}

type Summary struct {
	McpTotal      int `json:"mcpTotal"`
	McpConnected  int `json:"mcpConnected"`
	McpToolsTotal int `json:"mcpToolsTotal"`
	SkillsTotal   int `json:"skillsTotal"`
	PluginsTotal  int `json:"pluginsTotal"`
}

type Inventory struct {
	GeneratedAt string          `json:"generatedAt"`
	Summary     Summary         `json:"summary"`
	McpServers  []McpServerItem `json:"mcpServers"`
	Skills      []SkillItem     `json:"skills"`
	Plugins     []PluginItem    `json:"plugins"`
}

type OpenInspectorResult struct {
	InitialTab   string          `json:"initialTab"`
	InitialQuery string          `json:"initialQuery"`
	GeneratedAt  string          `json:"generatedAt"`
	Summary      Summary         `json:"summary"`
	McpServers   []McpServerItem `json:"mcpServers"`
	Skills       []SkillItem     `json:"skills"`
	Plugins      []PluginItem    `json:"plugins"`
}

type syncedInfo struct {
	Tools        []McpToolItem
	ToolCount    int
	LastSyncedAt *string
}

type paths struct {
	configDir        string
	antigravityDir   string
	agentsSkillsDir  string
	pluginsDir       string
	syncedMcpDir     string
	builtinSkillsDir string
}

var (
	reLineComment   = regexp.MustCompile(`(?m)^\s*//.*$`)
	reTrailingComma = regexp.MustCompile(`,(\s*[}\]])`)
	reScheme        = regexp.MustCompile(`(?i)^(Bearer|Basic|Token|ApiKey)\s+(.+)$`)
	reFrontmatterKV = regexp.MustCompile(`^([A-Za-z0-9_-]+):\s*(.*)$`)
)

func getPaths() paths {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.Getenv("HOME")
	}
	configDir := filepath.Join(home, ".gemini", "config")
	agyDir := filepath.Join(home, ".gemini", "antigravity")
	return paths{
		configDir:        configDir,
		antigravityDir:   agyDir,
		agentsSkillsDir:  filepath.Join(home, ".agents", "skills"),
		pluginsDir:       filepath.Join(configDir, "plugins"),
		syncedMcpDir:     filepath.Join(agyDir, "mcp"),
		builtinSkillsDir: filepath.Join(agyDir, "builtin", "skills"),
	}
}

func readJSONMap(path string) map[string]any {
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err == nil && out != nil {
		return out
	}
	cleaned := reLineComment.ReplaceAll(raw, nil)
	cleaned = reTrailingComma.ReplaceAll(cleaned, []byte("$1"))
	if err := json.Unmarshal(cleaned, &out); err == nil && out != nil {
		return out
	}
	return map[string]any{}
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok && m != nil {
		return m
	}
	return map[string]any{}
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func asBool(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

func maskCore(secret string) string {
	if len(secret) <= 10 {
		return "***"
	}
	return secret[:4] + "..." + secret[len(secret)-4:]
}

func maskToken(value string) string {
	text := strings.TrimSpace(value)
	if text == "" {
		return "***"
	}
	if m := reScheme.FindStringSubmatch(text); len(m) == 3 {
		return m[1] + " " + maskCore(strings.TrimSpace(m[2]))
	}
	return maskCore(text)
}

func maskHeaderKV(raw string) string {
	if idx := strings.IndexByte(raw, ':'); idx >= 0 {
		k := strings.TrimSpace(raw[:idx])
		v := raw[idx+1:]
		return k + ": " + maskToken(v)
	}
	return maskToken(raw)
}

func maskHeaders(v any) map[string]string {
	out := map[string]string{}
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return out
	}
	for k, val := range m {
		out[k] = maskToken(asString(val))
	}
	return out
}

func maskEnv(v any) map[string]string {
	out := map[string]string{}
	m, ok := v.(map[string]any)
	if !ok || m == nil {
		return out
	}
	for k, val := range m {
		out[k] = maskCore(asString(val))
	}
	return out
}

func maskArgs(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for i := 0; i < len(arr); i++ {
		arg := asString(arr[i])
		if (arg == "--header" || arg == "-H") && i+1 < len(arr) {
			out = append(out, arg, maskHeaderKV(asString(arr[i+1])))
			i++
			continue
		}
		if strings.HasPrefix(arg, "--header=") {
			val := strings.TrimPrefix(arg, "--header=")
			out = append(out, "--header="+maskHeaderKV(val))
			continue
		}
		out = append(out, arg)
	}
	return out
}

func parseFrontmatter(text string) map[string]string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return map[string]string{}
	}
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx < 0 {
		return map[string]string{}
	}

	fmLines := lines[1:endIdx]
	res := map[string]string{}
	for i := 0; i < len(fmLines); {
		m := reFrontmatterKV.FindStringSubmatch(fmLines[i])
		if len(m) != 3 {
			i++
			continue
		}
		key := m[1]
		rest := strings.TrimSpace(m[2])
		if rest == ">-" || rest == ">" || rest == "|-" || rest == "|" {
			var block []string
			i++
			for i < len(fmLines) {
				nxt := fmLines[i]
				if strings.TrimSpace(nxt) == "" || strings.HasPrefix(nxt, " ") || strings.HasPrefix(nxt, "\t") {
					if trimmed := strings.TrimSpace(nxt); trimmed != "" {
						block = append(block, trimmed)
					}
					i++
				} else {
					break
				}
			}
			sep := "\n"
			if strings.HasPrefix(rest, ">") {
				sep = " "
			}
			res[key] = strings.TrimSpace(strings.Join(block, sep))
			continue
		}
		if len(rest) >= 2 && ((rest[0] == '"' && rest[len(rest)-1] == '"') || (rest[0] == '\'' && rest[len(rest)-1] == '\'')) {
			rest = rest[1 : len(rest)-1]
		}
		res[key] = rest
		i++
	}
	return res
}

func sortedDirs(root string) []os.DirEntry {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var dirs []os.DirEntry
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e)
		} else if e.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(root, e.Name())); err == nil && info.IsDir() {
				dirs = append(dirs, e)
			}
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name()) < strings.ToLower(dirs[j].Name())
	})
	return dirs
}

func scanSyncedMCP(p paths) map[string]syncedInfo {
	synced := map[string]syncedInfo{}
	for _, dir := range sortedDirs(p.syncedMcpDir) {
		dirPath := filepath.Join(p.syncedMcpDir, dir.Name())
		files, err := os.ReadDir(dirPath)
		if err != nil {
			continue
		}
		sort.Slice(files, func(i, j int) bool {
			return strings.ToLower(files[i].Name()) < strings.ToLower(files[j].Name())
		})
		tools := make([]McpToolItem, 0)
		for _, f := range files {
			if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
				continue
			}
			schema := readJSONMap(filepath.Join(dirPath, f.Name()))
			toolName := asString(schema["name"])
			if toolName == "" {
				toolName = strings.TrimSuffix(f.Name(), ".json")
			}
			desc := asString(schema["description"])
			paramsObj := asMap(schema["parameters"])
			props := asMap(paramsObj["properties"])
			reqSet := map[string]bool{}
			if reqList, ok := paramsObj["required"].([]any); ok {
				for _, r := range reqList {
					reqSet[asString(r)] = true
				}
			}
			propNames := make([]string, 0, len(props))
			for k := range props {
				propNames = append(propNames, k)
			}
			sort.Strings(propNames)
			params := make([]ToolParam, 0, len(propNames))
			for _, pn := range propNames {
				params = append(params, ToolParam{
					Name:     pn,
					Required: reqSet[pn],
				})
			}
			tools = append(tools, McpToolItem{
				Name:        toolName,
				Description: desc,
				Parameters:  params,
			})
		}

		var lastSynced *string
		if info, err := os.Stat(dirPath); err == nil {
			ts := info.ModTime().Local().Format(time.RFC3339)
			lastSynced = &ts
		}
		synced[dir.Name()] = syncedInfo{
			Tools:        tools,
			ToolCount:    len(tools),
			LastSyncedAt: lastSynced,
		}
	}
	return synced
}

func pluginEnabledMap(p paths, configData map[string]any) map[string]bool {
	cfgPlugins := asMap(configData["plugins"])
	enabledMap := map[string]bool{}
	for _, dir := range sortedDirs(p.pluginsDir) {
		manifest := readJSONMap(filepath.Join(p.pluginsDir, dir.Name(), "plugin.json"))
		cfgEntry := asMap(cfgPlugins[dir.Name()])
		if val, exists := cfgEntry["enabled"]; exists {
			enabledMap[dir.Name()] = asBool(val)
		} else if asBool(manifest["disabled"]) {
			enabledMap[dir.Name()] = false
		} else {
			enabledMap[dir.Name()] = true
		}
	}
	return enabledMap
}

func buildServerRecord(
	runtimeID string,
	displayName string,
	source string,
	srvCfg map[string]any,
	disabled bool,
	si *syncedInfo,
) McpServerItem {
	url := asString(srvCfg["url"])
	if url == "" {
		url = asString(srvCfg["serverUrl"])
	}
	command := asString(srvCfg["command"])

	transport := "unknown"
	endpoint := ""
	if url != "" {
		if strings.HasSuffix(strings.TrimRight(url, "/"), "/sse") {
			transport = "sse"
		} else {
			transport = "http"
		}
		endpoint = url
	} else if command != "" {
		transport = "stdio"
		parts := append([]string{command}, maskArgs(srvCfg["args"])...)
		endpoint = strings.TrimSpace(strings.Join(parts, " "))
	}

	status := "configured"
	if disabled {
		status = "disabled"
	} else if si != nil {
		status = "connected"
	}

	tools := make([]McpToolItem, 0)
	var lastSynced *string
	if si != nil {
		tools = si.Tools
		lastSynced = si.LastSyncedAt
	}

	return McpServerItem{
		ID:           runtimeID,
		Name:         displayName,
		Source:       source,
		Status:       status,
		Transport:    transport,
		Endpoint:     endpoint,
		Headers:      maskHeaders(srvCfg["headers"]),
		Env:          maskEnv(srvCfg["env"]),
		ToolCount:    len(tools),
		Tools:        tools,
		LastSyncedAt: lastSynced,
	}
}

func scanMCPServers(p paths, pluginEnabled map[string]bool) []McpServerItem {
	syncedMap := scanSyncedMCP(p)
	matched := map[string]bool{}
	servers := make([]McpServerItem, 0)

	// 1. Global mcp_config.json
	globalMCP := readJSONMap(filepath.Join(p.configDir, "mcp_config.json"))
	globalServers := asMap(globalMCP["mcpServers"])
	for srvName, rawCfg := range globalServers {
		srvCfg := asMap(rawCfg)
		if len(srvCfg) == 0 && rawCfg == nil {
			continue
		}
		var si *syncedInfo
		if found, ok := syncedMap[srvName]; ok {
			si = &found
			matched[srvName] = true
		}
		servers = append(servers, buildServerRecord(
			srvName,
			srvName,
			"global",
			srvCfg,
			asBool(srvCfg["disabled"]),
			si,
		))
	}

	// 2. Plugin mcp_config.json files
	for _, pdir := range sortedDirs(p.pluginsDir) {
		pluginMCP := readJSONMap(filepath.Join(p.pluginsDir, pdir.Name(), "mcp_config.json"))
		pmServers := asMap(pluginMCP["mcpServers"])
		pEnabled := true
		if v, ok := pluginEnabled[pdir.Name()]; ok {
			pEnabled = v
		}
		for srvName, rawCfg := range pmServers {
			srvCfg := asMap(rawCfg)
			runtimeID := pdir.Name() + "_" + srvName
			var si *syncedInfo
			if found, ok := syncedMap[runtimeID]; ok {
				si = &found
				matched[runtimeID] = true
			}
			isDisabled := !pEnabled || asBool(srvCfg["disabled"])
			servers = append(servers, buildServerRecord(
				runtimeID,
				pdir.Name()+" / "+srvName,
				"plugin:"+pdir.Name(),
				srvCfg,
				isDisabled,
				si,
			))
		}
	}

	// 3. Unmatched runtime folders
	for runtimeID, found := range syncedMap {
		if matched[runtimeID] {
			continue
		}
		si := found
		servers = append(servers, buildServerRecord(
			runtimeID,
			runtimeID,
			"runtime",
			map[string]any{},
			false,
			&si,
		))
	}

	order := map[string]int{"connected": 0, "configured": 1, "disabled": 2}
	sort.Slice(servers, func(i, j int) bool {
		oi, ok1 := order[servers[i].Status]
		if !ok1 {
			oi = 9
		}
		oj, ok2 := order[servers[j].Status]
		if !ok2 {
			oj = 9
		}
		if oi != oj {
			return oi < oj
		}
		return strings.ToLower(servers[i].ID) < strings.ToLower(servers[j].ID)
	})
	return servers
}

func collectSkillsFromDir(root, source string) []SkillItem {
	items := make([]SkillItem, 0)
	for _, sub := range sortedDirs(root) {
		skillMD := filepath.Join(root, sub.Name(), "SKILL.md")
		info, err := os.Stat(skillMD)
		if err != nil || info.IsDir() {
			continue
		}
		raw, err := os.ReadFile(skillMD)
		text := ""
		if err == nil {
			text = string(raw)
		}
		fm := parseFrontmatter(text)
		name := fm["name"]
		if name == "" {
			name = sub.Name()
		}
		items = append(items, SkillItem{
			Name:        name,
			Description: fm["description"],
			Source:      source,
			Path:        skillMD,
		})
	}
	return items
}

func scanSkills(p paths) []SkillItem {
	skills := make([]SkillItem, 0)
	skills = append(skills, collectSkillsFromDir(filepath.Join(p.configDir, "skills"), "global")...)
	skills = append(skills, collectSkillsFromDir(p.agentsSkillsDir, "shared")...)
	for _, pdir := range sortedDirs(p.pluginsDir) {
		skills = append(skills, collectSkillsFromDir(
			filepath.Join(p.pluginsDir, pdir.Name(), "skills"),
			"plugin:"+pdir.Name(),
		)...)
	}
	skills = append(skills, collectSkillsFromDir(p.builtinSkillsDir, "builtin")...)
	return skills
}

func scanPlugins(p paths, pluginEnabled map[string]bool) []PluginItem {
	plugins := make([]PluginItem, 0)
	for _, pdir := range sortedDirs(p.pluginsDir) {
		dirPath := filepath.Join(p.pluginsDir, pdir.Name())
		manifest := readJSONMap(filepath.Join(dirPath, "plugin.json"))
		mcpCfg := readJSONMap(filepath.Join(dirPath, "mcp_config.json"))
		mcpServers := asMap(mcpCfg["mcpServers"])

		skillCount := 0
		for _, sub := range sortedDirs(filepath.Join(dirPath, "skills")) {
			if info, err := os.Stat(filepath.Join(dirPath, "skills", sub.Name(), "SKILL.md")); err == nil && !info.IsDir() {
				skillCount++
			}
		}

		name := asString(manifest["name"])
		if name == "" {
			name = pdir.Name()
		}
		displayName := asString(manifest["displayName"])
		if displayName == "" {
			displayName = name
		}
		enabled := true
		if v, ok := pluginEnabled[pdir.Name()]; ok {
			enabled = v
		}

		plugins = append(plugins, PluginItem{
			Dir:         pdir.Name(),
			Name:        name,
			DisplayName: displayName,
			Version:     asString(manifest["version"]),
			Description: asString(manifest["description"]),
			Enabled:     enabled,
			McpCount:    len(mcpServers),
			SkillCount:  skillCount,
		})
	}
	return plugins
}

func buildInventory() Inventory {
	p := getPaths()
	configData := readJSONMap(filepath.Join(p.configDir, "config.json"))
	pluginEnabled := pluginEnabledMap(p, configData)
	mcpServers := scanMCPServers(p, pluginEnabled)
	skills := scanSkills(p)
	plugins := scanPlugins(p, pluginEnabled)

	connectedCount := 0
	totalTools := 0
	for _, s := range mcpServers {
		if s.Status == "connected" {
			connectedCount++
		}
		totalTools += s.ToolCount
	}

	return Inventory{
		GeneratedAt: time.Now().Format(time.RFC3339),
		Summary: Summary{
			McpTotal:      len(mcpServers),
			McpConnected:  connectedCount,
			McpToolsTotal: totalTools,
			SkillsTotal:   len(skills),
			PluginsTotal:  len(plugins),
		},
		McpServers: mcpServers,
		Skills:     skills,
		Plugins:    plugins,
	}
}

func isSubPath(target, root string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func readSkillFile(rawPath string) (map[string]string, error) {
	if strings.TrimSpace(rawPath) == "" {
		return nil, errors.New("path is required")
	}
	resolved, err := filepath.EvalSymlinks(rawPath)
	if err != nil {
		return nil, fmt.Errorf("skill file not found: %w", err)
	}
	if filepath.Base(resolved) != "SKILL.md" {
		return nil, errors.New("only SKILL.md files may be read")
	}

	p := getPaths()
	roots := []string{
		filepath.Join(p.configDir, "skills"),
		p.agentsSkillsDir,
		p.pluginsDir,
		p.builtinSkillsDir,
	}
	allowed := false
	for _, r := range roots {
		rr, err := filepath.EvalSymlinks(r)
		if err != nil {
			continue
		}
		if isSubPath(resolved, rr) {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, errors.New("path is outside allowed skill directories")
	}

	info, err := os.Stat(resolved)
	if err != nil || info.IsDir() {
		return nil, fmt.Errorf("skill file not found: %s", resolved)
	}

	raw, err := os.ReadFile(resolved)
	if err != nil {
		return nil, err
	}
	truncated := len(raw) > maxSkillBytes
	if truncated {
		raw = raw[:maxSkillBytes]
	}
	content := string(bytes.ToValidUTF8(raw, []byte("\uFFFD")))
	if truncated {
		content += "\n\n... [truncated at 100 KB]"
	}
	return map[string]string{
		"path":    resolved,
		"content": content,
	}, nil
}

func getAppHTML() string {
	if override := strings.TrimSpace(os.Getenv("INSPECTOR_APP_HTML")); override != "" {
		if raw, err := os.ReadFile(override); err == nil && len(raw) > 0 {
			return string(raw)
		}
	}
	return embeddedHTML
}

func makeToolResult(payload any) map[string]any {
	b, _ := json.Marshal(payload)
	return map[string]any{
		"content": []map[string]any{
			{
				"type": "text",
				"text": string(b),
			},
		},
		"structuredContent": payload,
	}
}

func makeToolError(msg string) map[string]any {
	return map[string]any{
		"content": []map[string]any{
			{
				"type": "text",
				"text": msg,
			},
		},
		"isError": true,
	}
}

func handleToolsList() map[string]any {
	return map[string]any{
		"tools": []map[string]any{
			{
				"name":        "open_inspector",
				"title":       "MCP & Skills Inspector",
				"description": "Open the interactive MCP & Skills Inspector UI showing connected MCP servers, their synced tools, installed Skills, and Antigravity plugins.",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"tab": map[string]any{
							"type":    "string",
							"default": "mcp",
							"title":   "Tab",
						},
						"query": map[string]any{
							"type":    "string",
							"default": "",
							"title":   "Query",
						},
					},
				},
				"_meta": map[string]any{
					"ui": map[string]any{
						"resourceUri": appURI,
					},
					"com.google.antigravity/ui": map[string]any{
						"entrypoints": []map[string]any{
							{"type": "aux_pane", "title": "MCP & Skills"},
							{"type": "global", "title": "MCP & Skills"},
						},
					},
				},
			},
			{
				"name":        "app_get_inventory",
				"title":       "Refresh MCP & Skills Inventory",
				"description": "App-only tool to refresh MCP servers, Skills, and Plugins inventory.",
				"inputSchema": map[string]any{
					"type":       "object",
					"properties": map[string]any{},
				},
				"_meta": map[string]any{
					"ui": map[string]any{
						"visibility": []string{"app"},
					},
				},
			},
			{
				"name":        "app_read_skill",
				"title":       "Read Skill Markdown",
				"description": "App-only tool to read the SKILL.md content for an installed skill.",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{
							"type":  "string",
							"title": "Path",
						},
					},
					"required": []string{"path"},
				},
				"_meta": map[string]any{
					"ui": map[string]any{
						"visibility": []string{"app"},
					},
				},
			},
		},
	}
}

func handleRequest(req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		proto := params.ProtocolVersion
		if proto == "" {
			proto = "2025-03-26"
		}
		return map[string]any{
			"protocolVersion": proto,
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"resources": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    serverName,
				"version": serverVersion,
			},
		}, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		return handleToolsList(), nil

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, &rpcError{Code: -32602, Message: "Invalid params"}
		}
		switch params.Name {
		case "open_inspector":
			var args struct {
				Tab   string `json:"tab"`
				Query string `json:"query"`
			}
			if len(params.Arguments) > 0 {
				_ = json.Unmarshal(params.Arguments, &args)
			}
			tab := args.Tab
			if tab != "mcp" && tab != "skills" && tab != "plugins" {
				tab = "mcp"
			}
			inv := buildInventory()
			return makeToolResult(OpenInspectorResult{
				InitialTab:   tab,
				InitialQuery: args.Query,
				GeneratedAt:  inv.GeneratedAt,
				Summary:      inv.Summary,
				McpServers:   inv.McpServers,
				Skills:       inv.Skills,
				Plugins:      inv.Plugins,
			}), nil

		case "app_get_inventory":
			return makeToolResult(buildInventory()), nil

		case "app_read_skill":
			var args struct {
				Path string `json:"path"`
			}
			if len(params.Arguments) > 0 {
				_ = json.Unmarshal(params.Arguments, &args)
			}
			res, err := readSkillFile(args.Path)
			if err != nil {
				return makeToolError(err.Error()), nil
			}
			return makeToolResult(res), nil

		default:
			return nil, &rpcError{Code: -32601, Message: "Unknown tool: " + params.Name}
		}

	case "resources/list":
		return map[string]any{
			"resources": []map[string]any{
				{
					"uri":      appURI,
					"name":     "MCP & Skills Inspector",
					"mimeType": "text/html;profile=mcp-app",
					"_meta": map[string]any{
						"ui": map[string]any{
							"prefersBorder": false,
						},
					},
				},
			},
		}, nil

	case "resources/read":
		var params struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, &rpcError{Code: -32602, Message: "Invalid params"}
		}
		if params.URI != appURI {
			return nil, &rpcError{Code: -32002, Message: "Resource not found: " + params.URI}
		}
		return map[string]any{
			"contents": []map[string]any{
				{
					"uri":      appURI,
					"mimeType": "text/html;profile=mcp-app",
					"text":     getAppHTML(),
					"_meta": map[string]any{
						"ui": map[string]any{
							"prefersBorder": false,
						},
					},
				},
			},
		}, nil

	default:
		return nil, &rpcError{Code: -32601, Message: "Method not found: " + req.Method}
	}
}

func writeResponse(resp rpcResponse) {
	b, err := json.Marshal(resp)
	if err != nil {
		return
	}
	_, _ = os.Stdout.Write(append(b, '\n'))
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		line, err := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			var req rpcRequest
			if uErr := json.Unmarshal(trimmed, &req); uErr != nil {
				writeResponse(rpcResponse{
					JSONRPC: "2.0",
					ID:      json.RawMessage("null"),
					Error:   &rpcError{Code: -32700, Message: "Parse error"},
				})
			} else {
				isNotif := len(bytes.TrimSpace(req.ID)) == 0 || string(bytes.TrimSpace(req.ID)) == "null"
				if !isNotif {
					result, rpcErr := handleRequest(req)
					if rpcErr != nil {
						writeResponse(rpcResponse{
							JSONRPC: "2.0",
							ID:      req.ID,
							Error:   rpcErr,
						})
					} else {
						writeResponse(rpcResponse{
							JSONRPC: "2.0",
							ID:      req.ID,
							Result:  result,
						})
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			return
		}
	}
}
