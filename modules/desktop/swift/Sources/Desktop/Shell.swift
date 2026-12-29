import AppKit
import SwiftUI

private final class WindowHandle: NSView {
    override var mouseDownCanMoveWindow: Bool { true }
    override func mouseDown(with event: NSEvent) {
        if event.clickCount == 2 { window?.zoom(nil) } else { window?.performDrag(with: event) }
    }
}

struct DragArea: NSViewRepresentable {
    func makeNSView(context: Context) -> NSView { WindowHandle() }
    func updateNSView(_ nsView: NSView, context: Context) {}
}

struct TitleBarLayout {
    static let buttonSize: CGFloat = 28
    var height: CGFloat = 52
    var controlsWidth: CGFloat = 0

    var toggleLeading: CGFloat { controlsWidth + 20 }
    var actionsLeading: CGFloat { toggleLeading + Self.buttonSize + 12 }
}

struct DevKitView: View {
    @ObservedObject var model: WorkspaceModel
    @AppStorage("appearance") private var appearance = "system"

    var body: some View {
        GeometryReader { proxy in
            HStack(spacing: 0) {
                if model.sidebar {
                    NavigationPane(model: model)
                        .frame(width: min(220, max(190, (proxy.size.width * 0.19).rounded())))
                }
                GeometryReader { frame in
                    mainContent(width: frame.size.width, height: frame.size.height)
                }
                .background(Color(nsColor: .textBackgroundColor))
            }
        }
        .overlay(alignment: .topLeading) {
            ToolbarControl(
                icon: "sidebar.left", hint: model.sidebar ? "隐藏侧边栏  ⇧⌘S" : "显示侧边栏  ⇧⌘S",
                font: .system(size: 17), color: .primary.opacity(0.7)
            ) {
                model.navigate("sidebar")
            }
            .frame(height: model.titleBar.height)
            .padding(.leading, model.titleBar.toggleLeading)
        }
        .ignoresSafeArea()
        .accentColor(.blue)
        .foregroundStyle(.primary)
        .overlay(alignment: .bottom) {
            if !model.toast.isEmpty {
                Text(model.toast).font(.system(size: 13, weight: .medium))
                    .padding(.horizontal, 17).padding(.vertical, 10)
                    .background(.regularMaterial, in: Capsule())
                    .shadow(color: .black.opacity(0.12), radius: 10, y: 3)
                    .padding(.bottom, 22).allowsHitTesting(false)
            }
        }
        .environment(\.locale, Locale(identifier: "zh_CN"))
        .sheet(item: $model.panel) { panel in
            switch panel {
            case .product(let product): ProductPanel(model: model, product: product)
            case .settings: SettingsPanel(model: model)
            }
        }
        .alert(item: $model.notice) { message in
            Alert(title: Text("DevKit"), message: Text(message.message), dismissButton: .default(Text("好")))
        }
        .task {
            setAppearance()
            await model.reload()
        }
        .onReceive(NotificationCenter.default.publisher(for: NSApplication.didBecomeActiveNotification)) { _ in
            Task { await model.reload() }
        }
        .onChange(of: appearance) { _ in setAppearance() }
        .onExitCommand {
            if model.isSearching {
                model.search = ""
            } else if model.section != "explore" {
                model.jump("explore")
            }
        }
    }

    func setAppearance() {
        switch appearance {
        case "light": NSApp.appearance = NSAppearance(named: .aqua)
        case "dark": NSApp.appearance = NSAppearance(named: .darkAqua)
        default: NSApp.appearance = nil
        }
    }

    private var titleDetail: String {
        if !model.isSearching {
            switch model.section {
            case "ports": return "TCP 与 UDP"
            case "downloads":
                let active = model.jobs.filter(\.active).count
                if active > 0 { return "\(active) 个任务进行中" }
                return model.jobs.isEmpty ? "暂无任务" : "\(model.jobs.count) 个任务"
            default: break
            }
        }
        return "\(model.visibleProducts.count) 款工具"
    }

    @ViewBuilder func mainContent(width: CGFloat, height: CGFloat) -> some View {
        let inset = min(40, max(22, (width * 0.033).rounded()))
        let toolbarInset = max(14, inset - 6)
        let available = max(0, width - inset * 2)
        VStack(spacing: 0) {
            HStack(spacing: 10) {
                if model.section == "all" && !model.isSearching {
                    ToolbarControl(icon: "chevron.left", hint: "返回探索") { model.jump("explore") }
                }
                VStack(alignment: .leading, spacing: 0) {
                    Text(model.title).font(.system(size: 13, weight: .semibold))
                        .accessibilityAddTraits(.isHeader)
                    Text(titleDetail).font(.system(size: 11)).foregroundStyle(.secondary)
                }
                .lineLimit(1).allowsHitTesting(false)
                Spacer(minLength: 8)
                if model.isSearching {
                    Button("完成") { model.search = "" }.buttonStyle(.plain).foregroundColor(.blue)
                } else {
                    switch model.section {
                    case "explore":
                        HStack(spacing: 4) {
                            ToolbarControl(icon: "chevron.left", hint: "上一组推荐") {
                                let count = Discovery.stories.count
                                model.page = (model.page + count - 1) % count
                            }
                            ToolbarControl(icon: "chevron.right", hint: "下一组推荐") {
                                model.page = (model.page + 1) % Discovery.stories.count
                            }
                        }
                    case "downloads":
                        Button("打开下载文件夹", action: model.openDownloads).disabled(model.environment == nil)
                        Button("清除记录", action: model.clear).disabled(
                            !model.jobs.contains(where: { !$0.active })
                        )
                        .help("只清除已结束的记录，保留安装包")
                    case "ports":
                        ToolbarControl(icon: "arrow.clockwise", hint: "刷新端口  ⌘R") { model.refreshRequest += 1 }
                    default:
                        ToolbarControl(icon: "arrow.clockwise", hint: "重新检测  ⌘R") {
                            Task {
                                await model.reload()
                                model.show("已重新检测本机软件")
                            }
                        }
                    }
                }
            }
            .frame(height: model.titleBar.height)
            .padding(.leading, model.sidebar ? 12 : model.titleBar.actionsLeading)
            .padding(.trailing, toolbarInset)
            .background(DragArea())
            Divider()

            if model.section == "ports" && !model.isSearching {
                PortManager(model: model).padding(.horizontal, inset).padding(.top, 18)
            } else {
                ScrollView(.vertical, showsIndicators: true) {
                    Group {
                        if model.isSearching {
                            library(available: available)
                        } else if model.section == "explore" {
                            Discovery(model: model, width: available, height: height)
                        } else if model.section == "downloads" {
                            DownloadView(model: model)
                        } else {
                            library(available: available)
                        }
                    }
                    .frame(width: available, alignment: .leading)
                    .padding(.top, 20).padding(.bottom, 24)
                    .frame(maxWidth: .infinity)
                }.id(model.section + (model.isSearching ? "search" : ""))
            }
        }
        .frame(width: width, height: height, alignment: .top)
    }

    @ViewBuilder func library(available: CGFloat) -> some View {
        if model.visibleProducts.isEmpty {
            EmptyContent(
                icon: model.isSearching ? "magnifyingglass" : "square.stack.3d.up",
                title: model.isSearching ? "没有找到相关软件" : "尚未检测到已安装的软件",
                detail: model.isSearching ? "换个名称、分类或开发商试试。" : "浏览软件目录，选择要安装的工具。"
            ) {
                Button("浏览全部软件") { model.jump("all") }
            }
        } else {
            AppShelf(model: model, products: model.visibleProducts, width: available, showInfo: true)
        }
    }
}

struct ToolbarControl: View {
    var icon: String
    var hint: String
    var font: Font = .system(size: 14, weight: .medium)
    var color: Color = .secondary
    var action: () -> Void
    @State private var hover = false
    var body: some View {
        Button(action: action) {
            Image(systemName: icon).font(font)
                .foregroundStyle(color)
                .frame(width: TitleBarLayout.buttonSize, height: TitleBarLayout.buttonSize)
                .background(Color.primary.opacity(hover ? 0.07 : 0), in: RoundedRectangle(cornerRadius: 6))
                .contentShape(Rectangle())
        }.buttonStyle(.plain).onHover { hover = $0 }.help(hint).accessibilityLabel(hint)
    }
}

struct NavigationPane: View {
    @ObservedObject var model: WorkspaceModel
    @Environment(\.colorScheme) var scheme
    @FocusState private var focused: Bool
    let top = [
        ("explore", "探索", "safari"), ("installed", "已安装", "checkmark.square"),
        ("downloads", "下载管理", "arrow.down.circle"), ("ports", "端口管理", "square.3.layers.3d"),
    ]
    let categories = [
        ("JetBrains", "chevron.left.forwardslash.chevron.right"), ("前端工具", "globe"), ("小程序", "link"),
        ("图形设计", "paintbrush"), ("Git 工具", "point.3.connected.trianglepath.dotted"), ("数据库", "cylinder"),
        ("AI 编程", "sparkles"),
    ]

    var body: some View {
        GeometryReader { geo in
            let rowHeight = max(30, min(36, floor((geo.size.height - 202) / 11)))
            VStack(spacing: 0) {
                DragArea().frame(height: model.titleBar.height)
                HStack(spacing: 7) {
                    Image(systemName: "magnifyingglass").font(.system(size: 13)).foregroundStyle(.secondary)
                    TextField("搜索", text: $model.search).font(.system(size: 13))
                        .textFieldStyle(.plain).focused($focused)
                        .onSubmit {
                            if model.visibleProducts.count == 1, let p = model.visibleProducts.first {
                                model.panel = .product(p)
                            }
                        }
                        .onExitCommand {
                            model.search = ""
                            focused = false
                        }
                    if !model.search.isEmpty {
                        Button {
                            model.search = ""
                        } label: {
                            Image(systemName: "xmark.circle.fill").foregroundStyle(.secondary)
                        }
                        .buttonStyle(.plain).help("清除搜索")
                    }
                }
                .padding(.horizontal, 8).frame(height: 28)
                .background(
                    Color.primary.opacity(scheme == .light ? 0.055 : 0.09),
                    in: RoundedRectangle(cornerRadius: 6)
                )
                .overlay(
                    RoundedRectangle(cornerRadius: 6).stroke(
                        focused ? Color.accentColor.opacity(0.75) : Color.primary.opacity(0.08),
                        lineWidth: focused ? 2 : 0.5)
                )
                .padding(.bottom, geo.size.height < 675 ? 12 : 18)
                .onChange(of: model.focusRequest) { value in focused = value > 0 }
                .onChange(of: model.section) { _ in focused = false }
                .onAppear {
                    DispatchQueue.main.async { focused = model.focusRequest > 0 }
                }

                ForEach(top, id: \.0) { key, label, symbol in
                    let count = key == "downloads" ? model.jobs.filter(\.active).count : 0
                    SidebarItem(
                        name: label, symbol: symbol, selected: model.section == key && !model.isSearching,
                        height: rowHeight, count: count
                    ) {
                        focused = false
                        model.jump(key)
                    }
                }
                Text("分类").font(.system(size: 12, weight: .semibold)).foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity, alignment: .leading).padding(.leading, 8)
                    .padding(.top, geo.size.height < 675 ? 14 : 22).padding(.bottom, 5)
                ForEach(categories, id: \.0) { name, symbol in
                    SidebarItem(
                        name: name, symbol: symbol, selected: model.section == name && !model.isSearching,
                        height: rowHeight, count: 0
                    ) {
                        focused = false
                        model.jump(name)
                    }
                }
                Spacer(minLength: 10)
                HStack(spacing: 7) {
                    Image(nsImage: NSApp.applicationIconImage).resizable().frame(width: 32, height: 32)
                    Text("DevKit").font(.system(size: 14, weight: .medium))
                    Spacer()
                    Button {
                        model.panel = .settings
                    } label: {
                        Image(systemName: "gearshape").font(.system(size: 17)).foregroundStyle(.secondary)
                            .frame(width: 28, height: 28)
                    }.buttonStyle(.plain).help("设置  ⌘,")
                }.padding(.horizontal, 4).padding(.bottom, 14)
            }.padding(.horizontal, 10)
        }
        // MyGo supplies the native sidebar material behind this neutral tint.
        .background(Color(white: scheme == .light ? 0.94 : 0.27).opacity(0.68))
        .overlay(alignment: .trailing) { Divider() }
    }
}

struct SidebarItem: View {
    let name: String
    let symbol: String
    let selected: Bool
    let height: CGFloat
    let count: Int
    let perform: () -> Void
    @State private var hover = false
    var body: some View {
        Button(action: perform) {
            HStack(spacing: 7) {
                Image(systemName: symbol).font(.system(size: 16))
                    .frame(width: 18).foregroundColor(.blue)
                Text(name).font(.system(size: 14))
                Spacer()
                if count > 0 { Text("\(count)").font(.caption).foregroundColor(.secondary) }
            }
            .padding(.horizontal, 7)
            .frame(maxWidth: .infinity, minHeight: height)
            .background(
                Color.primary.opacity(selected ? 0.09 : (hover ? 0.045 : 0)),
                in: RoundedRectangle(cornerRadius: 6, style: .continuous)
            )
            .contentShape(Rectangle())
        }.buttonStyle(.plain).onHover { hover = $0 }.accessibilityLabel(name)
            .accessibilityAddTraits(selected ? .isSelected : [])
    }
}

struct EmptyContent<Controls: View>: View {
    var icon: String
    var title: String
    var detail: String
    @ViewBuilder var controls: () -> Controls
    var body: some View {
        VStack(spacing: 10) {
            Image(systemName: icon).font(.system(size: 39)).foregroundStyle(.secondary).padding(.bottom, 6)
            Text(title).font(.title3).fontWeight(.semibold)
            Text(detail).foregroundStyle(.secondary).multilineTextAlignment(.center)
            controls().padding(.top, 7)
        }.padding(.vertical, 100).frame(maxWidth: .infinity)
    }
}
