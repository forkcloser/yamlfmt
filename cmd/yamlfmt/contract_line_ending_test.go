package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractOneLineEndingIsWritten: the line ending under formatter is
// the one written, whatever the top-level one; where formatter names none,
// or a null one, the top-level one is. A file that holds no document is
// written with it as any other is, a carriage return alone being a line's
// end there as it is to the parser. The kyaml formatter writes it as the
// basic one does.
func TestContractOneLineEndingIsWritten(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, config, file, want string
	}{
		{"neither", "", "a:   1\r\n", "a: 1\n"},
		{"the top-level one", "line_ending: crlf\n", "a:   1\n", "a: 1\r\n"},
		{"the formatter's", "formatter: {line_ending: crlf}\n", "a:   1\n", "a: 1\r\n"},
		{"lf under crlf", "line_ending: crlf\nformatter: {line_ending: lf}\n", "a:   1\r\n", "a: 1\n"},
		{"crlf under lf", "line_ending: lf\nformatter: {line_ending: crlf}\n", "a:   1\n", "a: 1\r\n"},
		{"null under crlf", "line_ending: crlf\nformatter: {line_ending: ~}\n", "a:   1\n", "a: 1\r\n"},
		{"null in another case", "line_ending: crlf\nformatter: {Line_Ending: ~}\n", "a:   1\n", "a: 1\r\n"},
		{"comments only, crlf", "line_ending: crlf\n", "# c\n\n# d\n", "# c\r\n\r\n# d\r\n"},
		{"comments only, the formatter's crlf", "formatter: {line_ending: crlf}\n", "# c\n# d", "# c\r\n# d"},
		{"comments only, lf", "", "# c\r\n# d\r\n", "# c\n# d\n"},
		{"comments only, as written", "line_ending: crlf\n", "# c\r\n# d\r\n", "# c\r\n# d\r\n"},
		{"comments only, a carriage return alone, lf", "", "# c\r# d\r\r\n", "# c\n# d\n\n"},
		{"comments only, a carriage return alone, crlf", "line_ending: crlf\n", "# c\r# d\r\r\n", "# c\r\n# d\r\n\r\n"},
		{"kyaml, neither", "formatter: {type: kyaml}\n", "a:   1\r\n", "---\n{\n  a: 1,\n}\n"},
		{
			"kyaml, the top-level one", "line_ending: crlf\nformatter: {type: kyaml}\n",
			"a:   1\n", "---\r\n{\r\n  a: 1,\r\n}\r\n",
		},
		{
			"kyaml, the formatter's", "formatter: {type: kyaml, line_ending: crlf}\n",
			"a:   1\n", "---\r\n{\r\n  a: 1,\r\n}\r\n",
		},
		{
			"kyaml, lf under crlf", "line_ending: crlf\nformatter: {type: kyaml, line_ending: lf}\n",
			"a:   1\r\n", "---\n{\n  a: 1,\n}\n",
		},
		{
			"kyaml, null under crlf", "line_ending: crlf\nformatter: {type: kyaml, line_ending: ~}\n",
			"a:   1\n", "---\r\n{\r\n  a: 1,\r\n}\r\n",
		},
		{"kyaml, comments only", "line_ending: crlf\nformatter: {type: kyaml}\n", "# c\n# d\n", "# c\r\n# d\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{"a.yaml": tc.file}
			if tc.config != "" {
				files[".yamlfmt"] = tc.config
			}

			dir := tree(t, files)

			if code, _, stderr := run(t, dir, "", "."); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}

			if got := read(t, filepath.Join(dir, "a.yaml")); got != tc.want {
				t.Errorf("a.yaml holds %q, want %q", got, tc.want)
			}
		})
	}
}

// TestContractADifferenceIsShownByTheLineEndingWritten: the lines of a
// difference are the file's lines by the line ending the formatter writes,
// the formatter's own as the top-level one: none has a carriage return
// inside it, and the two say the same.
func TestContractADifferenceIsShownByTheLineEndingWritten(t *testing.T) {
	t.Parallel()

	const messy = "a:   1\r\nb: 2\r\nc:   3\r\n"

	shown := map[string]string{}

	for name, config := range map[string]string{
		"top": "line_ending: crlf\n", "formatter": "formatter: {line_ending: crlf}\n",
		"kyaml": "formatter: {type: kyaml, line_ending: crlf}\n",
	} {
		dir := tree(t, map[string]string{".yamlfmt": config, "a.yaml": messy})

		code, stdout, stderr := run(t, dir, "", "-lint", ".")
		if code != 1 {
			t.Fatalf("%s: exit %d, want 1: %s", name, code, stderr)
		}

		for line := range strings.SplitSeq(stdout, "\n") {
			if strings.Contains(strings.TrimSuffix(line, "\r"), "\r") {
				t.Errorf("%s: the line %q has a carriage return inside it", name, line)
			}
		}

		if !strings.Contains(stdout, "a:   1") || !strings.Contains(stdout, "c: 3") {
			t.Errorf("%s: the difference is not shown: %q", name, stdout)
		}

		shown[name] = stdout
	}

	if shown["top"] != shown["formatter"] {
		t.Errorf("the top-level line ending shows %q, the formatter's %q", shown["top"], shown["formatter"])
	}
}
