package system

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/maiktv90/carewoche/internal/i18n"
)

type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type Exec struct{}

func (Exec) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

type Env struct {
	Home      string
	Root      string
	Workspace string
	User      string
	Lang      i18n.Lang
	Now       func() time.Time
	Runner    Runner
}

func Local() (Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Env{}, err
	}
	current, err := user.Current()
	if err != nil {
		return Env{}, err
	}
	workspace, err := resolveWorkspace(home)
	if err != nil {
		return Env{}, err
	}
	return Env{
		Home:      home,
		Root:      "/",
		Workspace: workspace,
		User:      current.Username,
		Lang:      detectLang(Exec{}),
		Now:       time.Now,
		Runner:    Exec{},
	}, nil
}

type Config struct {
	Workspace string `json:"workspace"`
}

func ConfigPath(home string) string {
	return filepath.Join(home, "Library/Application Support/Carewoche/config.json")
}

func resolveWorkspace(home string) (string, error) {
	workspace := os.Getenv("CAREWOCHE_WORKSPACE")
	if workspace == "" {
		config, err := readConfig(ConfigPath(home))
		if err != nil {
			return "", err
		}
		workspace = config.Workspace
	}
	if workspace == "" {
		return "", nil
	}
	if rest, found := strings.CutPrefix(workspace, "~/"); found {
		workspace = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(workspace) {
		return "", fmt.Errorf("workspace %q must be an absolute path or start with ~/", workspace)
	}
	return filepath.Clean(workspace), nil
}

func readConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	var config Config
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return config, nil
}

func detectLang(runner Runner) i18n.Lang {
	if tag := os.Getenv("CAREWOCHE_LANG"); tag != "" {
		return i18n.Parse(tag)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if out, err := runner.Run(ctx, "defaults", "read", "-g", "AppleLanguages"); err == nil {
		if lang, ok := i18n.FromAppleLanguages(string(out)); ok {
			return lang
		}
	}
	return i18n.Parse(os.Getenv("LANG"))
}

func (e Env) HomePath(rel string) string {
	return filepath.Join(e.Home, rel)
}

func (e Env) RootPath(rel string) string {
	return filepath.Join(e.Root, rel)
}

func (e Env) DataDir() string {
	return filepath.Dir(ConfigPath(e.Home))
}

func (e Env) Pretty(path string) string {
	rel, err := filepath.Rel(e.Home, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return path
	}
	if rel == "." {
		return "~"
	}
	return "~/" + rel
}

func Writable(dir string) bool {
	return syscall.Access(dir, 2) == nil
}

func WorldReadable(info fs.FileInfo) bool {
	return info.Mode().Perm()&0o004 != 0
}

func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func DirSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.Type().IsRegular() {
			if info, err := entry.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}
