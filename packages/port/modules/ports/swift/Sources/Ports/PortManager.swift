import AppKit
import SharedUI
import SwiftUI

struct PortManager: View {
    @ObservedObject var model: ManagerModel
    @State private var sockets: [Listener] = []
    @State private var selected: String?
    @State private var query = ""
    @State private var transport = "全部"
    @State private var sorting = [KeyPathComparator(\Listener.port)]
    @State private var problem = ""
    @State private var loading = false
    @State private var lastUpdate: Date?
    @State private var pending: Listener?
    @State private var stopping = false
    @FocusState private var focused: Bool
    @AppStorage("autoRefreshPorts") private var autoRefresh = false
    @Environment(\.controlActiveState) var windowState

    var results: [Listener] {
        let term = query.trimmingCharacters(in: .whitespacesAndNewlines)
        return sockets.filter { row in
            (transport == "全部" || row.proto == transport)
                && (term.isEmpty
                    || [row.process, "\(row.pid)", row.endpoint, row.proto, row.family, row.executable].contains
                    { $0.localizedCaseInsensitiveContains(term) })
        }.sorted(using: sorting)
    }
    var current: Listener? { results.first { $0.id == selected } }
    func related(_ l: Listener) -> String {
        let ports = Set(sockets.filter { $0.identity == l.identity && $0.pid == l.pid }.map { $0.port })
        return ports.sorted().map(String.init).joined(separator: "、")
    }

    var body: some View {
        let entries = results
        VStack(spacing: 14) {
            HStack(spacing: 16) {
                SegmentedTabs(
                    label: "协议", selection: $transport,
                    options: [("全部", "全部"), ("TCP", "TCP"), ("UDP", "UDP")]
                ).frame(width: 196)
                Toggle("每 5 秒刷新", isOn: $autoRefresh).toggleStyle(.switch).controlSize(.small)
                Spacer()
                if loading { ProgressView().controlSize(.small) }
                HStack(spacing: 6) {
                    Image(systemName: "magnifyingglass").foregroundStyle(.secondary)
                    TextField("搜索端口、进程或 PID", text: $query).textFieldStyle(.plain).focused($focused)
                        .onExitCommand {
                            query = ""
                            focused = false
                        }
                    if !query.isEmpty {
                        Button {
                            query = ""
                        } label: {
                            Image(systemName: "xmark.circle.fill").foregroundStyle(.secondary)
                        }.buttonStyle(.plain)
                    }
                }.padding(.horizontal, 10).frame(width: 234, height: 31)
                    .background(Color.primary.opacity(0.055), in: RoundedRectangle(cornerRadius: 8))
                    .overlay(
                        RoundedRectangle(cornerRadius: 8).stroke(focused ? Color.blue : .clear, lineWidth: 1.5))
                Button { Task { await refresh() } } label: {
                    Image(systemName: "arrow.clockwise")
                }.help("刷新端口  ⌘R").accessibilityLabel("刷新端口").disabled(loading || stopping)
            }
            HStack(spacing: 6) {
                Circle().fill(problem.isEmpty ? Color.green : .orange).frame(width: 7, height: 7)
                Text("本机可见的端口绑定 · \(entries.count) 条")
                Spacer()
                if let lastUpdate { Text("上次刷新 \(lastUpdate.formatted(date:.omitted,time:.standard))") }
            }.font(.callout).foregroundStyle(.secondary)
            if !problem.isEmpty {
                HStack {
                    Text(problem).foregroundStyle(.red)
                    Spacer()
                    Button("重试") { Task { await refresh() } }
                }
            }
            Table(entries, selection: $selected, sortOrder: $sorting) {
                TableColumn("端口", value: \.port) { l in
                    Text(String(l.port)).font(.system(size: 13, weight: .semibold, design: .monospaced))
                        .padding(.vertical, 7)
                }.width(min: 64, ideal: 76, max: 100)
                TableColumn("进程", value: \.process) { l in
                    HStack(spacing: 7) {
                        Image(systemName: l.canStop ? "terminal" : "lock").font(.system(size: 12))
                            .foregroundStyle(.secondary).frame(width: 15)
                        Text(l.process).lineLimit(1)
                    }.help(l.executable.isEmpty ? l.process : l.executable)
                }.width(min: 110, ideal: 180)
                TableColumn("PID", value: \.pid) { l in
                    Text(String(l.pid)).monospacedDigit()
                }.width(min: 55, ideal: 70, max: 85)
                TableColumn("协议", value: \.proto).width(52)
                TableColumn("网络", value: \.family).width(55)
                TableColumn("本地地址", value: \.address) { l in
                    Text(l.address).font(.system(size: 12, design: .monospaced)).lineLimit(1).truncationMode(
                        .middle
                    ).help(l.endpoint)
                }.width(min: 100, ideal: 160)
            }
            .tableStyle(.inset(alternatesRowBackgrounds: !entries.isEmpty))
            .clipShape(RoundedRectangle(cornerRadius: 10))
            .overlay(RoundedRectangle(cornerRadius: 10).stroke(.primary.opacity(0.095)))
            .contextMenu(forSelectionType: String.self) { ids in
                if let id = ids.first, let row = sockets.first(where: { $0.id == id }) {
                    Button("复制地址") {
                        copyToClipboard(row.endpoint)
                        model.show("已复制地址")
                    }
                    Button("复制 PID") {
                        copyToClipboard(String(row.pid))
                        model.show("已复制 PID")
                    }
                    Divider()
                    Button("结束进程…", role: .destructive) { pending = row }.disabled(!row.canStop || stopping)
                }
            }
            .overlay {
                if entries.isEmpty && !loading && problem.isEmpty {
                    VStack(spacing: 9) {
                        Image(systemName: "magnifyingglass").font(.title).foregroundStyle(.secondary)
                        Text(sockets.isEmpty ? "未检测到可见的本地端口" : "没有匹配的端口").font(.headline)
                        if !query.isEmpty || transport != "全部" {
                            Button("清除筛选") {
                                query = ""
                                transport = "全部"
                            }
                        }
                    }
                }
            }
            if let row = current {
                VStack(alignment: .leading, spacing: 8) {
                    HStack(spacing: 10) {
                        Text(row.process).font(.headline).lineLimit(1)
                        Text("PID \(String(row.pid))").foregroundStyle(.secondary)
                        Spacer()
                        Button("复制地址") {
                            copyToClipboard(row.endpoint)
                            model.show("已复制 \(row.endpoint)")
                        }
                        Button(role: .destructive) {
                            pending = row
                        } label: {
                            Text(stopping ? "正在退出…" : "结束进程…").foregroundColor(row.canStop ? .red : .secondary)
                        }.disabled(!row.canStop || stopping || loading)
                    }
                    HStack {
                        Text(row.endpoint).font(.system(.callout, design: .monospaced)).textSelection(.enabled)
                        Text(row.proto == "TCP" ? "TCP 监听" : "UDP 绑定").foregroundStyle(.secondary)
                        Spacer()
                        if !row.canStop { Label("受保护或权限不足", systemImage: "lock").foregroundStyle(.secondary) }
                    }
                    if !row.executable.isEmpty {
                        Text(row.executable).font(.system(size: 12, design: .monospaced)).foregroundStyle(
                            .secondary
                        )
                        .lineLimit(1).truncationMode(.middle).textSelection(.enabled).help(row.executable)
                    }
                }.padding(14).background(Color.primary.opacity(0.04), in: RoundedRectangle(cornerRadius: 11))
            }
        }
        .padding(20)
        .background(Color(nsColor: .windowBackgroundColor))
        .overlay(alignment: .bottom) {
            if !model.toast.isEmpty {
                Text(model.toast).padding(.horizontal, 16).padding(.vertical, 9)
                    .background(.regularMaterial, in: Capsule()).padding(.bottom, 16)
                    .allowsHitTesting(false)
            }
        }
        .environment(\.locale, Locale(identifier: "zh_CN"))
        .alert(item: $model.notice) { notice in
            Alert(title: Text("Port"), message: Text(notice.message), dismissButton: .default(Text("好")))
        }
        .task { await refresh() }
        .task(id: autoRefresh) {
            guard autoRefresh else { return }
            while !Task.isCancelled {
                do { try await Task.sleep(nanoseconds: 5_000_000_000) } catch { return }
                if pending == nil && !stopping && windowState != .inactive { await refresh() }
            }
        }
        .onChange(of: model.refreshRequest) { _ in Task { await refresh() } }
        .onChange(of: model.focusRequest) { _ in focused = true }
        .alert(
            "结束此进程？", isPresented: Binding(get: { pending != nil }, set: { if !$0 { pending = nil } }),
            presenting: pending
        ) { row in
            Button("取消", role: .cancel) {}
            Button("结束进程", role: .destructive) { Task { await stop(row) } }
        } message: { row in
            Text("将请求 \(row.process)（PID \(String(row.pid))）正常退出，可能中断正在进行的任务。\n受影响的端口：\(related(row))。")
        }
    }

    func refresh() async {
        guard !loading else { return }
        loading = true
        defer { loading = false }
        do {
            let updated = try await model.backend.ports()
            if Task.isCancelled { return }
            sockets = updated
            if !sockets.contains(where: { $0.id == selected }) { selected = nil }
            lastUpdate = Date()
            problem = ""
        } catch {
            if !Task.isCancelled { problem = error.portMessage }
        }
    }

    func stop(_ row: Listener) async {
        stopping = true
        defer { stopping = false }
        do {
            let message = try await model.backend.terminate(listener: row)
            model.show(message)
        } catch { model.notice = AppNotice(message: error.portMessage) }
        await refresh()
    }
}
