// What schema.json says of a configuration file, held to what the command
// reads: the keys and defaults the command prints, the values it takes.

package main_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v4"
)

const schemaFile = "../../schema.json"

// property is what the schema says of one key.
type property struct {
	Default    any                 `json:"default"`
	Enum       []any               `json:"enum"`
	Properties map[string]property `json:"properties"`
}

// schema is the compiled schema, and the document it is compiled from.
func schema(t *testing.T) (*jsonschema.Schema, property) {
	t.Helper()

	compiled, err := jsonschema.NewCompiler().Compile(schemaFile)
	if err != nil {
		t.Fatalf("compiling the schema: %v", err)
	}

	raw, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatal(err)
	}

	var document property
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}

	return compiled, document
}

// instance is a configuration file as the schema's validator reads one.
func instance(t *testing.T, configuration string) any {
	t.Helper()

	var value any
	if err := yaml.Unmarshal([]byte(configuration), &value); err != nil {
		t.Fatalf("%q: %v", configuration, err)
	}

	asJSON, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("%q: %v", configuration, err)
	}

	read, err := jsonschema.UnmarshalJSON(bytes.NewReader(asJSON))
	if err != nil {
		t.Fatalf("%q: %v", configuration, err)
	}

	return read
}

// printed is what -print_conf answers for a configuration file.
func printed(t *testing.T, configuration string) string {
	t.Helper()

	// The paths are collected before the configuration is printed, and the
	// gitignore match type reads this file to collect them.
	dir := tree(t, map[string]string{".yamlfmt": configuration, "yamlfmt.patterns": ""})

	code, stdout, stderr := run(t, dir, "", "-print_conf")
	if code != 0 {
		t.Fatalf("-print_conf with %q: exit %d, stderr %q", configuration, code, stderr)
	}

	return stdout
}

// effective is what -print_conf answers for a configuration file, read the
// way the schema is: the top level, and the formatter's part of it.
func effective(t *testing.T, configuration string) (top, formatter map[string]any) {
	t.Helper()

	var answer struct {
		Formatter map[string]any `json:"formatter"`
	}

	raw, err := json.Marshal(instance(t, printed(t, configuration)))
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(raw, &answer); err != nil {
		t.Fatal(err)
	}

	return top, answer.Formatter
}

// TestContractTheSchemaAcceptsWhatTheCommandPrints: the configuration the
// command prints is one the schema accepts, whichever formatter and
// whichever value of each key that takes one of a list.
func TestContractTheSchemaAcceptsWhatTheCommandPrints(t *testing.T) {
	t.Parallel()

	compiled, _ := schema(t)

	configurations := []string{
		"",
		"formatter:\n  type: kyaml\n",
		"formatter:\n  type: kyaml\n  line_ending: crlf\n",
		"match_type: standard\n",
		"match_type: doublestar\n",
		"match_type: gitignore\n",
		"output_format: default\n",
		"output_format: line\n",
		"output_format: gitlab\n",
		"line_ending: crlf\n",
		"doublestar: true\ncontinue_on_error: true\ngitignore_excludes: true\ngitignore_path: .ignored\n",
		"include: [a, b]\nexclude: [c]\nregex_exclude: ['^x']\nextensions: [yaml]\n",
		"formatter:\n  type: basic\n  indent: 4\n  array_indent: 2\n  max_line_length: 80\n  pad_line_comments: 2\n",
		"formatter:\n  line_ending: crlf\n  force_array_style: flow\n  force_quote_style: single\n",
		"formatter:\n  force_array_style: block\n  force_quote_style: double\n",
		"formatter:\n  include_document_start: true\n  retain_line_breaks: true\n  retain_line_breaks_single: true\n" +
			"  disallow_anchors: true\n  scan_folded_as_literal: true\n  indentless_arrays: true\n  drop_merge_tag: true\n" +
			"  preserve_comment_indents: true\n  trim_trailing_whitespace: true\n  eof_newline: true\n" +
			"  strip_directives: true\n  indent_root_array: true\n  disable_alias_key_correction: true\n",
	}

	for _, configuration := range configurations {
		if err := compiled.Validate(instance(t, configuration)); err != nil {
			t.Errorf("the schema refuses %q: %v", configuration, err)
		}

		answer := printed(t, configuration)
		if err := compiled.Validate(instance(t, answer)); err != nil {
			t.Errorf("the schema refuses what -print_conf answers for %q: %v", configuration, err)
		}
	}
}

// TestContractTheSchemaNamesTheCommandsKeys: the schema has the keys the
// command prints, no other, and gives each the default the command prints
// for an empty configuration file.
func TestContractTheSchemaNamesTheCommandsKeys(t *testing.T) {
	t.Parallel()

	_, document := schema(t)
	top, formatter := effective(t, "")

	levels := []struct {
		name     string
		schema   map[string]property
		computed map[string]any
	}{
		{"the top level", document.Properties, top},
		{"formatter", document.Properties["formatter"].Properties, formatter},
	}

	for _, level := range levels {
		named := slices.Sorted(maps.Keys(level.schema))
		read := slices.Sorted(maps.Keys(level.computed))

		if !slices.Equal(named, read) {
			t.Errorf("%s: the schema names %v, the command prints %v", level.name, named, read)
		}

		for key, value := range level.computed {
			if _, nested := value.(map[string]any); nested {
				continue
			}

			if said := level.schema[key].Default; !reflect.DeepEqual(said, value) {
				t.Errorf("%s: %s: the schema's default is %v, the command's %v", level.name, key, said, value)
			}
		}
	}
}

// TestContractTheSchemaListsTheValuesTheCommandTakes: each value the schema
// lists for a key is one the command takes and prints back.
func TestContractTheSchemaListsTheValuesTheCommandTakes(t *testing.T) {
	t.Parallel()

	_, document := schema(t)

	listed := 0

	for _, level := range []struct {
		prefix string
		schema map[string]property
	}{{"", document.Properties}, {"formatter:\n  ", document.Properties["formatter"].Properties}} {
		for key, said := range level.schema {
			for _, value := range said.Enum {
				listed++

				line, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}

				configuration := level.prefix + key + ": " + string(line) + "\n"

				answer, formatter := effective(t, configuration)
				if level.prefix != "" {
					answer = formatter
				}

				if answer[key] != value {
					t.Errorf("%q: the command prints %s as %v", configuration, key, answer[key])
				}
			}
		}
	}

	// line_ending and formatter.line_ending (2 each), match_type (3),
	// output_format (3), formatter.type (2), the two force styles (3 each).
	if listed != 18 {
		t.Errorf("%d listed values were tried, not 18", listed)
	}
}

// TestContractTheSchemaRefusesWhatMeansNothing: a key the command does not
// have, a value of the wrong kind, a value outside a key's list, and the
// basic formatter's options given to another formatter are each refused.
func TestContractTheSchemaRefusesWhatMeansNothing(t *testing.T) {
	t.Parallel()

	compiled, _ := schema(t)

	for _, configuration := range []string{
		"nosuchkey: 1\n",
		"match_type: bogus\n",
		"output_format: bogus\n",
		"line_ending: cr\n",
		"extensions: yaml\n",
		"include: [1]\n",
		"continue_on_error: 'yes'\n",
		"formatter: basic\n",
		"formatter:\n  type: nosuch\n",
		"formatter:\n  nosuchkey: [1]\n",
		"formatter:\n  indent: four\n",
		"formatter:\n  indent: 2.5\n",
		"formatter:\n  retain_line_breaks: 1\n",
		"formatter:\n  line_ending: cr\n",
		"formatter:\n  force_array_style: both\n",
		"formatter:\n  force_quote_style: none\n",
		"formatter:\n  type: kyaml\n  indent: 4\n",
		"formatter:\n  type: kyaml\n  line_ending: cr\n",
	} {
		if err := compiled.Validate(instance(t, configuration)); err == nil {
			t.Errorf("the schema accepts %q", configuration)
		}
	}
}
