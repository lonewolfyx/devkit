package devkit

import (
	"fmt"

	"github.com/lonewolfyx/devkit/packages/devkit/modules/desktop"
)

func jet(key, name, caption, summary, code, bundle, page string) desktop.Product {
	return desktop.Product{
		Key: key, Name: name, Group: "JetBrains", Subtitle: caption, Summary: summary,
		Vendor: "JetBrains", Website: "https://www.jetbrains.com/" + page + "/download/#section=mac",
		BundleIDs: []string{"com.jetbrains." + bundle}, AppNames: []string{name + ".app"}, JetCode: code,
	}
}

var catalog = []desktop.Product{
	jet("webstorm", "WebStorm", "前端开发", "编写、重构和调试 JavaScript 与 TypeScript 项目，支持主流前端框架。", "WS", "WebStorm", "webstorm"),
	jet("idea", "IntelliJ IDEA", "Java 开发", "开发 Java 和 Kotlin 应用，管理构建、测试与调试流程。", "IIU", "intellij", "idea"),
	jet("pycharm", "PyCharm", "Python 开发", "管理 Python 解释器和虚拟环境，编写、运行与调试 Python 程序。", "PCP", "pycharm", "pycharm"),
	jet("phpstorm", "PhpStorm", "PHP 开发", "面向 PHP 和 Web 项目的集成开发环境，支持代码导航、重构与测试。", "PS", "PhpStorm", "phpstorm"),
	jet("rustrover", "RustRover", "Rust 开发", "使用 Cargo 构建、分析、测试和调试 Rust 项目。", "RR", "rustrover", "rust"),
	jet("datagrip", "DataGrip", "数据库开发", "连接多种数据库，编写 SQL，查看表结构与查询结果。", "DG", "datagrip", "datagrip"),
	{Key: "npm", Name: "npm", Group: "前端工具", Subtitle: "Node.js 包管理器", Summary: "安装和管理 JavaScript 依赖。npm 随 Node.js 一起提供，安装时会一并安装 Node.js。", Vendor: "npm", Website: "https://nodejs.org/zh-cn/download", Command: "npm", BrewPackage: "node"},
	{Key: "pnpm", Name: "pnpm", Group: "前端工具", Subtitle: "包管理器", Summary: "用共享的依赖存储节省磁盘空间，管理单个项目或多包工作区。", Vendor: "pnpm", Website: "https://pnpm.io/zh/installation", Command: "pnpm", BrewPackage: "pnpm"},
	{Key: "wechat", Name: "微信开发者工具", Group: "小程序", Subtitle: "小程序开发", Summary: "开发和调试微信小程序，模拟不同设备上的运行效果。", Vendor: "腾讯", Website: "https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html", BundleIDs: []string{"com.tencent.webplusdevtools"}, AppNames: []string{"wechatwebdevtools.app", "微信开发者工具.app"}, BrewPackage: "wechatwebdevtools", Cask: true},
	{Key: "figma", Name: "Figma", Group: "图形设计", Subtitle: "界面设计与协作", Summary: "制作界面与交互原型，与团队一起审阅设计、查看组件和交付细节。", Vendor: "Figma", Website: "https://www.figma.com/downloads/", BundleIDs: []string{"com.figma.Desktop"}, AppNames: []string{"Figma.app"}, BrewPackage: "figma", Cask: true},
	{Key: "git", Name: "Git", Group: "Git 工具", Subtitle: "版本控制", Summary: "在命令行中跟踪代码变更，管理分支，协同开发和合并代码。", Vendor: "Git", Website: "https://git-scm.com/download/mac", Command: "git", BrewPackage: "git"},
	{Key: "sourcetree", Name: "Sourcetree", Group: "Git 工具", Subtitle: "Git 图形客户端", Summary: "用图形界面浏览提交历史、比较差异、暂存改动和合并分支。", Vendor: "Atlassian", Website: "https://www.sourcetreeapp.com/", BundleIDs: []string{"com.torusknot.SourceTreeNotMAS"}, AppNames: []string{"Sourcetree.app"}, BrewPackage: "sourcetree", Cask: true},
	{Key: "navicat", Name: "Navicat", Group: "数据库", Subtitle: "数据库管理", Summary: "通过 Navicat Premium 连接和管理多种数据库。商业软件的试用和授权规则由厂商提供。", Vendor: "PremiumSoft", Website: "https://www.navicat.com/en/download/navicat-premium", BundleIDs: []string{"com.navicat.NavicatPremium"}, AppNames: []string{"Navicat Premium.app"}, BrewPackage: "navicat-premium", Cask: true},
	{Key: "codex", Name: "Codex", Group: "AI 编程", Subtitle: "OpenAI", Summary: "使用 Codex 桌面应用处理编码任务、并行工作和审阅修改。这里管理的是 Mac 桌面版，命令行版本可独立使用。", Vendor: "OpenAI", Website: "https://openai.com/codex/", BundleIDs: []string{"com.openai.codex"}, AppNames: []string{"Codex.app"}, BrewPackage: "codex-app", Cask: true},
	{Key: "claude", Name: "Claude Code", Group: "AI 编程", Subtitle: "Anthropic", Summary: "在终端中阅读项目、修改代码并执行开发任务。安装后使用 claude 命令启动。", Vendor: "Anthropic", Website: "https://claude.com/product/claude-code", Command: "claude", BrewPackage: "claude-code", Cask: true},
	{Key: "zcode", Name: "ZCode", Group: "AI 编程", Subtitle: "AI 编程", Summary: "在 ZCode 桌面端启动编程智能体并管理项目任务。", Vendor: "Z.ai", Website: "https://zcode.z.ai/", BundleIDs: []string{"dev.zcode.app"}, AppNames: []string{"ZCode.app"}, BrewPackage: "zcode", Cask: true},
}

func (*Service) Catalog() []desktop.Product { return catalog }

func product(key string) (desktop.Product, error) {
	for _, p := range catalog {
		if p.Key == key {
			return p, nil
		}
	}
	return desktop.Product{}, fmt.Errorf("未收录此工具")
}
