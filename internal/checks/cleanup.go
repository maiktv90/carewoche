package checks

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

var toolUpstreams = []string{
	"github.com/flutter/flutter",
	"github.com/nvm-sh/nvm",
	"github.com/ohmyzsh/ohmyzsh",
	"github.com/pyenv/pyenv",
	"github.com/rbenv/rbenv",
	"github.com/asdf-vm/asdf",
	"github.com/Homebrew/",
	"github.com/emscripten-core/emsdk",
	"chromium.googlesource.com/chromium/tools/depot_tools",
}

var (
	msgDeadLinks       = i18n.Text{En: "%d dead links in %s", De: "%d tote Verknüpfungen in %s"}
	msgDeadLinksDetail = i18n.Text{En: "Point to removed programs: %s.", De: "Zeigen auf gelöschte Programme: %s."}
	msgRemove          = i18n.Text{En: "Remove", De: "Entfernen"}
	msgNonLTS          = i18n.Text{En: "JDK %d is not an LTS release", De: "JDK %d ist keine LTS-Version"}
	msgNonLTSDetail    = i18n.Text{En: "Stops receiving security updates once its successor ships. Projects build with an LTS JDK or fetch theirs through the Gradle toolchain.", De: "Bekommt keine Sicherheitsupdates mehr, sobald der Nachfolger erscheint. Projekte bauen mit einem LTS-JDK oder laden ihr JDK über die Gradle-Toolchain."}
	msgPythonOrg       = i18n.Text{En: "Python from python.org installed (%s)", De: "Python von python.org installiert (%s)"}
	msgPythonOrgDetail = i18n.Text{En: "Usually redundant next to Homebrew Python and uv. Check first whether globally installed packages are needed.", De: "Neben Homebrew-Python und uv meist überflüssig. Vorher prüfen, ob global installierte Pakete gebraucht werden."}
	msgStaleDownloads  = i18n.Text{En: "%d items in Downloads are older than 90 days", De: "%d Einträge in Downloads sind älter als 90 Tage"}
	msgStaleDetail     = i18n.Text{En: "%s in total. Move contracts and invoices to Documents, delete the rest.", De: "Zusammen %s. Verträge und Rechnungen nach Dokumente, den Rest löschen."}
	msgStrayRepo       = i18n.Text{En: "Git repository outside the workspace: %s", De: "Git-Repo außerhalb des Workspace: %s"}
	msgStrayRepoDetail = i18n.Text{En: "Belongs in an area under %s so identity, remote and backup are checked.", De: "Gehört in einen Bereich unter %s, damit Identität, Remote und Backup geprüft werden."}
)

const (
	staleDownloadAge   = 90 * 24 * time.Hour
	staleDownloadCount = 20
	repoSearchDepth    = 3
)

func Cleanup(_ context.Context, env system.Env) ([]finding.Finding, error) {
	var findings []finding.Finding
	findings = append(findings, deadLinks(env)...)
	findings = append(findings, nonLTSJDKs(env)...)
	findings = append(findings, pythonOrgFramework(env)...)
	findings = append(findings, staleDownloads(env)...)
	findings = append(findings, reposOutsideWorkspace(env)...)
	return findings, nil
}

func deadLinks(env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, dir := range []string{env.RootPath("usr/local/bin"), env.HomePath(".docker/cli-plugins")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var dead []string
		for _, entry := range entries {
			path := filepath.Join(dir, entry.Name())
			if entry.Type()&fs.ModeSymlink == 0 {
				continue
			}
			if _, err := os.Stat(path); err != nil {
				dead = append(dead, path)
			}
		}
		if len(dead) == 0 {
			continue
		}
		findings = append(findings, deadLinkFinding(env, dir, dead))
	}
	return findings
}

func deadLinkFinding(env system.Env, dir string, dead []string) finding.Finding {
	names := make([]string, len(dead))
	quoted := make([]string, len(dead))
	for i, path := range dead {
		names[i] = filepath.Base(path)
		quoted[i] = system.ShellQuote(path)
	}
	command := "rm " + strings.Join(quoted, " ")
	needsAdmin := !system.Writable(dir)
	if needsAdmin {
		command = "sudo " + command
	}
	return finding.Finding{
		ID:       "cleanup/dead-links/" + env.Pretty(dir),
		Area:     finding.Cleanup,
		Severity: finding.Info,
		Title:    env.Lang.T(msgDeadLinks, len(dead), env.Pretty(dir)),
		Detail:   env.Lang.T(msgDeadLinksDetail, strings.Join(names, ", ")),
		Path:     env.Pretty(dir),
		Actions: []finding.Action{{
			Kind:       actionKindFor(needsAdmin),
			Label:      env.Lang.T(msgRemove),
			Command:    command,
			NeedsAdmin: needsAdmin,
		}},
	}
}

func actionKindFor(needsAdmin bool) finding.ActionKind {
	if needsAdmin {
		return finding.Copy
	}
	return finding.Run
}

func nonLTSJDKs(env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, dir := range []string{env.HomePath("Library/Java/JavaVirtualMachines"), env.RootPath("Library/Java/JavaVirtualMachines")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			jdk := filepath.Join(dir, entry.Name())
			feature, ok := jdkFeatureVersion(filepath.Join(jdk, "Contents/Home/release"))
			if !ok || isLTS(feature) {
				continue
			}
			findings = append(findings, jdkFinding(env, dir, jdk, feature))
		}
	}
	return findings
}

func jdkFinding(env system.Env, dir, jdk string, feature int) finding.Finding {
	action := finding.TrashAction(jdk, env.Lang)
	if !system.Writable(dir) {
		action = finding.Action{
			Kind:       finding.Copy,
			Label:      env.Lang.T(msgRemove),
			Command:    "sudo rm -rf " + system.ShellQuote(jdk),
			NeedsAdmin: true,
		}
	}
	size := system.DirSize(jdk)
	return finding.Finding{
		ID:        "cleanup/jdk/" + filepath.Base(jdk),
		Area:      finding.Cleanup,
		Severity:  finding.Warning,
		Title:     env.Lang.T(msgNonLTS, feature),
		Detail:    env.Lang.T(msgNonLTSDetail),
		Path:      env.Pretty(jdk),
		SizeBytes: size,
		Actions:   []finding.Action{action, finding.RevealAction(jdk, env.Lang)},
	}
}

func jdkFeatureVersion(releaseFile string) (int, bool) {
	file, err := os.Open(releaseFile)
	if err != nil {
		return 0, false
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, found := strings.CutPrefix(scanner.Text(), "JAVA_VERSION=")
		if !found {
			continue
		}
		version := strings.TrimPrefix(strings.Trim(value, `"`), "1.")
		major, _, _ := strings.Cut(version, ".")
		major, _, _ = strings.Cut(major, "_")
		n, err := strconv.Atoi(major)
		return n, err == nil
	}
	return 0, false
}

func isLTS(feature int) bool {
	return feature == 8 || feature == 11 || (feature >= 17 && (feature-17)%4 == 0)
}

func pythonOrgFramework(env system.Env) []finding.Finding {
	framework := env.RootPath("Library/Frameworks/Python.framework")
	versions, err := os.ReadDir(filepath.Join(framework, "Versions"))
	if err != nil {
		return nil
	}
	var installed []string
	for _, v := range versions {
		if v.Name() != "Current" {
			installed = append(installed, v.Name())
		}
	}
	if len(installed) == 0 {
		return nil
	}
	return []finding.Finding{{
		ID:        "cleanup/python-org",
		Area:      finding.Cleanup,
		Severity:  finding.Info,
		Title:     env.Lang.T(msgPythonOrg, strings.Join(installed, ", ")),
		Detail:    env.Lang.T(msgPythonOrgDetail),
		Path:      framework,
		SizeBytes: system.DirSize(framework),
		Actions: []finding.Action{{
			Kind:       finding.Copy,
			Label:      env.Lang.T(msgRemove),
			Command:    "sudo rm -rf " + system.ShellQuote(framework),
			NeedsAdmin: true,
		}},
	}}
}

func staleDownloads(env system.Env) []finding.Finding {
	dir := env.HomePath("Downloads")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	cutoff := env.Now().Add(-staleDownloadAge)
	count := 0
	var size int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || strings.HasPrefix(entry.Name(), ".") || info.ModTime().After(cutoff) {
			continue
		}
		count++
		if entry.IsDir() {
			size += system.DirSize(filepath.Join(dir, entry.Name()))
		} else {
			size += info.Size()
		}
	}
	if count < staleDownloadCount {
		return nil
	}
	return []finding.Finding{{
		ID:        "cleanup/stale-downloads",
		Area:      finding.Cleanup,
		Severity:  finding.Info,
		Title:     env.Lang.T(msgStaleDownloads, count),
		Detail:    env.Lang.T(msgStaleDetail, human.Bytes(size, env.Lang)),
		Path:      env.Pretty(dir),
		SizeBytes: size,
		Actions:   []finding.Action{finding.RevealAction(dir, env.Lang)},
	}}
}

func reposOutsideWorkspace(env system.Env) []finding.Finding {
	if env.Workspace == "" {
		return nil
	}
	skipped := map[string]bool{
		env.HomePath("Library"):      true,
		env.HomePath("Applications"): true,
		env.HomePath(".Trash"):       true,
		env.Workspace:                true,
	}
	var findings []finding.Finding
	_ = filepath.WalkDir(env.Home, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return nil
		}
		if path == env.Home {
			return nil
		}
		name := entry.Name()
		if skipped[path] || strings.HasPrefix(name, ".") || name == "node_modules" {
			return fs.SkipDir
		}
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			if isToolCheckout(path) {
				return fs.SkipDir
			}
			findings = append(findings, finding.Finding{
				ID:       "cleanup/repo-outside-workspace/" + env.Pretty(path),
				Area:     finding.Cleanup,
				Severity: finding.Warning,
				Title:    env.Lang.T(msgStrayRepo, env.Pretty(path)),
				Detail:   env.Lang.T(msgStrayRepoDetail, env.Pretty(env.Workspace)),
				Path:     env.Pretty(path),
				Actions:  []finding.Action{finding.RevealAction(path, env.Lang)},
			})
			return fs.SkipDir
		}
		if depth(env.Home, path) >= repoSearchDepth {
			return fs.SkipDir
		}
		return nil
	})
	return findings
}

func isToolCheckout(repo string) bool {
	config, err := os.ReadFile(filepath.Join(repo, ".git", "config"))
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(config)) {
		url, found := strings.CutPrefix(strings.TrimSpace(line), "url = ")
		if !found {
			continue
		}
		for _, upstream := range toolUpstreams {
			if strings.Contains(url, upstream) {
				return true
			}
		}
	}
	return false
}

func depth(root, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0
	}
	return strings.Count(rel, string(filepath.Separator)) + 1
}
