//go:build windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func runCmd(name string, args ...string) (string, string, int, error) {
	cmd := exec.Command(name, args...)
	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}
	stdout := strings.ReplaceAll(outBuf.String(), "\r\n", "\n")
	stderr := strings.ReplaceAll(errBuf.String(), "\r\n", "\n")
	return stdout, stderr, exitCode, err
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	return filepath.Dir(file)
}

func buildOurBin(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "myls_bin")
	if err != nil {
		t.Fatalf("mkdtemp: %v", err)
	}
	bin := filepath.Join(tmpDir, "my-ls-testbin.exe")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = repoRoot(t)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(tmpDir)
		t.Fatalf("build our bin: %v\n%s", err, out.String())
	}
	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}
	return bin, cleanup
}

func runOur(t *testing.T, args ...string) (string, int, string) {
	t.Helper()
	bin, cleanup := buildOurBin(t)
	defer cleanup()
	stdout, stderr, exitCode, _ := runCmd(bin, args...)
	return stdout, exitCode, stderr
}

func splitLines(s string) []string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var out []string
	for _, line := range lines {
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

func containsLine(lines []string, value string) bool {
	for _, line := range lines {
		if line == value {
			return true
		}
	}
	return false
}

func TestWindows_NoArgs_ListsSorted(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "d"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "b"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "c"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	out, _, _ := runOur(t, tmp)
	lines := splitLines(out)
	want := []string{"a", "b", "c", "d"}
	if len(lines) != len(want) {
		t.Fatalf("unexpected line count: got=%d want=%d", len(lines), len(want))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("order mismatch: got=%v want=%v", lines, want)
		}
	}
}

func TestWindows_A_ShowsDotHidden(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "a"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".hidden"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	outNoA, _, _ := runOur(t, tmp)
	linesNoA := splitLines(outNoA)
	for _, line := range linesNoA {
		if line == ".hidden" {
			t.Fatalf("unexpected hidden file without -a")
		}
	}

	outA, _, _ := runOur(t, "-a", tmp)
	linesA := splitLines(outA)
	foundHidden := false
	foundA := false
	for _, line := range linesA {
		if line == ".hidden" {
			foundHidden = true
		}
		if line == "a" {
			foundA = true
		}
	}
	if !foundHidden || !foundA {
		t.Fatalf("expected both hidden and normal files with -a")
	}
}

func TestWindows_R_ReverseOrder(t *testing.T) {
	tmp := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(""), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	out, _, _ := runOur(t, "-r", tmp)
	lines := splitLines(out)
	want := []string{"c", "b", "a"}
	if len(lines) != len(want) {
		t.Fatalf("unexpected line count: got=%d want=%d", len(lines), len(want))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("order mismatch: got=%v want=%v", lines, want)
		}
	}
}

func TestWindows_T_SortByMtime(t *testing.T) {
	tmp := t.TempDir()
	paths := []string{"a", "b", "c"}
	for _, name := range paths {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(""), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	base := time.Unix(1700000000, 0)
	_ = os.Chtimes(filepath.Join(tmp, "a"), base.Add(1*time.Minute), base.Add(1*time.Minute))
	_ = os.Chtimes(filepath.Join(tmp, "b"), base.Add(2*time.Minute), base.Add(2*time.Minute))
	_ = os.Chtimes(filepath.Join(tmp, "c"), base.Add(3*time.Minute), base.Add(3*time.Minute))

	outT, _, _ := runOur(t, "-t", tmp)
	linesT := splitLines(outT)
	wantT := []string{"c", "b", "a"}
	if len(linesT) != len(wantT) {
		t.Fatalf("unexpected line count: got=%d want=%d", len(linesT), len(wantT))
	}
	for i := range wantT {
		if linesT[i] != wantT[i] {
			t.Fatalf("order mismatch: got=%v want=%v", linesT, wantT)
		}
	}

	outTR, _, _ := runOur(t, "-tr", tmp)
	linesTR := splitLines(outTR)
	wantTR := []string{"a", "b", "c"}
	if len(linesTR) != len(wantTR) {
		t.Fatalf("unexpected line count: got=%d want=%d", len(linesTR), len(wantTR))
	}
	for i := range wantTR {
		if linesTR[i] != wantTR[i] {
			t.Fatalf("order mismatch: got=%v want=%v", linesTR, wantTR)
		}
	}
}

func TestWindows_LongFormat_HasTotalAndNames(t *testing.T) {
	tmp := t.TempDir()
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(""), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	out, _, _ := runOur(t, "-l", tmp)
	lines := splitLines(out)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "total ") {
		t.Fatalf("expected total header, got: %q", out)
	}
	foundA := false
	foundB := false
	for _, line := range lines {
		if strings.Contains(line, " a") || strings.HasSuffix(line, " a") {
			foundA = true
		}
		if strings.Contains(line, " b") || strings.HasSuffix(line, " b") {
			foundB = true
		}
	}
	if !foundA || !foundB {
		t.Fatalf("expected file names in long listing")
	}
}

func TestWindows_DashDash_StopsFlagParsing(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "-a"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	path := filepath.Join(tmp, "-a")
	out, _, _ := runOur(t, "--", path)
	lines := splitLines(out)
	found := false
	for _, line := range lines {
		if line == "-a" || strings.HasSuffix(line, string(os.PathSeparator)+"-a") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected '-a' as operand, got: %v", lines)
	}
}

func TestWindows_BadPath_PrintsError(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "this_path_should_not_exist_12345")

	out, _, errOut := runOur(t, badPath)

	if out != "" {
		t.Fatalf("expected empty stdout; got=%q", out)
	}
	if !strings.Contains(errOut, "my-ls: cannot access") {
		t.Fatalf("expected stderr to contain cannot access; got=%q", errOut)
	}
}

func TestWindows_ClassifyFlag_Suffixes(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "d"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	execName := "x.exe"
	execPath := filepath.Join(tmp, execName)
	if err := os.WriteFile(execPath, []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	symlinkCreated := true
	if err := os.Symlink(filepath.Join(tmp, "a"), filepath.Join(tmp, "l")); err != nil {
		symlinkCreated = false
	}

	outNoFlag, _, _ := runOur(t, tmp)
	linesNoFlag := splitLines(outNoFlag)
	if containsLine(linesNoFlag, "d/") {
		t.Fatalf("unexpected dir suffix without -F: %v", linesNoFlag)
	}
	if containsLine(linesNoFlag, execName+"*") {
		t.Fatalf("unexpected exec suffix without -F: %v", linesNoFlag)
	}
	if symlinkCreated && containsLine(linesNoFlag, "l@") {
		t.Fatalf("unexpected symlink suffix without -F: %v", linesNoFlag)
	}

	out, _, _ := runOur(t, "-F", tmp)
	lines := splitLines(out)
	if !containsLine(lines, "d/") {
		t.Fatalf("expected dir suffix with -F: %v", lines)
	}
	if !containsLine(lines, execName+"*") {
		t.Fatalf("expected exec suffix with -F: %v", lines)
	}
	if symlinkCreated && !containsLine(lines, "l@") {
		t.Fatalf("expected symlink suffix with -F: %v", lines)
	}
}
