package main

import (
	"testing"

	"github.com/VKCOM/php-parser/pkg/ast"
	"github.com/VKCOM/php-parser/pkg/conf"
	"github.com/VKCOM/php-parser/pkg/parser"
	"github.com/VKCOM/php-parser/pkg/version"
)

func evalPHP(t *testing.T, expr string) string {
	t.Helper()
	src := []byte("<?php\n$x = " + expr + ";\n")
	root, err := parser.Parse(src, conf.Config{Version: &version.Version{Major: 8, Minor: 1}})
	if err != nil {
		t.Fatal(err)
	}
	st := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprAssign)
	c := &converter{src: src, uses: map[string]string{}, locals: map[string]any{"known": "K"}}
	return c.value(st.Expr)
}

func TestEval(t *testing.T) {
	for _, tc := range []struct{ php, want string }{
		{`'a\'b\\c\n'`, `"a'b\\c\\n"`},
		{`"tab\there\x41\101\u{1F680}"`, `"tab\there` + "AA🚀" + `"`},
		{`chr(0x97) . chr(65)`, `"\x97A"`},
		{`-5`, `int64(-5)`},
		{`017`, `int64(15)`},
		{`1_000`, `int64(1000)`},
		{`1.5e3`, `float64(1500)`},
		{`(float) pow(1024, 2)`, `float64(1.048576e+06)`},
		{`pow(1024, 7)`, `float64(1.1805916207174113e+21)`},
		{`PHP_INT_MAX + 1`, `float64(9.223372036854776e+18)`},
		{`TRUE`, `true`},
		{`NULL`, `nil`},
		{`[1, 2]`, `testkit.List{int64(1), int64(2)}`},
		{`['1' => 'a', 0 => 'b']`, `testkit.Map{{Key: int64(1), Value: "a"}, {Key: int64(0), Value: "b"}}`},
		{`[0 => 'a', 1 => 'b']`, `testkit.List{"a", "b"}`},
		{`['k' => 1, 'k' => 2]`, `testkit.Map{{Key: "k", Value: int64(2)}}`},
		{`[$known, $unknown]`, `testkit.List{"K", testkit.PHP{Source: "$unknown"}}`},
		{`str_repeat('ab', 3)`, `"ababab"`},
		{`implode(',', ['a', 'b'])`, `"a,b"`},
		{`sprintf('%s-%d%%', 'x', 5)`, `"x-5%"`},
		{`strtoupper('aé')`, `"A` + "é" + `"`},
		{"<<<EOF\n  line 1\n    line \"2\"\\t\n  EOF", `"line 1\n  line \"2\"\t"`},
		{"<<<'EOF'\nraw \\t $x\nEOF", `"raw \\t $x"`},
		{`6 / 3`, `int64(2)`},
		{`1 / 4`, `float64(0.25)`},
		{`2 / 7 + 5 / 9`, `float64(0.8412698412698413)`},
		{`json_decode('"\u00AD"') . "//x"`, `"\u00ad//x"`},
		{`new \stdClass()`, `testkit.New{Class: "stdClass", Args: testkit.Args{}}`},
		{`new Foo('a', [1])`, `testkit.New{Class: "Foo", Args: testkit.Args{"a", testkit.List{int64(1)}}}`},
		{`(new Foo())->setA(['x'])->setB(1)`, `testkit.New{Class: "Foo", Args: testkit.Args{}, Calls: []testkit.Call{{Method: "setA", Args: testkit.Args{testkit.List{"x"}}}, {Method: "setB", Args: testkit.Args{int64(1)}}}}`},
		{`html_entity_decode('&#x446;&#65;', ENT_NOQUOTES, 'UTF-8')`, `"цA"`},
		{`html_entity_decode('&amp;')`, `testkit.PHP{Source: "html_entity_decode('&amp;')"}`},
		{`(new \Drupal\Component\Utility\Random())->string(3)`, `"` + seededRandomString(3) + `"`},
		{`E_USER_WARNING`, `int64(512)`},
		{`\ENT_QUOTES | ENT_SUBSTITUTE`, `int64(11)`},
		{`(int) floor(512 / 3)`, `int64(170)`},
		{`512 % 3`, `int64(2)`},
		{`-7 % 3`, `int64(-1)`},
		{`ceil(7 / 2)`, `float64(4)`},
		{`abs(-3)`, `int64(3)`},
		{`max(1, 5, 3)`, `int64(5)`},
		{`min(4, 2)`, `int64(2)`},
		{`intdiv(7, 2)`, `int64(3)`},
		{`[1] + [5, 2]`, `testkit.List{int64(1), int64(2)}`},
		{`Foo::bar($known, [1, 'a' => TRUE], 1.5)`, `testkit.PHP{Source: "Foo::bar('K', [0 => 1, 'a' => TRUE], 1.5)"}`},
		{`new class {}`, `testkit.PHP{Source: "new class {}"}`},
		{`"pre {$known}-$known\n"`, `"pre K-K\n"`},
		{`"$unknown"`, `testkit.PHP{Source: "\"$unknown\""}`},
	} {
		if got := evalPHP(t, tc.php); got != tc.want {
			t.Errorf("%s\n want %s\n  got %s", tc.php, tc.want, got)
		}
	}
}

func runProvider(t *testing.T, body string) []dataSet {
	t.Helper()
	src := "<?php class X {\npublic static function p() {\n" + body + "\n}\npublic function testA($a, $b = 1) {}\nprotected static function wrap(array $urls, $s): array { $d = []; foreach ($urls as $u) { $d[] = [$u, $s]; } return $d; }\nprivate static function stamp(string $s): int { return \\DateTime::createFromFormat('Y-m-d', $s)->getTimestamp(); }\n}"
	c, conv, err := parseClassSource([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	node, nconv := methodNode(conv, c.methods["p"])
	sets, _, ok := convertProvider(nconv, c.methods["p"], c.methods["testA"], nconv.src, node)
	if !ok {
		t.Fatalf("provider not converted:\n%s", body)
	}
	return sets
}

func TestInterpreter(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []dataSet
	}{
		{`return [['x', 2], 'named' => ['y']];`, []dataSet{{"#0", `testkit.Args{"x", int64(2)}`}, {"named", `testkit.Args{"y"}`}}},
		{`yield 'a' => [1]; yield [2];`, []dataSet{{"a", `testkit.Args{int64(1)}`}, {"#0", `testkit.Args{int64(2)}`}}},
		{`$d = []; foreach (['p', 'q'] as $i => $v) { $d[] = [$v . $i]; } return $d;`, []dataSet{{"#0", `testkit.Args{"p0"}`}, {"#1", `testkit.Args{"q1"}`}}},
		// foreach iterates over a copy while the array grows.
		{`$d = [[1], [2]]; foreach ($d as $x) { $d[] = [$x[0] * 10]; } return $d;`, []dataSet{{"#0", `testkit.Args{int64(1)}`}, {"#1", `testkit.Args{int64(2)}`}, {"#2", `testkit.Args{int64(10)}`}, {"#3", `testkit.Args{int64(20)}`}}},
		{`$d = []; for ($i = 1; $i < 3; $i++) { $d["n$i"] = [$i]; } return $d;`, nil}, // interpolated key: hand port
		{`$d = []; for ($i = 1; $i < 3; $i++) { $d['n' . $i] = [str_repeat('z', $i)]; } return $d;`, []dataSet{{"n1", `testkit.Args{"z"}`}, {"n2", `testkit.Args{"zz"}`}}},
		{`$d = ['a' => [1]]; $d += ['a' => [9], 'b' => [2]]; return $d;`, []dataSet{{"a", `testkit.Args{int64(1)}`}, {"b", `testkit.Args{int64(2)}`}}},
		{`return [['a' => 'x', 'b' => 5]];`, []dataSet{{"#0", `testkit.Args{"x", int64(5)}`}}},
		{`return self::wrap(['a', 'b'], 'x');`, []dataSet{{"#0", `testkit.Args{"a", "x"}`}, {"#1", `testkit.Args{"b", "x"}`}}},
		// A helper whose result is unknown stays as the call with its arguments (DateTest's
		// createTimestamp()), not as the helper's return expression.
		{`$now = self::stamp('2013-12-11'); $d = '2013-12-10'; return [[self::stamp($d), $now]];`, []dataSet{{"#0", `testkit.Args{testkit.PHP{Source: "self::stamp('2013-12-10')"}, testkit.PHP{Source: "self::stamp('2013-12-11')"}}`}}},
		{`$g = ['granularity' => 3]; $l = ['langcode' => 'en']; return [[$g + $l, $g + ['granularity' => 4]]];`, []dataSet{{"#0", `testkit.Args{testkit.Map{{Key: "granularity", Value: int64(3)}, {Key: "langcode", Value: "en"}}, testkit.Map{{Key: "granularity", Value: int64(3)}}}`}}},
		{`return array_merge([[1]], ['k' => [2]], [[3]]);`, []dataSet{{"#0", `testkit.Args{int64(1)}`}, {"k", `testkit.Args{int64(2)}`}, {"#1", `testkit.Args{int64(3)}`}}},
	} {
		if tc.want == nil {
			continue
		}
		got := runProvider(t, tc.body)
		if len(got) != len(tc.want) {
			t.Errorf("%s\n got %v\nwant %v", tc.body, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("%s\n set %d: got %v, want %v", tc.body, i, got[i], tc.want[i])
			}
		}
	}
}
