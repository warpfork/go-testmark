package tmtest_test

// The failure paths: a mismatch, a missing hunk, an unused hunk, a rule or file or glob matching nothing, and so on.
// None can be asserted in-process, since a failed subtest fails its parent.
// So each is a TestChild* test that skips unless TMTEST_CHILD is set,
// and TestScenarios re-executes this test binary with -test.run selecting one, then asserts on its exit status and output.
// The test binary is used rather than `go test` so that the child is the same build (race detector included) and no toolchain is needed at test time.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/warpfork/go-testmark/v2/tmtest"
)

func TestScenarios(t *testing.T) {
	cases := []struct {
		name     string   // The child test.
		pattern  string   // The child's -test.run; the child alone when empty.
		regen    bool     // Whether the child sees TESTMARK_REGEN.
		fixture  string   // Written to a temp file the child finds in TMTEST_FIXTURE; for scenarios that write back.
		wantPass bool     // The child's exit status; most scenarios are failures.
		want     []string // Substrings the child's output must contain.
		absent   []string // Substrings it must not.
		wantFile string   // The temp file's content once the child exits.
	}{
		{
			name: "TestChildMismatch",
			want: []string{
				"--- FAIL: TestChildMismatch/hello",
				"--- PASS: TestChildMismatch/verse",
				`testdata/basics/greetings.md:12: mismatch in hunk "hello/output":`,
				"-HELLO, WORLD\n",
				"+nope\n",
				"check returned false",
			},
		},
		{
			name: "TestChildMissingHunk",
			want: []string{
				"--- FAIL: TestChildMissingHunk/hello",
				"--- FAIL: TestChildMissingHunk/verse",
				`testdata/basics/greetings.md: case "hello": no hunk "hello/nope"`,
				`testdata/basics/greetings.md: case "verse": no hunk "verse/nope"`,
			},
			absent: []string{"unreachable"},
		},
		{
			name: "TestChildCheckMissingHunk",
			want: []string{
				"--- FAIL: TestChildCheckMissingHunk/hello",
				`testdata/basics/greetings.md: case "hello": no hunk "hello/nope" to check against`,
			},
			absent: []string{"unreachable"},
		},
		{
			name: "TestChildUnused",
			want: []string{
				"--- FAIL: TestChildUnused ",
				"--- PASS: TestChildUnused/hello",
				"--- PASS: TestChildUnused/verse",
				`testdata/basics/greetings.md:12: hunk "hello/output" is not used by any case`,
				`testdata/basics/greetings.md:25: hunk "verse/output" is not used by any case`,
			},
			absent: []string{`"hello/input" is not used`},
		},
		{
			name: "TestChildNoRuleMatchesFile",
			want: []string{
				"--- PASS: TestChildNoRuleMatchesFile/testdata/basics/greetings.md",
				"--- FAIL: TestChildNoRuleMatchesFile/testdata/schema/keys.md",
				"testdata/schema/keys.md: no hunk matches any rule",
				`testdata/schema/keys.md:7: hunk "intro/comment" is not used by any case`,
			},
			absent: []string{"matched no hunk"},
		},
		{
			name: "TestChildHunklessFile",
			want: []string{
				"--- PASS: TestChildHunklessFile/testdata/README.md",
				"--- FAIL: TestChildHunklessFile/testdata/schema/keys.md",
				"testdata/schema/keys.md: no hunk matches any rule",
				`rule 0 ("*/input") matched no hunk`,
			},
			absent: []string{"README.md: no hunk"},
		},
		{
			name: "TestChildRuleMatchesNothing",
			want: []string{
				"--- FAIL: TestChildRuleMatchesNothing ",
				"--- PASS: TestChildRuleMatchesNothing/testdata/basics/greetings.md",
				"--- PASS: TestChildRuleMatchesNothing/testdata/basics/farewells.md",
				`rule 1 ("*/nope") matched no hunk`,
			},
			absent: []string{`rule 0`},
		},
		{
			name: "TestChildRuleMatchesNothingOneFile",
			want: []string{
				"--- FAIL: TestChildRuleMatchesNothingOneFile ",
				"--- PASS: TestChildRuleMatchesNothingOneFile/hello",
				`rule 1 ("*/nope") matched no hunk`,
			},
		},
		{
			name: "TestChildGlobMatchesNothing",
			want: []string{`no file matches "testdata/nowhere/*.md"`},
		},
		{
			name: "TestChildEmptyFileList",
			want: []string{"no files to run"},
		},
		{
			name: "TestChildParseError",
			want: []string{`dangling.md: line 3: testmark annotation for "x/input" is not followed by a code fence`},
		},
		{
			name: "TestChildSlashless",
			want: []string{
				`flat.md:3: hunk "flat" matches rule 0 ("*") but has no "/", so it names no case`,
				"--- PASS: TestChildSlashless/deep",
			},
			absent: []string{`"flat" is not used`},
		},
		{
			name: "TestChildConflict",
			want: []string{
				"--- PASS: TestChildConflict/hello ",
				"--- FAIL: TestChildConflict/hello#01",
				`testdata/basics/greetings.md:12: hunk "hello/output" checked twice with different values`,
			},
		},
		{
			name:  "TestChildWriteBackError",
			regen: true,
			want: []string{
				"--- FAIL: TestChildWriteBackError ",
				"--- PASS: TestChildWriteBackError/hello",
				"writing regenerated fixtures:",
				`greetings.md: hunk "hello/output": body line 1 starts with a code fence`,
			},
		},
		{
			name: "TestChildNilExercise",
			want: []string{`rule 1 ("*/output") has no Exercise function`},
		},
		{
			name: "TestChildBadPattern",
			want: []string{`rule 0 has a bad pattern "[": syntax error in pattern`},
		},
		{
			name:     "TestChildPassing",
			wantPass: true,
			want:     []string{"--- PASS: TestChildPassing/hello", "--- PASS: TestChildPassing/verse"},
		},
		// `go test -run` selecting one case: the other case's hunks go unused, and that is not a failure.
		// Regen still writes back, and only the selected case's hunk.
		{
			name:     "TestChildFilterOneCase",
			pattern:  "^TestChildFilterOneCase$/^hello$",
			regen:    true,
			fixture:  twoEmptyOutputs,
			wantPass: true,
			want:     []string{"--- PASS: TestChildFilterOneCase/hello"},
			absent:   []string{"TestChildFilterOneCase/verse", "is not used"},
			wantFile: strings.Replace(twoEmptyOutputs, "(hello/output)\n```text\n", "(hello/output)\n```text\nHELLO\n", 1),
		},
		// A case that calls t.Skip is like one a filter left out: what it would have used is unknown, so its hunks are not reported unused.
		{
			name:     "TestChildSkip",
			wantPass: true,
			want:     []string{"--- SKIP: TestChildSkip/hello", "--- PASS: TestChildSkip/verse"},
			absent:   []string{"is not used"},
		},
		// `go test -run` selecting one file of several: rules that match only in the other file go unmatched, and that is not a failure.
		{
			name:     "TestChildFilterOneFile",
			pattern:  "^TestChildFilterOneFile$/testdata/basics/greetings",
			wantPass: true,
			want:     []string{"--- PASS: TestChildFilterOneFile/testdata/basics/greetings.md/hello"},
			absent:   []string{"keys.md", "matched no hunk"},
		},
		// `go test -run` selecting no file at all: every rule goes unmatched, and that is not a failure.
		{
			name:     "TestChildFilterNoFile",
			pattern:  "^TestChildFilterNoFile$/nowhere",
			wantPass: true,
			absent:   []string{"matched no hunk"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pattern := tc.pattern
			if pattern == "" {
				pattern = "^" + tc.name + "$"
			}
			cmd := exec.Command(os.Args[0], "-test.run="+pattern, "-test.v")
			cmd.Env = append(childEnv(), "TMTEST_CHILD=1")
			if tc.regen {
				cmd.Env = append(cmd.Env, "TESTMARK_REGEN=1")
			}
			var fixture string
			if tc.fixture != "" {
				fixture = writeFixture(t, "fixture.md", tc.fixture)
				cmd.Env = append(cmd.Env, "TMTEST_FIXTURE="+fixture)
			}
			out, err := cmd.CombinedOutput()
			if !bytes.Contains(out, []byte("=== RUN   "+tc.name+"\n")) {
				t.Fatalf("child did not run %s:\n%s", tc.name, out)
			}
			if passed := err == nil; passed != tc.wantPass {
				t.Errorf("child exited with %v, want pass=%v", err, tc.wantPass)
			}
			for _, s := range tc.want {
				if !bytes.Contains(out, []byte(s)) {
					t.Errorf("output lacks %q", s)
				}
			}
			for _, s := range tc.absent {
				if bytes.Contains(out, []byte(s)) {
					t.Errorf("output contains %q", s)
				}
			}
			if tc.wantFile != "" {
				got, err := os.ReadFile(fixture)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tc.wantFile {
					t.Errorf("fixture after the child:\n%s\nwant:\n%s", got, tc.wantFile)
				}
			}
			if t.Failed() {
				t.Logf("child output:\n%s", out)
			}
		})
	}
}

// childEnv is this process's environment without TESTMARK_REGEN, so that running this package's own tests under regen
// (to update the journey fixtures) does not turn the children's deliberate mismatches into rewrites of testdata.
func childEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TESTMARK_REGEN=") {
			env = append(env, kv)
		}
	}
	return env
}

// child skips the test unless it is being run as a scenario by TestScenarios.
func child(t *testing.T) {
	if os.Getenv("TMTEST_CHILD") == "" {
		t.Skip("a scenario for TestScenarios; set TMTEST_CHILD=1 to run it alone (it is meant to fail)")
	}
}

// writeFixture writes src to a file of the given name in a fresh temp dir and returns its path.
func writeFixture(t *testing.T, name, src string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const greetings = "testdata/basics/greetings.md"

// twoEmptyOutputs is a fixture of two cases whose outputs regen has yet to fill.
const twoEmptyOutputs = "[testmark]:# (hello/input)\n```text\nhello\n```\n\n[testmark]:# (hello/output)\n```text\n```\n\n[testmark]:# (verse/input)\n```text\nverse\n```\n\n[testmark]:# (verse/output)\n```text\n```\n"

func TestChildMismatch(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			out := shout(c.Trigger().Body())
			if c.Name() == "hello" {
				out = "nope"
			}
			if !c.Hunk("output").Check(out) {
				t.Log("check returned false")
			}
		},
	})
}

func TestChildMissingHunk(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
			c.Hunk("nope").Body()
			t.Log("unreachable")
		},
	})
}

func TestChildCheckMissingHunk(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
			c.Hunk("nope").Check("x")
			t.Log("unreachable")
		},
	})
}

func TestChildUnused(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			shout(c.Trigger().Body())
		},
	})
}

func TestChildNoRuleMatchesFile(t *testing.T) {
	child(t)
	tmtest.RunFiles(t, []string{greetings, "testdata/schema/keys.md"}, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

func TestChildRuleMatchesNothing(t *testing.T) {
	child(t)
	tmtest.RunFiles(t, []string{greetings, "testdata/basics/farewells.md"},
		tmtest.Rule{
			Match: "*/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				c.Hunk("output").Check(shout(c.Trigger().Body()))
			},
		},
		tmtest.Rule{
			Match:    "*/nope",
			Exercise: func(t *testing.T, c *tmtest.Case) {},
		},
	)
}

func TestChildRuleMatchesNothingOneFile(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings,
		tmtest.Rule{
			Match: "*/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				c.Hunk("output").Check(shout(c.Trigger().Body()))
			},
		},
		tmtest.Rule{
			Match:    "*/nope",
			Exercise: func(t *testing.T, c *tmtest.Case) {},
		},
	)
}

func TestChildGlobMatchesNothing(t *testing.T) {
	child(t)
	tmtest.Run(t, "testdata/nowhere/*.md", tmtest.Rule{
		Match:    "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {},
	})
}

func TestChildEmptyFileList(t *testing.T) {
	child(t)
	tmtest.RunFiles(t, nil, tmtest.Rule{
		Match:    "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {},
	})
}

func TestChildParseError(t *testing.T) {
	child(t)
	p := writeFixture(t, "dangling.md", "# doc\n\n[testmark]:# (x/input)\nno fence here\n")
	tmtest.RunFile(t, p, tmtest.Rule{
		Match:    "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {},
	})
}

func TestChildSlashless(t *testing.T) {
	child(t)
	p := writeFixture(t, "flat.md", "# doc\n\n[testmark]:# (flat)\n```\n```\n\n[testmark]:# (deep/input)\n```\n```\n")
	tmtest.RunFile(t, p,
		tmtest.Rule{Match: "*", Exercise: func(t *testing.T, c *tmtest.Case) {}},
		tmtest.Rule{Match: "*/input", Exercise: func(t *testing.T, c *tmtest.Case) {}},
	)
}

// Two rules matching one hunk give two cases of one name; Go's subtest naming keeps them apart.
// Both check the same output hunk, with different values: the second is a conflict.
func TestChildConflict(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings,
		tmtest.Rule{
			Match: "*/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				c.Hunk("output").Check(shout(c.Trigger().Body()))
			},
		},
		tmtest.Rule{
			Match: "hello/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				c.Hunk("output").Check("something else")
			},
		},
	)
}

// Under regen, a staged body containing a fence line cannot be written; the file test fails and the file is left alone.
func TestChildWriteBackError(t *testing.T) {
	child(t)
	src, err := os.ReadFile(greetings)
	if err != nil {
		t.Fatal(err)
	}
	p := writeFixture(t, "greetings.md", string(src))
	tmtest.RunFile(t, p, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check("```\n")
		},
	})
}

func TestChildNilExercise(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings,
		tmtest.Rule{Match: "*/input", Exercise: func(t *testing.T, c *tmtest.Case) {}},
		tmtest.Rule{Match: "*/output"},
	)
}

func TestChildBadPattern(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match:    "[",
		Exercise: func(t *testing.T, c *tmtest.Case) {},
	})
}

// The one passing child: proves the driver's harness can see a pass, so a scenario's "fail" is not an artifact of the re-exec.
func TestChildPassing(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

// RunFile over the fixture named by TMTEST_FIXTURE, for scenarios that read the file back after the child exits.
func TestChildFilterOneCase(t *testing.T) {
	child(t)
	tmtest.RunFile(t, os.Getenv("TMTEST_FIXTURE"), tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

func TestChildSkip(t *testing.T) {
	child(t)
	tmtest.RunFile(t, greetings, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			if c.Name() == "hello" {
				t.Skip("not today")
			}
			c.Hunk("output").Check(shout(c.Trigger().Body()))
		},
	})
}

// Two files, with rules that each match in only one of them (as TestRuleMatchedInOneFileOnly), for the file-filtering scenarios.
func TestChildFilterOneFile(t *testing.T) {
	child(t)
	runFilesWithDistinctRules(t)
}

func TestChildFilterNoFile(t *testing.T) {
	child(t)
	runFilesWithDistinctRules(t)
}

func runFilesWithDistinctRules(t *testing.T) {
	t.Helper()
	tmtest.RunFiles(t, []string{greetings, "testdata/schema/keys.md"},
		tmtest.Rule{
			Match: "*/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				c.Hunk("output").Check(shout(c.Trigger().Body()))
			},
		},
		tmtest.Rule{
			Match: "*/schema",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				for _, rel := range []string{"compile", "document", "result", "trace"} {
					c.Hunk(rel).Exists()
				}
			},
		},
		tmtest.Rule{
			Match:    "*/comment",
			Exercise: func(t *testing.T, c *tmtest.Case) {},
		},
	)
}

// A file with no hunks beside one whose hunks no rule matches: the first is fine, the second fails.
func TestChildHunklessFile(t *testing.T) {
	child(t)
	tmtest.RunFiles(t, []string{"testdata/README.md", "testdata/schema/keys.md"}, tmtest.Rule{
		Match:    "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {},
	})
}
