// Copyright 2024 GitLab, Inc.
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

// Package gitlab generates GitLab Code Quality reports.
package gitlab

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"

	"github.com/forkcloser/yamlfmt"
)

// CodeQuality represents a single code quality finding.
//
// Documentation: https://docs.gitlab.com/ee/ci/testing/code_quality.html#code-quality-report-format
type CodeQuality struct {
	Description string   `json:"description,omitempty"`
	Name        string   `json:"check_name,omitempty"` //nolint:tagliatelle // GitLab's report format names the field check_name
	Fingerprint string   `json:"fingerprint,omitempty"`
	Severity    Severity `json:"severity,omitempty"`
	Location    Location `json:"location,omitempty"`
}

// Location is the location of a Code Quality finding.
type Location struct {
	Path  string `json:"path,omitempty"`
	Lines *Lines `json:"lines,omitempty"`
}

// Lines follows the GitLab Code Quality schema.
type Lines struct {
	Begin int  `json:"begin"`
	End   *int `json:"end,omitempty"`
}

// NewCodeQuality creates a new CodeQuality object from a yamlfmt.FileDiff.
//
// If the file did not change, i.e. the diff is empty, an empty struct and false is returned.
func NewCodeQuality(diff yamlfmt.FileDiff) (CodeQuality, bool) {
	if !diff.Diff.Changed() {
		return CodeQuality{}, false
	}

	// GitLab matches a finding to a file by this path: no "./" before it, forward slashes.
	path := filepath.ToSlash(filepath.Clean(diff.Path))
	begin, end := changedLines(diff.Diff.Original, diff.Diff.Formatted)

	return CodeQuality{
		Description: "Not formatted correctly, run yamlfmt to resolve.",
		Name:        "yamlfmt",
		Fingerprint: fingerprint(path, diff.Diff.Original),
		Severity:    Major,
		Location: Location{
			Path: path,
			Lines: &Lines{
				Begin: begin,
				End:   &end,
			},
		},
	}, true
}

// changedLines returns the first and the last line of original that formatted
// does not keep as it is. Where formatted only adds lines, both are the line
// they are added at, or the last line when they are added after it: a line the
// file does not have is nowhere to show a finding.
func changedLines(original, formatted []byte) (begin, end int) {
	was, now := lines(original), lines(formatted)

	head := 0
	for head < len(was) && head < len(now) && bytes.Equal(was[head], now[head]) {
		head++
	}

	tail := 0
	for tail < len(was)-head && tail < len(now)-head && bytes.Equal(was[len(was)-1-tail], now[len(now)-1-tail]) {
		tail++
	}

	begin = min(head+1, len(was))
	end = max(len(was)-tail, begin)

	return begin, end
}

// lines returns the lines of text, of which there is always one: an empty file
// has a first line as far as a report goes.
func lines(text []byte) [][]byte {
	return bytes.Split(bytes.TrimSuffix(text, []byte("\n")), []byte("\n"))
}

// fingerprint identifies the finding of one file. GitLab shows the findings
// that share a fingerprint as a single entry, so the path is part of it: two
// files often hold the same bytes.
func fingerprint(path string, original []byte) string {
	hash := sha256.New()

	hash.Write([]byte(path))
	// No path holds a zero byte, so no path and content read as another pair.
	hash.Write([]byte{0})
	hash.Write(original)

	return hex.EncodeToString(hash.Sum(nil))
}

// Severity is the severity of a code quality finding.
type Severity string

const (
	Info     Severity = "info"
	Minor    Severity = "minor"
	Major    Severity = "major"
	Critical Severity = "critical"
	Blocker  Severity = "blocker"
)
