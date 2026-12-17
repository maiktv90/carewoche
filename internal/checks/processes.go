package checks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

var (
	msgHighCPU     = i18n.Text{En: "%s is using %.0f%% CPU", De: "%s nutzt %.0f %% CPU"}
	msgHighMemory  = i18n.Text{En: "%s is using %s of RAM", De: "%s belegt %s RAM"}
	msgProcessInfo = i18n.Text{En: "Running for %s, user %s, PID %d.", De: "Läuft seit %s, Benutzer %s, PID %d."}
	msgQuit        = i18n.Text{En: "Quit", De: "Beenden"}
)

const (
	highCPUPercent  = 50.0
	highCPUMinAge   = 10 * time.Minute
	highMemoryBytes = 2 << 30
)

type Process struct {
	PID      int       `json:"pid"`
	User     string    `json:"user"`
	Command  string    `json:"command"`
	App      string    `json:"app,omitempty"`
	CPU      float64   `json:"cpuPercent"`
	RSSBytes int64     `json:"rssBytes"`
	Started  time.Time `json:"started"`
}

func (p Process) Label() string {
	if p.App != "" && p.App != p.Command {
		return fmt.Sprintf("%s (%s)", p.App, p.Command)
	}
	return p.Command
}

func (p Process) Owner() string {
	if p.App != "" {
		return p.App
	}
	return p.Command
}

func ListProcesses(ctx context.Context, env system.Env) ([]Process, error) {
	out, err := env.Runner.Run(ctx, "ps", "-axo", "pid=,user=,%cpu=,rss=,etime=,comm=")
	if err != nil {
		return nil, fmt.Errorf("ps: %w", err)
	}
	return parsePS(out, env.Now()), nil
}

func parsePS(out []byte, now time.Time) []Process {
	var procs []Process
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		cpu, err := strconv.ParseFloat(strings.Replace(fields[2], ",", ".", 1), 64)
		if err != nil {
			continue
		}
		rssKB, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			continue
		}
		elapsed, err := parseElapsed(fields[4])
		if err != nil {
			continue
		}
		path := strings.Join(fields[5:], " ")
		procs = append(procs, Process{
			PID:      pid,
			User:     fields[1],
			Command:  filepath.Base(path),
			App:      appName(path),
			CPU:      cpu,
			RSSBytes: rssKB * 1024,
			Started:  now.Add(-elapsed),
		})
	}
	return procs
}

func appName(path string) string {
	bundle, _, found := strings.Cut(path, ".app/")
	if !found {
		return ""
	}
	return filepath.Base(bundle)
}

var errMalformedElapsed = errors.New("malformed elapsed time")

func parseElapsed(s string) (time.Duration, error) {
	var days int
	if d, rest, found := strings.Cut(s, "-"); found {
		n, err := strconv.Atoi(d)
		if err != nil {
			return 0, errMalformedElapsed
		}
		days, s = n, rest
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, errMalformedElapsed
	}
	seconds := 0
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, errMalformedElapsed
		}
		seconds = seconds*60 + n
	}
	return time.Duration(days)*24*time.Hour + time.Duration(seconds)*time.Second, nil
}

func ProcessFindings(procs []Process, env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, p := range procs {
		if p.CPU >= highCPUPercent && env.Now().Sub(p.Started) >= highCPUMinAge {
			findings = append(findings, processFinding(p, env, "cpu", env.Lang.T(msgHighCPU, p.Label(), p.CPU)))
		}
		if p.RSSBytes >= highMemoryBytes {
			findings = append(findings, processFinding(p, env, "memory",
				env.Lang.T(msgHighMemory, p.Label(), human.Bytes(p.RSSBytes, env.Lang))))
		}
	}
	return findings
}

func processFinding(p Process, env system.Env, kind, title string) finding.Finding {
	started := p.Started
	foreign := p.User != env.User
	command := fmt.Sprintf("kill %d", p.PID)
	if foreign {
		command = "sudo " + command
	}
	return finding.Finding{
		ID:        fmt.Sprintf("processes/%s/%d", kind, p.PID),
		Area:      finding.Processes,
		Severity:  finding.Warning,
		Title:     title,
		Detail:    env.Lang.T(msgProcessInfo, human.Duration(env.Now().Sub(started), env.Lang), p.User, p.PID),
		SizeBytes: p.RSSBytes,
		Since:     &started,
		Actions: []finding.Action{{
			Kind:       finding.Quit,
			Label:      env.Lang.T(msgQuit),
			Target:     strconv.Itoa(p.PID),
			Command:    command,
			NeedsAdmin: foreign,
		}},
	}
}

func TopBy(procs []Process, n int, metric func(Process) float64) []Process {
	sorted := slices.Clone(procs)
	slices.SortFunc(sorted, func(a, b Process) int {
		return cmp.Compare(metric(b), metric(a))
	})
	return sorted[:min(n, len(sorted))]
}

func ByCPU(p Process) float64    { return p.CPU }
func ByMemory(p Process) float64 { return float64(p.RSSBytes) }
