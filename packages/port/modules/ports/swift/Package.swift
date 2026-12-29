// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Ports",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Ports", type: .dynamic, targets: ["Ports"])],
    dependencies: [.package(path: "../../../../shared")],
    targets: [.target(name: "Ports", dependencies: [.product(name: "SharedUI", package: "shared")])],
    swiftLanguageModes: [.v5]
)
