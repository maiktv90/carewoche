# Carewoche

A menu bar app that keeps an eye on your developer Mac: what eats CPU and RAM and for how long, which caches and leftovers take space, which secrets lie around in plain text, and whether you have a backup. Every finding comes with an action you can take on the spot.

Everything runs locally. Carewoche has no network code, never reads secret values and never sends anything anywhere.

## What it checks

| Area | Findings |
|---|---|
| Security | Private keys, certificates, OAuth client secrets, credential exports and recovery codes lying in your home folder; tokens in plain text in shell files, `~/.npmrc`, `~/.netrc` and `~/.docker/config.json`; FileVault and firewall turned off |
| Backup | No Time Machine destination, or no backup for over a week |
| Processes | Processes using a lot of CPU for a long time or a lot of RAM, with a history of the last 14 days |
| Storage | Package manager and build caches (Gradle, npm, pnpm, Go, Homebrew, Xcode and more) and reclaimable Docker data |
| Cleanup | Non-LTS JDKs, the python.org Python next to Homebrew, dead links in `/usr/local/bin`, old downloads, Git repositories outside your workspace |

Actions are reversible or confirmed: files go to the Trash, commands run only after you confirm them, and anything that needs admin rights is copied for you to run in Terminal. The app never moves your standard folders such as Documents or Library.

## Install

Requirements: macOS 14 or later, Xcode 16 or later, Go (version in `go.mod`).

```bash
git clone https://github.com/maiktv90/carewoche.git
cd carewoche
scripts/build-app.sh
cp -R dist/Carewoche.app ~/Applications/
open ~/Applications/Carewoche.app
```

Building from source avoids Gatekeeper prompts, since the app is not downloaded. Signed and notarized releases are planned.

On first start the app installs a LaunchAgent (`app.carewoche.sampler`) that records running processes once a minute at background priority. Turn off "Record history" in the app to remove it.

The engine also works on its own:

```bash
go run ./cmd/carewoche scan
go run ./cmd/carewoche history --since 24h
```

## Configuration

Optional, in `~/Library/Application Support/Carewoche/config.json`:

```json
{
  "workspace": "~/code"
}
```

`workspace` turns on the check for Git repositories outside that folder. Without it the check is off. `CAREWOCHE_WORKSPACE` overrides the file.

The language follows macOS (English and German). `CAREWOCHE_LANG=en|de` overrides it on the command line.

## Privacy

- Findings name the file, line and variable of a secret, never its value. Key and certificate files are recognized by name and never opened.
- `~/.ssh` and `~/.gnupg` are never read.
- Process data uses the executable name, the working directory and, for Java, the main class (so "java" shows up as "Gradle worker in ~/code/shop"), never command-line arguments, which can contain tokens.
- History is stored in `~/Library/Application Support/Carewoche` with owner-only permissions and kept for 14 days.

Tests enforce these rules: a canary test plants marked secrets and fails if the marker shows up in any output, and an import test fails if the engine gains network access. See [SECURITY.md](SECURITY.md).

## Uninstall

```bash
~/Applications/Carewoche.app/Contents/Resources/carewoche agent uninstall
rm -rf ~/Applications/Carewoche.app ~/"Library/Application Support/Carewoche"
```

## Development

The repository holds a Go engine (checks, CLI, LaunchAgent) and a SwiftUI app in `app/` that renders the engine's JSON. [AGENTS.md](AGENTS.md) describes the architecture, the rules every change must keep and the commands for tests, string catalog and builds. See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## License

Carewoche is free software under the [GNU General Public License v3.0 or later](LICENSE). You may use, study, change and share it; every version you distribute must stay open under the same license.
