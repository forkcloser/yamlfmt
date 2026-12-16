// What a gitignore pattern is read as, in a pattern file and in a gitignore.

package yamlfmt_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/forkcloser/yamlfmt"
)

// tree is a tree of files of one line each.
func tree(paths ...string) fstest.MapFS {
	files := fstest.MapFS{}
	for _, path := range paths {
		files[path] = &fstest.MapFile{Data: []byte("a: 1\n")}
	}

	return files
}

// TestContractPatternFileIsGitignore: a pattern of a pattern file is a
// gitignore pattern, not an expression: a byte that is no wildcard is
// itself, a line is never dropped for what it holds, and a pattern with a
// slash in its middle starts at the working directory.
func TestContractPatternFileIsGitignore(t *testing.T) {
	t.Parallel()

	files := tree("a+b.yaml", "ab.yaml", "v(1).yaml", "v(1.yaml", "a$b.yaml", "t/x.yaml", "u/t/x.yaml")

	for patterns, want := range map[string][]string{
		"a+b.yaml\n":            {"a+b.yaml"},
		"v(1).yaml\n":           {"v(1).yaml"},
		"a$b.yaml\n":            {"a$b.yaml"},
		"a?b.yaml\n":            {"a$b.yaml", "a+b.yaml"},
		"*.yaml\n!v(1.yaml\n":   {"a$b.yaml", "a+b.yaml", "ab.yaml", "t/x.yaml", "u/t/x.yaml", "v(1).yaml"},
		"t/x.yaml\n":            {"t/x.yaml"},
		"x.yaml\n":              {"t/x.yaml", "u/t/x.yaml"},
		"**/t/x.yaml\n":         {"t/x.yaml", "u/t/x.yaml"},
		"/*.yaml\n":             {"a$b.yaml", "a+b.yaml", "ab.yaml", "v(1).yaml", "v(1.yaml"},
		"[a-u]/**\n":            {"t/x.yaml", "u/t/x.yaml"},
		"\xef\xbb\xbfab.yaml\r": {"ab.yaml"},
	} {
		got, err := yamlfmt.NewPatternFileCollectorFS(strings.NewReader(patterns), files).CollectPaths()
		if err != nil {
			t.Fatalf("%q: %v", patterns, err)
		}

		slices.Sort(got)

		if !slices.Equal(got, want) {
			t.Errorf("%q collects %v, want %v", patterns, got, want)
		}
	}
}

// TestContractPatternFileLastPatternDecides: a pattern holds for all that
// is under a directory it matches, and the last pattern to match a file or
// a directory above it decides for the file, a negation or not.
func TestContractPatternFileLastPatternDecides(t *testing.T) {
	t.Parallel()

	files := tree("a.yaml", "d/b.yaml", "d/c.json", "d/e/f.yaml", "g/d/h.yaml")

	for patterns, want := range map[string][]string{
		"d/\n":                         {"d/b.yaml", "d/c.json", "d/e/f.yaml", "g/d/h.yaml"},
		"/d/\n":                        {"d/b.yaml", "d/c.json", "d/e/f.yaml"},
		"d\n!e\n":                      {"d/b.yaml", "d/c.json", "g/d/h.yaml"},
		"*.yaml\n!d/\n":                {"a.yaml"},
		"*.yaml\n!/d/\n":               {"a.yaml", "g/d/h.yaml"},
		"!d/\n*.yaml\n":                {"a.yaml", "d/b.yaml", "d/e/f.yaml", "g/d/h.yaml"},
		"*.yaml\n!d/\nf.yaml\n":        {"a.yaml", "d/e/f.yaml"},
		"*.yaml\n!d/\n/d/e/\n":         {"a.yaml", "d/e/f.yaml"},
		"*.yaml\n!d/\nd/e/\n!f.yaml\n": {"a.yaml"},
		"*\n!*.yaml\n":                 {"d/c.json"},
		"!*.yaml\n":                    nil,
		"":                             nil,
	} {
		got, err := yamlfmt.NewPatternFileCollectorFS(strings.NewReader(patterns), files).CollectPaths()
		if err != nil {
			t.Fatalf("%q: %v", patterns, err)
		}

		slices.Sort(got)

		if !slices.Equal(got, want) {
			t.Errorf("%q collects %v, want %v", patterns, got, want)
		}
	}
}

// closed is a tree with one directory that cannot be read.
type closed struct {
	fs.FS

	directory string
}

var errClosed = errors.New("a directory that cannot be read")

func (c closed) Open(name string) (fs.File, error) {
	if name == c.directory {
		return nil, &fs.PathError{Op: "open", Path: name, Err: errClosed}
	}

	return c.FS.Open(name)
}

// TestContractPatternFileLeavesANegatedDirectoryUnread: a directory under
// which nothing can be collected, a negation with no pattern after it that
// collects, is not read; one a later pattern may collect from is.
func TestContractPatternFileLeavesANegatedDirectoryUnread(t *testing.T) {
	t.Parallel()

	files := closed{tree("a.yaml", "vendor/b.yaml"), "vendor"}

	for _, patterns := range []string{"*.yaml\n!vendor/\n", "*.yaml\n!vendor/\n!c.yaml\n", "*.yaml\n!*/\n"} {
		got, err := yamlfmt.NewPatternFileCollectorFS(strings.NewReader(patterns), files).CollectPaths()
		if err != nil || !slices.Equal(got, []string{"a.yaml"}) {
			t.Errorf("%q collects %v with the error %v, want a.yaml and none", patterns, got, err)
		}
	}

	for _, patterns := range []string{"*.yaml\n", "!vendor/\n*.yaml\n", "*.yaml\n!vendor/\nb.yaml\n"} {
		got, err := yamlfmt.NewPatternFileCollectorFS(strings.NewReader(patterns), files).CollectPaths()
		if !errors.Is(err, errClosed) {
			t.Errorf("%q collects %v with the error %v, want that of the directory", patterns, got, err)
		}
	}
}

// TestContractPatternFilesAreEachAFile: with several pattern files, each
// is read as a file, whatever its first bytes and its last, and their
// patterns apply in the order of the files.
func TestContractPatternFilesAreEachAFile(t *testing.T) {
	dir := t.TempDir()

	for name, data := range map[string]string{
		"first.patterns":  "*.yaml",
		"second.patterns": "\xef\xbb\xbf!b.yaml\r\n",
		"a.yaml":          "a: 1\n",
		"b.yaml":          "b: 1\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(dir)

	for want, files := range map[string][]string{
		"a.yaml":        {"first.patterns", "second.patterns"},
		"a.yaml b.yaml": {"second.patterns", "first.patterns"},
	} {
		collector, err := yamlfmt.NewPatternFileCollector(files...)
		if err != nil {
			t.Fatal(err)
		}

		got, err := collector.CollectPaths()
		if err != nil {
			t.Fatal(err)
		}

		slices.Sort(got)

		if strings.Join(got, " ") != want {
			t.Errorf("%v collect %v, want %s", files, got, want)
		}
	}

	if collector, err := yamlfmt.NewPatternFileCollector("first.patterns", "missing.patterns"); err == nil {
		t.Errorf("a pattern file that is not there gives the collector %v, want an error", collector)
	}
}

// TestContractGitignoreExcludesWhatGitIgnores: gitignore_excludes drops
// the files git ignores by the gitignore, and no other: a byte that is no
// wildcard is itself, a pattern with a slash in its middle starts at the
// gitignore's directory, and under an ignored directory no pattern brings
// a file back.
func TestContractGitignoreExcludesWhatGitIgnores(t *testing.T) {
	t.Parallel()

	var (
		repo      = t.TempDir()
		gitignore = filepath.Join(repo, ".gitignore")
		under     = func(paths ...string) []string {
			out := make([]string, 0, len(paths))
			for _, path := range paths {
				out = append(out, filepath.Join(repo, filepath.FromSlash(path)))
			}

			return out
		}
	)

	for patterns, c := range map[string]struct{ paths, want []string }{
		"lost+found/\n":           {[]string{"lost+found/l.yaml", "lostfound/l.yaml", "lost+found"}, []string{"lostfound/l.yaml", "lost+found"}},
		"config/s.yaml\n":         {[]string{"config/s.yaml", "other/config/s.yaml"}, []string{"other/config/s.yaml"}},
		"v(1).yaml\na$b.yaml\n":   {[]string{"v(1).yaml", "a$b.yaml", "v1.yaml"}, []string{"v1.yaml"}},
		"*.yaml\n!keep.yaml\n":    {[]string{"a.yaml", "keep.yaml", "sub/keep.yaml"}, []string{"keep.yaml", "sub/keep.yaml"}},
		"out/\n!out/keep.yaml\n":  {[]string{"out/keep.yaml", "keep.yaml"}, []string{"keep.yaml"}},
		"out/*\n!out/keep.yaml\n": {[]string{"out/keep.yaml", "out/a.yaml"}, []string{"out/keep.yaml"}},
		"a.yaml\r\n\n# b.yaml\n":  {[]string{"a.yaml", "b.yaml"}, []string{"b.yaml"}},
		"A.yaml\n":                {[]string{"a.yaml", "A.yaml"}, []string{"a.yaml"}},
	} {
		if err := os.WriteFile(gitignore, []byte(patterns), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := yamlfmt.ExcludeWithGitignore(gitignore, under(c.paths...))
		if err != nil {
			t.Fatalf("%q: %v", patterns, err)
		}

		if want := under(c.want...); !slices.Equal(got, want) {
			t.Errorf("%q keeps %v of %v, want %v", patterns, got, c.paths, want)
		}
	}

	if got, err := yamlfmt.ExcludeWithGitignore(repo, under("a.yaml")); err == nil {
		t.Errorf("a gitignore that is a directory keeps %v, want an error", got)
	}
}
