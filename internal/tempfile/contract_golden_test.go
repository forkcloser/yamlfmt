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

package tempfile_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/tempfile"
)

// write makes a directory holding files, name to content.
func write(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()

	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

// compare is CompareDirectory of a result against a golden tree.
func compare(t *testing.T, golden, result map[string]string) error {
	t.Helper()

	resultDir := write(t, result)

	return tempfile.GoldenCtx{GoldenDir: write(t, golden), ResultDir: resultDir}.CompareDirectory(resultDir)
}

// TestContractCompareDirectoryComparesTheTrees: the result is the golden tree
// when it holds the same files at the same places with the same content, and
// not otherwise. A comparison by file name alone takes a tree that lost a
// file for the whole one as soon as another file has its name.
func TestContractCompareDirectoryComparesTheTrees(t *testing.T) {
	t.Parallel()

	whole := map[string]string{"a.yaml": "a: 1\n", "sub/a.yaml": "b: 2\n", "sub/deep/c.yaml": "c: 3\n"}

	if err := compare(t, whole, whole); err != nil {
		t.Errorf("the same tree: %v", err)
	}

	for name, result := range map[string]map[string]string{
		"a file missing whose name another has": {"a.yaml": "a: 1\n", "sub/deep/c.yaml": "c: 3\n"},
		"a file at another place":               {"a.yaml": "a: 1\n", "a/a.yaml": "b: 2\n", "sub/deep/c.yaml": "c: 3\n"},
		"a file too many":                       {"a.yaml": "a: 1\n", "sub/a.yaml": "b: 2\n", "sub/deep/c.yaml": "c: 3\n", "d.yaml": ""},
		"two files with each other's content":   {"a.yaml": "b: 2\n", "sub/a.yaml": "a: 1\n", "sub/deep/c.yaml": "c: 3\n"},
		"nothing":                               {},
	} {
		if err := compare(t, whole, result); err == nil {
			t.Errorf("%s: taken for the golden tree", name)
		}
	}
}

// TestContractCompareDirectoryNamesEveryFileThatDiffers: one run tells all
// that is wrong, not the first file the walk met.
func TestContractCompareDirectoryNamesEveryFileThatDiffers(t *testing.T) {
	t.Parallel()

	err := compare(t,
		map[string]string{"a.yaml": "a: 1\n", "b.yaml": "b: 2\n", "c.yaml": "c: 3\n"},
		map[string]string{"a.yaml": "a: 0\n", "b.yaml": "b: 2\n", "c.yaml": "c: 0\n"},
	)
	if err == nil {
		t.Fatal("two files differ and the trees are taken for the same")
	}

	for _, name := range []string{"a.yaml", "c.yaml"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s differs and is not named in: %v", name, err)
		}
	}

	if strings.Contains(err.Error(), "b.yaml") {
		t.Errorf("b.yaml does not differ and is named in: %v", err)
	}
}

// TestContractCompareDirectoryFailsOnADirectoryThatIsNotThere: a golden or a
// result directory that does not exist is an error, not a crash.
func TestContractCompareDirectoryFailsOnADirectoryThatIsNotThere(t *testing.T) {
	t.Parallel()

	there := write(t, map[string]string{"a.yaml": "a: 1\n"})
	missing := filepath.Join(t.TempDir(), "missing")

	if err := (tempfile.GoldenCtx{GoldenDir: missing, ResultDir: there}).CompareDirectory(there); err == nil {
		t.Error("a golden directory that is not there: no error")
	}

	if err := (tempfile.GoldenCtx{GoldenDir: there, ResultDir: missing}).CompareDirectory(missing); err == nil {
		t.Error("a result directory that is not there: no error")
	}
}

// TestContractUpdateWritesGoldensAsData: a golden the update writes is a
// file nothing runs, whatever the mode of the result it is copied from: an
// update that changes no content changes no mode either.
func TestContractUpdateWritesGoldensAsData(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("no execute bit to hold")
	}

	result := write(t, map[string]string{"a.yaml": "a: 1\n", "sub/b.yaml": "b: 2\n"})
	golden := filepath.Join(t.TempDir(), "golden")

	for _, name := range []string{"a.yaml", "sub/b.yaml"} {
		if err := os.Chmod(filepath.Join(result, filepath.FromSlash(name)), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	update := tempfile.GoldenCtx{GoldenDir: golden, ResultDir: result, Update: true}

	if err := update.CompareDirectory(result); err != nil {
		t.Fatal(err)
	}

	if err := update.CompareGoldenFile("stdout.txt", []byte("out\n")); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"a.yaml", "sub/b.yaml", "stdout.txt"} {
		info, err := os.Stat(filepath.Join(golden, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}

		if info.Mode().Perm()&0o111 != 0 {
			t.Errorf("%s: written %v; want no execute bit", name, info.Mode().Perm())
		}
	}
}
