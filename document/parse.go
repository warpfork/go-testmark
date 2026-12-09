package document

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

var (
	sigilFence          = []byte("```")
	sigilAnnotation     = []byte("[testmark]:#")
	sigilAnnotationOpen = []byte("[testmark]:# (")
)

// Parse reads testmark hunks out of markdown source.
//
// The parser is line-oriented and does not understand markdown at large;
// only fences (lines starting with three backticks) and annotations are recognized, which is what makes patching a pure line splice.
// A fenced block without an annotation is skipped whole, so nothing inside a prose code block can be mistaken for an annotation.
//
// Fails closed: a malformed or dangling annotation, an unclosed fence, an empty or duplicate name are each a ParseError, and no Document is returned.
func Parse(src []byte) (*Document, error) {
	lines := bytes.Split(src, []byte{'\n'})
	doc := &Document{src: src, lines: lines, byName: make(map[string]*Hunk)}
	for i := 0; i < len(lines); {
		line := trimCR(lines[i])
		switch {
		case bytes.HasPrefix(line, sigilFence):
			close, ok := findClosingFence(lines, i)
			if !ok {
				return nil, &ParseErrorUnclosedFence{At: i + 1}
			}
			i = close + 1
		case bytes.HasPrefix(line, sigilAnnotation):
			name, err := parseAnnotation(line, i)
			if err != nil {
				return nil, err
			}
			if earlier, exists := doc.byName[name]; exists {
				return nil, &ParseErrorDuplicateName{At: i + 1, Name: name, First: earlier.line}
			}
			open := i + 1
			if open >= len(lines) || !bytes.HasPrefix(trimCR(lines[open]), sigilFence) {
				return nil, &ParseErrorDanglingAnnotation{At: i + 1, Name: name}
			}
			close, ok := findClosingFence(lines, open)
			if !ok {
				return nil, &ParseErrorUnclosedFence{At: open + 1, Name: name}
			}
			h := &Hunk{
				name:       name,
				infoString: strings.TrimSpace(string(trimCR(lines[open])[len(sigilFence):])),
				body:       joinBody(lines[open+1 : close]),
				line:       i + 1,
				exists:     true,
			}
			doc.hunks = append(doc.hunks, h)
			doc.spans = append(doc.spans, HunkSpan{Hunk: h, LineOpen: i, LineBody: open + 1, LineClose: close})
			doc.byName[name] = h
			i = close + 1
		default:
			i++
		}
	}
	return doc, nil
}

// ReadFile is Parse over the file's contents.  A ParseError is wrapped with the path; errors.As still reaches it.
func ReadFile(path string) (*Document, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := Parse(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc, nil
}

// parseAnnotation extracts the name from a line already known to start with the annotation sigil.
// Anything after the first whitespace inside the parens is reserved for future extension and ignored.
func parseAnnotation(line []byte, idx int) (string, error) {
	rest, ok := bytes.CutPrefix(line, sigilAnnotationOpen)
	if !ok || !bytes.HasSuffix(rest, []byte{')'}) {
		return "", &ParseErrorMalformedAnnotation{At: idx + 1}
	}
	fields := bytes.Fields(rest[:len(rest)-1])
	if len(fields) == 0 {
		return "", &ParseErrorEmptyName{At: idx + 1}
	}
	return string(fields[0]), nil
}

// findClosingFence returns the index of the first fence line after open.
func findClosingFence(lines [][]byte, open int) (int, bool) {
	for j := open + 1; j < len(lines); j++ {
		if bytes.HasPrefix(trimCR(lines[j]), sigilFence) {
			return j, true
		}
	}
	return 0, false
}

// joinBody builds a body per the body rule (see NormalizeBody): each content line, trailing CRs stripped, LF-terminated.
func joinBody(content [][]byte) string {
	var sb strings.Builder
	for _, line := range content {
		sb.Write(trimCR(line))
		sb.WriteByte('\n')
	}
	return sb.String()
}

func trimCR(line []byte) []byte {
	return bytes.TrimRight(line, "\r")
}
