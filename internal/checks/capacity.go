package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

type GaugeKind string

const (
	DiskGauge   GaugeKind = "disk"
	MemoryGauge GaugeKind = "memory"
)

type Gauge struct {
	Kind          GaugeKind        `json:"kind"`
	UsedBytes     int64            `json:"usedBytes"`
	TotalBytes    int64            `json:"totalBytes"`
	SwapUsedBytes int64            `json:"swapUsedBytes,omitempty"`
	Severity      finding.Severity `json:"severity"`
}

func (g Gauge) UsedShare() float64 {
	if g.TotalBytes == 0 {
		return 0
	}
	return float64(g.UsedBytes) / float64(g.TotalBytes)
}

const (
	diskWarningFreeShare  = 0.20
	diskCriticalFreeShare = 0.10
)

var (
	msgDiskFull         = i18n.Text{En: "Startup disk is %.0f%% full: %s free of %s", De: "Startvolume zu %.0f %% voll: %s von %s frei"}
	msgDiskFullDetail   = i18n.Text{En: "macOS slows down and updates fail when the disk runs full. The Storage and Cleanup tabs show what can go.", De: "Wird die Platte voll, wird macOS langsam und Updates schlagen fehl. Die Tabs Speicher und Aufräumen zeigen, was weg kann."}
	msgMemoryPressure   = i18n.Text{En: "Memory pressure is high", De: "Arbeitsspeicher wird knapp"}
	msgMemoryPressureOf = i18n.Text{En: "%s of %s in use, %s swapped to disk. Quit apps you do not need; the Now tab shows the largest.", De: "%s von %s belegt, %s auf die Platte ausgelagert. Nicht benötigte Apps beenden; der Tab Jetzt zeigt die größten."}
)

func Capacity(ctx context.Context, env system.Env) ([]Gauge, []finding.Finding, error) {
	var gauges []Gauge
	var findings []finding.Finding

	disk, diskErr := diskGauge(ctx, env)
	if diskErr == nil {
		gauges = append(gauges, disk)
		findings = append(findings, diskFindings(disk, env)...)
	}
	memory, memoryErr := memoryGauge(ctx, env)
	if memoryErr == nil {
		gauges = append(gauges, memory)
		findings = append(findings, memoryFindings(memory, env)...)
	}
	return gauges, findings, errors.Join(diskErr, memoryErr)
}

func DataVolume(env system.Env) string {
	data := env.RootPath("System/Volumes/Data")
	if info, err := os.Stat(data); err == nil && info.IsDir() {
		return data
	}
	return env.Root
}

func diskGauge(ctx context.Context, env system.Env) (Gauge, error) {
	out, err := env.Runner.Run(ctx, "df", "-kP", DataVolume(env))
	if err != nil {
		return Gauge{}, fmt.Errorf("df: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	fields := strings.Fields(lines[len(lines)-1])
	if len(lines) < 2 || len(fields) < 4 {
		return Gauge{}, errors.New("df: unexpected output")
	}
	totalKB, totalErr := strconv.ParseInt(fields[1], 10, 64)
	availableKB, availableErr := strconv.ParseInt(fields[3], 10, 64)
	if totalErr != nil || availableErr != nil || totalKB <= 0 {
		return Gauge{}, errors.New("df: unexpected numbers")
	}
	gauge := Gauge{Kind: DiskGauge, TotalBytes: totalKB << 10, UsedBytes: (totalKB - availableKB) << 10}
	free := 1 - gauge.UsedShare()
	switch {
	case free < diskCriticalFreeShare:
		gauge.Severity = finding.Critical
	case free < diskWarningFreeShare:
		gauge.Severity = finding.Warning
	}
	return gauge, nil
}

func diskFindings(disk Gauge, env system.Env) []finding.Finding {
	if disk.Severity == finding.Info {
		return nil
	}
	return []finding.Finding{{
		ID:        "storage/disk-full",
		Area:      finding.Storage,
		Severity:  disk.Severity,
		Title:     env.Lang.T(msgDiskFull, disk.UsedShare()*100, human.Bytes(disk.TotalBytes-disk.UsedBytes, env.Lang), human.Bytes(disk.TotalBytes, env.Lang)),
		Detail:    env.Lang.T(msgDiskFullDetail),
		SizeBytes: disk.UsedBytes,
	}}
}

var (
	vmPageSize = regexp.MustCompile(`page size of (\d+) bytes`)
	vmCounter  = regexp.MustCompile(`(?m)^"?([^":]+)"?:\s+(\d+)\.?$`)
	swapUsed   = regexp.MustCompile(`used = ([\d.]+)([KMG])`)
)

func memoryGauge(ctx context.Context, env system.Env) (Gauge, error) {
	sysctl, err := env.Runner.Run(ctx, "sysctl", "-n", "hw.memsize", "kern.memorystatus_vm_pressure_level", "vm.swapusage")
	if err != nil {
		return Gauge{}, fmt.Errorf("sysctl: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(sysctl)), "\n")
	if len(lines) < 3 {
		return Gauge{}, errors.New("sysctl: unexpected output")
	}
	total, totalErr := strconv.ParseInt(strings.TrimSpace(lines[0]), 10, 64)
	pressure, pressureErr := strconv.Atoi(strings.TrimSpace(lines[1]))
	if totalErr != nil || pressureErr != nil || total <= 0 {
		return Gauge{}, errors.New("sysctl: unexpected numbers")
	}

	vmStat, err := env.Runner.Run(ctx, "vm_stat")
	if err != nil {
		return Gauge{}, fmt.Errorf("vm_stat: %w", err)
	}
	used, err := memoryInUse(string(vmStat))
	if err != nil {
		return Gauge{}, err
	}

	gauge := Gauge{Kind: MemoryGauge, TotalBytes: total, UsedBytes: min(used, total), SwapUsedBytes: parseSwapUsed(lines[2])}
	switch pressure {
	case 2:
		gauge.Severity = finding.Warning
	case 4:
		gauge.Severity = finding.Critical
	}
	return gauge, nil
}

// Same definition as "Memory Used" in Activity Monitor: app memory, wired memory and the compressor.
func memoryInUse(vmStat string) (int64, error) {
	match := vmPageSize.FindStringSubmatch(vmStat)
	if match == nil {
		return 0, errors.New("vm_stat: no page size")
	}
	pageSize, _ := strconv.ParseInt(match[1], 10, 64)
	pages := map[string]int64{}
	for _, counter := range vmCounter.FindAllStringSubmatch(vmStat, -1) {
		pages[counter[1]], _ = strconv.ParseInt(counter[2], 10, 64)
	}
	for _, required := range []string{"Anonymous pages", "Pages purgeable", "Pages wired down", "Pages occupied by compressor"} {
		if _, found := pages[required]; !found {
			return 0, fmt.Errorf("vm_stat: missing %q", required)
		}
	}
	appMemory := max(0, pages["Anonymous pages"]-pages["Pages purgeable"])
	return (appMemory + pages["Pages wired down"] + pages["Pages occupied by compressor"]) * pageSize, nil
}

func parseSwapUsed(line string) int64 {
	match := swapUsed.FindStringSubmatch(line)
	if match == nil {
		return 0
	}
	value, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}
	unit := map[string]float64{"K": 1 << 10, "M": 1 << 20, "G": 1 << 30}[match[2]]
	return int64(value * unit)
}

func memoryFindings(memory Gauge, env system.Env) []finding.Finding {
	if memory.Severity == finding.Info {
		return nil
	}
	return []finding.Finding{{
		ID:       "processes/memory-pressure",
		Area:     finding.Processes,
		Severity: memory.Severity,
		Title:    env.Lang.T(msgMemoryPressure),
		Detail: env.Lang.T(msgMemoryPressureOf,
			human.MemoryBytes(memory.UsedBytes, env.Lang), human.MemoryBytes(memory.TotalBytes, env.Lang), human.MemoryBytes(memory.SwapUsedBytes, env.Lang)),
	}}
}
