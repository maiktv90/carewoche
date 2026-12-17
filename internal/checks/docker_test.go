package checks

import (
	"context"
	"testing"

	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

func TestParseDockerSize(t *testing.T) {
	cases := map[string]int64{
		"12.92GB (44%)": 12_920_000_000,
		"0B (0%)":       0,
		"512.5MB":       512_500_000,
		"3kB":           3_000,
		"1.2TB":         1_200_000_000_000,
	}
	for input, want := range cases {
		got, ok := parseDockerSize(input)
		if !ok || got != want {
			t.Errorf("parseDockerSize(%q) = %d, %v; want %d", input, got, ok, want)
		}
	}
	if _, ok := parseDockerSize("viel"); ok {
		t.Error("accepted a size without unit")
	}
}

func TestDockerReportsReclaimableSpace(t *testing.T) {
	runner := systemtest.Runner{
		"docker system df --format {{json .}}": {Out: `{"Type":"Images","Reclaimable":"500MB (10%)"}
{"Type":"Local Volumes","Reclaimable":"12.92GB (44%)"}
{"Type":"Build Cache","Reclaimable":"2GB"}
`},
	}
	findings, err := Docker(context.Background(), systemtest.Env(t, runner))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].ID != "storage/docker-volumes" || findings[0].Actions[0].Command != "docker volume prune -f" {
		t.Errorf("unexpected volume finding %+v", findings[0])
	}
}

func TestDockerUnavailableIsNotAFinding(t *testing.T) {
	findings, err := Docker(context.Background(), systemtest.Env(t, systemtest.Runner{}))
	if err != nil || len(findings) != 0 {
		t.Errorf("got %v, %v; want nothing", findings, err)
	}
}
