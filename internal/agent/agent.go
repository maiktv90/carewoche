package agent

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/maiktv90/carewoche/internal/system"
)

const (
	Label           = "app.carewoche.sampler"
	intervalSeconds = 60
)

type Agent struct {
	Env    system.Env
	UID    int
	Engine string
}

func (a Agent) PlistPath() string {
	return a.Env.HomePath(filepath.Join("Library/LaunchAgents", Label+".plist"))
}

func (a Agent) domain() string {
	return "gui/" + strconv.Itoa(a.UID)
}

func (a Agent) Install(ctx context.Context) error {
	if !filepath.IsAbs(a.Engine) || strings.HasPrefix(a.Engine, os.TempDir()) || strings.Contains(a.Engine, "/go-build") {
		return fmt.Errorf("%s is not a stable location; install the binary first", a.Engine)
	}
	if err := os.MkdirAll(a.Env.DataDir(), 0o700); err != nil {
		return err
	}
	plist, err := a.plist()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.PlistPath()), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(a.PlistPath(), plist, 0o644); err != nil {
		return err
	}
	_, _ = a.Env.Runner.Run(ctx, "launchctl", "bootout", a.domain()+"/"+Label)
	if out, err := a.Env.Runner.Run(ctx, "launchctl", "bootstrap", a.domain(), a.PlistPath()); err != nil {
		return fmt.Errorf("launchctl bootstrap: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (a Agent) Uninstall(ctx context.Context) error {
	_, _ = a.Env.Runner.Run(ctx, "launchctl", "bootout", a.domain()+"/"+Label)
	if err := os.Remove(a.PlistPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (a Agent) Running(ctx context.Context) bool {
	_, err := a.Env.Runner.Run(ctx, "launchctl", "print", a.domain()+"/"+Label)
	return err == nil
}

func (a Agent) plist() ([]byte, error) {
	escape := func(s string) (string, error) {
		var buf bytes.Buffer
		err := xml.EscapeText(&buf, []byte(s))
		return buf.String(), err
	}
	engine, err := escape(a.Engine)
	if err != nil {
		return nil, err
	}
	logPath, err := escape(filepath.Join(a.Env.DataDir(), "sampler.log"))
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>sample</string>
	</array>
	<key>StartInterval</key>
	<integer>%d</integer>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Background</string>
	<key>Nice</key>
	<integer>10</integer>
	<key>LowPriorityIO</key>
	<true/>
	<key>StandardErrorPath</key>
	<string>%s</string>
</dict>
</plist>
`, Label, engine, intervalSeconds, logPath), nil
}
