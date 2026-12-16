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

// Package gitignore reads the patterns of a gitignore file as git does:
// byte for byte, the last pattern that matches a path deciding for it.
package gitignore

import (
	"bytes"
	"strings"
)

// Pattern is one line of a gitignore file that is a pattern.
type Pattern struct {
	// Line is the pattern as written, its negation included.
	Line string
	// Negated is a pattern that takes back what the ones before it matched.
	Negated bool

	// directory is a pattern written with a slash at its end: it matches
	// directories and nothing else.
	directory bool
	// rooted is a pattern with a slash before its end: it is matched
	// against the whole path. Another is matched against the last element
	// of the path, at any depth.
	rooted bool
	glob   glob
}

// List is the patterns of a gitignore file, in its order.
type List []Pattern

// Parse reads the patterns of a gitignore file. No line is refused: one
// git reads as a pattern that matches nothing is left out.
func Parse(data []byte) List {
	list := List{}

	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))

	for len(data) > 0 {
		var line []byte

		line, data, _ = bytes.Cut(data, []byte("\n"))

		// A comment is told on the line as written: a space before the
		// hash makes it a pattern.
		if len(line) == 0 || line[0] == '#' {
			continue
		}

		line = bytes.TrimSuffix(line, []byte("\r"))

		if end := bytes.IndexByte(line, 0); end >= 0 {
			line = line[:end]
		}

		if pattern, ok := read(trimmed(string(line))); ok {
			list = append(list, pattern)
		}
	}

	return list
}

// trimmed is line without the spaces at its end that no backslash escapes.
func trimmed(line string) string {
	keep := 0

	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			continue
		case '\\':
			i++
			if i == len(line) {
				return line
			}
		}

		keep = i + 1
	}

	return line[:keep]
}

// read reads one line as a pattern, and reports false for one that
// matches nothing.
func read(line string) (Pattern, bool) {
	pattern := Pattern{Line: line}
	text := line

	if strings.HasPrefix(text, "!") {
		pattern.Negated = true
		text = text[1:]
	}

	// One slash at the end is the mark of a directory, and one at the
	// start the mark of the root: a second of either is part of the
	// pattern, where it matches no path.
	if strings.HasSuffix(text, "/") {
		pattern.directory = true
		text = text[:len(text)-1]
	}

	if strings.Contains(text, "/") {
		pattern.rooted = true
		text = strings.TrimPrefix(text, "/")
	}

	if text == "" {
		return Pattern{}, false
	}

	pattern.glob = compile(text)

	return pattern, !pattern.glob.never
}

// Matches reports whether the pattern matches path, which is separated by
// slashes and starts at the directory of the gitignore file; dir says that
// the path is a directory.
func (p *Pattern) Matches(path string, dir bool) bool {
	if p.directory && !dir {
		return false
	}

	if !p.rooted {
		path = path[strings.LastIndexByte(path, '/')+1:]
	}

	return p.glob.matches(path)
}

// Last is the index of the last pattern that matches path, the one that
// decides for it, or -1 when none does.
func (l List) Last(path string, dir bool) int {
	for i := len(l) - 1; i >= 0; i-- {
		if l[i].Matches(path, dir) {
			return i
		}
	}

	return -1
}

// Ignores reports whether git ignores path, a directory when dir says so,
// with the index of the pattern that decides: -1 when none matches. The
// directories above the path are asked first, from the top: under one that
// is ignored, no pattern brings a path back.
func (l List) Ignores(path string, dir bool) (int, bool) {
	for i := range len(path) {
		if path[i] != '/' {
			continue
		}

		if last := l.Last(path[:i], true); last >= 0 && !l[last].Negated {
			return last, true
		}
	}

	last := l.Last(path, dir)

	return last, last >= 0 && !l[last].Negated
}
