//go:build unix

// What the collectors make of the symbolic links of a tree.

package yamlfmt_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// TestContractDoublestarWalksTheTreeNotItsLinks: a pattern descends into
// the directories of a tree, and not into its symbolic links to
// directories, so that what it finds is the files of the tree, each once,
// whatever the links: neither every path that leads to a file through
// links, three to the power of the depth here, nor an error for a link to
// the directory it is in. A link before the pattern's first wildcard is a
// path given by name, and is followed. A link to a file is found as any
// file is, by its own name.
func TestContractDoublestarWalksTheTreeNotItsLinks(t *testing.T) {
	t.Parallel()

	// Seven directories one inside the other, each with a file and two
	// links to the directory inside it: 1093 paths to the seven files.
	const depth = 6

	root := t.TempDir()
	dir := root

	for level := 0; level <= depth; level++ {
		if err := os.WriteFile(filepath.Join(dir, "f.yaml"), []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if level == depth {
			break
		}

		if err := os.Mkdir(filepath.Join(dir, "next"), 0o700); err != nil {
			t.Fatal(err)
		}

		for _, link := range []string{"one", "two"} {
			if err := os.Symlink("next", filepath.Join(dir, link)); err != nil {
				t.Fatal(err)
			}
		}

		dir = filepath.Join(dir, "next")
	}

	collector := &yamlfmt.DoublestarCollector{Include: []string{filepath.Join(root, "**", "*.yaml")}}

	check := func() {
		t.Helper()

		paths, err := collector.CollectPaths()
		if err != nil {
			t.Fatal(err)
		}

		if len(paths) != depth+1 {
			t.Errorf("%d paths for %d files", len(paths), depth+1)
		}

		for _, path := range paths {
			rel := strings.TrimPrefix(path, root)
			if strings.Contains(rel, "one") || strings.Contains(rel, "two") || strings.Contains(rel, "self") {
				t.Errorf("%s is a path through a link", rel)

				break
			}
		}
	}

	check()

	// A link to the directory it is in: paths without end through it.
	if err := os.Symlink(".", filepath.Join(root, "self")); err != nil {
		t.Fatal(err)
	}

	check()

	// The link is named, and the pattern starts after it.
	named, err := (&yamlfmt.DoublestarCollector{Include: []string{filepath.Join(root, "one", "*.yaml")}}).CollectPaths()
	if err != nil {
		t.Fatal(err)
	}

	if len(named) != 1 || named[0] != filepath.Join(root, "one", "f.yaml") {
		t.Errorf("under a link given by name: %v, want its f.yaml", named)
	}

	linked := filepath.Join(root, "linked.yaml")
	if err = os.Symlink("f.yaml", linked); err != nil {
		t.Fatal(err)
	}

	paths, err := collector.CollectPaths()
	if err != nil {
		t.Fatal(err)
	}

	if len(paths) != depth+2 || !slices.Contains(paths, linked) {
		t.Errorf("with a link to a file: %d paths, the link among them: %t; want %d and true",
			len(paths), slices.Contains(paths, linked), depth+2)
	}
}

// TestContractStandardWalksALinkGivenByName: a symbolic link to a directory,
// given by name, is the directory it leads to, and its files are collected
// under the name given, with or without a separator at its end. A link met
// inside the tree is still not followed.
func TestContractStandardWalksALinkGivenByName(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	inner := filepath.Join(root, "real", "inner")

	if err := os.MkdirAll(inner, 0o700); err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{filepath.Join(root, "real", "r.yaml"), filepath.Join(inner, "i.yaml")} {
		if err := os.WriteFile(file, []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for link, target := range map[string]string{
		filepath.Join(root, "linkdir"):           "real",
		filepath.Join(root, "real", "innerlink"): "inner",
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{"linkdir/inner/i.yaml", "linkdir/r.yaml"}

	for _, name := range []string{"linkdir", "linkdir" + string(filepath.Separator)} {
		collector := &yamlfmt.FilepathCollector{
			Include:    []string{root + string(filepath.Separator) + name},
			Extensions: []string{"yaml"},
		}

		if got := under(t, root, collector); !slices.Equal(got, want) {
			t.Errorf("%s: collected %v, want %v", name, got, want)
		}
	}
}
