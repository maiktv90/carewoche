package checks

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

type dockerUsage struct {
	key      string
	label    i18n.Text
	detail   i18n.Text
	command  string
	severity func(int64) finding.Severity
}

var dockerUsages = map[string]dockerUsage{
	"Local Volumes": {
		key:      "volumes",
		label:    i18n.Text{En: "Unused Docker volumes", De: "Unbenutzte Docker-Volumes"},
		detail:   i18n.Text{En: "No container uses them anymore. If they keep coming back, tests or Compose stacks leave their data behind.", De: "Gehören zu keinem Container mehr. Wachsen sie ständig nach, lassen Tests oder Compose-Stacks ihre Daten liegen."},
		command:  "docker volume prune -f",
		severity: bySize,
	},
	"Build Cache": {
		key:      "build-cache",
		label:    i18n.Text{En: "Docker build cache", De: "Docker-Build-Cache"},
		detail:   i18n.Text{En: "Rebuilt on the next build.", De: "Wird beim nächsten Build neu erzeugt."},
		command:  "docker builder prune -f",
		severity: bySize,
	},
	"Images": {
		key:      "images",
		label:    i18n.Text{En: "Unused Docker images", De: "Ungenutzte Docker-Images"},
		detail:   i18n.Text{En: "Images from a registry can be pulled again. Locally built images without a registry are lost.", De: "Images aus einer Registry lassen sich neu laden. Lokal gebaute Images ohne Registry gehen verloren."},
		command:  "docker image prune -a",
		severity: func(int64) finding.Severity { return finding.Info },
	},
	"Containers": {
		key:      "containers",
		label:    i18n.Text{En: "Stopped Docker containers", De: "Gestoppte Docker-Container"},
		detail:   i18n.Text{En: "Containers that no longer run. Their volumes are kept.", De: "Container, die nicht mehr laufen. Ihre Volumes bleiben erhalten."},
		command:  "docker container prune -f",
		severity: func(int64) finding.Severity { return finding.Info },
	},
}

var (
	msgReclaimable = i18n.Text{En: "%s: %s reclaimable", De: "%s: %s freigebbar"}
	msgFreeUp      = i18n.Text{En: "Free up", De: "Freigeben"}
)

func bySize(size int64) finding.Severity {
	if size >= largeBytes {
		return finding.Warning
	}
	return finding.Info
}

func Docker(ctx context.Context, env system.Env) ([]finding.Finding, error) {
	out, err := env.Runner.Run(ctx, "docker", "system", "df", "--format", "{{json .}}")
	if err != nil {
		return nil, nil
	}
	var findings []finding.Finding
	for line := range strings.Lines(string(out)) {
		var row struct {
			Type        string
			Reclaimable string
		}
		if json.Unmarshal([]byte(line), &row) != nil {
			continue
		}
		usage, known := dockerUsages[row.Type]
		if !known {
			continue
		}
		size, ok := parseDockerSize(row.Reclaimable)
		if !ok || size < reportableBytes {
			continue
		}
		findings = append(findings, finding.Finding{
			ID:        "storage/docker-" + usage.key,
			Area:      finding.Storage,
			Severity:  usage.severity(size),
			Title:     env.Lang.T(msgReclaimable, env.Lang.T(usage.label), human.Bytes(size, env.Lang)),
			Detail:    env.Lang.T(usage.detail),
			SizeBytes: size,
			Actions:   []finding.Action{{Kind: finding.Run, Label: env.Lang.T(msgFreeUp), Command: usage.command}},
		})
	}
	return findings, nil
}

func parseDockerSize(s string) (int64, bool) {
	value, _, _ := strings.Cut(strings.TrimSpace(s), " ")
	units := []struct {
		suffix string
		factor float64
	}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"KB", 1e3}, {"B", 1}}
	for _, unit := range units {
		if number, found := strings.CutSuffix(value, unit.suffix); found {
			n, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return 0, false
			}
			return int64(n * unit.factor), true
		}
	}
	return 0, false
}
