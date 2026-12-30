# DevKit 与 PortKit

两个独立的 macOS 应用，均使用 [MyGo](https://mygo.run/zh)、SwiftUI 和 AppKit，最低支持 macOS 13。应用各自拥有入口、配置、图标和原生模块，共用仓库根目录的 Go 依赖。

| 应用 | 目录 | 版本 | 应用标识符 |
| --- | --- | --- | --- |
| DevKit | `packages/devkit` | 0.1.2 | `com.lonewolfyx.devkit` |
| PortKit | `packages/portkit` | 0.1.0 | `com.lonewolfyx.portkit` |

## 打开应用

在仓库根目录执行 `make build`，再打开需要的应用。也可以直接双击对应的 `.app`。

```sh
open "packages/devkit/build/darwin-$(go env GOARCH)/DevKit.app"
open "packages/portkit/build/darwin-$(go env GOARCH)/PortKit.app"
```

本机测试包使用临时签名，未进行 Developer ID 签名和 Apple 公证。运行已构建的应用无需安装 Go 或 Xcode。

## PortKit

PortKit 通过系统 `lsof` 查看当前账户可见的 TCP 监听和 UDP 本地绑定。可按范围和协议筛选、按列排序，或用 ⌘F 搜索端口、进程、PID 和路径。⌘R 或底部状态栏按钮可手动刷新。在设置中可切换外观，或开启窗口活跃时每 5 秒自动刷新。

列表显示进程工作目录，右键可复制本地地址、PID、项目路径或可执行文件路径。结束进程前，确认框会列出同一进程的相关端口。PortKit 复核用户、进程启动时间、可执行路径和端口后发送 SIGTERM，再检查端口是否释放。PortKit 不提权、不强制结束进程。

## DevKit

- **探索**  首页按开发必备、人工智能、终端与远程连接、接口与网络调试、开发环境与版本控制、产品与设计展示推荐工具。点击软件图标或名称查看详情。“开发必备”的“查看全部”打开完整目录，其他板块则打开对应的工具列表。左侧搜索支持名称、分类、开发商和用途。
- **已安装**  通过 macOS 的应用注册信息、应用目录和常见命令目录识别软件。桌面应用可直接打开，命令行工具可通过 `--version` 验证。命令行检测包含 Homebrew、MacPorts、nvm、Volta 和常见用户目录，不加载 shell 启动脚本。存在多个 nvm 版本时，实际使用的命令以详情中显示的路径为准。
- **下载管理**  显示排队、进度和结果。最多同时下载两个安装包，Homebrew 安装串行进行。下载及排队任务可取消。清除已结束的任务记录会保留下载的文件。关闭有任务的窗口会继续在后台执行。退出前会提示未完成的任务。
- **设置**  左下角齿轮可切换外观、查看 Homebrew 状态和下载目录。

| 快捷键 | 操作 |
| --- | --- |
| ⌘1、⌘2、⌘3 | 探索、已安装、下载管理 |
| ⌘F | 搜索当前页 |
| ⌘R | 重新检测软件 |
| ⇧⌘S | 收起或展开侧边栏 |
| ⌘, | 打开设置 |

## 软件范围

| 分类 | 软件 | 获取方式 |
| --- | --- | --- |
| 开发（JetBrains） | CLion、DataGrip、dotMemory、dotTrace、GoLand、IntelliJ IDEA、PhpStorm、PyCharm、Rider、RubyMine、RustRover、WebStorm | 下载当前芯片对应的官方稳定版 DMG，校验大小和 SHA-256 后在访达中查看 |
| 开发（JetBrains） | dotCover、ReSharper、ReSharper C++ | 在详情页前往官网，查看扩展或命令行工具的使用方式 |
| 开发 | Visual Studio Code | Homebrew |
| 小程序 | 微信开发者工具、HBuilderX | Homebrew |
| 数据库管理 | Navicat Premium | Homebrew |
| 接口调试 | Postman、Apifox | Homebrew |
| 浏览器与网络调试 | Google Chrome、Proxyman | Homebrew |
| 版本控制 | Git、Sourcetree、Graphite、Beyond Compare、KDiff3 | Graphite 前往官网，其余通过 Homebrew 安装 |
| 开发环境（前端） | npm、pnpm | Homebrew 安装，npm 随 Node.js 提供 |
| 开发环境（后端） | MAMP、MAMP PRO | Homebrew 安装，两个版本共用安装包，分别检测 |
| 开发环境（运维） | OrbStack | Homebrew 安装 |
| 终端与远程连接 | Termius、Warp、Windows App | Homebrew |
| 人工智能（AI 编程助手） | Codex、Claude Code、Claude Desktop | Homebrew |
| 人工智能（AI 配套服务） | ZCode、Kiro、Antigravity IDE、Qoder、Qoder CN、TRAE CN、千问、WorkBuddy AI | Homebrew |
| 人工智能（AI 辅助工具） | AgentBar、CC Switch | Homebrew，AgentBar 仅支持 Apple Silicon |
| 图形设计 | Figma、Sketch、ExcalidrawZ | Homebrew |
| 产品与项目管理 | Axure RP、Xmind | Homebrew |
| 笔记与知识管理 | Obsidian、Sublime Text、Typora、有道云笔记 | Homebrew |
| 网络代理 | Clash Verge | Homebrew |
| 系统工具 | Mole、Purge、The Unarchiver | Homebrew，Mole 桌面版使用 `mole-app` |

JetBrains 安装包保存在 `~/Downloads/DevKit/`，用户自行挂载并安装。在已安装的软件详情中同样可以下载新包。下载中断后可重试，当前版本会从头下载。任务记录位于 `~/Library/Application Support/DevKit/tasks.json`。

支持 [Homebrew](https://brew.sh/zh-cn/) 的软件在用户确认命令后安装。MAMP、MAMP PRO 和 Windows App 需要管理员授权，界面提供可复制到终端执行的命令。未检测到 Homebrew 时提供厂商官网入口。涉及付费授权、登录或额外系统权限的步骤需要用户自行完成。

## 开发和验证

项目固定使用 [MyGo v1.0.0-beta.18](https://github.com/egoist/mygo/tree/v1.0.0-beta.18) 与 Go 1.27.3。使用支持自动获取工具链的 Go 和 Swift 6 工具链即可构建，首次需要网络访问 Go 模块代理。无需 Node.js 或 WebView。

```sh
make dev                    # DevKit 开发模式
make dev APP=portkit        # PortKit 开发模式
make run                    # 构建并打开 DevKit
make run APP=portkit        # 构建并打开 PortKit
make build                  # 构建两个应用
make build-app APP=portkit  # 单独构建 PortKit，APP=devkit 可单独构建 DevKit
make test                   # 本地单元和集成测试
make check                  # 检查两个 Swift 原生模块，运行 Go vet 和并发检测
make live                   # 在线核对 12 个 JetBrains 下载源
make package                # 验证签名，在各自 build 目录生成 ZIP
```

也可以在对应应用目录运行 `go tool mygo dev` 或 `go tool mygo build -skip-dmg`。根目录的 `pnpm dev`、`pnpm dev:portkit`、`pnpm build` 和 `pnpm build:portkit` 调用相同的 Make 目标。

测试仅向测试启动的子进程发送退出请求。软件安装测试使用临时代替程序核对命令参数，下载测试使用内存中的样本校验取消、同名保护、校验失败处理和记录恢复。

| 位置 | 职责 |
| --- | --- |
| `packages/devkit/internal/devkit` | 软件目录、命令检测、任务执行和下载校验 |
| `packages/devkit/modules/desktop` | DevKit 的 MyGo 接口和 SwiftUI 页面 |
| `packages/portkit/internal/ports` | 端口扫描、进程身份校验和退出请求 |
| `packages/portkit/modules/ports` | PortKit 的 MyGo 接口和 SwiftUI 窗口 |
| `packages/shared` | 两个应用共用的 SwiftUI 组件 |

各应用的 `main.go` 管理窗口、菜单和单实例，`mygo.json` 配置打包信息，`resources` 存放应用资源。修改原生接口后，运行 `make check` 让 MyGo 重新生成 Go 和 Swift 绑定。图标和专题插画见[美术资源说明](docs/artwork.md)。
