package upgrade

// Tests for the time limits around the helper's network steps.
//
// A site worker waits on the helper, and the helper waits on apt. An
// `apt-get update` whose sources stall can leave apt asleep with every
// connection closed, so without a limit the helper never returns and the
// worker never retries. These tests run the helper's own unit script, with
// the real timeout(1), against an apt-get stand-in that hangs, crawls or
// fails in one chosen step.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testLimit replaces both of the helper's limits, in seconds, so a test
// that hangs apt finishes quickly.
const testLimit = "2"

// unitStubDir is stubDir with two more stand-ins. systemd-run records its
// argv, then runs the unit's command in place with both limits cut to
// testLimit; the script it runs is the helper's own text. apt-get appends
// each call to apt-get.calls and each call it finished to apt-get.done;
// STUB_APT ("hang update", "deaf download", "slow install", "fail
// update", ...) picks one step to misbehave.
//
// The "deaf" stand-in execs its sleep so the step is a single process
// that ignores TERM. Implementations of timeout(1) differ past that
// point: GNU sends KILL to the whole process group, uutils 0.10 only to
// its child. In the real unit systemd kills whatever the script leaves
// behind when it exits; here a surviving grandchild would hold the
// helper's stderr open and stall the test.
func unitStubDir(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("timeout"); err != nil {
		t.Skip("timeout(1) is not on PATH")
	}
	dir := stubDir(t)
	stubs := map[string]string{
		"systemd-run": `#!/bin/sh
printf '%s\n' "$@" > "$STUB_DIR/systemd-run.args"
while [ "$#" -gt 0 ] && [ "$1" != /bin/bash ]; do shift; done
# /bin/bash -c <script> <name> <update-limit> <download-limit> <package=version>...
script=$3
name=$4
shift 6
exec bash -c "$script" "$name" ` + testLimit + ` ` + testLimit + ` "$@"
`,
		"apt-get": `#!/bin/bash
printf '%s\n' "$*" >> "$STUB_DIR/apt-get.calls"
case " $* " in
    *" update "*) step=update ;;
    *" --download-only "*) step=download ;;
    *) step=install ;;
esac
case "${STUB_APT:-}" in
    "hang $step") sleep 60 ;;
    "deaf $step") trap '' TERM; exec sleep 60 ;;
    "slow $step") sleep 5 ;;
    "fail $step") echo "E: stand-in failure" >&2; exit 100 ;;
esac
printf '%s\n' "$step" >> "$STUB_DIR/apt-get.done"
`,
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// lines returns the lines of a stub's record, or nil when the stub never
// wrote it.
func lines(t *testing.T, dir, name string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
}

// TestHelper_UnitScript_Steps: a healthy run updates, downloads both
// pinned packages, then installs them from the cache without touching
// the network.
func TestHelper_UnitScript_Steps(t *testing.T) {
	t.Parallel()
	stubs := unitStubDir(t)
	stderr, code := runHelper(t, stubs, validSHA, validVersion)
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
	}
	pins := "slagworks=" + validVersion + " slagworks-agent=" + validVersion
	want := []string{
		"-qq update",
		"install -y --allow-downgrades --download-only -o DPkg::Lock::Timeout=120 " + pins,
		"install -y --allow-downgrades --no-download -o DPkg::Lock::Timeout=120 " + pins,
	}
	got := lines(t, stubs, "apt-get.calls")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("apt-get calls:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestHelper_UnitScript_StopsAHungNetworkStep: a hung update or download
// is stopped at its limit, the helper exits with that step's status and
// says which step it was, and nothing after the hung step runs. "deaf"
// is a step that ignores TERM and has to be killed.
func TestHelper_UnitScript_StopsAHungNetworkStep(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		stubAPT   string
		wantExit  int
		wantErr   string
		wantCalls int
		wantDone  string
	}{
		{"update hangs", "hang update", 75, "'apt-get update' did not finish in 120s", 1, ""},
		{"update ignores TERM", "deaf update", 75, "'apt-get update' did not finish in 120s", 1, ""},
		{"download hangs", "hang download", 76, "downloading slagworks " + validVersion + " did not finish in 300s", 2, "update"},
		{"download ignores TERM", "deaf download", 76, "downloading slagworks " + validVersion + " did not finish in 300s", 2, "update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stubs := unitStubDir(t)
			start := time.Now()
			stderr, code := runHelperEnv(t, stubs, []string{"STUB_APT=" + tt.stubAPT}, validSHA, validVersion)
			// The stand-in sleeps 60s; the limit is 2s, plus 10s before
			// a KILL for the step that ignores TERM.
			if elapsed := time.Since(start); elapsed > 30*time.Second {
				t.Fatalf("helper took %s; the limit did not stop the hung step", elapsed)
			}
			if code != tt.wantExit {
				t.Fatalf("exit %d, want %d; stderr:\n%s", code, tt.wantExit, stderr)
			}
			for _, want := range []string{tt.wantErr, "no package was changed", "journalctl -u slagworks-apt-upgrade-" + validSHA[:12]} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr missing %q:\n%s", want, stderr)
				}
			}
			if got := lines(t, stubs, "apt-get.calls"); len(got) != tt.wantCalls {
				t.Errorf("apt-get ran %d times, want %d:\n%s", len(got), tt.wantCalls, strings.Join(got, "\n"))
			}
			if got := strings.Join(lines(t, stubs, "apt-get.done"), ","); got != tt.wantDone {
				t.Errorf("finished steps %q, want %q", got, tt.wantDone)
			}
		})
	}
}

// TestHelper_UnitScript_InstallHasNoLimit: the install step outlasts both
// limits and still finishes. Killing dpkg mid-transaction leaves the
// package half-installed, so only the network steps are limited.
func TestHelper_UnitScript_InstallHasNoLimit(t *testing.T) {
	t.Parallel()
	stubs := unitStubDir(t)
	stderr, code := runHelperEnv(t, stubs, []string{"STUB_APT=slow install"}, validSHA, validVersion)
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
	}
	if got := strings.Join(lines(t, stubs, "apt-get.done"), ","); got != "update,download,install" {
		t.Fatalf("finished steps %q, want update,download,install", got)
	}
}

// TestHelper_UnitScript_PassesAptFailureThrough: apt's own failure keeps
// its exit status, stops the run at that step, and points at the journal,
// where the unit's output goes.
func TestHelper_UnitScript_PassesAptFailureThrough(t *testing.T) {
	t.Parallel()
	tests := []struct {
		step      string
		wantCalls int
	}{
		{"update", 1},
		{"download", 2},
		{"install", 3},
	}
	for _, tt := range tests {
		t.Run(tt.step, func(t *testing.T) {
			t.Parallel()
			stubs := unitStubDir(t)
			stderr, code := runHelperEnv(t, stubs, []string{"STUB_APT=fail " + tt.step}, validSHA, validVersion)
			if code != 100 {
				t.Fatalf("exit %d, want 100; stderr:\n%s", code, stderr)
			}
			for _, want := range []string{"failed with exit status 100", "journalctl -u slagworks-apt-upgrade-" + validSHA[:12]} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr missing %q:\n%s", want, stderr)
				}
			}
			if got := lines(t, stubs, "apt-get.calls"); len(got) != tt.wantCalls {
				t.Errorf("apt-get ran %d times, want %d:\n%s", len(got), tt.wantCalls, strings.Join(got, "\n"))
			}
		})
	}
}
