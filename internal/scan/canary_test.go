package scan_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/render"
	"github.com/maiktv90/carewoche/internal/scan"
	"github.com/maiktv90/carewoche/internal/system"
	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

const canary = "CANARY-7f3a9c21e5"

func secretHome(t *testing.T) system.Env {
	t.Helper()
	runner := systemtest.Runner{
		"ps -axo pid=,ppid=,user=,%cpu=,rss=,etime=,comm=":                      {Out: "  42 1 tester  95.0  3000000 02:00:00 /usr/bin/java\n"},
		"docker system df --format {{json .}}":                                  {Out: `{"Type":"Local Volumes","Reclaimable":"9GB (40%)"}` + "\n"},
		"fdesetup status":                                                       {Out: "FileVault is Off.\n"},
		"/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate":      {Out: "Firewall is disabled.\n"},
		"tmutil destinationinfo":                                                {Out: "tmutil: No destinations configured.\n", Err: errors.New("exit status 1")},
		"sysctl -n hw.memsize kern.memorystatus_vm_pressure_level vm.swapusage": {Out: "17179869184\n2\ntotal = 2048.00M  used = 1024.00M  free = 1024.00M  (encrypted)\n"},
		"vm_stat": {Out: "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages wired down: 100000.\nPages purgeable: 1000.\nAnonymous pages: 700000.\nPages occupied by compressor: 150000.\n"},
	}
	env := systemtest.Env(t, runner)
	runner["df -kP "+env.Root] = systemtest.Result{Out: "Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk3s5 500000000 400000000 40000000 92% /\n"}
	files := map[string]string{
		".zshrc":                          "export NPM_TOKEN=" + canary + "\nexport GITHUB_PAT=\"" + canary + "\"\n",
		".npmrc":                          "//registry.npmjs.org/:_authToken=" + canary + "\n",
		".netrc":                          "machine example.com login tester password " + canary + "\n",
		".docker/config.json":             `{"auths":{"registry.example":{"auth":"` + canary + `"}}}`,
		"Downloads/client_secret_1.json":  `{"client_secret":"` + canary + `"}`,
		"Downloads/server.key":            "-----BEGIN PRIVATE KEY-----\n" + canary + "\n",
		"Downloads/project/.env":          "DATABASE_URL=postgres://u:" + canary + "@db\n",
		"Desktop/recovery-codes.txt":      canary + "\n",
		"Documents/ELSTER/zertifikat.pfx": canary,
	}
	for rel, content := range files {
		systemtest.WriteFile(t, filepath.Join(env.Home, rel), content, 0o644)
	}
	return env
}

func TestSecretValuesNeverLeaveTheEngine(t *testing.T) {
	report := scan.Run(context.Background(), secretHome(t))

	asJSON, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var asText bytes.Buffer
	render.Report(&asText, report, i18n.German)

	for name, output := range map[string]string{"json": string(asJSON), "text": asText.String()} {
		if strings.Contains(output, canary) {
			t.Errorf("%s output contains a secret value", name)
		}
	}
}

func TestSecretHomeFindingsArePresent(t *testing.T) {
	report := scan.Run(context.Background(), secretHome(t))
	ids := map[string]bool{}
	for _, f := range report.Findings {
		ids[f.ID] = true
	}
	for _, want := range []string{
		"security/shell-secret/~/.zshrc/NPM_TOKEN",
		"security/shell-secret/~/.zshrc/GITHUB_PAT",
		"security/npmrc/1",
		"security/netrc",
		"security/docker-login/registry.example",
		"security/file/~/Downloads/client_secret_1.json",
		"security/file/~/Downloads/server.key",
		"security/file/~/Downloads/project/.env",
		"security/file/~/Desktop/recovery-codes.txt",
		"security/file/~/Documents/ELSTER/zertifikat.pfx",
		"security/filevault",
		"security/firewall",
		"backup/none",
		"processes/cpu/42",
		"processes/memory/42",
		"storage/docker-volumes",
	} {
		if !ids[want] {
			t.Errorf("missing finding %s", want)
		}
	}
	if len(report.Errors) != 0 {
		t.Errorf("unexpected check errors %v", report.Errors)
	}
}
