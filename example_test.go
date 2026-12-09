package testmark_test

// One example per tier, lowest first, and the tmtest showcase as a real test at the end.
// Examples cannot take a *testing.T, which tmtest needs, so that one is a Test function.

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/warpfork/go-testmark/v2"
	"github.com/warpfork/go-testmark/v2/check"
	"github.com/warpfork/go-testmark/v2/patch"
	"github.com/warpfork/go-testmark/v2/tmtest"
)

// Reading: every hunk in a file, one hunk by name, and a name the file lacks.
func ExampleReadFile() {
	doc, err := testmark.ReadFile("testdata/example.md")
	if err != nil {
		fmt.Println(err)
		return
	}
	for h := range doc.Hunks() {
		fmt.Printf("line %d: %s\n", h.Line(), h.Name())
	}
	fmt.Print(doc.Hunk("more-data").Body())
	fmt.Println(doc.Hunk("no-such-hunk").Exists())
	// Output:
	// line 13: this-is-the-data-name
	// line 36: more-data
	// line 70: cannot-describe-no-linebreak
	// func OtherMarkdownParsers() (shouldHighlight bool) {
	// 	return true
	// }
	// false
}

// Rewriting: fill an empty hunk, add a new one, and get the document's new text.
// Prose passes through untouched.
func Example_patch() {
	const src = "Prose stays as it is.\n" +
		"\n" +
		"[testmark]:# (greeting/output)\n" +
		"```text\n" +
		"```\n"
	doc, err := testmark.Parse([]byte(src))
	if err != nil {
		fmt.Println(err)
		return
	}
	var acc patch.Accumulator
	acc.Stage("greeting/output", "HELLO, WORLD")
	acc.StageNew("farewell/output", "text", "GOODBYE\n")
	text, err := patch.Apply(doc, &acc)
	if err != nil {
		fmt.Println(err)
		return
	}
	os.Stdout.Write(text)
	// Output:
	// Prose stays as it is.
	//
	// [testmark]:# (greeting/output)
	// ```text
	// HELLO, WORLD
	// ```
	//
	// [testmark]:# (farewell/output)
	// ```text
	// GOODBYE
	// ```
}

// Checking: a harness whose cases are a Go table, with the expectations in a file.
// A mismatch is an error carrying a diff; a hunk nothing checked is reported too.
func Example_check() {
	const path = "testdata/example.md"
	doc, err := testmark.ReadFile(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	// A test would call check.New, which reads TESTMARK_REGEN; the mode is fixed here so that the output is fixed too.
	chk := check.NewWithMode(doc, false)
	cases := []struct{ hunk, actual string }{
		{"this-is-the-data-name", "the content of this code block is data which can be read,\nand *replaced*, by testmark.\n"},
		{"more-data", "func OtherMarkdownParsers() (shouldHighlight bool) {\n\treturn false\n}\n"},
	}
	for _, tc := range cases {
		if err := chk.Check(tc.hunk, tc.actual); err != nil {
			fmt.Println(err)
		}
	}
	for _, h := range chk.Unchecked() {
		fmt.Printf("%s:%d: hunk %q was never checked\n", path, h.Line(), h.Name())
	}
	if err := chk.WriteBack(path); err != nil {
		fmt.Println(err)
	}
	// Output:
	// mismatch in hunk "more-data":
	// --- expected
	// +++ actual
	// @@ -1,3 +1,3 @@
	//  func OtherMarkdownParsers() (shouldHighlight bool) {
	// -	return true
	// +	return false
	//  }
	// (TESTMARK_REGEN=1 accepts the actual output)
	// testdata/example.md:70: hunk "cannot-describe-no-linebreak" was never checked
}

// Running: every case in a fixture file as a subtest.
// This is the test from the package documentation, on one file, with strings.ToUpper as the tool under test.
func TestFixtures(t *testing.T) {
	tmtest.RunFile(t, "testdata/cases.md", tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(strings.ToUpper(c.Trigger().Body()))
		},
	})
}
