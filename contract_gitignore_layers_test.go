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
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/forkcloser/yamlfmt"
)

// planted writes files, name to content, under a new directory, and
// returns it.
func planted(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()

	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

// keptFrom runs ExcludeWithGitignore in the directory dir of root, on the
// paths of root given as they are named from there, and then as absolute
// ones: it returns what is kept, as paths of root, and fails when the two
// differ.
func keptFrom(t *testing.T, root, dir, gitignore string, paths []string) []string {
	t.Helper()

	t.Chdir(filepath.Join(root, filepath.FromSlash(dir)))

	var kept [2][]string

	for form := range kept {
		given := make([]string, 0, len(paths))
		names := map[string]string{}

		for _, path := range paths {
			name := filepath.Join(root, filepath.FromSlash(path))

			if form == 0 {
				var err error

				if name, err = filepath.Rel(filepath.Join(root, filepath.FromSlash(dir)), name); err != nil {
					t.Fatal(err)
				}
			}

			given = append(given, name)
			names[name] = path
		}

		got, err := yamlfmt.ExcludeWithGitignore(gitignore, given)
		if err != nil {
			t.Fatal(err)
		}

		for _, name := range got {
			kept[form] = append(kept[form], names[name])
		}
	}

	if !slices.Equal(kept[0], kept[1]) {
		t.Errorf("from %q: relative paths keep %v, absolute ones %v", dir, kept[0], kept[1])
	}

	return kept[0]
}

// TestContractEveryGitignoreOfARepositoryApplies: gitignore_excludes drops
// the files git ignores by the gitignore of each directory above them,
// from the top of the repository: the nearest file with a pattern for a
// path decides, a pattern starts at the directory of its file, and the
// verdict is the same wherever in the repository the command runs.
//
//nolint:paralleltest // keptFrom changes the working directory
func TestContractEveryGitignoreOfARepositoryApplies(t *testing.T) {
	root := planted(t, map[string]string{
		".gitignore":               "x.yaml\n/top.yaml\nout/\n",
		"repo/.git/HEAD":           "",
		"repo/.gitignore":          "x.yaml\n*.tmp.yaml\nsub/deep/top.yaml\nout/\ndir.yaml/\n",
		"repo/sub/.gitignore":      "y.yaml\n!x.yaml\n/rooted.yaml\ndeep/z.yaml\n",
		"repo/sub/deep/.gitignore": "!y.yaml\nw.yaml\n!a.tmp.yaml\n",
		"repo/out/.gitignore":      "!keep.yaml\n",
		"repo/sub/out/.gitignore":  "!keep.yaml\n",
		"repo/other/y.yaml":        "",
	})

	paths := []string{
		// Outside the repository, where its files have no say; the one
		// above it has none in it.
		"x.yaml", "top.yaml", "other/x.yaml",
		"repo/x.yaml", "repo/y.yaml", "repo/top.yaml", "repo/rooted.yaml", "repo/a.tmp.yaml", "repo/out/keep.yaml",
		// A file, which a pattern for directories does not match.
		"repo/dir.yaml",
		"repo/sub/x.yaml", "repo/sub/y.yaml", "repo/sub/rooted.yaml", "repo/sub/a.tmp.yaml", "repo/sub/out/keep.yaml",
		"repo/sub/deep/x.yaml", "repo/sub/deep/y.yaml", "repo/sub/deep/z.yaml", "repo/sub/deep/w.yaml",
		"repo/sub/deep/top.yaml", "repo/sub/deep/rooted.yaml", "repo/sub/deep/a.tmp.yaml", "repo/sub/deep/b.tmp.yaml",
		"repo/other/x.yaml", "repo/other/y.yaml",
	}

	want := []string{
		"x.yaml", "top.yaml", "other/x.yaml",
		"repo/y.yaml", "repo/top.yaml", "repo/rooted.yaml", "repo/dir.yaml",
		"repo/sub/x.yaml",
		"repo/sub/deep/x.yaml", "repo/sub/deep/y.yaml", "repo/sub/deep/rooted.yaml", "repo/sub/deep/a.tmp.yaml",
		"repo/other/y.yaml",
	}

	for _, dir := range []string{"repo", "repo/sub", "repo/sub/deep", "repo/other", "repo/out"} {
		if got := keptFrom(t, root, dir, ".gitignore", paths); !slices.Equal(got, want) {
			t.Errorf("from %q: kept %v, want %v", dir, got, want)
		}
	}
}

// TestContractAGitignoreNameIsEveryDirectorys: a gitignore_path that is a
// file name is the name of the file of every directory, whatever the name;
// a path with a directory in it, or an absolute one, is one file, and the
// files of that name under its directory are not read.
//
//nolint:paralleltest // keptFrom changes the working directory
func TestContractAGitignoreNameIsEveryDirectorys(t *testing.T) {
	root := planted(t, map[string]string{
		".git/HEAD":       "",
		".ignored":        "a.yaml\n",
		"sub/.ignored":    "b.yaml\n!a.yaml\n",
		"conf/.ignored":   "c.yaml\n",
		"conf/x/.ignored": "d.yaml\n",
	})

	paths := []string{
		"a.yaml", "b.yaml", "c.yaml", "sub/a.yaml", "sub/b.yaml", "conf/c.yaml", "conf/x/c.yaml", "conf/x/d.yaml",
	}

	for gitignore, want := range map[string][]string{
		".ignored":                              {"b.yaml", "c.yaml", "sub/a.yaml"},
		filepath.Join("conf", ".ignored"):       {"a.yaml", "b.yaml", "c.yaml", "sub/a.yaml", "sub/b.yaml", "conf/x/d.yaml"},
		filepath.Join(root, "conf", ".ignored"): {"a.yaml", "b.yaml", "c.yaml", "sub/a.yaml", "sub/b.yaml", "conf/x/d.yaml"},
		filepath.Join(root, ".ignored"):         {"b.yaml", "c.yaml", "sub/b.yaml", "conf/c.yaml", "conf/x/c.yaml", "conf/x/d.yaml"},
		".gitignore":                            paths,
		filepath.Join("conf", ".gitignore"):     paths,
	} {
		if got := keptFrom(t, root, "", gitignore, paths); !slices.Equal(got, want) {
			t.Errorf("%q: kept %v, want %v", gitignore, got, want)
		}
	}
}

// TestContractGitignoresWithNoRepository: where no directory holds .git,
// the files of every directory above the working one apply as well as
// those under it, so that a tree gives one verdict wherever the command
// runs in it.
//
//nolint:paralleltest // keptFrom changes the working directory
func TestContractGitignoresWithNoRepository(t *testing.T) {
	root := planted(t, map[string]string{
		".gitignore":          "x.gitignored.yaml\n",
		"sub/.gitignore":      "y.gitignored.yaml\n",
		"sub/deep/.gitignore": "!x.gitignored.yaml\nz.gitignored.yaml\n",
	})

	paths := []string{
		"x.gitignored.yaml", "y.gitignored.yaml", "sub/x.gitignored.yaml", "sub/y.gitignored.yaml",
		"sub/deep/x.gitignored.yaml", "sub/deep/y.gitignored.yaml", "sub/deep/z.gitignored.yaml", "sub/deep/kept.yaml",
	}

	want := []string{"y.gitignored.yaml", "sub/deep/x.gitignored.yaml", "sub/deep/kept.yaml"}

	for _, dir := range []string{"", "sub", "sub/deep"} {
		if got := keptFrom(t, root, dir, ".gitignore", paths); !slices.Equal(got, want) {
			t.Errorf("from %q: kept %v, want %v", dir, got, want)
		}
	}
}

// TestContractAGitignoreThatCannotBeReadFailsTheRun: a verdict that needs
// a file that cannot be read is an error, not a file kept.
func TestContractAGitignoreThatCannotBeReadFailsTheRun(t *testing.T) {
	// Windows has no mode that closes a file to its owner, and the
	// superuser reads every file.
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("no file is closed to this user")
	}

	root := planted(t, map[string]string{".git/HEAD": "", ".gitignore": "", "sub/.gitignore": "a.yaml\n"})

	if err := os.Chmod(filepath.Join(root, "sub", ".gitignore"), 0); err != nil {
		t.Fatal(err)
	}

	t.Chdir(root)

	got, err := yamlfmt.ExcludeWithGitignore(".gitignore", []string{"b.yaml", filepath.Join("sub", "a.yaml")})
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("kept %v with the error %v, want the error of the file that is closed", got, err)
	}
}
