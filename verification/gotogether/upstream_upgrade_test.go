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
)

func TestCompiledArtifactDoctor(t *testing.T) {
	b := copyBinding(t)
	artifact := compile(t, b)
	if !strings.HasSuffix(artifact, ".model.json.gz") {
		t.Fatal("unexpected discovery convention", artifact)
	}
	first, err := os.ReadFile(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) < 2 || first[0] != 0x1f || first[1] != 0x8b {
		t.Fatal("compiled artifact is not gzip")
	}
	compile(t, b)
	second, err := os.ReadFile(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("repeated compilation changed artifact bytes")
	}
	cli := filepath.Join(t.TempDir(), "gotogether")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", cli, "github.com/chucklehead-dev/gotogether/cmd/gotogether").CombinedOutput(); err != nil {
		t.Fatalf("build pinned doctor: %v: %s", err, out)
	}
	t.Setenv("PATH", t.TempDir())
	for _, tool := range []string{"node", "quint"} {
		if _, err := exec.LookPath(tool); err == nil {
			t.Fatal("unexpected tool", tool)
		}
	}
	check := func(want string) {
		t.Helper()
		out, err := exec.CommandContext(ctx, cli, "doctor", "-C", filepath.Dir(b), "-binding", b).CombinedOutput()
		if err != nil {
			t.Fatalf("doctor: %v: %s", err, out)
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == b && fields[1] == want {
				t.Log(line)
				return
			}
		}
		t.Fatalf("doctor did not report %s for %s:\n%s", want, b, out)
	}
	check("current")
	doc := filepath.Join(filepath.Dir(b), "model/acquisition.md")
	raw, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(doc, append(raw, []byte("\nChanged after compilation.\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	check("stale")
	if err = os.Remove(artifact); err != nil {
		t.Fatal(err)
	}
	check("none")
}

func TestLiterateClaimCitations(t *testing.T) {
	check := func(b, doc string, want int) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, "go", "tool", "gotogether", "invariants", "-binding", b, "-claims", doc, ".").CombinedOutput()
		code := 0
		if err != nil {
			e, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			code = e.ExitCode()
		}
		if code != want {
			t.Fatalf("claim lint exit %d want %d: %s", code, want, out)
		}
		if want == 1 && (!strings.Contains(string(out), "retainedOwnershp") || !strings.Contains(string(out), ".md:")) {
			t.Fatalf("missing claim-specific source diagnostic: %s", out)
		}
		t.Log(string(out))
	}
	tangleCommand(t, 0, "-check", "model/acquisition.md")
	check(binding, "model/acquisition.md", 0)
	b := copyBinding(t)
	doc := filepath.Join(filepath.Dir(b), "model/acquisition.md")
	raw, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "(prop: retainedOwnership)", "(prop: retainedOwnershp)", 1)
	if changed == string(raw) {
		t.Fatal("missing authored claim")
	}
	if err = os.WriteFile(doc, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	check(b, doc, 1)
}
