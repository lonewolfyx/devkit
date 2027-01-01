import SwiftUI

struct Discovery: View {
    @ObservedObject var model: WorkspaceModel
    let width: CGFloat
    let height: CGFloat
    private let essentials = [
        "webstorm", "vscode", "idea", "git", "pnpm", "postman",
        "orbstack", "navicat", "figma", "goland", "chrome", "warp",
        "sourcetree", "pycharm", "wechat",
    ]

    var body: some View {
        let aiProducts = model.products(in: "人工智能")
        let stories = [
            ("jetbrains", "\(model.products(in: "JetBrains").count) 款专业开发工具"),
            ("figma", "从灵感到原型"),
            ("ai", "探索 \(aiProducts.count) 款 AI 工具"),
        ]
        let storyCount = width >= 1140 ? 3 : 2
        let gaps = StoreRow.columnGap * CGFloat(storyCount - 1)
        let featureWidth = max(0, width - gaps) / CGFloat(storyCount)
        let featureHeight = featureWidth / 1.86
        let columns = StoreRow.columns(for: width)
        let featured = essentials.prefix(3 * columns).compactMap(model.product)
        let spacing: CGFloat = height < 700 ? 20 : 28
        VStack(alignment: .leading, spacing: spacing) {
            HStack(spacing: StoreRow.columnGap) {
                ForEach(stories.prefix(storyCount), id: \.0) { key, caption in
                    Feature(key: key, caption: caption, width: featureWidth, height: featureHeight) {
                        switch key {
                        case "jetbrains": model.jump("JetBrains")
                        case "figma": if let p = model.product("figma") { model.panel = .product(p) }
                        case "ai": model.jump("人工智能")
                        default: break
                        }
                    }
                }
            }
            section("开发必备", products: featured, width: width, destination: "all")
            if !aiProducts.isEmpty {
                section("人工智能", products: Array(aiProducts.prefix(columns)), width: width)
            }
            categoryShelves(excluding: Set(featured.map(\.key)), spacing: spacing)
        }
    }

    private func categoryShelves(excluding featured: Set<String>, spacing: CGFloat) -> some View {
        let categories = model.categories.filter { $0.name != "人工智能" }
        let split = StoreRow.columns(for: width) >= 4
        let shelfWidth = split ? (width - StoreRow.columnGap) / 2 : width
        let columns = StoreRow.columns(for: shelfWidth)
        let column = GridItem(.fixed(shelfWidth), spacing: StoreRow.columnGap)
        return LazyVGrid(columns: Array(repeating: column, count: split ? 2 : 1), spacing: spacing) {
            ForEach(categories) { category in
                let fresh = category.products.filter { !featured.contains($0.key) }
                let repeated = category.products.filter { featured.contains($0.key) }
                let preview = Array((fresh + repeated).prefix(columns))
                section(category.name, products: preview, width: shelfWidth)
            }
        }
    }

    private func section(
        _ title: String, products: [Product], width: CGFloat, destination: String? = nil
    ) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Divider()
            HStack(alignment: .firstTextBaseline) {
                Text(title).font(.system(size: 18, weight: .semibold)).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("查看全部") { model.jump(destination ?? title) }.buttonStyle(.plain)
                    .foregroundColor(.blue).font(.system(size: 14))
                    .accessibilityLabel(destination == "all" ? "查看全部软件" : "查看全部\(title)工具")
            }.padding(.top, 12).padding(.bottom, 4)
            AppShelf(model: model, products: products, columns: StoreRow.columns(for: width))
        }
    }
}

// Keep the icons and controls at their optical sizes when the window is resized.
enum StoreRow {
    static let height: CGFloat = 69
    static let iconSize: CGFloat = 40
    static let iconSlot: CGFloat = 50
    static let textGap: CGFloat = 14
    static let columnGap: CGFloat = 20
    static var textInset: CGFloat { iconSlot + textGap }

    static func columns(for width: CGFloat) -> Int {
        min(5, max(1, Int((width + columnGap) / (265 + columnGap))))
    }
}

struct StoreIcon: View {
    let key: String
    var body: some View {
        ProductIcon(key: key, size: StoreRow.iconSize)
            .frame(width: StoreRow.iconSlot, height: StoreRow.iconSlot)
    }
}

struct AppShelf: View {
    @ObservedObject var model: WorkspaceModel
    let products: [Product]
    let columns: Int
    var showInfo = false
    var body: some View {
        let column = GridItem(.flexible(minimum: 0), spacing: StoreRow.columnGap)
        LazyVGrid(columns: Array(repeating: column, count: columns), alignment: .leading, spacing: 0) {
            ForEach(Array(products.enumerated()), id: \.element.key) { index, p in
                AppEntry(model: model, product: p, showInfo: showInfo)
                    .frame(height: StoreRow.height)
                    .overlay(alignment: .bottom) {
                        if index + columns < products.count {
                            Divider().padding(.leading, StoreRow.textInset)
                        }
                    }
            }
        }
    }
}

struct AppEntry: View {
    @ObservedObject var model: WorkspaceModel
    let product: Product
    let showInfo: Bool
    @State private var hover = false
    var subtitle: String {
        if showInfo, let info = model.installed[product.key] {
            return info.version.isEmpty ? "已安装 · " + product.subtitle : info.version
        }
        return product.subtitle
    }

    var body: some View {
        HStack(spacing: 8) {
            Button {
                model.panel = .product(product)
            } label: {
                HStack(spacing: StoreRow.textGap) {
                    StoreIcon(key: product.key)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(product.name).font(.system(size: 14)).lineLimit(2)
                            .foregroundColor(hover ? .blue : .primary)
                        Text(subtitle).font(.system(size: 12))
                            .foregroundStyle(.secondary).lineLimit(1)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }.contentShape(Rectangle())
            }
            .buttonStyle(.plain).onHover { hover = $0 }.help("查看 \(product.name) 详情")
            .accessibilityLabel("\(product.name)，\(subtitle)")
            Button(model.environment == nil ? "检测" : model.actionText(product)) { model.primary(product) }
                .buttonStyle(GetButton())
                .disabled(model.environment == nil)
                .accessibilityLabel(model.actionText(product) + " " + product.name)
        }
        .contextMenu {
            Button("显示详情") { model.panel = .product(product) }
            Button("前往官网") { if let url = URL(string: product.website) { NSWorkspace.shared.open(url) } }
            if let item = model.installed[product.key] { Button("在访达中显示") { model.reveal(item.path) } }
            if product.hasAppArchive && model.installed[product.key] != nil {
                Button("下载最新安装包…") { model.panel = .product(product) }
            }
            if let job = model.job(product.key), !job.file.isEmpty,
                FileManager.default.fileExists(atPath: job.file)
            {
                Button("查看安装包") { model.reveal(job.file) }
            }
        }
    }
}

struct GetButton: ButtonStyle {
    @Environment(\.colorScheme) private var scheme
    func makeBody(configuration: Configuration) -> some View {
        let fill = scheme == .light ? Color(red: 0.945, green: 0.945, blue: 0.97) : Color.white.opacity(0.10)
        configuration.label
            .font(.system(size: 12, weight: .semibold)).foregroundColor(.blue)
            .frame(width: 66, height: 21)
            .background(configuration.isPressed ? Color.primary.opacity(0.16) : fill, in: Capsule())
            .frame(height: 30)
            .contentShape(Rectangle())
    }
}
