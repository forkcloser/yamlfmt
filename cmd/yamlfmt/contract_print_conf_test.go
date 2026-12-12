// What -print_conf needs to answer: the configuration, and no other file.

package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractPrintConfReadsNoFileButTheConfiguration: the configuration is
// printed as it was merged, before any path is collected. What the paths
// are, whether they can be collected, and what the files hold change
// neither the answer nor the exit status.
func TestContractPrintConfReadsNoFileButTheConfiguration(t *testing.T) {
	t.Parallel()

	// A file the content analysis has something to say about.
	const marked = "# !yamlfmt!: nonsense\na: 1\n"

	cases := []struct {
		name  string
		files map[string]string
		args  []string
		holds string
	}{
		{
			"gitignore mode without its patterns file",
			map[string]string{"a.yaml": messy},
			[]string{"-match_type", "gitignore"},
			"match_type: gitignore\n",
		},
		{
			"gitignore mode, a patterns file that is not there",
			map[string]string{".yamlfmt": "match_type: gitignore\ninclude: [nosuch.patterns]\n"},
			nil,
			"- nosuch.patterns\n",
		},
		{
			"a doublestar pattern that does not parse",
			map[string]string{".yamlfmt": "match_type: doublestar\ninclude: ['[']\n", "a.yaml": messy},
			nil,
			"match_type: doublestar\n",
		},
		{
			"a gitignore file that is not there",
			map[string]string{".yamlfmt": "gitignore_excludes: true\ngitignore_path: nosuch/ignore\n", "a.yaml": messy},
			[]string{"."},
			"gitignore_path: nosuch/ignore\n",
		},
		{
			"a file the content analysis reports",
			map[string]string{"a.yaml": marked, "b.yaml": messy},
			[]string{"."},
			"match_type: standard\n",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			dir := tree(t, test.files)

			code, stdout, stderr := run(t, dir, "", append([]string{"-print_conf"}, test.args...)...)
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, stderr %q, stdout %q; want exit 0 and the configuration", code, stderr, stdout)
			}

			if !strings.HasPrefix(stdout, "continue_on_error: ") || !strings.Contains(stdout, test.holds) {
				t.Errorf("stdout is not the configuration, with %q: %q", test.holds, stdout)
			}

			for name, content := range test.files {
				if got := read(t, filepath.Join(dir, filepath.FromSlash(name))); got != content {
					t.Errorf("%s was rewritten: %q", name, got)
				}
			}
		})
	}
}

// TestContractPrintConfNeedsTheFormatter: the formatter's configuration is
// part of the answer, so a formatter that cannot be made is still the
// run's failure.
func TestContractPrintConfNeedsTheFormatter(t *testing.T) {
	t.Parallel()

	for config, names := range map[string]string{
		"formatter:\n  indent: four\n": "indent",
		"formatter:\n  type: nosuch\n": "nosuch",
		"line_ending: cr\n":            "cr",
	} {
		dir := tree(t, map[string]string{".yamlfmt": config})

		code, stdout, stderr := run(t, dir, "", "-print_conf")
		if code != 1 || stdout != "" || !strings.Contains(stderr, names) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want exit 1, nothing on stdout, %s on stderr",
				config, code, stdout, stderr, names)
		}
	}
}
