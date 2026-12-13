// What the collectors make of one file reached under several names.

package yamlfmt_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// TestContractCollectorsReturnAFileOnce: a file reached under several
// names (as written, with "./", as its absolute path, in a directory and
// by name, by a relative and an absolute pattern) is one file, returned
// once, under the name it was first found at. An exclude still takes it
// out.
func TestContractCollectorsReturnAFileOnce(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{"a.yaml", filepath.Join("sub", "b.yaml")} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(root)

	var (
		dotted   = "." + string(filepath.Separator) + "a.yaml"
		absolute = filepath.Join(root, "a.yaml")
		nested   = filepath.Join("sub", "b.yaml")
		extended = []string{"yaml"}
	)

	cases := map[string]struct {
		collector yamlfmt.PathCollector
		want      []string
	}{
		"standard, three names": {
			&yamlfmt.FilepathCollector{Include: []string{"a.yaml", dotted, absolute}, Extensions: extended},
			[]string{"a.yaml"},
		},
		"standard, the absolute name first": {
			&yamlfmt.FilepathCollector{Include: []string{absolute, "a.yaml"}, Extensions: extended},
			[]string{absolute},
		},
		"standard, a directory then its file": {
			&yamlfmt.FilepathCollector{Include: []string{".", dotted}, Extensions: extended},
			[]string{"a.yaml", nested},
		},
		"standard, two names and an exclude": {
			&yamlfmt.FilepathCollector{
				Include:    []string{dotted, "a.yaml", nested},
				Exclude:    []string{absolute},
				Extensions: extended,
			},
			[]string{nested},
		},
		"doublestar, a relative then an absolute pattern": {
			&yamlfmt.DoublestarCollector{Include: []string{"**/*.yaml", filepath.Join(root, "**", "*.yaml")}},
			[]string{"a.yaml", nested},
		},
		"doublestar, an absolute then a relative pattern": {
			&yamlfmt.DoublestarCollector{Include: []string{filepath.Join(root, "**", "*.yaml"), "**/*.yaml"}},
			[]string{absolute, filepath.Join(root, nested)},
		},
		"doublestar, two names and an exclude": {
			&yamlfmt.DoublestarCollector{
				Include: []string{"*.yaml", absolute, "sub/*.yaml"},
				Exclude: []string{"a.yaml"},
			},
			[]string{nested},
		},
	}

	for name, c := range cases {
		got, err := c.collector.CollectPaths()
		if err != nil {
			t.Fatal(err)
		}

		slices.Sort(got)

		if !slices.Equal(got, c.want) {
			t.Errorf("%s: collected %v, want %v", name, got, c.want)
		}
	}
}
