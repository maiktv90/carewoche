package checks

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestClassifySensitive(t *testing.T) {
	cases := map[string]finding.Severity{
		"Certificates.p12":            finding.Critical,
		"elster.pfx":                  finding.Critical,
		"AuthKey_ABC.p8":              finding.Critical,
		"server.key":                  finding.Critical,
		"id_ed25519":                  finding.Critical,
		"client_secret_123.json":      finding.Critical,
		"aws_credentials.csv":         finding.Critical,
		"my-service-account.json":     finding.Critical,
		"github-recovery-codes.txt":   finding.Critical,
		"cert.pem":                    finding.Warning,
		".env":                        finding.Warning,
		".env.production":             finding.Warning,
		"Leistungserfassung_Mai.xlsx": -1,
		"id_ed25519.pub":              -1,
		".env.example":                -1,
		"credentials.md":              -1,
	}
	for name, want := range cases {
		kind, sensitive := classifySensitive(name)
		switch {
		case want == -1 && sensitive:
			t.Errorf("%s flagged as %q", name, kind.label)
		case want != -1 && (!sensitive || kind.severity != want):
			t.Errorf("%s: got %v %v, want %v", name, sensitive, kind.severity, want)
		}
	}
}

func TestShellSecretsReportNameAndLineOnly(t *testing.T) {
	env := systemtest.Env(t, nil)
	systemtest.WriteFile(t, env.HomePath(".zshrc"), `export PATH="$HOME/bin:$PATH"
export NPM_TOKEN=npm_literal
export GITHUB_PAT="ghp_literal"
export TRELLO_TOKEN="$(security find-generic-password -s TRELLO_TOKEN -w)"
export API_KEY=${API_KEY_FROM_ENV}
export TOKEN_PATTERN=
# export OLD_SECRET=commented
`, 0o644)

	findings := shellSecrets(env)
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Title != "NPM_TOKEN in plaintext in ~/.zshrc" || findings[0].Severity != finding.Critical {
		t.Errorf("unexpected first finding %+v", findings[0])
	}
	if findings[1].Title != "GITHUB_PAT in plaintext in ~/.zshrc" {
		t.Errorf("unexpected second finding %+v", findings[1])
	}
}

func TestPrivateShellFileIsOnlyAWarning(t *testing.T) {
	env := systemtest.Env(t, nil)
	systemtest.WriteFile(t, env.HomePath(".zprofile"), "export STRIPE_SECRET_KEY=sk_test_literal\n", 0o600)
	findings := shellSecrets(env)
	if len(findings) != 1 || findings[0].Severity != finding.Warning {
		t.Fatalf("got %+v", findings)
	}
}

func TestNpmrcAndDockerLogins(t *testing.T) {
	env := systemtest.Env(t, nil)
	systemtest.WriteFile(t, env.HomePath(".npmrc"), "registry=https://registry.npmjs.org/\n//registry.npmjs.org/:_authToken=npm_literal\n//npm.pkg.github.com/:_authToken=${NPM_TOKEN}\n", 0o600)
	systemtest.WriteFile(t, env.HomePath(".docker/config.json"), `{"auths":{"ghcr.io":{"auth":"bGl0ZXJhbA=="},"docker.io":{}},"credsStore":"osxkeychain"}`, 0o600)

	npm := npmrcSecrets(env)
	if len(npm) != 1 || npm[0].ID != "security/npmrc/2" {
		t.Errorf("npm findings %+v", npm)
	}
	docker := dockerPlaintextLogins(env)
	if len(docker) != 1 || docker[0].ID != "security/docker-login/ghcr.io" {
		t.Errorf("docker findings %+v", docker)
	}
}

func TestFileVaultAndFirewall(t *testing.T) {
	off := systemtest.Runner{
		"fdesetup status": {Out: "FileVault is Off.\n"},
		"/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate": {Out: "Firewall is disabled. (State = 0)\n"},
	}
	env := systemtest.Env(t, off)
	if got := fileVault(context.Background(), env); len(got) != 1 || got[0].Severity != finding.Critical {
		t.Errorf("FileVault off: %+v", got)
	}
	if got := firewall(context.Background(), env); len(got) != 1 {
		t.Errorf("firewall off: %+v", got)
	}

	on := systemtest.Runner{
		"fdesetup status": {Out: "FileVault is On.\n"},
		"/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate": {Out: "Firewall is enabled. (State = 1)\n"},
	}
	env = systemtest.Env(t, on)
	if got := append(fileVault(context.Background(), env), firewall(context.Background(), env)...); len(got) != 0 {
		t.Errorf("all on: %+v", got)
	}
}

func TestFindingsFollowTheSystemLanguage(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Lang = i18n.German
	systemtest.WriteFile(t, filepath.Join(env.Home, ".zshrc"), "export NPM_TOKEN=\"npm_literal\"\n", 0o600)

	findings := shellSecrets(env)
	if len(findings) != 1 || findings[0].Title != "NPM_TOKEN im Klartext in ~/.zshrc" {
		t.Fatalf("got %+v", findings)
	}
	if !strings.HasPrefix(findings[0].Detail, "Zeile 1.") {
		t.Errorf("detail %q", findings[0].Detail)
	}
}
