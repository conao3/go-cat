package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func writeFixture(t *testing.T, dir, name, data string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runWithInput(args []string, input string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunCopiesBytes(t *testing.T) {
	dir := t.TempDir()
	firstData := "first\r\n\x00\xff"
	secondData := "\nsecond"
	stdin := "\nstdin\x00"
	first := writeFixture(t, dir, "first", firstData)
	second := writeFixture(t, dir, "second", secondData)
	empty := writeFixture(t, dir, "empty", "")

	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"default stdin", nil, stdin},
		{"legacy short flag", []string{"-i", first}, firstData},
		{"legacy long flag", []string{"--input=" + second}, secondData},
		{"legacy stdin", []string{"-i", "-"}, stdin},
		{"legacy empty input", []string{"--input="}, stdin},
		{"single positional file", []string{first}, firstData},
		{"empty file", []string{empty}, ""},
		{"ordered files and repeated stdin", []string{first, "-", empty, second, "-"}, firstData + stdin + secondData},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, got, stderr := runWithInput(tc.args, stdin)
			if code != 0 || got != tc.want || stderr != "" {
				t.Fatalf("got status %d, stdout %q, stderr %q; want status 0 and stdout %q", code, got, stderr, tc.want)
			}
		})
	}
}

func TestRunFilenameStartingWithDash(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "-n", "literal")
	writeFixture(t, dir, "-", "literal dash")
	t.Chdir(dir)

	code, stdout, stderr := runWithInput([]string{"--", "-n", "./-"}, "stdin")
	if code != 0 || stdout != "literalliteral dash" || stderr != "" {
		t.Fatalf("got status %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestRunNumber(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 70_000)
	first := writeFixture(t, dir, "first", "\r\n"+long)
	empty := writeFixture(t, dir, "empty", "")
	last := writeFixture(t, dir, "last", "\nfinal\r")
	want := "     1\t\r\n     2\t" + long + "tail\n     3\t\n     4\tfinal\r"
	code, stdout, stderr := runWithInput([]string{"--number", first, empty, "-", last}, "tail\n")
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("got status %d, stdout matches = %t (length %d, want %d), stderr %q", code, stdout == want, len(stdout), len(want), stderr)
	}

	code, stdout, stderr = runWithInput([]string{"-n"}, "")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("numbering empty input: got status %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	code, stdout, stderr = runWithInput([]string{"-n", "-i", "-"}, "last")
	if code != 0 || stdout != "     1\tlast" || stderr != "" {
		t.Fatalf("numbering legacy input: got status %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestRunHelpAndUsageErrors(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		code, stdout, stderr := runWithInput([]string{arg}, "unused")
		if code != 0 || !strings.Contains(stdout, "[FILE...]") || !strings.Contains(stdout, "--number") || stderr != "" {
			t.Fatalf("%s: got status %d, stdout %q, stderr %q", arg, code, stdout, stderr)
		}
	}

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--unknown"}, "unknown"},
		{[]string{"-i"}, "argument"},
		{[]string{"-i", "-", "-"}, "not both"},
	} {
		code, stdout, stderr := runWithInput(tc.args, "unused")
		if code != 1 || stdout != "" || strings.Count(stderr, "go-cat:") != 1 || !strings.Contains(stderr, tc.want) {
			t.Fatalf("%v: got status %d, stdout %q, stderr %q", tc.args, code, stdout, stderr)
		}
	}
}

func TestRunContinuesAfterInputFailure(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")
	last := writeFixture(t, dir, "last", "last")
	var stdout, stderr bytes.Buffer
	stdin := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(errors.New("input failure")))
	code := run([]string{missing, "-", last}, stdin, &stdout, &stderr)
	if code != 1 || stdout.String() != "partiallast" {
		t.Fatalf("got status %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
	if !strings.Contains(stderr.String(), missing) || !strings.Contains(stderr.String(), "read standard input: input failure") {
		t.Fatalf("missing diagnostic(s): %s", &stderr)
	}
}

func TestRunDoesNotTreatEmptyOperandAsStdin(t *testing.T) {
	code, stdout, stderr := runWithInput([]string{""}, "unused")
	if code != 1 || stdout != "" || stderr == "" {
		t.Fatalf("got status %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) {
	return f(p)
}

func TestRunStopsAfterOutputFailure(t *testing.T) {
	first := writeFixture(t, t.TempDir(), "first", "one\n")
	for _, tc := range []struct {
		name     string
		options  []string
		failCall int
		err      error
		want     string
	}{
		{"raw error", nil, 1, errors.New("output failure"), "output failure"},
		{"number prefix short write", []string{"-n"}, 1, nil, "short write"},
		{"number content error", []string{"-n"}, 2, errors.New("output failure"), "output failure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			calls := 0
			out := writerFunc(func(p []byte) (int, error) {
				calls++
				if calls >= tc.failCall {
					return len(p) - 1, tc.err
				}
				return len(p), nil
			})
			stdin := iotest.ErrReader(errors.New("should not read later input"))
			args := append(append([]string{}, tc.options...), first, "-")
			code := run(args, stdin, out, &stderr)
			want := "go-cat: write standard output: " + tc.want + "\n"
			if code != 1 || calls != tc.failCall || stderr.String() != want {
				t.Fatalf("got status %d, %d write calls, stderr %q; want status 1, %d write calls and %q", code, calls, &stderr, tc.failCall, want)
			}
		})
	}
}

func TestNewReaderOpensFile(t *testing.T) {
	path := writeFixture(t, t.TempDir(), "input", "example")
	r, err := NewReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil || string(data) != "example" {
		t.Fatalf("read %q, %v", data, err)
	}
}

func TestNewReaderStdinCloseIsNoop(t *testing.T) {
	path := writeFixture(t, t.TempDir(), "input", "example")
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	originalStdin := os.Stdin
	os.Stdin = file
	t.Cleanup(func() {
		os.Stdin = originalStdin
		file.Close()
	})

	for _, path := range []string{"", "-"} {
		r, err := NewReader(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
	data, err := io.ReadAll(file)
	if err != nil || string(data) != "example" {
		t.Fatalf("read %q, %v", data, err)
	}
}

func TestRunReportsHelpWriteFailure(t *testing.T) {
	var stderr bytes.Buffer
	out := writerFunc(func([]byte) (int, error) { return 0, nil })
	code := run([]string{"--help"}, strings.NewReader("unused"), out, &stderr)
	if code != 1 || stderr.String() != "go-cat: write standard output: short write\n" {
		t.Fatalf("got status %d and stderr %q", code, &stderr)
	}
}
