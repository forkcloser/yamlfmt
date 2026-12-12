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

package engine_test

import (
	"os"
	"testing"

	"github.com/forkcloser/yamlfmt/engine"
)

// TestContractAnUnknownOutputFormatIsRefusedBeforeAnyWork: an output format
// the engine does not have is an error whether or not a file differs, and
// Format answers it before it rewrites a file. The zero value is the default
// format.
func TestContractAnUnknownOutputFormatIsRefusedBeforeAnyWork(t *testing.T) {
	t.Parallel()

	const (
		messy = "a:   1\n"
		tidy  = "a: 1\n"
	)

	for _, content := range []string{messy, tidy} {
		for _, format := range []engine.EngineOutputFormat{"bogus", "Default", " "} {
			paths := writeFiles(t, t.TempDir(), map[string]string{"a.yaml": content})
			eng := lintEngine(t, format)

			if out, _, err := eng.Lint(paths); err == nil {
				t.Errorf("Lint of %q with the format %q: %v and no error", content, format, out)
			}

			if out, err := eng.DryRun(paths); err == nil {
				t.Errorf("DryRun of %q with the format %q: %v and no error", content, format, out)
			}

			if out, err := eng.Format(paths); err == nil {
				t.Errorf("Format of %q with the format %q: %v and no error", content, format, out)
			}

			got, err := os.ReadFile(paths[0])
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != content {
				t.Errorf("Format with the format %q rewrote %q as %q", format, content, got)
			}
		}
	}
}

// TestContractTheZeroOutputFormatIsTheDefaultOne: an engine made without a
// format prints what one made with the default format prints.
func TestContractTheZeroOutputFormatIsTheDefaultOne(t *testing.T) {
	t.Parallel()

	paths := writeFiles(t, t.TempDir(), map[string]string{"a.yaml": "a:   1\n", "b.yaml": "b: 1\n"})

	want, differs, err := lintEngine(t, engine.EngineOutputDefault).Lint(paths)
	if err != nil || !differs {
		t.Fatalf("the default format: %v, %v, %v", want, differs, err)
	}

	got, differs, err := lintEngine(t, "").Lint(paths)
	if err != nil || !differs {
		t.Fatalf("the zero format: %v, %v, %v", got, differs, err)
	}

	if got.String() != want.String() {
		t.Errorf("the zero format prints %q, the default one %q", got.String(), want.String())
	}

	if out, err := lintEngine(t, "").Format(paths); err != nil {
		t.Errorf("Format with the zero format: %v, %v", out, err)
	}
}
