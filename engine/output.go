// Copyright 2024 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package engine

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/internal/gitlab"
)

type EngineOutputFormat string

const (
	EngineOutputDefault   EngineOutputFormat = "default"
	EngineOutputSingeLine EngineOutputFormat = "line"
	EngineOutputGitlab    EngineOutputFormat = "gitlab"
)

func getEngineOutput(
	t EngineOutputFormat,
	operation yamlfmt.Operation,
	files yamlfmt.FileDiffs,
	quiet, verbose bool,
) (fmt.Stringer, error) {
	switch t {
	case EngineOutputDefault, "":
		return engineOutput{Operation: operation, Files: files, Quiet: quiet, Verbose: verbose}, nil
	case EngineOutputSingeLine:
		return engineOutputSingleLine{Operation: operation, Files: files, Quiet: quiet}, nil
	case EngineOutputGitlab:
		return engineOutputGitlab{Operation: operation, Files: files, Compact: quiet}, nil

	}

	return nil, fmt.Errorf("unknown output_format %q: it is one of %s, %s, %s", t,
		EngineOutputDefault, EngineOutputSingeLine, EngineOutputGitlab)
}

// usable is asked before a file is read: an unknown format found when there
// is something to print is found after Format has rewritten the files, and
// not at all when no file differs.
func (t EngineOutputFormat) usable() error {
	_, err := getEngineOutput(t, yamlfmt.OperationFormat, nil, false, false)

	return err
}

type engineOutput struct {
	Operation yamlfmt.Operation
	Files     yamlfmt.FileDiffs
	Quiet     bool
	Verbose   bool
}

func (eo engineOutput) String() string {
	if eo.Operation == yamlfmt.OperationFormat {
		// Formatting only produces output in verbose mode.
		if !eo.Verbose {
			return ""
		}

		return "The following files were modified:\n" + eo.Files.StrOutputQuiet()
	}

	if eo.Files.ChangedCount() == 0 {
		// A lint that finds nothing says nothing; a dry run says so.
		if eo.Quiet || eo.Operation != yamlfmt.OperationDry {
			return ""
		}

		return "No files will be changed.\n"
	}

	var result string
	if header := eo.header(); header != "" {
		result = header + "\n\n"
	}

	if eo.Quiet {
		return result + eo.Files.StrOutputQuiet()
	}

	return result + eo.Files.StrOutput() + "\n"
}

// header is the line above the files that differ.
func (eo engineOutput) header() string {
	switch {
	case eo.Operation == yamlfmt.OperationLint && eo.Quiet:
		return "The following files had formatting differences:"
	case eo.Operation == yamlfmt.OperationLint:
		return "The following formatting differences were found:"
	case eo.Quiet:
		return "The following files would be formatted:"
	default:
		return ""
	}
}

type engineOutputSingleLine struct {
	Operation yamlfmt.Operation
	Files     yamlfmt.FileDiffs
	Quiet     bool
}

// String names the files whose formatting differs, one per line, in path
// order; a file already formatted is not a finding.
func (eosl engineOutputSingleLine) String() string {
	paths := make([]string, 0, len(eosl.Files))

	for _, fileDiff := range eosl.Files {
		if fileDiff.Diff != nil && fileDiff.Diff.Changed() {
			paths = append(paths, fileDiff.Path)
		}
	}

	slices.Sort(paths)

	var msg strings.Builder
	for _, path := range paths {
		msg.WriteString(path + ": formatting difference found\n")
	}

	return msg.String()
}

type engineOutputGitlab struct {
	Operation yamlfmt.Operation
	Files     yamlfmt.FileDiffs
	Compact   bool
}

func (eo engineOutputGitlab) String() string {
	// Not nil: a report with no finding is the array [], a file a reader of
	// JSON takes.
	findings := []gitlab.CodeQuality{}

	for _, file := range eo.Files {
		if cq, ok := gitlab.NewCodeQuality(*file); ok {
			findings = append(findings, cq)
		}
	}

	slices.SortFunc(findings, func(a, b gitlab.CodeQuality) int {
		return strings.Compare(a.Location.Path, b.Location.Path)
	})

	var b strings.Builder

	enc := json.NewEncoder(&b)

	if !eo.Compact {
		enc.SetIndent("", "  ")
	}

	if err := enc.Encode(findings); err != nil {
		panic(err)
	}

	return b.String()
}
