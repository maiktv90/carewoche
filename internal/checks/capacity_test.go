package checks

import (
	"context"
	"testing"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

const vmStatSample = `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                                   138073.
Pages active:                                1150520.
Pages wired down:                             379605.
Pages purgeable:                               37733.
"Translation faults":                     5673922690.
Anonymous pages:                             1694575.
Pages occupied by compressor:                1313234.
`

func capacityRunner(dfPath, available, pressure, swap string) systemtest.Runner {
	return systemtest.Runner{
		"df -kP " + dfPath: {Out: "Filesystem   1024-blocks      Used Available Capacity  Mounted on\n" +
			"/dev/disk3s5   1000000000 400000000 " + available + "    51%    /System/Volumes/Data\n"},
		"sysctl -n hw.memsize kern.memorystatus_vm_pressure_level vm.swapusage": {Out: "68719476736\n" + pressure + "\n" + swap + "\n"},
		"vm_stat": {Out: vmStatSample},
	}
}

func TestCapacityReportsDiskAndMemory(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Runner = capacityRunner(env.Root, "600000000", "1", "total = 0.00M  used = 0.00M  free = 0.00M  (encrypted)")

	gauges, findings, err := Capacity(context.Background(), env)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("a healthy Mac has no capacity findings: %+v", findings)
	}
	want := []Gauge{
		{Kind: DiskGauge, TotalBytes: 1000000000 << 10, UsedBytes: 400000000 << 10},
		{Kind: MemoryGauge, TotalBytes: 68719476736, UsedBytes: (1694575 - 37733 + 379605 + 1313234) * 16384},
	}
	if len(gauges) != 2 || gauges[0] != want[0] || gauges[1] != want[1] {
		t.Errorf("got %+v, want %+v", gauges, want)
	}
}

func TestFullDiskAndMemoryPressureBecomeFindings(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Runner = capacityRunner(env.Root, "150000000", "4", "total = 4096.00M  used = 2560.50M  free = 1535.50M  (encrypted)")

	gauges, findings, err := Capacity(context.Background(), env)
	if err != nil {
		t.Fatal(err)
	}
	if gauges[0].Severity != finding.Warning || gauges[1].Severity != finding.Critical {
		t.Errorf("severities %v %v", gauges[0].Severity, gauges[1].Severity)
	}
	if gauges[1].SwapUsedBytes != int64(2560.5*(1<<20)) {
		t.Errorf("swap %d", gauges[1].SwapUsedBytes)
	}
	if len(findings) != 2 || findings[0].Title != "Startup disk is 85% full: 153.6 GB free of 1.0 TB" || findings[1].ID != "processes/memory-pressure" {
		t.Errorf("findings %+v", findings)
	}
}

func TestDiskThresholds(t *testing.T) {
	for available, want := range map[string]finding.Severity{
		"210000000": finding.Info,
		"190000000": finding.Warning,
		"90000000":  finding.Critical,
	} {
		env := systemtest.Env(t, nil)
		env.Runner = capacityRunner(env.Root, available, "1", "")
		disk, err := diskGauge(context.Background(), env)
		if err != nil || disk.Severity != want {
			t.Errorf("%s KB free: %v, %v; want %v", available, disk.Severity, err, want)
		}
	}
}

func TestCapacityKeepsWhatItCouldMeasure(t *testing.T) {
	env := systemtest.Env(t, nil)
	runner := capacityRunner(env.Root, "600000000", "1", "")
	delete(runner, "vm_stat")
	env.Runner = runner

	gauges, _, err := Capacity(context.Background(), env)
	if err == nil || len(gauges) != 1 || gauges[0].Kind != DiskGauge {
		t.Errorf("gauges %+v, err %v", gauges, err)
	}
}
