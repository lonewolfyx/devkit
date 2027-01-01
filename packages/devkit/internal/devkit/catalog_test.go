package devkit

import (
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	// Keys are persisted in tasks.json, and first appearance determines sidebar order.
	want := []struct{ name, keys string }{
		{"开发", "clion datagrip dotcover dotmemory dottrace goland idea phpstorm pycharm resharper resharper-cpp rider rubymine rustrover webstorm vscode"},
		{"小程序", "wechat hbuilderx"},
		{"数据库管理", "navicat"},
		{"接口调试", "postman apifox"},
		{"浏览器与网络调试", "chrome proxyman"},
		{"版本控制", "git sourcetree graphite beyond-compare kdiff3"},
		{"开发环境", "npm pnpm mamp orbstack mamp-free"},
		{"终端与远程连接", "termius warp windows-app"},
		{"人工智能", "codex claude zcode claude-desktop kiro agentbar cc-switch antigravity-ide qoder qoder-cn trae-cn workbuddy-ai qianwen"},
		{"图形设计", "figma sketch excalidrawz"},
		{"产品与项目管理", "axure xmind"},
		{"笔记与知识管理", "obsidian sublime-text typora youdaonote"},
		{"网络代理", "clash-verge"},
		{"系统工具", "mole purge the-unarchiver"},
	}
	products := (&Service{}).Catalog()
	if len(products) != 62 {
		t.Fatalf("got %d products, want 62", len(products))
	}
	seen := map[string]bool{}
	i := 0
	for _, group := range want {
		symbol := products[i].GroupSymbol
		for _, key := range strings.Fields(group.keys) {
			p := products[i]
			i++
			if seen[p.Key] || p.Key != key || p.Group != group.name || symbol == "" || p.GroupSymbol != symbol {
				t.Fatalf("catalog entry %d: got %s/%s (%s), want %s/%s (%s)", i, p.Group, p.Key, p.GroupSymbol, group.name, key, symbol)
			}
			seen[p.Key] = true
			if p.Name == "" || p.Subtitle == "" || p.Vendor == "" || p.Summary == "" {
				t.Errorf("%s: incomplete product details", key)
			}
			u, err := url.Parse(p.Website)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" {
				t.Errorf("%s: expected HTTPS website, got %s", key, p.Website)
			}
			if slices.Contains([]string{"dotcover", "resharper", "resharper-cpp"}, key) {
				if p.Command != "" || len(p.BundleIDs) != 0 || len(p.AppNames) != 0 {
					t.Errorf("%s: website link must not be detected as a local installation", key)
				}
			} else if (p.Command == "") != (len(p.BundleIDs) > 0) || (p.Command == "") != (len(p.AppNames) > 0) {
				t.Errorf("%s must have either a command or application names and bundle IDs", key)
			}
		}
	}
}

func TestCatalogInstallers(t *testing.T) {
	jetCodes := map[string]string{
		"clion": "CL", "datagrip": "DG", "dotcover": "", "dotmemory": "DM", "dottrace": "DP",
		"goland": "GO", "idea": "IIU", "phpstorm": "PS", "pycharm": "PCP", "resharper": "",
		"resharper-cpp": "", "rider": "RD", "rubymine": "RM", "rustrover": "RR", "webstorm": "WS",
	}
	seen := map[string]bool{}
	for _, item := range downloadList {
		p, err := product(item.key)
		if err != nil || seen[item.key] || p.Installer != item.format {
			t.Fatalf("unknown, duplicated or mismatched source: %q", item.key)
		}
		switch item.format {
		case "zip", "zip-dmg", "dmg":
			if len(p.AppNames) == 0 || len(p.BundleIDs) == 0 {
				t.Errorf("%s: missing application identity", item.key)
			}
		case "pkg":
		case "binary", "tar.gz":
			if p.Command == "" || item.resolve == nil {
				t.Errorf("%s: missing command or release checksum provider", item.key)
			}
		default:
			t.Errorf("%s: unsupported package format %q", item.key, item.format)
		}
		seen[item.key] = true
		for _, arch := range []string{"arm64", "amd64"} {
			src, ok := sourceFor(item.key, arch)
			if !ok || !src.permits(src.url) || strings.ContainsAny(src.url, "{}") || strings.Contains(src.url, "brew.sh") {
				t.Errorf("%s: bad source for %s: %q", item.key, arch, src.url)
			}
		}
	}
	if _, ok := sourceFor("vscode", "unknown"); ok {
		t.Error("unsupported architecture should have no download")
	}
	for _, p := range catalog {
		code, jet := jetCodes[p.Key]
		if (p.Vendor == "JetBrains") != jet || (jet && p.Group != "开发") {
			t.Errorf("%s: unexpected vendor or group: %s/%s", p.Key, p.Vendor, p.Group)
		}
		if code != "" {
			source, _ := sourceFor(p.Key, runtime.GOARCH)
			u, err := url.Parse(source.url)
			if err != nil || u.Query().Get("code") != code || p.Installer != "dmg" {
				t.Errorf("%s: unexpected JetBrains release", p.Key)
			}
		}
		if p.Key == "agentbar" {
			if p.BrewPackage != arm64Cask("codex-ecosystem/tap/codex-agent-bar") || seen[p.Key] {
				t.Error("AgentBar must use its Apple Silicon cask only")
			}
			continue
		}
		if p.BrewPackage != "" {
			t.Errorf("%s unexpectedly uses Homebrew", p.Key)
		}
		if p.Key == "git" {
			if p.Installer != "xcode" || seen[p.Key] {
				t.Error("Git must use Apple Command Line Tools")
			}
			continue
		}
		if (jet && code == "") != !seen[p.Key] {
			t.Errorf("%s: missing or unexpected download", p.Key)
		}
		if (p.Installer == "pkg") != slices.Contains([]string{"mamp", "mamp-free", "windows-app", "npm"}, p.Key) {
			t.Errorf("%s: wrong package type", p.Key)
		}
	}
}

func TestClaudeDesktop(t *testing.T) {
	p, err := product("claude-desktop")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Claude Desktop" || !slices.Contains(p.AppNames, "Claude.app") {
		t.Fatalf("unexpected Claude Desktop name or application paths: %q, %v", p.Name, p.AppNames)
	}
}

func TestCatalogIcons(t *testing.T) {
	for _, p := range catalog {
		// These marks are rendered directly by Artwork.swift.
		if slices.Contains([]string{"git", "npm", "pnpm", "figma", "claude"}, p.Key) {
			continue
		}
		f, err := os.Open(filepath.Join("..", "..", "resources", "icons", p.Key+".png"))
		if err != nil {
			t.Error(err)
			continue
		}
		config, err := png.DecodeConfig(f)
		f.Close()
		if err != nil || config.Width != config.Height || config.Width < 128 {
			t.Errorf("%s: invalid icon %dx%d: %v", p.Key, config.Width, config.Height, err)
		}
	}
}

func TestRejectUnavailableInstallers(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, dir, dir)
	// A regression must never run the real installer during a test.
	s.Shutdown()
	for key, want := range map[string]string{
		"pnpm --unknown": "未收录", "https://example.com/file.dmg": "未收录",
		"graphite": "退出", "mamp": "退出", "windows-app": "退出", "mamp-free": "退出",
		"dotcover": "官网", "resharper": "官网", "resharper-cpp": "官网",
	} {
		if err := s.Start(key); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Start(%q): expected error containing %q, got %v", key, want, err)
		}
	}
	if len(s.Jobs()) != 0 {
		t.Error("rejected installs must not create jobs")
	}
}
