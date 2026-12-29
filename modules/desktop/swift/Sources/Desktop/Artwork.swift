import AppKit
import SwiftUI

@MainActor enum Art {
    private static var images = [String: NSImage]()
    static func image(_ name: String) -> NSImage {
        if let cached = images[name] { return cached }
        let url = Bundle.main.resourceURL?.appendingPathComponent(name + ".png")
        guard let url, let value = NSImage(contentsOf: url) else { return NSApp.applicationIconImage }
        images[name] = value
        return value
    }
}

struct ProductIcon: View {
    let key: String
    let size: CGFloat

    var body: some View {
        Group {
            if ["git", "npm", "pnpm", "figma", "claude"].contains(key) {
                ZStack {
                    RoundedRectangle(cornerRadius: size * 0.23, style: .continuous)
                        .fill(
                            LinearGradient(
                                colors: key == "claude"
                                    ? [
                                        Color(red: 1, green: 0.97, blue: 0.92),
                                        Color(red: 1, green: 0.91, blue: 0.82),
                                    ] : [.white, Color(white: 0.955)], startPoint: .top, endPoint: .bottom)
                        )
                        .overlay(
                            RoundedRectangle(cornerRadius: size * 0.23, style: .continuous).stroke(
                                Color.black.opacity(0.09), lineWidth: 0.7)
                        )
                        .shadow(color: .black.opacity(0.12), radius: 2, y: 2)
                    Canvas { ctx, bounds in
                        ctx.scaleBy(x: bounds.width / 100, y: bounds.height / 100)
                        func block(
                            _ x: CGFloat, _ y: CGFloat, _ w: CGFloat, _ h: CGFloat, _ color: Color,
                            _ radius: CGFloat = 0
                        ) {
                            ctx.fill(
                                Path(
                                    roundedRect: CGRect(x: x, y: y, width: w, height: h), cornerRadius: radius),
                                with: .color(color))
                        }
                        switch key {
                        case "git":
                            ctx.translateBy(x: 50, y: 50)
                            ctx.rotate(by: .degrees(45))
                            block(-28, -28, 56, 56, Color(red: 0.96, green: 0.27, blue: 0.105), 5)
                            block(-28, -13, 40, 5, .white)
                            block(-12, -11, 5, 23, .white)
                            for (x, y) in [(-9, -11), (-9, 11), (12, -11)] {
                                block(CGFloat(x - 5), CGFloat(y - 5), 10, 10, .white, 5)
                            }
                        case "pnpm":
                            for cell in [0, 1, 2, 4, 5, 6, 7, 8] {
                                let color: Color =
                                    [0, 1, 2, 5].contains(cell)
                                    ? Color(red: 1, green: 0.65, blue: 0) : Color(white: 0.29)
                                block(18 + CGFloat(cell % 3) * 22, 18 + CGFloat(cell / 3) * 22, 20, 20, color)
                            }
                        case "npm":
                            block(17, 17, 66, 66, Color(red: 0.81, green: 0.12, blue: 0.13), 8)
                            block(31, 31, 38, 38, .white)
                            block(43, 43, 14, 26, Color(red: 0.81, green: 0.12, blue: 0.13))
                        case "figma":
                            let red = Color(red: 0.96, green: 0.27, blue: 0.14)
                            let coral = Color(red: 1, green: 0.46, blue: 0.39)
                            let violet = Color(red: 0.63, green: 0.3, blue: 0.98)
                            let green = Color(red: 0, green: 0.77, blue: 0.51)
                            block(26, 14, 24, 24, red, 12)
                            block(38, 14, 12, 24, red)
                            block(50, 14, 24, 24, coral, 12)
                            block(50, 14, 12, 24, coral)
                            block(26, 38, 24, 24, violet, 12)
                            block(38, 38, 12, 24, violet)
                            block(50, 38, 24, 24, .cyan, 12)
                            block(26, 62, 24, 24, green, 12)
                            block(38, 62, 12, 12, green)
                        case "claude":
                            let ink = Color(red: 0.83, green: 0.36, blue: 0.20)
                            block(20, 30, 60, 33, ink)
                            block(13, 41, 74, 13, ink)
                            for x: CGFloat in [25, 36, 58, 69] { block(x, 62, 6, 10, ink) }
                            block(31, 36, 5, 10, .black)
                            block(64, 36, 5, 10, .black)
                        default: break
                        }
                    }
                }
            } else if key == "sourcetree" {
                let shape = RoundedRectangle(cornerRadius: size * 0.23, style: .continuous)
                Image(nsImage: Art.image("icons/" + key)).resizable().interpolation(.high)
                    .clipShape(shape)
                    .overlay(shape.stroke(Color.black.opacity(0.08), lineWidth: 0.7))
                    .shadow(color: .black.opacity(0.10), radius: 2, y: 1)
            } else {
                // Most macOS icon files use only the center 104 of 128 points.
                // Size the bitmap directly so the symbol stays sharp on 1× displays.
                let imageSize = (size * 128 / 104).rounded()
                Image(nsImage: Art.image("icons/" + key)).resizable().interpolation(.high)
                    .frame(width: imageSize, height: imageSize)
            }
        }.frame(width: size, height: size).accessibilityHidden(true)
    }
}

struct Feature: View {
    let key: String
    let width: CGFloat
    let height: CGFloat
    let action: () -> Void
    @State private var hover = false
    private var copy: (String, String, String) {
        switch key {
        case "jetbrains": return ("开发者精选", "JetBrains 系列", "6 款专业开发工具")
        case "figma": return ("设计与协作", "Figma", "从灵感到原型")
        case "ai": return ("智能开发", "AI 编程助手", "探索 3 款编程工具")
        default: return ("本机工具", "端口管理", "查找进程与占用端口")
        }
    }

    var body: some View {
        let dark = key == "jetbrains" || key == "ports"
        Button(action: action) {
            ZStack(alignment: .leading) {
                if ["jetbrains", "figma"].contains(key) {
                    Image(nsImage: Art.image("art/" + key)).resizable().interpolation(.high)
                        .scaledToFill().frame(width: width, height: height).clipped()
                } else if key == "ai" {
                    LinearGradient(
                        colors: [
                            Color(red: 0.88, green: 0.93, blue: 1), Color(red: 0.80, green: 0.79, blue: 1),
                        ], startPoint: .leading, endPoint: .bottomTrailing)
                    ZStack {
                        ProductIcon(key: "zcode", size: width * 0.19).rotationEffect(.degrees(10)).offset(
                            x: width * 0.11, y: -height * 0.19)
                        ProductIcon(key: "codex", size: width * 0.21).rotationEffect(.degrees(-12)).offset(
                            x: -width * 0.05)
                        ProductIcon(key: "claude", size: width * 0.16).rotationEffect(.degrees(8)).offset(
                            x: width * 0.09, y: height * 0.21)
                    }.frame(maxWidth: .infinity).offset(x: width * 0.21)
                } else {
                    LinearGradient(
                        colors: [
                            Color(red: 0.03, green: 0.11, blue: 0.27),
                            Color(red: 0.16, green: 0.42, blue: 0.99),
                        ], startPoint: .leading, endPoint: .bottomTrailing)
                    Image(nsImage: NSApp.applicationIconImage).resizable().scaledToFit()
                        .frame(width: width * 0.41).rotationEffect(.degrees(-10))
                        .shadow(color: .black.opacity(0.22), radius: 10, y: 12)
                        .offset(x: width * 0.54)
                }
                VStack(alignment: .leading, spacing: 5) {
                    Text(copy.0).font(.system(size: min(13, max(11, width * 0.029)), weight: .medium))
                    Text(copy.1).font(
                        .system(size: min(32, width * (key == "figma" ? 0.073 : 0.063)), weight: .bold)
                    )
                    .tracking(-0.7).lineLimit(1).minimumScaleFactor(0.87)
                    Text(copy.2).font(.system(size: min(15, max(12, width * 0.031))))
                }
                .foregroundColor(dark ? .white : Color(white: 0.07))
                .padding(.leading, width * 0.055)
                .offset(y: -height * 0.045)
            }.frame(width: width, height: height)
                .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
                .contentShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
        }
        .buttonStyle(.plain)
        .scaleEffect(hover ? 1.008 : 1).animation(.easeOut(duration: 0.16), value: hover)
        .onHover { hover = $0 }
        .accessibilityLabel(copy.1)
    }
}
