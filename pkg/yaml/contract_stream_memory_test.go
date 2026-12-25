// What a Decoder holds of the documents it has read.

package yaml_test

import (
	"io"
	"runtime"
	"testing"

	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// repeated reads a text a number of times over.
type repeated struct {
	text string
	left int
	rest string
}

func (r *repeated) Read(p []byte) (int, error) {
	if r.rest == "" {
		if r.left == 0 {
			return 0, io.EOF
		}

		r.left--
		r.rest = r.text
	}

	n := copy(p, r.rest)
	r.rest = r.rest[n:]

	return n, nil
}

// heapHeld is the bytes of the heap in use once what nothing holds is freed.
func heapHeld() uint64 {
	var stats runtime.MemStats

	// What is measured is what is still held: the collector has to run.
	//revive:disable-next-line:call-to-gc
	runtime.GC()
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}

// TestContractADecoderHoldsNothingOfTheDocumentsItRead: what a Decoder
// holds does not grow with the documents it has read: not with their
// comments, nor with the collections and the keys that span lines, whose
// first token might have been a key until its line ended. The second half
// of a stream leaves it holding what the first half did.
//
//nolint:paralleltest // measures what the process holds
func TestContractADecoderHoldsNothingOfTheDocumentsItRead(t *testing.T) {
	const (
		documents = 40000
		growth    = 512 << 10
	)

	for _, text := range []string{
		"k: v # c\n---\n",
		"# h\n- a # l\n# f\n---\n",
		"k: v\n...\n\n# c\n---\n",
		"[a, # c\n b]\n---\n",
		"[a,\n b]\n---\n",
		"? k\n: v\n---\n",
	} {
		decoder := yaml.NewDecoder(&repeated{text: text, left: 2 * documents})

		read := func() {
			for range documents {
				var document yaml.Node

				if err := decoder.Decode(&document); err != nil {
					t.Fatalf("%q: %v", text, err)
				}
			}
		}

		read()

		half := heapHeld()

		read()

		if whole := heapHeld(); whole > half+growth {
			t.Errorf("%q: the decoder holds %d bytes more after %d documents more, over %d",
				text, whole-half, documents, growth)
		}

		runtime.KeepAlive(decoder)
	}
}
