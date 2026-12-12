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

package yamlfmt_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// TestContractAnalyzerAnswersInPathOrder: the paths kept, the paths left out
// and the errors come back in path order whatever order the paths were given
// in, and a path given twice is kept once.
func TestContractAnalyzerAnswersInPathOrder(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	var given, wantKept, wantExcluded, wantMissing []string

	for i := range 60 {
		path := filepath.Join(dir, fmt.Sprintf("f%02d.yaml", i))

		switch i % 3 {
		case 0:
			wantKept = append(wantKept, path)

			if err := os.WriteFile(path, []byte("a: 1\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		case 1:
			wantExcluded = append(wantExcluded, path)

			if err := os.WriteFile(path, []byte("# GENERATED\na: 1\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		default:
			// Not written: an error, and still a path for the engine to report.
			wantKept = append(wantKept, path)
			wantMissing = append(wantMissing, path)
		}

		// Given from the last to the first, and each one twice.
		given = append([]string{path, path}, given...)
	}

	analyzer, err := yamlfmt.NewBasicContentAnalyzer([]string{"GENERATED"})
	if err != nil {
		t.Fatal(err)
	}

	kept, excluded, err := analyzer.ExcludePathsByContent(given)

	if !slices.Equal(kept, wantKept) {
		t.Errorf("kept %v, want %v", kept, wantKept)
	}

	if !slices.Equal(excluded, wantExcluded) {
		t.Errorf("excluded %v, want %v", excluded, wantExcluded)
	}

	if err == nil {
		t.Fatal("20 files are missing and there is no error")
	}

	var missing []string

	for line := range strings.SplitSeq(err.Error(), "\n") {
		if _, path, found := strings.Cut(line, "open "); found {
			path, _, _ = strings.Cut(path, ": ")
			missing = append(missing, path)
		}
	}

	if !slices.Equal(missing, wantMissing) {
		t.Errorf("errors for %v, want %v, in: %v", missing, wantMissing, err)
	}
}
