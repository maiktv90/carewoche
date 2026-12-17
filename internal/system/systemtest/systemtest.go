package systemtest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

var ErrUnknownCommand = errors.New("command not scripted")

type Result struct {
	Out string
	Err error
}

type Runner map[string]Result

func (r Runner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	result, scripted := r[strings.Join(append([]string{name}, args...), " ")]
	if !scripted {
		return nil, ErrUnknownCommand
	}
	return []byte(result.Out), result.Err
}

var Now = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func Env(t *testing.T, runner Runner) system.Env {
	t.Helper()
	base := t.TempDir()
	home := filepath.Join(base, "home")
	root := filepath.Join(base, "root")
	for _, dir := range []string{home, root} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return system.Env{
		Home:      home,
		Root:      root,
		Workspace: filepath.Join(home, "workspace"),
		User:      "tester",
		Lang:      i18n.English,
		Now:       func() time.Time { return Now },
		Runner:    runner,
	}
}

func WriteFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, perm); err != nil {
		t.Fatal(err)
	}
}
