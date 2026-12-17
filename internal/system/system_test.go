package system

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceIsOptIn(t *testing.T) {
	t.Setenv("CAREWOCHE_WORKSPACE", "")
	home := t.TempDir()

	workspace, err := resolveWorkspace(home)
	if err != nil || workspace != "" {
		t.Fatalf("without config: %q, %v", workspace, err)
	}

	writeConfig(t, home, `{"workspace": "~/code"}`)
	workspace, err = resolveWorkspace(home)
	if err != nil || workspace != filepath.Join(home, "code") {
		t.Fatalf("from config: %q, %v", workspace, err)
	}

	t.Setenv("CAREWOCHE_WORKSPACE", "/srv/work/")
	if workspace, _ = resolveWorkspace(home); workspace != "/srv/work" {
		t.Fatalf("environment must win: %q", workspace)
	}
}

func TestConfigIsStrict(t *testing.T) {
	t.Setenv("CAREWOCHE_WORKSPACE", "")
	for name, content := range map[string]string{
		"unknown field": `{"workspce": "~/code"}`,
		"relative path": `{"workspace": "code"}`,
		"broken json":   `{"workspace": `,
	} {
		home := t.TempDir()
		writeConfig(t, home, content)
		if _, err := resolveWorkspace(home); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func writeConfig(t *testing.T, home, content string) {
	t.Helper()
	path := ConfigPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
