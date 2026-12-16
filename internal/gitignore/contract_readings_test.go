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

// What a gitignore file says of a path.

package gitignore_test

import (
	"strings"
	"testing"

	"github.com/forkcloser/yamlfmt/internal/gitignore"
)

// reading is a gitignore file with, for some paths, the pattern that
// decides for each as it is written in the file: none for a path no
// pattern matches. A path that ends with a slash is a directory.
type reading struct {
	file  string
	paths [][2]string
}

// readings are git's, each one asked of git itself where there is one:
// TestContractReadingsAsGit.
func readings() map[string]reading {
	return map[string]reading{
		// Lines.
		"a comment, an empty line": {
			"#b\n\n \\#a\n\\#a\n",
			[][2]string{{"#b", ""}, {"#a", `\#a`}, {" #a", ` \#a`}},
		},
		"spaces at the end": {
			"a   \nb\\   \nc \\  \nd\t\n",
			[][2]string{
				{"a", "a"},
				{"a   ", ""},
				{"b ", `b\ `},
				{"b", ""},
				{"b   ", ""},
				{"c  ", `c \ `},
				{"c ", ""},
				{"d\t", "d\t"},
				{"d", ""},
			},
		},
		"spaces alone": {"*\n!   \n", [][2]string{{"a", "*"}, {" ", "*"}}},
		"a carriage return before the line feed": {
			"a\r\nb\r\r\nc\r",
			[][2]string{{"a", "a"}, {"a\r", ""}, {"b\r", "b\r"}, {"b", ""}, {"c", "c"}},
		},
		"no line feed at the end": {"a\nb", [][2]string{{"a", "a"}, {"b", "b"}}},
		"a byte order mark": {
			"\xef\xbb\xbfa\n\xef\xbb\xbfb\n",
			[][2]string{{"a", "a"}, {"b", ""}, {"\xef\xbb\xbfb", "\xef\xbb\xbfb"}},
		},
		"a zero byte ends the line": {"a\x00b\nc\n", [][2]string{{"a", "a"}, {"ab", ""}, {"c", "c"}}},
		"a negation": {
			"*\n!b\n\\!c\n! d\n!\n",
			[][2]string{{"a", "*"}, {"b", "!b"}, {"!c", `\!c`}, {"c", "*"}, {" d", "! d"}, {"!", "*"}},
		},
		"the last pattern decides": {"a\n!a\na\n!b\nb\n!b\n", [][2]string{{"a", "a"}, {"b", "!b"}}},

		// Names.
		"bytes that are no wildcard": {
			"a+b.yaml\nv(1).yaml\na$b.yaml\n{c,d}\ne|f\n^g\n",
			[][2]string{
				{"a+b.yaml", "a+b.yaml"},
				{"ab.yaml", ""},
				{"aab.yaml", ""},
				{"a+byaml", ""},
				{"v(1).yaml", "v(1).yaml"},
				{"v1.yaml", ""},
				{"a$b.yaml", "a$b.yaml"},
				{"{c,d}", "{c,d}"},
				{"c", ""},
				{"e|f", "e|f"},
				{"e", ""},
				{"^g", "^g"},
				{"g", ""},
			},
		},
		"a negation that is no expression": {
			"*.yaml\n!v(1.yaml\n",
			[][2]string{{"v(1.yaml", "!v(1.yaml"}, {"v(1).yaml", "*.yaml"}},
		},
		"a name is its bytes": {
			"A\n\xc3\xa9?\n",
			[][2]string{{"A", "A"}, {"a", ""}, {"\xc3\xa9x", "\xc3\xa9?"}, {"\xc3\xa9", ""}, {"e\xcc\x81x", ""}},
		},
		"a backslash": {
			"\\a\\b\n\\*\n\\?\n\\[c]\nd\\\\\ne\\\nx/f\\\n",
			[][2]string{
				{"ab", `\a\b`},
				{`\a\b`, ""},
				{"*", `\*`},
				{"?", `\?`},
				{"z", ""},
				{"[c]", `\[c]`},
				{"c", ""},
				{`d\`, `d\\`},
				{"d", ""},
				{"e", ""},
				{`e\`, ""},
				{"x/f", ""},
				{`x/f\`, ""},
			},
		},

		// Slashes.
		"no slash: a name at any depth": {
			"a\n*.yaml\n",
			[][2]string{{"a", "a"}, {"x/a", "a"}, {"x/y/a", "a"}, {"z/a/", "a"}, {"xa", ""}, {"x/y/z.yaml", "*.yaml"}},
		},
		"a slash at the start: the root": {
			"/a\n/*.yaml\n",
			[][2]string{{"a", "/a"}, {"x/a", ""}, {"z.yaml", "/*.yaml"}, {"x/z.yaml", ""}},
		},
		"a slash in the middle: the root": {
			"t/x.yaml\na/b/\n",
			[][2]string{{"t/x.yaml", "t/x.yaml"}, {"u/t/x.yaml", ""}, {"a/b/", "a/b/"}, {"x/a/b/", ""}, {"a/c", ""}},
		},
		"a slash at the end: a directory": {
			"a/\nlost+found/\n",
			[][2]string{
				{"a/", "a/"},
				{"x/a/", "a/"},
				{"y/a", ""},
				{"a/b", "a/"},
				{"lost+found/", "lost+found/"},
				{"y/lost+found", ""},
				{"lost+found/l.yaml", "lost+found/"},
			},
		},
		"two slashes are not one": {
			"//a\nb//\nc//d\n/\n//\n",
			[][2]string{{"a", ""}, {"b/", ""}, {"y/b", ""}, {"c/d", ""}},
		},

		// Wildcards.
		"an asterisk stays in its element": {
			"a*\n*b\nc*d\nx/*\ny/*/z\n/*.e\n",
			[][2]string{
				{"a", "a*"},
				{"ab", "*b"},
				{"axy", "a*"},
				{"q/a", "a*"},
				{"b", "*b"},
				{"cd", "c*d"},
				{"cxxd", "c*d"},
				{"x/q/", "x/*"},
				{"x/q/r", "x/*"},
				{"x/s", "x/*"},
				{"x/", ""},
				{"y/q/z", "y/*/z"},
				{"y/z", ""},
				{"y/q/r/z", ""},
				{"q.e", "/*.e"},
				{"q/r.e", ""},
			},
		},
		"asterisks one after another": {
			"a*b*c\n*d*d*\n",
			[][2]string{
				{"abc", "a*b*c"},
				{"abbc", "a*b*c"},
				{"axbxbxc", "a*b*c"},
				{"axbxcx", ""},
				{"ac", ""},
				{"dd", "*d*d*"},
				{"xdxdx", "*d*d*"},
				{"d", ""},
				{"xdx", ""},
			},
		},
		"a question mark is one byte": {
			"?\na?c\nxx/?\nxx/y?z\nww/aa?bb\n",
			[][2]string{
				{"q", "?"},
				{"qq", ""},
				{"\xc3\xa9", ""},
				{"\xe9", "?"},
				{"abc", "a?c"},
				{"ac", ""},
				{"abbc", ""},
				{"xx/q", "xx/?"},
				{"xx/qq", ""},
				{"xx/yy/zz", ""},
				{"xx/y+z", "xx/y?z"},
				{"ww/aa+bb", "ww/aa?bb"},
				{"ww/aa/bb", ""},
				{"xx/y/z", "xx/?"},
				{"yy/q", "?"},
			},
		},
		"two asterisks that are an element": {
			"**/a\nb/**\nc/**/d\n",
			[][2]string{
				{"a", "**/a"},
				{"x/a", "**/a"},
				{"x/y/a", "**/a"},
				{"xa", ""},
				{"b/x/", "b/**"},
				{"b/x/y", "b/**"},
				{"b/z", "b/**"},
				{"b/", ""},
				{"x/b/y", ""},
				{"c/d", "c/**/d"},
				{"c/x/d", "c/**/d"},
				{"c/x/y/d", "c/**/d"},
				{"c/xd", ""},
				{"cd", ""},
			},
		},
		"two asterisks that are not": {
			"a**/b\nc/**d\ne/f**\n**g/h\n",
			[][2]string{
				{"a/b", "a**/b"},
				{"ax/b", "a**/b"},
				{"ax/y/b", ""},
				{"a/x/b", ""},
				{"c/d", "c/**d"},
				{"c/xd", "c/**d"},
				{"c/x/d", ""},
				{"e/f", "e/f**"},
				{"e/fx/", "e/f**"},
				{"e/fx/y", "e/f**"},
				{"e/fz", "e/f**"},
				{"g/h", "**g/h"},
				{"xg/h", "**g/h"},
				{"x/g/h", ""},
			},
		},
		"more than two asterisks": {
			"***/a\nb/***/c\nd***\n",
			[][2]string{
				{"a", "***/a"},
				{"x/y/a", "***/a"},
				{"xa", ""},
				{"b/c", "b/***/c"},
				{"b/x/y/c", "b/***/c"},
				{"b/xc", ""},
				{"d", "d***"},
				{"dxy", "d***"},
				{"x/dxy", "d***"},
			},
		},
		"two asterisks with no other": {"**\n", [][2]string{{"a", "**"}, {"x/a", "**"}}},
		"two asterisks before a slash with a backslash": {
			"a/**\\/b\nc\\/**/d\n",
			[][2]string{
				{"a/b", ""},
				{"a/x/b", `a/**\/b`},
				{"a/x/y/b", `a/**\/b`},
				{"c/d", `c\/**/d`},
				{"c/x/y/d", `c\/**/d`},
			},
		},
		"two asterisks, then one": {
			"a/**/*.b\n**/c/*/d\n",
			[][2]string{
				{"a/x.b", "a/**/*.b"},
				{"a/y/x.b", "a/**/*.b"},
				{"a/y/z/x.b", "a/**/*.b"},
				{"a/y/x.c", ""},
				{"x.b", ""},
				{"c/x/d", "**/c/*/d"},
				{"y/c/x/d", "**/c/*/d"},
				{"y/c/c/x/d", "**/c/*/d"},
				{"c/d", ""},
				{"c/x/y/d", ""},
			},
		},

		// Sets.
		"a set": {
			"[ab]\nc[!de]\nf[^g]\nx/h[i/]j\n",
			[][2]string{
				{"a", "[ab]"},
				{"b", "[ab]"},
				{"q", ""},
				{"ab", ""},
				{"cx", "c[!de]"},
				{"cd", ""},
				{"c", ""},
				{"fx", "f[^g]"},
				{"fg", ""},
				{"x/hij", "x/h[i/]j"},
				{"x/h/j", ""},
			},
		},
		"a set takes no slash": {"x/a[!b]c\n", [][2]string{{"x/aqc", "x/a[!b]c"}, {"x/a/c", ""}}},
		"a range": {
			"[a-c]\nd[z-x]\ne[a-]\nf[-a]\ng[a\\-c]\nh[a-\\c]\ni[+--]\nj[a-c-e]\nk[a[:digit:]-c]\n",
			[][2]string{
				{"b", "[a-c]"},
				{"q", ""},
				{"dy", ""},
				{"dx", ""},
				{"dz", "d[z-x]"},
				{"e-", "e[a-]"},
				{"ea", "e[a-]"},
				{"eb", ""},
				{"f-", "f[-a]"},
				{"fa", "f[-a]"},
				{"g-", `g[a\-c]`},
				{"gb", ""},
				{"hb", `h[a-\c]`},
				{"h-", ""},
				{"i,", "i[+--]"},
				{"i-", "i[+--]"},
				{"i.", ""},
				{"jb", "j[a-c-e]"},
				{"j-", "j[a-c-e]"},
				{"je", "j[a-c-e]"},
				{"jd", ""},
				{"k7", "k[a[:digit:]-c]"},
				{"k-", "k[a[:digit:]-c]"},
				{"kc", "k[a[:digit:]-c]"},
				{"kb", ""},
			},
		},
		"a closing bracket first": {
			"a[]b]\nc[!]d]\ne[]-_]\nf[\\]]\n",
			[][2]string{
				{"a]", "a[]b]"},
				{"ab", "a[]b]"},
				{"a", ""},
				{"cx", "c[!]d]"},
				{"c]", ""},
				{"cd", ""},
				{"e^", "e[]-_]"},
				{"e\\", ""},
				{"f]", `f[\]]`},
			},
		},
		"a set left open": {
			"*\n!a[b\n!c[\n!d[!\n!e[]\n!f[g\\\n!h[i-\n!j[k-\\\n!l[[:alpha\n!m[[:alpha:\n",
			[][2]string{
				{"a[b", "*"},
				{"ab", "*"},
				{"c[", "*"},
				{"d[!", "*"},
				{"e[]", "*"},
				{"fg", "*"},
				{"hi", "*"},
				{"jk", "*"},
				{"la", "*"},
				{"l[", "*"},
				{"ma", "*"},
			},
		},
		"a class": {
			"a[[:digit:]]\nb[[:alpha:][:digit:]_]\nc[![:upper:]]\nd[x[:space:]]\n",
			[][2]string{
				{"a7", "a[[:digit:]]"},
				{"ax", ""},
				{"a:", ""},
				{"bq", "b[[:alpha:][:digit:]_]"},
				{"b7", "b[[:alpha:][:digit:]_]"},
				{"b_", "b[[:alpha:][:digit:]_]"},
				{"b-", ""},
				{"cq", "c[![:upper:]]"},
				{"cQ", ""},
				{"d ", "d[x[:space:]]"},
				{"d\t", "d[x[:space:]]"},
				{"d\r", "d[x[:space:]]"},
				{"d\v", ""},
				{"d\f", ""},
			},
		},
		"the classes": {
			"a[[:alnum:]]\nb[[:blank:]]\nc[[:cntrl:]]\nd[[:graph:]]\ne[[:lower:]]\nf[[:print:]]\ng[[:punct:]]\nh[[:xdigit:]]\n",
			[][2]string{
				{"a0", "a[[:alnum:]]"},
				{"aZ", "a[[:alnum:]]"},
				{"a_", ""},
				{"a\xe9", ""},
				{"b ", "b[[:blank:]]"},
				{"b\t", "b[[:blank:]]"},
				{"b\r", ""},
				{"c\x01", "c[[:cntrl:]]"},
				{"c\x7f", "c[[:cntrl:]]"},
				{"c ", ""},
				{"c\x80", ""},
				{"d!", "d[[:graph:]]"},
				{"d~", "d[[:graph:]]"},
				{"d ", ""},
				{"d\x7f", ""},
				{"ez", "e[[:lower:]]"},
				{"eZ", ""},
				{"e\xe9", ""},
				{"f ", "f[[:print:]]"},
				{"f~", "f[[:print:]]"},
				{"f\t", ""},
				{"f\xa0", ""},
				{"f\x7f", ""},
				{"g!", "g[[:punct:]]"},
				{"g_", "g[[:punct:]]"},
				{"g~", "g[[:punct:]]"},
				{"g0", ""},
				{"gq", ""},
				{"g ", ""},
				{"hf", "h[[:xdigit:]]"},
				{"hF", "h[[:xdigit:]]"},
				{"h9", "h[[:xdigit:]]"},
				{"hg", ""},
			},
		},
		"what is no class": {
			"*\n!a[[:nope:]]\n!b[[:alpha:]\n!c[[::]]\nd[[:]e]\nf[[:x]\n",
			[][2]string{
				{"aq", "*"},
				{"bq", "*"},
				{"c:", "*"},
				{"d[e]", "d[[:]e]"},
				{"d:e]", "d[[:]e]"},
				{"de", "*"},
				{"f[", "f[[:x]"},
				{"f:", "f[[:x]"},
				{"fx", "f[[:x]"},
				{"fq", "*"},
			},
		},

		// A path under directories.
		"under an ignored directory": {
			"a/\n!a/b\n",
			[][2]string{{"a/b", "a/"}, {"a/c/d", "a/"}, {"x/a/b", "a/"}},
		},
		"under a directory that is not": {
			"a/*\n!a/b\n",
			[][2]string{{"a/b/", "!a/b"}, {"a/c/", "a/*"}, {"a/b/c", ""}, {"a/c/d", "a/*"}, {"a/e", "a/*"}},
		},
		"a directory brought back, not what is in it": {
			"*\n!a/\n",
			[][2]string{{"a/", "!a/"}, {"a/b", "*"}, {"b", "*"}},
		},
		"brought back from the top down": {
			"/*\n!/a/\n/a/*\n!/a/b/\n",
			[][2]string{
				{"x", "/*"},
				{"a/", "!/a/"},
				{"a/x", "/a/*"},
				{"a/b/", "!/a/b/"},
				{"a/b/x", ""},
				{"a/c/x", "/a/*"},
			},
		},
	}
}

// decides is the pattern of list that decides for path, as it is written.
func decides(list gitignore.List, path string) string {
	path, dir := strings.CutSuffix(path, "/")

	if last, _ := list.Ignores(path, dir); last >= 0 {
		return list[last].Line
	}

	return ""
}

// TestContractReadings: a gitignore file is read as git reads it, line by
// line and byte by byte.
func TestContractReadings(t *testing.T) {
	t.Parallel()

	for name, reading := range readings() {
		list := gitignore.Parse([]byte(reading.file))

		for _, path := range reading.paths {
			if got := decides(list, path[0]); got != path[1] {
				t.Errorf("%s: %q decides for %q in %q, want %q", name, got, path[0], reading.file, path[1])
			}
		}
	}
}

// TestContractIgnores: a path is ignored when the pattern that decides for
// it is no negation, and not when none decides.
func TestContractIgnores(t *testing.T) {
	t.Parallel()

	list := gitignore.Parse([]byte("*.yaml\n!keep.yaml\nout/\n"))

	for path, want := range map[string]bool{
		"a.yaml":        true,
		"keep.yaml":     false,
		"a.json":        false,
		"out/a.json":    true,
		"out/keep.yaml": true,
		"sub/keep.yaml": false,
	} {
		if _, got := list.Ignores(path, false); got != want {
			t.Errorf("%s: ignored is %v, want %v", path, got, want)
		}
	}

	if last, ignored := list.Ignores("out", true); !ignored || list[last].Line != "out/" {
		t.Errorf("the directory out: ignored is %v by the pattern %d", ignored, last)
	}

	if last, ignored := list.Ignores("out", false); ignored || last != -1 {
		t.Errorf("the file out: ignored is %v by the pattern %d", ignored, last)
	}

	if last, ignored := gitignore.Parse(nil).Ignores("a", false); ignored || last != -1 {
		t.Errorf("with no pattern: ignored is %v by the pattern %d", ignored, last)
	}
}

// FuzzIgnores: any bytes are a gitignore file, and any path has an answer:
// the pattern that decides for it is one that matches it, or a directory
// above it.
func FuzzIgnores(f *testing.F) {
	for _, reading := range readings() {
		for _, path := range reading.paths {
			f.Add([]byte(reading.file), path[0])
		}
	}

	f.Fuzz(func(t *testing.T, file []byte, path string) {
		list := gitignore.Parse(file)
		name, dir := strings.CutSuffix(path, "/")

		last, ignored := list.Ignores(name, dir)
		if last < 0 {
			if ignored {
				t.Fatalf("%q is ignored in %q by no pattern", path, file)
			}

			return
		}

		if ignored == list[last].Negated {
			t.Fatalf("%q in %q: ignored is %v by %q", path, file, ignored, list[last].Line)
		}

		if list[last].Matches(name, dir) {
			return
		}

		for i := range len(name) {
			if name[i] == '/' && list[last].Matches(name[:i], true) {
				return
			}
		}

		t.Fatalf(
			"%q decides for %q in %q, and matches neither it nor a directory above it",
			list[last].Line,
			path,
			file,
		)
	})
}
