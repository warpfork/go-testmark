package check_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/warpfork/go-testmark/v2/check"
	"github.com/warpfork/go-testmark/v2/document"
	"github.com/warpfork/go-testmark/v2/patch"
)

const threeHunks = "# doc\n\n[testmark]:# (a)\n```json\n{}\n```\n\n[testmark]:# (b)\n```\nb1\nb2\n```\n\n[testmark]:# (c)\n```text\n```\n"

func mustParse(t *testing.T, src string) *document.Document {
	t.Helper()
	doc, err := document.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// staged is the accumulator's contents as a map, for comparison with reflect.DeepEqual.
func staged(c *check.Checker) map[string]string {
	m := map[string]string{}
	for h := range c.Document().Hunks() {
		if body, ok := c.Patches().Staged(h.Name()); ok {
			m[h.Name()] = body
		}
	}
	return m
}

func TestCheck(t *testing.T) {
	type call struct {
		name   string
		actual string
		want   error // nil, or a pointer to the expected error value, compared by type and fields.
	}
	cases := []struct {
		name       string
		regen      bool
		calls      []call
		wantStaged map[string]string
	}{
		{"match, normal", false,
			[]call{{"b", "b1\nb2\n", nil}},
			nil},
		{"match, regen", true,
			[]call{{"b", "b1\nb2\n", nil}},
			nil},
		{"mismatch, normal", false,
			[]call{{"b", "b1\n", &check.CheckErrorMismatch{Name: "b", Expected: "b1\nb2\n", Actual: "b1\n"}}},
			nil},
		{"mismatch, regen", true,
			[]call{{"b", "b1\n", nil}},
			map[string]string{"b": "b1\n"}},
		{"absent, normal", false,
			[]call{{"nope", "x\n", &document.ErrorNoSuchHunk{Name: "nope"}}},
			nil},
		{"absent, regen", true,
			[]call{{"nope", "x\n", &document.ErrorNoSuchHunk{Name: "nope"}}},
			nil},
		{"actual lacking a final newline matches", false,
			[]call{{"b", "b1\nb2", nil}},
			nil},
		{"actual with CRLF matches", false,
			[]call{{"b", "b1\r\nb2\r\n", nil}},
			nil},
		{"mismatch carries the normalized actual", false,
			[]call{{"b", "b1\r\nx", &check.CheckErrorMismatch{Name: "b", Expected: "b1\nb2\n", Actual: "b1\nx\n"}}},
			nil},
		{"empty actual against an empty hunk matches", false,
			[]call{{"c", "", nil}},
			nil},
		{"a newline against an empty hunk is a mismatch", false,
			[]call{{"c", "\n", &check.CheckErrorMismatch{Name: "c", Expected: "", Actual: "\n"}}},
			nil},
		{"same value twice after a match", false,
			[]call{{"b", "b1\nb2\n", nil}, {"b", "b1\nb2", nil}},
			nil},
		{"same wrong value twice is two mismatches", false,
			[]call{
				{"b", "x\n", &check.CheckErrorMismatch{Name: "b", Expected: "b1\nb2\n", Actual: "x\n"}},
				{"b", "x\n", &check.CheckErrorMismatch{Name: "b", Expected: "b1\nb2\n", Actual: "x\n"}},
			},
			nil},
		{"same wrong value twice in regen stages once", true,
			[]call{{"b", "x\n", nil}, {"b", "x\n", nil}},
			map[string]string{"b": "x\n"}},
		{"different value after a match is a conflict", false,
			[]call{{"b", "b1\nb2\n", nil}, {"b", "x\n", &check.CheckErrorConflict{Name: "b", Earlier: "b1\nb2\n", Later: "x\n"}}},
			nil},
		{"different value after a mismatch is a conflict", false,
			[]call{
				{"b", "x\n", &check.CheckErrorMismatch{Name: "b", Expected: "b1\nb2\n", Actual: "x\n"}},
				{"b", "y\n", &check.CheckErrorConflict{Name: "b", Earlier: "x\n", Later: "y\n"}},
			},
			nil},
		{"conflict in regen keeps the first value staged", true,
			[]call{{"b", "x\n", nil}, {"b", "y\n", &check.CheckErrorConflict{Name: "b", Earlier: "x\n", Later: "y\n"}}},
			map[string]string{"b": "x\n"}},
		{"conflict in regen after a match stages nothing", true,
			[]call{{"b", "b1\nb2\n", nil}, {"b", "y\n", &check.CheckErrorConflict{Name: "b", Earlier: "b1\nb2\n", Later: "y\n"}}},
			nil},
		{"conflict compares normalized values", false,
			[]call{{"b", "b1\nb2\n", nil}, {"b", "b1\r\nb2", nil}},
			nil},
		{"an absent hunk is never claimed, so never conflicts", false,
			[]call{{"nope", "x\n", &document.ErrorNoSuchHunk{Name: "nope"}}, {"nope", "y\n", &document.ErrorNoSuchHunk{Name: "nope"}}},
			nil},
		{"hunks are independent", true,
			[]call{{"a", "{}\n", nil}, {"b", "x\n", nil}, {"c", "y\n", nil}},
			map[string]string{"b": "x\n", "c": "y\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chk := check.NewWithMode(mustParse(t, threeHunks), tc.regen)
			for i, call := range tc.calls {
				got := chk.Check(call.name, call.actual)
				if !reflect.DeepEqual(got, call.want) {
					t.Errorf("call %d, Check(%q, %q):\n got %#v\nwant %#v", i, call.name, call.actual, got, call.want)
				}
			}
			if got := staged(chk); !reflect.DeepEqual(got, tc.wantStaged) && !(len(got) == 0 && len(tc.wantStaged) == 0) {
				t.Errorf("staged:\n got %#v\nwant %#v", got, tc.wantStaged)
			}
		})
	}
}

// Every error Check returns is reachable through errors.As with the three documented targets, and the two of this package satisfy CheckError.
// All three name their hunk, so one interface target covers everything Check returns.
func TestCheckErrorTypes(t *testing.T) {
	chk := check.NewWithMode(mustParse(t, threeHunks), false)
	var mismatch *check.CheckErrorMismatch
	var conflict *check.CheckErrorConflict
	var noSuch *document.ErrorNoSuchHunk
	var sum check.CheckError
	var named interface{ Hunk() string }

	err := chk.Check("b", "x\n")
	if !errors.As(err, &mismatch) || !errors.As(err, &sum) || sum.Hunk() != "b" {
		t.Errorf("mismatch: %#v", err)
	}
	err = chk.Check("b", "y\n")
	if !errors.As(err, &conflict) || !errors.As(err, &sum) || sum.Hunk() != "b" {
		t.Errorf("conflict: %#v", err)
	}
	err = chk.Check("nope", "y\n")
	if !errors.As(err, &noSuch) || noSuch.Name != "nope" || !errors.As(err, &named) || named.Hunk() != "nope" {
		t.Errorf("no such hunk: %#v", err)
	}
}

func TestCheckErrorMessages(t *testing.T) {
	chk := check.NewWithMode(mustParse(t, threeHunks), false)
	err := chk.Check("b", "b1\nx\n")
	want := "mismatch in hunk \"b\":\n--- expected\n+++ actual\n@@ -1,2 +1,2 @@\n b1\n-b2\n+x\n(TESTMARK_REGEN=1 accepts the actual output)"
	if got := err.Error(); got != want {
		t.Errorf("mismatch message:\n got %q\nwant %q", got, want)
	}
	err = chk.Check("b", "b1\ny\n")
	want = "hunk \"b\" checked twice with different values:\n--- earlier\n+++ later\n@@ -1,2 +1,2 @@\n b1\n-x\n+y\n"
	if got := err.Error(); got != want {
		t.Errorf("conflict message:\n got %q\nwant %q", got, want)
	}
}

func TestUnchecked(t *testing.T) {
	names := func(hunks []*document.Hunk) []string {
		var out []string
		for _, h := range hunks {
			out = append(out, h.Name())
		}
		return out
	}
	chk := check.NewWithMode(mustParse(t, threeHunks), false)
	if got := names(chk.Unchecked()); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("before any check: %v", got)
	}
	chk.Check("b", "b1\nb2\n") // a match counts.
	chk.Check("nope", "x\n")   // an absent name changes nothing.
	if got := names(chk.Unchecked()); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Errorf("after checking b: %v", got)
	}
	chk.Check("c", "x\n") // a mismatch counts too.
	if got := names(chk.Unchecked()); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("after checking c: %v", got)
	}
	chk.Check("a", "{}\n")
	if got := chk.Unchecked(); len(got) != 0 {
		t.Errorf("after checking all: %v", names(got))
	}
}

func TestWriteBack(t *testing.T) {
	t.Run("nothing staged does not touch the path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "absent.md")
		chk := check.NewWithMode(mustParse(t, threeHunks), true)
		chk.Check("b", "b1\nb2\n")
		if err := chk.WriteBack(path); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("file was created: stat err = %v", err)
		}
	})
	t.Run("staged bodies are written", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "doc.md")
		chk := check.NewWithMode(mustParse(t, threeHunks), true)
		chk.Check("b", "new\n")
		chk.Check("c", "also new")
		if err := chk.WriteBack(path); err != nil {
			t.Fatal(err)
		}
		want, err := patch.Apply(chk.Document(), chk.Patches())
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			t.Errorf("written:\n got %q\nwant %q", got, want)
		}
	})
	t.Run("an apply error surfaces and leaves the file as it was", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "doc.md")
		if err := os.WriteFile(path, []byte(threeHunks), 0o644); err != nil {
			t.Fatal(err)
		}
		chk := check.NewWithMode(mustParse(t, threeHunks), true)
		chk.Check("b", "```\n")
		err := chk.WriteBack(path)
		var fence *patch.ApplyErrorFenceInBody
		if !errors.As(err, &fence) || fence.Name != "b" {
			t.Fatalf("WriteBack error: %#v", err)
		}
		if !strings.HasPrefix(err.Error(), path+": ") {
			t.Errorf("error does not name the path: %q", err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != threeHunks {
			t.Errorf("file was changed:\n got %q", got)
		}
	})
	t.Run("an io error surfaces", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "no-such-dir", "doc.md")
		chk := check.NewWithMode(mustParse(t, threeHunks), true)
		chk.Check("b", "new\n")
		if err := chk.WriteBack(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("WriteBack error: %#v", err)
		}
	})
}

// Regen over a copy of the repo's example document converges: after a write-back, every check passes in normal mode.
func TestRegenConverges(t *testing.T) {
	src, err := os.ReadFile("../testdata/example.md")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "example.md")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	actuals := map[string]string{
		"this-is-the-data-name":        "replaced\r\nand longer\r\nand in CRLF",
		"more-data":                    "",
		"cannot-describe-no-linebreak": "A markdown codeblock always has a trailing linebreak before its close indicator, you see.\n",
	}

	doc, err := document.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	regen := check.NewWithMode(doc, true)
	for name, actual := range actuals {
		if err := regen.Check(name, actual); err != nil {
			t.Fatal(err)
		}
	}
	if n := regen.Patches().Len(); n != 2 {
		t.Errorf("staged %d hunks, want 2 (the unchanged one stays unstaged)", n)
	}
	if err := regen.WriteBack(path); err != nil {
		t.Fatal(err)
	}

	doc, err = document.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	chk := check.NewWithMode(doc, false)
	for name, actual := range actuals {
		if err := chk.Check(name, actual); err != nil {
			t.Error(err)
		}
	}
	if got := chk.Unchecked(); len(got) != 0 {
		t.Errorf("unchecked after checking all: %d", len(got))
	}
	if n := chk.Patches().Len(); n != 0 {
		t.Errorf("normal mode staged %d hunks", n)
	}
}

func TestRegenMode(t *testing.T) {
	t.Setenv("TESTMARK_REGEN", "placeholder") // so the unset below is restored by cleanup.
	os.Unsetenv("TESTMARK_REGEN")
	if check.RegenMode() {
		t.Error("unset: want false")
	}
	if chk := check.New(mustParse(t, threeHunks)); chk.Check("b", "x\n") == nil {
		t.Error("New when unset: want a mismatch error")
	}
	for _, value := range []string{"", "1", "yes", "0"} {
		t.Setenv("TESTMARK_REGEN", value)
		if !check.RegenMode() {
			t.Errorf("set to %q: want true", value)
		}
		chk := check.New(mustParse(t, threeHunks))
		if err := chk.Check("b", "x\n"); err != nil {
			t.Errorf("New when set to %q: %v", value, err)
		}
		if _, ok := chk.Patches().Staged("b"); !ok {
			t.Errorf("New when set to %q: nothing staged", value)
		}
	}
}

// Many goroutines checking the same and different hunks: no conflicts among equal values, one staged body per hunk, no races (run with -race).
func TestConcurrent(t *testing.T) {
	chk := check.NewWithMode(mustParse(t, threeHunks), true)
	var wg sync.WaitGroup
	errs := make(chan error, 300)
	for i := 0; i < 100; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); errs <- chk.Check("a", "{}\n") }()
		go func() { defer wg.Done(); errs <- chk.Check("b", "x\n") }()
		go func() { defer wg.Done(); chk.Unchecked(); errs <- chk.Check("c", "y\n") }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if got := staged(chk); !reflect.DeepEqual(got, map[string]string{"b": "x\n", "c": "y\n"}) {
		t.Errorf("staged: %#v", got)
	}
}
