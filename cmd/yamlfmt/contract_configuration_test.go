package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractAConfigurationThatCannotBeUsedFailsTheRun: a regex_exclude
// that does not compile, a match_type or an output_format that does not
// exist are the run's failure, exit 1 with the value on stderr, in every
// mode, whether or not a file differs, and before any file is rewritten. A
// lint that passes on a mistyped configuration checks nothing for ever.
func TestContractAConfigurationThatCannotBeUsedFailsTheRun(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		config string
		args   []string
		names  string
	}{
		{"a regex_exclude that does not compile", "regex_exclude: ['[']\n", nil, "regex_exclude"},
		{"one of two", "regex_exclude: ['GENERATED', '(']\n", nil, "regex_exclude"},
		{"a match_type flag that does not exist", "", []string{"-match_type", "bogus"}, "bogus"},
		{"a match_type that does not exist", "match_type: doubelstar\n", nil, "doubelstar"},
		{"an output_format flag that does not exist", "", []string{"-output_format", "bogus"}, "bogus"},
		{"an output_format that does not exist", "output_format: gitlba\n", nil, "gitlba"},
	}

	for _, test := range cases {
		for _, mode := range []string{"", "-lint", "-dry"} {
			for _, content := range []string{messy, tidy} {
				name := test.name + " " + mode
				if content == tidy {
					name += " on a tidy tree"
				}

				t.Run(name, func(t *testing.T) {
					t.Parallel()

					files := map[string]string{"a.yaml": content}
					if test.config != "" {
						files[".yamlfmt"] = test.config
					}

					dir := tree(t, files)

					args := append([]string{}, test.args...)
					if mode != "" {
						args = append(args, mode)
					}

					code, stdout, stderr := run(t, dir, "", append(args, ".")...)

					if code != 1 || stdout != "" || !strings.Contains(stderr, test.names) {
						t.Errorf("exit %d, stdout %q, stderr %q; want exit 1, nothing on stdout, %s on stderr",
							code, stdout, stderr, test.names)
					}

					if got := read(t, filepath.Join(dir, "a.yaml")); got != content {
						t.Errorf("the file was rewritten: %q", got)
					}
				})
			}
		}
	}
}
