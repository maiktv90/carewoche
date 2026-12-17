import Foundation

public struct EngineError: LocalizedError, Sendable {
    public let message: String
    public var errorDescription: String? { message }

    public init(message: String) {
        self.message = message
    }
}

public struct Engine: Sendable {
    public let binary: URL
    public let language: String

    public init(binary: URL, language: String) {
        self.binary = binary
        self.language = language
    }

    public static func locate(bundle: Bundle = .main, environment: [String: String] = ProcessInfo.processInfo.environment) -> Engine? {
        let language = bundle.preferredLocalizations.first ?? "en"
        if let override = environment["CAREWOCHE_ENGINE"] {
            return Engine(binary: URL(fileURLWithPath: override), language: language)
        }
        if let bundled = bundle.url(forResource: "carewoche", withExtension: nil) {
            return Engine(binary: bundled, language: language)
        }
        return nil
    }

    public func scan() async throws -> Report {
        try EngineJSON.decoder().decode(Report.self, from: try await run(["scan", "--json"]))
    }

    public func history(since hours: Int) async throws -> [UsageSummary] {
        let data = try await run(["history", "--since", "\(hours)h", "--json"])
        return try EngineJSON.decoder().decode([UsageSummary]?.self, from: data) ?? []
    }

    public func installAgent() async throws {
        _ = try await run(["agent", "install"])
    }

    public func uninstallAgent() async throws {
        _ = try await run(["agent", "uninstall"])
    }

    private func run(_ arguments: [String]) async throws -> Data {
        try await Shell.run(executable: binary, arguments: arguments, environment: ["CAREWOCHE_LANG": language]).stdout
    }
}

public struct ShellResult: Sendable {
    public let status: Int32
    public let stdout: Data
    public let stderr: String
}

public enum Shell {
    public static func run(executable: URL, arguments: [String], environment: [String: String] = [:]) async throws -> ShellResult {
        try await Task.detached(priority: .utility) {
            let process = Process()
            process.executableURL = executable
            process.arguments = arguments
            process.environment = ProcessInfo.processInfo.environment.merging(environment) { _, override in override }
            process.qualityOfService = .utility
            let stdout = Pipe()
            let stderr = Pipe()
            process.standardOutput = stdout
            process.standardError = stderr
            try process.run()

            async let errorData = stderr.fileHandleForReading.readToEnd()
            let output = try stdout.fileHandleForReading.readToEnd() ?? Data()
            let errors = String(decoding: try await errorData ?? Data(), as: UTF8.self)
            process.waitUntilExit()

            guard process.terminationStatus == 0 else {
                let message = errors.trimmingCharacters(in: .whitespacesAndNewlines)
                throw EngineError(message: message.isEmpty
                    ? String(localized: "\(executable.lastPathComponent) exited with status \(process.terminationStatus)")
                    : message)
            }
            return ShellResult(status: process.terminationStatus, stdout: output, stderr: errors)
        }.value
    }
}
