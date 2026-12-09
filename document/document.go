// Package document is the bottom tier of testmark: parsing a markdown document into named hunks, and reading them.
//
// A hunk is a fenced code block immediately preceded by an annotation line of the form `[testmark]:# (name)`.
// Everything else in the document is prose, ignored here and preserved byte-for-byte by the patch tier.
//
// Parsing fails closed: anything that looks like testmark but isn't well-formed is an error, not a skipped hunk,
// because a hunk silently skipped is a test silently unexercised.
//
// Lookups never return nil.  A name the document lacks yields a none hunk, which reports Exists() == false
// and panics with *ErrorNoSuchHunk on any content access.  This keeps accessor chains short while still failing loudly, with the name, at the point of use.
package document

import (
	"iter"
	"strings"
)

// Document is an immutable parsed view of one markdown document.
type Document struct {
	src    []byte
	lines  [][]byte
	hunks  []*Hunk
	spans  []HunkSpan
	byName map[string]*Hunk
}

// Hunks yields every hunk in document order.
func (d *Document) Hunks() iter.Seq[*Hunk] {
	return func(yield func(*Hunk) bool) {
		for _, h := range d.hunks {
			if !yield(h) {
				return
			}
		}
	}
}

// Hunk looks up a hunk by its whole name.
// It never returns nil: an absent name yields a none hunk (see Hunk.Exists).
func (d *Document) Hunk(name string) *Hunk {
	if h, ok := d.byName[name]; ok {
		return h
	}
	return &Hunk{name: name}
}

// Len is the number of hunks.
func (d *Document) Len() int {
	return len(d.hunks)
}

// Plumbing exposes the line table and hunk spans that patching is built on.
// Most users never need this; it exists because the patch tier lives in another package, and for tools that want zero-copy access.
// The slices share memory with the document and must not be modified.
func (d *Document) Plumbing() Plumbing {
	return Plumbing{Source: d.src, Lines: d.lines, Spans: d.spans}
}

// Plumbing is a document's guts: the source, its lines as sliced from the source (CR retained), and where each hunk sits in them.
//
// Lines is Source split on LF, so a newline-terminated source has a final empty line;
// joining Lines with LF reproduces Source exactly.
type Plumbing struct {
	Source []byte
	Lines  [][]byte
	Spans  []HunkSpan // Same order as Document.Hunks.
}

// HunkSpan locates one hunk in Plumbing.Lines.  All fields are 0-based indices.
type HunkSpan struct {
	Hunk      *Hunk
	LineOpen  int // The annotation line.
	LineBody  int // The first content line; equals LineClose for an empty hunk.
	LineClose int // The first line after the body; for a fenced hunk, the closing fence.
}

// Hunk is one named data block, or a none hunk standing in for a name the document lacks.
// A Hunk is never mutated after Parse.
type Hunk struct {
	name       string
	infoString string
	body       string
	line       int
	exists     bool
}

// Exists is false for a none hunk: the result of looking up a name the document lacks.
func (h *Hunk) Exists() bool {
	return h.exists
}

// Name is the hunk's name, e.g. "greeting/input".  For a none hunk, it is the name that was looked up.
func (h *Hunk) Name() string {
	return h.name
}

// Body is the hunk's content: its lines, each LF-terminated, so it is empty or ends in a newline.
// Each line's trailing CRs have been removed, so CRLF in the source reads as LF (the body rule; see NormalizeBody).
// Panics with *ErrorNoSuchHunk on a none hunk.
func (h *Hunk) Body() string {
	h.mustExist()
	return h.body
}

// InfoString is the text after the opening fence's first three backticks, trimmed.  Usually a syntax hint; testmark gives it no meaning.
// Panics with *ErrorNoSuchHunk on a none hunk.
func (h *Hunk) InfoString() string {
	h.mustExist()
	return h.infoString
}

// Line is the 1-based line number of the hunk's annotation, for messages of the "file.md:42:" kind.
// Panics with *ErrorNoSuchHunk on a none hunk.
func (h *Hunk) Line() int {
	h.mustExist()
	return h.line
}

func (h *Hunk) mustExist() {
	if !h.exists {
		panic(&ErrorNoSuchHunk{Name: h.name})
	}
}

// NormalizeBody applies the body rule to arbitrary text: a final LF is added if the text is nonempty and lacks one,
// and then each line's trailing CRs are removed, so CRLF becomes LF and a bare CR at the end of a line is dropped.
// It is the single source of truth for that rule; the parser produces bodies in the same form, and the patch and check tiers apply it to everything they are handed,
// so that what gets written is always a well-formed body, and what gets compared is compared like with like.
// The rule is a fixpoint: a body written by patch and read back by Parse is the staged body exactly.
func NormalizeBody(text string) string {
	if text == "" {
		return ""
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	lines := strings.Split(text[:len(text)-1], "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, "\r")
	}
	return strings.Join(lines, "\n") + "\n"
}
