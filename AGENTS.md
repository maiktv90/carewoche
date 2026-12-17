# Carewoche

Carewoche gives an overview of a developer Mac: what uses CPU and RAM and for how long, what takes disk space without being needed, what can be cleaned up, what is a security risk, and whether a backup exists. Every finding comes with a concrete action.

Two parts:

- **Engine** (Go, repository root): checks, CLI and the LaunchAgent `app.carewoche.sampler` that runs `carewoche sample` every minute.
- **App** (SwiftUI, `app/`): a menu bar app that runs the bundled engine, renders `scan --json` and `history --json`, and executes actions after an inline confirmation. `CarewocheKit` holds models, engine client and policies and is unit-tested; the `Carewoche` target holds views and AppKit calls.

The JSON between them is a contract. `internal/scan/contract_test.go` keeps `app/Tests/CarewocheKitTests/Fixtures/report.json` current and the Swift tests decode it. After a format change run `go test ./internal/scan -update` and adapt the decoder.

## Rules

1. **Secret values never leave the engine.** A finding names the file, the line and the variable, never the value. Key and certificate files are classified by name only and never opened. `Finding` has no field a value could go into. `internal/scan/canary_test.go` plants marked secrets and fails if the marker shows up in any output; keep it covering every new check.
2. **No network.** The engine imports nothing from `net`. `internal/scan/imports_test.go` enforces this.
3. **Commands run only through `system.Runner`**, so every check is testable with `systemtest.Runner`. Never `os/exec` outside `internal/system`.
4. **Actions are reversible or confirmed.** `trash` moves to the Trash, `run` is a command the app may execute after confirmation, `copy` is shown for the user to run, always when admin rights are needed. The app never trashes outside the home directory or the protected top-level folders (`TrashPolicy`).
5. **Never read `~/.ssh` or `~/.gnupg`.**
6. **Process data never includes the command line.** Arguments can contain tokens. Allowed: `comm`, the parent PID, the working directory (`lsof -d cwd`, shown only inside the home folder) and the JVM main class or jar (`jps -l`, never `-m` or `-v`).
7. **User-facing text follows the macOS language, English and German.** Code and commits are English.
   - Engine: every message is an `i18n.Text{En, De}`, picked with `env.Lang.T`. The language comes from `AppleLanguages`, overridable with `CAREWOCHE_LANG`; the app always passes its own UI language so both agree. `internal/scan/translations_test.go` fails on a missing language or mismatched placeholders.
   - App: English source strings in code, German in `app/Resources/Localizable.xcstrings`. After adding or changing a string run `scripts/sync-strings.sh` and translate the new entries; a Swift test fails on any untranslated entry and CI fails if the catalog is out of sync.

## Commands

```bash
go test -race ./...
go run ./cmd/carewoche scan
go run ./cmd/carewoche scan --json
go run ./cmd/carewoche sample
go run ./cmd/carewoche history --since 24h
```

App:

```bash
cd app && swift test
scripts/build-app.sh
cp -R dist/Carewoche.app ~/Applications/
```

The app installs the LaunchAgent on start while "Record history" is on, pointing at its bundled engine. `carewoche agent uninstall` removes it.

Landing page (`site/`, served at carewoche.app by `.github/workflows/pages.yml` on every merge to `main`): static HTML, CSS and one script, no frameworks, no external resources, no tracking. The Content-Security-Policy allows only same-origin files, so no inline styles or scripts. Preview with `python3 -m http.server -d site`.

The check for repositories outside a workspace is off unless `workspace` is set in `~/Library/Application Support/Carewoche/config.json` or `CAREWOCHE_WORKSPACE`. The config decoder rejects unknown fields.

Strings:

```bash
scripts/sync-strings.sh
```
