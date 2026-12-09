package document_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/warpfork/go-testmark/v2/document"
)

type expectedHunk struct {
	name, infoString, body string
	line                   int
}

var exampleHunks = []expectedHunk{
	{"this-is-the-data-name", "text", "the content of this code block is data which can be read,\nand *replaced*, by testmark.\n", 13},
	{"more-data", "go", "func OtherMarkdownParsers() (shouldHighlight bool) {\n\treturn true\n}\n", 36},
	{"cannot-describe-no-linebreak", "", "A markdown codeblock always has a trailing linebreak before its close indicator, you see.\n", 70},
}

func checkHunks(t *testing.T, doc *document.Document, want []expectedHunk) {
	t.Helper()
	if doc.Len() != len(want) {
		t.Fatalf("got %d hunks, want %d", doc.Len(), len(want))
	}
	i := 0
	for h := range doc.Hunks() {
		w := want[i]
		if h.Name() != w.name || h.InfoString() != w.infoString || h.Body() != w.body || h.Line() != w.line || !h.Exists() {
			t.Errorf("hunk %d: got {%q %q %q %d}, want {%q %q %q %d}", i, h.Name(), h.InfoString(), h.Body(), h.Line(), w.name, w.infoString, w.body, w.line)
		}
		if doc.Hunk(w.name) != h {
			t.Errorf("hunk %d: lookup by name %q returned a different hunk", i, w.name)
		}
		i++
	}
}

func TestParseExample(t *testing.T) {
	doc, err := document.ReadFile("../testdata/example.md")
	if err != nil {
		t.Fatal(err)
	}
	checkHunks(t, doc, exampleHunks)
}

func TestParseExampleCRLF(t *testing.T) {
	src, err := os.ReadFile("../testdata/example.md")
	if err != nil {
		t.Fatal(err)
	}
	src = bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))
	doc, err := document.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	checkHunks(t, doc, exampleHunks)
	// The plumbing keeps the source's bytes; only bodies are normalized.
	p := doc.Plumbing()
	if !bytes.HasSuffix(p.Lines[0], []byte("\r")) {
		t.Errorf("plumbing line 0 lost its CR: %q", p.Lines[0])
	}
	if !bytes.Equal(bytes.Join(p.Lines, []byte("\n")), src) {
		t.Errorf("joining plumbing lines does not reproduce the source")
	}
}

func TestParseBodies(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want expectedHunk
	}{
		{"two lines", "[testmark]:# (x)\n```\na\nb\n```\n", expectedHunk{"x", "", "a\nb\n", 1}},
		{"empty", "[testmark]:# (x)\n```\n```\n", expectedHunk{"x", "", "", 1}},
		{"one blank line", "[testmark]:# (x)\n```\n\n```\n", expectedHunk{"x", "", "\n", 1}},
		{"no final newline in source", "[testmark]:# (x)\n```\na\n```", expectedHunk{"x", "", "a\n", 1}},
		{"info string trimmed", "[testmark]:# (x)\n```  json \nx\n```\n", expectedHunk{"x", "json", "x\n", 1}},
		{"name extension space ignored", "[testmark]:# (x reserved for later)\n```\nx\n```\n", expectedHunk{"x", "", "x\n", 1}},
		{"name with inner padding", "[testmark]:# ( x )\n```\nx\n```\n", expectedHunk{"x", "", "x\n", 1}},
		{"after prose", "# title\n\nprose\n\n[testmark]:# (x)\n```\nx\n```\n", expectedHunk{"x", "", "x\n", 5}},
		{"annotation inside prose fence is prose", "```\n[testmark]:# (not-me)\n```\n[testmark]:# (x)\n```\nx\n```\n", expectedHunk{"x", "", "x\n", 4}},
		{"longer fence still opens and closes", "[testmark]:# (x)\n````\nx\n````\n", expectedHunk{"x", "`", "x\n", 1}},
		{"CRLF line", "[testmark]:# (x)\n```\nfoo\r\n```\n", expectedHunk{"x", "", "foo\n", 1}},
		{"every trailing CR is stripped", "[testmark]:# (x)\n```\nfoo\r\r\n```\n", expectedHunk{"x", "", "foo\n", 1}},
		{"CR inside a line is content", "[testmark]:# (x)\n```\na\r\rb\n```\n", expectedHunk{"x", "", "a\r\rb\n", 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := document.Parse([]byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			checkHunks(t, doc, []expectedHunk{c.want})
		})
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want document.ParseError
	}{
		{"missing parens", "[testmark]:# x\n```\nx\n```\n", &document.ParseErrorMalformedAnnotation{At: 1}},
		{"trailing whitespace", "[testmark]:# (x) \n```\nx\n```\n", &document.ParseErrorMalformedAnnotation{At: 1}},
		{"no space before paren", "[testmark]:#(x)\n```\nx\n```\n", &document.ParseErrorMalformedAnnotation{At: 1}},
		{"empty name", "[testmark]:# ()\n```\nx\n```\n", &document.ParseErrorEmptyName{At: 1}},
		{"blank name", "[testmark]:# (  )\n```\nx\n```\n", &document.ParseErrorEmptyName{At: 1}},
		{"blank line before fence", "[testmark]:# (x)\n\n```\nx\n```\n", &document.ParseErrorDanglingAnnotation{At: 1, Name: "x"}},
		{"annotation at end of file", "prose\n[testmark]:# (x)\n", &document.ParseErrorDanglingAnnotation{At: 2, Name: "x"}},
		{"unclosed hunk fence", "[testmark]:# (x)\n```\nx\n", &document.ParseErrorUnclosedFence{At: 2, Name: "x"}},
		{"unclosed prose fence", "```\nx\n", &document.ParseErrorUnclosedFence{At: 1}},
		{"duplicate name", "[testmark]:# (x)\n```\n```\n\n[testmark]:# (x)\n```\n```\n", &document.ParseErrorDuplicateName{At: 5, Name: "x", First: 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc, err := document.Parse([]byte(c.src))
			if doc != nil {
				t.Errorf("got a document alongside the error; parse must fail closed")
			}
			var got document.ParseError
			if !errors.As(err, &got) {
				t.Fatalf("got %v (%T), want a ParseError", err, err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, want %#v", got, c.want)
			}
			if got.Line() != c.want.Line() {
				t.Errorf("Line() = %d, want %d", got.Line(), c.want.Line())
			}
		})
	}
}

func TestParseDuplicateFixture(t *testing.T) {
	_, err := document.ReadFile("../testdata/exampleWithDuplicateHunks.md")
	var dup *document.ParseErrorDuplicateName
	if !errors.As(err, &dup) {
		t.Fatalf("got %v, want a duplicate name error", err)
	}
	if !strings.HasPrefix(err.Error(), "../testdata/exampleWithDuplicateHunks.md: ") {
		t.Errorf("ReadFile error does not name the file: %q", err.Error())
	}
}

func TestNoneHunk(t *testing.T) {
	doc, err := document.Parse([]byte("[testmark]:# (x)\n```\nx\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	h := doc.Hunk("nope")
	if h == nil {
		t.Fatal("lookup returned nil; it must return a none hunk")
	}
	if h.Exists() {
		t.Error("none hunk claims to exist")
	}
	if h.Name() != "nope" {
		t.Errorf("none hunk Name() = %q, want the looked-up name", h.Name())
	}
	for _, access := range []struct {
		name string
		fn   func()
	}{
		{"Body", func() { h.Body() }},
		{"InfoString", func() { h.InfoString() }},
		{"Line", func() { h.Line() }},
	} {
		t.Run(access.name, func(t *testing.T) {
			defer func() {
				r := recover()
				e, ok := r.(*document.ErrorNoSuchHunk)
				if !ok {
					t.Fatalf("recovered %v (%T), want *ErrorNoSuchHunk", r, r)
				}
				if e.Name != "nope" {
					t.Errorf("panic names %q, want %q", e.Name, "nope")
				}
			}()
			access.fn()
		})
	}
}

func TestPlumbingSpans(t *testing.T) {
	doc, err := document.Parse([]byte("prose\n[testmark]:# (a)\n```\n1\n2\n```\n[testmark]:# (b)\n```\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	p := doc.Plumbing()
	want := []document.HunkSpan{
		{Hunk: doc.Hunk("a"), LineOpen: 1, LineBody: 3, LineClose: 5},
		{Hunk: doc.Hunk("b"), LineOpen: 6, LineBody: 8, LineClose: 8},
	}
	if !reflect.DeepEqual(p.Spans, want) {
		t.Errorf("spans:\n got %+v\nwant %+v", p.Spans, want)
	}
}

func TestNormalizeBody(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"\n", "\n"},
		{"a", "a\n"},
		{"a\n", "a\n"},
		{"a\r\nb", "a\nb\n"},
		{"a\r\n", "a\n"},
		{"foo\r", "foo\n"},
		{"foo\r\r\n", "foo\n"},
		{"a\r\rb\n", "a\r\rb\n"},
	}
	for _, c := range cases {
		if got := document.NormalizeBody(c.in); got != c.want {
			t.Errorf("NormalizeBody(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
