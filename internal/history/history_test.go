package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maiktv90/carewoche/internal/checks"
)

var start = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func TestSampleOfGroupsByAppAndDropsIdleProcesses(t *testing.T) {
	procs := []checks.Process{
		{Command: "Google Chrome Helper", App: "Google Chrome", CPU: 20, RSSBytes: 300_000_000},
		{Command: "Google Chrome", App: "Google Chrome", CPU: 5, RSSBytes: 100_000_000},
		{Command: "launchd", CPU: 0.1, RSSBytes: 10_000_000},
	}
	sample := SampleOf(procs, start)
	if len(sample.Usage) != 1 {
		t.Fatalf("got %+v", sample.Usage)
	}
	chrome := sample.Usage[0]
	if chrome.Owner != "Google Chrome" || chrome.CPU != 25 || chrome.RSSBytes != 400_000_000 {
		t.Errorf("unexpected usage %+v", chrome)
	}
}

func TestStoreAppendsReadsAndPrunes(t *testing.T) {
	store := Store{Dir: filepath.Join(t.TempDir(), "history"), Retention: 14 * 24 * time.Hour}
	for day := range 20 {
		at := start.Add(time.Duration(day) * 24 * time.Hour)
		if err := store.Append(Sample{Time: at, Usage: []Usage{{Owner: "java", CPU: float64(day)}}}); err != nil {
			t.Fatal(err)
		}
	}
	days, err := store.days()
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 15 || days[0] != "2026-12-06" {
		t.Errorf("retention kept %d days starting %v", len(days), days)
	}
	info, err := os.Stat(store.pathFor(days[0]))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("history file mode %v, %v", info.Mode().Perm(), err)
	}

	samples, err := store.Since(start.Add(17 * 24 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 3 {
		t.Errorf("got %d samples since day 17, want 3", len(samples))
	}
}

func TestSummarizeAveragesOverTheWholeWindow(t *testing.T) {
	samples := []Sample{
		{Time: start, Usage: []Usage{{Owner: "java", CPU: 100, RSSBytes: 1 << 30}}},
		{Time: start.Add(time.Minute), Usage: []Usage{{Owner: "java", CPU: 50, RSSBytes: 2 << 30}, {Owner: "node", CPU: 10}}},
		{Time: start.Add(2 * time.Minute)},
		{Time: start.Add(3 * time.Minute), Usage: []Usage{{Owner: "node", CPU: 10}}},
	}
	summaries := Summarize(samples)
	if len(summaries) != 2 || summaries[0].Owner != "java" {
		t.Fatalf("got %+v", summaries)
	}
	java := summaries[0]
	if java.AverageCPU != 37.5 || java.PeakCPU != 100 || java.PeakRSS != 2<<30 || java.ActiveShare != 0.5 {
		t.Errorf("java summary %+v", java)
	}
	if !summaries[1].LastSeen.Equal(start.Add(3 * time.Minute)) {
		t.Errorf("node last seen %v", summaries[1].LastSeen)
	}
}
