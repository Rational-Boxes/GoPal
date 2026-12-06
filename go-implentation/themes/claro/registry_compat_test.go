package claro_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/themes/claro"
)

// TestRegistryMatchesPHP builds Claro's theme registry from the Go modules and compares each
// entry with the one Drupal 11.4.14 builds (testdata/registry_php.json, dumped from the
// reference site with Claro active). The reference site has more modules; their hooks and
// preprocess functions are left out of the comparison.
func TestRegistryMatchesPHP(t *testing.T) {
	root := testkit.DrupalRoot(t)
	data, err := os.ReadFile("testdata/registry_php.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Registry map[string]json.RawMessage `json:"registry"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var ref struct{ Registry map[string]map[string]any }
	ref.Registry = map[string]map[string]any{}
	for hook, msg := range raw.Registry {
		if hook == "preprocess invokes" || hook == "global preprocess" {
			continue
		}
		info := map[string]any{}
		if err := json.Unmarshal(msg, &info); err != nil {
			t.Fatalf("%s: %v", hook, err)
		}
		ref.Registry[hook] = info
	}
	modules := []*theme.Extension{block.ThemeExtension(), system.ThemeExtension(), user.ThemeExtension()}
	ported := map[string]bool{"claro": true}
	for _, m := range modules {
		ported[m.Name] = true
	}
	active := &theme.ActiveTheme{Extension: claro.ThemeExtension(), Engine: "twig"}
	// implemented are the preprocess function names the Go extensions provide.
	implemented := map[string]bool{}
	for _, ext := range append(slices.Clone(modules), active.Extension) {
		for key := range ext.Preprocess {
			implemented[ext.Name+"_"+key] = true
		}
	}
	reg, err := theme.BuildRegistry(modules, active, &theme.TwigEngine{Root: os.DirFS(root)})
	if err != nil {
		t.Fatal(err)
	}
	// keepPreprocess drops the preprocess functions Gopal does not implement (yet).
	keepPreprocess := func(fns []any) []any {
		var out []any
		for _, f := range fns {
			if name := fmt.Sprint(f); implemented[name] {
				out = append(out, name)
			}
		}
		return out
	}
	normalize := func(info map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range info {
			if k == "preprocess functions" {
				var fns []any
				switch x := v.(type) {
				case []any:
					fns = x
				case map[string]any:
					// array_unique() leaves gaps in the keys, so PHP's JSON is an object.
					keys := make([]string, 0, len(x))
					for key := range x {
						keys = append(keys, key)
					}
					slices.SortFunc(keys, func(a, b string) int { return int(phparray.ToInt(a) - phparray.ToInt(b)) })
					for _, key := range keys {
						fns = append(fns, x[key])
					}
				}
				if fns = keepPreprocess(fns); len(fns) > 0 {
					out[k] = fns
				}
				continue
			}
			out[k] = v
		}
		return out
	}
	compared := 0
	for hook, v := range reg.Hooks().All() {
		name := hook.(string)
		goInfo := map[string]any{}
		if err := json.Unmarshal([]byte(testkit.PHPJSON(v)), &goInfo); err != nil {
			t.Fatal(err)
		}
		phpInfo, ok := ref.Registry[name]
		if !ok {
			t.Errorf("%s: in the Go registry only", name)
			continue
		}
		got, want := normalize(goInfo), normalize(phpInfo)
		// A theme's preprocess_HOOK for a module hook makes the theme the hook's theme path;
		// ignore that when the Claro function is not ported yet.
		if fn := "claro_preprocess_" + name; !implemented[fn] && strings.Contains(string(mustJSON(phpInfo["preprocess functions"])), `"`+fn+`"`) {
			delete(got, "theme path")
			delete(want, "theme path")
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		if string(gotJSON) != string(wantJSON) {
			t.Errorf("%s:\n got %s\nwant %s", name, gotJSON, wantJSON)
		}
		compared++
	}
	// Every PHP hook of a ported module, or found as a Claro template of such a hook, is built.
	for name, info := range ref.Registry {
		if reg.Has(name) {
			continue
		}
		path, _ := info["theme path"].(string)
		base, _ := info["base hook"].(string)
		if (path == system.Path || path == block.Path || path == user.Path) ||
			(path == claro.Path && base != "" && reg.Has(base) && info["type"] == "theme_engine" && fromPortedModule(ref.Registry[base], ported)) {
			t.Errorf("%s: missing from the Go registry (%v)", name, info)
		}
	}
	t.Logf("compared %d registry entries", compared)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// fromPortedModule reports whether a PHP registry entry's hook comes from a Go module: its
// definition's initial preprocess or its original path names one.
func fromPortedModule(info map[string]any, ported map[string]bool) bool {
	for _, key := range []string{"initial preprocess", "path"} {
		s, _ := info[key].(string)
		for m := range ported {
			if strings.Contains(s, `\`+m+`\`) || strings.Contains(s, "modules/"+m+"/") {
				return true
			}
		}
	}
	return false
}
