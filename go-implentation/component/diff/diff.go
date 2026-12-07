package diff

import (
	"strconv"
	"strings"
)

// OpType names a DiffOp class.
type OpType string

// The DiffOp kinds.
const (
	OpAdd    OpType = "add"
	OpCopy   OpType = "copy"
	OpDelete OpType = "delete"
	OpChange OpType = "change"
)

// Op is Drupal\Component\Diff\Engine\DiffOp. PHP sets the missing side to FALSE (orig of
// an add, closing of a delete); here it is nil.
type Op struct {
	Type    OpType
	Orig    []string
	Closing []string
}

// NewAdd is `new DiffOpAdd($lines)`.
func NewAdd(lines []string) Op { return Op{Type: OpAdd, Closing: lines} }

// NewCopy is `new DiffOpCopy($orig)`: the closing lines equal the original ones.
func NewCopy(orig []string) Op { return Op{Type: OpCopy, Orig: orig, Closing: orig} }

// NewDelete is `new DiffOpDelete($lines)`.
func NewDelete(lines []string) Op { return Op{Type: OpDelete, Orig: lines} }

// NewChange is `new DiffOpChange($orig, $closing)`.
func NewChange(orig, closing []string) Op { return Op{Type: OpChange, Orig: orig, Closing: closing} }

// Diff is Drupal\Component\Diff\Diff.
type Diff struct {
	edits []Op
}

// New computes the diff of two line lists (sebastian/diff's Differ::diffToArray() turned
// into ops by DiffOpOutputBuilder::toOpsArray()).
func New(from, to []string) *Diff { return &Diff{edits: Ops(from, to)} }

// Edits is getEdits().
func (d *Diff) Edits() []Op { return d.edits }

// Format is `(new DiffFormatter())->format($diff)`: the classic "3a3 / > line" output.
func Format(d *Diff) string { return (&Formatter{ShowHeader: true}).Format(d) }

// Formatter is Drupal\Component\Diff\DiffFormatter with its public settings.
type Formatter struct {
	ShowHeader           bool
	LeadingContextLines  int
	TrailingContextLines int
}

// Format is DiffFormatter::format().
func (f *Formatter) Format(d *Diff) string {
	var out strings.Builder
	xi, yi := 1, 1
	var block []Op
	inBlock := false
	var context []string
	nlead, ntrail := f.LeadingContextLines, f.TrailingContextLines
	var x0, y0 int

	for _, edit := range d.Edits() {
		if edit.Type == OpCopy {
			if inBlock {
				if len(edit.Orig) <= nlead+ntrail {
					block = append(block, edit)
				} else {
					if ntrail != 0 {
						context = arraySlice(edit.Orig, 0, ntrail)
						block = append(block, NewCopy(context))
					}
					f.block(&out, x0, ntrail+xi-x0, y0, ntrail+yi-y0, block)
					block, inBlock = nil, false
				}
			}
			context = edit.Orig
		} else {
			if !inBlock {
				context = arraySlice(context, len(context)-nlead, -1)
				x0 = xi - len(context)
				y0 = yi - len(context)
				block, inBlock = nil, true
				if len(context) > 0 {
					block = append(block, NewCopy(context))
				}
			}
			block = append(block, edit)
		}
		xi += len(edit.Orig)
		yi += len(edit.Closing)
	}
	if inBlock {
		f.block(&out, x0, xi-x0, y0, yi-y0, block)
	}
	return out.String()
}

// arraySlice is array_slice($a, $offset, $length) on a list; length -1 means "to the end"
// (PHP's NULL).
func arraySlice(a []string, offset, length int) []string {
	n := len(a)
	if offset < 0 {
		offset += n
		if offset < 0 {
			offset = 0
		}
	}
	if offset > n {
		return []string{}
	}
	end := n
	if length >= 0 && offset+length < n {
		end = offset + length
	}
	return append([]string{}, a[offset:end]...)
}

// block is DiffFormatter::_block().
func (f *Formatter) block(out *strings.Builder, xbeg, xlen, ybeg, ylen int, edits []Op) {
	if f.ShowHeader {
		out.WriteString(blockHeader(xbeg, xlen, ybeg, ylen) + "\n")
	}
	for _, edit := range edits {
		switch edit.Type {
		case OpCopy:
			lines(out, edit.Orig, " ")
		case OpAdd:
			lines(out, edit.Closing, ">")
		case OpDelete:
			lines(out, edit.Orig, "<")
		case OpChange:
			lines(out, edit.Orig, "<")
			out.WriteString("---\n")
			lines(out, edit.Closing, ">")
		}
	}
}

// blockHeader is DiffFormatter::_block_header().
func blockHeader(xbeg, xlen, ybeg, ylen int) string {
	x, y := strconv.Itoa(xbeg), strconv.Itoa(ybeg)
	if xlen > 1 {
		x += "," + strconv.Itoa(xbeg+xlen-1)
	}
	if ylen > 1 {
		y += "," + strconv.Itoa(ybeg+ylen-1)
	}
	op := "a"
	if xlen != 0 {
		op = "d"
		if ylen != 0 {
			op = "c"
		}
	}
	return x + op + y
}

// lines is DiffFormatter::_lines().
func lines(out *strings.Builder, ls []string, prefix string) {
	for _, l := range ls {
		out.WriteString(prefix + " " + l + "\n")
	}
}

// Ops is DiffOpOutputBuilder::toOpsArray() over sebastian/diff's Differ::diffToArray():
// the line diff as copy/add/delete/change runs.
func Ops(from, to []string) []Op {
	return toOpsArray(diffToArray(from, to))
}

// The sebastian/diff Differ line kinds.
const (
	lineOld     = 0
	lineAdded   = 1
	lineRemoved = 2
	changed     = 999 // DiffOpOutputBuilder::CHANGED
)

type diffLine struct {
	text string
	kind int
}

// diffToArray is sebastian/diff 6.0.2 Differ::diffToArray() for line arrays. The line
// ending warning it may prepend is left out: toOpsArray() skips it.
func diffToArray(from, to []string) []diffLine {
	// getArrayDiffParted(): common prefix and suffix.
	p := 0
	for p < len(from) && p < len(to) && from[p] == to[p] {
		p++
	}
	start := from[:p]
	from, to = from[p:], to[p:]
	s := 0
	for s < len(from) && s < len(to) && from[len(from)-1-s] == to[len(to)-1-s] {
		s++
	}
	end := from[len(from)-s:]
	from, to = from[:len(from)-s], to[:len(to)-s]

	var common []string
	if estimatedFootprint(len(from), len(to)) > 100*1024*1024 {
		common = memoryEfficientLCS(from, to)
	} else {
		common = timeEfficientLCS(from, to)
	}

	var diff []diffLine
	for _, t := range start {
		diff = append(diff, diffLine{t, lineOld})
	}
	fi, ti := 0, 0
	for _, token := range common {
		for fi < len(from) && from[fi] != token {
			diff = append(diff, diffLine{from[fi], lineRemoved})
			fi++
		}
		for ti < len(to) && to[ti] != token {
			diff = append(diff, diffLine{to[ti], lineAdded})
			ti++
		}
		diff = append(diff, diffLine{token, lineOld})
		fi++
		ti++
	}
	for ; fi < len(from); fi++ {
		diff = append(diff, diffLine{from[fi], lineRemoved})
	}
	for ; ti < len(to); ti++ {
		diff = append(diff, diffLine{to[ti], lineAdded})
	}
	for _, t := range end {
		diff = append(diff, diffLine{t, lineOld})
	}
	return diff
}

// estimatedFootprint is Differ::calculateEstimatedFootprint() on 64-bit PHP.
func estimatedFootprint(a, b int) int {
	m := min(a, b)
	return 144 * m * m
}

// timeEfficientLCS is TimeEfficientLongestCommonSubsequenceCalculator::calculate().
func timeEfficientLCS(from, to []string) []string {
	fromLength, toLength := len(from), len(to)
	width := fromLength + 1
	matrix := make([]int, width*(toLength+1))
	for i := 1; i <= fromLength; i++ {
		for j := 1; j <= toLength; j++ {
			o := j*width + i
			firstOrLast := 0
			if from[i-1] == to[j-1] {
				firstOrLast = matrix[o-width-1] + 1
			}
			if matrix[o-1] > matrix[o-width] {
				matrix[o] = max(firstOrLast, matrix[o-1])
			} else {
				matrix[o] = max(firstOrLast, matrix[o-width])
			}
		}
	}
	var common []string
	i, j := fromLength, toLength
	for i > 0 && j > 0 {
		if from[i-1] == to[j-1] {
			common = append(common, from[i-1])
			i--
			j--
			continue
		}
		o := j*width + i
		if matrix[o-width] > matrix[o-1] {
			j--
		} else {
			i--
		}
	}
	for l, r := 0, len(common)-1; l < r; l, r = l+1, r-1 {
		common[l], common[r] = common[r], common[l]
	}
	return common
}

// memoryEfficientLCS is MemoryEfficientLongestCommonSubsequenceCalculator::calculate().
func memoryEfficientLCS(from, to []string) []string {
	cFrom, cTo := len(from), len(to)
	if cFrom == 0 {
		return nil
	}
	if cFrom == 1 {
		for _, t := range to {
			if t == from[0] {
				return []string{from[0]}
			}
		}
		return nil
	}
	i := cFrom / 2
	fromStart, fromEnd := from[:i], from[i:]
	llB := lcsLength(fromStart, to)
	llE := lcsLength(reversed(fromEnd), reversed(to))
	jMax, maxLen := 0, 0
	for j := 0; j <= cTo; j++ {
		if m := llB[j] + llE[cTo-j]; m >= maxLen {
			maxLen, jMax = m, j
		}
	}
	return append(memoryEfficientLCS(fromStart, to[:jMax]), memoryEfficientLCS(fromEnd, to[jMax:])...)
}

func lcsLength(from, to []string) []int {
	current := make([]int, len(to)+1)
	prev := make([]int, len(to)+1)
	for i := range from {
		copy(prev, current)
		for j := range to {
			switch {
			case from[i] == to[j]:
				current[j+1] = prev[j] + 1
			case current[j] > prev[j+1]:
				current[j+1] = current[j]
			default:
				current[j+1] = prev[j+1]
			}
		}
	}
	return current
}

func reversed(a []string) []string {
	r := make([]string, len(a))
	for i, s := range a {
		r[len(a)-1-i] = s
	}
	return r
}

// toOpsArray is DiffOpOutputBuilder::toOpsArray().
func toOpsArray(diff []diffLine) []Op {
	ops := []Op{}
	hunkMode := -1
	var hunkSource, hunkTarget []string
	for i := 0; i < len(diff); i++ {
		if diff[i].kind == lineRemoved {
			if hunkMode != -1 {
				ops = append(ops, hunkOp(hunkMode, hunkSource, hunkTarget))
				hunkSource, hunkTarget = nil, nil
			}
			n := i
			for ; n < len(diff) && diff[n].kind == lineRemoved; n++ {
				hunkSource = append(hunkSource, diff[n].text)
			}
			for ; n < len(diff) && diff[n].kind == lineAdded; n++ {
				hunkTarget = append(hunkTarget, diff[n].text)
			}
			if len(hunkTarget) == 0 {
				ops = append(ops, hunkOp(lineRemoved, hunkSource, hunkTarget))
			} else {
				ops = append(ops, hunkOp(changed, hunkSource, hunkTarget))
			}
			hunkMode = -1
			hunkSource, hunkTarget = nil, nil
			i = n - 1
			continue
		}
		if hunkMode == -1 {
			hunkMode = diff[i].kind
		} else if hunkMode != diff[i].kind {
			ops = append(ops, hunkOp(hunkMode, hunkSource, hunkTarget))
			hunkMode = diff[i].kind
			hunkSource, hunkTarget = nil, nil
		}
		hunkSource = append(hunkSource, diff[i].text)
	}
	if hunkMode != -1 {
		ops = append(ops, hunkOp(hunkMode, hunkSource, hunkTarget))
	}
	return ops
}

// hunkOp is DiffOpOutputBuilder::hunkOp().
func hunkOp(mode int, source, target []string) Op {
	if source == nil {
		source = []string{}
	}
	if target == nil {
		target = []string{}
	}
	switch mode {
	case lineOld:
		return NewCopy(source)
	case changed:
		return NewChange(source, target)
	case lineAdded:
		return NewAdd(source)
	}
	return NewDelete(source)
}
