// What the formatter does with the comments at a document's start marker
// and under a directive: they stay where they were read, and are written
// there again on a second run.

package basic_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// TestContractACommentAtAStartMarkerStaysThere: the comment on the line of
// a start marker stays on it, the marker written for it whatever the
// configuration; the empty line after it stays before a comment. The
// comment under a marker stays on the line under it, with no empty line
// between. The comment under a
// directive stays under it, before the marker or the next directive, also
// when an empty line follows it, and so does the one under an end marker
// that a directive follows. The comment after content on the marker's line
// is the content's.
func TestContractACommentAtAStartMarkerStaysThere(t *testing.T) {
	t.Parallel()

	start := map[string]any{"include_document_start": true}
	retain := map[string]any{"retain_line_breaks": true}
	root := map[string]any{"indent_root_array": true}

	for _, row := range []struct {
		config   map[string]any
		in, want string
	}{
		{nil, "a: 1\n--- #z0\nb: 2\n", "a: 1\n--- #z0\nb: 2\n"},
		{nil, "a: 1\n--- #z0\n#z1\nb: 2\n", "a: 1\n--- #z0\n#z1\nb: 2\n"},
		{nil, "a: 1\n---\n#z0\nb: 2\n", "a: 1\n---\n#z0\nb: 2\n"},
		{nil, "a: 1\n---\n#z0\n\nb: 2\n", "a: 1\n---\n#z0\nb: 2\n"},
		{nil, "- |-\n  x\n---\n#z0\nv\n", "- |-\n  x\n---\n#z0\nv\n"},
		{nil, "--- #z0\na: 1\n", "--- #z0\na: 1\n"},
		{nil, "a: 1\n--- #z0\n", "a: 1\n--- #z0\n"},
		{nil, "--- #z0\n", "--- #z0\n"},
		{nil, "--- #z0\n#z1\n---\na\n", "--- #z0\n#z1\n---\na\n"},
		{nil, "a: 1\n--- :0 #z0\n", "a: 1\n---\n:0 #z0\n"},
		{nil, "--- #z0\n#z1\na: 1\n", "--- #z0\n#z1\na: 1\n"},
		{nil, "--- #z0\n\n#z1\na: 1\n", "--- #z0\n\n#z1\na: 1\n"},
		{nil, "--- #z0\n\na: 1\n", "--- #z0\na: 1\n"},
		{nil, "--- #z0\n- a\n", "--- #z0\n- a\n"},
		{nil, "a: 1\n--- #z0\n\n#z1\nb: 2\n", "a: 1\n--- #z0\n\n#z1\nb: 2\n"},
		{nil, "a\n--- #z0\n\n#z1\n", "a\n--- #z0\n\n#z1\n"},
		{root, "--- #z0\n- a\n- b\n", "--- #z0\n  - a\n  - b\n"},
		{root, "--- #z0\n\n#z1\n- a\n", "--- #z0\n\n  #z1\n  - a\n"},
		{root, "a: 1\n--- #z0\n- a\n", "a: 1\n--- #z0\n  - a\n"},
		{start, "--- #z0\na: 1\n", "--- #z0\na: 1\n"},
		{start, "--- #z0\n\n#z1\na: 1\n", "--- #z0\n\n#z1\na: 1\n"},
		{start, "#z0\n--- #z1\n#z2\na: 1\n", "#z0\n--- #z1\n#z2\na: 1\n"},
		{start, "--- #z0\n- a\n--- #z1\n[b]\n", "--- #z0\n- a\n--- #z1\n[b]\n"},
		{retain, "a: 1\n--- #z0\n\nb: 2\n", "a: 1\n--- #z0\n\nb: 2\n"},
		{nil, "%YAML 1.2\n--- #z0\na\n", "%YAML 1.2\n--- #z0\na\n"},
		{nil, "%YAML 1.2\n#z0\n\n---\na\n", "%YAML 1.2\n#z0\n---\na\n"},
		{nil, "%YAML 1.2\n#z0\n\n#z1\n---\na\n", "%YAML 1.2\n#z0\n\n#z1\n---\na\n"},
		{retain, "%YAML 1.2\n#z0\n\n#z1\n---\na\n", "%YAML 1.2\n#z0\n\n#z1\n---\na\n"},
		{
			nil,
			"%YAML 1.2\n#z0\n\n%TAG !e! tag:e.com,2000:\n---\na\n",
			"%YAML 1.2\n#z0\n%TAG !e! tag:e.com,2000:\n---\na\n",
		},
		{
			nil,
			"a: 1\n...\n%YAML 1.2\n#z0\n\n#z1\n---\nb: 2\n",
			"a: 1\n...\n%YAML 1.2\n#z0\n\n#z1\n---\nb: 2\n",
		},
		{
			nil,
			"a: 1\n...\n\n#z0\n\n#z1\n\n%YAML 1.2\n---\nb: 2\n",
			"a: 1\n...\n#z0\n\n#z1\n%YAML 1.2\n---\nb: 2\n",
		},
		{nil, "a: 1\n...\n#z0\n\n%YAML 1.2\n---\nb: 2\n", "a: 1\n...\n#z0\n%YAML 1.2\n---\nb: 2\n"},
		{nil, "a: 1\n...\n#z0\n\n#z1\nb: 2\n", "a: 1\n...\n#z0\n---\n#z1\nb: 2\n"},
	} {
		f := formatter(t, row.config)

		out, err := f.Format([]byte(row.in))
		if err != nil || string(out) != row.want {
			t.Errorf("%v: %q was written as %q (%v), want %q", row.config, row.in, out, err, row.want)

			continue
		}

		if again, err := f.Format(out); err != nil || string(again) != row.want {
			t.Errorf("%v: %q was written as %q, and that as %q (%v)", row.config, row.in, out, again, err)
		}
	}
}

// TestContractAMarkersCommentKeepsItsLineUnderEveryConfiguration: under each
// configuration, the comment on the line of a start or an end marker is
// written at the end of that marker's line, whatever the root and whether
// the configuration writes start markers itself, and no marker is written
// twice; a second pass changes nothing.
func TestContractAMarkersCommentKeepsItsLineUnderEveryConfiguration(t *testing.T) {
	t.Parallel()

	inputs := []string{
		"--- #m\na: 1\n",
		"--- #m\n- a\n- b\n",
		"--- #m\n-\n  a\n- b\n",
		"--- #m\n|\n  a\n",
		"--- #m\n[a, b]\n",
		"--- #m\n!t\na: 1\n",
		"--- #m\n&x\n- a\n",
		"--- #m\n",
		"--- #m\n...\n",
		"--- #m\n... #e\n",
		"a: 1\n... #e\n",
		"a: 1\n... #e\n#n\n",
		"- a\n... #e\n---\n- b\n",
		"%YAML 1.2\n--- #m\na: 1\n... #e\n%YAML 1.2\n---\nb: 2\n",
		"--- #m\n... #e\n--- #n\n... #f\n",
		"a\n--- #m\nb\n",
	}

	for name, config := range configurations() {
		f := formatter(t, config)

		for _, input := range inputs {
			out, err := f.Format([]byte(input))
			if err != nil {
				t.Errorf("%s: %q: %v", name, input, err)

				continue
			}

			lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")

			// The padding before a comment is the configuration's.
			for i, line := range lines {
				if head, comment, found := strings.Cut(line, " #"); found {
					lines[i] = strings.TrimRight(head, " ") + " #" + comment
				}
			}

			for _, marker := range []string{"--- #m", "--- #n", "... #e", "... #f"} {
				if strings.Contains(input, marker) && slices.Index(lines, marker) < 0 {
					t.Errorf("%s: %q was written as %q, with no line %q", name, input, out, marker)
				}
			}

			for i := 1; i < len(lines); i++ {
				if strings.HasPrefix(lines[i], "---") && strings.HasPrefix(lines[i-1], "---") &&
					!strings.Contains(input, "---\n---") {
					t.Errorf("%s: %q was written as %q, with two markers in a row", name, input, out)
				}

				if strings.HasPrefix(lines[i], "...") && strings.HasPrefix(lines[i-1], "...") {
					t.Errorf("%s: %q was written as %q, with two end markers in a row", name, input, out)
				}
			}

			if again, err := f.Format(out); err != nil || !bytes.Equal(again, out) {
				t.Errorf("%s: %q was written as %q, and that as %q (%v)", name, input, out, again, err)
			}
		}
	}
}
