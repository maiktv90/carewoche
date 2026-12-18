import CarewocheKit
import Foundation
import Observation
import ServiceManagement

enum Tab: String, CaseIterable, Identifiable {
    case now, security, storage, cleanup

    var id: String { rawValue }

    var title: String {
        switch self {
        case .now: String(localized: "Now")
        case .security: String(localized: "Security")
        case .storage: String(localized: "Storage")
        case .cleanup: String(localized: "Cleanup")
        }
    }

    var areas: [Area] {
        switch self {
        case .now: [.processes]
        case .security: [.security, .backup]
        case .storage: [.storage]
        case .cleanup: [.cleanup]
        }
    }
}

struct PendingAction: Equatable {
    let findingID: String
    let action: Action
}

@MainActor
@Observable
final class AppModel {
    private static let refreshInterval: Duration = .seconds(15 * 60)
    private static let historyHours = 24
    private static let recordHistoryKey = "recordHistory"

    var report: Report?
    var history: [UsageSummary] = []
    var isScanning = false
    var message: String?
    var tab: Tab = .security
    var pending: PendingAction?

    var recordHistory: Bool {
        didSet {
            UserDefaults.standard.set(recordHistory, forKey: Self.recordHistoryKey)
            Task { await applyHistorySetting() }
        }
    }

    var launchAtLogin: Bool {
        didSet { applyLaunchAtLogin() }
    }

    private let engine: Engine?

    init() {
        engine = Engine.locate()
        UserDefaults.standard.register(defaults: [Self.recordHistoryKey: true])
        recordHistory = UserDefaults.standard.bool(forKey: Self.recordHistoryKey)
        launchAtLogin = SMAppService.mainApp.status == .enabled
        if engine == nil {
            message = String(localized: "Engine not found. Build the app with scripts/build-app.sh.")
        }
        Task { await start() }
    }

    var menuBarSymbol: String {
        switch report?.worstSeverity {
        case .critical: "exclamationmark.shield.fill"
        case .warning: "exclamationmark.triangle"
        default: "checkmark.shield"
        }
    }

    func findings(for tab: Tab) -> [Finding] {
        report?.findings(in: tab.areas) ?? []
    }

    func badge(for tab: Tab) -> Int {
        findings(for: tab).filter { $0.severity >= .warning }.count
    }

    private func start() async {
        await applyHistorySetting()
        while !Task.isCancelled {
            await refresh()
            try? await Task.sleep(for: Self.refreshInterval)
        }
    }

    func refreshIfStale() async {
        guard ReportFreshness.isStale(report?.generatedAt) else { return }
        await refresh()
    }

    func refresh() async {
        guard let engine, !isScanning else { return }
        isScanning = true
        defer { isScanning = false }
        do {
            report = try await engine.scan()
            history = (try? await engine.history(since: Self.historyHours)) ?? []
            if tab == .security, findings(for: .security).isEmpty, let busiest = Tab.allCases.max(by: { badge(for: $0) < badge(for: $1) }) {
                tab = busiest
            }
        } catch {
            message = error.localizedDescription
        }
    }

    func request(_ action: Action, of finding: Finding?) {
        guard action.needsConfirmation else {
            Task { await run(action) }
            return
        }
        pending = PendingAction(findingID: finding?.id ?? "process", action: action)
    }

    func confirm() {
        guard let pending else { return }
        self.pending = nil
        Task { await run(pending.action) }
    }

    func cancel() {
        pending = nil
    }

    private func run(_ action: Action) async {
        do {
            message = try await ActionRunner.perform(action)
            if action.kind != .reveal && action.kind != .copy {
                await refresh()
            }
        } catch {
            message = error.localizedDescription
        }
    }

    private func applyHistorySetting() async {
        guard let engine else { return }
        do {
            if recordHistory {
                try await engine.installAgent()
            } else {
                try await engine.uninstallAgent()
            }
        } catch {
            message = String(localized: "Background agent: \(error.localizedDescription)")
        }
    }

    private func applyLaunchAtLogin() {
        do {
            if launchAtLogin {
                try SMAppService.mainApp.register()
            } else {
                try SMAppService.mainApp.unregister()
            }
        } catch {
            message = String(localized: "Open at login: \(error.localizedDescription)")
        }
    }
}
