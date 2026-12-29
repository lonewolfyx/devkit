import SharedUI
import SwiftUI

struct PortSettings: View {
    @Binding var autoRefresh: Bool
    @Binding var appearance: String
    let dismiss: () -> Void
    private let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String
    private let build = Bundle.main.object(forInfoDictionaryKey: "CFBundleVersion") as? String

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text("设置").font(.system(size: 16, weight: .semibold))
                Spacer()
                Button(action: dismiss) {
                    Image(systemName: "xmark").font(.system(size: 14, weight: .light))
                        .foregroundStyle(Palette.muted).frame(width: 30, height: 30)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain).keyboardShortcut(.cancelAction).accessibilityLabel("关闭")
            }
            .frame(height: 58).padding(.horizontal, 24)
            Divider()
            VStack(alignment: .leading, spacing: 16) {
                Text("通用").font(.system(size: 15, weight: .medium))
                HStack(spacing: 10) {
                    Text("外观").fontWeight(.medium)
                    SegmentedTabs(
                        label: "外观", selection: $appearance,
                        options: [("跟随系统", "system"), ("浅色", "light"), ("深色", "dark")]
                    )
                }
                HStack {
                    VStack(alignment: .leading, spacing: 6) {
                        Text("自动刷新端口状态").fontWeight(.medium)
                        Text("关闭后仍可在底部状态栏手动刷新。")
                            .font(.system(size: 13)).foregroundStyle(Palette.muted)
                    }
                    Spacer()
                    Toggle("自动刷新端口状态", isOn: $autoRefresh)
                        .labelsHidden().toggleStyle(.switch).tint(Color(white: 0.65))
                }
                Divider()
                Text("版本信息").font(.system(size: 15, weight: .medium))
                VStack(spacing: 12) {
                    versionRow("当前版本", version.map { "v\($0)" } ?? "—")
                    versionRow("构建版本", build.map { "Build \($0)" } ?? "—")
                }
            }
            .padding(.horizontal, 24).padding(.vertical, 20)
            Divider()
            Button(action: dismiss) {
                Text("确定").font(.system(size: 14, weight: .medium))
                    .foregroundStyle(Palette.background).frame(width: 61, height: 34)
                    .background(Palette.adaptive(light: Color(white: 0.16), dark: Color(white: 0.88)),
                                in: RoundedRectangle(cornerRadius: 6))
            }
            .buttonStyle(.plain).keyboardShortcut(.defaultAction)
            .frame(maxWidth: .infinity, alignment: .trailing).frame(height: 58).padding(.horizontal, 24)
        }
        .font(.system(size: 14)).foregroundStyle(.primary).frame(width: 470)
        .background(Palette.adaptive(light: .white, dark: Color(white: 0.125)))
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).strokeBorder(Color.primary.opacity(0.18)))
        .shadow(color: .black.opacity(0.22), radius: 20, y: 8)
        .accessibilityElement(children: .contain)
        .accessibilityLabel("设置")
    }

    private func versionRow(_ label: String, _ value: String) -> some View {
        HStack {
            Text(label).foregroundStyle(Palette.muted)
            Spacer()
            Text(value).font(.system(size: 14, design: .monospaced))
        }
    }
}
