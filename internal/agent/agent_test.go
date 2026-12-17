package agent

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestInstallWritesPlistAndBootstraps(t *testing.T) {
	runner := systemtest.Runner{
		"launchctl bootout gui/501/" + Label: {},
	}
	env := systemtest.Env(t, runner)
	a := Agent{Env: env, UID: 501, Engine: "/Applications/Carewoche & Co.app/Contents/Resources/carewoche"}
	runner["launchctl bootstrap gui/501 "+a.PlistPath()] = systemtest.Result{}

	if err := a.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	plist, err := os.ReadFile(a.PlistPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<string>" + Label + "</string>",
		"Carewoche &amp; Co.app",
		"<string>sample</string>",
		"<integer>60</integer>",
		"<string>Background</string>",
	} {
		if !strings.Contains(string(plist), want) {
			t.Errorf("plist lacks %q", want)
		}
	}
}

func TestInstallRefusesTemporaryBinaries(t *testing.T) {
	env := systemtest.Env(t, systemtest.Runner{})
	for _, engine := range []string{"carewoche", os.TempDir() + "/go-build123/exe/carewoche"} {
		if err := (Agent{Env: env, UID: 501, Engine: engine}).Install(context.Background()); err == nil {
			t.Errorf("installed agent for %s", engine)
		}
	}
}

func TestUninstallIsIdempotent(t *testing.T) {
	env := systemtest.Env(t, systemtest.Runner{})
	a := Agent{Env: env, UID: 501, Engine: "/usr/local/bin/carewoche"}
	if err := a.Uninstall(context.Background()); err != nil {
		t.Fatal(err)
	}
}
