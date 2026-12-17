package checks

import (
	"testing"
	"time"

	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestParseElapsed(t *testing.T) {
	cases := map[string]time.Duration{
		"00:05":       5 * time.Second,
		"12:34":       12*time.Minute + 34*time.Second,
		"01:02:03":    time.Hour + 2*time.Minute + 3*time.Second,
		"3-04:05:06":  3*24*time.Hour + 4*time.Hour + 5*time.Minute + 6*time.Second,
		"12-00:00:00": 12 * 24 * time.Hour,
	}
	for input, want := range cases {
		got, err := parseElapsed(input)
		if err != nil || got != want {
			t.Errorf("parseElapsed(%q) = %v, %v; want %v", input, got, err, want)
		}
	}
	for _, malformed := range []string{"", "5", "a:b", "x-01:02", "1:2:3:4"} {
		if _, err := parseElapsed(malformed); err == nil {
			t.Errorf("parseElapsed(%q) accepted malformed input", malformed)
		}
	}
}

func TestParsePS(t *testing.T) {
	out := []byte(`  101 1 tester      87,5  2400000 01:00:00 /Applications/Google Chrome.app/Contents/Frameworks/Google Chrome Helper (Renderer)
  202 1 root       0.1     1024 3-00:00:00 /usr/libexec/logd
  garbage line
`)
	procs := parsePS(out, systemtest.Now)
	if len(procs) != 2 {
		t.Fatalf("got %d processes, want 2", len(procs))
	}
	chrome := procs[0]
	if chrome.PID != 101 || chrome.CPU != 87.5 || chrome.RSSBytes != 2400000*1024 {
		t.Errorf("unexpected chrome process %+v", chrome)
	}
	if chrome.App != "Google Chrome" || chrome.Command != "Google Chrome Helper (Renderer)" {
		t.Errorf("app %q command %q", chrome.App, chrome.Command)
	}
	if !chrome.Started.Equal(systemtest.Now.Add(-time.Hour)) {
		t.Errorf("started %v", chrome.Started)
	}
	if procs[1].App != "" || procs[1].Command != "logd" {
		t.Errorf("unexpected logd process %+v", procs[1])
	}
}

func TestProcessFindingsFlagHighUsageAndForeignOwners(t *testing.T) {
	env := systemtest.Env(t, nil)
	procs := []Process{
		{PID: 1, User: "tester", Command: "java", CPU: 120, RSSBytes: 3 << 30, Started: systemtest.Now.Add(-2 * time.Hour)},
		{PID: 2, User: "root", Command: "kernel_task", CPU: 60, Started: systemtest.Now.Add(-time.Hour)},
		{PID: 3, User: "tester", Command: "idle", CPU: 1, RSSBytes: 1 << 20},
		{PID: 4, User: "tester", Command: "rustc", CPU: 98, Started: systemtest.Now.Add(-time.Minute)},
	}
	findings := ProcessFindings(procs, env)
	if len(findings) != 3 {
		t.Fatalf("got %d findings, want 3: %+v", len(findings), findings)
	}
	if cmd := findings[0].Actions[0].Command; cmd != "kill 1" {
		t.Errorf("own process command %q", cmd)
	}
	foreign := findings[2].Actions[0]
	if foreign.Command != "sudo kill 2" || !foreign.NeedsAdmin {
		t.Errorf("foreign process action %+v", foreign)
	}
}
