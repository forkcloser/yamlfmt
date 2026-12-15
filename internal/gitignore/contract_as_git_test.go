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

// The readings of this package against git's own.

package gitignore_test

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/gitignore"
)

// question is a gitignore file and paths to ask git about. A path that
// ends with a slash is made a directory before git is asked.
type question struct {
	file  string
	paths []string
	// under is the gitignore files of directories under the one of file,
	// by directory.
	under map[string]string
}

// answer is the pattern git says decides for a path, as it is written in
// its file, none for a path no pattern matches; the directory of that
// file, empty for the question's own; and whether the path is a directory
// in the tree, which is where git looks.
type answer struct {
	pattern string
	from    string
	dir     bool
}

// plant makes the directories and the gitignore files of a question under
// root.
func plant(t *testing.T, root string, question question) {
	t.Helper()

	for _, path := range question.paths {
		name, dir := strings.CutSuffix(path, "/")
		if !dir {
			name = filepath.Dir(name)
		}

		if err := os.MkdirAll(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	files := map[string]string{"": question.file}
	maps.Copy(files, question.under)

	for dir, file := range files {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(root, dir, ".gitignore"), []byte(file), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// The first git, 2.52.0, that hands its matcher a pattern with the byte
// before its first wildcard: an older one matched the literal start apart,
// and read "a**/b" as "**/b" after an "a".
const fixedMajor, fixedMinor = 2, 52

// ask has git answer the questions, each in a directory of its own of one
// repository; it skips the test where there is no git, where the git is
// older than the fixed one, or where a path is not the bytes of its name.
func ask(t *testing.T, questions []question) [][]answer {
	t.Helper()

	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git to ask")
	}

	if runtime.GOOS == "windows" {
		t.Skip("a path is not the bytes of its name")
	}

	// "git version 2.52.0", and what a vendor adds after it.
	said, err := exec.CommandContext(t.Context(), git, "version").Output()
	if err != nil {
		t.Fatalf("git version: %v", err)
	}

	var major, minor int
	if _, err := fmt.Sscanf(string(said), "git version %d.%d", &major, &minor); err != nil {
		t.Fatalf("git version says %q: %v", said, err)
	}

	if major < fixedMajor || major == fixedMajor && minor < fixedMinor {
		t.Skipf("%s is %q: before %d.%d, git matched the literal start of a pattern apart from the rest",
			git, bytes.TrimSpace(said), fixedMajor, fixedMinor)
	}

	t.Logf("%s is %q", git, bytes.TrimSpace(said))

	var (
		repo = t.TempDir()
		home = t.TempDir()
		// Nothing of the machine's git is to weigh in: no configuration,
		// no other file of patterns, no repository around the test.
		env = []string{
			"HOME=" + home, "XDG_CONFIG_HOME=" + home,
			"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		}
		stdin, stdout, stderr bytes.Buffer
	)

	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "GIT_") && !strings.HasPrefix(variable, "HOME=") &&
			!strings.HasPrefix(variable, "XDG_CONFIG_HOME=") {
			env = append(env, variable)
		}
	}

	answers := make([][]answer, len(questions))

	for i, question := range questions {
		root := filepath.Join(repo, strconv.Itoa(i))

		plant(t, root, question)

		// A name may be that of a directory under another spelling, where
		// the tree does not tell the two apart.
		for _, path := range question.paths {
			var (
				name = strings.TrimSuffix(path, "/")
				dir  bool
			)

			if info, err := os.Lstat(filepath.Join(root, name)); err == nil {
				dir = info.IsDir()
			}

			answers[i] = append(answers[i], answer{dir: dir})

			stdin.WriteString(strconv.Itoa(i) + "/" + name + "\x00")
		}
	}

	run := func(stdin *bytes.Buffer, args ...string) {
		cmd := exec.CommandContext(t.Context(), git, append([]string{"-C", repo}, args...)...)
		cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = env, stdin, &stdout, &stderr

		// One is the status for no path ignored.
		if err := cmd.Run(); err != nil && cmd.ProcessState.ExitCode() != 1 {
			t.Fatalf("git %v: %v\n%s", args, err, &stderr)
		}
	}

	run(&bytes.Buffer{}, "init", "--quiet")
	run(&stdin, "-c", "core.ignorecase=false",
		"check-ignore", "--verbose", "--non-matching", "--no-index", "-z", "--stdin")

	// For each path: the file of the pattern, its line, the pattern and
	// the path, each with a zero byte after it.
	fields := bytes.Split(stdout.Bytes(), []byte{0})

	for i, question := range questions {
		for j, path := range question.paths {
			if len(fields) < 4 {
				t.Fatalf("git has no answer for %q", path)
			}

			if want := strconv.Itoa(i) + "/" + strings.TrimSuffix(path, "/"); string(fields[3]) != want {
				t.Fatalf("git answers for %q where %q was asked", fields[3], want)
			}

			answers[i][j].pattern = string(fields[2])

			// The file is named from the repository: "3/sub/.gitignore".
			if file := string(fields[0]); file != "" {
				file = strings.TrimSuffix(strings.TrimPrefix(file, strconv.Itoa(i)+"/"), ".gitignore")
				answers[i][j].from = strings.TrimSuffix(file, "/")
			}

			fields = fields[4:]
		}
	}

	return answers
}

// TestContractReadingsAsGit: git reads each of the recorded readings as it
// is recorded.
func TestContractReadingsAsGit(t *testing.T) {
	t.Parallel()

	var (
		names     = make([]string, 0, len(readings()))
		questions = make([]question, 0, len(readings()))
	)

	for name, reading := range readings() {
		paths := make([]string, 0, len(reading.paths))
		for _, path := range reading.paths {
			paths = append(paths, path[0])
		}

		names = append(names, name)
		questions = append(questions, question{file: reading.file, paths: paths})
	}

	for i, answers := range ask(t, questions) {
		reading := readings()[names[i]]

		for j, answer := range answers {
			if path := reading.paths[j]; answer.pattern != path[1] || answer.dir != strings.HasSuffix(path[0], "/") {
				t.Errorf("%s: git has %q decide for %q in %q, a directory: %v; the record has %q",
					names[i], answer.pattern, path[0], reading.file, answer.dir, path[1])
			}
		}
	}
}

// TestContractAnyFileAsGit: files of patterns drawn at random are read as
// git reads them, for paths drawn at random.
func TestContractAnyFileAsGit(t *testing.T) {
	t.Parallel()

	var (
		// The same files and paths at each run.
		random = rand.New(rand.NewPCG(184, 2026))
		pick   = func(from []string) string { return from[random.IntN(len(from))] }
		// The pieces are few, and those of the paths are among those of the
		// patterns: a pattern drawn at random matches a path now and then.
		wild = []string{
			"*", "*", "**", "**", "***", "?", "/", "/", "/", "!", "#", " ", "\\", "\\", "\r", "\t", "\x00",
			"[ab]", "[!a]", "[^b]", "[a-b]", "[]a]", "[a", "]", "[", "-", "^", ":", "[[:alpha:]]", "[[:digit:]+]",
			"[[:space:]]", "[[:punct:]]", "[[:nope:]]", "[[:alpha:]", "[[:]", "[--b]", "[a\\]]", "[b-a]",
		}
		plain   = []string{"a", "a", "b", "b", "ab", "+", ".", "\xc3\xa9", " ", "]", "[", "*", "?", "!", "#", "-", "1"}
		ends    = []string{"\n", "\n", "\n", "\r\n", "\n\n", ""}
		element = func() string {
			for {
				var name strings.Builder
				for range 1 + random.IntN(3) {
					name.WriteString(pick(plain))
				}

				// Dots alone are no name.
				if strings.Trim(name.String(), ".") != "" {
					return name.String()
				}
			}
		}
		// under is a path of one element to three, under a directory or
		// under none.
		under = func(dir string) string {
			elements := []string{dir, element()}[min(len(dir), 1)^1:]
			for range random.IntN(3) {
				elements = append(elements, element())
			}

			return strings.Join(elements, "/")
		}
		questions = make([]question, 0, rounds)
	)

	for range rounds {
		var (
			file  strings.Builder
			dirs  = make([]string, 0, 6)
			paths = make([]string, 0, 40)
		)

		for range 1 + random.IntN(4) {
			if random.IntN(4) == 0 {
				file.WriteString("!")
			}

			for range 1 + random.IntN(6) {
				if random.IntN(2) == 0 {
					file.WriteString(pick(wild))
				} else {
					file.WriteString(pick(plain))
				}
			}

			file.WriteString(pick(ends))
		}

		for range cap(dirs) {
			dirs = append(dirs, under(""))
			paths = append(paths, dirs[len(dirs)-1]+"/")
		}

		for len(paths) < cap(paths) {
			if random.IntN(3) == 0 {
				paths = append(paths, under(pick(dirs)))
			} else {
				paths = append(paths, under(""))
			}
		}

		questions = append(questions, question{file: file.String(), paths: paths})
	}

	for i, answers := range ask(t, questions) {
		list := gitignore.Parse([]byte(questions[i].file))

		for j, answer := range answers {
			path := strings.TrimSuffix(questions[i].paths[j], "/")
			if answer.dir {
				path += "/"
			}

			if got := decides(list, path); got != answer.pattern {
				t.Errorf("%q decides for %q in %q, git has %q", got, path, questions[i].file, answer.pattern)
			}
		}
	}
}

// rounds is how many files of patterns are drawn.
const rounds = 400
