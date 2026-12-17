package checks

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestIsLTS(t *testing.T) {
	for _, lts := range []int{8, 11, 17, 21, 25, 29} {
		if !isLTS(lts) {
			t.Errorf("JDK %d is LTS", lts)
		}
	}
	for _, short := range []int{9, 10, 12, 19, 20, 22, 24, 26} {
		if isLTS(short) {
			t.Errorf("JDK %d is not LTS", short)
		}
	}
}

func TestNonLTSJDKsAreReported(t *testing.T) {
	env := systemtest.Env(t, nil)
	jdks := env.HomePath("Library/Java/JavaVirtualMachines")
	systemtest.WriteFile(t, filepath.Join(jdks, "corretto-25.0.1/Contents/Home/release"), `JAVA_VERSION="25.0.1"`+"\n", 0o644)
	systemtest.WriteFile(t, filepath.Join(jdks, "openjdk-24/Contents/Home/release"), "IMPLEMENTOR=x\nJAVA_VERSION=\"24\"\n", 0o644)
	systemtest.WriteFile(t, filepath.Join(jdks, "zulu-8/Contents/Home/release"), `JAVA_VERSION="1.8.0_392"`+"\n", 0o644)

	findings := nonLTSJDKs(env)
	if len(findings) != 1 || findings[0].ID != "cleanup/jdk/openjdk-24" {
		t.Fatalf("got %+v, want only openjdk-24", findings)
	}
	if findings[0].Actions[0].Kind != finding.Trash {
		t.Errorf("JDK in the home directory should go to the trash, got %+v", findings[0].Actions[0])
	}
}

func TestDeadLinksAreGroupedPerDirectory(t *testing.T) {
	env := systemtest.Env(t, nil)
	plugins := env.HomePath(".docker/cli-plugins")
	if err := os.MkdirAll(plugins, 0o755); err != nil {
		t.Fatal(err)
	}
	systemtest.WriteFile(t, filepath.Join(env.Home, "alive"), "", 0o755)
	for name, target := range map[string]string{
		"docker-scan":    filepath.Join(env.Home, "gone"),
		"docker-sbom":    filepath.Join(env.Home, "also-gone"),
		"docker-compose": filepath.Join(env.Home, "alive"),
	} {
		if err := os.Symlink(target, filepath.Join(plugins, name)); err != nil {
			t.Fatal(err)
		}
	}
	findings := deadLinks(env)
	if len(findings) != 1 || findings[0].Title != "2 dead links in ~/.docker/cli-plugins" {
		t.Fatalf("got %+v", findings)
	}
	if findings[0].Actions[0].NeedsAdmin {
		t.Error("a writable directory needs no admin rights")
	}
}

func TestReposOutsideWorkspace(t *testing.T) {
	env := systemtest.Env(t, nil)
	for _, dir := range []string{
		"stray-repo/.git",
		"workspace/area/tool/.git",
		"Library/Something/.git",
		".hidden/repo/.git",
		"a/b/nested/.git",
		"a/b/c/too-deep/.git",
	} {
		if err := os.MkdirAll(env.HomePath(dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	systemtest.WriteFile(t, env.HomePath("flutter/.git/config"), "[remote \"origin\"]\n\turl = https://github.com/flutter/flutter.git\n", 0o644)
	var paths []string
	for _, f := range reposOutsideWorkspace(env) {
		paths = append(paths, f.Path)
	}
	slices.Sort(paths)
	want := []string{"~/a/b/nested", "~/stray-repo"}
	if !slices.Equal(paths, want) {
		t.Errorf("got %v, want %v", paths, want)
	}
}

func TestStaleDownloadsNeedEnoughOldEntries(t *testing.T) {
	env := systemtest.Env(t, nil)
	old := systemtest.Now.Add(-120 * 24 * time.Hour)
	for i := range staleDownloadCount {
		path := env.HomePath(filepath.Join("Downloads", "old-"+string(rune('a'+i))))
		systemtest.WriteFile(t, path, "x", 0o644)
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
	}
	systemtest.WriteFile(t, env.HomePath("Downloads/fresh"), "x", 0o644)

	findings := staleDownloads(env)
	if len(findings) != 1 || findings[0].SizeBytes != int64(staleDownloadCount) {
		t.Fatalf("got %+v", findings)
	}
}

func TestReposOutsideWorkspaceNeedAConfiguredWorkspace(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Workspace = ""
	if err := os.MkdirAll(env.HomePath("stray-repo/.git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if findings := reposOutsideWorkspace(env); len(findings) != 0 {
		t.Errorf("without a workspace nothing counts as stray: %+v", findings)
	}
}
