package main_test

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// indented is the configuration that makes the formatter indent by n, and
// indentOf what a.yaml, formatted, was indented by.
func indented(n string) string {
	return "formatter:\n  type: basic\n  indent: " + n + "\n"
}

func indentOf(t *testing.T, dir string) int {
	t.Helper()

	_, after, found := strings.Cut(read(t, filepath.Join(dir, "a.yaml")), "b:\n")
	if !found {
		t.Fatalf("a.yaml is not what the case wrote: %q", read(t, filepath.Join(dir, "a.yaml")))
	}

	return len(after) - len(strings.TrimLeft(after, " "))
}

// globalVariable is the variable that names the system configuration
// directory on this system.
func globalVariable() string {
	if runtime.GOOS == "windows" {
		return "LOCALAPPDATA"
	}

	return "XDG_CONFIG_HOME"
}

// TestContractAnEmptyConfigurationDirectoryIsNone: a variable that is set and
// empty names no directory, and a relative XDG_CONFIG_HOME is ignored, as the
// XDG Base Directory Specification has it. Taken as they are, both name a
// directory under the working one, and a yamlfmt directory in the tree being
// formatted becomes the system configuration.
func TestContractAnEmptyConfigurationDirectoryIsNone(t *testing.T) {
	t.Parallel()

	home := tree(t, map[string]string{".config/yamlfmt/.yamlfmt": indented("4")})

	// What the run falls back to: $HOME/.config where there is one.
	fallback := 4
	if runtime.GOOS == "windows" {
		fallback = 2
	}

	cases := []struct {
		name  string
		files map[string]string
		env   map[string]string
		want  int
	}{
		{
			"set and empty",
			map[string]string{"yamlfmt/.yamlfmt": indented("6")},
			map[string]string{globalVariable(): "", "HOME": home},
			fallback,
		},
		{
			"XDG_CONFIG_HOME relative",
			map[string]string{"conf/yamlfmt/.yamlfmt": indented("6")},
			map[string]string{"XDG_CONFIG_HOME": "conf", "HOME": home, "LOCALAPPDATA": t.TempDir()},
			fallback,
		},
		{
			"XDG_CONFIG_HOME and HOME empty",
			map[string]string{"yamlfmt/.yamlfmt": indented("6"), ".config/yamlfmt/.yamlfmt": indented("6")},
			map[string]string{"XDG_CONFIG_HOME": "", "HOME": "", "LOCALAPPDATA": ""},
			2,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			test.files["a.yaml"] = messy
			dir := tree(t, test.files)

			code, _, stderr := runWith(t, dir, "", test.env, "a.yaml")
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}

			if got := indentOf(t, dir); got != test.want {
				t.Errorf("a.yaml is indented by %d, want %d", got, test.want)
			}
		})
	}
}

// TestContractGlobalConfIsTheSystemsDirectory: -global_conf reads the
// configuration from the directory the search without it ends at, which is
// LOCALAPPDATA on Windows and XDG_CONFIG_HOME elsewhere, whatever the working
// directory holds.
func TestContractGlobalConfIsTheSystemsDirectory(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"XDG_CONFIG_HOME": tree(t, map[string]string{"yamlfmt/.yamlfmt": indented("3")}),
		"LOCALAPPDATA":    tree(t, map[string]string{"yamlfmt/.yamlfmt": indented("5")}),
		"HOME":            t.TempDir(),
	}

	want := 3
	if runtime.GOOS == "windows" {
		want = 5
	}

	dir := tree(t, map[string]string{"a.yaml": messy, ".yamlfmt": indented("6")})

	code, _, stderr := runWith(t, dir, "", env, "-global_conf", "a.yaml")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}

	if got := indentOf(t, dir); got != want {
		t.Errorf("-global_conf: a.yaml is indented by %d, want %d", got, want)
	}

	// The same directory is where the search ends without the flag.
	dir = tree(t, map[string]string{"a.yaml": messy})

	code, _, stderr = runWith(t, dir, "", env, "a.yaml")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}

	if got := indentOf(t, dir); got != want {
		t.Errorf("no flag: a.yaml is indented by %d, want %d", got, want)
	}
}
