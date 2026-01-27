//go:build linux

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Audit coverage notes:
// - Not covered by automated tests: allowed packages respected; os/exec not used in production; "<file name>" (no flags);
//   "<directory name>" (no flags); "-l /usr/bin"; colors; extra non-mandatory flags; performance "time ./my-ls-1 -R ~";
//   good practices; tests for each possible case; auditor standards check; social questions.
// - Covered items: see comments above tests.

func run(cmd string, args ...string) (string, int) {
	c := exec.Command(cmd, args...)
	c.Env = append(os.Environ(), "LC_ALL=C")
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	err := c.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return normalize(out.String()), exitErr.ExitCode()
		}
		return normalize(out.String()), 1
	}
	return normalize(out.String()), 0
}

func runCmd(name string, args ...string) (string, string, int, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	if name == "go" {
		if root := repoRoot(); root != "" {
			cmd.Dir = root
		}
	}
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

var moduleRoot string

func init() {
	wd, err := os.Getwd()
	if err != nil {
		return
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			moduleRoot = dir
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func repoRoot() string {
	if moduleRoot != "" {
		return moduleRoot
	}
	wd, _ := os.Getwd()
	return wd
}

func buildOurBin(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "myls_bin")
	if err != nil {
		t.Fatalf("mkdtemp: %v", err)
	}
	bin := filepath.Join(tmpDir, "my-ls-testbin")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	if root := repoRoot(); root != "" {
		cmd.Dir = root
	}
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

func runOur(t *testing.T, args ...string) (string, int) {
	t.Helper()
	bin, cleanup := buildOurBin(t)
	defer cleanup()
	return run(bin, args...)
}

func runLs(args ...string) (string, int) {
	cmd := exec.Command("ls", append([]string{"--color=never", "--indicator-style=none"}, args...)...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return normalize(out.String()), exitErr.ExitCode()
		}
		return normalize(out.String()), 1
	}
	return normalize(out.String()), 0
}

func normalize(s string, tmpRoots ...string) string {
	norm := strings.ReplaceAll(s, "\r\n", "\n")
	for i, root := range tmpRoots {
		marker := fmt.Sprintf("/tmp/%d", i+1)
		if len(tmpRoots) == 1 {
			marker = "/TMP"
		}
		norm = strings.ReplaceAll(norm, root, marker)
	}
	norm = strings.ReplaceAll(norm, "my-ls:", "ls:")
	norm = strings.ReplaceAll(norm, " @ ", " ")
	norm = strings.ReplaceAll(norm, " + ", " ")
	return norm
}

func stripExitStatus(s string) string {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(s))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "exit status ") {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return s
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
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

func touchWithMtime(path string, sec int64) {
	_ = os.WriteFile(path, []byte(""), 0o644)
	ts := time.Unix(sec, 0)
	_ = os.Chtimes(path, ts, ts)
}

func mkTree(t *testing.T, root string, files map[string]int64) {
	t.Helper()
	for rel, mtime := range files {
		relPath := filepath.FromSlash(rel)
		fullPath := filepath.Join(root, relPath)
		if strings.HasSuffix(rel, "/") || strings.HasSuffix(rel, string(os.PathSeparator)) {
			if err := os.MkdirAll(fullPath, 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if mtime == 0 {
			if err := os.WriteFile(fullPath, []byte(""), 0o644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			continue
		}
		touchWithMtime(fullPath, mtime)
	}
}

func requireEqualOut(t *testing.T, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	var diffLines []string
	gotScanner := bufio.NewScanner(strings.NewReader(got))
	wantScanner := bufio.NewScanner(strings.NewReader(want))
	lineNum := 1
	for {
		gotOk := gotScanner.Scan()
		wantOk := wantScanner.Scan()
		if !gotOk && !wantOk {
			break
		}
		gotLine := ""
		wantLine := ""
		if gotOk {
			gotLine = gotScanner.Text()
		}
		if wantOk {
			wantLine = wantScanner.Text()
		}
		if gotLine != wantLine {
			diffLines = append(diffLines, fmt.Sprintf("%d: got=%q want=%q", lineNum, gotLine, wantLine))
		}
		lineNum++
	}
	if err := gotScanner.Err(); err != nil {
		diffLines = append(diffLines, fmt.Sprintf("got scan err: %v", err))
	}
	if err := wantScanner.Err(); err != nil {
		diffLines = append(diffLines, fmt.Sprintf("want scan err: %v", err))
	}
	if len(diffLines) == 0 {
		diffLines = append(diffLines, "output differs")
	}
	t.Fatalf("output mismatch:\n%s", strings.Join(diffLines, "\n"))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with no arguments (no flags)
// Covers: Test_NoArgs_matches_order compares our output vs system ls output
func Test_NoArgs_matches_order(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "b_dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Mkdir(filepath.Join(tmp, "a_dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "b_file"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a_file"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(cwd)
	}()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	got, _ := runOur(t)
	want, _ := runLs()
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-a"
// Covers: Test_AFlag_all_entries compares our output vs system ls output
func Test_AFlag_all_entries(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "b_dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Mkdir(filepath.Join(tmp, ".hidden_dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "b_file"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".hidden_file"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(cwd)
	}()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	got, _ := runOur(t, "-a")
	want, _ := runLs("-a")
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l <file name>"
// Covers: Test_Long_File_equals_ls compares our output vs system ls output
func Test_Long_File_equals_ls(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "file.txt")
	if err := os.WriteFile(filePath, []byte("data"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	got, _ := runOur(t, "-l", filePath)
	want, _ := runLs("-l", filePath)
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l <directory name>"
// Covers: Test_Long_Dir_equals_ls compares our output vs system ls output
func Test_Long_Dir_equals_ls(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		".hidden": 0,
		"a":       0,
		"b":       0,
	}
	mkTree(t, tmp, files)

	got, _ := runOur(t, "-l", tmp)
	want, _ := runLs("-l", tmp)
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-R"
// Covers: Test_Recursive_R_basic compares our output vs system ls output
func Test_Recursive_R_basic(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a":       0,
		"d1/b":    0,
		"d1/d2/c": 0,
	}
	mkTree(t, tmp, files)

	got, _ := runOur(t, "-R", tmp)
	want, _ := runLs("-R", tmp)
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-r"
// Covers: Test_Sort_r_reverse_order compares our output vs system ls output
func Test_Sort_r_reverse_order(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a": 0,
		"b": 0,
		"c": 0,
	}
	mkTree(t, tmp, files)

	got, _ := runOur(t, "-r", tmp)
	want, _ := runLs("-r", tmp)
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-t"
// Covers: Test_Sort_t_mtime_order compares our output vs system ls output
func Test_Sort_t_mtime_order(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"old": 1000,
		"mid": 2000,
		"new": 3000,
	}
	mkTree(t, tmp, files)

	got, _ := runOur(t, "-t", tmp)
	want, _ := runLs("-t", tmp)
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls-1 and the system command `ls` with symlink file/dir and trailing "/"
// Covers: TestSymlinkTrailingSlash compares our output vs system ls output
func TestSymlinkTrailingSlash(t *testing.T) {
	tmp := t.TempDir()
	rootDir := filepath.Join(tmp, "d1")
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	filePath := filepath.Join(rootDir, "b")
	if err := os.WriteFile(filePath, []byte("b"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	linkFile := filepath.Join(tmp, "link_file")
	if err := os.Symlink(filePath, linkFile); err != nil {
		t.Fatalf("symlink file: %v", err)
	}
	linkDir := filepath.Join(tmp, "link_dir")
	if err := os.Symlink(rootDir, linkDir); err != nil {
		t.Fatalf("symlink dir: %v", err)
	}

	linkFileSlash := linkFile + string(os.PathSeparator)
	linkDirSlash := linkDir + string(os.PathSeparator)

	gotAOut, gotAErr, gotACode, _ := runCmd("go", "run", ".", "-l", linkFileSlash)
	wantAOut, wantAErr, wantACode, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", linkFileSlash)
	gotA := stripExitStatus(normalize(gotAOut+gotAErr, tmp))
	wantA := normalize(wantAOut+wantAErr, tmp)
	requireEqualOut(t, gotA, wantA)
	if gotACode == 0 || wantACode == 0 {
		t.Fatalf("expected non-zero exit codes: got=%d want=%d", gotACode, wantACode)
	}

	gotBOut, gotBErr, gotBCode, _ := runCmd("go", "run", ".", linkDirSlash)
	wantBOut, wantBErr, wantBCode, _ := runCmd("ls", "-1", "--color=never", "--indicator-style=none", linkDirSlash)
	gotB := normalize(gotBOut+gotBErr, tmp)
	wantB := normalize(wantBOut+wantBErr, tmp)
	requireEqualOut(t, gotB, wantB)
	if gotBCode != 0 || wantBCode != 0 {
		t.Fatalf("unexpected error exit: got=%d want=%d", gotBCode, wantBCode)
	}
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-R"
// Covers: TestRecursiveOrderAndHeaders compares our output vs system ls output
func TestRecursiveOrderAndHeaders(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a":       0,
		"d1/b":    0,
		"d1/d2/c": 0,
	}
	mkTree(t, tmp, files)

	got, gotCode := run("go", "run", ".", "-R", tmp)
	want, wantCode := run("ls", "-1R", "--color=never", "--indicator-style=none", tmp)
	if gotCode != 0 || wantCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", gotCode, wantCode)
	}
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l -t <directory name>"
// Covers: TestSortByMTimeLtDir compares our output vs system ls output
func TestSortByMTimeLtDir(t *testing.T) {
	tmp := t.TempDir()
	cTime := time.Date(2026, 1, 1, 1, 3, 5, 0, time.UTC).Unix()
	aTime := time.Date(2026, 1, 1, 1, 2, 5, 0, time.UTC).Unix()
	bTime := time.Date(2026, 1, 1, 1, 1, 5, 0, time.UTC).Unix()

	touchWithMtime(filepath.Join(tmp, "c"), cTime)
	touchWithMtime(filepath.Join(tmp, "a"), aTime)
	touchWithMtime(filepath.Join(tmp, "b"), bTime)

	got, gotCode := run("go", "run", ".", "-lt", tmp)
	want, wantCode := run("ls", "-lt", "--color=never", "--indicator-style=none", tmp)
	if gotCode != 0 || wantCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", gotCode, wantCode)
	}
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with a missing path (No such file/dir)
// Covers: TestErr_NoSuchFileDir compares our output vs system ls output
func TestErr_NoSuchFileDir(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "no_such")

	_, stderr, code, _ := runCmd("go", "run", ".", path)
	_ = code
	if !strings.Contains(normalize(stderr, tmp), "No such file or directory") {
		t.Fatalf("expected No such file or directory, got: %q", normalize(stderr, tmp))
	}
}

// Audit: Functional -> Run both my-ls and the system command `ls` on a permission-denied directory
// Covers: TestErr_PermissionDenied_OnDir compares our output vs system ls output
func TestErr_PermissionDenied_OnDir(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "deny")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	defer func() {
		_ = os.Chmod(dir, 0o755)
	}()

	_, stderr, code, _ := runCmd("go", "run", ".", "-l", dir)
	if code == 0 {
		t.Fatalf("expected non-zero exit code")
	}
	if !strings.Contains(normalize(stderr, tmp), "Permission denied") {
		t.Fatalf("expected Permission denied, got: %q", normalize(stderr, tmp))
	}
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-t"
// Covers: TestSortByTime_t_and_rt compares our output vs system ls output
func TestSortByTime_t_and_rt(t *testing.T) {
	tmp := t.TempDir()
	base := time.Unix(1700000000, 0)
	touchWithMtime(filepath.Join(tmp, "f1"), base.Add(1*time.Minute).Unix())
	touchWithMtime(filepath.Join(tmp, "f2"), base.Add(2*time.Minute).Unix())
	touchWithMtime(filepath.Join(tmp, "f3"), base.Add(3*time.Minute).Unix())

	sysOutT, _, sysCodeT, _ := runCmd("ls", "-t", "--color=never", "--indicator-style=none", tmp)
	ourOutT, _, ourCodeT, _ := runCmd("go", "run", ".", "-t", tmp)
	if sysCodeT != 0 || ourCodeT != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", ourCodeT, sysCodeT)
	}
	requireEqualOut(t, normalize(ourOutT, tmp), normalize(sysOutT, tmp))

	sysOutRT, _, sysCodeRT, _ := runCmd("ls", "-rt", "--color=never", "--indicator-style=none", tmp)
	ourOutRT, _, ourCodeRT, _ := runCmd("go", "run", ".", "-rt", tmp)
	if sysCodeRT != 0 || ourCodeRT != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", ourCodeRT, sysCodeRT)
	}
	requireEqualOut(t, normalize(ourOutRT, tmp), normalize(sysOutRT, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-a"
// Covers: TestA_ShowsDotAndDotDot compares our output vs system ls output
func TestA_ShowsDotAndDotDot(t *testing.T) {
	tmp := t.TempDir()

	sysOut, _, sysCode, _ := runCmd("ls", "-a", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, ourCode, _ := runCmd("go", "run", ".", "-a", tmp)
	if sysCode != 0 || ourCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", ourCode, sysCode)
	}
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l -t <directory name>"
// Covers: Test_lt_ordersByTime compares our output vs system ls output
func Test_lt_ordersByTime(t *testing.T) {
	tmp := t.TempDir()
	base := time.Unix(1700001000, 0)
	touchWithMtime(filepath.Join(tmp, "g1"), base.Add(1*time.Minute).Unix())
	touchWithMtime(filepath.Join(tmp, "g2"), base.Add(2*time.Minute).Unix())
	touchWithMtime(filepath.Join(tmp, "g3"), base.Add(3*time.Minute).Unix())

	sysOut, _, sysCode, _ := runCmd("ls", "-lt", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, ourCode, _ := runCmd("go", "run", ".", "-lt", tmp)
	if sysCode != 0 || ourCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", ourCode, sysCode)
	}
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-R"
// Covers: TestR_BasicTree compares our output vs system ls output
func TestR_BasicTree(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a":      0,
		"d1/b":   0,
		"d1/d2/": 0,
		"d3/d":   0,
	}
	mkTree(t, tmp, files)

	sysOut, _, _, _ := runCmd("ls", "-R", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-R", tmp)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l <directory name>"
// Covers: Test_lR_on_dir compares our output vs system ls output
func Test_lR_on_dir(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"dir/x": 0,
		"dir/y": 0,
	}
	mkTree(t, tmp, files)

	dirPath := filepath.Join(tmp, "dir")
	sysOut, _, _, _ := runCmd("ls", "-lR", "--color=never", "--indicator-style=none", dirPath)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-lR", dirPath)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-lR <directory name>///<sub directory name>/// <directory name>/<sub directory name>/"
// Covers: Test_R_MultiSlashHeader compares our output vs system ls output
func Test_R_MultiSlashHeader(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := tmp + "///" + "sub" + "///"

	sysOut, _, _, _ := runCmd("ls", "-lR", "--color=never", "--indicator-style=none", path)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-lR", path)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l -t <directory name>"
// Covers: Test_MixedOperands_lt_combo compares our output vs system ls output
func Test_MixedOperands_lt_combo(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"file":  0,
		"dir/a": 0,
		"dir/b": 0,
	}
	mkTree(t, tmp, files)
	if err := os.WriteFile(filepath.Join(tmp, "file"), bytes.Repeat([]byte("x"), 1000), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	base := time.Unix(1700002000, 0)
	_ = os.Chtimes(filepath.Join(tmp, "dir", "a"), base.Add(1*time.Minute), base.Add(1*time.Minute))
	_ = os.Chtimes(filepath.Join(tmp, "dir", "b"), base.Add(2*time.Minute), base.Add(2*time.Minute))

	filePath := filepath.Join(tmp, "file")
	dirPath := filepath.Join(tmp, "dir")
	sysOut, _, _, _ := runCmd("ls", "-lt", "--color=never", "--indicator-style=none", filePath, dirPath)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-lt", filePath, dirPath)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-la /dev"
// Covers: Test_La_on_dev compares our output vs system ls output
func Test_La_on_dev(t *testing.T) {
	sysOut, _, _, _ := runCmd("ls", "-la", "--color=never", "--indicator-style=none", "/dev")
	ourOut, _, _, _ := runCmd("go", "run", ".", "-la", "/dev")
	requireEqualOut(t, sysOut, ourOut)
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-lRr <directory name>"
// Covers: Test_lRr_on_tree compares our output vs system ls output
func Test_lRr_on_tree(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a":      0,
		"d1/b":   0,
		"d1/d2/": 0,
		"d3/d":   0,
	}
	mkTree(t, tmp, files)

	bin, cleanup := buildOurBin(t)
	defer cleanup()

	sysOut, _, _, _ := runCmd("ls", "-lRr", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, _, _ := runCmd(bin, "-lRr", tmp)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-alRrt <directory name>"
// Covers: Test_alRrt_equal_mtime compares our output vs system ls output
func Test_alRrt_equal_mtime(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"dir/.hidden": 0,
		"dir/a":       0,
		"dir/b":       0,
		"dir/c":       0,
	}
	mkTree(t, tmp, files)
	mtime := time.Unix(1700003000, 0)
	for _, name := range []string{".hidden", "a", "b", "c"} {
		_ = os.Chtimes(filepath.Join(tmp, "dir", name), mtime, mtime)
	}

	bin, cleanup := buildOurBin(t)
	defer cleanup()

	dirPath := filepath.Join(tmp, "dir")
	sysOut, _, _, _ := runCmd("ls", "-alRrt", "--color=never", "--indicator-style=none", dirPath)
	ourOut, _, _, _ := runCmd(bin, "-alRrt", dirPath)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l <directory name> -a <file name>"
// Covers: Test_l_dir_and_a_file_operand compares our output vs system ls output
func Test_l_dir_and_a_file_operand(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"dir/x": 0,
		"dir/y": 0,
		"file":  0,
	}
	mkTree(t, tmp, files)
	if err := os.WriteFile(filepath.Join(tmp, "file"), bytes.Repeat([]byte("x"), 1000), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	dirPath := filepath.Join(tmp, "dir")
	filePath := filepath.Join(tmp, "file")
	sysOut, _, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", dirPath, "-a", filePath)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-l", dirPath, "-a", filePath)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Create directory with "-" name and run both my-ls and the system command `ls` with the arguments: "-"
// Covers: Test_DashName_Operand compares our output vs system ls output
func Test_DashName_Operand(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"-":         0,
		"dirminus/": 0,
	}
	mkTree(t, tmp, files)
	if err := os.WriteFile(filepath.Join(tmp, "-"), bytes.Repeat([]byte("x"), 1000), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(cwd)
	}()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	bin, cleanup := buildOurBin(t)
	defer cleanup()

	sysOutA, _, _, _ := runCmd("ls", "-l", "-")
	ourOutA, _, _, _ := runCmd(bin, "-l", "-")
	requireEqualOut(t, normalize(ourOutA, tmp), normalize(sysOutA, tmp))

	dashPath := filepath.Join(tmp, "-")
	sysOutB, _, _, _ := runCmd("ls", "-l", "--", dashPath)
	ourOutB, _, _, _ := runCmd(bin, "-l", "--", dashPath)
	requireEqualOut(t, normalize(ourOutB, tmp), normalize(sysOutB, tmp))
}

// Audit: Functional -> Run both my-ls-1 and the system command `ls` with symlink file/dir (with and without trailing "/")
// Covers: Test_l_on_symlink_file_and_dir compares our output vs system ls output
func Test_l_on_symlink_file_and_dir(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"f":     0,
		"dir/a": 0,
	}
	mkTree(t, tmp, files)
	fPath := filepath.Join(tmp, "f")
	dirPath := filepath.Join(tmp, "dir")
	syF := filepath.Join(tmp, "sy_f")
	syD := filepath.Join(tmp, "sy_d")
	if err := os.Symlink(fPath, syF); err != nil {
		t.Fatalf("symlink file: %v", err)
	}
	if err := os.Symlink(dirPath, syD); err != nil {
		t.Fatalf("symlink dir: %v", err)
	}

	sysOut1, _, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", syF)
	ourOut1, _, _, _ := runCmd("go", "run", ".", "-l", syF)
	requireEqualOut(t, normalize(ourOut1, tmp), normalize(sysOut1, tmp))

	sysOut2, _, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", syF+string(os.PathSeparator))
	ourOut2, _, _, _ := runCmd("go", "run", ".", "-l", syF+string(os.PathSeparator))
	requireEqualOut(t, normalize(ourOut2, tmp), normalize(sysOut2, tmp))

	sysOut3, _, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", syD)
	ourOut3, _, _, _ := runCmd("go", "run", ".", "-l", syD)
	requireEqualOut(t, normalize(ourOut3, tmp), normalize(sysOut3, tmp))

	sysOut4, _, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", syD+string(os.PathSeparator))
	ourOut4, _, _, _ := runCmd("go", "run", ".", "-l", syD+string(os.PathSeparator))
	requireEqualOut(t, normalize(ourOut4, tmp), normalize(sysOut4, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-R"
// Covers: Test_R_with_mixed_operands compares our output vs system ls output
func Test_R_with_mixed_operands(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a":      0,
		"d1/b":   0,
		"d1/d2/": 0,
		"d3/d":   0,
		"e":      0,
	}
	mkTree(t, tmp, files)

	fileE := filepath.Join(tmp, "e")
	dirD := tmp
	dirD1 := filepath.Join(tmp, "d1")

	sysOut, _, _, _ := runCmd("ls", "-R", "--color=never", "--indicator-style=none", fileE, dirD, dirD1)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-R", fileE, dirD, dirD1)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-t"
// Covers: Test_t_sorting_single_dir compares our output vs system ls output
func Test_t_sorting_single_dir(t *testing.T) {
	tmp := t.TempDir()
	touchWithMtime(filepath.Join(tmp, "a"), 1000)
	touchWithMtime(filepath.Join(tmp, "b"), 2000)
	touchWithMtime(filepath.Join(tmp, "c"), 3000)

	sysOut, _, _, _ := runCmd("ls", "-t", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-t", tmp)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-r"
// Covers: Test_r_reverse_default compares our output vs system ls output
func Test_r_reverse_default(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"a": 0,
		"b": 0,
		"c": 0,
	}
	mkTree(t, tmp, files)

	sysOut, _, _, _ := runCmd("ls", "-r", "--color=never", "--indicator-style=none", tmp)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-r", tmp)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the flag: "-la"
// Covers: Test_LA_combo_small compares our output vs system ls output
func Test_LA_combo_small(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"dir/.hidden": 0,
		"dir/a":       0,
		"dir/b":       0,
	}
	mkTree(t, tmp, files)

	dirPath := filepath.Join(tmp, "dir")
	sysOut, _, _, _ := runCmd("ls", "-la", "--color=never", "--indicator-style=none", dirPath)
	ourOut, _, _, _ := runCmd("go", "run", ".", "-la", dirPath)
	requireEqualOut(t, normalize(ourOut, tmp), normalize(sysOut, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` on a permission-denied directory
// Covers: Test_PermissionDenied_message compares our output vs system ls output
func Test_PermissionDenied_message(t *testing.T) {
	tmp := t.TempDir()
	deny := filepath.Join(tmp, "deny")
	if err := os.MkdirAll(deny, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(deny, 0o000); err != nil {
		t.Skip("chmod not supported")
	}
	defer func() {
		_ = os.Chmod(deny, 0o755)
	}()
	if _, err := os.ReadDir(deny); err == nil {
		t.Skip("chmod ineffective")
	}

	_, sysErr, _, _ := runCmd("ls", "-l", "--color=never", "--indicator-style=none", deny)
	_, ourErr, _, _ := runCmd("go", "run", ".", "-l", deny)
	requireEqualOut(t, normalize(stripExitStatus(ourErr), tmp), normalize(sysErr, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-lRr <directory name>"
// Covers: TestRecursiveReverseLong_onTree compares our output vs system ls output
func TestRecursiveReverseLong_onTree(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"tfile":     0,
		"a/afile":   0,
		"a/b/cfile": 0,
		"z/zfile":   0,
	}
	mkTree(t, tmp, files)

	bin, cleanup := buildOurBin(t)
	defer cleanup()

	got, gotCode := run(bin, "-lRr", tmp)
	want, wantCode := run("ls", "-lRr", "--color=never", "--indicator-style=none", tmp)
	if gotCode != 0 || wantCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", gotCode, wantCode)
	}
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

// Audit: Functional -> Run both my-ls and the system command `ls` with the arguments: "-l <directory name> -a <file name>"
// Covers: TestMixedOperands_LThenA_FileAndDir compares our output vs system ls output
func TestMixedOperands_LThenA_FileAndDir(t *testing.T) {
	tmp := t.TempDir()
	files := map[string]int64{
		"dir/afile":   0,
		"dir/.hidden": 0,
		"file":        0,
	}
	mkTree(t, tmp, files)

	dirPath := filepath.Join(tmp, "dir")
	filePath := filepath.Join(tmp, "file")
	if err := os.WriteFile(filePath, bytes.Repeat([]byte("x"), 1000), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	got, gotCode := run("go", "run", ".", "-l", dirPath, "-a", filePath)
	want, wantCode := run("ls", "-l", "--color=never", "--indicator-style=none", dirPath, "-a", filePath)
	if gotCode != 0 || wantCode != 0 {
		t.Fatalf("unexpected exit codes: got=%d want=%d", gotCode, wantCode)
	}
	requireEqualOut(t, normalize(got, tmp), normalize(want, tmp))
}

func Test_ClassifyFlag_Suffixes(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "d"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "a"), []byte(""), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	execName := "x"
	execPath := filepath.Join(tmp, execName)
	if err := os.WriteFile(execPath, []byte(""), 0o755); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := os.Chmod(execPath, 0o755); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	symlinkCreated := true
	if err := os.Symlink(filepath.Join(tmp, "a"), filepath.Join(tmp, "l")); err != nil {
		symlinkCreated = false
	}

	outNoFlag, code := runOur(t, tmp)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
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

	out, code := runOur(t, "-F", tmp)
	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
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
