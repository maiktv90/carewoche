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
	msgWorkingDir  = i18n.Text{En: " Working directory %s.", De: " Arbeitsordner %s."}
	msgStartedBy   = i18n.Text{En: " Started by %s.", De: " Gestartet von %s."}
)

const (
	highCPUPercent  = 50.0
	highCPUMinAge   = 10 * time.Minute
	highMemoryBytes = 2 << 30
)

type Process struct {
	PID        int       `json:"pid"`
	ParentPID  int       `json:"-"`
	User       string    `json:"user"`
	Command    string    `json:"command"`
	App        string    `json:"app,omitempty"`
	Role       string    `json:"role,omitempty"`
	WorkingDir string    `json:"workingDir,omitempty"`
	Parent     string    `json:"parent,omitempty"`
	CPU        float64   `json:"cpuPercent"`
	RSSBytes   int64     `json:"rssBytes"`
	Started    time.Time `json:"started"`
	executable string
}

func (p Process) Label() string {
	switch {
	case p.App != "" && p.App != p.Command:
		return fmt.Sprintf("%s (%s)", p.App, p.Command)
	case p.Role != "":
		return fmt.Sprintf("%s (%s)", p.Role, p.Command)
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
	out, err := env.Runner.Run(ctx, "ps", "-axo", "pid=,ppid=,user=,%cpu=,rss=,etime=,comm=")
	if err != nil {
		return nil, fmt.Errorf("ps: %w", err)
	}
	return parsePS(out, env.Now()), nil
}

func parsePS(out []byte, now time.Time) []Process {
	var procs []Process
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		cpu, err := strconv.ParseFloat(strings.Replace(fields[3], ",", ".", 1), 64)
		if err != nil {
			continue
		}
		rssKB, err := strconv.ParseInt(fields[4], 10, 64)
		if err != nil {
			continue
		}
		elapsed, err := parseElapsed(fields[5])
		if err != nil {
			continue
		}
		path := strings.Join(fields[6:], " ")
		procs = append(procs, Process{
			PID:        pid,
			ParentPID:  ppid,
			User:       fields[2],
			Command:    filepath.Base(path),
			App:        appName(path),
			CPU:        cpu,
			RSSBytes:   rssKB * 1024,
			Started:    now.Add(-elapsed),
			executable: path,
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

func hasHighCPU(p Process, env system.Env) bool {
	return p.CPU >= highCPUPercent && env.Now().Sub(p.Started) >= highCPUMinAge
}

func hasHighMemory(p Process) bool {
	return p.RSSBytes >= highMemoryBytes
}

func ProcessFindings(procs []Process, env system.Env) []finding.Finding {
	var findings []finding.Finding
	for _, p := range procs {
		if hasHighCPU(p, env) {
			findings = append(findings, processFinding(p, env, "cpu", env.Lang.T(msgHighCPU, p.Label(), p.CPU)))
		}
		if hasHighMemory(p) {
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
	detail := env.Lang.T(msgProcessInfo, human.Duration(env.Now().Sub(started), env.Lang), p.User, p.PID)
	if p.WorkingDir != "" {
		detail += env.Lang.T(msgWorkingDir, env.Pretty(p.WorkingDir))
	}
	if p.Parent != "" {
		detail += env.Lang.T(msgStartedBy, p.Parent)
	}
	return finding.Finding{
		ID:        fmt.Sprintf("processes/%s/%d", kind, p.PID),
		Area:      finding.Processes,
		Severity:  finding.Warning,
		Title:     title,
		Detail:    detail,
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

func NotablePIDs(procs []Process, top int, env system.Env) []int {
	var pids []int
	for _, p := range TopBy(procs, top, ByCPU) {
		pids = append(pids, p.PID)
	}
	for _, p := range TopBy(procs, top, ByMemory) {
		pids = append(pids, p.PID)
	}
	for _, p := range procs {
		if hasHighCPU(p, env) || hasHighMemory(p) {
			pids = append(pids, p.PID)
		}
	}
	slices.Sort(pids)
	return slices.Compact(pids)
}

func ByCPU(p Process) float64    { return p.CPU }
func ByMemory(p Process) float64 { return float64(p.RSSBytes) }
