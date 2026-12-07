package db

import (
	"errors"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// FetchAs is Drupal\Core\Database\Statement\FetchAs: how a fetched row is returned.
// Object and Associative rows are both *phparray.Array (Go has no stdClass), List rows
// []any, a Column the value, and a ClassObject row what the fetch options' class builds.
type FetchAs int

const (
	FetchObject FetchAs = iota
	FetchClassObject
	FetchAssociative
	FetchList
	FetchColumn
)

// PDO's fetch constants, which the deprecated integer fetch modes use.
const (
	PDOFetchDefault   = 0
	PDOFetchLazy      = 1
	PDOFetchAssoc     = 2
	PDOFetchNum       = 3
	PDOFetchBoth      = 4
	PDOFetchObj       = 5
	PDOFetchBound     = 6
	PDOFetchColumn    = 7
	PDOFetchClass     = 8
	PDOFetchInto      = 9
	PDOFetchFunc      = 10
	PDOFetchNamed     = 11
	PDOFetchKeyPair   = 12
	PDOFetchClassType = 262144
	PDOFetchPropsLate = 1048576
)

// fetchModeLiterals is FetchModeTrait::$fetchModeLiterals.
var fetchModeLiterals = map[int]string{
	PDOFetchDefault: "FETCH_DEFAULT", PDOFetchLazy: "FETCH_LAZY", PDOFetchAssoc: "FETCH_ASSOC",
	PDOFetchNum: "FETCH_NUM", PDOFetchBoth: "FETCH_BOTH", PDOFetchObj: "FETCH_OBJ",
	PDOFetchBound: "FETCH_BOUND", PDOFetchColumn: "FETCH_COLUMN", PDOFetchClass: "FETCH_CLASS",
	PDOFetchInto: "FETCH_INTO", PDOFetchFunc: "FETCH_FUNC", PDOFetchNamed: "FETCH_NAMED",
	PDOFetchKeyPair:                   "FETCH_KEY_PAIR",
	PDOFetchClass | PDOFetchClassType: "FETCH_CLASS | FETCH_CLASSTYPE",
	PDOFetchClass | PDOFetchPropsLate: "FETCH_CLASS | FETCH_PROPS_LATE",
}

// ErrFetchMode is the RuntimeException of an unsupported fetch mode.
var ErrFetchMode = errors.New("fetch mode")

// PDOToFetchAs is pdoToFetchAs(): the FetchAs case of a PDO fetch constant.
func PDOToFetchAs(mode int) (FetchAs, error) {
	switch mode {
	case PDOFetchAssoc:
		return FetchAssociative, nil
	case PDOFetchClass, PDOFetchClass | PDOFetchPropsLate:
		return FetchClassObject, nil
	case PDOFetchColumn:
		return FetchColumn, nil
	case PDOFetchNum:
		return FetchList, nil
	case PDOFetchObj:
		return FetchObject, nil
	}
	name, ok := fetchModeLiterals[mode]
	if !ok {
		name = fmt.Sprint(mode)
	}
	return 0, &queryError{ErrFetchMode, "Fetch mode " + name + " is not supported. Use supported modes only."}
}

// ClassBuilder builds a ClassObject row: PHP creates the class with the constructor
// arguments and then sets each column as a property.
type ClassBuilder func(row *phparray.Array, constructorArgs []any) any

// FetchOptions is $fetchOptions: the class and constructor arguments of ClassObject rows
// and the column of Column fetches.
type FetchOptions struct {
	Class           ClassBuilder
	ConstructorArgs []any
	Column          int
}

// ErrInvalidColumn is the ValueError of a column index the row does not have.
var ErrInvalidColumn = errors.New("Invalid column index")

// assocToFetchMode is FetchModeTrait::assocToFetchMode().
func assocToFetchMode(row *phparray.Array, mode FetchAs, opts FetchOptions) (any, error) {
	switch mode {
	case FetchClassObject:
		if opts.Class == nil {
			return row, nil
		}
		return opts.Class(row, opts.ConstructorArgs), nil
	case FetchColumn:
		values := row.Values()
		if opts.Column < 0 || opts.Column >= len(values) {
			return nil, ErrInvalidColumn
		}
		return values[opts.Column], nil
	case FetchList:
		return row.Values(), nil
	}
	return row, nil // FetchAssociative, FetchObject
}

// Result is the result set of an executed statement (PdoResult over pdo_pgsql): every
// row, read once, in order. Rows keep every column by position, as PDO does: columns that
// share a name (several unnamed encode() columns, `SELECT 1 AS x, 2 AS x`) are merged only
// when a row is keyed by name (Associative, Object, ClassObject: the key stays where its
// first column is and takes its last column's value), never in List or Column fetches.
type Result struct {
	columns  []string
	rows     [][]any
	next     int
	rowCount int64
	hasCount bool
}

// NewResult builds the result of an execution: each row holds its values in the order of
// columns. rowCount < 0 means the driver gave none.
func NewResult(columns []string, rows [][]any, rowCount int64) *Result {
	return &Result{columns: columns, rows: rows, rowCount: rowCount, hasCount: rowCount >= 0}
}

// RowCount is rowCount(); ok is false when the driver gave none.
func (r *Result) RowCount() (int64, bool) { return r.rowCount, r.hasCount }

// Columns is the result's column names, in order (duplicates included).
func (r *Result) Columns() []string { return r.columns }

// assoc is a row as PDO::FETCH_ASSOC gives it: a later column with the same name
// overwrites the value, in the first column's place.
func (r *Result) assoc(values []any) *phparray.Array {
	row := phparray.New()
	for i, c := range r.columns {
		row.Set(c, values[i])
	}
	return row
}

// fetch is PdoResult::fetch(): the next row in mode; ok is false past the last row. List
// and Column read the row by position (PDO::FETCH_NUM, PDO::FETCH_COLUMN).
func (r *Result) fetch(mode FetchAs, opts FetchOptions) (any, bool, error) {
	if r.next >= len(r.rows) {
		return nil, false, nil
	}
	values := r.rows[r.next]
	r.rows[r.next] = nil
	r.next++
	switch mode {
	case FetchList:
		return append([]any{}, values...), true, nil
	case FetchColumn:
		if opts.Column < 0 || opts.Column >= len(values) {
			return nil, false, ErrInvalidColumn
		}
		return values[opts.Column], true, nil
	}
	v, err := assocToFetchMode(r.assoc(values), mode, opts)
	return v, err == nil, err
}

// Statement is StatementWrapperIterator, the pgsql driver's statement class: a prepared
// query and, once executed, its rows (Result).
type Statement struct {
	conn            *Connection
	client          ClientStatement
	queryString     string
	rowCountEnabled bool

	fetchMode    FetchAs
	fetchOptions FetchOptions
	result       *Result
	current      any
	index        int
	iterable     bool
	id           int64
}

// NewStatement is `new StatementWrapperIterator($connection, $pdo, $query, ...)`.
func NewStatement(conn *Connection, query string, rowCountEnabled bool) *Statement {
	return &Statement{conn: conn, queryString: query, rowCountEnabled: rowCountEnabled, index: -1, id: nextStatementID.Add(1)}
}

// errRewind is the exception of rewinding a statement whose fetching has started.
func errRewind() error {
	return &DatabaseError{kind: ErrDatabase, msg: "Attempted rewinding a StatementInterface object when fetching has already started. Refactor your code to avoid rewinding statement objects."}
}

// Rewind is rewind(): a statement cannot be rewound once fetching has started
// (DatabaseExceptionWrapper).
func (s *Statement) Rewind() error {
	if s.index >= 0 {
		s.iterable, s.current = false, nil
		return errRewind()
	}
	return nil
}

// Valid is valid(): the first row is fetched on the first call.
func (s *Statement) Valid() (bool, error) {
	if s.iterable && s.index == -1 {
		if _, _, err := s.Fetch(nil); err != nil {
			return false, err
		}
	}
	return s.iterable, nil
}

// Next is next(): the next row is fetched.
func (s *Statement) Next() error {
	_, _, err := s.Fetch(nil)
	return err
}

// Each is foreach ($statement as $key => $row): fn is called for each row until it
// returns false. The rewind error of a statement already fetched from is returned.
func (s *Statement) Each(fn func(key int, row any) bool) error {
	if err := s.Rewind(); err != nil {
		return err
	}
	for {
		ok, err := s.Valid()
		if err != nil || !ok {
			return err
		}
		if !fn(s.Key(), s.Current()) {
			return nil
		}
		if err := s.Next(); err != nil {
			return err
		}
	}
}

// QueryString is getQueryString().
func (s *Statement) QueryString() string { return s.queryString }

// ConnectionTarget is getConnectionTarget().
func (s *Statement) ConnectionTarget() string { return s.conn.Target() }

// SetResult attaches the rows of an execution and makes the statement iterable again.
func (s *Statement) SetResult(r *Result) {
	s.result, s.iterable, s.current, s.index = r, true, nil, -1
}

// SetFetchMode is setFetchMode($mode, $a1, $a2): a1 is the ClassBuilder of ClassObject or
// the column index of Column, a2 the constructor arguments.
func (s *Statement) SetFetchMode(mode FetchAs, a1 any, a2 []any) {
	s.fetchMode = mode
	switch mode {
	case FetchClassObject:
		s.fetchOptions.Class, _ = a1.(ClassBuilder)
		if len(a2) > 0 {
			s.fetchOptions.ConstructorArgs = a2
		}
	case FetchColumn:
		s.fetchOptions.Column, _ = a1.(int)
	}
}

// SetFetchModePDO is setFetchMode() with a deprecated PDO integer mode.
func (s *Statement) SetFetchModePDO(mode int, a1 any, a2 []any) error {
	m, err := PDOToFetchAs(mode)
	if err != nil {
		return err
	}
	s.SetFetchMode(m, a1, a2)
	return nil
}

// FetchMode is the current default fetch mode.
func (s *Statement) FetchMode() FetchAs { return s.fetchMode }

func (s *Statement) setCurrent(v any) { s.current, s.index = v, s.index+1 }

func (s *Statement) complete() { s.iterable, s.current = false, nil }

func (s *Statement) rows() *Result {
	if s.result == nil {
		return &Result{}
	}
	return s.result
}

// Fetch is fetch($mode): the next row, in the statement's fetch mode when mode is nil.
// ok is false when there are no more rows.
func (s *Statement) Fetch(mode *FetchAs) (any, bool, error) {
	m := s.fetchMode
	if mode != nil {
		m = *mode
	}
	row, ok, err := s.rows().fetch(m, s.fetchOptions)
	if !ok {
		s.complete()
		return nil, false, err
	}
	s.setCurrent(row)
	return row, true, nil
}

// FetchObject is fetchObject($class, $constructorArguments): class nil gives an Object.
func (s *Statement) FetchObject(class ClassBuilder, constructorArgs []any) (any, bool, error) {
	mode, opts := FetchObject, FetchOptions{}
	if class != nil {
		mode, opts = FetchClassObject, FetchOptions{Class: class, ConstructorArgs: constructorArgs}
	}
	row, ok, err := s.rows().fetch(mode, opts)
	if !ok {
		s.complete()
		return nil, false, err
	}
	s.setCurrent(row)
	return row, true, nil
}

// FetchAssoc is fetchAssoc().
func (s *Statement) FetchAssoc() (*phparray.Array, bool, error) {
	m := FetchAssociative
	row, ok, err := s.Fetch(&m)
	r, _ := row.(*phparray.Array)
	return r, ok, err
}

// FetchField is fetchField($index).
func (s *Statement) FetchField(index int) (any, bool, error) {
	v, ok, err := s.rows().fetch(FetchColumn, FetchOptions{Column: index})
	if !ok {
		s.complete()
		return nil, false, err
	}
	s.setCurrent(v)
	return v, true, nil
}

// FetchAll is fetchAll($mode, $columnIndex, $constructorArguments); columnIndex < 0 and a
// nil constructorArgs leave the options as they are.
func (s *Statement) FetchAll(mode *FetchAs, columnIndex int, constructorArgs []any) ([]any, error) {
	m := s.fetchMode
	if mode != nil {
		m = *mode
	}
	if columnIndex >= 0 {
		s.fetchOptions.Column = columnIndex
	}
	if constructorArgs != nil {
		s.fetchOptions.ConstructorArgs = constructorArgs
	}
	// PdoResult::fetchAll() is PDOStatement::fetchAll($mode): rows by position for List
	// and Column.
	out := []any{}
	r := s.rows()
	for {
		v, ok, err := r.fetch(m, s.fetchOptions)
		if err != nil {
			s.complete()
			return nil, err
		}
		if !ok {
			s.complete()
			return out, nil
		}
		out = append(out, v)
	}
}

// FetchCol is fetchCol($index).
func (s *Statement) FetchCol(index int) ([]any, error) {
	m := FetchColumn
	return s.FetchAll(&m, index, nil)
}

// FetchAllAssoc is fetchAllAssoc($key, $fetch): the rows keyed by the key column (a later
// row with the same key wins, in the first row's place). ResultBase converts each
// associative row, so here List and Column see columns that share a name merged.
func (s *Statement) FetchAllAssoc(key string, mode *FetchAs) (*phparray.Array, error) {
	m := s.fetchMode
	if mode != nil {
		m = *mode
	}
	out := phparray.New()
	r := s.rows()
	for {
		row, ok, err := r.fetch(FetchAssociative, FetchOptions{})
		if err != nil || !ok {
			s.complete()
			return out, err
		}
		assoc := row.(*phparray.Array)
		v, err := assocToFetchMode(assoc, m, s.fetchOptions)
		if err != nil {
			s.complete()
			return nil, err
		}
		out.Set(assoc.Value(key), v)
	}
}

// FetchAllKeyed is ResultBase::fetchAllKeyed($keyIndex, $valueIndex): each row read by
// position (FetchAs::List). An index the row does not have reads as NULL (PHP warns
// "Undefined array key"), so a missing key column keys every row "".
func (s *Statement) FetchAllKeyed(keyIndex, valueIndex int) (*phparray.Array, error) {
	out := phparray.New()
	r := s.rows()
	at := func(values []any, i int) any {
		if i < 0 || i >= len(values) {
			return nil
		}
		return values[i]
	}
	for {
		row, ok, err := r.fetch(FetchList, FetchOptions{})
		if err != nil || !ok {
			s.complete()
			return out, err
		}
		values := row.([]any)
		out.Set(at(values, keyIndex), at(values, valueIndex))
	}
}

// RowCount is rowCount(): RowCountException unless the statement was prepared to count.
func (s *Statement) RowCount() (int64, error) {
	if !s.rowCountEnabled {
		return 0, RowCountError("")
	}
	n, _ := s.rows().RowCount()
	return n, nil
}

// Current is current(): the last fetched row.
func (s *Statement) Current() any { return s.current }

// Key is key(): the index of the last fetched row, -1 before the first.
func (s *Statement) Key() int { return s.index }
