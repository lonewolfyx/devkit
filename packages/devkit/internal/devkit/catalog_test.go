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
		{"小程序(傻逼)", "wechat hbuilderx"},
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
	for _, p := range catalog {
		code, jet := jetCodes[p.Key]
		if (p.Vendor == "JetBrains") != jet || (jet && p.Group != "开发") {
			t.Errorf("%s: unexpected vendor or group: %s/%s", p.Key, p.Vendor, p.Group)
		}
		websiteOnly := p.Key == "graphite" || (p.Key == "agentbar" && runtime.GOARCH != "arm64")
		if p.JetCode != code || (p.BrewPackage == "") != (websiteOnly || jet) {
			t.Errorf("%s: unexpected installer JetCode=%q BrewPackage=%q", p.Key, p.JetCode, p.BrewPackage)
		}
		if p.RequiresAdmin != slices.Contains([]string{"mamp", "mamp-free", "windows-app"}, p.Key) {
			t.Errorf("%s: incorrect administrator requirement", p.Key)
		}
		if p.BrewPackage != "" && p.Cask != (p.Command == "" || p.Key == "claude") {
			t.Errorf("%s: incorrect Homebrew package type", p.Key)
		}
	}
	for key, cask := range map[string]string{
		"claude": "claude-code", "claude-desktop": "claude", "vscode": "visual-studio-code",
		"clash-verge": "clash-verge-rev", "navicat": "navicat-premium", "axure": "axure-rp",
		"mamp-free": "mamp", "mole": "mole-app", "qoder": "qoder", "qoder-cn": "qoder-cn",
		"antigravity-ide": "antigravity-ide", "workbuddy-ai": "workbuddy-ai", "trae-cn": "trae-cn",
	} {
		p, err := product(key)
		if err != nil || !slices.Equal(brewArgs(p), []string{"install", "--cask", cask}) {
			t.Errorf("unexpected Homebrew command for %s: %v", key, brewArgs(p))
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
		"pnpm --unknown": "未收录", "graphite": "官网", "mamp": "管理员", "windows-app": "管理员",
		"mamp-free": "管理员",
		"dotcover":  "官网", "resharper": "官网", "resharper-cpp": "官网",
	} {
		if err := s.Start(key); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Start(%q): expected error containing %q, got %v", key, want, err)
		}
	}
	if len(s.Jobs()) != 0 {
		t.Error("rejected installs must not create jobs")
	}
}
