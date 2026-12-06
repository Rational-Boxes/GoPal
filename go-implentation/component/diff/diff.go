package diff

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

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

// New computes the diff of two line lists.
func New(from, to []string) *Diff { return &Diff{} }

// Edits is getEdits().
func (d *Diff) Edits() []Op { return nil }

// Format is `(new DiffFormatter())->format($diff)`: the classic "3a3 / > line" output.
func Format(d *Diff) string { return "" }

// Ops is DiffOpOutputBuilder::toOpsArray() over sebastian/diff's Differ::diffToArray():
// the line diff as copy/add/delete/change runs.
func Ops(from, to []string) []Op { return nil }
