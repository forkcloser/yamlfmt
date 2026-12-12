package main_test

import (
	"strings"
	"testing"
)

// TestContractUsageIsOnOneStream: the usage text, its header and its flags,
// is on stdout when it was asked for (-h, or the bare command with nothing
// to do), exit 0, and on stderr after the error when a flag is wrong, exit 2.
// Split across the two, `yamlfmt -h | less` shows no flag.
func TestContractUsageIsOnOneStream(t *testing.T) {
	t.Parallel()

	whole := func(text string) bool {
		return strings.Contains(text, "yamlfmt is a simple command line tool") &&
			strings.Contains(text, "-conf string") && strings.Contains(text, "-lint")
	}

	dir := tree(t, map[string]string{"a.yaml": messy})

	for _, args := range [][]string{{"-h"}, {"-help"}, {"--help"}, {}} {
		code, stdout, stderr := run(t, dir, "", args...)
		if code != 0 || !whole(stdout) || stderr != "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want exit 0, the usage on stdout, nothing on stderr",
				args, code, stdout, stderr)
		}
	}

	for _, args := range [][]string{{"-nonesuch", "."}, {"-conf"}, {"-lint=maybe", "."}} {
		code, stdout, stderr := run(t, dir, "", args...)
		if code != 2 || stdout != "" || !whole(stderr) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want exit 2, nothing on stdout, the usage on stderr",
				args, code, stdout, stderr)
		}

		if read(t, dir+"/a.yaml") != messy {
			t.Errorf("%v: a file was rewritten", args)
		}
	}

	code, _, stderr := run(t, dir, "", "-nonesuch", ".")
	if code != 2 || !strings.HasPrefix(stderr, "flag provided but not defined: -nonesuch\n") {
		t.Errorf("-nonesuch: exit %d, stderr %q; want the error before the usage", code, stderr)
	}
}
