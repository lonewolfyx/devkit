# DevKit

面向 macOS 开发者的软件目录、安装队列与本机端口管理器。当前版本为 0.1.2，使用 MyGo、SwiftUI 和 AppKit。最低部署版本为 macOS 13，本次已在 Apple Silicon 的 macOS 15.7.3 上运行验证。

## 打开应用

在本项目根目录执行以下命令，也可以直接双击 `build/darwin-arm64/DevKit.app`。

```sh
open build/darwin-arm64/DevKit.app
```

本机测试包使用临时签名，未进行 Developer ID 签名和 Apple 公证。运行已构建的应用无需安装 Go 或 Xcode。

## 使用

- **探索**  点击专题、软件图标或名称查看详情。点“查看全部”可以浏览完整目录。左侧搜索支持名称、分类、开发商和用途。
- **已安装**  通过 macOS 的应用注册信息、应用目录和常见命令目录识别软件。桌面应用可直接打开，命令行工具可通过 `--version` 验证。命令行检测包含 Homebrew、MacPorts、nvm、Volta 和常见用户目录，不加载 shell 启动脚本。存在多个 nvm 版本时，实际使用的命令以详情中显示的路径为准。
- **下载管理**  显示排队、进度和结果。最多同时下载两个安装包，Homebrew 安装串行进行。下载及排队任务可取消。清除已结束的任务记录会保留下载的文件。关闭有任务的窗口会继续在后台执行。退出前会提示未完成的任务。
- **端口管理**  使用系统 `lsof` 查看当前账户可见的 TCP 监听和 UDP 本地绑定，支持协议筛选、搜索、按列排序和复制本地地址。选择一条记录可以查看进程路径。退出确认框列出同一进程的相关端口。执行前会复核所属用户、运行时间、可执行路径和端口，再发送 SIGTERM 并复查。DevKit 不提权、不强制结束进程。
- **设置**  左下角齿轮可切换外观、查看 Homebrew 状态和下载目录，或启用端口页每 5 秒刷新。

| 快捷键 | 操作 |
| --- | --- |
| ⌘1、⌘2、⌘3、⌘4 | 探索、已安装、下载管理、端口管理 |
| ⌘F | 搜索当前页 |
| ⌘R | 重新检测软件或刷新端口 |
| ⇧⌘S | 收起或展开侧边栏 |
| ⌘, | 打开设置 |

## 软件范围

| 分类 | 软件 | 获取方式 |
| --- | --- | --- |
| JetBrains | WebStorm、IntelliJ IDEA、PyCharm、PhpStorm、RustRover、DataGrip | 下载当前芯片对应的官方稳定版 DMG，校验大小和 SHA-256 后在访达中查看 |
| 前端工具 | npm、pnpm | Homebrew 的 node（含 npm）与 pnpm |
| 小程序 | 微信开发者工具 | wechatwebdevtools |
| 图形设计 | Figma | figma |
| Git 工具 | Git、Sourcetree | git、sourcetree |
| 数据库 | Navicat Premium | navicat-premium |
| AI 编程 | Codex 桌面版、Claude Code 命令行、ZCode | codex-app、claude-code、zcode |

JetBrains 安装包保存在 `~/Downloads/DevKit/`，用户自行挂载并安装。在已安装的软件详情中同样可以下载新包。下载中断后可重试，当前版本会从头下载。任务记录位于 `~/Library/Application Support/DevKit/tasks.json`。

其他软件在用户确认界面中列出的命令后由 [Homebrew](https://brew.sh/zh-cn/) 安装，软件包来自固定目录。未检测到 Homebrew 时提供厂商官网入口。涉及付费授权、登录或额外系统权限的步骤需要用户自行完成。

## 开发和验证

项目固定使用 [MyGo v1.0.0-beta.18](https://github.com/egoist/mygo/tree/v1.0.0-beta.18) 与 Go 1.27.3。使用支持自动获取工具链的 Go 和 Swift 6 工具链即可构建，首次需要网络访问 Go 模块代理。无需 Node.js 或 WebView。

```sh
make dev       # MyGo 开发模式
make run       # 生成本机架构的应用包并打开
make test      # 本地单元和集成测试
make check     # 编译 Swift 原生模块，检查 Go，运行并发检测
make live      # 在线核对 6 个 JetBrains 下载源，不下载完整安装包
make package   # 在 build 下生成本地测试用 ZIP
```

测试仅向测试启动的子进程发送退出请求。软件安装测试使用临时代替程序核对命令参数，下载测试使用内存中的样本校验取消、同名保护、校验失败处理和记录恢复。

| 位置 | 职责 |
| --- | --- |
| `main.go` | MyGo 应用生命周期、菜单、窗口、快捷键、单实例 |
| `internal/devkit` | 软件目录、命令检测、任务执行、下载校验、进程管理和测试 |
| `modules/desktop/desktop.go` | MyGo 原生模块的类型接口 |
| `modules/desktop/swift/Sources/Desktop` | AppKit 容器与 SwiftUI 页面 |
| `resources` | 应用图标、软件图标、专题图 |

修改原生接口后由 MyGo 重新生成 `desktop_native.go` 和 `Desktop.mygo.swift`。两张专题插画以[探索设计稿](DevKit-探索.png)为参考，生成记录见[美术资源说明](docs/artwork.md)。第三方图标仅用于识别对应产品。
