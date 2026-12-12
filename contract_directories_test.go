// What the collectors make of the directories of a tree.

package yamlfmt_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// under is what the collector returns, as slash paths from root, sorted.
func under(t *testing.T, root string, collector yamlfmt.PathCollector) []string {
	t.Helper()

	paths, err := collector.CollectPaths()
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(paths))

	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}

		rel, err := filepath.Rel(root, abs)
		if err != nil {
			t.Fatal(err)
		}

		names = append(names, filepath.ToSlash(rel))
	}

	slices.Sort(names)

	return names
}

// TestContractCollectorsYieldFilesNotDirectories: a pattern yields the
// files it matches and none of the directories, neither one named as YAML
// nor the one a pattern ending in ** starts from: a directory is not read,
// and returning one fails the run. Nor does a directory named as YAML come
// out of a directory given to the standard mode. A path with no wildcard is
// a path given by name, and is returned whatever it is.
func TestContractCollectorsYieldFilesNotDirectories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	all := []string{"a.yaml", "dir.yaml/c.yaml", "sub/b.yaml"}

	for _, file := range all {
		path := filepath.Join(root, filepath.FromSlash(file))

		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	patterns := map[string][]string{
		"**/*.yaml":   all,
		"**":          all,
		"*.yaml":      {"a.yaml"},
		"*":           {"a.yaml"},
		"sub/**":      {"sub/b.yaml"},
		"dir.yaml/**": {"dir.yaml/c.yaml"},
		"dir.yaml":    {"dir.yaml"},
	}

	for pattern, want := range patterns {
		collector := &yamlfmt.DoublestarCollector{Include: []string{filepath.Join(root, filepath.FromSlash(pattern))}}

		if got := under(t, root, collector); !slices.Equal(got, want) {
			t.Errorf("doublestar %s: collected %v, want %v", pattern, got, want)
		}
	}

	standard := &yamlfmt.FilepathCollector{Include: []string{root}, Extensions: []string{"yaml"}}

	if got := under(t, root, standard); !slices.Equal(got, all) {
		t.Errorf("standard, the directory: collected %v, want %v", got, all)
	}
}
