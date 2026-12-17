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

// The gitignore files of a tree, layered as git layers them.

package gitignore_test

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/gitignore"
)

// layering is the gitignore files of a tree, and paths with the pattern
// that decides for each and the directory of that pattern's file: both
// empty for a path no pattern matches.
type layering struct {
	question

	decided [][2]string
}

// layerings is the recorded readings of trees.
func layerings() map[string]layering {
	return map[string]layering{
		"a file nearer to the path decides before one above it": {
			question{
				"x.yaml\n*.tmp.yaml\nsub/deep/top.yaml\n",
				[]string{
					"x.yaml", "y.yaml", "sub/x.yaml", "sub/y.yaml", "sub/deep/x.yaml", "sub/deep/y.yaml",
					"sub/deep/z.yaml", "sub/deep/top.yaml", "sub/deep/w.yaml", "sub/deep/a.tmp.yaml", "sub/a.tmp.yaml",
					"other/x.yaml", "other/y.yaml",
				},
				map[string]string{
					"sub":      "y.yaml\n!x.yaml\ndeep/z.yaml\n",
					"sub/deep": "!y.yaml\nw.yaml\n!*.tmp.yaml\n",
				},
			},
			[][2]string{
				{"x.yaml", ""},
				{"", ""},
				{"!x.yaml", "sub"},
				{"y.yaml", "sub"},
				{"!x.yaml", "sub"},
				{"!y.yaml", "sub/deep"},
				{"deep/z.yaml", "sub"},
				{"sub/deep/top.yaml", ""},
				{"w.yaml", "sub/deep"},
				{"!*.tmp.yaml", "sub/deep"},
				{"*.tmp.yaml", ""},
				{"x.yaml", ""},
				{"", ""},
			},
		},
		"a pattern starts at the directory of its file": {
			question{
				"/a.yaml\nsub/b.yaml\n",
				[]string{
					"a.yaml",
					"sub/a.yaml",
					"sub/b.yaml",
					"sub/sub/b.yaml",
					"sub/deep/a.yaml",
					"sub/c/d.yaml",
					"c/d.yaml",
				},
				map[string]string{"sub": "/a.yaml\nsub/b.yaml\nc/d.yaml\n"},
			},
			[][2]string{
				{"/a.yaml", ""},
				{"/a.yaml", "sub"},
				{"sub/b.yaml", ""},
				{"sub/b.yaml", "sub"},
				{"", ""},
				{"c/d.yaml", "sub"},
				{"", ""},
			},
		},
		"under an ignored directory no file is asked": {
			question{
				"out/\n",
				[]string{
					"out/",
					"out/a.yaml",
					"out/in/a.yaml",
					"sub/gen/",
					"sub/gen/a.yaml",
					"sub/gen/in/b.yaml",
					"sub/a.yaml",
				},
				map[string]string{
					"out":        "!a.yaml\n!*\n",
					"out/in":     "!a.yaml\n",
					"sub":        "gen/\n",
					"sub/gen":    "!*\n",
					"sub/gen/in": "!b.yaml\n",
				},
			},
			[][2]string{
				{"out/", ""}, {"out/", ""}, {"out/", ""}, {"gen/", "sub"}, {"gen/", "sub"}, {"gen/", "sub"}, {"", ""},
			},
		},
		"a nearer file brings back a directory, and what is under it": {
			question{
				"build/\n*.gen.yaml\n",
				[]string{
					"build/", "build/a.yaml", "sub/build/", "sub/build/a.yaml", "sub/build/b.gen.yaml",
					"sub/other/build/", "sub/other/build/a.yaml",
				},
				map[string]string{"sub": "!/build/\n"},
			},
			[][2]string{
				{"build/", ""},
				{"build/", ""},
				{"!/build/", "sub"},
				{"", ""},
				{"*.gen.yaml", ""},
				{"build/", ""},
				{"build/", ""},
			},
		},
		"a directory's own file does not decide for the directory": {
			question{
				"",
				[]string{"sub/", "sub/sub/", "sub/a.yaml"},
				map[string]string{"sub": "sub/\n*\n"},
			},
			[][2]string{{"", ""}, {"*", "sub"}, {"*", "sub"}},
		},
	}
}

// decided is the verdict of tree for path, a directory when it ends with a
// slash: the pattern as it is written, and the directory of its file.
func decided(t *testing.T, tree *gitignore.Tree, path string) [2]string {
	t.Helper()

	path, dir := strings.CutSuffix(path, "/")

	verdict, err := tree.Ignores(path, dir)
	if err != nil {
		t.Fatal(err)
	}

	if verdict.Pattern == nil {
		if verdict.Ignored() || verdict.Dir != "" {
			t.Errorf("no pattern for %q, and a verdict all the same: %+v", path, verdict)
		}

		return [2]string{}
	}

	if verdict.Ignored() == verdict.Pattern.Negated {
		t.Errorf("%q is decided by %q, and ignored: %v", path, verdict.Pattern.Line, verdict.Ignored())
	}

	return [2]string{verdict.Pattern.Line, verdict.Dir}
}

// TestContractLayerings: the gitignore files of a tree are layered as git
// layers them, whatever the order the paths are asked in.
func TestContractLayerings(t *testing.T) {
	t.Parallel()

	for name, layering := range layerings() {
		root := t.TempDir()
		plant(t, root, layering.question)

		for _, order := range []string{"down", "up"} {
			tree := gitignore.NewTree(root, ".gitignore")

			for i := range layering.paths {
				if order == "up" {
					i = len(layering.paths) - 1 - i
				}

				if got := decided(t, tree, layering.paths[i]); got != layering.decided[i] {
					t.Errorf("%s, asked %s: %q decides for %q, want %q",
						name, order, got, layering.paths[i], layering.decided[i])
				}
			}
		}
	}
}

// TestContractLayeringsAsGit: git layers each of the recorded trees as it
// is recorded.
func TestContractLayeringsAsGit(t *testing.T) {
	t.Parallel()

	var (
		names     = make([]string, 0, len(layerings()))
		questions = make([]question, 0, len(layerings()))
	)

	for name, layering := range layerings() {
		names = append(names, name)
		questions = append(questions, layering.question)
	}

	for i, answers := range ask(t, questions) {
		layering := layerings()[names[i]]

		for j, answer := range answers {
			if got := [2]string{answer.pattern, answer.from}; got != layering.decided[j] ||
				answer.dir != strings.HasSuffix(layering.paths[j], "/") {
				t.Errorf("%s: git has %q decide for %q, a directory: %v; the record has %q",
					names[i], got, layering.paths[j], answer.dir, layering.decided[j])
			}
		}
	}
}

// TestContractAnyTreeAsGit: trees of gitignore files drawn at random are
// layered as git layers them, for paths drawn at random.
func TestContractAnyTreeAsGit(t *testing.T) {
	t.Parallel()

	var (
		// The same trees and paths at each run.
		random = rand.New(rand.NewPCG(78, 2026))
		pick   = func(from []string) string { return from[random.IntN(len(from))] }
		// Few names, and patterns made of them: a pattern drawn at random
		// matches a path often, in the file of more than one directory.
		names  = []string{"a", "a", "b", "b", "ab"}
		pieces = []string{"a", "a", "b", "b", "ab", "*", "*", "a*", "?", "**", "[ab]"}
		under  = func(elements int, from []string) string {
			path := make([]string, 0, elements)
			for range elements {
				path = append(path, pick(from))
			}

			return strings.Join(path, "/")
		}
		file = func() string {
			var file strings.Builder

			for range random.IntN(5) {
				file.WriteString([]string{"", "", "!"}[random.IntN(3)] + []string{"", "", "/"}[random.IntN(3)])
				file.WriteString(under(1+random.IntN(3), pieces))
				file.WriteString([]string{"", "", "/"}[random.IntN(3)] + "\n")
			}

			return file.String()
		}
		questions = make([]question, 0, rounds)
	)

	for range rounds {
		drawn := question{file: file(), under: map[string]string{}}

		for range random.IntN(6) {
			dir := under(1+random.IntN(3), names)
			drawn.under[dir] = file()
			drawn.paths = append(drawn.paths, dir+"/")
		}

		for len(drawn.paths) < 40 {
			drawn.paths = append(drawn.paths, under(1+random.IntN(5), names))
		}

		questions = append(questions, drawn)
	}

	root := t.TempDir()

	for i, answers := range ask(t, questions) {
		top := filepath.Join(root, strconv.Itoa(i))
		plant(t, top, questions[i])

		tree := gitignore.NewTree(top, ".gitignore")

		for j, answer := range answers {
			path := strings.TrimSuffix(questions[i].paths[j], "/")
			if answer.dir {
				path += "/"
			}

			if got, git := decided(t, tree, path), [2]string{answer.pattern, answer.from}; got != git {
				t.Errorf("%q decides for %q in %q under %q, git has %q",
					got, path, questions[i].file, questions[i].under, git)
			}
		}
	}
}

// TestContractATreeReadsRegularFiles: a gitignore that is no regular file
// has no pattern, as in git, which follows no link to one; one that cannot
// be read, or looked for, is an error, and no verdict.
func TestContractATreeReadsRegularFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	for _, dir := range []string{"linked", "directory/.gitignore", "closed", "shut", "plain"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	for name, mode := range map[string]os.FileMode{"patterns": 0o600, "plain/.gitignore": 0o600, "closed/.gitignore": 0} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("a.yaml\n"), mode); err != nil {
			t.Fatal(err)
		}
	}

	tree := gitignore.NewTree(root, ".gitignore")

	if got, want := decided(t, tree, "plain/a.yaml"), [2]string{"a.yaml", "plain"}; got != want {
		t.Errorf("a regular file: %q decides, want %q", got, want)
	}

	if got := decided(t, tree, "directory/a.yaml"); got != [2]string{} {
		t.Errorf("a gitignore that is a directory: %q decides, want no pattern", got)
	}

	// A link is not for every user to make on Windows.
	if err := os.Symlink(filepath.Join("..", "patterns"), filepath.Join(root, "linked", ".gitignore")); err == nil {
		if got := decided(t, tree, "linked/a.yaml"); got != [2]string{} {
			t.Errorf("a gitignore that is a link: %q decides, want no pattern", got)
		}
	}

	// Windows has no mode that closes a file to its owner, and the
	// superuser reads every file.
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return
	}

	if verdict, err := tree.Ignores("closed/a.yaml", false); err == nil {
		t.Errorf("a gitignore that cannot be read: %+v, want an error", verdict)
	}

	// The error is not a file with no pattern from then on.
	if verdict, err := tree.Ignores("closed/a.yaml", false); err == nil {
		t.Errorf("a gitignore that cannot be read, asked again: %+v, want an error", verdict)
	}

	shut := filepath.Join(root, "shut")

	if err := os.Chmod(shut, 0); err != nil {
		t.Fatal(err)
	}

	// The directory is removed with the others at the end of the test.
	t.Cleanup(func() { _ = os.Chmod(shut, 0o700) })

	if verdict, err := tree.Ignores("shut/a.yaml", false); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("a directory that cannot be looked in: %+v and the error %v, want the directory's", verdict, err)
	}
}
