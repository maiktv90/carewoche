package checks

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

const sensitiveSearchDepth = 4

var (
	sensitiveFileDirs = []string{"Downloads", "Desktop", "Documents"}
	shellFiles        = []string{".zshrc", ".zprofile", ".zshenv", ".bashrc", ".bash_profile", ".profile", ".config/fish/config.fish"}
	assignment        = regexp.MustCompile(`^\s*(?:export\s+|set\s+-gx\s+)?([A-Za-z_][A-Za-z0-9_]*)(?:\s*=\s*|\s+)(.*)$`)
	secretName        = regexp.MustCompile(`(?i)(TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY|ACCESS_?KEY|PRIVATE_?KEY|CREDENTIAL|(^|_)PAT$)`)
)

type sensitiveKind struct {
	label    i18n.Text
	severity finding.Severity
}

var (
	kindCertificateWithKey = i18n.Text{En: "Certificate with private key", De: "Zertifikat mit privatem Schlüssel"}
	kindPrivateKey         = i18n.Text{En: "Private key", De: "Privater Schlüssel"}
	kindKeyOrCertificate   = i18n.Text{En: "Key or certificate file", De: "Schlüssel- oder Zertifikatsdatei"}
	kindSSHKey             = i18n.Text{En: "Private SSH key", De: "Privater SSH-Schlüssel"}
	kindOAuthSecret        = i18n.Text{En: "OAuth client secret", De: "OAuth-Client-Secret"}
	kindCredentials        = i18n.Text{En: "Credentials", De: "Zugangsdaten"}
	kindServiceAccount     = i18n.Text{En: "Service account key", De: "Service-Account-Schlüssel"}
	kindRecoveryCodes      = i18n.Text{En: "Recovery codes", De: "Wiederherstellungscodes"}
	kindEnvFile            = i18n.Text{En: ".env file", De: ".env-Datei"}

	msgSensitiveFile     = i18n.Text{En: "%s: %s", De: "%s: %s"}
	msgSensitiveDetail   = i18n.Text{En: "Lies openly in %s. Move it into your password manager, then delete it.", De: "Liegt offen in %s. In den Passwortmanager übernehmen, dann löschen."}
	msgWorldReadable     = i18n.Text{En: " The file is readable by every user.", De: " Die Datei ist für alle Benutzer lesbar."}
	msgShellSecret       = i18n.Text{En: "%s in plaintext in %s", De: "%s im Klartext in %s"}
	msgShellSecretDetail = i18n.Text{En: "Line %d. Plaintext in shell files ends up in backups, dotfile repositories and every program that reads the file. Load it instead with: export %s=\"$(security find-generic-password -a \"$USER\" -s %s -w)\"", De: "Zeile %d. Klartext in Shell-Dateien landet in Backups, Dotfile-Repos und bei jedem Programm, das die Datei liest. Stattdessen laden mit: export %s=\"$(security find-generic-password -a \"$USER\" -s %s -w)\""}
	msgStoreInKeychain   = i18n.Text{En: "Store a new token in the keychain", De: "Neuen Token in den Schlüsselbund legen"}
	msgNpmrc             = i18n.Text{En: "npm credentials in plaintext in ~/.npmrc", De: "npm-Zugangsdaten im Klartext in ~/.npmrc"}
	msgNpmrcDetail       = i18n.Text{En: "Line %d. Rotate the token and use ${NPM_TOKEN} from the keychain.", De: "Zeile %d. Token erneuern und als ${NPM_TOKEN} aus dem Schlüsselbund einsetzen."}
	msgNetrc             = i18n.Text{En: "~/.netrc exists", De: "~/.netrc vorhanden"}
	msgNetrcDetail       = i18n.Text{En: "Usually holds passwords in plaintext. Move the logins to the keychain and delete the file.", De: "Enthält in der Regel Passwörter im Klartext. Zugänge in den Schlüsselbund verschieben und die Datei löschen."}
	msgDockerLogin       = i18n.Text{En: "Docker login for %s stored in plaintext", De: "Docker-Login für %s im Klartext"}
	msgDockerLoginDetail = i18n.Text{En: "Stored base64-encoded in ~/.docker/config.json. Log in again with \"credsStore\": \"osxkeychain\".", De: "Steht Base64-kodiert in ~/.docker/config.json. Mit \"credsStore\": \"osxkeychain\" neu anmelden."}
	msgLogInAgain        = i18n.Text{En: "Log in again", De: "Neu anmelden"}
	msgFileVaultOff      = i18n.Text{En: "FileVault is off", De: "FileVault ist aus"}
	msgFileVaultDetail   = i18n.Text{En: "If the Mac is lost or stolen, the whole disk is readable. Turn it on in System Settings > Privacy & Security.", De: "Bei Verlust oder Diebstahl ist die gesamte Platte lesbar. Einschalten unter Systemeinstellungen > Datenschutz & Sicherheit."}
	msgFirewallOff       = i18n.Text{En: "Firewall is off", De: "Firewall ist aus"}
	msgFirewallOffDetail = i18n.Text{En: "Services such as development servers are reachable from the whole network. Turn it on in System Settings > Network > Firewall.", De: "Dienste wie Entwicklungsserver sind im ganzen Netzwerk erreichbar. Einschalten unter Systemeinstellungen > Netzwerk > Firewall."}
)

func Security(ctx context.Context, env system.Env) ([]finding.Finding, error) {
	var findings []finding.Finding
	findings = append(findings, sensitiveFiles(env)...)
	findings = append(findings, shellSecrets(env)...)
	findings = append(findings, npmrcSecrets(env)...)
	findings = append(findings, netrc(env)...)
	findings = append(findings, dockerPlaintextLogins(env)...)
	findings = append(findings, fileVault(ctx, env)...)
	findings = append(findings, firewall(ctx, env)...)
	return findings, nil
}

func classifySensitive(name string) (sensitiveKind, bool) {
	lower := strings.ToLower(name)
	ext := filepath.Ext(lower)
	switch {
	case ext == ".p12" || ext == ".pfx":
		return sensitiveKind{kindCertificateWithKey, finding.Critical}, true
	case ext == ".p8" || ext == ".key":
		return sensitiveKind{kindPrivateKey, finding.Critical}, true
	case ext == ".pem":
		return sensitiveKind{kindKeyOrCertificate, finding.Warning}, true
	case lower == "id_rsa" || lower == "id_ed25519" || lower == "id_ecdsa" || lower == "id_dsa":
		return sensitiveKind{kindSSHKey, finding.Critical}, true
	case strings.HasPrefix(lower, "client_secret") && ext == ".json":
		return sensitiveKind{kindOAuthSecret, finding.Critical}, true
	case strings.Contains(lower, "credentials") && (ext == ".csv" || ext == ".json" || ext == ".txt"):
		return sensitiveKind{kindCredentials, finding.Critical}, true
	case (strings.Contains(lower, "serviceaccount") || strings.Contains(lower, "service-account") || strings.Contains(lower, "service_account")) && ext == ".json":
		return sensitiveKind{kindServiceAccount, finding.Critical}, true
	case strings.Contains(lower, "recovery") && (strings.Contains(lower, "code") || strings.Contains(lower, "key")),
		strings.Contains(lower, "backup-codes"), strings.Contains(lower, "backup_codes"):
		return sensitiveKind{kindRecoveryCodes, finding.Critical}, true
	case lower == ".env" || (strings.HasPrefix(lower, ".env.") && !isEnvTemplate(lower)):
		return sensitiveKind{kindEnvFile, finding.Warning}, true
	}
	return sensitiveKind{}, false
}

func isEnvTemplate(name string) bool {
	for _, suffix := range []string{".example", ".sample", ".template", ".dist"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func sensitiveFiles(env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, dir := range sensitiveFileDirs {
		root := env.HomePath(dir)
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				name := entry.Name()
				if path != root && (strings.HasPrefix(name, ".") || name == "node_modules" || depth(root, path) >= sensitiveSearchDepth) {
					return fs.SkipDir
				}
				return nil
			}
			kind, sensitive := classifySensitive(entry.Name())
			if !sensitive {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return nil
			}
			findings = append(findings, sensitiveFileFinding(env, path, kind, info))
			return nil
		})
	}
	return findings
}

func sensitiveFileFinding(env system.Env, path string, kind sensitiveKind, info fs.FileInfo) finding.Finding {
	severity := kind.severity
	detail := env.Lang.T(msgSensitiveDetail, env.Pretty(filepath.Dir(path)))
	if system.WorldReadable(info) {
		severity = finding.Critical
		detail += env.Lang.T(msgWorldReadable)
	}
	return finding.Finding{
		ID:       "security/file/" + env.Pretty(path),
		Area:     finding.Security,
		Severity: severity,
		Title:    env.Lang.T(msgSensitiveFile, env.Lang.T(kind.label), filepath.Base(path)),
		Detail:   detail,
		Path:     env.Pretty(path),
		Actions:  []finding.Action{finding.RevealAction(path, env.Lang), finding.TrashAction(path, env.Lang)},
	}
}

func shellSecrets(env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, rel := range shellFiles {
		path := env.HomePath(rel)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		for _, hit := range secretAssignments(path) {
			findings = append(findings, shellSecretFinding(env, path, info, hit))
		}
	}
	return findings
}

type secretAssignment struct {
	name string
	line int
}

func secretAssignments(path string) []secretAssignment {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var hits []secretAssignment
	for line := 1; scanner.Scan(); line++ {
		match := assignment.FindStringSubmatch(scanner.Text())
		if match == nil || !secretName.MatchString(match[1]) || !isLiteral(match[2]) {
			continue
		}
		hits = append(hits, secretAssignment{name: match[1], line: line})
	}
	return hits
}

func isLiteral(value string) bool {
	value = strings.Trim(strings.TrimSpace(value), `"'`)
	if value == "" {
		return false
	}
	for _, dynamic := range []string{"$(", "${", "`", "(", "$"} {
		if strings.HasPrefix(value, dynamic) {
			return false
		}
	}
	return true
}

func shellSecretFinding(env system.Env, path string, info fs.FileInfo, hit secretAssignment) finding.Finding {
	severity := finding.Warning
	detail := env.Lang.T(msgShellSecretDetail, hit.line, hit.name, hit.name)
	if system.WorldReadable(info) {
		severity = finding.Critical
		detail += env.Lang.T(msgWorldReadable)
	}
	return finding.Finding{
		ID:       fmt.Sprintf("security/shell-secret/%s/%s", env.Pretty(path), hit.name),
		Area:     finding.Security,
		Severity: severity,
		Title:    env.Lang.T(msgShellSecret, hit.name, env.Pretty(path)),
		Detail:   detail,
		Path:     env.Pretty(path),
		Actions: []finding.Action{{
			Kind:    finding.Copy,
			Label:   env.Lang.T(msgStoreInKeychain),
			Command: fmt.Sprintf(`security add-generic-password -a "$USER" -s %s -w`, hit.name),
		}},
	}
}

func npmrcSecrets(env system.Env) []finding.Finding {
	path := env.HomePath(".npmrc")
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var findings []finding.Finding
	for line := 1; scanner.Scan(); line++ {
		key, value, found := strings.Cut(scanner.Text(), "=")
		if !found || !isNpmCredentialKey(key) || !isLiteral(value) {
			continue
		}
		severity := finding.Warning
		if system.WorldReadable(info) {
			severity = finding.Critical
		}
		findings = append(findings, finding.Finding{
			ID:       fmt.Sprintf("security/npmrc/%d", line),
			Area:     finding.Security,
			Severity: severity,
			Title:    env.Lang.T(msgNpmrc),
			Detail:   env.Lang.T(msgNpmrcDetail, line),
			Path:     env.Pretty(path),
			Actions:  []finding.Action{finding.RevealAction(path, env.Lang)},
		})
	}
	return findings
}

func isNpmCredentialKey(key string) bool {
	key = strings.TrimSpace(key)
	return strings.HasSuffix(key, "_authToken") || strings.HasSuffix(key, "_password") || strings.HasSuffix(key, "_auth")
}

func netrc(env system.Env) []finding.Finding {
	path := env.HomePath(".netrc")
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	severity := finding.Warning
	if system.WorldReadable(info) {
		severity = finding.Critical
	}
	return []finding.Finding{{
		ID:       "security/netrc",
		Area:     finding.Security,
		Severity: severity,
		Title:    env.Lang.T(msgNetrc),
		Detail:   env.Lang.T(msgNetrcDetail),
		Path:     env.Pretty(path),
		Actions:  []finding.Action{finding.RevealAction(path, env.Lang)},
	}}
}

func dockerPlaintextLogins(env system.Env) []finding.Finding {
	data, err := os.ReadFile(env.HomePath(".docker/config.json"))
	if err != nil {
		return nil
	}
	var config struct {
		Auths map[string]struct {
			Auth string `json:"auth"`
		} `json:"auths"`
	}
	if json.Unmarshal(data, &config) != nil {
		return nil
	}
	var findings []finding.Finding
	for registry, entry := range config.Auths {
		if entry.Auth == "" {
			continue
		}
		findings = append(findings, finding.Finding{
			ID:       "security/docker-login/" + registry,
			Area:     finding.Security,
			Severity: finding.Warning,
			Title:    env.Lang.T(msgDockerLogin, registry),
			Detail:   env.Lang.T(msgDockerLoginDetail),
			Path:     "~/.docker/config.json",
			Actions: []finding.Action{{
				Kind:    finding.Copy,
				Label:   env.Lang.T(msgLogInAgain),
				Command: fmt.Sprintf("docker logout %s && docker login %s", system.ShellQuote(registry), system.ShellQuote(registry)),
			}},
		})
	}
	return findings
}

func fileVault(ctx context.Context, env system.Env) []finding.Finding {
	out, err := env.Runner.Run(ctx, "fdesetup", "status")
	if err != nil || strings.Contains(string(out), "FileVault is On") {
		return nil
	}
	return []finding.Finding{{
		ID:       "security/filevault",
		Area:     finding.Security,
		Severity: finding.Critical,
		Title:    env.Lang.T(msgFileVaultOff),
		Detail:   env.Lang.T(msgFileVaultDetail),
	}}
}

func firewall(ctx context.Context, env system.Env) []finding.Finding {
	out, err := env.Runner.Run(ctx, "/usr/libexec/ApplicationFirewall/socketfilterfw", "--getglobalstate")
	if err != nil || strings.Contains(strings.ToLower(string(out)), "enabled") {
		return nil
	}
	return []finding.Finding{{
		ID:       "security/firewall",
		Area:     finding.Security,
		Severity: finding.Warning,
		Title:    env.Lang.T(msgFirewallOff),
		Detail:   env.Lang.T(msgFirewallOffDetail),
	}}
}
