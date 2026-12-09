// Package patch is the second tier of testmark: staging rewrites of hunk bodies, and splicing them into new document text.
//
// This is pure format manipulation with no awareness of testing.
// An Accumulator holds (name, body) pairs; Apply produces the text of the document with those bodies in place.
// The compare-or-regenerate logic that test harnesses want lives a tier up, in the check package;
// this tier is equally at home in any tool that computes hunk contents and writes them back.
//
// Apply is pure and byte-exact.
// The Document is not modified, and every line that is not a staged hunk's content passes through byte-for-byte, CR included;
// a staged hunk's annotation and fence lines are among those, so an info string is never rewritten.
// Staged bodies are written per the body rule (see document.NormalizeBody): each line LF-terminated, so a CRLF document gains LF body lines.
//
// Hunks staged with StageNew are appended after the end of the document, in the order they were staged, each as
// an annotation line, an opening fence carrying the info string, the body, and a closing fence.
// Each appended hunk is preceded by a blank line, unless the text before it is empty or already ends with one;
// a document whose last line is unterminated gets that line terminated first, since nothing can follow it otherwise.
// After an append, the text ends with the closing fence's newline and nothing else.
// An empty document gets its first hunk at line 1.
package patch

import (
	"bytes"
	"strings"
	"unicode"

	"github.com/warpfork/go-testmark/v2/document"
)

// Accumulator holds staged hunk rewrites.  The zero value is ready to use.
//
// One entry is kept per name, in the order names were first staged;
// staging a name again (by either method) replaces its entry in place.
type Accumulator struct {
	entries []entry
	byName  map[string]int
}

type entry struct {
	name       string
	infoString string
	body       string
	create     bool
}

// Stage replaces the body of a hunk the document has; its info string is kept.
// The body passes through document.NormalizeBody.
// If the document turns out to lack the name, Apply fails with *document.ErrorNoSuchHunk.
func (a *Accumulator) Stage(name string, body string) {
	a.put(entry{name: name, body: document.NormalizeBody(body)})
}

// StageNew stages a hunk the document does not have; Apply appends it at the end of the document.
// The body passes through document.NormalizeBody.
// A separate method from Stage so that creating a hunk is never a typo's side effect:
// if the document turns out to have the name, Apply fails with *ApplyErrorAlreadyExists.
func (a *Accumulator) StageNew(name string, infoString string, body string) {
	a.put(entry{name: name, infoString: infoString, body: document.NormalizeBody(body), create: true})
}

func (a *Accumulator) put(e entry) {
	if i, ok := a.byName[e.name]; ok {
		a.entries[i] = e
		return
	}
	if a.byName == nil {
		a.byName = make(map[string]int)
	}
	a.byName[e.name] = len(a.entries)
	a.entries = append(a.entries, e)
}

// Staged is the body staged for a name, by either method, after normalization.
func (a *Accumulator) Staged(name string) (body string, ok bool) {
	i, ok := a.byName[name]
	if !ok {
		return "", false
	}
	return a.entries[i].body, true
}

// Len is the number of names staged.
func (a *Accumulator) Len() int {
	return len(a.entries)
}

// Apply splices the staged bodies into the document and returns the new text.
// Pure: the Document is untouched, and the result shares no memory with it.
//
// Every problem is detected before any text is built, so an error comes with no text.
// A Stage of a name the document lacks is *document.ErrorNoSuchHunk; everything else is an ApplyError.
// When several entries have problems, the first in staging order is reported.
func Apply(doc *document.Document, a *Accumulator) ([]byte, error) {
	for _, e := range a.entries {
		if err := validate(doc, e); err != nil {
			return nil, err
		}
	}
	p := doc.Plumbing()
	var out bytes.Buffer
	out.Grow(len(p.Source))

	// Replacements, walking the document's spans so output stays in document order whatever the staging order was.
	// Each span with a staged body contributes the lines up to and including its opening fence, then the body;
	// its closing fence is the first line of the next segment.
	cursor := 0
	for _, s := range p.Spans {
		i, ok := a.byName[s.Hunk.Name()]
		if !ok {
			continue
		}
		for ; cursor < s.LineBody; cursor++ {
			out.Write(p.Lines[cursor])
			out.WriteByte('\n')
		}
		out.WriteString(a.entries[i].body)
		cursor = s.LineClose
	}
	out.Write(bytes.Join(p.Lines[cursor:], []byte{'\n'}))

	for _, e := range a.entries {
		if !e.create {
			continue
		}
		if out.Len() > 0 {
			if !bytes.HasSuffix(out.Bytes(), []byte{'\n'}) {
				out.WriteByte('\n')
			}
			if !bytes.HasSuffix(out.Bytes(), []byte("\n\n")) {
				out.WriteByte('\n')
			}
		}
		out.WriteString("[testmark]:# (")
		out.WriteString(e.name)
		out.WriteString(")\n```")
		out.WriteString(e.infoString)
		out.WriteByte('\n')
		out.WriteString(e.body)
		out.WriteString("```\n")
	}
	return out.Bytes(), nil
}

func validate(doc *document.Document, e entry) error {
	exists := doc.Hunk(e.name).Exists()
	switch {
	case e.create && exists:
		return &ApplyErrorAlreadyExists{Name: e.name}
	case !e.create && !exists:
		return &document.ErrorNoSuchHunk{Name: e.name}
	case e.create && (e.name == "" || strings.IndexFunc(e.name, unicode.IsSpace) >= 0):
		return &ApplyErrorInvalidName{Name: e.name}
	case e.create && strings.ContainsAny(e.infoString, "\r\n"):
		return &ApplyErrorInvalidInfoString{Name: e.name, InfoString: e.infoString}
	}
	line := 1
	for rest := e.body; rest != ""; line++ {
		if strings.HasPrefix(rest, "```") {
			return &ApplyErrorFenceInBody{Name: e.name, BodyLine: line}
		}
		_, rest, _ = strings.Cut(rest, "\n")
	}
	return nil
}
