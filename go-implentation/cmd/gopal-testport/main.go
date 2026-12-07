// Command gopal-testport turns a Drupal PHPUnit test class into a Go test skeleton (doc 12 §4.1).
//
//	gopal-testport -out component/utility/html -pkg html_test [-db ../project-memory.db] <Test.php>…
//
// For each PHP class it writes two files in -out:
//
//   - <name>_drupal_gen_test.go: generated, always overwritten. One TestXxx per class with
//     one subtest per PHP test method (named exactly like the PHP method) and one sub-subtest
//     per data set (named like PHPUnit names it). Literal data providers become []testkit.Case
//     tables; values the tool cannot evaluate statically are kept as testkit.PHP{Source}.
//   - <name>_drupal_test.go: hand-maintained bodies. The tool only creates it, or appends stubs
//     for methods that have no function yet. It never changes existing code. Each stub carries
//     the PHP source and fails with testkit.TODO until it is translated.
//
// With -db (and -root, so paths match drupal_tests.path), classes triaged as disposition
// 'skip' or 'replace' are not generated, and the others get go_test set and status 'ported_failing'
// (unless already further along).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/VKCOM/php-parser/pkg/ast"
	"github.com/VKCOM/php-parser/pkg/conf"
	"github.com/VKCOM/php-parser/pkg/errors"
	"github.com/VKCOM/php-parser/pkg/parser"
	"github.com/VKCOM/php-parser/pkg/version"
)

const testkitImport = "github.com/Rational-Boxes/GoPal/go-implentation/testkit"

type method struct {
	name     string
	params   []string // parameter names without $
	defaults map[string]bool
	provider string
	text     string // PHP source of the whole method
	body     string // PHP source of the body only
	isTest   bool
	// depends are the tests this one depends on (#[Depends('x')], @depends x): PHPUnit runs
	// them first, passes their return values as extra arguments, and skips this test when one
	// failed. produces marks a test that another depends on: its port returns a value.
	depends  []string
	produces bool
	// declaring is the short name of the class that declares the method. Inherited methods are
	// ported once per declaring class; bodies get the concrete class from testkit.Class(t).
	declaring string
}

type class struct {
	fqcn, short, extends, file string
	abstract                   bool
	groups                     []string
	methods                    map[string]*method
	order                      []string
	setUp                      *method
}

func main() {
	out := flag.String("out", "", "output package directory")
	pkg := flag.String("pkg", "", "Go package name (usually <name>_test)")
	db := flag.String("db", "", "project-memory.db to update (optional)")
	root := flag.String("root", "", "Drupal root, to record source paths relative to it")
	flag.Parse()
	if *out == "" || *pkg == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: gopal-testport -out DIR -pkg NAME [-db FILE] [-root DRUPAL] Test.php…")
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fatal(err)
	}
	importPath := goImportPath(*out)
	drupalRoot = *root
	for _, f := range flag.Args() {
		c, conv, err := parseClass(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v (port this class by hand)\n", f, err)
			continue
		}
		if *db != "" && *root != "" {
			if r, err := filepath.Rel(*root, f); err == nil {
				q := fmt.Sprintf("SELECT disposition || '|' || COALESCE(notes,'') FROM drupal_tests WHERE path=%s;", sqlQuote(filepath.ToSlash(r)))
				if outb, err := exec.Command("sqlite3", *db, q).Output(); err == nil {
					if d, why, _ := strings.Cut(strings.TrimSpace(string(outb)), "|"); d == "skip" || d == "replace" {
						fmt.Printf("%-40s triaged %s (%s): not generated\n", filepath.Base(f), d, why)
						continue
					}
				}
			}
		}
		if c.abstract {
			fmt.Printf("%-40s abstract: its tests run through the concrete subclasses\n", c.short)
			continue
		}
		if *root != "" {
			mergeParents(c, *root)
		}
		rel := f
		if *root != "" {
			if r, err := filepath.Rel(*root, f); err == nil {
				rel = r
			}
		}
		c.file = filepath.ToSlash(rel)
		if err := resolveDepends(c); err != nil {
			fatal(err)
		}
		base := snake(strings.TrimSuffix(c.short, "Test"))
		gen, stats := generate(c, conv, *pkg)
		if bytes.Contains(gen, []byte("math.Inf(")) || bytes.Contains(gen, []byte("math.NaN(")) {
			gen = bytes.Replace(gen, []byte("import (\n\t\"testing\""), []byte("import (\n\t\"math\"\n\t\"testing\""), 1)
		}
		writeGo(filepath.Join(*out, base+"_drupal_gen_test.go"), gen)
		added := appendStubs(*out, c, *pkg, gen)
		fmt.Printf("%-40s tests=%d providers=%d (%d with PHP values, %d by hand) stubs+%d\n",
			c.short, stats.tests, stats.providers, stats.partial, stats.manual, added)
		if *db != "" {
			goTest := importPath + ".Test" + c.short
			sql := fmt.Sprintf(`UPDATE drupal_tests SET go_test=%s, status=CASE WHEN status IN ('passing','skipped') THEN status ELSE 'ported_failing' END WHERE path=%s;`,
				sqlQuote(goTest), sqlQuote(c.file))
			if outb, err := exec.Command("sqlite3", *db, sql).CombinedOutput(); err != nil {
				fmt.Fprintf(os.Stderr, "db update failed: %v %s\n", err, outb)
			}
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func sqlQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// goImportPath finds the module root above dir and returns dir's import path.
func goImportPath(dir string) string {
	abs, _ := filepath.Abs(dir)
	for d := abs; d != "/" && d != "."; d = filepath.Dir(d) {
		if b, err := os.ReadFile(filepath.Join(d, "go.mod")); err == nil {
			m := regexp.MustCompile(`(?m)^module\s+(\S+)`).FindSubmatch(b)
			if m != nil {
				rel, _ := filepath.Rel(d, abs)
				return string(m[1]) + "/" + filepath.ToSlash(rel)
			}
		}
	}
	return dir
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 && (s[i-1] < 'A' || s[i-1] > 'Z' || (i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z')) {
				b.WriteByte('_')
			}
			b.WriteRune(r + 32)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var (
	reDocProvider = regexp.MustCompile(`@dataProvider\s+(\w+)`)
	reDocDepends  = regexp.MustCompile(`@depends\s+(\w+)`)
	reDocGroup    = regexp.MustCompile(`@group\s+(\S+)`)
)

var drupalRoot string // set from -root; enables class-constant lookup

func parseClass(path string) (*class, *converter, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return parseClassSource(src)
}

// parseClassSource parses the first class of a PHP file.
func parseClassSource(src []byte) (*class, *converter, error) {
	var perrs []*errors.Error
	root, err := parser.Parse(src, conf.Config{
		Version:          &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(e *errors.Error) { perrs = append(perrs, e) },
	})
	if err != nil {
		return nil, nil, err
	}
	if len(perrs) > 0 {
		return nil, nil, fmt.Errorf("PHP parse error (syntax newer than PHP 8.1?): %v", perrs[0])
	}
	conv := &converter{src: src, uses: map[string]string{}, root: drupalRoot}
	c := &class{methods: map[string]*method{}}
	conv.methods = c.methods
	var ns string
	var walk func(stmts []ast.Vertex)
	walk = func(stmts []ast.Vertex) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *ast.StmtNamespace:
				if x.Name != nil {
					ns = conv.text(x.Name)
					conv.ns = ns
				}
				walk(x.Stmts)
			case *ast.StmtUseList:
				for _, u := range x.Uses {
					if su, ok := u.(*ast.StmtUse); ok {
						full := strings.TrimPrefix(conv.text(su.Use), `\`)
						alias := full[strings.LastIndex(full, `\`)+1:]
						if su.Alias != nil {
							alias = conv.text(su.Alias)
						}
						conv.uses[alias] = full
					}
				}
			case *ast.StmtClass:
				if c.short != "" || x.Name == nil {
					continue // only the first (main) class of the file
				}
				c.short = conv.text(x.Name)
				c.abstract = strings.Contains(" "+strings.ToLower(conv.textAll(x.Modifiers))+" ", " abstract ")
				c.fqcn = strings.TrimPrefix(ns+`\`+c.short, `\`)
				conv.self = c.fqcn
				if x.Extends != nil {
					c.extends = conv.fqcn(conv.text(x.Extends))
				}
				c.groups = attrArgs(conv, x.AttrGroups, "Group")
				for _, g := range reDocGroup.FindAllStringSubmatch(docBefore(src, x.Position.StartPos), -1) {
					c.groups = append(c.groups, g[1])
				}
				for _, st := range x.Stmts {
					m, ok := st.(*ast.StmtClassMethod)
					if !ok {
						continue
					}
					c.addMethod(conv, src, m)
				}
			}
		}
	}
	walk(root.(*ast.Root).Stmts)
	if c.short == "" {
		return nil, nil, fmt.Errorf("no class found")
	}
	return c, conv, nil
}

func (c *class) addMethod(conv *converter, src []byte, m *ast.StmtClassMethod) {
	name := conv.text(m.Name)
	doc := docBefore(src, m.Position.StartPos)
	me := &method{name: name, defaults: map[string]bool{}, text: conv.text(m), declaring: c.short}
	if sl, ok := m.Stmt.(*ast.StmtStmtList); ok && sl.Position != nil {
		me.body = strings.TrimSpace(string(src[sl.Position.StartPos+1 : sl.Position.EndPos-1]))
	}
	for _, p := range m.Params {
		if pp, ok := p.(*ast.Parameter); ok {
			pn := strings.TrimPrefix(conv.text(pp.Var), "$")
			me.params = append(me.params, pn)
			if pp.DefaultValue != nil {
				me.defaults[pn] = true
			}
		}
	}
	if p := attrArgs(conv, m.AttrGroups, "DataProvider"); len(p) > 0 {
		me.provider = p[0]
	} else if mm := reDocProvider.FindStringSubmatch(doc); mm != nil {
		me.provider = mm[1]
	}
	for _, attr := range []string{"Depends", "DependsUsingDeepClone", "DependsUsingShallowClone"} {
		me.depends = append(me.depends, attrArgs(conv, m.AttrGroups, attr)...)
	}
	for _, mm := range reDocDepends.FindAllStringSubmatch(doc, -1) {
		me.depends = append(me.depends, mm[1])
	}
	public := strings.Contains(" "+strings.ToLower(conv.textAll(m.Modifiers))+" ", " public ")
	me.isTest = public && (strings.HasPrefix(name, "test") || hasAttr(conv, m.AttrGroups, "Test") || strings.Contains(doc, "@test"))
	c.methods[name] = me
	c.order = append(c.order, name)
	if name == "setUp" {
		c.setUp = me
	}
}

func (c *converter) textAll(vs []ast.Vertex) string {
	var parts []string
	for _, v := range vs {
		parts = append(parts, c.text(v))
	}
	return strings.Join(parts, " ")
}

// docBefore returns the /** … */ comment that ends right before pos (attributes may sit in between).
func docBefore(src []byte, pos int) string {
	s := string(src[:pos])
	end := strings.LastIndex(s, "*/")
	if end < 0 {
		return ""
	}
	between := strings.TrimSpace(s[end+2:])
	// allow attribute lines and modifiers between the docblock and the declaration
	for _, line := range strings.Split(between, "\n") {
		l := strings.TrimSpace(line)
		if l != "" && !strings.HasPrefix(l, "#[") && !regexp.MustCompile(`^(final|abstract|public|protected|private|static|readonly|\s)*$`).MatchString(l) {
			return ""
		}
	}
	start := strings.LastIndex(s[:end], "/**")
	if start < 0 {
		return ""
	}
	return s[start : end+2]
}

func attrArgs(conv *converter, groups []ast.Vertex, name string) []string {
	var out []string
	for _, g := range groups {
		ag, ok := g.(*ast.AttributeGroup)
		if !ok {
			continue
		}
		for _, a := range ag.Attrs {
			at, ok := a.(*ast.Attribute)
			if !ok {
				continue
			}
			n := conv.text(at.Name)
			if n != name && !strings.HasSuffix(n, `\`+name) {
				continue
			}
			for _, arg := range at.Args {
				if ar, ok := arg.(*ast.Argument); ok {
					if s, ok := conv.stringOf(ar.Expr); ok {
						out = append(out, s)
					}
				}
			}
		}
	}
	return out
}

func hasAttr(conv *converter, groups []ast.Vertex, name string) bool {
	for _, g := range groups {
		if ag, ok := g.(*ast.AttributeGroup); ok {
			for _, a := range ag.Attrs {
				if at, ok := a.(*ast.Attribute); ok {
					n := conv.text(at.Name)
					if n == name || strings.HasSuffix(n, `\`+name) {
						return true
					}
				}
			}
		}
	}
	return false
}

// ---------------------------------------------------------------- providers

type dataSet struct{ name, args string }

// convertProvider runs a provider method with the statement interpreter. ok=false means it
// must be written by hand. partial means some values are kept as PHP source.
func convertProvider(conv *converter, m *method, target *method, src []byte, node *ast.StmtClassMethod) (sets []dataSet, partial bool, ok bool) {
	sl, isList := node.Stmt.(*ast.StmtStmtList)
	if !isList {
		return nil, false, false
	}
	conv.locals = map[string]any{}
	in := &interp{c: conv}
	if err := in.run(sl.Stmts); err != nil {
		return nil, false, false
	}
	var result any
	switch {
	case in.yielded && !in.returned:
		result = omap(in.yields)
	case in.returned:
		result = in.result
	default:
		return nil, false, false
	}
	entries, isArray := toEntries(result)
	if !isArray {
		return nil, false, false
	}
	for _, e := range entries {
		var name string
		if n, isInt := e.key.(int64); isInt {
			name = fmt.Sprintf("#%d", n)
		} else {
			name, _ = toStr(e.key)
		}
		args, argsOK := dataSetArgs(target, e.val)
		if !argsOK {
			return nil, false, false
		}
		if !known(e.val) {
			partial = true
		}
		sets = append(sets, dataSet{name, args})
	}
	return sets, partial, true
}

// dataSetArgs renders one data set (a PHP array) as testkit.Args, mapping string keys to
// parameter names as PHP's named-argument spread does.
func dataSetArgs(target *method, v any) (string, bool) {
	entries, ok := toEntries(v)
	if !ok {
		return "", false
	}
	var pos []string
	named := map[string]string{}
	for _, e := range entries {
		if k, isStr := e.key.(string); isStr {
			named[k] = render(e.val)
			continue
		}
		pos = append(pos, render(e.val))
	}
	if len(named) > 0 {
		if target == nil {
			return "", false
		}
		for _, p := range target.params[min(len(pos), len(target.params)):] {
			val, has := named[p]
			if !has {
				if target.defaults[p] {
					break
				}
				return "", false
			}
			pos = append(pos, val)
		}
	}
	return "testkit.Args{" + strings.Join(pos, ", ") + "}", true
}

// ---------------------------------------------------------------- output

type stats struct{ tests, providers, partial, manual int }

// call returns the Go call for a ported method: Declaring_name(t[, c.Args][, dep…]).
func call(c *class, m *method, withArgs bool) string {
	args := "t"
	if withArgs {
		args += ", c.Args"
	}
	for i := range m.depends {
		args += fmt.Sprintf(", dep%d", i)
	}
	return fmt.Sprintf("%s_%s(%s)", m.declaring, m.name, args)
}

// resolveDepends marks producers and orders tests so that each runs after the tests it
// depends on (PHPUnit resolves dependencies the same way). Unknown dependencies are an error.
func resolveDepends(c *class) error {
	for _, name := range c.order {
		m := c.methods[name]
		for _, d := range m.depends {
			p, ok := c.methods[d]
			if !ok || !p.isTest {
				return fmt.Errorf("%s: %s depends on %s, which is not a test of this class", c.file, name, d)
			}
			p.produces = true
		}
	}
	done := map[string]bool{}
	var order []string
	var visit func(name string, path []string) error
	visit = func(name string, path []string) error {
		if done[name] {
			return nil
		}
		for _, p := range path {
			if p == name {
				return fmt.Errorf("%s: dependency cycle through %s", c.file, name)
			}
		}
		for _, d := range c.methods[name].depends {
			if err := visit(d, append(path, name)); err != nil {
				return err
			}
		}
		done[name] = true
		order = append(order, name)
		return nil
	}
	for _, name := range c.order {
		if err := visit(name, nil); err != nil {
			return err
		}
	}
	c.order = order
	return nil
}

// runBody is a subtest body: dependencies (skipping when one did not pass), setUp, the call,
// and recording a producer's result.
func runBody(c *class, m *method, setUp string, withArgs bool) string {
	var b strings.Builder
	for i, d := range m.depends {
		fmt.Fprintf(&b, "dep%d, ok := results[%q]\nif !ok {\n\tt.Skip(\"depends on %s, which did not pass\")\n}\n", i, d, d)
	}
	b.WriteString(setUp)
	if m.produces {
		fmt.Fprintf(&b, "r := %s\nif !t.Failed() {\n\tresults[%q] = r\n}\n", call(c, m, withArgs), m.name)
	} else {
		b.WriteString(call(c, m, withArgs) + "\n")
	}
	return b.String()
}

func providerFunc(c *class, p string) string { return c.short + "_" + p }

func manualProviderFunc(c *class, p string) string {
	if pm := c.methods[p]; pm != nil {
		return pm.declaring + "_" + p + "_manual"
	}
	return c.short + "_" + p + "_manual"
}

func generate(c *class, conv *converter, pkg string) ([]byte, stats) {
	var st stats
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by gopal-testport from Drupal 11.4.14 %s. DO NOT EDIT.\n\n", c.file)
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"testing\"\n\n\t%q\n)\n\n", pkg, testkitImport)
	fmt.Fprintf(&b, "var _ = testkit.Case{}\n\n")
	groups := ""
	if len(c.groups) > 0 {
		groups = " (groups: " + strings.Join(c.groups, ", ") + ")"
	}
	fmt.Fprintf(&b, "// Test%s is %s%s, extends %s.\nfunc Test%s(t *testing.T) {\n", c.short, c.fqcn, groups, c.extends, c.short)
	setUp := ""
	if fn, ok := harnessSetUp[setUpDeclaring(c)]; ok {
		setUp = fn + "(t)\n"
	} else if c.setUp != nil && !trivialSetUp(c.setUp) {
		setUp = call(c, c.setUp, false) + "\n"
	}
	var providers []string
	hasDepends := false
	for _, name := range c.order {
		if c.methods[name].produces {
			hasDepends = true
		}
	}
	if hasDepends {
		b.WriteString("\t// results holds what tests other tests depend on return (#[Depends]).\n\tresults := map[string]any{}\n")
	}
	for _, name := range c.order {
		m := c.methods[name]
		if !m.isTest {
			continue
		}
		st.tests++
		if m.provider == "" {
			fmt.Fprintf(&b, "\tt.Run(%q, func(t *testing.T) {\n%s})\n", name, runBody(c, m, setUp, false))
			continue
		}
		// #[Depends] with a data provider: as in PHPUnit, the test runs (every data set) only
		// when the tests it depends on passed, and the result of a test with a data provider
		// cannot be injected, so it passes nil. A producer counts as passed when every data
		// set passed.
		deps := ""
		for i, d := range m.depends {
			deps += fmt.Sprintf("\t\tdep%d, ok := results[%q]\n\t\tif !ok {\n\t\t\tt.Skip(\"depends on %s, which did not pass\")\n\t\t}\n", i, d, d)
		}
		fmt.Fprintf(&b, "\tt.Run(%q, func(t *testing.T) {\n%s\t\tcases := %s()\n", name, deps, providerFunc(c, m.provider))
		fmt.Fprintf(&b, "\t\tif cases == nil {\n\t\t\tt.Fatal(\"data provider %s() is not translated yet\")\n\t\t}\n", m.provider)
		body := call(c, m, true)
		if m.produces {
			body = "_ = " + body
		}
		fmt.Fprintf(&b, "\t\tfor _, c := range cases {\n\t\t\tt.Run(c.Name, func(t *testing.T) {\n%s%s\n})\n\t\t}\n", setUp, body)
		if m.produces {
			fmt.Fprintf(&b, "\t\tif !t.Failed() {\n\t\t\tresults[%q] = nil\n\t\t}\n", m.name)
		}
		b.WriteString("\t})\n")
		providers = append(providers, m.provider)
	}
	if st.tests == 0 {
		// Never let a class pass vacuously.
		b.WriteString("\tt.Fatal(\"gopal-testport: no test methods found (inherited from a class outside the Drupal tree?)\")\n")
	}
	b.WriteString("}\n")
	seen := map[string]bool{}
	sort.Strings(providers)
	for _, p := range providers {
		if seen[p] {
			continue
		}
		seen[p] = true
		st.providers++
		pm := c.methods[p]
		var target *method
		for _, name := range c.order {
			if c.methods[name].provider == p {
				target = c.methods[name]
				break
			}
		}
		manual := func(why string) {
			st.manual++
			fmt.Fprintf(&b, "\n// %s is %s(). %s, so it is ported by hand\n// in %s.\n", providerFunc(c, p), p, why, manualProviderFunc(c, p))
			fmt.Fprintf(&b, "func %s() []testkit.Case { return %s() }\n", providerFunc(c, p), manualProviderFunc(c, p))
		}
		if pm == nil {
			manual("It is declared outside the Drupal tree or in another class")
			continue
		}
		node, nconv := methodNode(conv, pm)
		sets, partial, ok := convertProvider(nconv, pm, target, nconv.src, node)
		if !ok {
			manual("It is not a plain literal")
			continue
		}
		if partial {
			st.partial++
		}
		fmt.Fprintf(&b, "\n// %s is %s::%s().\nfunc %s() []testkit.Case {\n\treturn []testkit.Case{\n", providerFunc(c, p), pm.declaring, p, providerFunc(c, p))
		for _, s := range sets {
			fmt.Fprintf(&b, "\t\t{Name: %s, Args: %s},\n", strconv.Quote(s.name), s.args)
		}
		b.WriteString("\t}\n}\n")
	}
	return b.Bytes(), st
}

// methodNode re-parses one method on its own, with a converter over that source.
func methodNode(conv *converter, m *method) (*ast.StmtClassMethod, *converter) {
	src := []byte("<?php class X {\n" + m.text + "\n}")
	nc := &converter{src: src, uses: conv.uses, ns: conv.ns, self: conv.self, root: conv.root, methods: conv.methods, depth: conv.depth}
	root, err := parser.Parse(src, conf.Config{Version: &version.Version{Major: 8, Minor: 1}})
	if err != nil {
		return &ast.StmtClassMethod{}, nc
	}
	for _, s := range root.(*ast.Root).Stmts {
		if cl, ok := s.(*ast.StmtClass); ok {
			for _, st := range cl.Stmts {
				if cm, ok := st.(*ast.StmtClassMethod); ok {
					return cm, nc
				}
			}
		}
	}
	return &ast.StmtClassMethod{}, nc
}

func trivialSetUp(m *method) bool {
	body := strings.TrimSpace(m.body)
	return body == "" || body == "parent::setUp();"
}

// harnessSetUp maps the setUp() of a PHPUnit base class that testkit provides to the testkit
// function that stands in for it. A test class that inherits that setUp() unchanged calls the
// function instead of getting a per-package hand stub; a class with its own setUp() ports the
// parent::setUp() call by hand.
var harnessSetUp = map[string]string{
	"UnitTestCase": "testkit.UnitTestCaseSetUp",
}

// setUpDeclaring is the class that declares the setUp() c runs ("" for none).
func setUpDeclaring(c *class) string {
	if c.setUp == nil {
		return ""
	}
	return c.setUp.declaring
}

// mergeParents adds the test methods, providers and setUp that c inherits from base classes
// in the Drupal tree. A method declared lower in the hierarchy wins, as in PHP.
func mergeParents(c *class, root string) {
	parent := c.extends
	for depth := 0; parent != "" && depth < 10; depth++ {
		file := classFile(root, parent)
		if file == "" {
			return
		}
		p, _, err := parseClass(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: parent %s: %v\n", c.short, parent, err)
			return
		}
		for _, name := range p.order {
			if _, own := c.methods[name]; own {
				continue
			}
			c.methods[name] = p.methods[name]
			c.order = append(c.order, name)
		}
		if c.setUp == nil && p.setUp != nil {
			c.setUp = p.setUp
		}
		parent = p.extends
	}
}

// classFile maps a Drupal test class to its file (PSR-4 as in core/composer.json and the
// test autoloader).
func classFile(root, fqcn string) string {
	parts := strings.Split(strings.TrimPrefix(fqcn, `\`), `\`)
	if len(parts) < 3 || parts[0] != "Drupal" {
		return ""
	}
	var cands []string
	switch parts[1] {
	case "Tests":
		cands = append(cands, filepath.Join(root, "core/tests/Drupal/Tests", strings.Join(parts[2:], "/")+".php"))
		if len(parts) > 3 {
			sub := strings.Join(parts[3:], "/") + ".php"
			for _, kind := range []string{"modules", "themes", "profiles"} {
				cands = append(cands, filepath.Join(root, "core", kind, parts[2], "tests/src", sub))
			}
		}
	case "KernelTests", "FunctionalTests", "FunctionalJavascriptTests", "BuildTests", "TestTools", "TestSite":
		cands = append(cands, filepath.Join(root, "core/tests/Drupal", parts[1], strings.Join(parts[2:], "/")+".php"))
	}
	for _, f := range cands {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return ""
}

var reFunc = regexp.MustCompile(`(?m)^func (\w+)\(`)

// appendStubs creates or extends the hand files with stubs for functions that do not exist
// yet in any hand file of the package. Inherited methods go to the declaring class's file.
func appendStubs(dir string, c *class, pkg string, gen []byte) int {
	have := map[string]bool{}
	hand, _ := filepath.Glob(filepath.Join(dir, "*_drupal_test.go"))
	for _, f := range hand {
		b, _ := os.ReadFile(f)
		for _, m := range reFunc.FindAllSubmatch(b, -1) {
			have[string(m[1])] = true
		}
	}
	bufs := map[string]*bytes.Buffer{}
	var order []string
	buf := func(declaring string) *bytes.Buffer {
		path := filepath.Join(dir, snake(strings.TrimSuffix(declaring, "Test"))+"_drupal_test.go")
		if b, ok := bufs[path]; ok {
			return b
		}
		b := &bytes.Buffer{}
		if _, err := os.Stat(path); err != nil {
			src := c.file
			if declaring != c.short {
				src = "the base class " + declaring + " (inherited by " + c.file + ")"
			}
			fmt.Fprintf(b, "// Ported from Drupal 11.4.14 %s.\n// Bodies are translated by hand from the PHP shown above each function; gopal-testport\n// only appends stubs here and never edits existing code.\n\n", src)
			fmt.Fprintf(b, "package %s\n\nimport (\n\t\"testing\"\n\n\t%q\n)\n", pkg, testkitImport)
		}
		bufs[path] = b
		order = append(order, path)
		return b
	}
	added := 0
	stub := func(m *method, withArgs bool) {
		fn := m.declaring + "_" + m.name
		if have[fn] {
			return
		}
		have[fn] = true
		sig := "(t *testing.T"
		if withArgs {
			sig += ", a testkit.Args"
		}
		for _, d := range m.depends {
			sig += ", " + d + " any" // the return value of the test it depends on
		}
		sig += ")"
		body := "\ttestkit.TODO(t)\n"
		if m.produces {
			sig += " any"
			body += "\treturn nil\n"
		}
		added++
		fmt.Fprintf(buf(m.declaring), "\n// %s ports:\n//\n%s\nfunc %s%s {\n%s}\n", fn, commentPHP(m.text), fn, sig, body)
	}
	if _, harness := harnessSetUp[setUpDeclaring(c)]; !harness && c.setUp != nil && !trivialSetUp(c.setUp) {
		stub(c.setUp, false)
	}
	for _, name := range c.order {
		if m := c.methods[name]; m.isTest {
			stub(m, m.provider != "")
		}
	}
	for _, m := range regexp.MustCompile(`return (\w+_manual)\(\)`).FindAllSubmatch(gen, -1) {
		fn := string(m[1])
		if have[fn] {
			continue
		}
		have[fn] = true
		declaring, rest, _ := strings.Cut(fn, "_")
		pname := strings.TrimSuffix(rest, "_manual")
		php := ""
		if pm := c.methods[pname]; pm != nil {
			php = pm.text
		}
		added++
		fmt.Fprintf(buf(declaring), "\n// %s ports the data provider:\n//\n%s\nfunc %s() []testkit.Case {\n\treturn nil // not translated yet: the test fails until this returns cases\n}\n", fn, commentPHP(php), fn)
	}
	for _, path := range order {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fatal(err)
		}
		f.Write(bufs[path].Bytes())
		f.Close()
		if src, err := os.ReadFile(path); err == nil {
			if !bytes.Contains(src, []byte("*testing.T")) && !bytes.Contains(src, []byte("testing.TB")) {
				src = append(src, "\nvar _ testing.TB // keeps the import while this file holds only providers\n"...)
			}
			if formatted, err := format.Source(src); err == nil {
				os.WriteFile(path, formatted, 0o644)
			}
		}
	}
	return added
}

func commentPHP(php string) string {
	lines := strings.Split(strings.TrimRight(dedent(php), "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight("//\t"+l, " \t")
	}
	return strings.Join(lines, "\n")
}

func dedent(s string) string {
	lines := strings.Split(s, "\n")
	min := -1
	for _, l := range lines[1:] {
		if strings.TrimSpace(l) == "" {
			continue
		}
		n := len(l) - len(strings.TrimLeft(l, " "))
		if min < 0 || n < min {
			min = n
		}
	}
	for i := 1; i < len(lines); i++ {
		if len(lines[i]) >= min && min > 0 {
			lines[i] = lines[i][min:]
		}
	}
	return strings.Join(lines, "\n")
}

func writeGo(path string, src []byte) {
	formatted, err := format.Source(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: generated code does not gofmt (%v); writing unformatted\n", path, err)
		formatted = src
	}
	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		fatal(err)
	}
}
