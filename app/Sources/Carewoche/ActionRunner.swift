import AppKit
import CarewocheKit
import Foundation

enum ActionRunner {
    @MainActor
    static func perform(_ action: Action) async throws -> String? {
        switch action.kind {
        case .reveal:
            guard let target = action.target else { return nil }
            NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: target)])
            return nil

        case .copy:
            guard let command = action.command else { return nil }
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(command, forType: .string)
            return String(localized: "Command copied. Paste it into Terminal.")

        case .trash:
            guard let target = action.target else { return nil }
            guard TrashPolicy.isAllowed(target) else {
                throw EngineError(message: String(localized: "This location is protected and will not be moved: \(target)"))
            }
            try FileManager.default.trashItem(at: URL(fileURLWithPath: target), resultingItemURL: nil)
            return String(localized: "Moved to Trash. The space is freed when you empty the Trash.")

        case .quit:
            guard let target = action.target, let pid = pid_t(target) else { return nil }
            if action.needsAdmin {
                return try await perform(Action(kind: .copy, label: action.label, command: action.command))
            }
            guard kill(pid, SIGTERM) == 0 else {
                throw EngineError(message: String(localized: "Could not quit process \(pid)."))
            }
            return String(localized: "Process quit.")

        case .run:
            guard let command = action.command else { return nil }
            if action.needsAdmin {
                return try await perform(Action(kind: .copy, label: action.label, command: command))
            }
            _ = try await Shell.run(executable: URL(fileURLWithPath: "/bin/zsh"), arguments: ["-lc", command])
            return String(localized: "Done.")
        }
    }
}
