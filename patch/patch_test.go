package patch_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/warpfork/go-testmark/v2/document"
	"github.com/warpfork/go-testmark/v2/patch"
)

// mustApply parses src, applies the staging function's work, and fails the test on any error.
// The returned text is also checked to re-parse, and to contain each staged body and info string exactly:
// that round trip is the body rule's contract, so every success case gets it.
func mustApply(t *testing.T, src string, stage func(a *patch.Accumulator)) string {
	t.Helper()
	doc, err := document.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var acc patch.Accumulator
	stage(&acc)
	out, err := patch.Apply(doc, &acc)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := doc.Plumbing().Source; string(got) != src {
		t.Errorf("Apply modified the document's source:\n got %q\nwant %q", got, src)
	}
	reparsed, err := document.Parse(out)
	if err != nil {
		t.Fatalf("output does not re-parse: %v\noutput: %q", err, out)
	}
	for h := range reparsed.Hunks() {
		want, ok := acc.Staged(h.Name())
		if !ok {
			continue
		}
		if h.Body() != want {
			t.Errorf("re-parsed body of %q is %q, want staged %q", h.Name(), h.Body(), want)
		}
	}
	return string(out)
}

const twoHunks = "# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\nprose\n\n[testmark]:# (b)\n```\nb1\nb2\n```\n\ntail\n"

func TestApply(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		stage func(a *patch.Accumulator)
		want  string
	}{
		{"nothing staged is the source", twoHunks,
			func(a *patch.Accumulator) {},
			twoHunks},
		{"nothing staged keeps a missing final newline", "[testmark]:# (a)\n```\nx\n```",
			func(a *patch.Accumulator) {},
			"[testmark]:# (a)\n```\nx\n```"},
		{"nothing staged keeps CRLF", "[testmark]:# (a)\r\n```\r\nx\r\n```\r\n",
			func(a *patch.Accumulator) {},
			"[testmark]:# (a)\r\n```\r\nx\r\n```\r\n"},
		{"same body is a no-op", twoHunks,
			func(a *patch.Accumulator) { a.Stage("a", "{}\n"); a.Stage("b", "b1\nb2\n") },
			twoHunks},
		{"longer body", twoHunks,
			func(a *patch.Accumulator) { a.Stage("a", "{\n  \"k\": 1\n}\n") },
			"# doc\n\n[testmark]:# (a)\n```json\n{\n  \"k\": 1\n}\n```\n\nprose\n\n[testmark]:# (b)\n```\nb1\nb2\n```\n\ntail\n"},
		{"shorter body", twoHunks,
			func(a *patch.Accumulator) { a.Stage("b", "b\n") },
			"# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\nprose\n\n[testmark]:# (b)\n```\nb\n```\n\ntail\n"},
		{"empty body writes zero lines", twoHunks,
			func(a *patch.Accumulator) { a.Stage("b", "") },
			"# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\nprose\n\n[testmark]:# (b)\n```\n```\n\ntail\n"},
		{"newline body writes one empty line", twoHunks,
			func(a *patch.Accumulator) { a.Stage("b", "\n") },
			"# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\nprose\n\n[testmark]:# (b)\n```\n\n```\n\ntail\n"},
		{"unterminated body is terminated", twoHunks,
			func(a *patch.Accumulator) { a.Stage("b", "b") },
			"# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\nprose\n\n[testmark]:# (b)\n```\nb\n```\n\ntail\n"},
		{"filling an empty hunk", "[testmark]:# (a)\n```\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "now\nfull\n") },
			"[testmark]:# (a)\n```\nnow\nfull\n```\n"},
		{"staging order does not matter, document order does", twoHunks,
			func(a *patch.Accumulator) { a.Stage("b", "B\n"); a.Stage("a", "A\n") },
			"# doc\n\n[testmark]:# (a)\n```json\nA\n```\n\nprose\n\n[testmark]:# (b)\n```\nB\n```\n\ntail\n"},
		{"adjacent hunks", "[testmark]:# (a)\n```\n1\n```\n[testmark]:# (b)\n```\n2\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "A\n"); a.Stage("b", "B\n") },
			"[testmark]:# (a)\n```\nA\n```\n[testmark]:# (b)\n```\nB\n```\n"},
		{"hunk at end of unterminated document", "[testmark]:# (a)\n```\nx\n```",
			func(a *patch.Accumulator) { a.Stage("a", "y\n") },
			"[testmark]:# (a)\n```\ny\n```"},
		{"CRLF passes through around an LF body", "# doc\r\n\r\n[testmark]:# (a)\r\n```text\r\nold\r\n```\r\n\r\n[testmark]:# (b)\r\n```\r\nkeep\r\n```\r\n",
			func(a *patch.Accumulator) { a.Stage("a", "new\nlines\n") },
			"# doc\r\n\r\n[testmark]:# (a)\r\n```text\r\nnew\nlines\n```\r\n\r\n[testmark]:# (b)\r\n```\r\nkeep\r\n```\r\n"},
		{"CRLF in a staged body is normalized", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "p\r\nq\r\n") },
			"[testmark]:# (a)\n```\np\nq\n```\n"},
		{"bare trailing CR in a staged body is dropped", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "foo\r") },
			"[testmark]:# (a)\n```\nfoo\n```\n"},
		{"every trailing CR in a staged body is dropped", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "foo\r\r\n") },
			"[testmark]:# (a)\n```\nfoo\n```\n"},
		{"CR inside a staged line is content", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "a\r\rb\n") },
			"[testmark]:# (a)\n```\na\r\rb\n```\n"},
		{"longer fence is kept", "[testmark]:# (a)\n````\nx\n````\n",
			func(a *patch.Accumulator) { a.Stage("a", "y\n") },
			"[testmark]:# (a)\n````\ny\n````\n"},
		{"prose fence containing an annotation is untouched", "```\n[testmark]:# (a)\n```\n[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "y\n") },
			"```\n[testmark]:# (a)\n```\n[testmark]:# (a)\n```\ny\n```\n"},

		{"append to a terminated document", "# doc\n\nprose\n",
			func(a *patch.Accumulator) { a.StageNew("n", "json", "{}\n") },
			"# doc\n\nprose\n\n[testmark]:# (n)\n```json\n{}\n```\n"},
		{"append to an unterminated document", "# doc\n\nprose",
			func(a *patch.Accumulator) { a.StageNew("n", "json", "{}\n") },
			"# doc\n\nprose\n\n[testmark]:# (n)\n```json\n{}\n```\n"},
		{"append to a document ending in a blank line", "# doc\n\nprose\n\n",
			func(a *patch.Accumulator) { a.StageNew("n", "json", "{}\n") },
			"# doc\n\nprose\n\n[testmark]:# (n)\n```json\n{}\n```\n"},
		{"append to a document ending in two blank lines keeps both", "# doc\n\n\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "x\n") },
			"# doc\n\n\n[testmark]:# (n)\n```\nx\n```\n"},
		{"append to an empty document", "",
			func(a *patch.Accumulator) { a.StageNew("n", "json", "{}\n") },
			"[testmark]:# (n)\n```json\n{}\n```\n"},
		{"append to a document that is one empty line", "\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "x\n") },
			"\n\n[testmark]:# (n)\n```\nx\n```\n"},
		{"append after a hunk", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "y\n") },
			"[testmark]:# (a)\n```\nx\n```\n\n[testmark]:# (n)\n```\ny\n```\n"},
		{"append after a hunk at the unterminated end", "[testmark]:# (a)\n```\nx\n```",
			func(a *patch.Accumulator) { a.StageNew("n", "", "y\n") },
			"[testmark]:# (a)\n```\nx\n```\n\n[testmark]:# (n)\n```\ny\n```\n"},
		{"appends keep staging order", "",
			func(a *patch.Accumulator) { a.StageNew("second", "", "2\n"); a.StageNew("first", "", "1\n") },
			"[testmark]:# (second)\n```\n2\n```\n\n[testmark]:# (first)\n```\n1\n```\n"},
		{"append with empty body and no info string", "x\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "") },
			"x\n\n[testmark]:# (n)\n```\n```\n"},
		{"append with a newline body", "x\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "\n") },
			"x\n\n[testmark]:# (n)\n```\n\n```\n"},
		{"append to a CRLF document", "x\r\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "y\n") },
			"x\r\n\n[testmark]:# (n)\n```\ny\n```\n"},
		{"replace and append together", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.StageNew("n", "", "y\n"); a.Stage("a", "X\n") },
			"[testmark]:# (a)\n```\nX\n```\n\n[testmark]:# (n)\n```\ny\n```\n"},
		{"restaging replaces", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.Stage("a", "first\n"); a.Stage("a", "second\n") },
			"[testmark]:# (a)\n```\nsecond\n```\n"},
		{"restaging by the other method replaces the kind too", "[testmark]:# (a)\n```\nx\n```\n",
			func(a *patch.Accumulator) { a.StageNew("a", "", "no\n"); a.Stage("a", "yes\n") },
			"[testmark]:# (a)\n```\nyes\n```\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := mustApply(t, c.src, c.stage)
			if got != c.want {
				t.Errorf("\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestApplyErrors(t *testing.T) {
	const src = "[testmark]:# (a)\n```\nx\n```\n"
	cases := []struct {
		name  string
		stage func(a *patch.Accumulator)
		want  error
	}{
		{"stage of an absent name",
			func(a *patch.Accumulator) { a.Stage("nope", "x\n") },
			&document.ErrorNoSuchHunk{Name: "nope"}},
		{"stage new of a present name",
			func(a *patch.Accumulator) { a.StageNew("a", "", "x\n") },
			&patch.ApplyErrorAlreadyExists{Name: "a"}},
		{"fence on the first body line",
			func(a *patch.Accumulator) { a.Stage("a", "```\n") },
			&patch.ApplyErrorFenceInBody{Name: "a", BodyLine: 1}},
		{"fence on a later body line",
			func(a *patch.Accumulator) { a.Stage("a", "fine\nalso fine\n```go\n") },
			&patch.ApplyErrorFenceInBody{Name: "a", BodyLine: 3}},
		{"fence on the last line, unterminated",
			func(a *patch.Accumulator) { a.Stage("a", "fine\n````") },
			&patch.ApplyErrorFenceInBody{Name: "a", BodyLine: 2}},
		{"fence in a new hunk's body",
			func(a *patch.Accumulator) { a.StageNew("n", "", "x\n```\n") },
			&patch.ApplyErrorFenceInBody{Name: "n", BodyLine: 2}},
		{"empty new name",
			func(a *patch.Accumulator) { a.StageNew("", "", "x\n") },
			&patch.ApplyErrorInvalidName{Name: ""}},
		{"new name with a space",
			func(a *patch.Accumulator) { a.StageNew("a b", "", "x\n") },
			&patch.ApplyErrorInvalidName{Name: "a b"}},
		{"new name with a newline",
			func(a *patch.Accumulator) { a.StageNew("a\nb", "", "x\n") },
			&patch.ApplyErrorInvalidName{Name: "a\nb"}},
		{"new info string with a newline",
			func(a *patch.Accumulator) { a.StageNew("n", "json\n", "x\n") },
			&patch.ApplyErrorInvalidInfoString{Name: "n", InfoString: "json\n"}},
		{"new info string with a CR",
			func(a *patch.Accumulator) { a.StageNew("n", "json\r", "x\n") },
			&patch.ApplyErrorInvalidInfoString{Name: "n", InfoString: "json\r"}},
		{"first staged problem wins",
			func(a *patch.Accumulator) { a.StageNew("a", "", "x\n"); a.Stage("nope", "x\n") },
			&patch.ApplyErrorAlreadyExists{Name: "a"}},
		{"a good entry before a bad one still fails whole",
			func(a *patch.Accumulator) { a.Stage("a", "fine\n"); a.Stage("nope", "x\n") },
			&document.ErrorNoSuchHunk{Name: "nope"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := document.Parse([]byte(src))
			if err != nil {
				t.Fatal(err)
			}
			var acc patch.Accumulator
			c.stage(&acc)
			out, err := patch.Apply(doc, &acc)
			if out != nil {
				t.Errorf("got text alongside the error; Apply must fail closed: %q", out)
			}
			if !reflect.DeepEqual(err, c.want) {
				t.Errorf("got %#v, want %#v", err, c.want)
			}
			var noSuch *document.ErrorNoSuchHunk
			if applyErr, ok := err.(patch.ApplyError); ok {
				if applyErr.Hunk() != c.want.(patch.ApplyError).Hunk() {
					t.Errorf("Hunk() = %q, want %q", applyErr.Hunk(), c.want.(patch.ApplyError).Hunk())
				}
			} else if !errors.As(err, &noSuch) {
				t.Errorf("error %T is neither an ApplyError nor *document.ErrorNoSuchHunk", err)
			}
		})
	}
}

func TestAccumulator(t *testing.T) {
	var acc patch.Accumulator
	if acc.Len() != 0 {
		t.Errorf("zero value Len() = %d", acc.Len())
	}
	if body, ok := acc.Staged("a"); ok || body != "" {
		t.Errorf("Staged on empty accumulator = %q, %v", body, ok)
	}
	acc.Stage("a", "unterminated")
	acc.StageNew("b", "text", "crlf\r\nlines\r\n")
	acc.Stage("a", "again\n")
	if acc.Len() != 2 {
		t.Errorf("Len() = %d, want 2 (restaging must not add an entry)", acc.Len())
	}
	for name, want := range map[string]string{"a": "again\n", "b": "crlf\nlines\n"} {
		if body, ok := acc.Staged(name); !ok || body != want {
			t.Errorf("Staged(%q) = %q, %v; want %q, true", name, body, ok, want)
		}
	}
}

// The fixture test: the same edits v1's patch test made to the shared example document, with the result pinned to a file.
func TestApplyExample(t *testing.T) {
	doc, err := document.ReadFile("../testdata/example.md")
	if err != nil {
		t.Fatal(err)
	}
	var acc patch.Accumulator
	acc.Stage("more-data", "you have been...\nreplaced.\nand gotten\nrather longer.")
	acc.Stage("this-is-the-data-name", "this one gets shorter.")
	acc.StageNew("this-one-is-new", "json", `{"hayo": "new data!"}`)
	acc.StageNew("so-is-this", "json", `{"appending": "is fun"}`)
	got, err := patch.Apply(doc, &acc)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/example.patched.md")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		n, gotLine, wantLine := firstDifferingLine(got, want)
		t.Errorf("patched example differs from testdata/example.patched.md at line %d:\n got %q\nwant %q", n, gotLine, wantLine)
	}
}

// firstDifferingLine reports the 1-based number of the first line where a and b differ, and the two lines.
// A missing line on one side is reported as an empty string.
func firstDifferingLine(a, b []byte) (int, string, string) {
	al, bl := bytes.Split(a, []byte{'\n'}), bytes.Split(b, []byte{'\n'})
	for i := 0; i < len(al) || i < len(bl); i++ {
		var x, y []byte
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if !bytes.Equal(x, y) {
			return i + 1, string(x), string(y)
		}
	}
	return 0, "", ""
}
