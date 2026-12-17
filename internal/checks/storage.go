package checks

import (
	"context"
	"os"
	"sync"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

const (
	reportableBytes = 1_000_000_000
	largeBytes      = 5_000_000_000
)

type cache struct {
	key   string
	path  string
	label i18n.Text
	clean string
}

var (
	msgCacheSize    = i18n.Text{En: "%s uses %s", De: "%s belegt %s"}
	msgCacheRefills = i18n.Text{En: "Downloaded or rebuilt again when needed.", De: "Wird bei Bedarf neu geladen oder erzeugt."}
	msgClear        = i18n.Text{En: "Clear", De: "Leeren"}
)

var caches = []cache{
	{"gradle-caches", ".gradle/caches", i18n.Text{En: "Gradle cache", De: "Gradle-Cache"}, ""},
	{"gradle-wrapper", ".gradle/wrapper/dists", i18n.Text{En: "Gradle distributions", De: "Gradle-Distributionen"}, ""},
	{"npm-cache", ".npm/_cacache", i18n.Text{En: "npm cache", De: "npm-Cache"}, "npm cache clean --force"},
	{"npx-cache", ".npm/_npx", i18n.Text{En: "npx cache", De: "npx-Cache"}, ""},
	{"bun-cache", ".bun/install/cache", i18n.Text{En: "bun cache", De: "bun-Cache"}, "bun pm cache rm"},
	{"pnpm-store", "Library/pnpm/store", i18n.Text{En: "pnpm store", De: "pnpm-Store"}, "pnpm store prune"},
	{"yarn-cache", "Library/Caches/Yarn", i18n.Text{En: "Yarn cache", De: "Yarn-Cache"}, "yarn cache clean"},
	{"go-build", "Library/Caches/go-build", i18n.Text{En: "Go build cache", De: "Go-Build-Cache"}, "go clean -cache"},
	{"go-modules", "go/pkg/mod", i18n.Text{En: "Go module cache", De: "Go-Modul-Cache"}, "go clean -modcache"},
	{"uv-cache", ".cache/uv", i18n.Text{En: "uv cache", De: "uv-Cache"}, "uv cache clean"},
	{"pip-cache", "Library/Caches/pip", i18n.Text{En: "pip cache", De: "pip-Cache"}, ""},
	{"homebrew-cache", "Library/Caches/Homebrew", i18n.Text{En: "Homebrew cache", De: "Homebrew-Cache"}, "brew cleanup --prune=all"},
	{"maven-repository", ".m2/repository", i18n.Text{En: "Maven cache", De: "Maven-Cache"}, ""},
	{"pub-cache", ".pub-cache", i18n.Text{En: "Dart/Flutter package cache", De: "Dart/Flutter-Paket-Cache"}, ""},
	{"xcode-derived-data", "Library/Developer/Xcode/DerivedData", i18n.Text{En: "Xcode DerivedData", De: "Xcode DerivedData"}, ""},
	{"xcode-device-support", "Library/Developer/Xcode/iOS DeviceSupport", i18n.Text{En: "Xcode iOS DeviceSupport", De: "Xcode iOS DeviceSupport"}, ""},
	{"simulator-caches", "Library/Developer/CoreSimulator/Caches", i18n.Text{En: "Simulator caches", De: "Simulator-Caches"}, ""},
}

func Storage(_ context.Context, env system.Env) ([]finding.Finding, error) {
	sizes := make([]int64, len(caches))
	var wg sync.WaitGroup
	for i, c := range caches {
		wg.Go(func() {
			path := env.HomePath(c.path)
			if _, err := os.Stat(path); err == nil {
				sizes[i] = system.DirSize(path)
			}
		})
	}
	wg.Wait()

	var findings []finding.Finding
	for i, c := range caches {
		if sizes[i] < reportableBytes {
			continue
		}
		findings = append(findings, cacheFinding(c, sizes[i], env))
	}
	return findings, nil
}

func cacheFinding(c cache, size int64, env system.Env) finding.Finding {
	path := env.HomePath(c.path)
	severity := finding.Info
	if size >= largeBytes {
		severity = finding.Warning
	}
	clean := finding.TrashAction(path, env.Lang)
	if c.clean != "" {
		clean = finding.Action{Kind: finding.Run, Label: env.Lang.T(msgClear), Command: c.clean}
	}
	return finding.Finding{
		ID:        "storage/" + c.key,
		Area:      finding.Storage,
		Severity:  severity,
		Title:     env.Lang.T(msgCacheSize, env.Lang.T(c.label), human.Bytes(size, env.Lang)),
		Detail:    env.Lang.T(msgCacheRefills),
		Path:      env.Pretty(path),
		SizeBytes: size,
		Actions:   []finding.Action{clean, finding.RevealAction(path, env.Lang)},
	}
}
