package document

import "fmt"

// ParseError is the closed sum of everything Parse rejects.
// Every member carries the 1-based line it was detected on.
type ParseError interface {
	error
	Line() int
	parseError()
}

// ParseErrorMalformedAnnotation is a line starting with `[testmark]:#` that is not of the form `[testmark]:# (name)`.
// Trailing whitespace after the closing paren is the usual cause.
type ParseErrorMalformedAnnotation struct{ At int }

// ParseErrorEmptyName is an annotation whose parens hold no name.
type ParseErrorEmptyName struct{ At int }

// ParseErrorDanglingAnnotation is an annotation not immediately followed by an opening fence.
type ParseErrorDanglingAnnotation struct {
	At   int
	Name string
}

// ParseErrorUnclosedFence is an opening fence with no closing fence before the end of the document.
// Name is empty when the fence was not a hunk's: an unclosed prose code block is still an error,
// because it would swallow every annotation after it.
type ParseErrorUnclosedFence struct {
	At   int
	Name string
}

// ParseErrorDuplicateName is a name used by two hunks; First is the line of the earlier one.
type ParseErrorDuplicateName struct {
	At    int
	Name  string
	First int
}

func (e *ParseErrorMalformedAnnotation) Error() string {
	return fmt.Sprintf("line %d: malformed testmark annotation (expected `[testmark]:# (name)`; mind the parens, and no trailing whitespace)", e.At)
}
func (e *ParseErrorEmptyName) Error() string {
	return fmt.Sprintf("line %d: testmark annotation has an empty name", e.At)
}
func (e *ParseErrorDanglingAnnotation) Error() string {
	return fmt.Sprintf("line %d: testmark annotation for %q is not followed by a code fence", e.At, e.Name)
}
func (e *ParseErrorUnclosedFence) Error() string {
	if e.Name == "" {
		return fmt.Sprintf("line %d: code fence is never closed", e.At)
	}
	return fmt.Sprintf("line %d: code fence for hunk %q is never closed", e.At, e.Name)
}
func (e *ParseErrorDuplicateName) Error() string {
	return fmt.Sprintf("line %d: hunk name %q already used on line %d", e.At, e.Name, e.First)
}

func (e *ParseErrorMalformedAnnotation) Line() int { return e.At }
func (e *ParseErrorEmptyName) Line() int           { return e.At }
func (e *ParseErrorDanglingAnnotation) Line() int  { return e.At }
func (e *ParseErrorUnclosedFence) Line() int       { return e.At }
func (e *ParseErrorDuplicateName) Line() int       { return e.At }

func (*ParseErrorMalformedAnnotation) parseError() {}
func (*ParseErrorEmptyName) parseError()           {}
func (*ParseErrorDanglingAnnotation) parseError()  {}
func (*ParseErrorUnclosedFence) parseError()       {}
func (*ParseErrorDuplicateName) parseError()       {}

// ErrorNoSuchHunk names a hunk the document lacks.
// It is the panic value of content access on a none hunk, and an error value from the patch and check tiers.
type ErrorNoSuchHunk struct{ Name string }

func (e *ErrorNoSuchHunk) Error() string {
	return fmt.Sprintf("no hunk %q", e.Name)
}

// Hunk is the name, so that one `interface{ Hunk() string }` target covers this and every error of the patch and check tiers.
func (e *ErrorNoSuchHunk) Hunk() string { return e.Name }
