import Foundation
import Testing
@testable import CarewocheKit

private let engineReport = """
{
  "generatedAt": "2026-12-17T11:57:03.123456+01:00",
  "findings": [
    {
      "id": "security/shell-secret/~/.zshrc/NPM_TOKEN",
      "area": "security",
      "severity": "critical",
      "title": "NPM_TOKEN im Klartext in ~/.zshrc",
      "detail": "Zeile 29.",
      "path": "~/.zshrc",
      "actions": [{"kind": "copy", "label": "Store a new token in the keychain", "command": "security add-generic-password -a \\"$USER\\" -s NPM_TOKEN -w"}]
    },
    {
      "id": "storage/gradle-caches",
      "area": "storage",
      "severity": "warning",
      "title": "Gradle-Cache belegt 10,3 GB",
      "sizeBytes": 10300000000,
      "actions": [{"kind": "trash", "label": "Move to Trash", "target": "/Users/tester/.gradle/caches"}]
    },
    {
      "id": "processes/memory/4026",
      "area": "processes",
      "severity": "warning",
      "title": "OrbStack belegt 10,3 GB RAM",
      "since": "2026-12-13T21:00:00+01:00",
      "actions": [{"kind": "quit", "label": "Beenden", "target": "4026", "command": "sudo kill 4026", "needsAdmin": true}]
    }
  ],
  "topCpu": [{"pid": 6590, "user": "tester", "command": "com.apple.WebKit.GPU", "cpuPercent": 156.7, "rssBytes": 1000, "started": "2026-12-16T17:07:00Z"}],
  "topMemory": [{"pid": 4026, "user": "tester", "command": "OrbStack Helper", "app": "OrbStack", "cpuPercent": 43.5, "rssBytes": 10300000000, "started": "2026-12-13T21:00:00+01:00"}]
}
"""

@Test func decodesTheEngineReport() throws {
    let report = try EngineJSON.decoder().decode(Report.self, from: Data(engineReport.utf8))
    #expect(report.findings.count == 3)
    #expect(report.worstSeverity == .critical)
    #expect(report.count(.warning) == 2)
    #expect(report.errors.isEmpty)
    #expect(report.findings(in: [.storage]).first?.sizeBytes == 10_300_000_000)
    #expect(report.findings[2].actions.first?.needsAdmin == true)
    #expect(report.findings[0].actions.first?.needsAdmin == false)
    #expect(report.topMemory.first?.label == "OrbStack (OrbStack Helper)")
    #expect(report.topCpu.first?.label == "com.apple.WebKit.GPU")
}

@Test func decodesTheFixtureTheEngineProduces() throws {
    let url = try #require(Bundle.module.url(forResource: "report", withExtension: "json", subdirectory: "Fixtures"))
    let report = try EngineJSON.decoder().decode(Report.self, from: Data(contentsOf: url))
    #expect(report.worstSeverity == .critical)
    #expect(report.findings.contains { $0.id == "backup/none" })
    #expect(report.findings.contains { $0.area == .processes && $0.since != nil })
    #expect(report.topCpu.first?.pid == 42)
    #expect(report.errors.isEmpty)
}

@Test func decodesHistoryIncludingAnEmptyOne() throws {
    let decoder = EngineJSON.decoder()
    #expect(try decoder.decode([UsageSummary]?.self, from: Data("null".utf8)) == nil)
    let json = """
    [{"owner": "java", "averageCpuPercent": 37.5, "peakCpuPercent": 100, "peakRssBytes": 2147483648, "activeShare": 0.5, "firstSeen": "2026-12-01T10:00:00Z", "lastSeen": "2026-12-01T10:03:00Z"}]
    """
    let history = try decoder.decode([UsageSummary].self, from: Data(json.utf8))
    #expect(history.first?.owner == "java")
}

@Test func trashPolicyKeepsToTheHomeDirectoryAndSparesProtectedFolders() {
    let home = FileManager.default.temporaryDirectory.appendingPathComponent("carewoche-home-\(UUID().uuidString)").path
    #expect(TrashPolicy.isAllowed("\(home)/.gradle/caches", home: home))
    #expect(TrashPolicy.isAllowed("\(home)/Downloads/client_secret.json", home: home))
    #expect(!TrashPolicy.isAllowed(home, home: home))
    #expect(!TrashPolicy.isAllowed("\(home)/Documents", home: home))
    #expect(!TrashPolicy.isAllowed("\(home)/Library", home: home))
    #expect(!TrashPolicy.isAllowed("\(home)/.ssh", home: home))
    #expect(!TrashPolicy.isAllowed("\(home)/../other", home: home))
    #expect(!TrashPolicy.isAllowed("/usr/local/bin/grld", home: home))
}

@Test func formatsFollowTheLocale() {
    let english = Locale(identifier: "en_US")
    let german = Locale(identifier: "de_DE")
    #expect(Format.bytes(10_300_000_000, locale: english) == "10.3 GB")
    #expect(Format.bytes(10_300_000_000, locale: german) == "10,3\u{00A0}GB")
    #expect(Format.percent(57.4, locale: english) == "57%")
    #expect(Format.percent(57.4, locale: german) == "57\u{00A0}%")
    #expect(Format.duration(3 * 3600 + 12 * 60, locale: english) == "3 hr, 12 min")
    #expect(Format.duration(3 * 3600 + 12 * 60, locale: german) == "3 Std., 12 Min.")
    #expect(Format.duration(30, locale: english) == "1 min")
}

@Test func onlyActionsThatChangeSomethingAskFirst() {
    #expect(Action(kind: .trash, label: "x", target: "/tmp/x").needsConfirmation)
    #expect(Action(kind: .run, label: "Leeren", command: "go clean -cache").needsConfirmation)
    #expect(!Action(kind: .run, label: "Entfernen", command: "sudo rm x", needsAdmin: true).needsConfirmation)
    #expect(!Action(kind: .reveal, label: "Zeigen", target: "/tmp").needsConfirmation)
    #expect(!Action(kind: .copy, label: "Kopieren", command: "x").needsConfirmation)
}

@Test func everyStringHasAGermanTranslationWithTheSamePlaceholders() throws {
    let catalogURL = URL(fileURLWithPath: #filePath)
        .deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .appendingPathComponent("Resources/Localizable.xcstrings")
    let catalog = try JSONDecoder().decode(StringCatalog.self, from: Data(contentsOf: catalogURL))
    #expect(catalog.sourceLanguage == "en")
    for (key, entry) in catalog.strings where entry.shouldTranslate != false {
        let german = entry.localizations?["de"]?.stringUnit
        #expect(german?.state == "translated", "\(key) has no German translation")
        let source = entry.localizations?["en"]?.stringUnit?.value ?? key
        #expect(placeholders(in: german?.value ?? "") == placeholders(in: source), "\(key): placeholders differ")
    }
}

private struct StringCatalog: Decodable {
    struct Entry: Decodable {
        let shouldTranslate: Bool?
        let localizations: [String: Localization]?
    }

    struct Localization: Decodable {
        let stringUnit: StringUnit?
    }

    struct StringUnit: Decodable {
        let state: String
        let value: String
    }

    let sourceLanguage: String
    let strings: [String: Entry]
}

private func placeholders(in format: String) -> [String] {
    let pattern = /%(?:(\d+)\$)?(?:ll|l)?([@dfs])/
    return format.matches(of: pattern).enumerated()
        .map { index, match in "\(match.output.1.map(String.init) ?? String(index + 1)):\(match.output.2)" }
        .sorted()
}

@Test func capacityGaugesDecodeFromTheEngineFixture() throws {
    let url = try #require(Bundle.module.url(forResource: "report", withExtension: "json", subdirectory: "Fixtures"))
    let report = try EngineJSON.decoder().decode(Report.self, from: Data(contentsOf: url))
    let disk = try #require(report.capacity.first { $0.kind == .disk })
    let memory = try #require(report.capacity.first { $0.kind == .memory })
    #expect(disk.severity == .critical)
    #expect(abs(disk.usedShare - 0.92) < 0.001)
    #expect(memory.swapUsedBytes == 1 << 30)
    #expect(Format.memory(64 << 30, locale: Locale(identifier: "en_US")) == "64 GB")
}

@Test func aReportOlderThanAMinuteIsRefreshedWhenTheMenuOpens() {
    let now = Date(timeIntervalSince1970: 1_000_000)
    #expect(ReportFreshness.isStale(nil, now: now))
    #expect(!ReportFreshness.isStale(now.addingTimeInterval(-59), now: now))
    #expect(ReportFreshness.isStale(now.addingTimeInterval(-61), now: now))
}
