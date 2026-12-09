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

// lcsEdits is the edit script from a to b along a longest common subsequence,
// by Myers' algorithm in its linear-space form: time O((n+m)·d) for d edits, memory O(n+m).
// Within one run of changes, deletions are emitted before insertions, as diff does.
func lcsEdits(a, b []string) []edit {
	s := &myers{v: make([]int, 2*(len(a)+len(b)+3))}
	edits := s.diff(make([]edit, 0, len(a)+len(b)), a, b)
	return orderRuns(edits)
}

// myers holds the two furthest-reaching tables, reused by every level of the recursion since no level needs them after it returns.
type myers struct {
	v []int
}

// diff appends the edit script from a to b.
// The common prefix and suffix are emitted as equal edits without search, at every level, so what reaches the search differs at both ends.
func (s *myers) diff(edits []edit, a, b []string) []edit {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	edits = appendEqual(edits, a[:prefix])
	edits = s.split(edits, a[prefix:len(a)-suffix], b[prefix:len(b)-suffix])
	return appendEqual(edits, a[len(a)-suffix:])
}

// split appends the edit script for inputs that differ at both ends (or are empty):
// the middle snake divides the problem in two, and each half is a diff again.
func (s *myers) split(edits []edit, a, b []string) []edit {
	switch {
	case len(a) == 0:
		for _, line := range b {
			edits = append(edits, edit{editInsert, line})
		}
		return edits
	case len(b) == 0:
		for _, line := range a {
			edits = append(edits, edit{editDelete, line})
		}
		return edits
	}
	d, x0, y0, x1, y1 := s.middleSnake(a, b)
	if d < 2 {
		// Inputs that differ at both ends are at least two edits apart; Myers' one-edit base case cannot arise here.
		panic("testmark/check: middle snake found fewer than two edits between inputs that differ at both ends")
	}
	edits = s.diff(edits, a[:x0], b[:y0])
	edits = appendEqual(edits, a[x0:x1])
	return s.diff(edits, a[x1:], b[y1:])
}

func appendEqual(edits []edit, lines []string) []edit {
	for _, line := range lines {
		edits = append(edits, edit{editEqual, line})
	}
	return edits
}

// middleSnake finds a snake (a run of equal lines, possibly empty) in the middle of a shortest edit script from a to b,
// returning the script's length d and the snake's endpoints: it runs from (x0, y0) to (x1, y1) in a×b coordinates.
//
// This is the standard search from both ends of the edit graph at once.
// Diagonal k holds the points with x-y == k; vf[k] is the furthest x a forward path of the current length reaches on it,
// and vb[k] the nearest x a backward path reaches.  Each round extends every path by one edit and its following snake;
// the two searches meet on the round where their paths first overlap on a diagonal.
// A diagonal a path has run off the grid on holds unreached, so a step off the grid is never taken.
func (s *myers) middleSnake(a, b []string) (d, x0, y0, x1, y1 int) {
	n, m := len(a), len(b)
	delta := n - m
	odd := delta%2 != 0
	// Diagonals run from -m to n; one more each side is read as a neighbor and stays unreached.
	off := m + 1
	vf := s.v[:n+m+3]
	vb := s.v[n+m+3 : 2*(n+m+3)]
	for i := range vf {
		vf[i] = unreached
		vb[i] = unreached
	}
	for d := 0; ; d++ {
		for k := -d; k <= d; k += 2 {
			if k < -m || k > n {
				continue
			}
			x := unreached
			if d == 0 {
				x = 0
			} else {
				// The further of: a vertical step from diagonal k+1, or a horizontal step from k-1.
				if vf[off+k+1] != unreached && vf[off+k+1]-(k+1) < m {
					x = vf[off+k+1]
				}
				if vf[off+k-1] != unreached && vf[off+k-1] < n && vf[off+k-1]+1 > x {
					x = vf[off+k-1] + 1
				}
				if x == unreached {
					vf[off+k] = unreached
					continue
				}
			}
			y := x - k
			sx, sy := x, y
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			vf[off+k] = x
			if odd && vb[off+k] != unreached && vb[off+k] <= x {
				return 2*d - 1, sx, sy, x, y
			}
		}
		for k := delta - d; k <= delta+d; k += 2 {
			if k < -m || k > n {
				continue
			}
			x := unreached
			if d == 0 {
				x = n
			} else {
				// The nearer of: a horizontal step back from diagonal k+1, or a vertical step back from k-1.
				if vb[off+k+1] != unreached && vb[off+k+1] > 0 {
					x = vb[off+k+1] - 1
				}
				if vb[off+k-1] != unreached && vb[off+k-1]-(k-1) > 0 && (x == unreached || vb[off+k-1] < x) {
					x = vb[off+k-1]
				}
				if x == unreached {
					vb[off+k] = unreached
					continue
				}
			}
			y := x - k
			sx, sy := x, y
			for x > 0 && y > 0 && a[x-1] == b[y-1] {
				x--
				y--
			}
			vb[off+k] = x
			if !odd && vf[off+k] != unreached && x <= vf[off+k] {
				return 2 * d, x, y, sx, sy
			}
		}
	}
}

// unreached marks a diagonal no path of the current length ends on.  No coordinate is negative, so it cannot collide.
const unreached = -1

// orderRuns puts deletions before insertions within each run of changes.
// Which order a search emits them in is an accident of its tie-breaking; this is the order diff prints.
func orderRuns(edits []edit) []edit {
	for i := 0; i < len(edits); {
		if edits[i].kind == editEqual {
			i++
			continue
		}
		j := i
		for j < len(edits) && edits[j].kind != editEqual {
			j++
		}
		run := edits[i:j]
		var inserts []edit
		w := 0
		for _, e := range run {
			if e.kind == editDelete {
				run[w] = e
				w++
			} else {
				inserts = append(inserts, e)
			}
		}
		copy(run[w:], inserts)
		i = j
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
