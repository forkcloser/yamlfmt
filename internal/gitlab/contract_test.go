// Copyright 2026 Forkcloser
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

package gitlab_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/internal/gitlab"
)

func finding(t *testing.T, path, original, formatted string) gitlab.CodeQuality {
	t.Helper()

	found, ok := gitlab.NewCodeQuality(yamlfmt.FileDiff{
		Path: path,
		Diff: &yamlfmt.FormatDiff{Original: []byte(original), Formatted: []byte(formatted)},
	})
	if !ok {
		t.Fatalf("%s: no finding for %q formatted as %q", path, original, formatted)
	}

	if found.Location.Lines == nil || found.Location.Lines.End == nil {
		t.Fatalf("%s: a finding without its lines: %+v", path, found.Location)
	}

	return found
}

// TestContractFingerprintIsOnePerFile: GitLab shows the findings that share a
// fingerprint as one entry, so two files are two fingerprints even when their
// bytes are the same, and one file is one fingerprint however it was named.
func TestContractFingerprintIsOnePerFile(t *testing.T) {
	t.Parallel()

	const (
		messy = "a:   1\n"
		tidy  = "a: 1\n"
	)

	top := finding(t, "kustomization.yaml", messy, tidy)
	nested := finding(t, filepath.Join("overlay", "kustomization.yaml"), messy, tidy)

	if top.Fingerprint == nested.Fingerprint {
		t.Fatalf("two files of the same bytes share the fingerprint %s", top.Fingerprint)
	}

	dotted := finding(t, "."+string(filepath.Separator)+"kustomization.yaml", messy, tidy)
	if dotted.Fingerprint != top.Fingerprint {
		t.Fatalf("one file named two ways has two fingerprints: %s and %s", top.Fingerprint, dotted.Fingerprint)
	}

	other := finding(t, "kustomization.yaml", "a:    1\n", tidy)
	if other.Fingerprint == top.Fingerprint {
		t.Fatalf("two contents of one file share the fingerprint %s", top.Fingerprint)
	}

	// A path and a content that only join to the same bytes are not the same finding.
	if left, right := finding(
		t,
		"a",
		"b: 1",
		tidy,
	), finding(
		t,
		"ab",
		": 1",
		tidy,
	); left.Fingerprint == right.Fingerprint {
		t.Fatalf("%q with %q and %q with %q share the fingerprint %s", "a", "b: 1", "ab", ": 1", left.Fingerprint)
	}
}

// TestContractPathIsTheRepositorys: GitLab matches a finding to a file by a
// path relative to the repository, with forward slashes and no "./" before it.
func TestContractPathIsTheRepositorys(t *testing.T) {
	t.Parallel()

	sep := string(filepath.Separator)

	for given, want := range map[string]string{
		"ci.yaml":                              "ci.yaml",
		"." + sep + "ci.yaml":                  "ci.yaml",
		"deploy" + sep + "ci.yaml":             "deploy/ci.yaml",
		"." + sep + "deploy" + sep + "ci.yaml": "deploy/ci.yaml",
		"deploy" + sep + sep + "ci.yaml":       "deploy/ci.yaml",
		"deploy" + sep + "." + sep + "ci.yaml": "deploy/ci.yaml",
	} {
		if got := finding(t, given, "a:   1\n", "a: 1\n").Location.Path; got != want {
			t.Errorf("%q is reported as %q, want %q", given, got, want)
		}
	}
}

// TestContractLinesAreTheOriginals: the lines of a finding are lines of the
// file as it is, the first and the last one that formatting would not leave as
// they are; where formatting only adds lines, the line they are added at.
func TestContractLinesAreTheOriginals(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		original   string
		formatted  string
		begin, end int
	}{
		{"one line", "a:   1\n", "a: 1\n", 1, 1},
		{"one line of two", "a: 1\nb:   2\n", "a: 1\nb: 2\n", 2, 2},
		{"the first and the last of three", "a:   1\nb: 2\nc:   3\n", "a: 1\nb: 2\nc: 3\n", 1, 3},
		{"no final line break", "a: 1\nb: 2", "a: 1\nb: 2\n", 2, 2},
		{"a final line break too many", "a: 1\n\n", "a: 1\n", 2, 2},
		{"empty lines removed at the end", "a: 1\n\n\n\n", "a: 1\n", 2, 4},
		{"empty lines removed in the middle", "a: 1\n\n\n\nb: 2\nc: 3\n", "a: 1\n\nb: 2\nc: 3\n", 3, 4},
		{"lines removed at the start", "\n\na: 1\nb: 2\n", "a: 1\nb: 2\n", 1, 2},
		{"a line added in the middle", "a: 1\nb: 2\n", "a: 1\n---\nb: 2\n", 2, 2},
		{"a line added at the start", "a: 1\nb: 2\n", "---\na: 1\nb: 2\n", 1, 1},
		{"a line added at the end", "a: 1\nb: 2\n", "a: 1\nb: 2\nc: 3\n", 2, 2},
		{"a line that becomes three", "a: [1, 2]\nb: 3\n", "a:\n  - 1\n  - 2\nb: 3\n", 1, 1},
		{"three lines that become one", "a:\n  - 1\n  - 2\nb: 3\n", "a: [1, 2]\nb: 3\n", 1, 3},
		{"repeated lines, one removed", "- a\n- a\n- a\n", "- a\n- a\n", 3, 3},
		{"carriage returns removed", "a: 1\r\nb: 2\r\n", "a: 1\nb: 2\n", 1, 2},
		{"everything removed", "a: 1\nb: 2\n", "", 1, 2},
		{"nothing to start with", "", "a: 1\n", 1, 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			lines := finding(t, "a.yaml", test.original, test.formatted).Location.Lines

			if lines.Begin != test.begin || *lines.End != test.end {
				t.Errorf("%q formatted as %q: lines %d to %d, want %d to %d",
					test.original, test.formatted, lines.Begin, *lines.End, test.begin, test.end)
			}

			// A file has a first line to report on even when it is empty.
			last := strings.Count(test.original, "\n")
			if !strings.HasSuffix(test.original, "\n") {
				last++
			}

			if lines.Begin < 1 || lines.Begin > *lines.End || *lines.End > last {
				t.Errorf(
					"%q has %d lines; the finding is on lines %d to %d",
					test.original,
					last,
					lines.Begin,
					*lines.End,
				)
			}
		})
	}
}
