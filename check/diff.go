package check

import (
	"fmt"
	"strings"
)

const diffContext = 3

// diff renders a unified diff from a to b, in the format `diff -u` produces:
// "--- labelA" and "+++ labelB" as the header lines, then each changed region with three lines of context.
// Equal inputs render as the empty string.
// A final line lacking its newline is marked the way diff marks it, so the output never hides a terminator difference.
func diff(a, b, labelA, labelB string) string {
	if a == b {
		return ""
	}
	edits := lcsEdits(splitLines(a), splitLines(b))
	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", labelA, labelB)
	for _, h := range groupHunks(edits) {
		h.write(&sb, edits)
	}
	return sb.String()
}

// splitLines keeps each line's terminator, so that a missing final newline makes the last line differ.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.SplitAfter(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

type editKind byte

const (
	editEqual editKind = iota
	editDelete
	editInsert
)

var editSigil = [...]byte{editEqual: ' ', editDelete: '-', editInsert: '+'}

type edit struct {
	kind editKind
	line string
}

// lcsEdits is the edit script from a to b along a longest common subsequence.
// The common prefix and suffix are equal edits without a table, so a small change in a big body costs only the table of the changed middle;
// the table is quadratic in what it is given.
// The table holds LCS lengths of suffixes, so the walk runs forward and emits edits in order;
// at a tie, a deletion is emitted before an insertion, as diff does.
func lcsEdits(a, b []string) []edit {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	edits := make([]edit, 0, len(a)+len(b)-prefix-suffix)
	for _, line := range a[:prefix] {
		edits = append(edits, edit{editEqual, line})
	}
	edits = lcsEditsMiddle(edits, a[prefix:len(a)-suffix], b[prefix:len(b)-suffix])
	for _, line := range a[len(a)-suffix:] {
		edits = append(edits, edit{editEqual, line})
	}
	return edits
}

// lcsEditsMiddle appends the edit script from a to b to edits, by a full LCS table.
func lcsEditsMiddle(edits []edit, a, b []string) []edit {
	n, m := len(a), len(b)
	table := make([][]int, n+1)
	for i := range table {
		table[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				table[i][j] = table[i+1][j+1] + 1
			} else {
				table[i][j] = max(table[i+1][j], table[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			edits = append(edits, edit{editEqual, a[i]})
			i++
			j++
		case j >= m || (i < n && table[i+1][j] >= table[i][j+1]):
			edits = append(edits, edit{editDelete, a[i]})
			i++
		default:
			edits = append(edits, edit{editInsert, b[j]})
			j++
		}
	}
	return edits
}

// hunk is one `@@` region: a half-open span of the edit script, and the 0-based line in a and in b where it starts.
type hunk struct {
	first, last    int
	aStart, bStart int
}

// groupHunks picks the regions to show: each change with its context,
// with changes whose context would overlap or touch merged into one hunk, as diff does.
func groupHunks(edits []edit) []hunk {
	var hunks []hunk
	aLine, bLine := 0, 0
	for i, e := range edits {
		if e.kind != editEqual {
			first := max(i-diffContext, 0)
			last := min(i+diffContext+1, len(edits))
			if len(hunks) > 0 && first <= hunks[len(hunks)-1].last {
				hunks[len(hunks)-1].last = last
			} else {
				back := i - first
				hunks = append(hunks, hunk{first, last, aLine - back, bLine - back})
			}
		}
		if e.kind != editInsert {
			aLine++
		}
		if e.kind != editDelete {
			bLine++
		}
	}
	return hunks
}

func (h hunk) write(sb *strings.Builder, edits []edit) {
	span := edits[h.first:h.last]
	aCount, bCount := 0, 0
	for _, e := range span {
		if e.kind != editInsert {
			aCount++
		}
		if e.kind != editDelete {
			bCount++
		}
	}
	fmt.Fprintf(sb, "@@ -%s +%s @@\n", hunkRange(h.aStart, aCount), hunkRange(h.bStart, bCount))
	for _, e := range span {
		sb.WriteByte(editSigil[e.kind])
		line, terminated := strings.CutSuffix(e.line, "\n")
		sb.WriteString(line)
		sb.WriteByte('\n')
		if !terminated {
			sb.WriteString("\\ No newline at end of file\n")
		}
	}
}

// hunkRange formats one side of a hunk header.
// A count of one is omitted; a count of zero reports the line before the (absent) region, both per the unified format.
func hunkRange(start, count int) string {
	switch count {
	case 0:
		return fmt.Sprintf("%d,0", start)
	case 1:
		return fmt.Sprintf("%d", start+1)
	default:
		return fmt.Sprintf("%d,%d", start+1, count)
	}
}
