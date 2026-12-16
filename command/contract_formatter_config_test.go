// What Run does with the formatter configuration a caller of the package
// gives it, or does not give.

package command_test

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/command"
	"github.com/forkcloser/yamlfmt/engine"
	"github.com/forkcloser/yamlfmt/formatters/basic"
)

const (
	messy = "a:   1\nb:\n        c: 2\n"
	tidy  = "a: 1\nb:\n  c: 2\n"
)

// formatted is what a run with the configuration leaves of a messy file.
func formatted(t *testing.T, config *command.Config) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.yaml")
	if err := os.WriteFile(path, []byte(messy), 0o600); err != nil {
		t.Fatal(err)
	}

	config.Include = []string{path}
	config.OutputFormat = engine.EngineOutputDefault

	run := &command.Command{
		Operation: yamlfmt.OperationFormat,
		Registry:  yamlfmt.NewFormatterRegistry(&basic.BasicFormatterFactory{}),
		Config:    config,
	}

	if err := run.Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}

	left, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(left)
}

// TestContractRunTakesAConfigWithNoFormatterConfiguration: a Config with no
// FormatterConfig, or one whose settings were never made, is the default
// formatter with its default settings, and the top-level line ending is
// the formatter's.
func TestContractRunTakesAConfigWithNoFormatterConfiguration(t *testing.T) {
	t.Parallel()

	crlf := "a: 1\r\nb:\r\n  c: 2\r\n"

	cases := map[string]struct {
		config *command.Config
		want   string
	}{
		"no formatter configuration": {
			&command.Config{LineEnding: yamlfmt.LineBreakStyleLF}, tidy,
		},
		"no formatter configuration, crlf": {
			&command.Config{LineEnding: yamlfmt.LineBreakStyleCRLF}, crlf,
		},
		"a type and no settings": {
			&command.Config{
				LineEnding:      yamlfmt.LineBreakStyleLF,
				FormatterConfig: &command.FormatterConfig{Type: basic.BasicFormatterType},
			}, tidy,
		},
		"no type and no settings, crlf": {
			&command.Config{
				LineEnding:      yamlfmt.LineBreakStyleCRLF,
				FormatterConfig: &command.FormatterConfig{},
			}, crlf,
		},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := formatted(t, test.config); got != test.want {
				t.Errorf("the file was left as %q, not %q", got, test.want)
			}
		})
	}
}

// TestContractTheFormattersLineEndingStands: the line ending the formatter
// settings name is the one written, whatever the top-level one, as a string
// or as the package's type; where they name none, or a null one in whatever
// case, the top-level one is.
func TestContractTheFormattersLineEndingStands(t *testing.T) {
	t.Parallel()

	crlf := "a: 1\r\nb:\r\n  c: 2\r\n"

	for name, test := range map[string]struct {
		top      yamlfmt.LineBreakStyle
		settings map[string]any
		want     string
	}{
		"lf under crlf":         {yamlfmt.LineBreakStyleCRLF, map[string]any{"line_ending": "lf"}, tidy},
		"crlf under lf":         {yamlfmt.LineBreakStyleLF, map[string]any{"line_ending": "crlf"}, crlf},
		"crlf under lf, typed":  {yamlfmt.LineBreakStyleLF, map[string]any{"line_ending": yamlfmt.LineBreakStyleCRLF}, crlf},
		"crlf under lf, folded": {yamlfmt.LineBreakStyleLF, map[string]any{"Line_Ending": "crlf"}, crlf},
		"null under crlf":       {yamlfmt.LineBreakStyleCRLF, map[string]any{"line_ending": nil}, crlf},
		"folded null under crlf": {
			yamlfmt.LineBreakStyleCRLF, map[string]any{"LINE_ENDING": nil, "indent": 2}, crlf,
		},
		"none under crlf": {yamlfmt.LineBreakStyleCRLF, map[string]any{"indent": 2}, crlf},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := formatted(t, &command.Config{
				LineEnding:      test.top,
				FormatterConfig: &command.FormatterConfig{FormatterSettings: test.settings},
			})
			if got != test.want {
				t.Errorf("the file was left as %q, not %q", got, test.want)
			}
		})
	}
}

// TestContractRunLeavesTheCallersSettings: the settings a caller gives are
// read, and are the caller's still after the run: nothing is added to them.
func TestContractRunLeavesTheCallersSettings(t *testing.T) {
	t.Parallel()

	settings := map[string]any{"indent": 4}
	given := maps.Clone(settings)

	got := formatted(t, &command.Config{
		LineEnding:      yamlfmt.LineBreakStyleCRLF,
		FormatterConfig: &command.FormatterConfig{FormatterSettings: settings},
	})

	if want := "a: 1\r\nb:\r\n    c: 2\r\n"; got != want {
		t.Errorf("the file was left as %q, not %q", got, want)
	}

	if !maps.Equal(settings, given) {
		t.Errorf("the settings given as %v are now %v", given, settings)
	}
}
