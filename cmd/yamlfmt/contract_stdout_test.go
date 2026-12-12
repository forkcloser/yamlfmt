// What a run writes on standard output: the report in the format asked
// for, whole, and nothing else.

package main_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// unread is tidy, with a metadata line the content analysis does not
// understand and reports.
const unread = "# !yamlfmt!: nonsense\na: 1\n"

// finding is what these tests read of one finding of a GitLab report.
type finding struct {
	Location location `json:"location"`
}

type location struct {
	Path string `json:"path"`
}

// findings reads a GitLab report: the paths it names. A report that is not
// one JSON array, whole, fails the test.
func findings(t *testing.T, report string) []string {
	t.Helper()

	var read []finding

	if err := json.Unmarshal([]byte(report), &read); err != nil || read == nil {
		t.Fatalf("the report is not a JSON array: %v: %q", err, report)
	}

	paths := []string{}
	for _, found := range read {
		paths = append(paths, found.Location.Path)
	}

	return paths
}

// TestContractACleanTreesReportIsTheFormatsEmptyOne: when no file differs,
// a dry run writes what the format asked for writes for nothing: a sentence
// in the default format, nothing in the line format, and the array [] in
// the GitLab format, which a reader of JSON is given whole either way.
func TestContractACleanTreesReportIsTheFormatsEmptyOne(t *testing.T) {
	t.Parallel()

	cases := []struct {
		args []string
		want string
	}{
		{[]string{"-dry"}, "No files will be changed.\n"},
		{[]string{"-dry", "-quiet"}, ""},
		{[]string{"-dry", "-output_format", "line"}, ""},
		{[]string{"-dry", "-output_format", "line", "-quiet"}, ""},
		{[]string{"-dry", "-output_format", "gitlab"}, "[]\n"},
		{[]string{"-dry", "-output_format", "gitlab", "-quiet"}, "[]\n"},
		{[]string{"-output_format", "gitlab"}, "[]\n"},
	}

	for _, test := range cases {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			t.Parallel()

			dir := tree(t, map[string]string{"a.yaml": tidy, "sub/b.yaml": tidy})

			code, stdout, stderr := run(t, dir, "", append(test.args, ".")...)
			if code != 0 || stdout != test.want || stderr != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, stdout %q, nothing on stderr",
					code, stdout, stderr, test.want)
			}
		})
	}
}

// TestContractStandardOutputIsTheReportAlone: what the content analysis has
// to say of a file goes to standard error, and standard output is the
// report, whole: a GitLab report parses, a line report is its lines.
func TestContractStandardOutputIsTheReportAlone(t *testing.T) {
	t.Parallel()

	files := map[string]string{"a.yaml": messy, "b.yaml": unread}

	t.Run("gitlab", func(t *testing.T) {
		t.Parallel()

		for _, quiet := range [][]string{nil, {"-quiet"}} {
			dir := tree(t, files)

			args := append([]string{"-dry", "-output_format", "gitlab"}, quiet...)

			code, stdout, stderr := run(t, dir, "", append(args, ".")...)
			if code != 0 || !strings.Contains(stderr, "b.yaml") {
				t.Errorf("%v: exit %d, stderr %q; want exit 0 and b.yaml on stderr", args, code, stderr)
			}

			if got := findings(t, stdout); len(got) != 1 || got[0] != "a.yaml" {
				t.Errorf("%v: the report names %v, not a.yaml alone", args, got)
			}
		}
	})

	t.Run("gitlab, nothing differs", func(t *testing.T) {
		t.Parallel()

		dir := tree(t, map[string]string{"a.yaml": tidy, "b.yaml": unread})

		code, stdout, stderr := run(t, dir, "", "-dry", "-output_format", "gitlab", ".")
		if code != 0 || stdout != "[]\n" || !strings.Contains(stderr, "b.yaml") {
			t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, [] and b.yaml on stderr", code, stdout, stderr)
		}
	})

	t.Run("line", func(t *testing.T) {
		t.Parallel()

		dir := tree(t, files)

		code, stdout, stderr := run(t, dir, "", "-dry", "-output_format", "line", ".")
		if code != 0 || stdout != "a.yaml: formatting difference found\n" || !strings.Contains(stderr, "b.yaml") {
			t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, one line for a.yaml, b.yaml on stderr",
				code, stdout, stderr)
		}
	})

	t.Run("default", func(t *testing.T) {
		t.Parallel()

		dir := tree(t, files)

		code, stdout, stderr := run(t, dir, "", "-dry", "-quiet", ".")
		if code != 0 || strings.Contains(stdout, "b.yaml") || strings.Contains(stdout, "Continuing") ||
			!strings.Contains(stdout, "a.yaml") || !strings.Contains(stderr, "b.yaml") {
			t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, a.yaml alone on stdout, b.yaml on stderr",
				code, stdout, stderr)
		}
	})
}

// TestContractAFilePassedOverIsSaidOnStandardError: with continue_on_error,
// a file that cannot be formatted is named on standard error and the others
// are formatted; standard output stays the report's.
func TestContractAFilePassedOverIsSaidOnStandardError(t *testing.T) {
	t.Parallel()

	const broken = "a: [\n"

	files := map[string]string{
		".yamlfmt":    "continue_on_error: true\n",
		"a.yaml":      messy,
		"broken.yaml": broken,
	}

	dir := tree(t, files)

	code, stdout, stderr := run(t, dir, "", ".")
	if code != 0 || stdout != "" || !strings.Contains(stderr, "broken.yaml") {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 0, nothing on stdout, broken.yaml on stderr",
			code, stdout, stderr)
	}

	if got := read(t, filepath.Join(dir, "a.yaml")); got != tidy {
		t.Errorf("a.yaml was left as %q", got)
	}

	if got := read(t, filepath.Join(dir, "broken.yaml")); got != broken {
		t.Errorf("broken.yaml was rewritten as %q", got)
	}
}

// TestContractALintReportIsOnStandardOutput: a lint writes its report on
// standard output as a dry run does, in the format asked for, and says on
// standard error, in one line, why it exits 1. When no file differs it
// exits 0 with the format's report for nothing.
func TestContractALintReportIsOnStandardOutput(t *testing.T) {
	t.Parallel()

	const why = "formatting differences found\n"

	cases := []struct {
		args  []string
		clean string
		holds func(report string) bool
	}{
		{nil, "", func(report string) bool {
			return strings.Contains(report, "a.yaml:\n") && !strings.Contains(report, "b.yaml")
		}},
		{[]string{"-quiet"}, "", func(report string) bool {
			return strings.HasSuffix(report, "\na.yaml\n") && !strings.Contains(report, "b.yaml")
		}},
		{[]string{"-output_format", "line"}, "", func(report string) bool {
			return report == "a.yaml: formatting difference found\n"
		}},
		{[]string{"-output_format", "gitlab"}, "[]\n", nil},
		{[]string{"-output_format", "gitlab", "-quiet"}, "[]\n", nil},
	}

	for _, test := range cases {
		args := append([]string{"-lint"}, test.args...)

		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()

			dir := tree(t, map[string]string{"a.yaml": messy, "b.yaml": tidy})

			code, stdout, stderr := run(t, dir, "", append(args, ".")...)
			if code != 1 || stderr != why {
				t.Errorf("exit %d, stderr %q; want exit 1 and %q on stderr", code, stderr, why)
			}

			if test.holds == nil {
				if got := findings(t, stdout); len(got) != 1 || got[0] != "a.yaml" {
					t.Errorf("the report names %v, not a.yaml alone", got)
				}
			} else if !test.holds(stdout) {
				t.Errorf("stdout is not the report of a.yaml alone: %q", stdout)
			}

			if got := read(t, filepath.Join(dir, "a.yaml")); got != messy {
				t.Errorf("a.yaml was rewritten: %q", got)
			}

			dir = tree(t, map[string]string{"a.yaml": tidy, "b.yaml": tidy})

			code, stdout, stderr = run(t, dir, "", append(args, ".")...)
			if code != 0 || stdout != test.clean || stderr != "" {
				t.Errorf("no file differs: exit %d, stdout %q, stderr %q; want exit 0, stdout %q, nothing on stderr",
					code, stdout, stderr, test.clean)
			}
		})
	}
}

// TestContractALintReportIsAloneOnStandardOutput: what the content analysis
// says of a file is on standard error beside the lint's own line, and the
// report on standard output still parses.
func TestContractALintReportIsAloneOnStandardOutput(t *testing.T) {
	t.Parallel()

	dir := tree(t, map[string]string{"a.yaml": messy, "b.yaml": unread})

	code, stdout, stderr := run(t, dir, "", "-lint", "-output_format", "gitlab", ".")
	if code != 1 || !strings.Contains(stderr, "b.yaml") ||
		!strings.HasSuffix(stderr, "formatting differences found\n") {
		t.Errorf("exit %d, stderr %q; want exit 1, b.yaml and the lint's line on stderr", code, stderr)
	}

	if got := findings(t, stdout); len(got) != 1 || got[0] != "a.yaml" {
		t.Errorf("the report names %v, not a.yaml alone", got)
	}
}
