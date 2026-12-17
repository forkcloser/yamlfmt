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

package yamlfmt

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/forkcloser/go-xos"

	"github.com/forkcloser/yamlfmt/internal/collections"
	"github.com/forkcloser/yamlfmt/internal/gitignore"
)

type MatchType string

const (
	MatchTypeStandard   MatchType = "standard"
	MatchTypeDoublestar MatchType = "doublestar"
	MatchTypeGitignore  MatchType = "gitignore"
)

type PathCollector interface {
	CollectPaths() ([]string, error)
}

type FilepathCollector struct {
	Include    []string
	Exclude    []string
	Extensions []string
}

func (c *FilepathCollector) CollectPaths() ([]string, error) {
	slog.Debug("using file path matching", DebugCodeAttr, DebugCodePaths, "include", c.Include)

	pathsFound := []string{}

	for _, inclPath := range c.Include {
		info, err := xos.Stat(inclPath)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, err
			}

			continue
		}

		if !info.IsDir() {
			pathsFound = append(pathsFound, inclPath)
			continue
		}

		paths, err := c.walkDirectoryForYaml(inclPath)
		if err != nil {
			return nil, fmt.Errorf("walking %s: %w", inclPath, err)
		}

		pathsFound = append(pathsFound, paths...)
	}

	// Excludes are compared as absolute, cleaned paths: as written they may be
	// relative or absolute, carry "./", or use "/" where the walk returned "\".
	pathsFound, absFound, err := distinct(pathsFound)
	if err != nil {
		return nil, err
	}

	slog.Debug("found paths", DebugCodeAttr, DebugCodePaths, "paths", pathsFound)

	pathsToFormat := collections.SliceToSet(pathsFound)

	for _, exclPath := range c.Exclude {
		info, err := xos.Stat(exclPath)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, err
			}

			continue
		}

		absExcl, err := filepath.Abs(exclPath)
		if err != nil {
			return nil, fmt.Errorf("filepath.Abs: %w", err)
		}

		if info.IsDir() {
			slog.Debug("exclude dir", DebugCodeAttr, DebugCodePaths, "path", exclPath)

			// The separator bounds the match: excluding a/b keeps a/bc.
			prefix := absExcl
			if !strings.HasSuffix(prefix, string(filepath.Separator)) {
				prefix += string(filepath.Separator)
			}

			for foundPath, absPath := range absFound {
				if strings.HasPrefix(absPath, prefix) {
					slog.Debug("excluding", DebugCodeAttr, DebugCodePaths, "path", foundPath)
					pathsToFormat.Remove(foundPath)
				}
			}
		} else {
			slog.Debug("exclude file", DebugCodeAttr, DebugCodePaths, "path", exclPath)

			for foundPath, absPath := range absFound {
				if absPath == absExcl {
					slog.Debug("excluding", DebugCodeAttr, DebugCodePaths, "path", foundPath)
					pathsToFormat.Remove(foundPath)
				}
			}
		}
	}

	pathsToFormatSlice := pathsToFormat.ToSlice()
	slog.Debug("paths to format", DebugCodeAttr, DebugCodePaths, "paths", pathsToFormat.ToSlice())

	return pathsToFormatSlice, nil
}

// distinct is paths without those that name a file an earlier one names,
// and the absolute, cleaned path of each that is kept: "a.yaml", "./a.yaml"
// and the absolute path of the same are one file, under the name it was
// first found at.
func distinct(paths []string) ([]string, map[string]string, error) {
	names := make([]string, 0, len(paths))
	absolutes := make(map[string]string, len(paths))
	seen := make(collections.Set[string], len(paths))

	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, nil, fmt.Errorf("filepath.Abs: %w", err)
		}

		if seen.Contains(abs) {
			continue
		}

		seen.Add(abs)

		names = append(names, path)
		absolutes[path] = abs
	}

	return names, absolutes, nil
}

func (c *FilepathCollector) walkDirectoryForYaml(dir string) ([]string, error) {
	var (
		paths    []string
		walkErrs []error
	)

	// A link to a directory, given by name, is walked as the directory it
	// leads to: the walk resolves its root only when a separator ends it.
	root := dir
	if !os.IsPathSeparator(root[len(root)-1]) {
		root += string(filepath.Separator)
	}

	err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			walkErrs = append(
				walkErrs,
				fmt.Errorf("error for path %s: %w", path, err),
			)

			return nil
		}

		if info == nil {
			// Defensive programming, but this case should never hit.
			walkErrs = append(
				walkErrs,
				fmt.Errorf(
					"error for path %s: %w",
					path,
					errors.New("error for pathnil file info, please report a GitHub issue if you see this failure"),
				),
			)

			return nil
		}

		if c.extensionMatches(info.Name()) && !leftOut(path, info) {
			paths = append(paths, path)
		}

		return nil
	})
	// We join the errors for all paths and return that, so filepath.Walk's error should always be nil.
	// This is a defensive programming maneuver against that scenario that should cause yamlfmt
	// to surface the error and no-op for the provided path.
	if err != nil {
		return []string{}, err
	}

	return paths, errors.Join(walkErrs...)
}

// leftOut reports whether what a tree holds at path is not a file to read: a
// directory, or a file whose reading ends when its writer likes, or never (a
// FIFO, a device or a socket), or a link to one of these, info being the
// path's own. Nobody named it, so it is left out. A link that does not
// resolve is not, for the error its reading reports.
func leftOut(path string, info fs.FileInfo) bool {
	const kinds = fs.ModeDir | fs.ModeNamedPipe | fs.ModeDevice | fs.ModeCharDevice | fs.ModeSocket

	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := xos.Stat(path)
		if err != nil {
			return false
		}

		info = target
	}

	return info.Mode()&kinds != 0
}

func (c *FilepathCollector) extensionMatches(name string) bool {
	for _, ext := range c.Extensions {
		// Users may specify "yaml", but we only want to match ".yaml", not "buyaml".
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}

		if strings.HasSuffix(name, ext) {
			return true
		}
	}

	return false
}

type DoublestarCollector struct {
	Include []string
	Exclude []string
}

func (c *DoublestarCollector) CollectPaths() ([]string, error) {
	slog.Debug("using doublestar path matching", DebugCodeAttr, DebugCodePaths, "include", c.Include)

	includedPaths := []string{}

	for _, pattern := range c.Include {
		slog.Debug("trying pattern", DebugCodeAttr, DebugCodePaths, "pattern", pattern)

		// A directory the glob cannot read is a file neither checked nor
		// formatted: an error, not a quiet miss. A link to a directory is
		// not descended into: followed, the walk is every path through the
		// links, not the tree, and has no end through a link to an ancestor.
		globMatches, err := doublestar.FilepathGlob(pattern, doublestar.WithFailOnIOErrors(), doublestar.WithNoFollow())
		if err != nil {
			return nil, err
		}

		slog.Debug("pattern matches", DebugCodeAttr, DebugCodePaths, "pattern", pattern, "paths", globMatches)

		// A pattern with nothing to match is a path given by name, and is
		// taken whatever it is.
		named := !strings.ContainsAny(pattern, `*?[{`)

		for _, match := range globMatches {
			if info, err := os.Lstat(match); !named && err == nil && leftOut(match, info) {
				slog.Debug("not a file to read, leaving out", DebugCodeAttr, DebugCodePaths, "path", match)

				continue
			}

			includedPaths = append(includedPaths, match)
		}
	}

	includedPaths, _, err := distinct(includedPaths)
	if err != nil {
		return nil, err
	}

	pathsToFormatSet := collections.Set[string]{}

	// An include pattern yields paths in its own form, relative or absolute,
	// and an exclude pattern is matched in its: a relative exclude against
	// the path relative to the working directory, an absolute one against
	// the absolute path. Matched as given, a relative exclude never met an
	// absolute include and the other way round.
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("working directory: %w", err)
	}

	for _, path := range includedPaths {
		if len(c.Exclude) == 0 {
			pathsToFormatSet.Add(path)
			continue
		}

		excluded := false

		slog.Debug("calculating excludes", DebugCodeAttr, DebugCodePaths, "path", path)

		for _, pattern := range c.Exclude {
			match, err := doublestar.PathMatch(filepath.Clean(pattern), pathInPatternForm(cwd, pattern, path))
			if err != nil {
				return nil, err
			}

			if match {
				slog.Debug("pattern matched, excluding", DebugCodeAttr, DebugCodePaths, "pattern", pattern)

				excluded = true

				break
			}

			slog.Debug("pattern did not match path", DebugCodeAttr, DebugCodePaths, "pattern", pattern)
		}

		if !excluded {
			slog.Debug("path included", DebugCodeAttr, DebugCodePaths, "path", path)
			pathsToFormatSet.Add(path)
		}
	}

	pathsToFormat := pathsToFormatSet.ToSlice()
	slog.Debug("paths to format", DebugCodeAttr, DebugCodePaths, "paths", pathsToFormat)

	return pathsToFormat, nil
}

// pathInPatternForm is path in the form pattern has: absolute for an
// absolute pattern, relative to cwd for a relative one, which starts with
// ".." outside cwd as a pattern written from there does. A path that cannot
// take the form stays as given.
func pathInPatternForm(cwd, pattern, path string) string {
	if filepath.IsAbs(pattern) {
		if filepath.IsAbs(path) {
			return path
		}

		return filepath.Join(cwd, path)
	}

	if !filepath.IsAbs(path) {
		return path
	}

	rel, err := filepath.Rel(cwd, path)
	if err != nil {
		return path
	}

	return rel
}

// pathFromRoot is path as git sees it from the gitignore's directory:
// slash-separated and relative to root. It reports false for a path outside
// root, where a gitignore has no say.
func pathFromRoot(root, path string) (string, bool, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false, fmt.Errorf("resolve %s: %w", path, err)
	}

	// A name may start with two dots: outside is ".." as a whole element.
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, nil //nolint:nilerr // no path from the root is a path outside it
	}

	return filepath.ToSlash(rel), true, nil
}

// errNoGitignore is a repository, or a tree outside one, with no gitignore
// at the configured path: nothing is ignored, and nothing is wrong.
var errNoGitignore = errors.New("no gitignore found")

// findGitIgnorePath finds the one gitignore a path names: an absolute path
// as given, a relative one in the working directory or its parents up to
// the one that holds .git. It returns errNoGitignore when no such file
// exists along the way, which excludes nothing.
func findGitIgnorePath(gitignorePath string) (string, error) {
	// if path is absolute, check if exists and return
	if filepath.IsAbs(gitignorePath) {
		_, err := xos.Stat(gitignorePath)
		return gitignorePath, err
	}

	// if path is relative, search for it until the git root
	dir, err := os.Getwd()
	if err != nil {
		return gitignorePath, fmt.Errorf("cannot get current working directory: %w", err)
	}

	for {
		// check if gitignore is there
		gitIgnore := filepath.Join(dir, gitignorePath)
		if _, err := xos.Stat(gitIgnore); err == nil {
			return gitIgnore, nil
		}

		// check if we are at the git root directory
		gitRoot := filepath.Join(dir, ".git")
		if _, err := xos.Stat(gitRoot); err == nil {
			return gitignorePath, errNoGitignore
		}

		// check if we are at the root of the filesystem
		parent := filepath.Dir(dir)
		if parent == dir {
			return gitignorePath, errNoGitignore
		}

		// level up
		dir = parent
	}
}

// gitignored reports whether a path, as pathFromRoot gives it, is ignored,
// with the pattern that decides.
type gitignored func(path string) (pattern string, ignored bool, err error)

// oneGitignore is the patterns of the one file gitignorePath names, for
// the paths under the file's directory, which is the root returned.
func oneGitignore(gitignorePath string) (string, gitignored, error) {
	gitignorePath, err := findGitIgnorePath(gitignorePath)
	if err != nil {
		return gitignorePath, nil, err
	}

	slog.Debug("excluding paths with gitignore", DebugCodeAttr, DebugCodePaths, "path", gitignorePath)

	data, err := xos.ReadFile(gitignorePath)
	if err != nil {
		return "", nil, err
	}

	root, err := filepath.Abs(filepath.Dir(gitignorePath))
	if err != nil {
		return "", nil, fmt.Errorf("gitignore directory: %w", err)
	}

	patterns := gitignore.Parse(data)

	return root, func(path string) (string, bool, error) {
		pattern, ignored := patterns.Ignores(path, false)
		if !ignored {
			return "", false, nil
		}

		return patterns[pattern].Line, true, nil
	}, nil
}

// everyGitignore is the patterns of the files named name in the directory
// that holds .git, at the working directory or above it, and in every
// directory under that one, which is the root returned. Where no directory
// holds .git there is no repository to stop at: the root is that of the
// filesystem, and the files of every directory above the working one are
// read, so that a tree gives one verdict wherever the command runs in it.
func everyGitignore(name string) (string, gitignored, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", nil, fmt.Errorf("cannot get current working directory: %w", err)
	}

	for {
		if _, err := xos.Stat(filepath.Join(root, ".git")); err == nil {
			break
		}

		parent := filepath.Dir(root)
		if parent == root {
			break
		}

		root = parent
	}

	slog.Debug("excluding paths with every gitignore", DebugCodeAttr, DebugCodePaths, "name", name, "under", root)

	tree := gitignore.NewTree(root, name)

	return root, func(path string) (string, bool, error) {
		verdict, err := tree.Ignores(path, false)
		if err != nil || !verdict.Ignored() {
			return "", false, err
		}

		return verdict.Pattern.Line, true, nil
	}, nil
}

// ExcludeWithGitignore drops the paths git ignores. A gitignorePath that is
// a file name and no more names the gitignore of every directory, as
// .gitignore is in git: a path is judged by the files of the directories
// above it, from the top of the repository the command runs in, the nearest
// deciding first. Any other gitignorePath names one file, whose patterns
// are relative to its own directory; a missing one that is relative ignores
// nothing. A path outside the tree the patterns are for is kept.
func ExcludeWithGitignore(gitignorePath string, paths []string) ([]string, error) {
	lookup := oneGitignore
	if filepath.Base(gitignorePath) == gitignorePath {
		lookup = everyGitignore
	}

	root, ignores, err := lookup(gitignorePath)
	if errors.Is(err, errNoGitignore) {
		slog.Debug("no gitignore, nothing excluded", DebugCodeAttr, DebugCodePaths, "path", gitignorePath)

		return paths, nil
	}

	if err != nil {
		return nil, err
	}

	pathsToFormat := []string{}

	for _, path := range paths {
		fromRoot, inside, err := pathFromRoot(root, path)
		if err != nil {
			return nil, err
		}

		if !inside {
			pathsToFormat = append(pathsToFormat, path)

			continue
		}

		pattern, ignored, err := ignores(fromRoot)
		if err != nil {
			return nil, err
		}

		if !ignored {
			pathsToFormat = append(pathsToFormat, path)
		} else {
			slog.Debug("pattern matches, excluding", DebugCodeAttr, DebugCodePaths, "pattern", pattern, "path", path)
		}
	}

	slog.Debug("paths to format", DebugCodeAttr, DebugCodePaths, "paths", pathsToFormat)

	return pathsToFormat, nil
}

const DefaultPatternFile = "yamlfmt.patterns"

// PatternFileCollector determines which files to format and which to ignore based on a pattern file in gitignore(5)
// syntax.
type PatternFileCollector struct {
	fs       fs.FS
	patterns gitignore.List
	// err is what reading the patterns failed with, for CollectPaths to
	// return: a list cut short is other patterns, not fewer.
	err error
}

// NewPatternFileCollector initializes a new PatternFile using the provided file(s).
// If multiple files are provided, their patterns apply in order.
// All patterns are relative to the current working directory.
func NewPatternFileCollector(files ...string) (*PatternFileCollector, error) {
	var patterns gitignore.List

	// Each file is read as a file: what holds at the start of one and at
	// its end holds for each of them.
	for _, file := range files {
		data, err := xos.ReadFile(file)
		if err != nil {
			return nil, err
		}

		patterns = append(patterns, gitignore.Parse(data)...)
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("os.Getwd: %w", err)
	}

	return &PatternFileCollector{fs: os.DirFS(wd), patterns: patterns}, nil
}

// NewPatternFileCollectorFS reads a pattern file from r and uses fs for file lookups.
// It is used by NewPatternFile and primarily public because it is useful for testing.
func NewPatternFileCollectorFS(r io.Reader, fs fs.FS) *PatternFileCollector {
	data, err := io.ReadAll(r)

	return &PatternFileCollector{fs: fs, patterns: gitignore.Parse(data), err: err}
}

// CollectPaths implements the PathCollector interface.
func (c *PatternFileCollector) CollectPaths() ([]string, error) {
	if c.err != nil {
		return nil, fmt.Errorf("reading the patterns: %w", c.err)
	}

	collecting := -1

	for i := range c.patterns {
		if !c.patterns[i].Negated {
			collecting = i
		}
	}

	var (
		files []string
		// above[n] is the pattern that decides for the directory of n
		// elements the walk is in, -1 when there is none.
		above = []int{-1}
	)

	err := fs.WalkDir(c.fs, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == "." {
			return nil
		}

		// A pattern holds for what is under a directory it matches: the
		// last one to match the entry, or a directory above it, decides.
		depth := strings.Count(path, "/")
		last := max(above[depth], c.patterns.Last(path, d.IsDir()))

		switch {
		case !d.IsDir():
			if last >= 0 && !c.patterns[last].Negated && d.Type().IsRegular() {
				files = append(files, path)
			}
		case last > collecting:
			// A negation with no pattern after it that collects: nothing
			// under the directory is collected.
			return fs.SkipDir
		default:
			above = append(above[:depth+1], last)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("WalkDir: %w", err)
	}

	return files, nil
}
