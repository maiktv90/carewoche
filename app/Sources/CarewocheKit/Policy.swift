import Foundation

public enum TrashPolicy {
    public static func isAllowed(_ path: String, home: String = NSHomeDirectory()) -> Bool {
        let target = URL(fileURLWithPath: path).standardizedFileURL.resolvingSymlinksInPath().path
        let homePath = URL(fileURLWithPath: home).standardizedFileURL.resolvingSymlinksInPath().path
        guard target.hasPrefix(homePath + "/") else { return false }
        let relative = String(target.dropFirst(homePath.count + 1))
        let protected = [
            "Applications", "Desktop", "Documents", "Downloads", "Library", "Library/Keychains",
            "Movies", "Music", "Pictures", "Public", ".ssh", ".gnupg",
        ]
        return !relative.isEmpty && !protected.contains(relative)
    }
}

public enum ReportFreshness {
    public static let maximumAge: TimeInterval = 60

    public static func isStale(_ generatedAt: Date?, now: Date = .now) -> Bool {
        guard let generatedAt else { return true }
        return now.timeIntervalSince(generatedAt) > maximumAge
    }
}

public enum Format {
    public static func bytes(_ count: Int64, locale: Locale = .autoupdatingCurrent) -> String {
        count.formatted(.byteCount(style: .file).locale(locale))
    }

    public static func memory(_ count: Int64, locale: Locale = .autoupdatingCurrent) -> String {
        count.formatted(.byteCount(style: .memory).locale(locale))
    }

    public static func duration(_ interval: TimeInterval, locale: Locale = .autoupdatingCurrent) -> String {
        let rounded = Duration.seconds(max(60, interval))
        return rounded.formatted(.units(allowed: [.days, .hours, .minutes], width: .abbreviated, maximumUnitCount: 2).locale(locale))
    }

    public static func percent(_ value: Double, locale: Locale = .autoupdatingCurrent) -> String {
        (value / 100).formatted(.percent.precision(.fractionLength(0)).locale(locale))
    }
}
