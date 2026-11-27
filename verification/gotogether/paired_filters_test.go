package shadow

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chucklehead-dev/gotogether/validate/model"
)

const pairedDesign = "design/paired-filters.binding.yaml"

func designContext(t *testing.T) context.Context {
	t.Helper()
	if _, err := exec.LookPath("quint"); err != nil {
		t.Fatal("design checks require quint; missing tooling is not a pass", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	return ctx
}

func TestPairedFilterDesignMatrix(t *testing.T) {
	// Freshness must precede the CLI's model load. Its check replaces our private
	// Markdown comparison and also verifies the matrix's stated expectations.
	tangleCommand(t, 0, "-check", "design/paired-filters.md")
	const doc = "design/paired-filters.md"
	before, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(designContext(t), "go", "tool", "gotogether", "simulate", "-binding", pairedDesign, "-matrix", "-graph", "-check-matrix", doc)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("checked design table: %v: %s", err, out)
	}
	after, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("checking the matrix rewrote the authored document")
	}
	t.Log(string(out))
}

func TestPairedFilterDesignRejectsCrossLaneEdit(t *testing.T) {
	// The shared-filter alternative must fail when claimed as the chosen design.
	report, err := model.Simulate(designContext(t), pairedDesign, model.SimulateOptions{Graph: true, States: 10000, Constants: []string{"SHARED_FILTER=true"}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Code != 1 {
		t.Fatalf("coupled edit incorrectly accepted: %s", report.Text)
	}
	for _, verdict := range report.Invariants {
		if verdict.Name == "independentDrafts" && verdict.Violated && verdict.Counterexample != nil {
			return
		}
	}
	t.Fatalf("control failed without its intended counterexample: %s", report.Text)
}

func TestPairedFilterDesignRequiresReadableLane(t *testing.T) {
	// A design doing nothing must not pass merely because its safety flags hold.
	dir := t.TempDir()
	for _, name := range []string{"paired-filters.md", "paired-filters.binding.yaml"} {
		raw, err := os.ReadFile(filepath.Join("design", name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(name, ".md") {
			old := "action apply(lane: int): bool = all {\n    turns < 4,"
			if strings.Count(string(raw), old) != 1 {
				t.Fatal("cannot plant blocked-read model control")
			}
			raw = []byte(strings.Replace(string(raw), old, "action apply(lane: int): bool = all {\n    false,\n    turns < 4,", 1))
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	report, err := model.Simulate(designContext(t), filepath.Join(dir, "paired-filters.binding.yaml"), model.SimulateOptions{Graph: true, States: 10000})
	if err != nil {
		t.Fatal(err)
	}
	if report.Code != 1 {
		t.Fatalf("unreadable design incorrectly accepted: %s", report.Text)
	}
	for _, possible := range report.Possibles {
		if possible.Possible.Name == "edited lane can read and finish" && !possible.Found && possible.Impossible {
			return
		}
	}
	t.Fatalf("missing-read control lacked its intended diagnosis: %s", report.Text)
}
