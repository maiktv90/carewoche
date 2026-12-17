# Security

Carewoche looks at the places where secrets live. That only works if it can be trusted not to become a leak itself, so these guarantees are part of the design and covered by tests.

## Guarantees

| Guarantee | Enforced by |
|---|---|
| Secret values never appear in any output: findings carry file, line and variable name only | `internal/scan/canary_test.go` plants marked secrets in the checked locations and fails if the marker shows up in text or JSON output |
| Key and certificate files are classified by name and never opened | Code review; `Finding` has no field a value could go into |
| No network access | `internal/scan/imports_test.go` fails on any import of `net`, `net/*` or `crypto/tls` |
| `~/.ssh` and `~/.gnupg` are never read | Code review |
| Process data never includes command-line arguments: only the executable name, working directory and JVM main class | `ps -o comm`, `lsof -d cwd`, `jps -l`; code review |
| Commands run only through one audited runner | `internal/scan/imports_test.go` allows `os/exec` only in `internal/system` |
| History files are readable by the owner only | Files `0600`, directory `0700` |

The app executes commands only after confirmation, never with admin rights, and refuses to move standard folders such as Documents, Library or Downloads to the Trash.

## Reporting a vulnerability

Please report vulnerabilities privately through [GitHub's private vulnerability reporting](https://github.com/maiktv90/carewoche/security/advisories/new), not in a public issue. Include the version or commit, the steps to reproduce and what an attacker gains.

You will get an answer within 7 days. Fixes for confirmed issues are released as soon as they are ready, with credit unless you prefer otherwise.

## Supported versions

Only the latest commit on `main` and the latest release receive fixes.
