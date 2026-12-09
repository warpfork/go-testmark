package tmtest_test

// The passing paths, asserted in-process.

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/warpfork/go-testmark/v2/tmtest"
)

// Regen fills empty blocks and rewrites stale ones; a normal run on the result passes.
func TestRegen(t *testing.T) {
	const before = "# doc\n\n[testmark]:# (hello/input)\n```text\nhello\n```\n\n[testmark]:# (hello/output)\n```text\n```\n\n[testmark]:# (bye/input)\n```text\nbye\n```\n\n[testmark]:# (bye/output)\n```text\nstale\n```\n"
	const after = "# doc\n\n[testmark]:# (hello/input)\n```text\nhello\n```\n\n[testmark]:# (hello/output)\n```text\nHELLO\n```\n\n[testmark]:# (bye/input)\n```text\nbye\n```\n\n[testmark]:# (bye/output)\n```text\nBYE\n```\n"
	rule := tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			if !c.Hunk("output").Check(shout(c.Trigger().Body())) {
				t.Error("Check returned false in regen mode")
			}
		},
	}
	p := writeFixture(t, "doc.md", before)
	// A subtest, so that RunFile's cleanup (where the write happens) has run when it returns, and so that Setenv is scoped to it.
	t.Run("regen", func(t *testing.T) {
		t.Setenv("TESTMARK_REGEN", "1")
		tmtest.RunFile(t, p, rule)
	})
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != after {
		t.Errorf("after regen:\n%s\nwant:\n%s", got, after)
	}
	t.Run("converged", func(t *testing.T) {
		tmtest.RunFile(t, p, rule)
	})
}

// Every accessor on Case and Hunk, for existing and none hunks.
func TestCaseAccessors(t *testing.T) {
	seen := map[string]bool{}
	tmtest.RunFile(t, "testdata/basics/greetings.md", tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			seen[c.Name()] = true
			expect(t, "path", c.Path(), "testdata/basics/greetings.md")
			trigger := c.Trigger()
			expect(t, "trigger name", trigger.Name(), c.Name()+"/input")
			expect(t, "trigger exists", trigger.Exists(), true)
			expect(t, "trigger info string", trigger.InfoString(), "text")
			out := c.Hunk("output")
			expect(t, "sibling name", out.Name(), c.Name()+"/output")
			expect(t, "sibling exists", out.Exists(), true)
			expect(t, "sibling line after trigger line", out.Line() > trigger.Line(), true)
			expect(t, "sibling body", out.Body(), shout(trigger.Body()))
			expect(t, "doc hunk is the same hunk", c.DocHunk(c.Name()+"/output").Body(), out.Body())
			none := c.Hunk("nope")
			expect(t, "none hunk name", none.Name(), c.Name()+"/nope")
			expect(t, "none hunk exists", none.Exists(), false)
			expect(t, "none doc hunk exists", c.DocHunk("nowhere").Exists(), false)
			expect(t, "none doc hunk name", c.DocHunk("nowhere").Name(), "nowhere")
			switch c.Name() {
			case "hello":
				expect(t, "trigger body", trigger.Body(), "hello, world\n")
				expect(t, "trigger line", trigger.Line(), 7)
			case "verse":
				expect(t, "trigger body", trigger.Body(), "the quick brown fox\njumps over the lazy dog\n")
				expect(t, "trigger line", trigger.Line(), 19)
			}
			out.Check(out.Body())
		},
	})
	if !seen["hello"] || !seen["verse"] || len(seen) != 2 {
		t.Errorf("cases seen: %v", seen)
	}
}

func expect[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %#v, want %#v", what, got, want)
	}
}

// Cases are subtests named by the case name, run in document order; the case name is the hunk name minus its last segment, at any depth.
func TestCaseNamesAndOrder(t *testing.T) {
	p := writeFixture(t, "order.md", strings.Join([]string{
		"[testmark]:# (zed/input)\n```\n```",
		"[testmark]:# (alpha/input)\n```\n```",
		"[testmark]:# (deep/er/input)\n```\n```",
		"[testmark]:# (mid/input)\n```\n```",
	}, "\n\n")+"\n")
	var names, cases []string
	tmtest.RunFile(t, p, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			names = append(names, t.Name())
			cases = append(cases, c.Name())
		},
	}, tmtest.Rule{
		Match: "*/*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			names = append(names, t.Name())
			cases = append(cases, c.Name())
		},
	})
	wantNames := []string{"TestCaseNamesAndOrder/zed", "TestCaseNamesAndOrder/alpha", "TestCaseNamesAndOrder/deep/er", "TestCaseNamesAndOrder/mid"}
	wantCases := []string{"zed", "alpha", "deep/er", "mid"}
	if !reflect.DeepEqual(names, wantNames) {
		t.Errorf("subtest names: %q, want %q", names, wantNames)
	}
	if !reflect.DeepEqual(cases, wantCases) {
		t.Errorf("case names: %q, want %q", cases, wantCases)
	}
}

// A hunk with no `/` names a case by its whole name, so a slashless prose hunk gets a do-nothing rule like any other,
// and Case.Hunk reads beneath that name.
func TestSlashlessCase(t *testing.T) {
	p := writeFixture(t, "flat.md", "# doc\n\n[testmark]:# (intro)\n```\nprose for the reader\n```\n\n[testmark]:# (intro/aside)\n```\n```\n")
	var cases []string
	tmtest.RunFile(t, p, tmtest.Rule{
		Match: "intro",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			cases = append(cases, c.Name())
			expect(t, "subtest name", t.Name(), "TestSlashlessCase/intro")
			expect(t, "trigger name", c.Trigger().Name(), "intro")
			expect(t, "hunk beneath the case", c.Hunk("aside").Exists(), true)
		},
	})
	if !reflect.DeepEqual(cases, []string{"intro"}) {
		t.Errorf("case names: %q, want [intro]", cases)
	}
}

// A rule needs to match somewhere, not everywhere: across the two files, each rule matches in one.
func TestRuleMatchedInOneFileOnly(t *testing.T) {
	tmtest.RunFiles(t, []string{"testdata/basics/greetings.md", "testdata/schema/keys.md"},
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

// Many parallel cases reading a shared hunk and checking their own; run under -race to mean anything.
func TestParallelCases(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("[testmark]:# (shared/table)\n```\n1 2 3\n```\n")
	const n = 64
	for i := 0; i < n; i++ {
		fmt.Fprintf(&sb, "\n[testmark]:# (case%02d/input)\n```\nin %d\n```\n\n[testmark]:# (case%02d/output)\n```\nIN %d\n```\n", i, i, i, i)
	}
	p := writeFixture(t, "many.md", sb.String())
	var mu sync.Mutex
	ran := 0
	tmtest.RunFile(t, p,
		tmtest.Rule{
			Match: "*/input",
			Exercise: func(t *testing.T, c *tmtest.Case) {
				t.Parallel()
				expect(t, "shared", c.DocHunk("shared/table").Body(), "1 2 3\n")
				c.Hunk("output").Check(shout(c.Trigger().Body()))
				mu.Lock()
				ran++
				mu.Unlock()
			},
		},
		tmtest.Rule{
			Match:    "shared/*",
			Exercise: func(t *testing.T, c *tmtest.Case) { t.Parallel() },
		},
	)
	t.Cleanup(func() {
		if ran != n {
			t.Errorf("ran %d cases, want %d", ran, n)
		}
	})
}

// Files run in parallel: a case in one file hands off to a case in the other, which could never complete if files ran one after another.
func TestFilesRunInParallel(t *testing.T) {
	baton := make(chan struct{})
	tmtest.RunFiles(t, []string{"testdata/basics/greetings.md", "testdata/basics/farewells.md"}, tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(shout(c.Trigger().Body()))
			switch c.Name() {
			case "hello":
				baton <- struct{}{}
			case "bye":
				<-baton
			}
		},
	})
}

// File subtests are named by the path with the part every file shares removed:
// for Run, the glob's literal directory; for RunFiles, the longest directory prefix the paths have in common.
// A `..` or a deep fixture directory thus never appears in a subtest name, and `-run 'Test/.*/case'` reaches the case.
func TestFileSubtestNames(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, rules ...tmtest.Rule)
		want []string
	}{
		{"glob in one directory",
			func(t *testing.T, rules ...tmtest.Rule) { tmtest.Run(t, "testdata/basics/*.md", rules...) },
			[]string{"farewells.md", "greetings.md"}},
		{"glob with a dot-dot prefix",
			func(t *testing.T, rules ...tmtest.Rule) { tmtest.Run(t, "../tmtest/testdata/basics/*.md", rules...) },
			[]string{"farewells.md", "greetings.md"}},
		{"glob across directories",
			func(t *testing.T, rules ...tmtest.Rule) { tmtest.Run(t, "testdata/*/greetings.md", rules...) },
			[]string{"basics/greetings.md"}},
		{"paths in one directory",
			func(t *testing.T, rules ...tmtest.Rule) {
				tmtest.RunFiles(t, []string{"testdata/basics/greetings.md", "testdata/basics/farewells.md"}, rules...)
			},
			[]string{"greetings.md", "farewells.md"}},
		{"paths across directories",
			func(t *testing.T, rules ...tmtest.Rule) {
				tmtest.RunFiles(t, []string{"testdata/basics/greetings.md", "testdata/README.md"}, rules...)
			},
			[]string{"basics/greetings.md"}},
		{"one path",
			func(t *testing.T, rules ...tmtest.Rule) {
				tmtest.RunFiles(t, []string{"testdata/basics/greetings.md"}, rules...)
			},
			[]string{"greetings.md"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var got []string
			tc.run(t, tmtest.Rule{
				Match: "*/input",
				Exercise: func(t *testing.T, c *tmtest.Case) {
					c.Hunk("output").Check(shout(c.Trigger().Body()))
					mu.Lock()
					defer mu.Unlock()
					// The case subtest's name is TestFileSubtestNames/<this>/<file>/<case>; the file is the second-to-last element.
					parts := strings.Split(t.Name(), "/")
					got = append(got, strings.Join(parts[2:len(parts)-1], "/"))
				},
			})
			t.Cleanup(func() {
				slices.Sort(got)
				got = slices.Compact(got)
				want := slices.Clone(tc.want)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("file subtest names: got %q, want %q", got, want)
				}
			})
		})
	}
}
