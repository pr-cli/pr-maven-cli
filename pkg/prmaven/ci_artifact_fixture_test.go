package prmaven

import (
	"os"
	"path/filepath"
	"testing"
)

// Exercise the two halves of the mirrored layout without assuming a new CLI flag.
func TestCIArtifactFixtureLayout(t *testing.T) {
	const demo = "../../demo/multi-module-failure"
	baseline, err := Analyze(Options{ProjectDir: demo})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	source := filepath.Join(root, "source")
	artifacts := filepath.Join(root, "artifacts")
	copyFixture := func(dir, rel string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(demo, rel))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, module := range baseline.Modules {
		copyFixture(source, module.POM)
	}
	// This demo has one failure per report.
	want := make(map[string]Finding)
	for _, finding := range baseline.Findings {
		copyFixture(artifacts, finding.ReportPath)
		want[finding.ReportPath] = finding
	}

	local, err := Analyze(Options{ProjectDir: source})
	if err != nil {
		t.Fatal(err)
	}
	if local.Summary != (Summary{ModuleCount: 3}) {
		t.Fatalf("source alone should have three modules and no reports or findings: %+v", local.Summary)
	}
	modules := make(map[string]Module)
	for _, module := range local.Modules {
		modules[module.Path] = module
	}
	reports, err := findReportFiles(artifacts)
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 2 {
		t.Fatalf("got %d artifact reports, want 2", len(reports))
	}
	for _, report := range reports {
		expected, ok := want[report.relPath]
		if !ok {
			t.Fatalf("unexpected or duplicate report %q", report.relPath)
		}
		delete(want, report.relPath)
		if module, ok := modules[report.modulePath]; !ok || module.Path != expected.ModulePath {
			t.Fatalf("%s mapped to %q, want source module %q", report.relPath, report.modulePath, expected.ModulePath)
		}
		got, err := parseReport(source, modules, report)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != expected.ID || got[0].ReproduceCommand != expected.ReproduceCommand {
			t.Fatalf("%s: expected %s with %q, got %+v", report.relPath, expected.ID, expected.ReproduceCommand, got)
		}
	}
}
