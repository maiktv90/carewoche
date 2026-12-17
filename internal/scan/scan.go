package scan

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/maiktv90/carewoche/internal/checks"
	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

const (
	checkTimeout = 2 * time.Minute
	topCount     = 5
)

type Report struct {
	GeneratedAt time.Time         `json:"generatedAt"`
	Capacity    []checks.Gauge    `json:"capacity"`
	Findings    []finding.Finding `json:"findings"`
	TopCPU      []checks.Process  `json:"topCpu"`
	TopMemory   []checks.Process  `json:"topMemory"`
	Errors      []string          `json:"errors,omitempty"`
}

type check struct {
	name i18n.Text
	run  func(context.Context, system.Env) ([]finding.Finding, error)
}

var allChecks = []check{
	{i18n.Text{En: "Security", De: "Sicherheit"}, checks.Security},
	{i18n.Text{En: "Backup", De: "Backup"}, checks.Backup},
	{i18n.Text{En: "Storage", De: "Speicher"}, checks.Storage},
	{i18n.Text{En: "Docker", De: "Docker"}, checks.Docker},
	{i18n.Text{En: "Cleanup", De: "Aufräumen"}, checks.Cleanup},
}

var (
	processesCheck = i18n.Text{En: "Processes", De: "Prozesse"}
	capacityCheck  = i18n.Text{En: "Capacity", De: "Kapazität"}
)

func Run(ctx context.Context, env system.Env) Report {
	report := Report{GeneratedAt: env.Now()}
	var mu sync.Mutex
	var wg sync.WaitGroup

	collect := func(name i18n.Text, found []finding.Finding, err error) {
		mu.Lock()
		defer mu.Unlock()
		report.Findings = append(report.Findings, found...)
		if err != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("%s: %v", env.Lang.T(name), err))
		}
	}

	wg.Go(func() {
		ctx, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		procs, err := checks.ListProcesses(ctx, env)
		checks.Describe(ctx, env, procs, checks.NotablePIDs(procs, topCount, env))
		collect(processesCheck, checks.ProcessFindings(procs, env), err)
		mu.Lock()
		report.TopCPU = checks.TopBy(procs, topCount, checks.ByCPU)
		report.TopMemory = checks.TopBy(procs, topCount, checks.ByMemory)
		mu.Unlock()
	})
	wg.Go(func() {
		ctx, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		gauges, found, err := checks.Capacity(ctx, env)
		collect(capacityCheck, found, err)
		mu.Lock()
		report.Capacity = gauges
		mu.Unlock()
	})
	for _, c := range allChecks {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, checkTimeout)
			defer cancel()
			found, err := c.run(ctx, env)
			collect(c.name, found, err)
		})
	}
	wg.Wait()

	slices.SortFunc(report.Findings, func(a, b finding.Finding) int {
		return cmp.Or(
			cmp.Compare(areaRank(a.Area), areaRank(b.Area)),
			cmp.Compare(b.Severity, a.Severity),
			cmp.Compare(b.SizeBytes, a.SizeBytes),
			cmp.Compare(a.ID, b.ID),
		)
	})
	slices.Sort(report.Errors)
	return report
}

func areaRank(area finding.Area) int {
	return slices.Index(finding.AreaOrder, area)
}
