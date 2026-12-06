// Command twig is Spike B (doc 10 Stage 0): measure candidate Go Twig engines against
//
//  1. Twig's own integration fixtures (tests/Fixtures of twig/twig v3.31.1, the version
//     Drupal 11.4.14 locks), compared with each fixture's --EXPECT-- / --EXCEPTION--; and
//  2. the syntax of every Twig template in Drupal core.
//
// Fixture data is read as PHP *literals* only (phplit.go); no PHP is evaluated. Fixtures whose
// data or config is not a plain literal, or that carry a --CONDITION--, are skipped and counted.
//
//	go run . -fixtures <twig checkout>/tests/Fixtures -drupal ../../../drupal-latest/core
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type result struct {
	Engine, ID, Kind, Status, Detail string // Kind: output|exception; Status: pass|fail|error-ok|error-exact
}

func main() {
	fixtures := flag.String("fixtures", "", "Twig tests/Fixtures directory")
	drupal := flag.String("drupal", "", "Drupal core directory (template corpus)")
	out := flag.String("out", "results.json", "write per-case results here")
	isWorker := flag.Bool("worker", false, "internal: render one job from stdin")
	flag.Parse()
	registerEngines([]Engine{stickEngine{}, zahgonEngine{}, gopalEngine{}})
	if *isWorker {
		worker()
		return
	}
	engines := []Engine{isolated{stickEngine{}.Name()}, isolated{zahgonEngine{}.Name()}, isolated{gopalEngine{}.Name()}}
	var all []result
	if *fixtures != "" {
		all = append(all, runFixtures(*fixtures, engines)...)
	}
	if *drupal != "" {
		all = append(all, runCorpus(*drupal, engines)...)
	}
	b, _ := json.MarshalIndent(all, "", " ")
	os.WriteFile(*out, b, 0o644)
}

func runFixtures(dir string, engines []Engine) []result {
	var files []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".test") && !strings.HasSuffix(p, ".legacy.test") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	skips := map[string]int{}
	type vec struct {
		id, category string
		f            *Fixture
		c            Case
		data         string
		cfg          Config
	}
	var vecs []vec
	for _, p := range files {
		rel, _ := filepath.Rel(dir, p)
		f, err := readFixture(p, rel)
		if err != nil {
			skips["unreadable fixture"]++
			continue
		}
		if f.Condition != "" {
			skips["has --CONDITION-- (PHP)"]++
			continue
		}
		for i, c := range f.Cases {
			id := rel
			if len(f.Cases) > 1 {
				id = fmt.Sprintf("%s#%d", rel, i)
			}
			data, err := phpLiteralToJSON(c.Data)
			if err != nil {
				skips["data is not a plain PHP literal"]++
				continue
			}
			cfg := Config{Autoescape: "html", StrictVariables: true}
			if strings.TrimSpace(c.Config) != "" {
				cj, err := phpLiteralToJSON(c.Config)
				if err != nil {
					skips["config is not a plain PHP literal"]++
					continue
				}
				json.Unmarshal([]byte(cj), &cfg)
			}
			vecs = append(vecs, vec{id, strings.SplitN(rel, string(filepath.Separator), 2)[0], f, c, data, cfg})
		}
	}
	fmt.Printf("Twig fixtures: %d files, %d runnable cases; skipped: %v\n\n", len(files), len(vecs), skips)

	var res []result
	type tally struct{ pass, total, exPass, exExact, exTotal int }
	for _, e := range engines {
		byCat := map[string]*tally{}
		tot := &tally{}
		for _, v := range vecs {
			t := byCat[v.category]
			if t == nil {
				t = &tally{}
				byCat[v.category] = t
			}
			got, err := e.Render(v.f.Templates, v.data, v.cfg)
			r := result{Engine: e.Name(), ID: v.id}
			if v.f.Exception != "" {
				r.Kind = "exception"
				t.exTotal++
				tot.exTotal++
				switch {
				case err == nil:
					r.Status, r.Detail = "fail", "no error; output: "+trunc(got)
				case exceptionMatches(v.f.Exception, err.Error()):
					r.Status = "error-exact"
					t.exPass++
					t.exExact++
					tot.exPass++
					tot.exExact++
				default:
					r.Status, r.Detail = "error-ok", "got: "+trunc(err.Error())+" | want: "+trunc(v.f.Exception)
					t.exPass++
					tot.exPass++
				}
			} else {
				r.Kind = "output"
				t.total++
				tot.total++
				want := strings.Trim(v.c.Expect, "\n ")
				if err == nil && strings.Trim(got, "\n ") == want {
					r.Status = "pass"
					t.pass++
					tot.pass++
				} else if err != nil {
					r.Status, r.Detail = "fail", "error: "+trunc(err.Error())
				} else {
					r.Status, r.Detail = "fail", "got: "+trunc(strings.Trim(got, "\n "))+" | want: "+trunc(want)
				}
			}
			res = append(res, r)
		}
		fmt.Printf("== %s\n", e.Name())
		fmt.Printf("  %-12s %16s %26s\n", "category", "output passes", "exceptions raised (exact)")
		var cats []string
		for c := range byCat {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		for _, c := range append(cats, "TOTAL") {
			t := byCat[c]
			if c == "TOTAL" {
				t = tot
			}
			fmt.Printf("  %-12s %7d/%-4d %4s   %8d/%-4d (%d)\n", c, t.pass, t.total, pct(t.pass, t.total), t.exPass, t.exTotal, t.exExact)
		}
		fmt.Println()
	}
	return res
}

// exceptionMatches is a relaxed assertStringMatchesFormat: same class and message, ignoring
// the %s/%d placeholders the fixtures use.
func exceptionMatches(want, got string) bool {
	pattern := regexp.QuoteMeta(shortClass(strings.TrimSpace(want)))
	for _, ph := range []string{`%s`, `%d`, `%a`, `%A`} {
		pattern = strings.ReplaceAll(pattern, regexp.QuoteMeta(ph), `.*`)
	}
	ok, _ := regexp.MatchString(`^`+pattern+`$`, shortClass(strings.TrimSpace(got)))
	return ok
}

// shortClass drops the PHP namespace of a leading exception class name
// ("Twig\Error\SyntaxError: …" → "SyntaxError: …"); the Zahgon CLI prints short names.
func shortClass(s string) string {
	if i := strings.Index(s, ": "); i > 0 && !strings.Contains(s[:i], " ") {
		if j := strings.LastIndex(s[:i], `\`); j >= 0 {
			return s[j+1:]
		}
	}
	return s
}

var drupalOnly = regexp.MustCompile(`Unknown "([a-z_]+)" (tag|filter|function|test)`)

func runCorpus(core string, engines []Engine) []result {
	var files []string
	filepath.WalkDir(core, func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".twig") && !strings.Contains(p, "/tests/") && !strings.Contains(p, "/node_modules/") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	fmt.Printf("Drupal core template corpus: %d files (non-test)\n", len(files))
	var res []result
	for _, e := range engines {
		ok, drupalExt := 0, 0
		reasons := map[string]int{}
		missing := map[string]int{}
		for _, p := range files {
			src, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(core, p)
			err := e.Parse(filepath.Base(p), string(src))
			r := result{Engine: e.Name(), ID: rel, Kind: "drupal-parse", Status: "pass"}
			if err != nil {
				msg := err.Error()
				if strings.HasPrefix(msg, "CRASH") {
					r.Status = "crash"
					reasons[msg]++
				} else if m := drupalOnly.FindStringSubmatch(msg); m != nil {
					drupalExt++
					missing[m[2]+" "+m[1]]++
					r.Status = "needs-drupal-extension"
				} else {
					r.Status = "fail"
					reasons[normalizeReason(msg)]++
				}
				r.Detail = trunc(msg)
			} else {
				ok++
			}
			res = append(res, r)
		}
		fmt.Printf("== %s: %d parse cleanly, %d stop at a missing Drupal tag/filter/function, %d other failures\n",
			e.Name(), ok, drupalExt, len(files)-ok-drupalExt)
		printTop("   first missing Drupal extension", missing, 12)
		printTop("   other failure reasons", reasons, 8)
	}
	return res
}

var lineNo = regexp.MustCompile(`(line|at) \d+|"[^"]*\.twig"|\d+:\d+`)

func normalizeReason(s string) string { return trunc(lineNo.ReplaceAllString(s, "…")) }

func printTop(title string, m map[string]int, n int) {
	if len(m) == 0 {
		return
	}
	type kv struct {
		k string
		v int
	}
	var l []kv
	for k, v := range m {
		l = append(l, kv{k, v})
	}
	sort.Slice(l, func(i, j int) bool { return l[i].v > l[j].v || l[i].v == l[j].v && l[i].k < l[j].k })
	fmt.Println(title + ":")
	for i, x := range l {
		if i == n {
			fmt.Printf("     … %d more\n", len(l)-n)
			break
		}
		fmt.Printf("     %4d  %s\n", x.v, x.k)
	}
}

func pct(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%d%%", a*100/b)
}

func trunc(s string) string {
	s = strings.ReplaceAll(s, "\n", "⏎")
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}
