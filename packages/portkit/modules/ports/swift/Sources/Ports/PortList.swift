import AppKit
import SwiftUI

private struct Columns {
    let pid, process, directory, proto, address, port, status, action: CGFloat

    init(width: CGFloat) {
        pid = width * 0.086
        process = max(135, width * 0.155)
        proto = width * 0.093
        address = width * 0.14
        port = width * 0.089
        status = width * 0.078
        action = width * 0.049
        directory = width - pid - process - proto - address - port - status - action
    }
}

struct PortList: View {
    let entries: [Listener]
    @Binding var selected: String?
    @Binding var sorting: [KeyPathComparator<Listener>]
    @Binding var pending: Listener?
    let busy: Bool
    let model: ManagerModel

    var body: some View {
        GeometryReader { proxy in
            let columns = Columns(width: proxy.size.width - 44)
            VStack(spacing: 0) {
                HStack(spacing: 0) {
                    header("PID", \.pid).frame(width: columns.pid, alignment: .leading)
                    header("进程", \.process).frame(width: columns.process, alignment: .leading)
                    header("项目路径", \.directory).frame(width: columns.directory, alignment: .leading)
                    header("协议", \.proto).frame(width: columns.proto, alignment: .leading)
                    header("地址", \.address).frame(width: columns.address, alignment: .leading)
                    header("端口", \.port).frame(width: columns.port, alignment: .leading)
                    Text("状态").frame(width: columns.status, alignment: .leading)
                    Text("操作").frame(width: columns.action)
                }
                .font(.system(size: 11)).frame(maxWidth: .infinity).frame(height: 33)
                .background(Palette.bar)
                Palette.border.frame(height: 1)
                ScrollView {
                    LazyVStack(spacing: 0) {
                        ForEach(entries) { row in
                            portRow(row, columns: columns)
                            Palette.border.frame(height: 1)
                        }
                    }
                }
            }
        }
    }

    private func header<Value: Comparable>(_ title: String, _ key: KeyPath<Listener, Value>) -> some View {
        let active = sorting.first?.keyPath == key
        return Button {
            let order: SortOrder = active && sorting.first?.order == .forward ? .reverse : .forward
            sorting = [KeyPathComparator(key, order: order)]
        } label: {
            HStack(spacing: 4) {
                Text(title)
                if active {
                    Image(systemName: sorting.first?.order == .forward ? "chevron.up" : "chevron.down")
                        .font(.system(size: 8))
                }
            }
        }.buttonStyle(.plain).help("按\(title)排序")
    }

    private func portRow(_ row: Listener, columns: Columns) -> some View {
        let tcp = row.proto == "TCP"
        return HStack(spacing: 0) {
            Text(String(row.pid)).monospacedDigit().foregroundStyle(.primary)
                .frame(width: columns.pid, alignment: .leading)
            HStack(spacing: 8) {
                ProcessIcon(row: row)
                Text(row.process).font(.system(size: 13)).foregroundStyle(.primary)
            }
            .padding(.trailing, 10).frame(width: columns.process, alignment: .leading)
            .help(row.executable.isEmpty ? row.process : row.executable)
            Text(row.displayDirectory)
                .truncationMode(.head).help(row.directory).padding(.trailing, 12)
                .frame(width: columns.directory, alignment: .leading)
            Text(row.proto).font(.system(size: 10, weight: .medium))
                .foregroundStyle(tcp ? Palette.tcp : Palette.udp)
                .frame(width: 37, height: 20)
                .background(tcp ? Palette.tcpBackground : Palette.udpBackground,
                            in: RoundedRectangle(cornerRadius: 5))
                .frame(width: columns.proto, alignment: .leading)
            Text(row.address).truncationMode(.middle).help("\(row.family) · \(row.endpoint)").padding(.trailing, 10)
                .frame(width: columns.address, alignment: .leading)
            Text(String(row.port)).font(.system(size: 12, weight: .medium)).monospacedDigit()
                .foregroundStyle(.primary).frame(width: columns.port, alignment: .leading)
            HStack(spacing: 6) {
                Circle().fill(Color.green).frame(width: 6, height: 6)
                Text(tcp ? "LISTEN" : "BOUND").font(.system(size: 10, weight: .medium, design: .monospaced))
                    .foregroundStyle(.primary)
            }.frame(width: columns.status, alignment: .leading)
            Button { pending = row } label: {
                Image(systemName: "power").frame(width: 30, height: 30)
            }
            .buttonStyle(.plain).disabled(!row.canStop || busy)
            .help(row.canStop ? "结束进程" : "受保护或权限不足")
            .accessibilityLabel("结束进程 \(row.process)")
            .frame(width: columns.action)
        }
        .font(.system(size: 11, design: .monospaced)).lineLimit(1)
        .frame(maxWidth: .infinity).frame(height: 43)
        .background(selected == row.id ? Palette.control : .clear)
        .contentShape(Rectangle())
        .onTapGesture { selected = row.id }
        .contextMenu {
            Button("复制地址") {
                copyToClipboard(row.endpoint)
                model.show("已复制地址")
            }
            Button("复制 PID") {
                copyToClipboard(String(row.pid))
                model.show("已复制 PID")
            }
            Button("复制项目路径") {
                copyToClipboard(row.directory)
                model.show("已复制项目路径")
            }.disabled(row.directory.isEmpty)
            Button("复制可执行文件路径") {
                copyToClipboard(row.executable)
                model.show("已复制可执行文件路径")
            }.disabled(row.executable.isEmpty)
            Divider()
            Button("结束进程…", role: .destructive) { pending = row }.disabled(!row.canStop || busy)
        }
    }
}

private extension Palette {
    static let tcp = adaptive(light: Color(red: 0, green: 0.43, blue: 0.30),
                              dark: Color(red: 0.15, green: 0.83, blue: 0.55))
    static let udp = adaptive(light: Color(red: 0.55, green: 0.34, blue: 0), dark: .yellow)
    static let tcpBackground = adaptive(light: Color(red: 0.88, green: 0.97, blue: 0.94),
                                        dark: Color(red: 0.11, green: 0.23, blue: 0.22))
    static let udpBackground = adaptive(light: Color(red: 1, green: 0.95, blue: 0.84),
                                        dark: Color(red: 0.22, green: 0.19, blue: 0.13))
}

private extension Listener {
    var displayDirectory: String {
        guard !directory.isEmpty else { return "—" }
        let components = (directory as NSString).pathComponents
        guard components.count > 3, components[1] == "Users" else { return directory }
        return "…/" + components.dropFirst(3).joined(separator: "/")
    }
}

private struct ProcessIcon: View {
    let row: Listener

    var body: some View {
        Group {
            if let icon = NSRunningApplication(processIdentifier: pid_t(row.pid))?.icon {
                Image(nsImage: icon).resizable().scaledToFit()
            } else if row.process == "node" {
                Image(systemName: "hexagon.fill").foregroundStyle(.green)
            } else {
                Text(row.process.prefix(1).uppercased())
                    .font(.system(size: 9, weight: .semibold)).foregroundStyle(.primary)
                    .frame(width: 13, height: 13)
                    .background(Palette.border, in: RoundedRectangle(cornerRadius: 3))
            }
        }.frame(width: 16, height: 16)
    }
}
