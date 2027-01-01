package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-kanna/internal/cli"
	"github.com/go-kanna/internal/deps"
)

func TestBatch(t *testing.T) {
	t.Parallel()

	cmd := command(generates())
	cmd.Deps = func(dir string, _ config, _ []string) (deps.Report, error) {
		return deps.Report{Writes: []string{filepath.Join(dir, "p_gen.go")}}, nil
	}
	fresh, stale := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(fresh, "p_gen.go"), []byte(generated), 0o600); err != nil {
		t.Fatal(err)
	}
	runs := []deps.Run{
		{Dir: fresh, Args: []string{"-deps"}},
		{Dir: stale, Args: []string{"-check"}},
		{Dir: fresh, Args: []string{"-check", "-tags", "a"}},
		{Dir: fresh, Args: []string{"-nope"}},
	}
	want := make([]deps.Outcome, len(runs))
	for i, r := range runs {
		alone := execute(t, cmd, r.Dir, r.Args...)
		want[i] = deps.Outcome{Code: alone.code, Stdout: alone.stdout, Stderr: alone.err}
	}

	got, code := batch(t, cmd, cli.Env{}, runs)

	if code != cli.ExitOK || !slices.Equal(got, want) {
		t.Errorf("Batch() = %d, %+v, want %+v", code, got, want)
	}
	if got[1].Code != cli.ExitFailure {
		t.Errorf("the check of a stale file ended with %d", got[1].Code)
	}
}

func TestBatch_RefusesToWrite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	got, code := batch(t, command(generates()), cli.Env{}, []deps.Run{{Dir: dir}})

	want := []deps.Outcome{{Code: cli.ExitUsage, Stderr: "kanna-test: a run of -batch needs -deps or -check\n"}}
	if code != cli.ExitOK || !slices.Equal(got, want) {
		t.Errorf("Batch() = %d, %+v, want %+v", code, got, want)
	}
	if c := contents(t, filepath.Join(dir, "p_gen.go")); c != "" {
		t.Errorf("a batch wrote p_gen.go: %q", c)
	}
}

func TestBatch_CheckFromEnvironment(t *testing.T) {
	t.Parallel()

	env := cli.Env{Getenv: func(key string) string { return map[string]string{"KANNA_CHECK": "1"}[key] }}

	got, _ := batch(t, command(generates()), env, []deps.Run{{Dir: t.TempDir()}})

	if len(got) != 1 || got[0].Code != cli.ExitFailure || !strings.Contains(got[0].Stderr, "not generated yet") {
		t.Errorf("Batch() = %+v, want the missing file reported", got)
	}
}

func TestBatch_NoRuns(t *testing.T) {
	t.Parallel()

	var stdout, stderr strings.Builder

	code := command(generates()).Batch(cli.Env{Out: &stdout, Err: &stderr}, strings.NewReader("no JSON"))

	if code != cli.ExitUsage || stdout.String() != "" ||
		!strings.HasPrefix(stderr.String(), "kanna-test: read the runs of -batch: ") {
		t.Errorf("Batch() = %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func batch(t *testing.T, cmd cli.Command[config], env cli.Env, runs []deps.Run) ([]deps.Outcome, int) {
	t.Helper()

	in, err := json.Marshal(runs)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	env.Out, env.Err = &stdout, &stderr
	code := cmd.Batch(env, strings.NewReader(string(in)))
	if stderr.String() != "" {
		t.Errorf("stderr = %q", stderr.String())
	}
	var got []deps.Outcome
	if err := json.Unmarshal([]byte(stdout.String()), &got); err != nil {
		t.Fatalf("read %q: %v", stdout.String(), err)
	}
	return got, code
}
