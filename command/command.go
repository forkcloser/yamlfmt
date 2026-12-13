// Copyright 2022 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package command

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/engine"
	"github.com/forkcloser/yamlfmt/internal/configmap"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

type FormatterConfig struct {
	Type              string         `yaml:"type"`
	FormatterSettings map[string]any `yaml:",inline"`
}

// NewFormatterConfig returns an empty formatter config with all fields initialized.
func NewFormatterConfig() *FormatterConfig {
	return &FormatterConfig{FormatterSettings: make(map[string]any)}
}

type Config struct {
	Extensions        []string                  `yaml:"extensions"`
	MatchType         yamlfmt.MatchType         `yaml:"match_type"`
	Include           []string                  `yaml:"include"`
	Exclude           []string                  `yaml:"exclude"`
	RegexExclude      []string                  `yaml:"regex_exclude"`
	FormatterConfig   *FormatterConfig          `yaml:"formatter,omitempty"`
	Doublestar        bool                      `yaml:"doublestar"`
	ContinueOnError   bool                      `yaml:"continue_on_error"`
	LineEnding        yamlfmt.LineBreakStyle    `yaml:"line_ending"`
	GitignoreExcludes bool                      `yaml:"gitignore_excludes"`
	GitignorePath     string                    `yaml:"gitignore_path"`
	OutputFormat      engine.EngineOutputFormat `yaml:"output_format"`
}

// ErrDifferences is what Run returns for a lint that found a file that
// differs from its formatted form. The report is on standard output.
var ErrDifferences = errors.New("formatting differences found")

type Command struct {
	Operation yamlfmt.Operation
	Registry  *yamlfmt.Registry
	Config    *Config
	Quiet     bool
	Verbose   bool
}

func (c *Command) Run() error {
	// The top-level line ending is checked even where the formatter's own
	// stands in its place: a value that is none is refused wherever given.
	if _, err := c.Config.LineEnding.Separator(); err != nil {
		return err
	}

	formatter, lineEnding, err := c.getFormatter()
	if err != nil {
		return err
	}

	lineSepChar, err := lineEnding.Separator()
	if err != nil {
		return err
	}

	// Before a path is collected: the configuration is printed as it was
	// merged, whatever it names, and no other file is read for it.
	if c.Operation == yamlfmt.OperationPrintConfig {
		return c.printConfig(formatter)
	}

	eng := &engine.ConsecutiveEngine{
		LineSepCharacter: lineSepChar,
		Formatter:        formatter,
		Quiet:            c.Quiet,
		Verbose:          c.Verbose,
		ContinueOnError:  c.Config.ContinueOnError,
		OutputFormat:     c.Config.OutputFormat,
	}

	var paths []string
	// If the operation is stdin, skip path analysis. You can only
	// read from /dev/stdin once, so we don't want to read it
	// if that's the argument the user passed in.
	if c.Operation == yamlfmt.OperationStdin {
		paths = []string{}
	} else {
		// Both are made before a path is collected: what the configuration
		// gets wrong is the run's failure, not one more file left out.
		collector, err := c.makePathCollector()
		if err != nil {
			return err
		}

		analyzer, err := c.makeAnalyzer()
		if err != nil {
			return err
		}

		collectedPaths, err := collector.CollectPaths()
		if err != nil {
			return err
		}

		if c.Config.GitignoreExcludes {
			collectedPaths, err = yamlfmt.ExcludeWithGitignore(c.Config.GitignorePath, collectedPaths)
			if err != nil {
				return err
			}
		}

		paths, _, err = analyzer.ExcludePathsByContent(collectedPaths)
		if err != nil {
			// Standard output is the report's, whole.
			fmt.Fprintf(os.Stderr, "path analysis found the following errors:\n%v", err)
			fmt.Fprintln(os.Stderr, "Continuing...")
		}
	}

	switch c.Operation {
	case yamlfmt.OperationFormat:
		out, err := eng.Format(paths)
		if out != nil {
			fmt.Print(out)
		}

		if err != nil {
			return err
		}
	case yamlfmt.OperationLint:
		out, differs, err := eng.Lint(paths)
		if err != nil {
			return err
		}

		fmt.Print(out)

		if differs {
			return ErrDifferences
		}
	case yamlfmt.OperationDry:
		out, err := eng.DryRun(paths)
		if err != nil {
			return err
		}

		fmt.Print(out)
	case yamlfmt.OperationStdin:
		stdinYaml, err := readFromStdin()
		if err != nil {
			return err
		}

		out, err := eng.FormatContent(stdinYaml)
		if err != nil {
			return err
		}

		fmt.Printf("%s", out)
	}

	return nil
}

func (c *Command) printConfig(formatter yamlfmt.Formatter) error {
	commandConfig := configmap.Map(c.Config)

	delete(commandConfig, "formatter")

	out, err := yaml.Marshal(commandConfig)
	if err != nil {
		return err
	}

	fmt.Printf("%s", out)

	formatterConfigMap, err := formatter.ConfigMap()
	if err != nil {
		return err
	}

	out, err = yaml.Marshal(map[string]any{
		"formatter": formatterConfigMap,
	})
	if err != nil {
		return err
	}

	fmt.Printf("%s", out)

	return nil
}

// getFormatter makes the configured formatter, and returns with it the
// line ending it was given: its own, where its settings name one, and the
// top-level one where they name none or a null one.
func (c *Command) getFormatter() (yamlfmt.Formatter, yamlfmt.LineBreakStyle, error) {
	var factoryType string

	// A map of this call's own: the caller's may be nil, and is the
	// caller's to keep as it wrote it.
	settings := map[string]any{}

	if c.Config.FormatterConfig != nil {
		factoryType = c.Config.FormatterConfig.Type

		maps.Copy(settings, c.Config.FormatterConfig.FormatterSettings)
	}

	// In whatever case the key is written: the settings name it once, and
	// a second key beside it is the factory's to refuse.
	var given any

	named := false

	for key, value := range settings {
		if !strings.EqualFold(key, "line_ending") {
			continue
		}

		if value == nil {
			settings[key] = c.Config.LineEnding
		}

		named, given = true, settings[key]
	}

	if !named {
		settings["line_ending"], given = c.Config.LineEnding, c.Config.LineEnding
	}

	factory, err := c.Registry.GetFactory(factoryType)
	if err != nil {
		return nil, "", err
	}

	formatter, err := factory.NewFormatter(settings)
	if err != nil {
		return nil, "", err
	}

	// A string, or the factory refused it.
	return formatter, yamlfmt.LineBreakStyle(fmt.Sprint(given)), nil
}

func (c *Command) makePathCollector() (yamlfmt.PathCollector, error) {
	switch c.Config.MatchType {
	case yamlfmt.MatchTypeDoublestar:
		return &yamlfmt.DoublestarCollector{
			Include: c.Config.Include,
			Exclude: c.Config.Exclude,
		}, nil
	case yamlfmt.MatchTypeGitignore:
		files := c.Config.Include
		if len(files) == 0 {
			files = []string{yamlfmt.DefaultPatternFile}
		}

		patternFile, err := yamlfmt.NewPatternFileCollector(files...)
		if err != nil {
			return nil, fmt.Errorf("NewPatternFile(%q): %w", files, err)
		}

		return patternFile, nil
	case yamlfmt.MatchTypeStandard, "":
		return &yamlfmt.FilepathCollector{
			Include:    c.Config.Include,
			Exclude:    c.Config.Exclude,
			Extensions: c.Config.Extensions,
		}, nil
	default:
		return nil, fmt.Errorf("unknown match_type %q: it is one of %s, %s, %s", c.Config.MatchType,
			yamlfmt.MatchTypeStandard, yamlfmt.MatchTypeDoublestar, yamlfmt.MatchTypeGitignore)
	}
}

func (c *Command) makeAnalyzer() (yamlfmt.ContentAnalyzer, error) {
	analyzer, err := yamlfmt.NewBasicContentAnalyzer(c.Config.RegexExclude)
	if err != nil {
		return nil, fmt.Errorf("regex_exclude: %w", err)
	}

	return analyzer, nil
}

func readFromStdin() ([]byte, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, fmt.Errorf("read stdin: %w", err)
	}

	return data, nil
}
