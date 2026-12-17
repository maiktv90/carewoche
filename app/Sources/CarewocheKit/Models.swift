import Foundation

public enum Severity: String, Decodable, Comparable, Sendable {
    case info, warning, critical

    private var rank: Int {
        switch self {
        case .info: 0
        case .warning: 1
        case .critical: 2
        }
    }

    public static func < (lhs: Severity, rhs: Severity) -> Bool { lhs.rank < rhs.rank }
}

public enum Area: String, Decodable, Sendable, CaseIterable {
    case security, backup, processes, storage, cleanup
}

public enum ActionKind: String, Decodable, Sendable {
    case trash, quit, reveal, run, copy
}

public struct Action: Decodable, Hashable, Sendable {
    public let kind: ActionKind
    public let label: String
    public let target: String?
    public let command: String?
    public let needsAdmin: Bool

    public init(kind: ActionKind, label: String, target: String? = nil, command: String? = nil, needsAdmin: Bool = false) {
        self.kind = kind
        self.label = label
        self.target = target
        self.command = command
        self.needsAdmin = needsAdmin
    }

    enum CodingKeys: String, CodingKey { case kind, label, target, command, needsAdmin }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        kind = try container.decode(ActionKind.self, forKey: .kind)
        label = try container.decode(String.self, forKey: .label)
        target = try container.decodeIfPresent(String.self, forKey: .target)
        command = try container.decodeIfPresent(String.self, forKey: .command)
        needsAdmin = try container.decodeIfPresent(Bool.self, forKey: .needsAdmin) ?? false
    }

    public var needsConfirmation: Bool {
        !needsAdmin && (kind == .trash || kind == .quit || kind == .run)
    }
}

public struct Finding: Decodable, Identifiable, Hashable, Sendable {
    public let id: String
    public let area: Area
    public let severity: Severity
    public let title: String
    public let detail: String?
    public let path: String?
    public let sizeBytes: Int64?
    public let since: Date?
    public let actions: [Action]

    enum CodingKeys: String, CodingKey { case id, area, severity, title, detail, path, sizeBytes, since, actions }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        id = try container.decode(String.self, forKey: .id)
        area = try container.decode(Area.self, forKey: .area)
        severity = try container.decode(Severity.self, forKey: .severity)
        title = try container.decode(String.self, forKey: .title)
        detail = try container.decodeIfPresent(String.self, forKey: .detail)
        path = try container.decodeIfPresent(String.self, forKey: .path)
        sizeBytes = try container.decodeIfPresent(Int64.self, forKey: .sizeBytes)
        since = try container.decodeIfPresent(Date.self, forKey: .since)
        actions = try container.decodeIfPresent([Action].self, forKey: .actions) ?? []
    }
}

public struct RunningProcess: Decodable, Identifiable, Hashable, Sendable {
    public let pid: Int
    public let user: String
    public let command: String
    public let app: String?
    public let role: String?
    public let workingDir: String?
    public let parent: String?
    public let cpuPercent: Double
    public let rssBytes: Int64
    public let started: Date

    public var id: Int { pid }

    public var label: String {
        if let app, !app.isEmpty, app != command { return "\(app) (\(command))" }
        if let role, !role.isEmpty { return "\(role) (\(command))" }
        return command
    }

    public var displayWorkingDir: String? {
        workingDir.map { ($0 as NSString).abbreviatingWithTildeInPath }
    }
}

public struct CapacityGauge: Decodable, Identifiable, Hashable, Sendable {
    public enum Kind: String, Decodable, Sendable {
        case disk, memory
    }

    public let kind: Kind
    public let usedBytes: Int64
    public let totalBytes: Int64
    public let swapUsedBytes: Int64
    public let severity: Severity

    public var id: Kind { kind }

    public var usedShare: Double {
        totalBytes > 0 ? min(1, Double(usedBytes) / Double(totalBytes)) : 0
    }

    enum CodingKeys: String, CodingKey { case kind, usedBytes, totalBytes, swapUsedBytes, severity }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        kind = try container.decode(Kind.self, forKey: .kind)
        usedBytes = try container.decode(Int64.self, forKey: .usedBytes)
        totalBytes = try container.decode(Int64.self, forKey: .totalBytes)
        swapUsedBytes = try container.decodeIfPresent(Int64.self, forKey: .swapUsedBytes) ?? 0
        severity = try container.decode(Severity.self, forKey: .severity)
    }
}

public struct Report: Decodable, Sendable {
    public let generatedAt: Date
    public let capacity: [CapacityGauge]
    public let findings: [Finding]
    public let topCpu: [RunningProcess]
    public let topMemory: [RunningProcess]
    public let errors: [String]

    enum CodingKeys: String, CodingKey { case generatedAt, capacity, findings, topCpu, topMemory, errors }

    public init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        generatedAt = try container.decode(Date.self, forKey: .generatedAt)
        capacity = try container.decodeIfPresent([CapacityGauge].self, forKey: .capacity) ?? []
        findings = try container.decodeIfPresent([Finding].self, forKey: .findings) ?? []
        topCpu = try container.decodeIfPresent([RunningProcess].self, forKey: .topCpu) ?? []
        topMemory = try container.decodeIfPresent([RunningProcess].self, forKey: .topMemory) ?? []
        errors = try container.decodeIfPresent([String].self, forKey: .errors) ?? []
    }

    public var worstSeverity: Severity? {
        findings.map(\.severity).max()
    }

    public func count(_ severity: Severity) -> Int {
        findings.filter { $0.severity == severity }.count
    }

    public func findings(in areas: [Area]) -> [Finding] {
        findings.filter { areas.contains($0.area) }
    }
}

public struct UsageSummary: Decodable, Identifiable, Hashable, Sendable {
    public let owner: String
    public let averageCpuPercent: Double
    public let peakCpuPercent: Double
    public let peakRssBytes: Int64
    public let activeShare: Double
    public let firstSeen: Date
    public let lastSeen: Date

    public var id: String { owner }
}

public enum EngineJSON {
    public static func decoder() -> JSONDecoder {
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .custom { decoder in
            let text = try decoder.singleValueContainer().decode(String.self)
            if let date = parseRFC3339(text) {
                return date
            }
            throw DecodingError.dataCorrupted(.init(codingPath: decoder.codingPath, debugDescription: "Unknown date format"))
        }
        return decoder
    }

    static func parseRFC3339(_ text: String) -> Date? {
        let withFraction = ISO8601DateFormatter()
        withFraction.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        if let date = withFraction.date(from: text) {
            return date
        }
        return ISO8601DateFormatter().date(from: text)
    }
}
