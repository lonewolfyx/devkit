import AppKit
import SwiftUI

enum Palette {
    static func adaptive(light: Color, dark: Color) -> Color {
        Color(nsColor: NSColor(name: nil) { appearance in
            let isDark = appearance.bestMatch(from: [.aqua, .darkAqua]) == .darkAqua
            return NSColor(isDark ? dark : light)
        })
    }

    static let background = adaptive(light: .white, dark: Color(white: 0.09))
    static let bar = adaptive(light: Color(white: 0.97), dark: Color(white: 0.105))
    static let border = adaptive(light: Color(white: 0.87), dark: Color(white: 0.19))
    static let muted = adaptive(light: Color(white: 0.36), dark: Color(white: 0.65))
    static let control = adaptive(light: Color(white: 0.94), dark: Color(white: 0.135))
    static let selected = adaptive(light: .white, dark: Color(white: 0.22))
}

private final class WindowHandle: NSView {
    override func mouseDown(with event: NSEvent) {
        if event.clickCount == 2 { window?.zoom(nil) } else { window?.performDrag(with: event) }
    }
}

private struct DragArea: NSViewRepresentable {
    func makeNSView(context: Context) -> NSView { WindowHandle() }
    func updateNSView(_ nsView: NSView, context: Context) {}
}

struct PortManager: View {
    @ObservedObject var model: ManagerModel
    @State private var snapshot = Snapshot(rawLines: 0)
    @State private var selected: String?
    @State private var query = ""
    @State private var scope = "项目服务"
    @State private var transport = "全部"
    @State private var sorting = [KeyPathComparator(\Listener.port)]
    @State private var problem = ""
    @State private var loading = false
    @State private var lastUpdate: Date?
    @State private var pending: Listener?
    @State private var stopping = false
    @State private var settings = false
    @FocusState private var focused: Bool
    @AppStorage("autoRefreshPorts") private var autoRefresh = true
    @AppStorage("appearance") private var appearance = "system"
    @Environment(\.controlActiveState) private var windowState

    private var results: [Listener] {
        let term = query.trimmingCharacters(in: .whitespacesAndNewlines)
        return snapshot.listeners.filter { row in
            (scope == "全部端口" || row.canStop)
                && (transport == "全部" || row.proto == transport)
                && (term.isEmpty || [row.process, "\(row.pid)", row.endpoint, row.proto, row.family,
                                     row.directory, row.executable].contains { $0.localizedCaseInsensitiveContains(term) })
        }.sorted(using: sorting)
    }

    var body: some View {
        content
        .disabled(settings)
        .accessibilityHidden(settings)
        .overlay {
            if settings {
                ZStack {
                    Color.black.opacity(0.48)
                        .onTapGesture { settings = false }
                    PortSettings(autoRefresh: $autoRefresh, appearance: $appearance) {
                        settings = false
                    }
                }.ignoresSafeArea(.container, edges: .top)
            }
        }
        .onAppear { setAppearance() }
        .onChange(of: appearance) { _ in setAppearance() }
        .alert(item: $model.notice) { notice in
            Alert(title: Text("PortKit"), message: Text(notice.message), dismissButton: .default(Text("好")))
        }
        .task { await refresh() }
        .task(id: autoRefresh) {
            guard autoRefresh else { return }
            while !Task.isCancelled {
                do { try await Task.sleep(nanoseconds: 5_000_000_000) } catch { return }
                if pending == nil && !stopping && !settings && windowState != .inactive { await refresh() }
            }
        }
        .onChange(of: model.refreshRequest) { _ in Task { await refresh() } }
        .onChange(of: model.focusRequest) { _ in
            if !settings { focused = true }
        }
        .alert(
            "结束此进程？", isPresented: Binding(get: { pending != nil }, set: { if !$0 { pending = nil } }),
            presenting: pending
        ) { row in
            Button("取消", role: .cancel) {}
            Button("结束进程", role: .destructive) { Task { await stop(row) } }
        } message: { row in
            let ports = Set(snapshot.listeners.filter { $0.pid == row.pid && $0.identity == row.identity }.map(\.port))
            let names = ports.sorted().map(String.init).joined(separator: "、")
            Text("将请求 \(row.process)（PID \(String(row.pid))）正常退出，可能中断正在进行的任务。\n受影响的端口：\(names)。")
        }
    }

    private var content: some View {
        let entries = results
        return VStack(spacing: 0) {
            HStack(spacing: 0) {
                HStack(spacing: 6) {
                    Image(nsImage: NSApp.applicationIconImage)
                        .resizable().scaledToFit().frame(width: 24, height: 24)
                        .accessibilityHidden(true)
                    Text("PortKit").font(.system(size: 14, weight: .bold)).foregroundStyle(.primary)
                    Spacer()
                }
                .padding(.leading, 80)
                .frame(maxHeight: .infinity)
                .background(DragArea())
                Button {
                    focused = false
                    settings = true
                } label: {
                    Image(systemName: "slider.horizontal.3")
                        .font(.system(size: 16, weight: .medium))
                        .frame(width: 32, height: 32)
                }.buttonStyle(.plain).help("设置").accessibilityLabel("设置")
            }
            .padding(.trailing, 11).frame(height: 43).background(Palette.bar)
            separator
            toolbar
            separator
            PortList(entries: entries, selected: $selected, sorting: $sorting, pending: $pending,
                     busy: loading || stopping, model: model)
                .overlay {
                    if !problem.isEmpty {
                        VStack(spacing: 12) {
                            Text(problem).foregroundStyle(.orange)
                            Button("重试") { Task { await refresh() } }
                        }.padding(20).background(Palette.bar, in: RoundedRectangle(cornerRadius: 12))
                    } else if entries.isEmpty && !loading {
                        VStack(spacing: 10) {
                            Text(snapshot.listeners.isEmpty ? "未检测到可见的本地端口" : "没有匹配的端口")
                            if !snapshot.listeners.isEmpty {
                                Button("显示全部端口") {
                                    query = ""
                                    transport = "全部"
                                    scope = "全部端口"
                                }
                            }
                        }
                    }
                }
            separator
            footer(entries)
        }
        .font(.system(size: 12)).foregroundStyle(Palette.muted)
        .ignoresSafeArea(.container, edges: .top)
        .background(Palette.background)
        .overlay(alignment: .bottom) {
            if !model.toast.isEmpty {
                Text(model.toast).foregroundStyle(.primary).padding(.horizontal, 16).padding(.vertical, 9)
                    .background(.regularMaterial, in: Capsule()).padding(.bottom, 52)
                    .allowsHitTesting(false)
            }
        }
    }

    private var separator: some View { Palette.border.frame(height: 1) }

    private func setAppearance() {
        switch appearance {
        case "light": NSApp.appearance = NSAppearance(named: .aqua)
        case "dark": NSApp.appearance = NSAppearance(named: .darkAqua)
        default: NSApp.appearance = nil
        }
    }

    private var toolbar: some View {
        HStack(spacing: 18) {
            FilterControl(label: "范围", options: ["项目服务", "全部端口"], selection: $scope)
                .help("项目服务显示当前用户可结束的进程")
            FilterControl(label: "协议", options: ["全部", "TCP", "UDP"], selection: $transport)
            Spacer(minLength: 8)
            HStack(spacing: 9) {
                Image(systemName: "magnifyingglass")
                TextField("搜索端口、进程、PID 或路径", text: $query)
                    .textFieldStyle(.plain).foregroundStyle(.primary).focused($focused)
                    .onExitCommand {
                        query = ""
                        focused = false
                    }
                if !query.isEmpty {
                    Button { query = "" } label: { Image(systemName: "xmark.circle.fill") }
                        .buttonStyle(.plain).accessibilityLabel("清除搜索")
                }
            }
            .padding(.horizontal, 11).frame(maxWidth: 295).frame(height: 30)
            .background(Palette.control, in: RoundedRectangle(cornerRadius: 7))
            .overlay(RoundedRectangle(cornerRadius: 7).stroke(focused ? Color.blue : Palette.border))
        }
        .padding(.horizontal, 22).frame(height: 57).font(.system(size: 11))
    }

    private func footer(_ entries: [Listener]) -> some View {
        let tcp = snapshot.listeners.filter { $0.proto == "TCP" }.count
        return HStack(spacing: 13) {
            Text("已列出 \(entries.count)")
            Text("TCP \(tcp)")
            Text("UDP \(snapshot.listeners.count - tcp)")
            Text("进程 \(Set(entries.map(\.pid)).count)")
            Spacer()
            Text("原始 \(snapshot.rawLines) 行")
            Text("解析 \(snapshot.listeners.count) 个端口")
            Palette.border.frame(width: 1, height: 13)
            if let lastUpdate {
                Text("上次刷新 \(lastUpdate.formatted(.dateTime.hour(.twoDigits(amPM: .omitted)).minute(.twoDigits).second(.twoDigits).locale(Locale(identifier: "zh_CN"))))")
            }
            Button { Task { await refresh() } } label: {
                if loading {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: "arrow.triangle.2.circlepath")
                }
            }
            .frame(width: 20, height: 24).buttonStyle(.plain).disabled(loading || stopping)
            .help("刷新端口  ⌘R").accessibilityLabel("刷新端口")
        }
        .font(.system(size: 11)).monospacedDigit().padding(.horizontal, 22).frame(height: 40)
        .background(Palette.bar)
    }

    private func refresh() async {
        guard !loading else { return }
        loading = true
        defer { loading = false }
        do {
            let updated = try await model.backend.ports()
            if Task.isCancelled { return }
            snapshot = updated
            if !snapshot.listeners.contains(where: { $0.id == selected }) { selected = nil }
            lastUpdate = Date()
            problem = ""
        } catch {
            if !Task.isCancelled { problem = error.portMessage }
        }
    }

    private func stop(_ row: Listener) async {
        stopping = true
        defer { stopping = false }
        do {
            let message = try await model.backend.terminate(listener: row)
            model.show(message)
        } catch { model.notice = AppNotice(message: error.portMessage) }
        await refresh()
    }
}

private struct FilterControl: View {
    let label: String
    let options: [String]
    @Binding var selection: String

    var body: some View {
        HStack(spacing: 8) {
            Text(label)
            HStack(spacing: 0) {
                ForEach(options, id: \.self) { option in
                    Button { selection = option } label: {
                        Text(option).frame(width: option.count == 4 ? 71 : 50, height: 24)
                            .foregroundStyle(selection == option ? Color.primary : Palette.muted)
                            .background(selection == option ? Palette.selected : .clear,
                                        in: RoundedRectangle(cornerRadius: 5))
                    }.buttonStyle(.plain)
                }
            }
            .padding(3).background(Palette.control, in: RoundedRectangle(cornerRadius: 7))
            .overlay(RoundedRectangle(cornerRadius: 7).stroke(Palette.border))
        }
    }
}
