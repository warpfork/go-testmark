package check

import "fmt"

// CheckError is the closed sum of the errors this package defines for Checker.Check.
// Check additionally returns *document.ErrorNoSuchHunk for a name the document lacks;
// that type lives a tier down and cannot carry this package's marker, so errors.As is the way to cover all three.
// Every member names the hunk it concerns.
type CheckError interface {
	error
	Hunk() string
	checkError()
}

// CheckErrorMismatch is a Check in normal mode whose actual value differs from the hunk's body.
// Both values are as compared: after document.NormalizeBody.
// Error renders a unified diff from Expected to Actual under the hunk name, and names the regen switch;
// the fields are there for a caller that wants another rendering.
type CheckErrorMismatch struct {
	Name     string
	Expected string
	Actual   string
}

// CheckErrorConflict is a second Check of one hunk with a different value from the first.
// Two tests claiming one hunk, or one test whose subject is not deterministic, are the usual causes;
// either is a harness bug, which last-write-wins would hide.
// Both values are as compared: after document.NormalizeBody.
type CheckErrorConflict struct {
	Name    string
	Earlier string
	Later   string
}

func (e *CheckErrorMismatch) Error() string {
	return fmt.Sprintf("mismatch in hunk %q:\n%s(TESTMARK_REGEN=1 accepts the actual output)", e.Name, diff(e.Expected, e.Actual, "expected", "actual"))
}
func (e *CheckErrorConflict) Error() string {
	return fmt.Sprintf("hunk %q checked twice with different values:\n%s", e.Name, diff(e.Earlier, e.Later, "earlier", "later"))
}

func (e *CheckErrorMismatch) Hunk() string { return e.Name }
func (e *CheckErrorConflict) Hunk() string { return e.Name }

func (*CheckErrorMismatch) checkError() {}
func (*CheckErrorConflict) checkError() {}
