package sseparse_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestModuleStaysZeroDependency guards sseparse's reason to exist as its own
// module: NO third-party requires. Consumers adopt sseparse precisely so
// go-sse, go-branded-id, and go-error-family stay out of their module graph
// (private-repo hermetic builds re-hash every module in the graph); ssetest
// re-exports this package for consumers who DO want the HTTP helpers. If this
// test fails, someone added a require — either vendor the logic inline, move
// it behind an interface, or relocate it to ssetest.
func TestModuleStaysZeroDependency(t *testing.T) {
	t.Parallel()

	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	for line := range strings.SplitSeq(string(goMod), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "//") || strings.HasPrefix(line, "module ") {
			continue
		}

		if strings.Contains(line, "=>") { // replace directives fail separately
			t.Errorf("zero-dependency module must not carry replace directives: %q", line)
		}

		if !strings.Contains(line, "github.com/") && !strings.Contains(line, "golang.org/") {
			continue
		}

		t.Errorf("go.mod requires a third-party module (%q) — sseparse must stay "+
			"dependency-free; see the test comment for alternatives", line)
	}
}

// TestPackageSurfaceStaysTestingFree guards the production-consumer contract
// (issue #26): importing the parser must not link `testing` into a binary.
// Every non-test .go file in the module outside the assert subpackage must be
// free of a testing import — the TB-taking helpers all live in
// [github.com/larsartmann/go-sse/sseparse/assert], whose whole surface takes
// testing.TB by design.
func TestPackageSurfaceStaysTestingFree(t *testing.T) {
	t.Parallel()

	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if entry.Name() == "assert" || entry.Name() == "testdata" {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.Contains(string(content), `"testing"`) {
			t.Errorf("%s imports \"testing\" — the parser surface must stay "+
				"testing-free; move the helper to sseparse/assert", path)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk sseparse package: %v", err)
	}
}
