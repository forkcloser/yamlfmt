package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractAnEmptyListItemFailsTheRun: a list of the configuration with
// an item left empty is refused, naming the item. Read as the empty string
// it is a pattern of its own: an empty regex_exclude matches every file, and
// the lint of a tree that needs formatting passes.
func TestContractAnEmptyListItemFailsTheRun(t *testing.T) {
	t.Parallel()

	for config, names := range map[string]string{
		"regex_exclude:\n  -\n":         "regex_exclude[0]",
		"regex_exclude: [GENERATED, ~]": "regex_exclude[1]",
		"exclude: [~]\n":                "exclude[0]",
		"include: [~]\n":                "include[0]",
		"extensions: [yaml, ~]\n":       "extensions[1]",
	} {
		for _, mode := range []string{"", "-lint", "-dry"} {
			t.Run(config+mode, func(t *testing.T) {
				t.Parallel()

				dir := tree(t, map[string]string{"a.yaml": messy, ".yamlfmt": config})

				args := []string{"."}
				if mode != "" {
					args = []string{mode, "."}
				}

				code, stdout, stderr := run(t, dir, "", args...)
				if code != 1 || stdout != "" || !strings.Contains(stderr, names) {
					t.Errorf("exit %d, stdout %q, stderr %q; want exit 1, nothing on stdout, %s on stderr",
						code, stdout, stderr, names)
				}

				if got := read(t, filepath.Join(dir, "a.yaml")); got != messy {
					t.Errorf("the file was rewritten: %q", got)
				}
			})
		}
	}
}

// TestContractAnIndentWithAFractionFailsTheRun: a number with a fraction is
// not an indent, and is not cut down to one.
func TestContractAnIndentWithAFractionFailsTheRun(t *testing.T) {
	t.Parallel()

	dir := tree(t, map[string]string{"a.yaml": messy, ".yamlfmt": "formatter:\n  type: basic\n  indent: 2.9\n"})

	code, _, stderr := run(t, dir, "", ".")
	if code != 1 || !strings.Contains(stderr, "indent") || !strings.Contains(stderr, "2.9") {
		t.Errorf("exit %d, stderr %q; want exit 1 and the value named", code, stderr)
	}

	if got := read(t, filepath.Join(dir, "a.yaml")); got != messy {
		t.Errorf("the file was rewritten: %q", got)
	}
}
