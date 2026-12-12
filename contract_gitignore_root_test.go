// Where the patterns of gitignore_excludes apply.

package yamlfmt_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// TestContractGitignoreAppliesUnderItsDirectory: the patterns of a
// gitignore apply to the paths under its directory and to no other, as in
// git: a path outside it is kept, whatever its elements match. A name that
// starts with two dots is a name under the directory, and is matched as
// one. Both hold for a path given relative or absolute.
func TestContractGitignoreAppliesUnderItsDirectory(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")

	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("build/\n/..cfg/\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Chdir(repo)

	var (
		outside  = filepath.Join("..", "other", "build", "o.yaml")
		built    = filepath.Join("build", "i.yaml")
		dotted   = filepath.Join("..cfg", "k.yaml")
		absolute = func(paths ...string) []string {
			out := make([]string, 0, len(paths))
			for _, path := range paths {
				out = append(out, filepath.Join(repo, path))
			}

			return out
		}
	)

	for name, c := range map[string]struct{ paths, want []string }{
		"relative": {[]string{outside, built, dotted, "keep.yaml"}, []string{outside, "keep.yaml"}},
		"absolute": {absolute(outside, built, dotted, "keep.yaml"), absolute(outside, "keep.yaml")},
	} {
		got, err := yamlfmt.ExcludeWithGitignore(".gitignore", c.paths)
		if err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(got, c.want) {
			t.Errorf("%s: kept %v, want %v", name, got, c.want)
		}
	}
}
