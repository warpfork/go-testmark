package tmtest

import (
	"strings"
	"testing"

	"github.com/warpfork/go-testmark/v2/document"
)

// Case is what a Rule's Exercise function gets: a view of one case's hunks in one file.
// Every hunk reached through it counts as used.
type Case struct {
	file    *file
	rule    Rule
	name    string
	trigger *document.Hunk
	t       *testing.T // The case's subtest; set when the subtest starts.
}

// Name is the case name: the trigger's name minus its last segment, e.g. `greeting`; or the whole name, for a trigger with no `/`.
func (c *Case) Name() string {
	return c.name
}

// Path is the fixture file's path as given to Run, RunFile, or RunFiles.
// For messages, and for the state a harness keeps across files itself (a uniqueness check on case names, say).
func (c *Case) Path() string {
	return c.file.path
}

// Trigger is the hunk that matched the rule.
func (c *Case) Trigger() *Hunk {
	return &Hunk{c: c, h: c.trigger}
}

// Hunk is the hunk named CASE/rel, or a none hunk if the file lacks it.
func (c *Case) Hunk(rel string) *Hunk {
	return c.DocHunk(c.name + "/" + rel)
}

// DocHunk is the hunk with the given whole name, anywhere in the file, or a none hunk if the file lacks it.
func (c *Case) DocHunk(name string) *Hunk {
	h := c.file.doc.Hunk(name)
	if h.Exists() {
		c.file.markUsed(h)
	}
	return &Hunk{c: c, h: h}
}

// Hunk is a document hunk as seen from a case.
// It has the accessors of document.Hunk with the same semantics,
// except that content access on a none hunk is t.Fatalf naming the file, the case, and the hunk, rather than a panic:
// a panic would abort the whole test binary, and someone editing fixtures wants every missing hunk reported in one run.
type Hunk struct {
	c *Case
	h *document.Hunk
}

// Exists is false for a none hunk: the result of looking up a name the file lacks.
func (h *Hunk) Exists() bool {
	return h.h.Exists()
}

// Name is the hunk's whole name, e.g. `greeting/input`.  For a none hunk, it is the name that was looked up.
func (h *Hunk) Name() string {
	return h.h.Name()
}

// Body is the hunk's content: its lines, each LF-terminated, so it is empty or ends in a newline.
// On a none hunk, t.Fatalf.
func (h *Hunk) Body() string {
	h.c.t.Helper()
	h.mustExist()
	return h.h.Body()
}

// InfoString is the text after the opening fence's first three backticks, trimmed.
// On a none hunk, t.Fatalf.
func (h *Hunk) InfoString() string {
	h.c.t.Helper()
	h.mustExist()
	return h.h.InfoString()
}

// Line is the 1-based line number of the hunk's annotation in the file.
// On a none hunk, t.Fatalf.
func (h *Hunk) Line() int {
	h.c.t.Helper()
	h.mustExist()
	return h.h.Line()
}

// Check compares actual against this hunk's body, after document.NormalizeBody.
// The normalization is deliberate: a body cannot lack a final newline, so comparing actual as given would make output without one never match, and regen never converge.
// So a missing final newline or a CRLF in actual is not a mismatch; an assertion that must be byte-exact compares against Body directly.
// A match returns true.
// A mismatch is t.Error with a diff, and returns false; `if !h.Check(out) { t.FailNow() }` is the early-abort spelling.
// Under TESTMARK_REGEN a mismatch is staged for writing back, and returns true.
// Staging does not change what Body returns; a case that reads a hunk it also checks sees the old text until the next run.
// A second Check of one hunk with a different value is t.Error in either mode.
// On a none hunk, t.Fatalf, showing the value: a case whose tool failed when no `error` hunk was expected gets to see why.
func (h *Hunk) Check(actual string) bool {
	t := h.c.t
	t.Helper()
	if !h.h.Exists() {
		t.Fatalf("%s: case %q: no hunk %q to check against (regen fills a block but never creates one; add an empty block); the value was:\n%s",
			h.c.file.path, h.c.name, h.h.Name(), indent(document.NormalizeBody(actual)))
	}
	if err := h.c.file.chk.Check(h.h.Name(), actual); err != nil {
		t.Errorf("%s:%d: %v", h.c.file.path, h.h.Line(), err)
		return false
	}
	return true
}

func (h *Hunk) mustExist() {
	if !h.h.Exists() {
		h.c.t.Helper()
		h.c.t.Fatalf("%s: case %q: no hunk %q", h.c.file.path, h.c.name, h.h.Name())
	}
}

// indent prefixes each line with a tab, so a multi-line value reads as a block under the message that introduces it.
func indent(text string) string {
	if text == "" {
		return "\t(empty)\n"
	}
	return "\t" + strings.ReplaceAll(strings.TrimSuffix(text, "\n"), "\n", "\n\t") + "\n"
}
