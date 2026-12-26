package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(t *testing.T) {
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, _ = os.Open(os.DevNull)
	os.Stderr, _ = os.Open(os.DevNull)
	defer func() {
		exit = os.Exit
		os.Stdout = stdout
		os.Stderr = stderr
	}()
	exit = func(code int) {
		panic(code)
	}

	cases := []struct {
		args string
		code int
	}{
		{args: "", code: 3},            // stdin: no match found
		{args: "-h", code: 0},          // help
		{args: "FILE1 FILE2", code: 1}, // want only 1 non-flag arg
		{args: "-x", code: 3},          // stdin: no match found
	}

	for _, tc := range cases {
		os.Args = append([]string{"pigeon"}, strings.Fields(tc.args)...)

		got := runMainRecover()
		if got != tc.code {
			t.Errorf("%q: want code %d, got %d", tc.args, tc.code, got)
		}
	}
}

func runMainRecover() (code int) {
	defer func() {
		if e := recover(); e != nil {
			if i, ok := e.(int); ok {
				code = i
				return
			}
			panic(e)
		}
	}()
	main()
	return 0
}

func TestMainUTF8BOM(t *testing.T) {
	stdout, stderr, args := os.Stdout, os.Stderr, os.Args
	os.Stdout, _ = os.Open(os.DevNull)
	os.Stderr, _ = os.Open(os.DevNull)
	defer func() {
		exit = os.Exit
		os.Stdout = stdout
		os.Stderr = stderr
		os.Args = args
	}()
	exit = func(code int) {
		panic(code)
	}

	const grammar = "Start = \"a\" EOF\nEOF = !.\n"
	for name, content := range map[string]string{
		"no BOM":   grammar,
		"with BOM": "\xef\xbb\xbf" + grammar,
	} {
		fname := filepath.Join(t.TempDir(), "g.peg")
		if err := os.WriteFile(fname, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		os.Args = []string{"pigeon", "-x", fname}
		if got := runMainRecover(); got != 0 {
			t.Errorf("%s: want exit code 0, got %d", name, got)
		}
	}
}

func TestSkipBOM(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"ab", "ab"}, // shorter than a BOM
		{"abcd", "abcd"},
		{bom, ""},
		{bom + "abcd", "abcd"},
		{"abcd" + bom, "abcd" + bom}, // only a leading BOM is removed
	} {
		got, err := io.ReadAll(skipBOM(strings.NewReader(tc.in)))
		if err != nil {
			t.Errorf("%q: unexpected error: %v", tc.in, err)
		}
		if string(got) != tc.want {
			t.Errorf("%q: want %q, got %q", tc.in, tc.want, got)
		}
	}
}
