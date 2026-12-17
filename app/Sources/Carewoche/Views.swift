import AppKit
import CarewocheKit
import SwiftUI

struct ContentView: View {
    @Bindable var model: AppModel

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Header(model: model)
            Picker("Area", selection: $model.tab) {
                ForEach(Tab.allCases) { tab in
                    let badge = model.badge(for: tab)
                    Text(verbatim: badge > 0 ? "\(tab.title) \(badge)" : tab.title).tag(tab)
                }
            }
            .pickerStyle(.segmented)
            .labelsHidden()

            ScrollView {
                VStack(alignment: .leading, spacing: 8) {
                    if model.tab == .now {
                        NowView(model: model)
                    }
                    FindingList(model: model, findings: model.findings(for: model.tab), showsEmptyState: model.tab != .now)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }

            if let message = model.message {
                HStack(alignment: .top) {
                    Text(message).font(.caption).foregroundStyle(.secondary)
                    Spacer()
                    Button("OK") { model.message = nil }.buttonStyle(.borderless).font(.caption)
                }
            }
            Footer(model: model)
        }
        .padding(14)
        .frame(width: 480, height: 600)
    }
}

struct Header: View {
    let model: AppModel

    var body: some View {
        HStack(spacing: 12) {
            Text("Carewoche").font(.headline)
            if let report = model.report {
                Counter(severity: .critical, count: report.count(.critical))
                Counter(severity: .warning, count: report.count(.warning))
                Counter(severity: .info, count: report.count(.info))
            }
            Spacer()
            if let report = model.report {
                Text(report.generatedAt, format: .dateTime.hour().minute())
                    .font(.caption).foregroundStyle(.secondary)
            }
            Button {
                Task { await model.refresh() }
            } label: {
                if model.isScanning {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: "arrow.clockwise")
                }
            }
            .buttonStyle(.borderless)
            .disabled(model.isScanning)
            .help("Check again")
        }
    }
}

struct Counter: View {
    let severity: Severity
    let count: Int

    var body: some View {
        HStack(spacing: 3) {
            Circle().fill(severity.color).frame(width: 8, height: 8)
            Text("\(count)").font(.caption).monospacedDigit()
        }
        .help(severity.label)
    }
}

struct FindingList: View {
    let model: AppModel
    let findings: [Finding]
    let showsEmptyState: Bool

    var body: some View {
        if findings.isEmpty {
            if showsEmptyState {
                Label("All good", systemImage: "checkmark.circle")
                    .foregroundStyle(.secondary)
                    .padding(.vertical, 20)
                    .frame(maxWidth: .infinity)
            }
        } else {
            ForEach(findings) { finding in
                FindingRow(model: model, finding: finding)
                Divider()
            }
        }
    }
}

struct FindingRow: View {
    let model: AppModel
    let finding: Finding

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .top, spacing: 8) {
                Circle().fill(finding.severity.color).frame(width: 9, height: 9).padding(.top, 4)
                VStack(alignment: .leading, spacing: 2) {
                    Text(finding.title).font(.callout.weight(.medium)).lineLimit(2)
                    if let detail = finding.detail {
                        Text(detail).font(.caption).foregroundStyle(.secondary).lineLimit(2)
                    }
                }
                .help(finding.detail ?? finding.title)
                Spacer(minLength: 4)
                IconActions(model: model, finding: finding, actions: finding.actions)
            }
            ConfirmationBar(model: model, owner: finding.id, actions: finding.actions)
                .padding(.leading, 17)
        }
        .padding(.vertical, 2)
    }
}

struct IconActions: View {
    let model: AppModel
    let finding: Finding?
    let actions: [Action]

    var body: some View {
        HStack(spacing: 2) {
            ForEach(actions, id: \.self) { action in
                Button {
                    model.request(action, of: finding)
                } label: {
                    Image(systemName: action.symbol)
                        .frame(width: 24, height: 22)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.borderless)
                .help(action.tooltip)
                .accessibilityLabel(action.label)
            }
        }
    }
}

struct ConfirmationBar: View {
    let model: AppModel
    let owner: String
    let actions: [Action]

    private var pendingAction: Action? {
        guard let pending = model.pending, pending.findingID == owner, actions.contains(pending.action) else { return nil }
        return pending.action
    }

    var body: some View {
        if let action = pendingAction {
            HStack(spacing: 6) {
                Text(action.confirmation)
                    .font(.caption).foregroundStyle(.orange).lineLimit(2).truncationMode(.middle)
                    .help(action.command ?? action.target ?? "")
                Spacer(minLength: 4)
                Button {
                    model.confirm()
                } label: {
                    Image(systemName: "checkmark.circle.fill").foregroundStyle(.red)
                }
                .help("Confirm")
                .accessibilityLabel("Confirm")
                Button {
                    model.cancel()
                } label: {
                    Image(systemName: "xmark.circle")
                }
                .help("Cancel")
                .accessibilityLabel("Cancel")
            }
            .buttonStyle(.borderless)
        }
    }
}

struct NowView: View {
    let model: AppModel

    var body: some View {
        if let report = model.report {
            ProcessTable(model: model, title: "CPU now", processes: report.topCpu) { Format.percent($0.cpuPercent) }
            ProcessTable(model: model, title: "RAM now", processes: report.topMemory) { Format.bytes($0.rssBytes) }
        }
        HistoryTable(history: model.history)
    }
}

struct ProcessTable: View {
    let model: AppModel
    let title: LocalizedStringKey
    let processes: [RunningProcess]
    let metric: (RunningProcess) -> String

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(title).font(.subheadline.weight(.semibold))
            ForEach(processes) { process in
                HStack {
                    Text(metric(process)).monospacedDigit().frame(width: 72, alignment: .trailing)
                    Text(process.label).lineLimit(1).truncationMode(.middle)
                    Spacer()
                    Text("for \(Format.duration(Date.now.timeIntervalSince(process.started)))")
                        .foregroundStyle(.secondary)
                    Button {
                        model.request(process.quitAction, of: nil)
                    } label: {
                        Image(systemName: "xmark.circle")
                    }
                    .buttonStyle(.borderless)
                    .help(process.quitAction.tooltip)
                    .accessibilityLabel(process.quitAction.label)
                }
                .font(.caption)
                ConfirmationBar(model: model, owner: "process", actions: [process.quitAction])
            }
        }
        .padding(.bottom, 6)
    }
}

struct HistoryTable: View {
    let history: [UsageSummary]

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("Last 24 hours").font(.subheadline.weight(.semibold))
            if history.isEmpty {
                Text("No samples yet. The background agent samples every minute.")
                    .font(.caption).foregroundStyle(.secondary)
            } else {
                ForEach(history.prefix(8)) { usage in
                    HStack {
                        Text("avg \(Format.percent(usage.averageCpuPercent))").monospacedDigit().frame(width: 72, alignment: .trailing)
                        Text(usage.owner).lineLimit(1)
                        Spacer()
                        Text("max \(Format.bytes(usage.peakRssBytes)), active \(Format.percent(usage.activeShare * 100))")
                            .foregroundStyle(.secondary)
                    }
                    .font(.caption)
                }
            }
        }
        .padding(.bottom, 6)
    }
}

struct Footer: View {
    @Bindable var model: AppModel

    var body: some View {
        HStack {
            Toggle("Record history", isOn: $model.recordHistory)
            Toggle("Open at login", isOn: $model.launchAtLogin)
            Spacer()
            Button("Quit Carewoche") { NSApplication.shared.terminate(nil) }
        }
        .toggleStyle(.checkbox)
        .font(.caption)
        .controlSize(.small)
    }
}

extension Severity {
    var color: Color {
        switch self {
        case .critical: .red
        case .warning: .orange
        case .info: .blue
        }
    }

    var label: String {
        switch self {
        case .critical: String(localized: "critical")
        case .warning: String(localized: "warnings")
        case .info: String(localized: "notes")
        }
    }
}

extension Action {
    var symbol: String {
        switch kind {
        case .trash: "trash"
        case .quit: "xmark.circle"
        case .reveal: "folder"
        case .run: needsAdmin ? "terminal" : "sparkles"
        case .copy: "terminal"
        }
    }

    var tooltip: String {
        switch kind {
        case .trash: String(localized: "Move to Trash")
        case .quit: needsAdmin ? String(localized: "Quitting needs admin rights: copy command") : String(localized: "Quit")
        case .reveal: String(localized: "Show in Finder")
        case .run: needsAdmin ? String(localized: "Needs admin rights: copy command\n\(command ?? "")") : "\(label): \(command ?? "")"
        case .copy: String(localized: "Copy command to run in Terminal\n\(command ?? "")")
        }
    }

    var confirmation: String {
        switch kind {
        case .trash: String(localized: "Move to Trash: \(target ?? "")")
        case .quit: String(localized: "Quit process \(target ?? "")?")
        case .run: String(localized: "Run: \(command ?? "")")
        default: label
        }
    }
}

extension RunningProcess {
    var quitAction: Action {
        Action(kind: .quit, label: String(localized: "Quit"), target: String(pid), command: "kill \(pid)", needsAdmin: user != NSUserName())
    }
}
