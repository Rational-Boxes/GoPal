package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The select extenders of core.
const (
	SelectExtenderClass      = `Drupal\Core\Database\Query\SelectExtender`
	PagerSelectExtenderClass = `Drupal\Core\Database\Query\PagerSelectExtender`
	TableSortExtenderClass   = `Drupal\Core\Database\Query\TableSortExtender`
)

// ErrClassNotFound is PHP's Error for a class that does not exist.
var ErrClassNotFound = errors.New("class not found")

// ExtenderInit sets up a new extender of a class (PHP's constructor): it adds the class's
// tags and state.
type ExtenderInit func(e *SelectExtender)

var (
	extendersMu sync.RWMutex
	extenders   = map[string]ExtenderInit{
		SelectExtenderClass:      func(*SelectExtender) {},
		PagerSelectExtenderClass: initPager,
		TableSortExtenderClass:   func(e *SelectExtender) { e.AddTag("tablesort") },
	}
)

// RegisterSelectExtender makes class (without a leading backslash) available to extend(),
// built by init. A driver's class that is not registered is built as the class it
// overrides, which it extends in Drupal.
func RegisterSelectExtender(class string, init ExtenderInit) {
	extendersMu.Lock()
	defer extendersMu.Unlock()
	extenders[class] = init
}

// UnregisterSelectExtender forgets class.
func UnregisterSelectExtender(class string) {
	extendersMu.Lock()
	defer extendersMu.Unlock()
	delete(extenders, class)
}

func extenderInit(class string) ExtenderInit {
	extendersMu.RLock()
	defer extendersMu.RUnlock()
	return extenders[class]
}

// extendable is the query an extender wraps: a *Select or another extender.
type extendable interface {
	Execute(ctx context.Context) (*Statement, error)
	PreExecute(query *Select) bool
	String() string
}

// SelectExtender is Drupal\Core\Database\Query\SelectExtender and its subclasses: a query
// wrapped to change how it runs. Every method of the base Select (embedded) is the
// wrapped query's, as SelectExtender delegates them; Execute, PreExecute, Extend and
// UniqueIdentifier are the extender's own. Class is get_class().
type SelectExtender struct {
	*Select
	Class string

	query    extendable
	conn     *Connection
	uniqueID string

	// PagerSelectExtender's state.
	pager            bool
	limit            int64
	element          int
	hasElement       bool
	customCountQuery *Select
}

func newExtenderID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Extend is extend($extender_name): the query wrapped in the extender class, or the
// driver's class of the same name when the connection's driver has one.
func (q *Select) Extend(name string) (*SelectExtender, error) {
	return extend(q, q, q.conn, name)
}

// Extend is SelectExtender::extend(): this extender wrapped in another.
func (e *SelectExtender) Extend(name string) (*SelectExtender, error) {
	return extend(e, e.Select, e.conn, name)
}

func extend(query extendable, base *Select, conn *Connection, name string) (*SelectExtender, error) {
	if conn == nil {
		return nil, invalidQuery("The query has no connection to extend with.")
	}
	parts := strings.Split(name, `\`)
	class := parts[len(parts)-1]
	driverClass, err := conn.DriverClass(class)
	if err != nil {
		return nil, err
	}
	requested := strings.TrimPrefix(name, `\`)
	resolved := requested
	if driverClass != class {
		resolved = driverClass
	}
	init := extenderInit(resolved)
	if init == nil && resolved != requested {
		init = extenderInit(requested)
	}
	if init == nil {
		return nil, &queryError{ErrClassNotFound, `Class "` + resolved + `" not found`}
	}
	e := &SelectExtender{Select: base, Class: resolved, query: query, conn: conn, uniqueID: newExtenderID()}
	init(e)
	return e, nil
}

// UniqueIdentifier is uniqueIdentifier(): the extender's own.
func (e *SelectExtender) UniqueIdentifier() string { return e.uniqueID }

// PreExecute is preExecute(): the wrapped query's, with this extender's base query
// passed to the alter hooks when query is nil.
func (e *SelectExtender) PreExecute(query *Select) bool {
	if query == nil {
		query = e.Select
	}
	return e.query.PreExecute(query)
}

// Execute is execute(): the alter hooks run, then the wrapped query. A
// PagerSelectExtender first counts the rows and limits the query to the current page.
func (e *SelectExtender) Execute(ctx context.Context) (*Statement, error) {
	if !e.PreExecute(nil) {
		return nil, nil
	}
	if e.pager {
		// A limit of 0 is the "kill switch" for pager queries.
		if e.limit == 0 {
			return nil, nil
		}
		if err := e.ensureElement(); err != nil {
			return nil, err
		}
		st, err := e.CountQuery().Execute(ctx)
		if err != nil {
			return nil, err
		}
		total, _, err := st.FetchField(0)
		if err != nil {
			return nil, err
		}
		pager := e.conn.PagerManager.CreatePager(phparray.ToInt(total), e.limit, e.element)
		e.SetRange(pager.CurrentPage()*e.limit, e.limit)
	}
	return e.query.Execute(ctx)
}

// String is __toString(): the wrapped query's SQL.
func (e *SelectExtender) String() string { return e.query.String() }

// PagerManager is the part of the pager.manager service PagerSelectExtender uses.
type PagerManager interface {
	CreatePager(total, limit int64, element int) Pager
	MaxPagerElementID() int
	ReservePagerElementID(element int)
}

// Pager is a pager created by the pager manager.
type Pager interface {
	CurrentPage() int64
}

var errNoPagerManager = invalidQuery("The pager.manager service is not available.")

// initPager is PagerSelectExtender's constructor: the pager tag and a limit of 10.
func initPager(e *SelectExtender) {
	e.pager, e.limit = true, 10
	e.AddTag("pager")
}

func (e *SelectExtender) ensureElement() error {
	if e.hasElement {
		return nil
	}
	if e.conn.PagerManager == nil {
		return errNoPagerManager
	}
	return e.SetElement(e.conn.PagerManager.MaxPagerElementID() + 1)
}

// SetCountQuery is setCountQuery().
func (e *SelectExtender) SetCountQuery(q *Select) { e.customCountQuery = q }

// CountQuery is getCountQuery() of a PagerSelectExtender (the custom count query when
// set), and countQuery() of other extenders.
func (e *SelectExtender) CountQuery() *Select {
	if e.customCountQuery != nil {
		return e.customCountQuery
	}
	return e.Select.CountQuery()
}

// Limit is limit().
func (e *SelectExtender) Limit(limit int64) *SelectExtender {
	e.limit = limit
	return e
}

// SetElement is element(): the pager element, reserved with the pager manager.
func (e *SelectExtender) SetElement(element int) error {
	if e.conn.PagerManager == nil {
		return errNoPagerManager
	}
	e.element, e.hasElement = element, true
	e.conn.PagerManager.ReservePagerElementID(element)
	return nil
}

// Element is getElement().
func (e *SelectExtender) Element() (int, error) {
	if err := e.ensureElement(); err != nil {
		return 0, err
	}
	return e.element, nil
}
