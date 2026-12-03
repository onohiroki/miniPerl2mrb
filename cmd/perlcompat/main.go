// Command perlcompat runs the miniPerl differential test corpus.
//
// A test is a directory containing main.pl. Positive tests have stdout.txt
// (and optionally exit.txt) as golden output produced by system Perl.
// Negative tests have error.txt and are only checked when -miniperl is set.
//
// The same main.pl is run by system Perl and, when available, by miniPerl.
// System Perl is run with testdata/stublib and testdata/perlshim on the module
// path, plus the DataDumperLoad shim. miniPerl is run with testdata/stublib
// only: its Data::Dumper::Load is built in.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type testCase struct {
	name     string
	dir      string
	negative bool
}

func main() {
	var (
		root      = flag.String("root", "testdata/minip", "test corpus root")
		stubLib   = flag.String("stublib", "testdata/stublib", "external module stubs")
		perlShim  = flag.String("perlshim", "testdata/perlshim", "system Perl only shims")
		perl      = flag.String("perl", "perl", "system Perl executable")
		miniperl  = flag.String("miniperl", "", "miniPerl executable (optional)")
		update    = flag.Bool("update", false, "regenerate stdout.txt/exit.txt with system Perl")
		filter    = flag.String("run", "", "only run tests whose name matches this regexp")
		list      = flag.Bool("list", false, "list tests and exit")
		verbose   = flag.Bool("v", false, "print each test result")
		timeout   = flag.Duration("timeout", 30*time.Second, "per-test timeout")
		keepGoing = flag.Bool("keep-going", false, "continue after a failure")
	)
	flag.Parse()

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fatal(err)
	}
	absStub, err := filepath.Abs(*stubLib)
	if err != nil {
		fatal(err)
	}
	absShim, err := filepath.Abs(*perlShim)
	if err != nil {
		fatal(err)
	}

	tests, err := discover(absRoot)
	if err != nil {
		fatal(err)
	}
	if len(tests) == 0 {
		fatal(fmt.Errorf("no tests found under %s", absRoot))
	}

	var re *regexp.Regexp
	if *filter != "" {
		re, err = regexp.Compile(*filter)
		if err != nil {
			fatal(fmt.Errorf("invalid -run regexp: %w", err))
		}
	}

	var selected []testCase
	for _, tc := range tests {
		if re != nil && !re.MatchString(tc.name) {
			continue
		}
		selected = append(selected, tc)
	}
	if *miniperl != "" {
		abs, err := filepath.Abs(*miniperl)
		if err != nil {
			fatal(err)
		}
		*miniperl = abs
	}
	if len(selected) == 0 {
		fatal(fmt.Errorf("no tests match %q", *filter))
	}

	if *list {
		for _, tc := range selected {
			kind := "positive"
			if tc.negative {
				kind = "negative"
			}
			fmt.Printf("%s\t%s\n", kind, tc.name)
		}
		return
	}

	ctx := context.Background()

	passed, failed, skipped := 0, 0, 0
	var failures []string

	for _, tc := range selected {
		if tc.negative {
			if *miniperl == "" {
				skipped++
				if *verbose {
					fmt.Printf("SKIP %s (negative; no -miniperl)\n", tc.name)
				}
				continue
			}
			testCtx, cancel := context.WithTimeout(ctx, *timeout)
			ok, detail := runNegative(testCtx, tc, *miniperl, absStub)
			cancel()
			if ok {
				passed++
				if *verbose {
					fmt.Printf("PASS %s\n", tc.name)
				}
			} else {
				failed++
				failures = append(failures, tc.name)
				fmt.Printf("FAIL %s\n%s\n", tc.name, detail)
				if !*keepGoing {
					break
				}
			}
			continue
		}

		if *update {
			testCtx, cancel := context.WithTimeout(ctx, *timeout)
			ok, detail := updateGolden(testCtx, tc, *perl, absStub, absShim)
			cancel()
			if ok {
				passed++
				if *verbose {
					fmt.Printf("UPDATE %s\n", tc.name)
				}
			} else {
				failed++
				failures = append(failures, tc.name)
				fmt.Printf("FAIL %s\n%s\n", tc.name, detail)
				if !*keepGoing {
					break
				}
			}
			continue
		}

		testCtx, cancel := context.WithTimeout(ctx, *timeout)
		ok, detail := runPositive(testCtx, tc, *perl, *miniperl, absStub, absShim)
		cancel()
		if ok {
			passed++
			if *verbose {
				fmt.Printf("PASS %s\n", tc.name)
			}
		} else {
			failed++
			failures = append(failures, tc.name)
			fmt.Printf("FAIL %s\n%s\n", tc.name, detail)
			if !*keepGoing {
				break
			}
		}
	}

	fmt.Printf("\n%d passed, %d failed, %d skipped\n", passed, failed, skipped)
	if failed > 0 {
		sort.Strings(failures)
		fmt.Printf("failed: %s\n", strings.Join(failures, ", "))
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "perlcompat:", err)
	os.Exit(2)
}

func discover(root string) ([]testCase, error) {
	var tests []testCase
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if _, err := os.Stat(filepath.Join(path, "main.pl")); err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		_, negErr := os.Stat(filepath.Join(path, "error.txt"))
		tests = append(tests, testCase{
			name:     filepath.ToSlash(rel),
			dir:      path,
			negative: negErr == nil,
		})
		return filepath.SkipDir
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(tests, func(i, j int) bool { return tests[i].name < tests[j].name })
	return tests, nil
}

func runPositive(ctx context.Context, tc testCase, perl, miniperl, stubLib, perlShim string) (bool, string) {
	wantStdout, err := os.ReadFile(filepath.Join(tc.dir, "stdout.txt"))
	if err != nil {
		if os.IsNotExist(err) {
			return false, "stdout.txt is missing; run with -update to generate it"
		}
		return false, err.Error()
	}
	wantExit, err := readExit(tc.dir)
	if err != nil {
		return false, err.Error()
	}
	wantStderr, hasStderr, err := readOptional(filepath.Join(tc.dir, "stderr.txt"))
	if err != nil {
		return false, err.Error()
	}

	// Always validate the test against system Perl first.
	perlOut, perlErr, perlCode, err := runCommand(ctx, tc, perl, perlArgs(stubLib, perlShim))
	if err != nil {
		return false, fmt.Sprintf("system perl: %v", err)
	}
	if perlCode != wantExit || !bytes.Equal(perlOut, wantStdout) {
		return false, diffDetail("system Perl vs golden", wantStdout, wantExit, perlOut, perlCode, perlErr)
	}
	if hasStderr && !bytes.Equal(perlErr, wantStderr) {
		return false, diffDetail("system Perl stderr vs golden", wantStderr, 0, perlErr, 0, nil)
	}

	if miniperl == "" {
		return true, ""
	}

	minOut, minErr, minCode, err := runCommand(ctx, tc, miniperl, miniperlArgs(stubLib))
	if err != nil {
		return false, fmt.Sprintf("miniPerl: %v", err)
	}
	if minCode != wantExit || !bytes.Equal(minOut, wantStdout) {
		return false, diffDetail("miniPerl vs golden", wantStdout, wantExit, minOut, minCode, minErr)
	}
	if hasStderr && !bytes.Equal(minErr, wantStderr) {
		return false, diffDetail("miniPerl stderr vs golden", wantStderr, 0, minErr, 0, nil)
	}
	return true, ""
}

func updateGolden(ctx context.Context, tc testCase, perl, stubLib, perlShim string) (bool, string) {
	stderrPath := filepath.Join(tc.dir, "stderr.txt")
	_, compareStderr, err := readOptional(stderrPath)
	if err != nil {
		return false, err.Error()
	}

	out, errOut, code, err := runCommand(ctx, tc, perl, perlArgs(stubLib, perlShim))
	if err != nil {
		return false, fmt.Sprintf("system perl: %v", err)
	}
	if code != 0 && len(bytes.TrimSpace(errOut)) > 0 {
		// A failing Perl program is still allowed if the test declares its
		// exit code; do not refuse to record the golden here.
	}
	if err := os.WriteFile(filepath.Join(tc.dir, "stdout.txt"), out, 0o644); err != nil {
		return false, err.Error()
	}
	if compareStderr {
		if len(errOut) == 0 {
			if err := os.Remove(stderrPath); err != nil && !os.IsNotExist(err) {
				return false, err.Error()
			}
		} else {
			if err := os.WriteFile(stderrPath, errOut, 0o644); err != nil {
				return false, err.Error()
			}
		}
	}
	exitPath := filepath.Join(tc.dir, "exit.txt")
	if code == 0 {
		if err := os.Remove(exitPath); err != nil && !os.IsNotExist(err) {
			return false, err.Error()
		}
	} else {
		if err := os.WriteFile(exitPath, []byte(strconv.Itoa(code)+"\n"), 0o644); err != nil {
			return false, err.Error()
		}
	}
	return true, ""
}

func runNegative(ctx context.Context, tc testCase, miniperl, stubLib string) (bool, string) {
	want, err := os.ReadFile(filepath.Join(tc.dir, "error.txt"))
	if err != nil {
		return false, err.Error()
	}
	text := strings.TrimSpace(string(want))
	if text == "" {
		return false, "error.txt is empty"
	}
	_, errOut, code, err := runCommand(ctx, tc, miniperl, miniperlArgs(stubLib))
	if err != nil {
		return false, fmt.Sprintf("miniPerl: %v", err)
	}
	if code == 0 {
		return false, "expected a compile error, but miniPerl exited 0"
	}
	if !strings.Contains(string(errOut), text) {
		return false, fmt.Sprintf("diagnostic does not contain %q\nstderr:\n%s", text, errOut)
	}
	return true, ""
}

func readExit(dir string) (int, error) {
	data, err := os.ReadFile(filepath.Join(dir, "exit.txt"))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	value := strings.TrimSpace(string(data))
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid exit.txt: %w", err)
	}
	return n, nil
}

func readOptional(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return data, true, nil
}

func perlArgs(stubLib, perlShim string) []string {
	return []string{
		"-I", stubLib,
		"-I", perlShim,
		"-MDataDumperLoad",
	}
}

func miniperlArgs(stubLib string) []string {
	return []string{"-I", stubLib}
}

func runCommand(ctx context.Context, tc testCase, exe string, extra []string) (stdout, stderr []byte, code int, err error) {
	args := append([]string(nil), extra...)
	args = append(args, "main.pl")
	if data, readErr := os.ReadFile(filepath.Join(tc.dir, "args.txt")); readErr == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			args = append(args, line)
		}
	} else if !os.IsNotExist(readErr) {
		return nil, nil, 0, readErr
	}

	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = tc.dir
	cmd.Env = append(os.Environ(),
		"TZ=UTC",
		"LANG=C",
		"LC_ALL=C",
		"PERL_HASH_SEED=0",
	)
	if stdin, readErr := os.ReadFile(filepath.Join(tc.dir, "stdin.txt")); readErr == nil {
		cmd.Stdin = bytes.NewReader(stdin)
	} else if !os.IsNotExist(readErr) {
		return nil, nil, 0, readErr
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, nil, 0, ctx.Err()
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return outBuf.Bytes(), errBuf.Bytes(), exitErr.ExitCode(), nil
		}
		return nil, nil, 0, err
	}
	return outBuf.Bytes(), errBuf.Bytes(), 0, nil
}

func diffDetail(label string, want []byte, wantExit int, got []byte, gotExit int, stderr []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: exit want %d got %d\n", label, wantExit, gotExit)
	if !bytes.Equal(want, got) {
		fmt.Fprintf(&b, "stdout differs:\n%s\n", lineDiff(want, got))
	}
	if len(bytes.TrimSpace(stderr)) > 0 {
		fmt.Fprintf(&b, "stderr:\n%s\n", stderr)
	}
	return b.String()
}

func lineDiff(want, got []byte) string {
	wantLines := strings.Split(strings.TrimSuffix(string(want), "\n"), "\n")
	gotLines := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n")
	var b strings.Builder
	n := len(wantLines)
	if len(gotLines) > n {
		n = len(gotLines)
	}
	shown := 0
	for i := 0; i < n && shown < 40; i++ {
		var w, g string
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if w == g {
			continue
		}
		fmt.Fprintf(&b, "  line %d\n  - %s\n  + %s\n", i+1, w, g)
		shown++
	}
	if shown == 0 {
		return "  (only trailing newline differs)\n"
	}
	return b.String()
}
