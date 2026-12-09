// Package testmark reads, checks, and rewrites testmark documents: named data blocks in markdown, used as test fixtures.
//
// A testmark hunk is a fenced code block with an annotation line just above it, which names it:
//
//	[testmark]:# (greeting/input)
//	```text
//	hello, world
//	```
//
// Everything else in the file is prose, for the humans reading it.
// Hunk names are paths by convention: `greeting/input` and `greeting/output` are the two halves of the case `greeting`.
//
// The module is one package per tier, each importing the one below; import the highest tier that does your job:
//
//   - [github.com/warpfork/go-testmark/v2/tmtest] runs every case in a fixture file as a subtest, with regeneration built in.  Most tests want only this.
//   - [github.com/warpfork/go-testmark/v2/check] compares a value against a hunk, or regenerates the hunk from it, for harnesses that own their own test loop.
//   - [github.com/warpfork/go-testmark/v2/patch] stages new hunk bodies and splices them into the document text, for tools that rewrite fixtures.
//   - [github.com/warpfork/go-testmark/v2/document] parses a document into hunks, for reading only.
//
// This package re-exports the document tier's entry points ([Parse], [ReadFile], [Document], [Hunk]), so reading needs one import and no choice.
//
// A whole test file, using tmtest:
//
//	func TestFixtures(t *testing.T) {
//		tmtest.Run(t, "testdata/*.md", tmtest.Rule{
//			Match: "*/input",
//			Exercise: func(t *testing.T, c *tmtest.Case) {
//				c.Hunk("output").Check(mytool.Run(c.Trigger().Body()))
//			},
//		})
//	}
//
// Write `greeting/input` with data and `greeting/output` as an empty block.
// `go test` fails with a diff of what the tool produced against the empty expectation.
// `TESTMARK_REGEN=1 go test` writes the tool's output into the block instead.
// `git diff` is the review.
//
// The examples of this package show each tier in use; the file holding them, example_test.go, also runs a test of that shape against testdata/cases.md.
package testmark

import (
	"github.com/warpfork/go-testmark/v2/document"
)

// Document is [document.Document]: an immutable parsed view of one markdown document.
type Document = document.Document

// Hunk is [document.Hunk]: one named data block, or a none hunk standing in for a name the document lacks.
type Hunk = document.Hunk

// Parse is [document.Parse]: it reads testmark hunks out of markdown source, and fails closed on anything malformed.
func Parse(src []byte) (*Document, error) {
	return document.Parse(src)
}

// ReadFile is [document.ReadFile]: Parse over the file's contents, with errors wrapped by the path.
func ReadFile(path string) (*Document, error) {
	return document.ReadFile(path)
}
