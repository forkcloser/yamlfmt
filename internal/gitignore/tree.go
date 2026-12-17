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

package gitignore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/forkcloser/go-xos"
)

// Tree is the gitignore files of a directory and of every directory under
// it, as git layers them: the patterns of a file are for the paths under
// its own directory, and a file nearer to a path decides before one above
// it. A file is read once, when a path under its directory is first asked
// about. A Tree is not for use by several goroutines at once.
type Tree struct {
	top, name string
	lists     map[string]List
	dirs      map[string]Verdict
}

// Verdict is what the files of a Tree say of a path.
type Verdict struct {
	// Pattern is the pattern that decides: nil when none matches the path.
	Pattern *Pattern
	// Dir is the directory of the file the pattern is in, separated by
	// slashes and from the top of the tree: empty for the top itself.
	Dir string
}

// Ignored reports whether the path is ignored: a pattern decides for it,
// and is no negation.
func (v Verdict) Ignored() bool {
	return v.Pattern != nil && !v.Pattern.Negated
}

// NewTree is the files named name in top and in the directories under it.
func NewTree(top, name string) *Tree {
	return &Tree{top: top, name: name, lists: map[string]List{}, dirs: map[string]Verdict{}}
}

// Ignores gives git's verdict for path, which is separated by slashes and
// starts at the top of the tree; dir says that the path is a directory.
// The directories above the path are asked first, from the top: under one
// that is ignored no pattern brings a path back, and no file is read.
func (t *Tree) Ignores(path string, dir bool) (Verdict, error) {
	for i := range len(path) {
		if path[i] != '/' {
			continue
		}

		verdict, known := t.dirs[path[:i]]
		if !known {
			var err error

			if verdict, err = t.decides(path[:i], true); err != nil {
				return Verdict{}, err
			}

			t.dirs[path[:i]] = verdict
		}

		if verdict.Ignored() {
			return verdict, nil
		}
	}

	return t.decides(path, dir)
}

// decides asks the files of the directories above path, from the nearest
// to the top: the first that has a pattern for the path decides, by its
// last one, a negation included.
func (t *Tree) decides(path string, dir bool) (Verdict, error) {
	for end := len(path); end > 0; {
		end = strings.LastIndexByte(path[:end], '/')
		holder := path[:max(end, 0)]

		list, err := t.list(holder)
		if err != nil {
			return Verdict{}, err
		}

		if last := list.Last(path[end+1:], dir); last >= 0 {
			return Verdict{Pattern: &list[last], Dir: holder}, nil
		}
	}

	return Verdict{}, nil
}

// list is the patterns of the file of dir, none where there is no file.
func (t *Tree) list(dir string) (List, error) {
	if list, read := t.lists[dir]; read {
		return list, nil
	}

	var (
		list = List{}
		file = filepath.Join(t.top, filepath.FromSlash(dir), t.name)
	)

	// git reads a regular file, and follows no link to one: a link in a
	// tree may lead out of it.
	info, err := os.Lstat(file)

	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("gitignore: %w", err)
	case info.Mode().IsRegular():
		data, err := xos.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("gitignore: %w", err)
		}

		list = Parse(data)
	}

	t.lists[dir] = list

	return list, nil
}
