// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Carewoche",
    platforms: [.macOS(.v14)],
    targets: [
        .target(name: "CarewocheKit"),
        .executableTarget(name: "Carewoche", dependencies: ["CarewocheKit"]),
        .testTarget(name: "CarewocheKitTests", dependencies: ["CarewocheKit"], resources: [.copy("Fixtures")]),
    ]
)
