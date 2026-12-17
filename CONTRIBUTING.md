# Contributing

Thank you for helping. Bug reports, ideas for new checks and pull requests are welcome.

## Before you start

- For anything larger than a small fix, open an issue first so we can agree on the approach.
- Security problems go through private vulnerability reporting, never a public issue. See [SECURITY.md](SECURITY.md).
- Read the rules in [AGENTS.md](AGENTS.md). They apply to every change, especially: secret values never leave the engine, no network access, commands only through `system.Runner`, and every user-facing text in English and German.

## Pull requests

- `go test -race ./...` and `cd app && swift test` pass.
- New strings in the app are synced with `scripts/sync-strings.sh` and translated.
- New checks come with tests, including the canary test for anything that reads files.
- Commit messages explain why, in English.

## Contributor License Agreement

Carewoche is licensed under the GPL-3.0-or-later. To keep the option of offering it under additional licenses, contributions are accepted only under the [Contributor License Agreement](CLA.md). You keep the copyright in your contribution and it stays available under the GPL.

Agree by adding this line to the description of your first pull request:

> I have read the Carewoche CLA and agree to its terms for this and all my future contributions.
