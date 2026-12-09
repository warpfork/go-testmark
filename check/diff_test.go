package check

import (
	"fmt"
	"strings"
	"testing"
)

const diffHeader = "--- expected\n+++ actual\n"

// The expected outputs were produced by `diff -u` on files with the same contents, minus its timestamped header lines.
func TestDiff(t *testing.T) {
	cases := []struct {
		name     string
		expected string
		actual   string
		want     string
	}{
		{"equal is empty",
			"a\nb\n", "a\nb\n",
			""},
		{"both empty is empty",
			"", "",
			""},
		{"one line changed",
			"a\nb\nc\n", "a\nx\nc\n",
			diffHeader + "@@ -1,3 +1,3 @@\n a\n-b\n+x\n c\n"},
		{"from empty",
			"", "a\nb\n",
			diffHeader + "@@ -0,0 +1,2 @@\n+a\n+b\n"},
		{"to empty",
			"a\nb\n", "",
			diffHeader + "@@ -1,2 +0,0 @@\n-a\n-b\n"},
		{"line added at the end",
			"a\nb\n", "a\nb\nc\n",
			diffHeader + "@@ -1,2 +1,3 @@\n a\n b\n+c\n"},
		{"line removed at the start",
			"a\nb\n", "b\n",
			diffHeader + "@@ -1,2 +1 @@\n-a\n b\n"},
		{"single line to single line",
			"a\n", "b\n",
			diffHeader + "@@ -1 +1 @@\n-a\n+b\n"},
		{"missing final newline is a difference",
			"x\n", "x",
			diffHeader + "@@ -1 +1 @@\n-x\n+x\n\\ No newline at end of file\n"},
		{"both missing final newline",
			"a", "b",
			diffHeader + "@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n"},
		{"changes six lines apart share a hunk",
			"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n",
			"1\n2\nX\n4\n5\n6\n7\n8\n9\nY\n11\n12\n13\n",
			diffHeader + "@@ -1,13 +1,13 @@\n 1\n 2\n-3\n+X\n 4\n 5\n 6\n 7\n 8\n 9\n-10\n+Y\n 11\n 12\n 13\n"},
		{"changes seven lines apart get two hunks",
			"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n",
			"1\n2\nX\n4\n5\n6\n7\n8\n9\n10\nY\n12\n13\n",
			diffHeader + "@@ -1,6 +1,6 @@\n 1\n 2\n-3\n+X\n 4\n 5\n 6\n@@ -8,6 +8,6 @@\n 8\n 9\n 10\n-11\n+Y\n 12\n 13\n"},
		{"second hunk offsets reflect earlier insertions",
			"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n",
			"1\n2\nX\nX2\n4\n5\n6\n7\n8\n9\n10\n11\n12\nY\n14\n15\n",
			diffHeader + "@@ -1,6 +1,7 @@\n 1\n 2\n-3\n+X\n+X2\n 4\n 5\n 6\n@@ -10,6 +11,6 @@\n 10\n 11\n 12\n-13\n+Y\n 14\n 15\n"},
		{"deletion precedes insertion at a tie",
			"a\nb\nc\n", "a\nc\nd\n",
			diffHeader + "@@ -1,3 +1,3 @@\n a\n-b\n c\n+d\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := diff(tc.expected, tc.actual, "expected", "actual")
			if got != tc.want {
				t.Errorf("diff(%q, %q):\n got %q\nwant %q", tc.expected, tc.actual, got, tc.want)
			}
		})
	}
}

// A small change in a big body must not cost a full LCS table over the whole body.
// Allocations are the measure: the table is one slice per line, so the unstripped version is tens of thousands here, and the stripped one about twenty.
func TestDiffBigBodySmallChange(t *testing.T) {
	const n = 10000
	var a, b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&a, "line %d\n", i)
		if i == 5000 {
			b.WriteString("changed\n")
		} else {
			fmt.Fprintf(&b, "line %d\n", i)
		}
	}
	var got string
	allocs := testing.AllocsPerRun(1, func() {
		got = diff(a.String(), b.String(), "expected", "actual")
	})
	if allocs > 100 {
		t.Errorf("diff of a %d-line body with one changed line made %v allocations", n, allocs)
	}
	want := diffHeader + "@@ -4997,7 +4997,7 @@\n line 4997\n line 4998\n line 4999\n-line 5000\n+changed\n line 5001\n line 5002\n line 5003\n"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}
