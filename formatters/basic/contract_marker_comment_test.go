// What the formatter does with the comments at a document's start marker
// and under a directive: they stay where they were read, and are written
// there again on a second run.

package basic_test

import "testing"

// TestContractACommentAtAStartMarkerStaysThere: the comment on the line of
// a start marker stays on it, and where no marker is written it takes a
// line of its own before the content, at the content's indent; the empty
// line after it stays. The comment under a marker stays on the line under
// it, with no empty line between. The comment under a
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
		{nil, "--- #z0\na: 1\n", "#z0\na: 1\n"},
		{nil, "a: 1\n--- #z0\n", "a: 1\n--- #z0\n"},
		{nil, "--- #z0\n", "--- #z0\n"},
		{nil, "--- #z0\n#z1\n---\na\n", "--- #z0\n#z1\n---\na\n"},
		{nil, "a: 1\n--- :0 #z0\n", "a: 1\n---\n:0 #z0\n"},
		{nil, "--- #z0\n#z1\na: 1\n", "#z0\n#z1\na: 1\n"},
		{nil, "--- #z0\n\n#z1\na: 1\n", "#z0\n\n#z1\na: 1\n"},
		{nil, "--- #z0\n\na: 1\n", "#z0\n\na: 1\n"},
		{nil, "--- #z0\n- a\n", "#z0\n- a\n"},
		{nil, "a: 1\n--- #z0\n\n#z1\nb: 2\n", "a: 1\n--- #z0\n\n#z1\nb: 2\n"},
		{nil, "a\n--- #z0\n\n#z1\n", "a\n--- #z0\n\n#z1\n"},
		{root, "--- #z0\n- a\n- b\n", "  #z0\n  - a\n  - b\n"},
		{root, "--- #z0\n\n#z1\n- a\n", "#z0\n\n  #z1\n  - a\n"},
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
