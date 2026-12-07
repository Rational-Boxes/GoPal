package asset_test

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// drupalRoot is the Drupal root the asset fixtures are read from: testdata holds copies of
// the files under core/tests/Drupal/Tests/Core/Asset that the tests read, at the same
// paths, as drupal-latest/ is not in CI.
var drupalRoot fs.FS = os.DirFS("testdata")

// assetTestDir is __DIR__ of the Core/Asset test classes, relative to the Drupal root.
const assetTestDir = "core/tests/Drupal/Tests/Core/Asset"

// fileGetContents is file_get_contents() of a path relative to the Drupal root.
func fileGetContents(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(drupalRoot, name)
	must(t, err)
	return string(data)
}

// phpExprToken splits the provider expressions gopal-testport kept as PHP source.
var phpExprToken = regexp.MustCompile(`\s*('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"|\$[a-z_]+|[a-z_]+\(|[(),.])`)

// evalProviderExpr evaluates the PHP a provider kept as source: string literals, the
// variables in vars, '.', str_replace() and file_get_contents() (relative to the Drupal
// root, as the variables are).
func evalProviderExpr(t *testing.T, v any, vars map[string]string) string {
	t.Helper()
	p, ok := v.(testkit.PHP)
	if !ok {
		return testkit.ToStr(v)
	}
	var tokens []string
	for rest := p.Source; strings.TrimSpace(rest) != ""; {
		m := phpExprToken.FindStringSubmatchIndex(rest)
		if m == nil || m[0] != 0 {
			t.Fatalf("cannot evaluate %s", p.Source)
		}
		tokens = append(tokens, rest[m[2]:m[3]])
		rest = rest[m[1]:]
	}
	var expr func() string
	next := func() string {
		if len(tokens) == 0 {
			t.Fatalf("cannot evaluate %s", p.Source)
		}
		tok := tokens[0]
		tokens = tokens[1:]
		return tok
	}
	call := func() []string {
		var args []string
		for {
			args = append(args, expr())
			if next() == ")" {
				return args
			}
		}
	}
	operand := func() string {
		tok := next()
		switch {
		case tok[0] == '\'':
			return strings.NewReplacer(`\'`, `'`, `\\`, `\`).Replace(tok[1 : len(tok)-1])
		case tok[0] == '"':
			return strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\n`, "\n").Replace(tok[1 : len(tok)-1])
		case tok[0] == '$':
			return vars[tok]
		case tok == "file_get_contents(":
			return fileGetContents(t, call()[0])
		case tok == "str_replace(":
			a := call()
			return strings.ReplaceAll(a[2], a[0], a[1])
		}
		t.Fatalf("cannot evaluate %q in %s", tok, p.Source)
		return ""
	}
	expr = func() string {
		s := operand()
		for len(tokens) > 0 && tokens[0] == "." {
			tokens = tokens[1:]
			s += operand()
		}
		return s
	}
	return expr()
}
