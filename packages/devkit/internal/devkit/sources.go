package devkit

import "strings"

// The UI supplies a catalog key only. Keep download endpoints, the permitted
// redirect hosts and any release selection rules together in this list.
type downloadSource struct {
	key, format string
	url         string   // Official package or release feed. {arch} expands to arm64 or x64.
	intelURL    string   // Only needed when the vendor uses different names.
	hosts       []string // Additional hosts, scoped to this product.
	resolve     releaseResolver
	arch        string // Set on the copy returned by sourceFor.
}

var downloadList = [...]downloadSource{
	jetBrains("clion", "CL"),
	jetBrains("datagrip", "DG"),
	jetBrains("dotmemory", "DM"),
	jetBrains("dottrace", "DP"),
	jetBrains("goland", "GO"),
	jetBrains("idea", "IIU"),
	jetBrains("phpstorm", "PS"),
	jetBrains("pycharm", "PCP"),
	jetBrains("rider", "RD"),
	jetBrains("rubymine", "RM"),
	jetBrains("rustrover", "RR"),
	jetBrains("webstorm", "WS"),
	{
		key: "vscode", format: "dmg",
		url:     "https://update.code.visualstudio.com/api/update/darwin-{arch}-dmg/stable/latest",
		hosts:   []string{"vscode.download.prss.microsoft.com", "vscode.download.microsoft.com"},
		resolve: updateRelease,
	},
	{
		key: "wechat", format: "dmg",
		url:      "https://servicewechat.com/wxa-dev-logic/download_redirect?type=darwin_arm64&from=mpwiki&download_version=0",
		intelURL: "https://servicewechat.com/wxa-dev-logic/download_redirect?type=darwin&from=mpwiki&download_version=0",
		hosts:    []string{"dldir1.qq.com", "devtools.wxqcloud.qq.com.cn"},
	},
	{
		key: "hbuilderx", format: "dmg",
		url:     "https://download1.dcloud.net.cn/hbuilderx/release.json",
		hosts:   []string{"download.dcloud.io", "qiniu-ecdn.dcloud.net.cn"},
		resolve: hbuilderRelease,
	},
	{key: "navicat", format: "dmg", url: "https://dn.navicat.com/download/navicat17_premium_cs.dmg"},
	{
		key: "postman", format: "zip",
		url:      "https://dl.pstmn.io/download/latest/osx_arm64",
		intelURL: "https://dl.pstmn.io/download/latest/osx_64",
	},
	{
		key: "apifox", format: "zip-dmg",
		url:      "https://file-assets.apifox.com/download/Apifox-macOS-arm64-latest.zip",
		intelURL: "https://file-assets.apifox.com/download/Apifox-macOS-latest.zip",
	},
	{key: "chrome", format: "dmg", url: "https://dl.google.com/chrome/mac/universal/stable/GGRO/googlechrome.dmg"},
	{
		key: "proxyman", format: "dmg", url: "https://proxyman.com/release/osx/Proxyman_latest.dmg",
		hosts: []string{"assets.proxyman.com", "download.proxyman.com"},
	},
	{
		key: "sourcetree", format: "zip", url: "https://www.sourcetreeapp.com/",
		hosts:   []string{"product-downloads.atlassian.com"},
		resolve: pageLink(`https://product-downloads\.atlassian\.com/software/sourcetree/ga/Sourcetree_[0-9._]+\.zip`),
	},
	{key: "graphite", format: "dmg", url: "https://system-tray-app-releases-prod.s3.us-west-2.amazonaws.com/latest/Graphite-menu-bar.dmg"},
	{
		key: "beyond-compare", format: "zip", url: "https://www.scootersoftware.com/download",
		resolve: pageLink(`/files/BCompareOSX-[0-9.]+\.zip`),
	},
	{
		key: "kdiff3", format: "dmg", url: "https://download.kde.org/stable/kdiff3/",
		// Pin a KDE mirror for the DMG. Fetch its digest from the release server.
		hosts:   []string{"sakura-tokyo.mirrors.kde.org"},
		resolve: kdeRelease("https://sakura-tokyo.mirrors.kde.org/kde/ftp/stable/kdiff3/"),
	},
	{key: "npm", format: "pkg", url: "https://nodejs.org/dist/index.json", resolve: nodeLTS},
	githubRelease("pnpm", "tar.gz", "pnpm/pnpm", `pnpm-darwin-{arch}\.tar\.gz`),
	mampSource("mamp"),
	{
		key: "orbstack", format: "dmg",
		url:      "https://orbstack.dev/download/stable/latest/arm64",
		intelURL: "https://orbstack.dev/download/stable/latest/amd64",
		hosts:    []string{"cdn-updates.orbstack.dev"},
	},
	mampSource("mamp-free"),
	{
		key: "termius", format: "dmg",
		url:      "https://autoupdate.termius.com/mac-arm64/Termius.dmg",
		intelURL: "https://autoupdate.termius.com/mac/Termius.dmg",
	},
	{key: "warp", format: "dmg", url: "https://app.warp.dev/download?package=dmg", hosts: []string{"releases.warp.dev"}},
	{
		key: "windows-app", format: "pkg", url: "https://go.microsoft.com/fwlink/?linkid=868963",
		hosts: []string{"res.public.onecdn.static.microsoft", "officecdnmac.microsoft.com", "download.microsoft.com"},
	},
	{
		key: "codex", format: "zip", url: "https://persistent.oaistatic.com/codex-app-prod/appcast.xml",
		intelURL: "https://persistent.oaistatic.com/codex-app-prod/appcast-x64.xml",
		resolve:  chatGPTRelease,
	},
	{key: "claude", format: "binary", url: "https://downloads.claude.ai/claude-code-releases/stable", resolve: claudeCodeRelease},
	{
		key: "zcode", format: "dmg", url: "https://zcode.z.ai/", hosts: []string{"cdn-zcode.z.ai"},
		resolve: pageLink(`https://cdn-zcode\.z\.ai/zcode/electron/releases/[0-9.]+/macos-{arch}/ZCode-[0-9.]+-mac-{arch}\.dmg`),
	},
	{
		key: "claude-desktop", format: "zip", url: "https://downloads.claude.ai/releases/darwin/universal/RELEASES.json",
		resolve: electronRelease,
	},
	{
		key: "kiro", format: "dmg", url: "https://prod.download.desktop.kiro.dev/stable/metadata-dmg-darwin-{arch}-stable.json",
		resolve: electronRelease,
	},
	githubRelease("cc-switch", "dmg", "farion1231/cc-switch", `CC-Switch-v[0-9.]+-macOS\.dmg`),
	{
		key: "antigravity-ide", format: "dmg", url: "https://antigravity.google/download/",
		hosts:   []string{"edgedl.me.gvt1.com", "dl.google.com"},
		resolve: pageLink(`https://edgedl\.me\.gvt1\.com/edgedl/release2/[a-z0-9]+/antigravity/stable/[0-9.-]+/darwin-{arm-or-x64}/Antigravity%20IDE\.dmg`),
	},
	{key: "qoder", format: "zip", url: "https://download.qoder.com/qoder-app/releases/latest/Qoder-mac-{arch}.zip"},
	{key: "qoder-cn", format: "zip", url: "https://static.qoder.com.cn/qoder-app/releases/latest/Qoder-CN-mac-{arch}.zip"},
	{
		key: "trae-cn", format: "dmg", url: "https://api.trae.cn/icube/api/v1/native/version/trae/cn/latest",
		hosts:   []string{"lf-cdn.trae.com.cn"},
		resolve: pageLink(`https://lf-cdn\.trae\.com\.cn/obj/trae-com-cn/pkg/app/releases/stable/[0-9.]+/darwin/TRAE_CN-darwin-{arch}\.dmg`),
	},
	{
		key: "workbuddy-ai", format: "zip", url: "https://www.workbuddy.ai/v2/update?platform=workbuddy-darwin-{arch}",
		hosts:   []string{"download.workbuddystatic-intl.com", "codebuddy-1328495429.cos.accelerate.myqcloud.com"},
		resolve: updateRelease,
	},
	{
		key: "qianwen", format: "dmg", url: "https://www.qianwen.com/qianwen",
		hosts:   []string{"qianwen-portal-cdn.tongyi.com"},
		resolve: pageLink(`https://qianwen-portal-cdn\.tongyi\.com/native/app/[0-9.]+/darwin/universal/qwenclient_setup_[0-9.]+\.dmg`),
	},
	{
		key: "figma", format: "zip", url: "https://desktop.figma.com/mac-arm/Figma.zip",
		intelURL: "https://desktop.figma.com/mac/Figma.zip",
	},
	{
		key: "sketch", format: "zip", url: "https://www.sketch.com/downloads/mac/", hosts: []string{"download.sketch.com"},
		resolve: pageLink(`https://download\.sketch\.com/sketch-[0-9.-]+\.zip`),
	},
	githubRelease("excalidrawz", "dmg", "chocoford/ExcalidrawZ", `ExcalidrawZ\.[0-9.]+\.dmg`),
	{
		key: "axure", format: "dmg", url: "https://d3uii9pxdigrx1.cloudfront.net/AxureRP-Setup-arm64.dmg",
		intelURL: "https://d3uii9pxdigrx1.cloudfront.net/AxureRP-Setup.dmg",
	},
	{
		key: "xmind", format: "dmg", url: "https://xmind.app/zen/download/mac_{arch}/",
		hosts: []string{"dl3.xmind.app", "dl3.xmind.net"},
	},
	githubRelease("obsidian", "dmg", "obsidianmd/obsidian-releases", `Obsidian-[0-9.]+\.dmg`),
	{
		key: "sublime-text", format: "zip", url: "https://www.sublimetext.com/updates/4/stable_update_check",
		hosts:   []string{"download.sublimetext.com"},
		resolve: sublimeRelease("https://download.sublimetext.com/sublime_text_build_%d_mac.zip"),
	},
	{key: "typora", format: "dmg", url: "https://downloads.typora.io/mac/Typora.dmg", hosts: []string{"downloads.typoraio.cn"}},
	{
		key: "youdaonote", format: "dmg",
		url:      "https://artifact.lx.netease.com/download/ynote-electron/有道云笔记-arm64.dmg",
		intelURL: "https://artifact.lx.netease.com/download/ynote-electron/有道云笔记.dmg",
		hosts:    []string{"cowork-common-public-cdn.lx.netease.com"},
	},
	githubRelease("clash-verge", "dmg", "clash-verge-rev/clash-verge-rev", `Clash\.Verge_[0-9.]+_{aarch64-or-x64}\.dmg`),
	{key: "mole", format: "dmg", url: "https://mole.fit/Mole.dmg", hosts: []string{"cdn.tw93.fun"}},
	githubRelease("purge", "dmg", "jithin-sabu/purge-app", `Purgev[0-9.]+\.dmg`),
	{key: "the-unarchiver", format: "dmg", url: "https://dl.devmate.com/com.macpaw.site.theunarchiver/TheUnarchiver.dmg"},
}

func sourceFor(key, arch string) (downloadSource, bool) {
	for _, s := range downloadList {
		if s.key != key {
			continue
		}
		switch arch {
		case "arm64":
			s.arch = "arm64"
		case "amd64":
			s.arch = "x64"
			if s.intelURL != "" {
				s.url = s.intelURL
			}
		default:
			return downloadSource{}, false
		}
		s.url = strings.ReplaceAll(s.url, "{arch}", s.arch)
		return s, true
	}
	return downloadSource{}, false
}

func (s downloadSource) expand(pattern string) string {
	if s.arch == "arm64" {
		return strings.NewReplacer("{arch}", "arm64", "{arm-or-x64}", "arm", "{aarch64-or-x64}", "aarch64", "{mamp-chip}", "Apple-chip").Replace(pattern)
	}
	return strings.NewReplacer("{arch}", "x64", "{arm-or-x64}", "x64", "{aarch64-or-x64}", "x64", "{mamp-chip}", "Intel-x86").Replace(pattern)
}

func jetBrains(key, code string) downloadSource {
	return downloadSource{
		key: key, format: "dmg",
		url:   "https://data.services.jetbrains.com/products/releases?code=" + code + "&latest=true&type=release",
		hosts: []string{"download.jetbrains.com", "download-cdn.jetbrains.com"}, resolve: jetBrainsRelease,
	}
}

func githubRelease(key, format, repo, pattern string) downloadSource {
	return downloadSource{
		key: key, format: format, url: "https://api.github.com/repos/" + repo + "/releases/latest",
		hosts:   []string{"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"},
		resolve: githubAsset("https://github.com/"+repo+"/releases/download/", pattern),
	}
}

func mampSource(key string) downloadSource {
	return downloadSource{
		key: key, format: "pkg", url: "https://www.mamp.info/en/downloads/",
		hosts:   []string{"downloads.mamp.info"},
		resolve: pageLink(`https://downloads\.mamp\.info/MAMP-PRO/macOS/MAMP-PRO/MAMP-MAMP-PRO-[0-9.]+-{mamp-chip}\.pkg`),
	}
}
