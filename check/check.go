// Package check is the third tier of testmark: comparing actual output against a hunk's body, or regenerating the hunk from it.
//
// A Checker wraps one document.
// In normal mode, Check compares an actual value against the named hunk's body, and a difference is an error carrying a diff.
// In regen mode, a difference is staged as the hunk's new body instead, and WriteBack writes the patched document to disk.
// Regen mode is chosen by the TESTMARK_REGEN environment variable, so the same test code serves both:
// `go test` asserts; `TESTMARK_REGEN=1 go test` rewrites the fixtures, and `git diff` is the review.
// An empty hunk is how a new expectation starts: write it, run regen, read the diff.
//
// Wiring one into a test is this:
//
//	doc, err := document.ReadFile(path)
//	if err != nil {
//		t.Fatal(err)
//	}
//	chk := check.New(doc)
//	t.Cleanup(func() {
//		if err := chk.WriteBack(path); err != nil {
//			t.Error(err)
//		}
//	})
//	for _, tc := range cases {
//		if err := chk.Check(tc.name+"/output", run(tc.input)); err != nil {
//			t.Error(err)
//		}
//	}
//	for _, h := range chk.Unchecked() {
//		t.Errorf("%s:%d: hunk %q was never checked", path, h.Line(), h.Name())
//	}
//
// The tmtest package does this wiring for you; this package is for harnesses that need to own it.
//
// # Lifecycle
//
// One Checker per document.
// Two Checkers over the same file each know only their own staged bodies, so the second WriteBack would discard the first.
// Within one process, one Checker serves any number of goroutines: Check is safe for concurrent use.
//
// Call WriteBack after every Check has run and before the process exits.
// A t.Cleanup on the test that created the Checker is the usual place; nothing writes the file otherwise.
// Note that `go test ./...` runs each package's tests in its own process, with no coordination:
// two packages that regenerate the same file at once will lose writes.
//
// # What regen does not do
//
// Regen rewrites the bodies of hunks the document has; it never creates one.
// A Check of a name the document lacks is an error in both modes, so a typo in a hunk name is found rather than materialized.
// A tool that means to add hunks uses patch.Accumulator.StageNew.
package check

import (
	"fmt"
	"os"
	"sync"

	"github.com/warpfork/go-testmark/v2/document"
	"github.com/warpfork/go-testmark/v2/patch"
)

// RegenMode reports whether the TESTMARK_REGEN environment variable is set, to any value, the empty string included.
// New reads it; this is exported for harnesses that need to know the mode themselves.
func RegenMode() bool {
	_, set := os.LookupEnv("TESTMARK_REGEN")
	return set
}

// Checker is assert-or-regen over one document.  See the package documentation for the lifecycle.
// Check and Unchecked are safe for concurrent use.
type Checker struct {
	doc   *document.Document
	regen bool

	mu      sync.Mutex
	patches patch.Accumulator
	// claims holds the first value each hunk was checked with, for conflict detection,
	// kept apart from patches, which only holds differences: a first check that matched still claims the hunk.
	claims map[string]string
}

// New is a Checker over doc, in regen mode if RegenMode reports it.
func New(doc *document.Document) *Checker {
	return NewWithMode(doc, RegenMode())
}

// NewWithMode is a Checker over doc with the mode chosen explicitly, for testing harness code without touching the environment.
func NewWithMode(doc *document.Document, regen bool) *Checker {
	return &Checker{doc: doc, regen: regen, claims: make(map[string]string)}
}

// Check compares actual, after document.NormalizeBody, against the named hunk's body.
// The normalization is deliberate: a body cannot lack a final newline, so comparing actual as given would make output without one never match, and regen never converge.
// So a missing final newline or a CRLF in actual is not a mismatch; an assertion that must be byte-exact compares against the hunk's Body directly.
//
// Normal mode: a difference is *CheckErrorMismatch.
// Regen mode: a difference is staged as the hunk's new body, and the result is nil.
// Staging does not change what the hunk's Body returns; a test that reads a hunk it also checks sees the old text until the next run.
// Both modes: a name the document lacks is *document.ErrorNoSuchHunk,
// and a second Check of one name with a different value from the first is *CheckErrorConflict, whether or not the first matched.
// A second Check with the same value is compared like the first.
func (c *Checker) Check(name string, actual string) error {
	h := c.doc.Hunk(name)
	if !h.Exists() {
		return &document.ErrorNoSuchHunk{Name: name}
	}
	actual = document.NormalizeBody(actual)
	c.mu.Lock()
	defer c.mu.Unlock()
	if earlier, claimed := c.claims[name]; claimed && earlier != actual {
		return &CheckErrorConflict{Name: name, Earlier: earlier, Later: actual}
	}
	c.claims[name] = actual
	expected := h.Body()
	if actual == expected {
		return nil
	}
	if c.regen {
		c.patches.Stage(name, actual)
		return nil
	}
	return &CheckErrorMismatch{Name: name, Expected: expected, Actual: actual}
}

// Document is the document being checked.
func (c *Checker) Document() *document.Document {
	return c.doc
}

// Patches is the accumulator Check stages into in regen mode.
// The accumulator itself is not synchronized: use it once the checks are done.
func (c *Checker) Patches() *patch.Accumulator {
	return &c.patches
}

// Unchecked is every hunk never passed to Check, in document order.
// A harness reports these so an expectation nothing reads cannot rot unnoticed.
func (c *Checker) Unchecked() []*document.Hunk {
	c.mu.Lock()
	defer c.mu.Unlock()
	var hunks []*document.Hunk
	for h := range c.doc.Hunks() {
		if _, checked := c.claims[h.Name()]; !checked {
			hunks = append(hunks, h)
		}
	}
	return hunks
}

// WriteBack writes the document with its staged bodies spliced in to path.
// A no-op when nothing is staged, so a harness calls it unconditionally.
// The text is built in full before the file is opened, so an error from patch.Apply (a staged body containing a fence line) leaves the file as it was.
func (c *Checker) WriteBack(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.patches.Len() == 0 {
		return nil
	}
	text, err := patch.Apply(c.doc, &c.patches)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, text, 0o644)
}
