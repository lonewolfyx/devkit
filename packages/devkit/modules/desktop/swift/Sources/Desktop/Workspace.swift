import AppKit
import SwiftUI

@MainActor func makeWorkspace() -> any Workspace { WorkspaceView(frame: .zero) }

@MainActor final class WorkspaceView: NSView, Workspace {
    private var model: WorkspaceModel?
    func connect(backend: any Backend) {
        let model = WorkspaceModel(backend: backend)
        self.model = model
        let host = NSHostingView(rootView: DevKitView(model: model))
        host.sizingOptions = []
        host.frame = bounds
        host.autoresizingMask = [.width, .height]
        addSubview(host)
    }

    func setTitleBar(height: Int, controlsWidth: Int) {
        model?.titleBar = TitleBarLayout(height: CGFloat(height), controlsWidth: CGFloat(controlsWidth))
    }

    func navigate(destination: String) { model?.navigate(destination) }
}

extension Product: Identifiable {
    public var id: String { key }
    var isCommand: Bool { !command.isEmpty }
    var canDetectInstallation: Bool { isCommand || !bundleIDs.isEmpty }
    var hasJetBrainsDMG: Bool { !jetCode.isEmpty }
    var brewCommand: String { "brew install \(cask ? "--cask " : "")\(brewPackage)" }
}

extension Job: Identifiable {
    public var id: String { key }
    var active: Bool { !["success", "failed", "cancelled"].contains(state) }
}

struct Installation {
    let path: String
    let version: String

    static func locate(_ product: Product) -> Installation? {
        var urls = [URL]()
        for dir in ["/Applications", NSHomeDirectory() + "/Applications"] {
            urls += product.appNames.map { URL(fileURLWithPath: dir + "/" + $0) }
        }
        for id in product.bundleIDs {
            if let app = NSWorkspace.shared.urlForApplication(withBundleIdentifier: id) {
                urls.append(app)
            }
        }
        for url in urls where !url.path.hasPrefix("/Volumes/") && !url.path.contains("/.Trash/") {
            guard let bundle = Bundle(url: url),
                let bundleID = bundle.bundleIdentifier,
                product.bundleIDs.contains(where: { $0.caseInsensitiveCompare(bundleID) == .orderedSame }),
                let executable = bundle.executableURL,
                FileManager.default.isExecutableFile(atPath: executable.path)
            else { continue }
            let version = bundle.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? ""
            return Installation(path: url.path, version: version)
        }
        return nil
    }
}

enum Panel: Identifiable {
    case product(Product)
    case settings
    var id: String {
        if case .product(let p) = self { return p.key }
        return "settings"
    }
}

struct AppNotice: Identifiable {
    let id = UUID()
    let message: String
}

struct ProductCategory: Identifiable {
    let name: String
    let symbol: String
    var products: [Product]
    var id: String { name }
}

@MainActor final class WorkspaceModel: ObservableObject {
    // These collections combine sidebar categories in the order shown on Explore.
    static let collections: [(name: String, groups: [String])] = [
        ("接口与网络调试", ["接口调试", "浏览器与网络调试"]),
        ("开发环境与版本控制", ["开发环境", "版本控制"]),
        ("产品与设计", ["图形设计", "产品与项目管理"]),
    ]

    private static let subcategories: [String: [(name: String, keys: [String])]] = [
        "开发环境": [
            ("前端", ["npm", "pnpm"]),
            ("后端", ["mamp-free", "mamp"]),
            ("运维", ["orbstack"]),
        ],
        "人工智能": [
            ("AI 编程助手", ["codex", "claude", "claude-desktop"]),
            ("AI 配套服务", [
                "zcode", "kiro", "antigravity-ide", "qoder", "qoder-cn", "trae-cn",
                "qianwen", "workbuddy-ai",
            ]),
            ("AI 辅助工具", ["agentbar", "cc-switch"]),
        ],
    ]

    let backend: any Backend
    let products: [Product]
    let categories: [ProductCategory]
    @Published var section = "explore"
    @Published var search = ""
    @Published var sidebar = true
    @Published var titleBar = TitleBarLayout()
    @Published var focusRequest = 0
    @Published var panel: Panel?
    @Published var notice: AppNotice?
    @Published var environment: EnvironmentInfo?
    @Published var installed = [String: Installation]()
    @Published var jobs = [Job]()
    @Published var loading = false
    @Published var toast = ""
    private var jobTask: Task<Void, Never>?
    private var toastTask: Task<Void, Never>?

    init(backend: any Backend) {
        self.backend = backend
        products = backend.catalog()
        var groups = [ProductCategory]()
        for p in products {
            if let index = groups.firstIndex(where: { $0.name == p.group }) {
                groups[index].products.append(p)
            } else {
                groups.append(ProductCategory(name: p.group, symbol: p.groupSymbol, products: [p]))
            }
        }
        categories = groups
        jobs = backend.jobs()
    }

    var title: String {
        if isSearching { return "搜索结果" }
        switch section {
        case "explore": return "探索"
        case "installed": return "已安装"
        case "downloads": return "下载管理"
        case "all": return "全部软件"
        case "JetBrains": return "JetBrains 系列"
        default: return section
        }
    }

    var isSearching: Bool { !search.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
    var isCollection: Bool {
        section == "all" || section == "JetBrains" || Self.collections.contains { $0.name == section }
    }

    var librarySections: [ProductCategory]? {
        guard !isSearching else { return nil }
        if section == "all" { return categories }
        guard let groups = Self.subcategories[section],
            let category = categories.first(where: { $0.name == section })
        else {
            return nil
        }

        var remaining = Dictionary(uniqueKeysWithValues: category.products.map { ($0.key, $0) })
        var sections = groups.map { name, keys in
            ProductCategory(
                name: name, symbol: category.symbol, products: keys.compactMap { remaining.removeValue(forKey: $0) })
        }
        if !remaining.isEmpty {
            let others = category.products.filter { remaining[$0.key] != nil }
            sections.append(ProductCategory(name: "其他", symbol: category.symbol, products: others))
        }
        return sections.filter { !$0.products.isEmpty }
    }

    var visibleProducts: [Product] {
        let text = search.trimmingCharacters(in: .whitespacesAndNewlines)
        if isSearching {
            if let category = categories.first(where: { $0.name == text }) { return category.products }
            return products.filter { p in
                [p.name, p.group, p.vendor, p.subtitle, p.key, p.command, p.brewPackage, p.summary]
                    .contains { $0.localizedCaseInsensitiveContains(text) }
            }
        }
        return products(in: section)
    }

    func products(in section: String) -> [Product] {
        switch section {
        case "installed": return products.filter { installed[$0.key] != nil }
        case "all", "explore": return products
        case "JetBrains": return products.filter { $0.vendor == section }
        default:
            let groups = Self.collections.first { $0.name == section }?.groups ?? [section]
            return groups.flatMap { name in categories.first { $0.name == name }?.products ?? [] }
        }
    }

    func previewProducts(in section: String, excluding featured: Set<String>, limit: Int) -> [Product] {
        // Give each category a slot before filling the rest of the row.
        var represented = Set<String>()
        var picks = [Product]()
        var remaining = [Product]()
        for product in products(in: section) where !featured.contains(product.key) {
            if represented.insert(product.group).inserted {
                picks.append(product)
            } else {
                remaining.append(product)
            }
        }
        return Array((picks + remaining).prefix(limit))
    }

    var arch: String { environment?.arch == "amd64" ? "Intel" : "Apple Silicon" }
    var hasHomebrew: Bool { !(environment?.brew.isEmpty ?? true) }
    func canInstall(_ p: Product) -> Bool {
        p.hasJetBrainsDMG || (hasHomebrew && !p.brewPackage.isEmpty && !p.requiresAdmin)
    }

    func product(_ key: String) -> Product? { products.first { $0.key == key } }
    func job(_ key: String) -> Job? { jobs.first { $0.key == key } }
    func jump(_ destination: String) {
        panel = nil
        search = ""
        section = destination
    }

    func navigate(_ destination: String) {
        if panel != nil { return }
        switch destination {
        case "settings": panel = .settings
        case "refresh":
            Task { await reload() }
        case "sidebar":
            if sidebar {
                search = ""
                focusRequest = 0
            }
            sidebar.toggle()
        case "search":
            sidebar = true
            focusRequest += 1
        default: jump(destination)
        }
    }

    func show(_ message: String) {
        toastTask?.cancel()
        toast = message
        toastTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: 2_500_000_000)
            if !Task.isCancelled { self?.toast = "" }
        }
    }

    func reload() async {
        guard !loading else { return }
        loading = true
        defer { loading = false }
        do {
            let env = try await backend.environment()
            var current = [String: Installation]()
            for product in products {
                if let bin = env.commands[product.key] {
                    let prev = installed[product.key]
                    current[product.key] = Installation(
                        path: bin, version: prev?.path == bin ? prev?.version ?? "" : "")
                } else if !product.bundleIDs.isEmpty {
                    current[product.key] = Installation.locate(product)
                }
            }
            installed = current
            environment = env
            jobs = backend.jobs()
        } catch {
            if !Task.isCancelled { notice = AppNotice(message: error.devkitMessage) }
        }
    }

    func actionText(_ p: Product) -> String {
        if job(p.key)?.active == true { return "进度" }
        if installed[p.key] != nil { return p.isCommand ? "验证" : "打开" }
        if let j = job(p.key), j.state == "success", !j.file.isEmpty,
            FileManager.default.fileExists(atPath: j.file)
        {
            return "查看"
        }
        if p.hasJetBrainsDMG { return "下载" }
        return canInstall(p) ? "安装" : "获取"
    }

    func primary(_ p: Product) {
        if job(p.key)?.active == true {
            jump("downloads")
            return
        }
        if let app = installed[p.key], !p.isCommand {
            NSWorkspace.shared.openApplication(at: URL(fileURLWithPath: app.path), configuration: .init()) {
                [weak self] _, error in
                if let error {
                    Task { @MainActor in
                        self?.notice = AppNotice(message: error.localizedDescription)
                        await self?.reload()
                    }
                }
            }
            panel = nil
            return
        }
        if actionText(p) == "查看", let task = job(p.key) {
            reveal(task.file)
            return
        }
        panel = .product(p)
    }

    func reveal(_ path: String) {
        guard FileManager.default.fileExists(atPath: path) else {
            notice = AppNotice(message: "文件已移动或删除，请重新检测或重新下载。")
            return
        }
        NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: path)])
    }

    func openDownloads() {
        guard let path = environment?.downloads else { return }
        let folder = URL(fileURLWithPath: path)
        do {
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            NSWorkspace.shared.open(folder)
        } catch { notice = AppNotice(message: error.localizedDescription) }
    }

    func start(_ p: Product) throws {
        try backend.start(key: p.key)
        jump("downloads")
        jobs = backend.jobs()
        if jobs.contains(where: { $0.active }) { observeTasks() } else { Task { await reload() } }
    }

    func observeTasks() {
        jobTask?.cancel()
        jobTask = Task { [weak self] in
            repeat {
                try? await Task.sleep(nanoseconds: 450_000_000)
                guard !Task.isCancelled, let self else { return }
                let previous = self.jobs
                self.jobs = self.backend.jobs()
                if self.jobs.contains(where: { j in
                    j.state == "success" && previous.contains { $0.key == j.key && $0.active }
                }) {
                    await self.reload()
                }
            } while self?.jobs.contains(where: { $0.active }) == true
        }
    }

    func cancel(_ job: Job) {
        do { try backend.cancel(key: job.key) } catch { notice = AppNotice(message: error.devkitMessage) }
    }

    func clear() {
        do {
            try backend.clearFinished()
            jobs = backend.jobs()
        } catch { notice = AppNotice(message: error.devkitMessage) }
    }
}

extension Error {
    var devkitMessage: String {
        if let native = self as? NativeError, case .go(let message) = native { return message }
        return localizedDescription
    }
}

func copyToClipboard(_ text: String) {
    NSPasteboard.general.clearContents()
    NSPasteboard.general.setString(text, forType: .string)
}
