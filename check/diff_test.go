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

// The search must cost memory linear in the body, whatever the shape of the change.
// Allocations are the measure: the quadratic table this replaced was one slice per line.
func TestDiffMemoryIsLinear(t *testing.T) {
	const n = 8000
	numbered := func(skip func(i int) (string, bool)) string {
		var sb strings.Builder
		for i := 1; i <= n; i++ {
			if line, ok := skip(i); ok {
				sb.WriteString(line)
				continue
			}
			fmt.Fprintf(&sb, "line %d\n", i)
		}
		return sb.String()
	}
	plain := numbered(func(int) (string, bool) { return "", false })
	cases := []struct {
		name     string
		expected string
		actual   string
		want     string // The expected diff, or empty to check only that one is produced.
	}{
		{"one line changed in the middle",
			plain,
			numbered(func(i int) (string, bool) { return "changed\n", i == 5000 }),
			diffHeader + "@@ -4997,7 +4997,7 @@\n line 4997\n line 4998\n line 4999\n-line 5000\n+changed\n line 5001\n line 5002\n line 5003\n"},
		{"changed at both ends, as a header and trailer would be",
			"header 1\n" + plain + "trailer 1\n",
			"header 2\n" + plain + "trailer 2\n",
			diffHeader + "@@ -1,4 +1,4 @@\n-header 1\n+header 2\n line 1\n line 2\n line 3\n" +
				"@@ -7999,4 +7999,4 @@\n line 7998\n line 7999\n line 8000\n-trailer 1\n+trailer 2\n"},
		{"wholesale rewrite",
			plain,
			numbered(func(i int) (string, bool) { return fmt.Sprintf("other %d\n", i), true }),
			""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			allocs := testing.AllocsPerRun(1, func() {
				got = diff(tc.expected, tc.actual, "expected", "actual")
			})
			if allocs > 100 {
				t.Errorf("diff of a %d-line body made %v allocations", n, allocs)
			}
			if tc.want != "" && got != tc.want {
				t.Errorf("\n got %q\nwant %q", got, tc.want)
			}
			if tc.want == "" && got == "" {
				t.Errorf("no diff produced")
			}
		})
	}
}
