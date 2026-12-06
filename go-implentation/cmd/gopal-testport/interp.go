package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/VKCOM/php-parser/pkg/ast"
)

// interp runs the statements of a data provider that only builds data: assignments
// (including $a[] = … and $a['k'] = …), += and .= , ++/--, foreach and for loops over known
// values, yield and return. Values that cannot be evaluated are carried as phpSrc. Any other
// statement makes the provider a hand port.
type interp struct {
	c        *converter
	yields   []kv
	yielded  bool
	next     int64
	result   any
	returned bool
	steps    int
}

var errUnsupported = errors.New("unsupported statement")

const maxSteps = 100000

func (in *interp) run(stmts []ast.Vertex) error {
	for _, s := range stmts {
		if in.returned {
			return nil
		}
		if err := in.stmt(s); err != nil {
			return err
		}
	}
	return nil
}

func (in *interp) body(s ast.Vertex) error {
	if l, ok := s.(*ast.StmtStmtList); ok {
		return in.run(l.Stmts)
	}
	return in.stmt(s)
}

func (in *interp) tick() error {
	in.steps++
	if in.steps > maxSteps {
		return fmt.Errorf("provider runs more than %d steps", maxSteps)
	}
	return nil
}

func (in *interp) stmt(s ast.Vertex) error {
	if err := in.tick(); err != nil {
		return err
	}
	c := in.c
	switch x := s.(type) {
	case *ast.StmtNop:
		return nil
	case *ast.StmtReturn:
		if x.Expr != nil {
			in.result = c.eval(x.Expr)
		}
		in.returned = true
		return nil
	case *ast.StmtForeach:
		coll := c.evalQuiet(x.Expr)
		var entries []kv
		switch v := coll.(type) {
		case olist:
			for i, e := range v {
				entries = append(entries, kv{int64(i), e})
			}
		case omap:
			entries = append(entries, v...)
		default:
			return errUnsupported
		}
		for _, e := range entries {
			if x.Key != nil {
				if err := in.assign(x.Key, e.key); err != nil {
					return err
				}
			}
			if err := in.assign(x.Var, e.val); err != nil {
				return err
			}
			if err := in.body(x.Stmt); err != nil {
				return err
			}
			if in.returned {
				return nil
			}
		}
		return nil
	case *ast.StmtFor:
		for _, e := range x.Init {
			if err := in.expr(e); err != nil {
				return err
			}
		}
		for {
			if err := in.tick(); err != nil {
				return err
			}
			cont := true
			for _, e := range x.Cond {
				b, ok := c.evalQuiet(e).(bool)
				if !ok {
					return errUnsupported
				}
				cont = b // PHP: the last condition decides
			}
			if !cont {
				return nil
			}
			if err := in.body(x.Stmt); err != nil {
				return err
			}
			if in.returned {
				return nil
			}
			for _, e := range x.Loop {
				if err := in.expr(e); err != nil {
					return err
				}
			}
		}
	case *ast.StmtExpression:
		// $obj->setX(…)->setY(…); on a local new object records the calls on it.
		if mc, ok := x.Expr.(*ast.ExprMethodCall); ok {
			root := mc.Var
			for {
				inner, ok := root.(*ast.ExprMethodCall)
				if !ok {
					break
				}
				root = inner.Var
			}
			if v, ok := root.(*ast.ExprVariable); ok {
				if _, isNew := c.evalQuiet(v).(phpNew); isNew {
					if obj, ok := c.evalQuiet(mc).(phpNew); ok {
						return in.assign(v, obj)
					}
				}
			}
			return errUnsupported
		}
		return in.expr(x.Expr)
	case *ast.StmtIf:
		cond, ok := c.evalQuiet(x.Cond).(bool)
		if !ok {
			return errUnsupported
		}
		if cond {
			return in.body(x.Stmt)
		}
		for _, ei := range x.ElseIf {
			e, ok := ei.(*ast.StmtElseIf)
			if !ok {
				return errUnsupported
			}
			cond, ok := c.evalQuiet(e.Cond).(bool)
			if !ok {
				return errUnsupported
			}
			if cond {
				return in.body(e.Stmt)
			}
		}
		if x.Else != nil {
			e, ok := x.Else.(*ast.StmtElse)
			if !ok {
				return errUnsupported
			}
			return in.body(e.Stmt)
		}
		return nil
	}
	return errUnsupported
}

func (in *interp) expr(e ast.Vertex) error {
	c := in.c
	switch x := e.(type) {
	case *ast.ExprAssign:
		return in.assign(x.Var, c.eval(x.Expr))
	case *ast.ExprAssignPlus:
		cur := c.evalQuiet(x.Var)
		add := c.eval(x.Expr)
		if u, ok := arrayUnion(cur, add); ok {
			return in.assign(x.Var, u)
		}
		if v, ok := numOp("+", cur, add); ok {
			return in.assign(x.Var, v)
		}
		return errUnsupported
	case *ast.ExprAssignConcat:
		l, lok := toStr(c.evalQuiet(x.Var))
		r, rok := toStr(c.evalQuiet(x.Expr))
		if !lok || !rok {
			return errUnsupported
		}
		return in.assign(x.Var, l+r)
	case *ast.ExprPostInc:
		return in.incr(x.Var, 1)
	case *ast.ExprPreInc:
		return in.incr(x.Var, 1)
	case *ast.ExprPostDec:
		return in.incr(x.Var, -1)
	case *ast.ExprPreDec:
		return in.incr(x.Var, -1)
	case *ast.ExprYield:
		in.yielded = true
		var key any
		if x.Key != nil {
			k, ok := arrayKey(c.evalQuiet(x.Key))
			if !ok {
				return errUnsupported
			}
			key = k
		} else {
			key = in.next
		}
		if n, ok := key.(int64); ok && n >= in.next {
			in.next = n + 1
		}
		var val any
		if x.Val != nil {
			val = c.eval(x.Val)
		}
		in.yields = append(in.yields, kv{key, val})
		return nil
	}
	return errUnsupported
}

func (in *interp) incr(v ast.Vertex, d int64) error {
	n, ok := in.c.evalQuiet(v).(int64)
	if !ok {
		return errUnsupported
	}
	return in.assign(v, n+d)
}

// assign stores val into a variable or an array element ($a[], $a['k'], $a['k'][] …).
func (in *interp) assign(target ast.Vertex, val any) error {
	c := in.c
	switch t := target.(type) {
	case *ast.ExprVariable:
		c.locals[strings.TrimPrefix(c.text(t), "$")] = val
		return nil
	case *ast.ExprArrayDimFetch:
		cur, ok := c.evalQuietOK(t.Var)
		if !ok {
			cur = olist{} // PHP autovivification of an undefined variable/element
		}
		if cur == nil {
			cur = olist{}
		}
		var key any
		if t.Dim != nil {
			k, ok := arrayKey(c.evalQuiet(t.Dim))
			if !ok {
				return errUnsupported
			}
			key = k
		}
		updated, ok := arraySet(cur, key, val)
		if !ok {
			return errUnsupported
		}
		return in.assign(t.Var, updated)
	}
	return errUnsupported
}

// evalQuietOK evaluates n and reports whether it resolved (a variable that is not set does
// not).
func (c *converter) evalQuietOK(n ast.Vertex) (any, bool) {
	before := c.unknowns
	v := c.eval(n)
	ok := c.unknowns == before
	c.unknowns = before
	if _, isSrc := v.(phpSrc); isSrc {
		return v, false
	}
	return v, ok
}

// arrayKey normalises a PHP array key.
func arrayKey(k any) (any, bool) {
	switch kk := k.(type) {
	case int64:
		return kk, true
	case string:
		if n, err := strconv.ParseInt(kk, 10, 64); err == nil && strconv.FormatInt(n, 10) == kk {
			return n, true
		}
		return kk, true
	case bool:
		if kk {
			return int64(1), true
		}
		return int64(0), true
	case nil:
		return "", true
	case float64:
		return int64(kk), true
	}
	return nil, false
}

func toEntries(arr any) ([]kv, bool) {
	switch v := arr.(type) {
	case olist:
		out := make([]kv, len(v))
		for i, e := range v {
			out[i] = kv{int64(i), e}
		}
		return out, true
	case omap:
		return append([]kv(nil), v...), true
	}
	return nil, false
}

func fromEntries(entries []kv) any {
	for i, e := range entries {
		if n, ok := e.key.(int64); !ok || n != int64(i) {
			return omap(entries)
		}
	}
	l := make(olist, len(entries))
	for i, e := range entries {
		l[i] = e.val
	}
	return l
}

// arraySet is $arr[$key] = $val (key nil means append) on a copy, PHP semantics.
func arraySet(arr, key, val any) (any, bool) {
	entries, ok := toEntries(arr)
	if !ok {
		return nil, false
	}
	if key == nil {
		next := int64(0)
		has := false
		for _, e := range entries {
			if n, isInt := e.key.(int64); isInt && (!has || n >= next) {
				next, has = n+1, true
			}
		}
		key = next
	}
	for i, e := range entries {
		if e.key == key {
			entries[i].val = val
			return fromEntries(entries), true
		}
	}
	return fromEntries(append(entries, kv{key, val})), true
}

// arrayUnion is PHP's $a + $b on arrays.
func arrayUnion(a, b any) (any, bool) {
	ae, ok1 := toEntries(a)
	be, ok2 := toEntries(b)
	if !ok1 || !ok2 {
		return nil, false
	}
	have := map[any]bool{}
	for _, e := range ae {
		have[e.key] = true
	}
	for _, e := range be {
		if !have[e.key] {
			ae = append(ae, e)
		}
	}
	return fromEntries(ae), true
}
