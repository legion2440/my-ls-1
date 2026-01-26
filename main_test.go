package main

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// setupTestDir creates a temporary directory structure for testing.
func setupTestDir(t *testing.T) {
	t.Helper()
	os.MkdirAll("test_temp/sub", 0755)

	// 1. Create all files
	os.WriteFile("test_temp/a_file.txt", []byte(""), 0644)
	os.WriteFile("test_temp/z_file.txt", []byte(""), 0644)
	os.WriteFile("test_temp/.hidden", []byte(""), 0644)
	os.WriteFile("test_temp/sub/b_file.txt", []byte(""), 0644)

	// 2. Set all times *after* file creation
	timeA := time.Date(2024, 1, 1, 12, 30, 0, 0, time.UTC) // Newest
	timeB := timeA.Add(-1 * time.Hour)                     // Middle
	timeC := timeB.Add(-1 * time.Hour)                     // Oldest

	os.Chtimes("test_temp/a_file.txt", timeA, timeA)
	os.Chtimes("test_temp/.hidden", timeA, timeA)
	os.Chtimes("test_temp/z_file.txt", timeC, timeC)
	os.Chtimes("test_temp/sub", timeB, timeB) // This must be after its contents are modified
}

// captureOutput runs a function and captures its stdout and stderr.
func captureOutput(f func()) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestMain(m *testing.M) {
	// Setup can be done here if it's for all tests in the package
	// but doing it per-test can provide better isolation.
	os.Exit(m.Run())
}

func TestListEntries(t *testing.T) {
	setupTestDir(t)
	defer os.RemoveAll("test_temp")

	testCases := []struct {
		name        string
		flags       *Flags
		path        string
		expectedOut string
	}{
		{
			name:        "no flags",
			flags:       &Flags{},
			path:        "test_temp",
			expectedOut: "a_file.txt\nsub\nz_file.txt\n",
		},
		{
			name:        "-a flag",
			flags:       &Flags{a: true},
			path:        "test_temp",
			expectedOut: ".\n..\n.hidden\na_file.txt\nsub\nz_file.txt\n",
		},
		{
			name:        "-r flag",
			flags:       &Flags{r: true},
			path:        "test_temp",
			expectedOut: "z_file.txt\nsub\na_file.txt\n",
		},
		{
			name:        "-t flag",
			flags:       &Flags{t: true},
			path:        "test_temp",
			expectedOut: "a_file.txt\nsub\nz_file.txt\n", // a_file is newer
		},
		{
			name:        "-tr flags",
			flags:       &Flags{t: true, r: true},
			path:        "test_temp",
			expectedOut: "z_file.txt\nsub\na_file.txt\n", // z_file is older
		},
		{
			name:        "-R flag",
			flags:       &Flags{R: true},
			path:        "test_temp",
			expectedOut: "a_file.txt\nsub\nz_file.txt\n\ntest_temp/sub:\nb_file.txt\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output := captureOutput(func() {
				_ = listEntries(tc.path, tc.flags)
			})
			// Normalize line endings for comparison
			normalizedOut := strings.ReplaceAll(output, "\r\n", "\n")
			if normalizedOut != tc.expectedOut {
				t.Errorf("Output mismatch:\ngot:\n%s\nwant:\n%s", normalizedOut, tc.expectedOut)
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	testCases := []struct {
		name          string
		args          []string
		expectedFlags *Flags
		expectedPaths []string
	}{
		{
			name:          "no arguments",
			args:          []string{},
			expectedFlags: &Flags{},
			expectedPaths: []string{"."},
		},
		{
			name:          "single flag",
			args:          []string{"-l"},
			expectedFlags: &Flags{l: true},
			expectedPaths: []string{"."},
		},
		{
			name:          "combined flags",
			args:          []string{"-Rat"},
			expectedFlags: &Flags{R: true, a: true, t: true},
			expectedPaths: []string{"."},
		},
		{
			name:          "flags and paths",
			args:          []string{"-l", "/tmp", "file.go"},
			expectedFlags: &Flags{l: true},
			expectedPaths: []string{"/tmp", "file.go"},
		},
		{
			name:          "paths only",
			args:          []string{"/tmp", "file.go"},
			expectedFlags: &Flags{},
			expectedPaths: []string{"/tmp", "file.go"},
		},
		{
			name:          "end of options",
			args:          []string{"-l", "--", "-a", "file.go"},
			expectedFlags: &Flags{l: true},
			expectedPaths: []string{"-a", "file.go"},
		},
		{
			name:          "single dash operand",
			args:          []string{"-l", "-"},
			expectedFlags: &Flags{l: true},
			expectedPaths: []string{"-"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			flags, paths := parseArgs(tc.args)

			if !reflect.DeepEqual(flags, tc.expectedFlags) {
				t.Errorf("Flags mismatch: got %+v, want %+v", flags, tc.expectedFlags)
			}
			if !reflect.DeepEqual(paths, tc.expectedPaths) {
				t.Errorf("Paths mismatch: got %v, want %v", paths, tc.expectedPaths)
			}
		})
	}
}
