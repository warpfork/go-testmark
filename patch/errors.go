package patch

import "fmt"

// ApplyError is the closed sum of what Apply rejects, beyond *document.ErrorNoSuchHunk (a Stage of a name the document lacks).
// Every member names the staged hunk it was detected on.
type ApplyError interface {
	error
	Hunk() string
	applyError()
}

// ApplyErrorAlreadyExists is a StageNew of a name the document already has.
type ApplyErrorAlreadyExists struct{ Name string }

// ApplyErrorFenceInBody is a staged body with a line starting with three backticks, which would close the fence early.
// BodyLine is 1-based within the body.
type ApplyErrorFenceInBody struct {
	Name     string
	BodyLine int
}

// ApplyErrorInvalidName is a StageNew with a name that cannot be written as an annotation and read back:
// the name is empty, or contains whitespace.
type ApplyErrorInvalidName struct{ Name string }

// ApplyErrorInvalidInfoString is a StageNew with an info string containing a line break, which cannot be written on the fence line.
type ApplyErrorInvalidInfoString struct {
	Name       string
	InfoString string
}

func (e *ApplyErrorAlreadyExists) Error() string {
	return fmt.Sprintf("hunk %q already exists; use Stage to replace it", e.Name)
}
func (e *ApplyErrorFenceInBody) Error() string {
	return fmt.Sprintf("hunk %q: body line %d starts with a code fence", e.Name, e.BodyLine)
}
func (e *ApplyErrorInvalidName) Error() string {
	return fmt.Sprintf("hunk name %q is invalid (must be nonempty and contain no whitespace)", e.Name)
}
func (e *ApplyErrorInvalidInfoString) Error() string {
	return fmt.Sprintf("hunk %q: info string %q contains a line break", e.Name, e.InfoString)
}

func (e *ApplyErrorAlreadyExists) Hunk() string     { return e.Name }
func (e *ApplyErrorFenceInBody) Hunk() string       { return e.Name }
func (e *ApplyErrorInvalidName) Hunk() string       { return e.Name }
func (e *ApplyErrorInvalidInfoString) Hunk() string { return e.Name }

func (*ApplyErrorAlreadyExists) applyError()     {}
func (*ApplyErrorFenceInBody) applyError()       {}
func (*ApplyErrorInvalidName) applyError()       {}
func (*ApplyErrorInvalidInfoString) applyError() {}
