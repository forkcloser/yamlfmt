package main_test

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestContractGitignoreExcludesByEveryGitignore: with -gitignore_excludes
// the command leaves alone the files git ignores by the gitignore of any
// directory above them, and formats the others, whether it runs at the top
// of the repository or in a directory under it.
func TestContractGitignoreExcludesByEveryGitignore(t *testing.T) {
	t.Parallel()

	var (
		files = map[string]string{
			".git/HEAD":      "",
			".gitignore":     "x.yaml\n",
			"sub/.gitignore": "y.yaml\n",
			"x.yaml":         messy,
			"y.yaml":         messy,
			"sub/x.yaml":     messy,
			"sub/y.yaml":     messy,
			"sub/z.yaml":     messy,
		}
		formatted = func(dir string) []string {
			var names []string

			for name := range files {
				if filepath.Ext(name) == ".yaml" && read(t, filepath.Join(dir, filepath.FromSlash(name))) == tidy {
					names = append(names, name)
				}
			}

			slices.Sort(names)

			return names
		}
	)

	for from, want := range map[string][]string{
		"":    {"sub/z.yaml", "y.yaml"},
		"sub": {"sub/z.yaml"},
	} {
		dir := tree(t, files)

		if code, _, stderr := run(t, filepath.Join(dir, from), "", "-gitignore_excludes", "."); code != 0 {
			t.Fatalf("from %q: exit %d: %s", from, code, stderr)
		}

		if got := formatted(dir); !slices.Equal(got, want) {
			t.Errorf("from %q: formatted %v, want %v", from, got, want)
		}
	}
}
