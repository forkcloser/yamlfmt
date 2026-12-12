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

package tempfile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/go-cmp/cmp"

	"github.com/forkcloser/go-xos"

	"github.com/forkcloser/yamlfmt/internal/collections"
)

type GoldenCtx struct {
	GoldenDir string
	ResultDir string
	Update    bool
}

func (g GoldenCtx) CompareGoldenFile(path string, gotContent []byte) error {
	// If we are updating, just rewrite the file.
	if g.Update {
		fmt.Println("writing file: ", path)
		return xos.WriteFile(g.goldenPath(path), gotContent, os.ModePerm)
	}

	// If we are not updating, check that the content is the same.
	goldenPath := g.goldenPath(path)

	expectedContent, err := xos.ReadFile(goldenPath)
	if err != nil {
		return fmt.Errorf("xos.ReadFile(%q): %w", goldenPath, err)
	}
	// Edge case for empty stdout.
	if gotContent == nil {
		gotContent = []byte{}
	}

	diff := cmp.Diff(string(gotContent), string(expectedContent))
	// If there is no diff between the content, nothing to do in either mode.
	if diff == "" {
		return nil
	}

	return &GoldenDiffError{path: g.basePath(path), diff: diff}
}

func (g GoldenCtx) CompareDirectory(resultPath string) error {
	// If in update mode, clobber the whole directory and recreate it with
	// the result of the test.
	if g.Update {
		return g.updateGoldenDirectory(resultPath)
	}

	// The files of each tree by their path from its root: two files of one
	// name in two directories are two files.
	resultFiles, err := filesUnder(resultPath)
	if err != nil {
		return err
	}

	goldenFiles, err := filesUnder(g.GoldenDir)
	if err != nil {
		return err
	}

	if !slices.Equal(goldenFiles, resultFiles) {
		return fmt.Errorf(
			"got different files in generated directory\nexpected: %v\nactual: %v",
			goldenFiles, resultFiles,
		)
	}

	compareErrors := collections.Errors{}

	for _, file := range resultFiles {
		gotContent, err := os.ReadFile(filepath.Join(resultPath, file))
		if err != nil {
			return fmt.Errorf("os.ReadFile(%q): %w", file, err)
		}

		if err := g.CompareGoldenFile(file, gotContent); err != nil {
			compareErrors = append(compareErrors, fmt.Errorf("CompareGoldenFile(%q): %w", file, err))
		}
	}

	return compareErrors.Combine()
}

// Given either a result or golden path, this will strip
// and give you the base.
func (g GoldenCtx) basePath(path string) string {
	if basePath, ok := strings.CutPrefix(path, g.GoldenDir); ok {
		return basePath
	}

	if basePath, ok := strings.CutPrefix(path, g.ResultDir); ok {
		return basePath
	}

	return path
}

func (g GoldenCtx) goldenPath(path string) string {
	return filepath.Join(g.GoldenDir, g.basePath(path))
}

func (g GoldenCtx) updateGoldenDirectory(resultPath string) error {
	// Clear the golden directory
	err := os.RemoveAll(g.GoldenDir)
	if err != nil {
		return fmt.Errorf("could not clear golden directory %s: %w", g.GoldenDir, err)
	}

	err = os.Mkdir(g.GoldenDir, os.ModePerm)
	if err != nil {
		return fmt.Errorf("could not recreate golden directory %s: %w", g.GoldenDir, err)
	}

	// Recreate the goldens directory
	paths, err := ReplicateDirectory(resultPath, g.GoldenDir)
	if err != nil {
		return err
	}

	return paths.CreateAll()
}

// filesUnder returns the files under dir by their path from it, in the
// walk's order, which is the same for two trees holding the same names.
func filesUnder(dir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		// The entry is nil when the walk could not read it.
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		file, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		files = append(files, file)

		return nil
	})

	return files, err
}

type GoldenDiffError struct {
	path string
	diff string
}

func (e *GoldenDiffError) Error() string {
	return fmt.Sprintf("golden: %s differed:\n%s", e.path, e.diff)
}
