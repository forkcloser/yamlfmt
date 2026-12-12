// What an exclude makes of a path found in the other form.

package yamlfmt_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// TestContractDoublestarExcludeMeetsEitherFormOutside: an exclude meets a
// file found outside the working directory whichever of the two forms the
// include and the exclude are each written in: a relative exclude is
// matched against the path from the working directory, ".." and all.
func TestContractDoublestarExcludeMeetsEitherFormOutside(t *testing.T) {
	root := t.TempDir()
	other := filepath.Join(root, "other")

	for _, dir := range []string{filepath.Join(root, "cwd"), filepath.Join(other, "z")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"keep.yaml", "skip.yaml"} {
		if err := os.WriteFile(filepath.Join(other, "z", name), []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(filepath.Join(root, "cwd"))

	absolute := filepath.Join(other, "**", "*.yaml")
	relative := filepath.Join("..", "other", "**", "*.yaml")
	want := []string{"other/z/keep.yaml"}

	for _, c := range []struct{ name, include, exclude string }{
		{"absolute include, relative exclude", absolute, filepath.Join("..", "other", "z", "skip.yaml")},
		{"absolute include, relative pattern", absolute, filepath.Join("..", "other", "**", "skip.yaml")},
		{"relative include, relative exclude", relative, filepath.Join("..", "other", "z", "skip.yaml")},
		{"relative include, absolute exclude", relative, filepath.Join(other, "z", "skip.yaml")},
		{"absolute include, absolute exclude", absolute, filepath.Join(other, "z", "skip.yaml")},
	} {
		collector := &yamlfmt.DoublestarCollector{Include: []string{c.include}, Exclude: []string{c.exclude}}

		if got := under(t, root, collector); !slices.Equal(got, want) {
			t.Errorf("%s: collected %v, want %v", c.name, got, want)
		}
	}
}
