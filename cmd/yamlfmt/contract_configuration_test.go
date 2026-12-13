package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractAConfigurationThatCannotBeUsedFailsTheRun: a regex_exclude
// that does not compile, a match_type or an output_format that does not
// exist, a key that names no setting, at the top level, under formatter or
// in the -formatter flag, one formatter's key given to another, and a key
// given twice in two cases are the run's failure, exit 1 with the value or
// the key on stderr, in every mode, whether or not a file differs, and
// before any file is rewritten. A lint that passes on a mistyped
// configuration checks nothing for ever.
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
		{"a line ending that does not exist", "line_ending: cr\n", nil, "cr,"},
		{"a formatter line ending that does not exist", "formatter: {line_ending: bogus}\n", nil, "bogus"},
		{"a -formatter line ending that does not exist", "", []string{"-formatter", "line_ending=bogus"}, "bogus"},
		{"a kyaml line ending that does not exist", "formatter: {type: kyaml, line_ending: bogus}\n", nil, "bogus"},
		{
			"a line ending that does not exist under one that does",
			"line_ending: CRLF\nformatter: {line_ending: lf}\n", nil, "CRLF",
		},
		{"a key that names nothing", "exlude: [a.yaml]\n", nil, "'exlude'"},
		{"a formatter key that names nothing", "formatter: {type: basic, indnet: 4}\n", nil, "'indnet'"},
		{"a -formatter key that names nothing", "", []string{"-formatter", "nosuchkey=1"}, "'nosuchkey'"},
		{"a basic key for kyaml", "formatter: {type: kyaml, indent: 4}\n", nil, "'indent'"},
		{
			"basic keys for kyaml in the flag", "",
			[]string{"-formatter", "type=kyaml,indent=4,retain_line_breaks=true"},
			"'retain_line_breaks'",
		},
		{"a key in two cases", "formatter: {indent: 2, Indent: 4}\n", nil, "'Indent' and 'indent' are one key"},
		{
			"the type in two cases",
			"formatter: {type: basic, Type: kyaml}\n",
			nil,
			"'formatter.Type' and 'formatter.type'",
		},
		{
			"a -formatter key in two cases", "",
			[]string{"-formatter", "indent=2,INDENT=4"},
			"'INDENT' and 'indent' are one key",
		},
		{"a -formatter type that is a number", "", []string{"-formatter", "type=1"}, `type "1"`},
		{
			"a -formatter type in two cases", "",
			[]string{"-formatter", "type=basic,TYPE=kyaml"},
			"'TYPE' and 'type' are one key",
		},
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

// TestContractAKeyIsReadInWhateverCase: a key written in another case is
// the setting, under formatter as at the top level, and with kyaml the
// line ending every formatter is handed is no key of another formatter.
func TestContractAKeyIsReadInWhateverCase(t *testing.T) {
	t.Parallel()

	dir := tree(t, map[string]string{
		".yamlfmt": "Extensions: [yaml]\nformatter: {Line_Ending: crlf}\n", "a.yaml": "a:   1\n", "b.yml": "b:   1\n",
	})

	if code, _, stderr := run(t, dir, "", "."); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}

	if a, b := read(t, filepath.Join(dir, "a.yaml")), read(t, filepath.Join(dir, "b.yml")); a != "a: 1\r\n" ||
		b != "b:   1\n" {
		t.Errorf("a.yaml holds %q and b.yml %q; want the first with crlf and the second as it was", a, b)
	}

	kyaml := tree(t, map[string]string{".yamlfmt": "line_ending: crlf\nformatter: {type: kyaml}\n", "a.yaml": "a: 1\n"})

	if code, _, stderr := run(t, kyaml, "", "."); code != 0 {
		t.Errorf("kyaml with a line ending at the top level: exit %d: %s", code, stderr)
	}
}

// TestContractAFormatterFlagKeyTakesTheFilesPlace: a key of -formatter
// stands where the configuration file names the same setting, the type as
// any other, in whatever case either writes it, and is no second key.
func TestContractAFormatterFlagKeyTakesTheFilesPlace(t *testing.T) {
	t.Parallel()

	const nested = "a:\n  b:   1\n"

	for _, tc := range []struct {
		name, config, flag, want string
	}{
		{"a setting", "formatter: {indent: 4}\n", "Indent=6", "a:\n      b: 1\n"},
		{"a setting in the file's other case", "formatter: {INDENT: 4}\n", "indent=6", "a:\n      b: 1\n"},
		{"the type", "formatter: {type: basic}\n", "TYPE=kyaml", "---\n{\n  a: {\n    b: 1,\n  },\n}\n"},
		{"the type, no file", "", "type=kyaml", "---\n{\n  a: {\n    b: 1,\n  },\n}\n"},
		{"the type and its settings", "formatter: {type: kyaml}\n", "type=basic,indent=6", "a:\n      b: 1\n"},
		{"the file's type stands", "formatter: {type: kyaml}\n", "line_ending=lf", "---\n{\n  a: {\n    b: 1,\n  },\n}\n"},
		{
			"the file's other settings stand", "formatter: {indent: 6}\n", "include_document_start=true",
			"---\na:\n      b: 1\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{"a.yaml": nested}
			if tc.config != "" {
				files[".yamlfmt"] = tc.config
			}

			dir := tree(t, files)

			if code, _, stderr := run(t, dir, "", "-formatter", tc.flag, "."); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}

			if got := read(t, filepath.Join(dir, "a.yaml")); got != tc.want {
				t.Errorf("a.yaml holds %q, want %q", got, tc.want)
			}
		})
	}
}
