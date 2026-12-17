package render

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/checks"
	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/history"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/scan"
)

var (
	dateLayout     = i18n.Text{En: "2006-01-02 15:04", De: "02.01.2006 15:04"}
	summaryFormat  = i18n.Text{En: "%s %d critical  %s %d warnings  %s %d notes", De: "%s %d kritisch  %s %d Warnungen  %s %d Hinweise"}
	headingCPU     = i18n.Text{En: "NOW: CPU", De: "JETZT: CPU"}
	headingRAM     = i18n.Text{En: "NOW: RAM", De: "JETZT: RAM"}
	headingErrors  = i18n.Text{En: "NOT CHECKED", De: "NICHT GEPRÜFT"}
	runningFor     = i18n.Text{En: "for %s", De: "seit %s"}
	historyHeading = i18n.Text{En: "History of the last %s", De: "Verlauf der letzten %s"}
	historyEmpty   = i18n.Text{En: "  No samples yet. Record one with \"carewoche sample\" or install the background agent.", De: "  Noch keine Messungen. Mit \"carewoche sample\" eine aufnehmen oder den Hintergrunddienst einrichten."}
	columnAverage  = i18n.Text{En: "avg CPU", De: "Ø CPU"}
	columnPeak     = i18n.Text{En: "peak", De: "Spitze"}
	columnRAM      = i18n.Text{En: "RAM max", De: "RAM max"}
	columnActive   = i18n.Text{En: "active", De: "aktiv"}
	percentFormat  = i18n.Text{En: "%5.1f%%", De: "%5.1f %%"}
)

func Report(w io.Writer, report scan.Report, lang i18n.Lang) {
	fmt.Fprintf(w, "Carewoche · %s\n", report.GeneratedAt.Format(lang.T(dateLayout)))
	fmt.Fprintln(w, summaryLine(report.Findings, lang))

	for _, area := range finding.AreaOrder {
		var inArea []finding.Finding
		for _, f := range report.Findings {
			if f.Area == area {
				inArea = append(inArea, f)
			}
		}
		if len(inArea) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", strings.ToUpper(area.Label(lang)))
		for _, f := range inArea {
			writeFinding(w, f)
		}
	}

	writeProcesses(w, lang.T(headingCPU), report.TopCPU, func(p checks.Process) string {
		return fmt.Sprintf(lang.T(percentFormat), p.CPU)
	}, report.GeneratedAt, lang)
	writeProcesses(w, lang.T(headingRAM), report.TopMemory, func(p checks.Process) string {
		return fmt.Sprintf("%8s", human.Bytes(p.RSSBytes, lang))
	}, report.GeneratedAt, lang)

	if len(report.Errors) > 0 {
		fmt.Fprintln(w, "\n"+lang.T(headingErrors))
		for _, e := range report.Errors {
			fmt.Fprintf(w, "  %s\n", e)
		}
	}
}

func summaryLine(findings []finding.Finding, lang i18n.Lang) string {
	counts := map[finding.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}
	return lang.T(summaryFormat,
		marker(finding.Critical), counts[finding.Critical],
		marker(finding.Warning), counts[finding.Warning],
		marker(finding.Info), counts[finding.Info])
}

func marker(s finding.Severity) string {
	switch s {
	case finding.Critical:
		return "🔴"
	case finding.Warning:
		return "🟡"
	}
	return "🔵"
}

func writeFinding(w io.Writer, f finding.Finding) {
	fmt.Fprintf(w, "  %s %s\n", marker(f.Severity), f.Title)
	if f.Detail != "" {
		fmt.Fprintf(w, "     %s\n", f.Detail)
	}
	for _, a := range f.Actions {
		switch {
		case a.Command != "":
			fmt.Fprintf(w, "     → %s: %s\n", a.Label, a.Command)
		case a.Kind == finding.Trash && f.Path != "":
			fmt.Fprintf(w, "     → %s: %s\n", a.Label, f.Path)
		}
	}
}

func writeProcesses(w io.Writer, heading string, procs []checks.Process, metric func(checks.Process) string, now time.Time, lang i18n.Lang) {
	if len(procs) == 0 {
		return
	}
	fmt.Fprintf(w, "\n%s\n", heading)
	for _, p := range procs {
		fmt.Fprintf(w, "  %s  %-48s %s\n", metric(p), truncate(p.Label(), 48), lang.T(runningFor, human.Duration(now.Sub(p.Started), lang)))
	}
}

func History(w io.Writer, summaries []history.Summary, window time.Duration, limit int, lang i18n.Lang) {
	fmt.Fprintln(w, lang.T(historyHeading, human.Duration(window, lang)))
	if len(summaries) == 0 {
		fmt.Fprintln(w, lang.T(historyEmpty))
		return
	}
	fmt.Fprintf(w, "  %-36s %8s %8s %10s %7s\n", "", lang.T(columnAverage), lang.T(columnPeak), lang.T(columnRAM), lang.T(columnActive))
	for _, s := range summaries[:min(limit, len(summaries))] {
		fmt.Fprintf(w, "  %-36s %6.1f %% %6.0f %% %10s %6.0f %%\n",
			truncate(s.Owner, 36), s.AverageCPU, s.PeakCPU, human.Bytes(s.PeakRSS, lang), s.ActiveShare*100)
	}
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}
