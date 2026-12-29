// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "SharedUI",
    platforms: [.macOS(.v13)],
    products: [.library(name: "SharedUI", targets: ["SharedUI"])],
    targets: [.target(name: "SharedUI")],
    swiftLanguageModes: [.v5]
)
