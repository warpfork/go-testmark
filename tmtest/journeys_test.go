package tmtest_test

// The user journeys the package was designed around, as test files a user would write, modulo the fixture paths
// and the placeholder functions (in placeholders_test.go).
// These are the contract: if one of them stops compiling or passing, the package has drifted.

import (
	"testing"

	"github.com/warpfork/go-testmark/v2/tmtest"
)

// The whole test file.
func TestFixtures(t *testing.T) {
	tmtest.Run(t, "testdata/basics/*.md", tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

// One file, no glob.
func TestBasics(t *testing.T) {
	tmtest.RunFile(t, "testdata/basics/greetings.md", tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

// A case with several hunks in and out.
func TestSchemas(t *testing.T) {
	tmtest.Run(t, "testdata/schema/*.md",
		tmtest.Rule{
			Match: "*/schema",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				compiled, err := compileSchema(c.Trigger().Body())
				c.Hunk("compile").Check(describeCompile(compiled, err))
				if err != nil {
					if c.Hunk("document").Exists() {
						t.Fatalf("%s: schema does not compile, so it cannot have a document", c.Name())
					}
					return
				}
				r := unify(compiled, c.Hunk("document").Body())
				c.Hunk("result").Check(showResult(r))
				if trace := c.Hunk("trace"); trace.Exists() {
					trace.Check(showTrace(r))
				}
			},
		},
		tmtest.Rule{
			Match:    "*/comment",
			Exercise: func(t *testing.T, c *tmtest.Case) {}, // prose-only hunks: being matched is the use.
		},
	)
}

// Literal file list, parallel cases.
func TestCorpus(t *testing.T) {
	tmtest.RunFiles(t, []string{"testdata/corpus/basic.md", "testdata/corpus/edge.md"}, tmtest.Rule{
		Match: "*/doc",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			t.Parallel()
			tokens, err := tokenize(c.Trigger().Body())
			if err != nil {
				c.Hunk("error").Check(err.Error())
				return
			}
			c.Hunk("tokens").Check(tokens)
		},
	})
}
