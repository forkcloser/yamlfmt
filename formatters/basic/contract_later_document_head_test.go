// What the formatter writes before the head comment of a later document
// whose marker it writes itself, or that is the first one it encodes.

package basic_test

import (
	"testing"
)

// TestContractALaterDocumentsHeadCommentAroundAnEmptyDocument: a comment
// before the marker of a later document is that document's when the end of
// the one before is marked. The end marker is written before an empty
// document's comment, and before the comment of a document that follows
// only empty ones: without it the next pass read the comment as the foot,
// or the content, of the document before.
func TestContractALaterDocumentsHeadCommentAroundAnEmptyDocument(t *testing.T) {
	t.Parallel()

	for _, config := range []map[string]any{{}, {"retain_line_breaks": true}} {
		f := formatter(t, config)

		for _, in := range []string{
			"a: 1\n...\n# c\n---\n",
			"a: 1\n...\n# c\n---\n---\nb: 1\n",
			"a: 1\n...\n# c\n--- # d\n",
			"---\n...\n# c\n---\nb: 1\n",
			"---\n...\n# c\n---\n",
			"---\n---\n...\n# c\n---\nb: 1\n...\n# d\n---\nc: 1\n",
			"# z\n---\n...\n# c\n---\nb: 1\n",
			// A comment of the last key before the end marker.
			"a: 1\n# f\n\n...\n# c\n---\n",
			// What comes before an empty line in a comment that starts
			// right after the end marker is the foot of the document
			// before: an empty line after the marker keeps it whole.
			"a: 1\n...\n\n# c\n\n# d\n---\n",
			"a: 1\n...\n\n# c\n\n---\n",
			"---\n...\n\n# c\n\n# d\n---\nb: 1\n",
			// A directive needs the end marker too: one marker serves both.
			"---\n...\n%YAML 1.2\n# c\n---\na\n",
			"---\n...\n# b\n%YAML 1.2\n# c\n---\na\n",
			"a: 1\n...\n%YAML 1.2\n# c\n---\nb: 1\n",
			// No comment, and a first document's: no end marker.
			"a: 1\n---\n",
			"---\n---\nb: 1\n",
			"# z\n---\n",
		} {
			out, err := f.Format([]byte(in))
			if err != nil {
				t.Fatalf("%v: %q: %v", config, in, err)
			}

			if string(out) != in {
				t.Errorf("%v: %q was written as %q", config, in, out)
			}
		}
	}

	// The encoder writes no empty line for one that ends a comment, so
	// none is written after the end marker for it.
	f := formatter(t, map[string]any{})

	out, err := f.Format([]byte("---\n...\n\n# c\n\n---\nb: 1\n"))
	if err != nil {
		t.Fatal(err)
	}

	if want := "---\n...\n# c\n---\nb: 1\n"; string(out) != want {
		t.Errorf("written as %q, want %q", out, want)
	}
}
