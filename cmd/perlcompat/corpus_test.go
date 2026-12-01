package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestCorpusShape verifies the on-disk test corpus without needing miniPerl.
// Every test directory has either golden stdout (positive) or error.txt
// (negative); exit.txt and stderr.txt are optional and well-formed.
func TestCorpusShape(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "minip")
	positives, negatives := 0, 0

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
		name := filepath.ToSlash(rel)

		_, hasError := stat(filepath.Join(path, "error.txt"))
		_, hasStdout := stat(filepath.Join(path, "stdout.txt"))

		if hasError && hasStdout {
			t.Errorf("%s: has both error.txt and stdout.txt", name)
		}
		if !hasError && !hasStdout {
			t.Errorf("%s: has neither error.txt nor stdout.txt", name)
		}

		if hasError {
			negatives++
			data, err := os.ReadFile(filepath.Join(path, "error.txt"))
			if err != nil {
				return err
			}
			if strings.TrimSpace(string(data)) == "" {
				t.Errorf("%s: error.txt is empty", name)
			}
			if hasStdout {
				t.Errorf("%s: negative test must not have stdout.txt", name)
			}
			_, hasExit := stat(filepath.Join(path, "exit.txt"))
			if hasExit {
				t.Errorf("%s: negative test must not have exit.txt", name)
			}
			return filepath.SkipDir
		}

		positives++
		data, err := os.ReadFile(filepath.Join(path, "stdout.txt"))
		if err != nil {
			return err
		}
		if len(data) == 0 {
			t.Errorf("%s: stdout.txt is empty", name)
		}
		if exitData, ok := stat(filepath.Join(path, "exit.txt")); ok {
			value := strings.TrimSpace(exitData)
			if _, err := strconv.Atoi(value); err != nil {
				t.Errorf("%s: invalid exit.txt %q", name, value)
			}
		}
		return filepath.SkipDir
	})
	if err != nil {
		t.Fatal(err)
	}

	if positives < 100 {
		t.Errorf("positive tests = %d, want at least 100", positives)
	}
	if negatives < 20 {
		t.Errorf("negative tests = %d, want at least 20", negatives)
	}
	t.Logf("corpus: %d positive, %d negative", positives, negatives)
}

func stat(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(data), true
}
