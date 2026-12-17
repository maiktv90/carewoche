package scan_test

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/maiktv90/carewoche/internal/scan"
)

var update = flag.Bool("update", false, "rewrite the report fixture the Swift app decodes")

var fixture = filepath.Join("..", "..", "app", "Tests", "CarewocheKitTests", "Fixtures", "report.json")

func TestReportFixtureForTheAppIsCurrent(t *testing.T) {
	env := secretHome(t)
	report := scan.Run(context.Background(), env)
	got, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = bytes.ReplaceAll(got, []byte(env.Home), []byte("/Users/test"))
	got = append(got, '\n')

	if *update {
		if err := os.MkdirAll(filepath.Dir(fixture), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fixture, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("%v; run go test ./internal/scan -update", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("report format changed; run go test ./internal/scan -update and check the Swift decoder")
	}
}
