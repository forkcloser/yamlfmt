package main_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestContractErrorsAreReportedInPathOrder: what a run reports of several
// files is in the order of their paths, the same on every run. A report
// whose order changes cannot be compared with the one before.
func TestContractErrorsAreReportedInPathOrder(t *testing.T) {
	t.Parallel()

	files := map[string]string{}
	for i := range 40 {
		files[fmt.Sprintf("d%d/f%02d.yaml", i%3, i)] = "a: [\n"
	}

	dir := tree(t, files)

	for range 4 {
		code, _, stderr := run(t, dir, "", "-lint", ".")
		if code != 1 {
			t.Fatalf("exit %d: %s", code, stderr)
		}

		var named []string

		for line := range strings.SplitSeq(stderr, "\n") {
			if name, _, found := strings.Cut(line, ".yaml: "); found {
				named = append(named, name)
			}
		}

		if len(named) != len(files) {
			t.Fatalf("%d files named, want %d, in: %s", len(named), len(files), stderr)
		}

		if !slices.IsSorted(named) {
			t.Fatalf("the files are not named in path order: %v", named)
		}
	}
}
