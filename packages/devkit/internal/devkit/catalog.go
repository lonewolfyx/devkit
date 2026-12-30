package devkit

import (
	"fmt"
	"runtime"
	"slices"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

// The order of groups and products also defines the sidebar and library order.
func group(name, symbol string, products []desktop.Product) []desktop.Product {
	for i := range products {
		p := &products[i]
		p.Group, p.GroupSymbol = name, symbol
		if len(p.BundleIDs) > 0 {
			p.Cask = p.BrewPackage != ""
			if len(p.AppNames) == 0 {
				p.AppNames = []string{p.Name + ".app"}
			}
		}
	}
	return products
}

func jetWebsite(key, name, caption, summary, page string) desktop.Product {
	return desktop.Product{
		Key: key, Name: name, Subtitle: caption, Summary: summary,
		Vendor: "JetBrains", Website: "https://www.jetbrains.com/" + page + "/download/",
	}
}

func jet(key, name, caption, summary, code, bundle, page string) desktop.Product {
	p := jetWebsite(key, name, caption, summary, page)
	p.Website += "#section=mac"
	p.BundleIDs = []string{"com.jetbrains." + bundle}
	p.JetCode = code
	return p
}

func arm64Cask(name string) string {
	if runtime.GOARCH == "arm64" {
		return name
	}
	return ""
}

var catalog = slices.Concat(
	group("开发", "hammer", []desktop.Product{
		jet("clion", "CLion", "C / C++ 开发", "使用 CMake 构建 C 和 C++ 项目，分析代码、调试程序和运行测试。", "CL", "CLion", "clion"),
		jet("datagrip", "DataGrip", "数据库开发", "连接多种数据库，编写 SQL，查看表结构与查询结果。", "DG", "datagrip", "datagrip"),
		jetWebsite("dotcover", "dotCover", ".NET 测试覆盖率", "分析 .NET 单元测试的代码覆盖率。在 macOS 上可直接在 Rider 中使用，也可从官网获取命令行工具。", "dotcover"),
		jet("dotmemory", "dotMemory", ".NET 内存分析", "比较 .NET 应用的内存快照，查看对象引用并定位内存泄漏。", "DM", "dotmemory", "dotmemory"),
		jet("dottrace", "dotTrace", ".NET 性能分析", "分析 .NET 应用的函数调用、耗时和线程活动，定位性能瓶颈。", "DP", "dottrace", "profiler"),
		jet("goland", "GoLand", "Go 开发", "编写和调试 Go 程序，管理 Go 模块，运行单元测试与性能分析。", "GO", "goland", "go"),
		jet("idea", "IntelliJ IDEA", "Java 开发", "开发 Java 和 Kotlin 应用，管理构建、测试与调试流程。", "IIU", "intellij", "idea"),
		jet("phpstorm", "PhpStorm", "PHP 开发", "面向 PHP 和 Web 项目的集成开发环境，支持代码导航、重构与测试。", "PS", "PhpStorm", "phpstorm"),
		jet("pycharm", "PyCharm", "Python 开发", "管理 Python 解释器和虚拟环境，编写、运行与调试 Python 程序。", "PCP", "pycharm", "pycharm"),
		jetWebsite("resharper", "ReSharper", ".NET 代码分析", "为 .NET 项目提供代码检查、快速修复和重构功能。在 macOS 上可通过 VS Code 扩展使用。", "resharper"),
		jetWebsite("resharper-cpp", "ReSharper C++", "C++ 代码分析", "为 Windows 上的 Visual Studio 提供 C++ 代码检查、导航和重构功能。", "resharper-cpp"),
		jet("rider", "Rider", ".NET 开发", "使用 C# 和 .NET 开发跨平台应用，调试 Unity 游戏与后端服务。", "RD", "rider", "rider"),
		jet("rubymine", "RubyMine", "Ruby 开发", "开发和调试 Ruby 与 Rails 应用，管理依赖并运行测试。", "RM", "rubymine", "ruby"),
		jet("rustrover", "RustRover", "Rust 开发", "使用 Cargo 构建、分析、测试和调试 Rust 项目。", "RR", "rustrover", "rust"),
		jet("webstorm", "WebStorm", "前端开发", "编写、重构和调试 JavaScript 与 TypeScript 项目，支持主流前端框架。", "WS", "WebStorm", "webstorm"),
		{
			Key: "vscode", Name: "Visual Studio Code", Subtitle: "代码编辑器",
			Summary: "微软的 VS Code 编辑器支持多种编程语言，可通过扩展配置调试器、格式化工具和语言服务。",
			Vendor:  "Microsoft", Website: "https://code.visualstudio.com/download",
			BundleIDs: []string{"com.microsoft.VSCode"}, BrewPackage: "visual-studio-code",
		},
	}),
	group("小程序(傻逼)", "square.grid.2x2", []desktop.Product{
		{
			Key: "wechat", Name: "微信开发者工具", Subtitle: "小程序开发",
			Summary: "开发和调试微信小程序，模拟不同设备上的运行效果。",
			Vendor:  "腾讯", Website: "https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html",
			BundleIDs: []string{"com.tencent.webplusdevtools"}, AppNames: []string{"wechatwebdevtools.app", "微信开发者工具.app"},
			BrewPackage: "wechatwebdevtools",
		},
		{
			Key: "hbuilderx", Name: "HBuilderX", Subtitle: "跨平台应用开发",
			Summary: "开发 Web 和 uni-app 项目，在真机或模拟器上调试应用与小程序。",
			Vendor:  "DCloud", Website: "https://dcloud.io/hbuilderx.html",
			BundleIDs: []string{"io.dcloud.HBuilderX"}, BrewPackage: "hbuilderx",
		},
	}),
	group("数据库管理", "cylinder", []desktop.Product{
		{
			Key: "navicat", Name: "Navicat Premium", Subtitle: "数据库管理",
			Summary: "连接多种数据库，设计表结构，编写 SQL，进行数据迁移与同步。",
			Vendor:  "PremiumSoft", Website: "https://www.navicat.com.cn/download/navicat-premium",
			BundleIDs: []string{"com.navicat.NavicatPremium"}, BrewPackage: "navicat-premium",
		},
	}),
	group("接口调试", "arrow.left.arrow.right", []desktop.Product{
		{
			Key: "postman", Name: "Postman", Subtitle: "API 调试与测试",
			Summary: "构建和发送 API 请求，管理环境变量与请求集合，编写自动化测试。",
			Vendor:  "Postman", Website: "https://www.postman.com/downloads/",
			BundleIDs: []string{"com.postmanlabs.mac"}, BrewPackage: "postman",
		},
		{
			Key: "apifox", Name: "Apifox", Subtitle: "API 设计与协作",
			Summary: "设计接口、编写 API 文档、生成 Mock 数据，并与团队协作调试和测试接口。",
			Vendor:  "Apifox", Website: "https://apifox.com/",
			BundleIDs: []string{"cn.apifox.app"}, BrewPackage: "apifox",
		},
	}),
	group("浏览器与网络调试", "globe", []desktop.Product{
		{
			Key: "chrome", Name: "Google Chrome", Subtitle: "浏览器与开发者工具",
			Summary: "使用谷歌浏览器内置的 Chrome DevTools 检查页面结构、调试脚本并分析网络请求与性能。",
			Vendor:  "Google", Website: "https://www.google.com/chrome/",
			BundleIDs: []string{"com.google.Chrome"}, BrewPackage: "google-chrome",
		},
		{
			Key: "proxyman", Name: "Proxyman", Subtitle: "HTTP 抓包与分析",
			Summary: "查看应用的 HTTP 和 HTTPS 请求，检查响应内容，重放请求并调试网络问题。",
			Vendor:  "Proxyman", Website: "https://proxyman.com/",
			BundleIDs: []string{"com.proxyman.NSProxy"}, BrewPackage: "proxyman",
		},
	}),
	group("版本控制", "point.3.connected.trianglepath.dotted", []desktop.Product{
		{
			Key: "git", Name: "Git", Subtitle: "版本控制",
			Summary: "在命令行中跟踪代码变更，管理分支，协同开发和合并代码。",
			Vendor:  "Git", Website: "https://git-scm.com/download/mac", Command: "git", BrewPackage: "git",
		},
		{
			Key: "sourcetree", Name: "Sourcetree", Subtitle: "Git 图形客户端",
			Summary: "用图形界面浏览提交历史、比较差异、暂存改动和合并分支。",
			Vendor:  "Atlassian", Website: "https://www.sourcetreeapp.com/",
			BundleIDs: []string{"com.torusknot.SourceTreeNotMAS"}, BrewPackage: "sourcetree",
		},
		{
			Key: "graphite", Name: "Graphite", Subtitle: "代码审查与协作",
			Summary: "在菜单栏跟踪 GitHub 拉取请求（PR）和代码审查进度。请按官网说明配置 Graphite CLI，再下载菜单栏应用。",
			Vendor:  "Graphite", Website: "https://www.graphite.com/docs/menu-bar-app",
			BundleIDs: []string{"com.electron.withgraphite"},
		},
		{
			Key: "beyond-compare", Name: "Beyond Compare", Subtitle: "文件与目录比较",
			Summary: "对比两个目录或文件的内容，逐项合并修改，也可以同步文件夹。",
			Vendor:  "Scooter Software", Website: "https://www.scootersoftware.com/",
			BundleIDs: []string{"com.ScooterSoftware.BeyondCompare"}, BrewPackage: "beyond-compare",
		},
		{
			Key: "kdiff3", Name: "KDiff3", Subtitle: "三方比较与合并",
			Summary: "比较两份或三份文件与目录，查看逐行差异并解决 Git 合并冲突。",
			Vendor:  "KDE", Website: "https://apps.kde.org/kdiff3/",
			BundleIDs: []string{"org.kde.KDiff3"}, AppNames: []string{"kdiff3.app"},
			BrewPackage: "kdiff3",
		},
	}),
	group("开发环境", "shippingbox", []desktop.Product{
		{
			Key: "npm", Name: "npm", Subtitle: "Node.js 包管理器",
			Summary: "安装和管理 JavaScript 依赖。npm 随 Node.js 一起提供，安装时会一并安装 Node.js。",
			Vendor:  "npm", Website: "https://nodejs.org/zh-cn/download", Command: "npm", BrewPackage: "node",
		},
		{
			Key: "pnpm", Name: "pnpm", Subtitle: "包管理器",
			Summary: "用共享的依赖存储节省磁盘空间，管理单个项目或多包工作区。",
			Vendor:  "pnpm", Website: "https://pnpm.io/zh/installation", Command: "pnpm", BrewPackage: "pnpm",
		},
		{
			Key: "mamp", Name: "MAMP PRO", Subtitle: "本地 Web 环境",
			Summary: "在本机配置 PHP、MySQL、Apache 或 Nginx，管理多个开发站点。官方安装包同时包含 MAMP 和 MAMP PRO。",
			Vendor:  "MAMP GmbH", Website: "https://www.mamp.info/en/downloads/",
			BundleIDs: []string{"de.appsolute.mamppro"}, AppNames: []string{"MAMP PRO.app", "MAMP PRO/MAMP PRO.app"},
			BrewPackage: "mamp", RequiresAdmin: true,
		},
		{
			Key: "orbstack", Name: "OrbStack", Subtitle: "容器与虚拟机",
			Summary: "在 Mac 上运行 Docker 容器和 Linux 虚拟机，管理镜像、网络和本地服务。安装后打开应用完成配置。",
			Vendor:  "OrbStack", Website: "https://orbstack.dev/download",
			BundleIDs: []string{"dev.kdrag0n.MacVirt"}, BrewPackage: "orbstack",
		},
		{
			Key: "mamp-free", Name: "MAMP", Subtitle: "本地 Web 环境 · 普通版",
			Summary: "在本机启动 Apache 或 Nginx、PHP 和 MySQL，测试网站。普通版与 MAMP PRO 共用安装包。",
			Vendor:  "MAMP GmbH", Website: "https://www.mamp.info/en/downloads/",
			BundleIDs: []string{"de.appsolute.MAMP"}, AppNames: []string{"MAMP/MAMP.app", "MAMP.app"},
			BrewPackage: "mamp", RequiresAdmin: true,
		},
	}),
	group("终端与远程连接", "terminal", []desktop.Product{
		{
			Key: "termius", Name: "Termius", Subtitle: "SSH 客户端",
			Summary: "管理远程主机和 SSH 连接，通过 SFTP 在本机和服务器之间传输文件。",
			Vendor:  "Termius", Website: "https://www.termius.com/download/macos",
			BundleIDs: []string{"com.termius-dmg.mac", "com.termius.mac"}, BrewPackage: "termius",
		},
		{
			Key: "warp", Name: "Warp", Subtitle: "智能终端",
			Summary: "在终端中按区块查看命令与输出，使用 AI 辅助编写命令和排查错误。",
			Vendor:  "Warp", Website: "https://www.warp.dev/terminal",
			BundleIDs: []string{"dev.warp.Warp-Stable"}, BrewPackage: "warp",
		},
		{
			Key: "windows-app", Name: "Windows App", Subtitle: "远程桌面",
			Summary: "使用微软远程桌面协议（RDP）连接 Windows 电脑，访问云电脑和远程工作区。",
			Vendor:  "Microsoft", Website: "https://learn.microsoft.com/zh-cn/windows-app/whats-new?tabs=macos",
			BundleIDs: []string{"com.microsoft.rdc.macos"}, BrewPackage: "windows-app", RequiresAdmin: true,
		},
	}),
	group("人工智能", "sparkles", []desktop.Product{
		{
			Key: "codex", Name: "Codex", Subtitle: "OpenAI",
			Summary: "使用 Codex 桌面应用处理编码任务、并行工作和审阅修改。这里管理的是 Mac 桌面版，命令行版本可独立使用。",
			Vendor:  "OpenAI", Website: "https://openai.com/codex/",
			BundleIDs: []string{"com.openai.codex"}, BrewPackage: "codex-app",
		},
		{
			Key: "claude", Name: "Claude Code", Subtitle: "命令行编程助手",
			Summary: "在终端中阅读项目、修改代码并执行开发任务。安装后使用 claude 命令启动。",
			Vendor:  "Anthropic", Website: "https://claude.com/product/claude-code",
			Command: "claude", BrewPackage: "claude-code", Cask: true,
		},
		{
			Key: "zcode", Name: "ZCode", Subtitle: "AI 编程",
			Summary: "在 ZCode 桌面端启动编程智能体并管理项目任务。",
			Vendor:  "Z.ai", Website: "https://zcode.z.ai/",
			BundleIDs: []string{"dev.zcode.app"}, BrewPackage: "zcode",
		},
		{
			Key: "claude-desktop", Name: "Claude Desktop", Subtitle: "桌面 AI 助手",
			Summary: "在 Claude Desktop 中对话、分析文档、撰写内容和辅助编程。",
			Vendor:  "Anthropic", Website: "https://claude.com/download",
			BundleIDs: []string{"com.anthropic.claudefordesktop"}, AppNames: []string{"Claude.app"},
			BrewPackage: "claude",
		},
		{
			Key: "kiro", Name: "Kiro", Subtitle: "AI 编程环境",
			Summary: "将需求整理为设计和开发任务，在编辑器中使用 AI 辅助实现、测试与审查代码。",
			Vendor:  "AWS", Website: "https://kiro.dev/downloads/",
			BundleIDs: []string{"dev.kiro.desktop"}, BrewPackage: "kiro",
		},
		{
			Key: "agentbar", Name: "AgentBar", Subtitle: "Codex 用量监控",
			Summary: "在菜单栏查看 Codex 的剩余额度和重置时间。需要 Apple Silicon 芯片和已登录的 Codex。",
			Vendor:  "lonewolfyx", Website: "https://github.com/codex-ecosystem/codex-agent-bar",
			BundleIDs: []string{"com.lonewolfyx.AgentBar"}, BrewPackage: arm64Cask("codex-ecosystem/tap/codex-agent-bar"),
		},
		{
			Key: "cc-switch", Name: "CC Switch", Subtitle: "AI 配置管理",
			Summary: "管理 Claude Code、Codex 等 AI 编程工具的模型、服务商与配置，在不同配置之间切换。",
			Vendor:  "farion1231", Website: "https://github.com/farion1231/cc-switch",
			BundleIDs: []string{"com.ccswitch.desktop"}, BrewPackage: "cc-switch",
		},
		{
			Key: "antigravity-ide", Name: "Antigravity IDE", Subtitle: "AI 编程环境",
			Summary: "在编辑器中让编程智能体阅读项目、修改代码并运行测试，逐项检查改动。",
			Vendor:  "Google", Website: "https://antigravity.google/product/antigravity-ide",
			BundleIDs: []string{"com.google.antigravity-ide"}, BrewPackage: "antigravity-ide",
		},
		{
			Key: "qoder", Name: "Qoder", Subtitle: "AI 编程助手 · 国际版",
			Summary: "结合项目代码回答问题，规划跨文件修改并审阅智能体生成的代码。",
			Vendor:  "Qoder", Website: "https://qoder.com/",
			BundleIDs: []string{"com.qoder.app"}, BrewPackage: "qoder",
		},
		{
			Key: "qoder-cn", Name: "Qoder CN", Subtitle: "AI 编程助手 · 中国版",
			Summary: "使用 Qoder 中国版理解项目结构、补全代码并协助排查错误。",
			Vendor:  "Qoder", Website: "https://qoder.cn/",
			BundleIDs: []string{"com.qodercn.app", "com.aliyun.lingma.ide"}, BrewPackage: "qoder-cn",
		},
		{
			Key: "trae-cn", Name: "TRAE CN", Subtitle: "AI 编程环境 · 中国版",
			Summary: "通过对话生成和修改代码，结合编辑器、终端与预览检查运行效果。",
			Vendor:  "字节跳动", Website: "https://www.trae.com.cn/",
			BundleIDs: []string{"cn.trae.app"}, AppNames: []string{"Trae CN.app"},
			BrewPackage: "trae-cn",
		},
		{
			Key: "workbuddy-ai", Name: "WorkBuddy AI", Subtitle: "AI 办公助手",
			Summary: "用自然语言安排办公任务，整理本地文件、汇总资料和生成文档。",
			Vendor:  "腾讯", Website: "https://www.workbuddy.ai/",
			BundleIDs: []string{"com.workbuddy.workbuddy-ai"}, BrewPackage: "workbuddy-ai",
		},
		{
			Key: "qianwen", Name: "千问", Subtitle: "桌面 AI 助手",
			Summary: "使用千问（Qianwen）进行问答、分析文档、提炼要点和辅助写作。",
			Vendor:  "阿里巴巴", Website: "https://www.qianwen.com/qianwen",
			BundleIDs: []string{"com.alibaba.tongyi"}, AppNames: []string{"Qianwen.app", "千问.app"},
			BrewPackage: "qianwen",
		},
	}),
	group("图形设计", "paintbrush", []desktop.Product{
		{
			Key: "figma", Name: "Figma", Subtitle: "界面设计与协作",
			Summary: "制作界面与交互原型，与团队一起审阅设计、查看组件和交付细节。",
			Vendor:  "Figma", Website: "https://www.figma.com/downloads/",
			BundleIDs: []string{"com.figma.Desktop"}, BrewPackage: "figma",
		},
		{
			Key: "sketch", Name: "Sketch", Subtitle: "界面与矢量设计",
			Summary: "绘制矢量图形、设计应用界面，使用组件库和交互原型与团队协作。",
			Vendor:  "Sketch", Website: "https://www.sketch.com/downloads/mac/",
			BundleIDs: []string{"com.bohemiancoding.sketch3"}, BrewPackage: "sketch",
		},
		{
			Key: "excalidrawz", Name: "ExcalidrawZ", Subtitle: "手绘风格白板",
			Summary: "用 Excalidraw 绘制流程图、架构图与界面草图，管理和导出画布。",
			Vendor:  "Chocoford", Website: "https://excalidrawz.chocoford.com/",
			BundleIDs: []string{"com.chocoford.excalidraw"}, BrewPackage: "excalidrawz",
		},
	}),
	group("产品与项目管理", "list.bullet.rectangle", []desktop.Product{
		{
			Key: "axure", Name: "Axure RP", Subtitle: "交互原型设计",
			Summary: "用交互原型演示产品流程，标注页面逻辑并整理需求说明。",
			Vendor:  "Axure", Website: "https://www.axure.com/download",
			BundleIDs: []string{"com.axure.AxureRP11", "com.axure.AxureRP10"}, AppNames: []string{"Axure RP 11.app", "Axure RP 10.app"},
			BrewPackage: "axure-rp",
		},
		{
			Key: "xmind", Name: "Xmind", Subtitle: "思维导图",
			Summary: "使用思维导图梳理需求、拆解项目任务、整理会议记录和产品规划。",
			Vendor:  "Xmind", Website: "https://xmind.com/download/",
			BundleIDs: []string{"net.xmind.vana.app"}, BrewPackage: "xmind",
		},
	}),
	group("笔记与知识管理", "note.text", []desktop.Product{
		{
			Key: "obsidian", Name: "Obsidian", Subtitle: "本地知识库",
			Summary: "在本地编写 Markdown 笔记，用双向链接、标签与关系图谱组织知识。",
			Vendor:  "Obsidian", Website: "https://obsidian.md/download",
			BundleIDs: []string{"md.obsidian"}, BrewPackage: "obsidian",
		},
		{
			Key: "sublime-text", Name: "Sublime Text", Subtitle: "文本与代码编辑",
			Summary: "快速编辑笔记、配置文件和代码，使用多光标、语法高亮与跨文件搜索。",
			Vendor:  "Sublime HQ", Website: "https://www.sublimetext.com/download",
			BundleIDs: []string{"com.sublimetext.4"}, BrewPackage: "sublime-text",
		},
		{
			Key: "typora", Name: "Typora", Subtitle: "Markdown 编辑器",
			Summary: "直接在文档中预览 Markdown 排版，编辑表格、公式和代码块。",
			Vendor:  "AppMakes", Website: "https://typora.io/",
			BundleIDs: []string{"abnerworks.Typora"}, BrewPackage: "typora",
		},
		{
			Key: "youdaonote", Name: "有道云笔记", Subtitle: "云端笔记与同步",
			Summary: "记录笔记、收藏网页和整理文档，在多台设备之间同步资料。",
			Vendor:  "网易有道", Website: "https://note.youdao.com/",
			BundleIDs: []string{"ynote-desktop", "com.youdao.note.YoudaoNoteMac"}, BrewPackage: "youdaonote",
		},
	}),
	group("网络代理", "network", []desktop.Product{
		{
			Key: "clash-verge", Name: "Clash Verge", Subtitle: "网络代理管理",
			Summary: "使用 Clash Verge Rev 管理代理配置与分流规则，查看网络连接和流量。",
			Vendor:  "Clash Verge Rev", Website: "https://www.clashverge.dev/",
			BundleIDs: []string{"io.github.clash-verge-rev.clash-verge-rev"}, BrewPackage: "clash-verge-rev",
		},
	}),
	group("系统工具", "wrench.and.screwdriver", []desktop.Product{
		{
			Key: "mole", Name: "Mole", Subtitle: "磁盘分析与清理",
			Summary: "查看磁盘空间分布，定位大文件，清理缓存和已卸载应用的残留文件。",
			Vendor:  "Tw93", Website: "https://mole.fit/",
			BundleIDs: []string{"com.tw93.MoleApp"}, BrewPackage: "mole-app",
		},
		{
			Key: "purge", Name: "Purge", Subtitle: "缓存清理",
			Summary: "扫描应用缓存和临时文件，确认清单后将选中的文件移到废纸篓。",
			Vendor:  "Jithin Sabu", Website: "https://purgemac.com/",
			BundleIDs: []string{"io.getpurge.app"}, BrewPackage: "purge",
		},
		{
			Key: "the-unarchiver", Name: "The Unarchiver", Subtitle: "压缩文件解压",
			Summary: "在访达中解压 ZIP、RAR、7z 等格式的压缩包，设置解压位置和文件名编码。",
			Vendor:  "MacPaw", Website: "https://theunarchiver.com/",
			BundleIDs: []string{"com.macpaw.site.theunarchiver", "cx.c3.theunarchiver"}, BrewPackage: "the-unarchiver",
		},
	}),
)

func (*Service) Catalog() []desktop.Product { return catalog }

func product(key string) (desktop.Product, error) {
	for _, p := range catalog {
		if p.Key == key {
			return p, nil
		}
	}
	return desktop.Product{}, fmt.Errorf("未收录此工具")
}
