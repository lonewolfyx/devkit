import AppKit
import SharedUI
import SwiftUI

struct ProductPanel: View {
    @ObservedObject var model: WorkspaceModel
    let product: Product
    @State private var checking = false
    @State private var problem = ""
    @State private var confirm = false
    @State private var downloadOnly = false
    @State private var copied = false
    var installation: Installation? { model.installed[product.key] }
    var task: Job? { model.job(product.key) }
    var showBrew: Bool { model.hasHomebrew && !product.brewPackage.isEmpty }
    var needsManualInstall: Bool { installation == nil && !model.canInstall(product) }
    var installMethod: String {
        if showBrew { return "Homebrew" }
        switch product.installer {
        case "dmg": return "官方下载 · DMG"
        case "zip": return "官方下载 · ZIP"
        case "zip-dmg": return "官方下载 · ZIP 内含 DMG"
        case "pkg": return "官方 PKG · macOS 安装器"
        case "xcode": return "Apple 命令行工具"
        case "binary", "tar.gz": return "官方命令行安装程序"
        default: return "前往官网获取"
        }
    }
    var installDetails: String {
        switch product.installer {
        case "dmg", "zip-dmg":
            return "DevKit 将挂载磁盘映像，把应用复制到“应用程序”，再推出磁盘映像。如出现许可协议，请在系统窗口中确认。"
        case "zip":
            return "DevKit 将解压官方安装包，把应用复制到“应用程序”。"
        case "pkg":
            return "下载并检查签名后，将打开 macOS 安装器。请按系统提示完成安装和授权。"
        case "xcode":
            return "将通过 macOS 请求安装 Apple 命令行工具，其中包含 Git。请在系统对话框中完成安装。"
        case "binary":
            return "将从 Anthropic 下载 Claude Code 稳定版，校验 SHA-256 后运行官方安装程序。"
        case "tar.gz":
            return "将从 pnpm 官方发布页下载并校验安装包，再运行 pnpm pm setup 配置终端环境。"
        default:
            return "DevKit 将通过 Homebrew 执行以下命令。\n\n\(product.brewCommand)"
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            HStack(spacing: 15) {
                ProductIcon(key: product.key, size: 54)
                VStack(alignment: .leading, spacing: 4) {
                    Text(product.name).font(.system(size: 21, weight: .semibold))
                    Text(product.vendor + "  ·  " + product.group).foregroundStyle(.secondary)
                }
                Spacer()
                Button {
                    model.panel = nil
                } label: {
                    Image(systemName: "xmark.circle.fill").font(.system(size: 21)).foregroundColor(
                        .secondary.opacity(0.65))
                }.buttonStyle(.plain).keyboardShortcut(.cancelAction).help("关闭")
            }
            Text(product.summary).font(.system(size: 14)).lineSpacing(3).fixedSize(
                horizontal: false, vertical: true)
            VStack(alignment: .leading, spacing: 12) {
                if product.canDetectInstallation {
                    LabeledContent("状态") {
                        if let installation {
                            Label(
                                installation.version.isEmpty ? "已安装" : "已安装  \(installation.version)",
                                systemImage: "checkmark.circle.fill"
                            ).foregroundColor(.green)
                        } else {
                            Text("未安装")
                        }
                    }
                    Divider()
                    LabeledContent("平台", value: "macOS · " + model.arch)
                }
                if let item = installation {
                    Divider()
                    LabeledContent("位置") {
                        Button {
                            model.reveal(item.path)
                        } label: {
                            Text((item.path as NSString).abbreviatingWithTildeInPath)
                                .lineLimit(1).truncationMode(.middle)
                                .foregroundColor(.blue)
                        }.buttonStyle(.plain).help(item.path)
                    }
                }
                if !product.canDetectInstallation {
                    LabeledContent("获取方式", value: "前往官网查看使用说明")
                } else if installation == nil {
                    Divider()
                    LabeledContent("安装方式", value: installMethod)
                    if product.hasAppArchive || product.installer == "pkg",
                        let dir = model.environment?.downloads
                    {
                        Divider()
                        LabeledContent("安装包目录", value: (dir as NSString).abbreviatingWithTildeInPath)
                    }
                } else if product.isCommand {
                    Divider()
                    LabeledContent("命令") {
                        Button {
                            copyToClipboard(product.command)
                            copied = true
                        } label: {
                            Text(product.command).font(.system(.body, design: .monospaced))
                            Image(systemName: copied ? "checkmark" : "doc.on.doc")
                        }.buttonStyle(.plain).foregroundColor(.blue).help("复制命令")
                    }
                }
            }.padding(15).background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 12))
            if installation == nil {
                if showBrew {
                    HStack {
                        Text(product.brewCommand).font(.system(.body, design: .monospaced))
                            .textSelection(.enabled).fixedSize(horizontal: false, vertical: true)
                        Spacer()
                        Button {
                            copyToClipboard(product.brewCommand)
                            copied = true
                        } label: {
                            Image(systemName: copied ? "checkmark" : "doc.on.doc")
                        }.buttonStyle(.plain).help("复制安装命令")
                    }
                } else if !product.brewPackage.isEmpty {
                    Text("未检测到 Homebrew，请通过官网下载安装。").foregroundStyle(.secondary)
                } else if !product.installer.isEmpty {
                    Text(installDetails).foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true)
                }
            } else if checking {
                HStack {
                    ProgressView().controlSize(.small)
                    Text("正在执行 \(product.command) --version…")
                }
            }
            if !problem.isEmpty {
                Text(problem).foregroundColor(.red).textSelection(.enabled).fixedSize(
                    horizontal: false, vertical: true)
            }
            HStack(spacing: 10) {
                if !needsManualInstall, let url = URL(string: product.website) {
                    Link(destination: url) { Label("官网", systemImage: "arrow.up.right.square") }
                }
                Spacer()
                if task?.active == true {
                    Button("查看进度") { model.jump("downloads") }.buttonStyle(.borderedProminent)
                } else {
                    if installation != nil {
                        if product.isCommand {
                            Button("再次验证") { Task { await verify() } }.disabled(checking).buttonStyle(
                                .borderedProminent)
                        } else {
                            if product.hasAppArchive {
                                Button("下载最新安装包") {
                                    downloadOnly = true
                                    confirm = true
                                }
                            }
                            Button("打开") { model.primary(product) }.buttonStyle(.borderedProminent)
                        }
                    }
                    if needsManualInstall {
                        if let url = URL(string: product.website) {
                            Link(destination: url) { Label("前往官网", systemImage: "arrow.up.right.square") }
                                .buttonStyle(.bordered).foregroundColor(.accentColor)
                        }
                    } else if installation == nil {
                        if let j = task, !j.file.isEmpty, FileManager.default.fileExists(atPath: j.file) {
                            Button("查看安装包") { model.reveal(j.file) }
                        }
                        Button("安装") {
                            downloadOnly = false
                            confirm = true
                        }.buttonStyle(.borderedProminent)
                    }
                }
            }.controlSize(.large)
        }
        .padding(26).frame(width: 493)
        .task { if product.isCommand && installation != nil { await verify() } }
        .alert(downloadOnly ? "下载 \(product.name) 安装包？" : "安装 \(product.name)？", isPresented: $confirm) {
            Button("取消", role: .cancel) {}
            Button(downloadOnly ? "下载" : "安装") {
                do { try model.start(product, downloadOnly: downloadOnly) } catch { problem = error.devkitMessage }
            }
        } message: {
            Text(downloadOnly ? "将保存适用于 \(model.arch) 的官方安装包。已安装的应用会保留原样。" : installDetails)
        }
    }

    func verify() async {
        guard let old = installation else { return }
        checking = true
        problem = ""
        defer { checking = false }
        do {
            let verified = try await model.backend.verify(key: product.key)
            if !Task.isCancelled {
                model.installed[product.key] = Installation(path: old.path, version: verified)
            }
        } catch {
            if !Task.isCancelled { problem = error.devkitMessage }
        }
    }
}

struct SettingsPanel: View {
    @ObservedObject var model: WorkspaceModel
    @AppStorage("appearance") var appearance = "system"
    var body: some View {
        VStack(spacing: 16) {
            HStack(spacing: 9) {
                Image(nsImage: NSApp.applicationIconImage).resizable().frame(width: 45, height: 45)
                VStack(alignment: .leading) {
                    Text("DevKit").font(.title2.bold())
                    Text(
                        "版本 \(Bundle.main.object(forInfoDictionaryKey:"CFBundleShortVersionString") as? String ?? "开发版") · \(model.arch)"
                    ).foregroundStyle(.secondary)
                }
                Spacer()
            }
            VStack(alignment: .leading, spacing: 14) {
                HStack(spacing: 9) {
                    Text("外观")
                    SegmentedTabs(
                        label: "外观", selection: $appearance,
                        options: [("跟随系统", "system"), ("浅色", "light"), ("深色", "dark")]
                    )
                }
                Divider()
                LabeledContent("Homebrew（AgentBar）") {
                    if model.hasHomebrew {
                        Text(model.environment?.brew ?? "").textSelection(.enabled)
                    } else if let url = URL(string: "https://brew.sh/zh-cn/") {
                        Link("查看安装方式", destination: url)
                    }
                }
                LabeledContent("下载目录") {
                    Button("~/Downloads/DevKit") { model.openDownloads() }.buttonStyle(.plain).foregroundColor(
                        .blue)
                }
            }.padding(16).background(Color.primary.opacity(0.045), in: RoundedRectangle(cornerRadius: 12))
            HStack {
                Text("⌘F 搜索    ⌘R 刷新    ⌘1–3 切换页面").foregroundStyle(.secondary).font(.callout)
                Spacer()
                Button("完成") { model.panel = nil }.keyboardShortcut(.defaultAction)
            }
        }.padding(24).frame(width: 440).onExitCommand { model.panel = nil }
    }
}

struct DownloadView: View {
    @ObservedObject var model: WorkspaceModel
    var body: some View {
        if model.jobs.isEmpty {
            EmptyContent(icon: "arrow.down.circle", title: "暂无下载或安装任务", detail: "下载进度、安装结果和失败原因会显示在这里。") {
                Button("探索软件") { model.jump("explore") }
            }
        } else {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(model.jobs) { j in
                    if let p = model.product(j.key) {
                        TaskEntry(model: model, job: j, product: p)
                        if j.key != model.jobs.last?.key { Divider().padding(.leading, StoreRow.textInset) }
                    }
                }
            }
        }
    }
}

struct TaskEntry: View {
    @ObservedObject var model: WorkspaceModel
    let job: Job
    let product: Product
    func bytes(_ x: Int64) -> String {
        ByteCountFormatter.string(fromByteCount: x, countStyle: .file)
    }
    var body: some View {
        HStack(alignment: .center, spacing: StoreRow.textGap) {
            StoreIcon(key: product.key)
            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Text(product.name).font(.system(size: 14))
                    Text(
                        Date(timeIntervalSince1970: Double(job.started) / 1000),
                        format: .dateTime.month().day().hour().minute()
                    ).foregroundStyle(.tertiary).font(.callout)
                }
                Text(job.message).foregroundColor(job.state == "failed" ? .red : .secondary)
                    .font(.callout).fixedSize(horizontal: false, vertical: true).textSelection(.enabled)
                if job.active {
                    if job.total > 0 && job.state != "installing" {
                        HStack {
                            ProgressView(value: Double(job.done), total: Double(job.total))
                            Text("\(bytes(job.done)) / \(bytes(job.total))").monospacedDigit().font(.caption)
                        }
                    } else {
                        ProgressView().progressViewStyle(.linear).controlSize(.small)
                    }
                }
            }
            Spacer(minLength: 14)
            if job.active {
                if job.state != "installing" {
                    Button("取消") { model.cancel(job) }
                } else {
                    ProgressView().controlSize(.small)
                }
            } else {
                let hasFile = !job.file.isEmpty && FileManager.default.fileExists(atPath: job.file)
                if hasFile {
                    Button("查看安装包") { model.reveal(job.file) }
                }
                if model.installed[product.key] != nil {
                    Button(model.actionText(product)) { model.primary(product) }
                } else if job.state != "success" || !hasFile {
                    Button("重新尝试") { model.panel = .product(product) }
                }
            }
        }.padding(.vertical, 9).frame(minHeight: StoreRow.height)
    }
}
