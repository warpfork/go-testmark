// Package tmtest is the top tier of testmark: it runs the cases in a markdown fixture file as subtests.
//
// A fixture file holds named hunks (see the document package).
// Hunk names are paths: the hunks of one case share a prefix, so `greeting/input` and `greeting/output` belong to the case `greeting`.
// A Rule says which hunks start a case, and what to do with one.
// Run, RunFile, and RunFiles apply rules to files, and the whole test file comes to this:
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
// # The workflow
//
// Write `greeting/input` with data and `greeting/output` as an empty block.
// `go test` fails with a diff of what the tool produced against the empty expectation.
// `TESTMARK_REGEN=1 go test` writes the tool's output into the block instead.
// `git diff` is the review.
// The same loop updates every fixture when the tool's behavior changes on purpose.
// Regen fills blocks; it never creates one, so a typo in a hunk name is reported rather than materialized.
//
// # Rules, cases, triggers
//
// A Rule's Match is a path.Match pattern over whole hunk names; `*` does not cross `/`, so `*/input` matches `greeting/input` but not `a/b/input`, which `*/*/input` or `a/*/input` would.
// Every hunk matching the pattern is a trigger, and starts a case named by the hunk name minus its last segment; a hunk with no `/` names a case by its whole name.
// Each case runs as a subtest named by the case name, in document order, and the rule's Exercise function gets the case.
// A hunk matched by two rules, or a pattern like `greeting/*` that matches several hunks of one case, runs the case once per match, told apart by Go's `#01` subtest suffix.
// Under Run and RunFiles the file is a subtest too, named by its path relative to the glob's directory (or to the directory the listed paths share),
// so a case prints as `TestFixtures/basics.md/greeting`, `go test -run` with that name runs it alone, and `-run 'TestFixtures/.*/greeting'` runs it in every file.
// From the Case, the trigger is Case.Trigger, a sibling is Case.Hunk("output"), and any hunk in the file is Case.DocHunk.
// A case may call t.Parallel.
//
// A file may hold several kinds of case; give each kind its own rule.
// A hunk that is prose for the reader rather than data for a case still gets a rule, with an Exercise that does nothing: being matched is its use.
//
// # Hunks that must be used, rules that must match
//
// Every hunk in a file must be used by some case: as a trigger, or read through the Case, or checked.
// After a file's cases finish, each unused hunk fails the file's test with its line number,
// so an expectation nothing reads cannot rot unnoticed.
// A file with hunks of which none matches any rule fails, and a rule that matches no hunk in any file fails, so a typo in a pattern cannot pass by running nothing.
// A file with no hunks at all passes with no cases, so a README beside the fixtures is fine.
// Under a `go test -run` filter that leaves out some case or file, the two checks that the left-out tests would have satisfied are skipped:
// a file with a filtered-out case does not report unused hunks, and a run with any filtered-out test does not report unmatched rules.
// A case that calls t.Skip is treated like a filtered-out case.
//
// # Checking
//
// Hunk.Check compares a value against the hunk's body, after document.NormalizeBody on both sides: CRLF reads as LF, and a missing final newline is added.
// A mismatch fails the case with a diff and returns false; the case goes on, so one run reports every mismatch.
// Under TESTMARK_REGEN a mismatch is staged instead, and the file is written back when its test completes.
// Checking one hunk twice with different values fails: two cases claiming one hunk, or a tool that is not deterministic, are harness bugs that last-write-wins would hide.
//
// # Missing hunks
//
// Lookups never fail: Case.Hunk and Case.DocHunk return a none hunk for a name the file lacks, so `c.Hunk("trace").Exists()` is how an optional hunk is read.
// Reading the content of a none hunk, or checking against it, is t.Fatalf naming the file, the case, and the hunk.
//
// # Lower tiers
//
// The document, patch, and check packages are what this one is built on.
// Harnesses whose cases are a Go table rather than a file's hunks use check directly; tools that rewrite fixtures use patch.
package tmtest

import (
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/warpfork/go-testmark/v2/check"
	"github.com/warpfork/go-testmark/v2/document"
)

// Rule makes every hunk whose name matches Match the trigger of a case, exercised by Exercise.
// The case name is the hunk name minus its last segment: `greeting/input` is the case `greeting`.
type Rule struct {
	Match    string // A path.Match pattern over whole hunk names.
	Exercise func(t *testing.T, c *Case)
}

// RunFile parses one document and runs every rule over it.
// Each case is a subtest of t, in document order; a case may call t.Parallel itself.
// After the cases: a hunk no case used fails, and a rule that matched no hunk fails.
// Under TESTMARK_REGEN the file is written back when t completes.
func RunFile(t *testing.T, path string, rules ...Rule) {
	t.Helper()
	r := newRun(t, rules)
	r.file(t, path)
	// Matching is done before the first case runs, so the count is final here even if cases are parallel.
	r.reportUnmatchedRules(t)
}

// RunFiles is RunFile over each path, each as a subtest of t, in parallel.
// The subtest is named by the path with the longest directory prefix all the paths share removed,
// so a single directory's files are named by their base names.
// The matched-nothing check for rules is across all files, not per file.
// An empty list fails.
func RunFiles(t *testing.T, paths []string, rules ...Rule) {
	t.Helper()
	if len(paths) == 0 {
		t.Fatal("no files to run")
	}
	runFiles(t, paths, commonDir(paths), rules)
}

// Run is RunFiles over every path matching fileGlob, a filepath.Glob pattern.  A glob matching no file fails.
// The file subtests are named by the path relative to the glob's literal directory part:
// `testdata/*.md` names them `greeting.md`; `fixtures/*/cases.md` names them `trees/cases.md`.
func Run(t *testing.T, fileGlob string, rules ...Rule) {
	t.Helper()
	paths, err := filepath.Glob(fileGlob)
	if err != nil {
		t.Fatalf("bad file glob %q: %v", fileGlob, err)
	}
	if len(paths) == 0 {
		t.Fatalf("no file matches %q", fileGlob)
	}
	runFiles(t, paths, globDir(fileGlob), rules)
}

// runFiles runs each path as a parallel subtest named by the path minus the given prefix.
func runFiles(t *testing.T, paths []string, prefix string, rules []Rule) {
	t.Helper()
	r := newRun(t, rules)
	t.Cleanup(func() { r.reportUnmatchedRules(t) })
	for _, p := range paths {
		entered := false
		t.Run(strings.TrimPrefix(p, prefix), func(t *testing.T) {
			entered = true
			t.Parallel()
			r.file(t, p)
		})
		if !entered {
			r.markFiltered()
		}
	}
}

// globDir is the literal directory part of a glob pattern: everything up to and including the last separator before its first metacharacter.
func globDir(pattern string) string {
	literal := pattern
	if i := strings.IndexAny(pattern, `*?[\`); i >= 0 {
		literal = pattern[:i]
	}
	return literal[:strings.LastIndexAny(literal, `/\`)+1]
}

// commonDir is the longest directory prefix (separator included) that every path shares; empty if there is none.
func commonDir(paths []string) string {
	prefix := paths[0]
	for _, p := range paths[1:] {
		for !strings.HasPrefix(p, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix[:strings.LastIndexAny(prefix, `/\`)+1]
}

// run is one invocation of Run, RunFile, or RunFiles: the rules, and how many hunks each has matched across files.
//
// filtered is set when some subtest's function was never entered, which is how a `go test -run` filter excluding it is observed.
// What a test that never ran would have matched or used is unknown, so the checks that assume every test ran are skipped.
type run struct {
	rules    []Rule
	mu       sync.Mutex
	matched  []int
	filtered bool
}

func newRun(t *testing.T, rules []Rule) *run {
	t.Helper()
	for i, rule := range rules {
		if rule.Exercise == nil {
			t.Fatalf("rule %d (%q) has no Exercise function", i, rule.Match)
		}
	}
	return &run{rules: rules, matched: make([]int, len(rules))}
}

func (r *run) markFiltered() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.filtered = true
}

func (r *run) reportUnmatchedRules(t *testing.T) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.filtered {
		return
	}
	for i, n := range r.matched {
		if n == 0 {
			t.Errorf("rule %d (%q) matched no hunk", i, r.rules[i].Match)
		}
	}
}

// file is one fixture file under test: its document, its checker, and which of its hunks some case has used.
type file struct {
	path string
	doc  *document.Document
	chk  *check.Checker

	mu       sync.Mutex
	used     map[string]bool
	filtered bool // Some case subtest was never entered, or skipped; see run.filtered.
}

// file runs every rule over the document at path, as subtests of t.
func (r *run) file(t *testing.T, path string) {
	t.Helper()
	doc, err := document.ReadFile(path)
	if err != nil {
		t.Fatalf("%v", err)
	}
	f := &file{path: path, doc: doc, chk: check.New(doc), used: make(map[string]bool)}
	cases := r.match(t, f)
	// Cases may be parallel, in which case they run after this function returns; Cleanup is after all of them.
	t.Cleanup(func() {
		// A case that skipped is like one a filter left out: what it would have used is unknown.
		for _, c := range cases {
			if c.t != nil && c.t.Skipped() {
				f.filtered = true
			}
		}
		f.reportUnused(t)
		if err := f.chk.WriteBack(path); err != nil {
			t.Errorf("writing regenerated fixtures: %v", err)
		}
	})
	// A file with no hunks at all (a README among the fixtures) has nothing to match and passes;
	// a rule that matches nothing anywhere still fails the run, which is what catches a glob typo.
	if len(cases) == 0 && doc.Len() > 0 {
		t.Errorf("%s: no hunk matches any rule", path)
	}
	for _, c := range cases {
		// t.Run returns only once the subtest's function has been entered, or at once if a -run filter excludes it.
		t.Run(c.name, func(t *testing.T) {
			c.t = t
			c.rule.Exercise(t, c)
		})
		if c.t == nil {
			f.filtered = true
			r.markFiltered()
		}
	}
}

// match pairs every hunk with every rule it matches, in document order, and counts the matches per rule.
// Cases are built here, before any runs, so that the count is complete when the first case starts.
func (r *run) match(t *testing.T, f *file) []*Case {
	t.Helper()
	var cases []*Case
	r.mu.Lock()
	defer r.mu.Unlock()
	for h := range f.doc.Hunks() {
		for i, rule := range r.rules {
			ok, err := path.Match(rule.Match, h.Name())
			if err != nil {
				t.Fatalf("rule %d has a bad pattern %q: %v", i, rule.Match, err)
			}
			if !ok {
				continue
			}
			r.matched[i]++
			f.markUsed(h)
			cases = append(cases, &Case{file: f, rule: rule, name: caseName(h.Name()), trigger: h})
		}
	}
	return cases
}

func (f *file) markUsed(h *document.Hunk) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.used[h.Name()] = true
}

func (f *file) reportUnused(t *testing.T) {
	t.Helper()
	if f.filtered {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for h := range f.doc.Hunks() {
		if !f.used[h.Name()] {
			t.Errorf("%s:%d: hunk %q is not used by any case", f.path, h.Line(), h.Name())
		}
	}
}

// caseName is the hunk name minus its last segment, or the whole name when there is no slash.
func caseName(hunkName string) string {
	if i := strings.LastIndexByte(hunkName, '/'); i >= 0 {
		return hunkName[:i]
	}
	return hunkName
}
