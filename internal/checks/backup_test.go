package checks

import (
	"context"
	"errors"
	"testing"

	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestBackup(t *testing.T) {
	exitStatus := errors.New("exit status 1")
	configured := systemtest.Result{Out: "Name: Backup\nKind: Local\n"}
	cases := []struct {
		name   string
		runner systemtest.Runner
		want   string
	}{
		{"none configured", systemtest.Runner{
			"tmutil destinationinfo": {Out: "tmutil: No destinations configured.\n", Err: exitStatus},
		}, "backup/none"},
		{"stale", systemtest.Runner{
			"tmutil destinationinfo": configured,
			"tmutil latestbackup":    {Out: "/Volumes/.timemachine/ABC/2026-12-01-101500.backup\n"},
		}, "backup/stale"},
		{"fresh", systemtest.Runner{
			"tmutil destinationinfo": configured,
			"tmutil latestbackup":    {Out: "/Volumes/.timemachine/ABC/2026-12-16-220000.backup\n"},
		}, ""},
		{"unreadable", systemtest.Runner{
			"tmutil destinationinfo": configured,
			"tmutil latestbackup":    {Out: "Operation not permitted\n", Err: exitStatus},
		}, "backup/unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := Backup(context.Background(), systemtest.Env(t, tc.runner))
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case tc.want == "" && len(findings) != 0:
				t.Errorf("got %+v, want nothing", findings)
			case tc.want != "" && (len(findings) != 1 || findings[0].ID != tc.want):
				t.Errorf("got %+v, want %s", findings, tc.want)
			}
		})
	}
}
