package extension_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

type buildingHandler struct{ noAlter }

func (buildingHandler) BuildModuleDependencies(x *extension.Extensions) *extension.Extensions {
	return extension.BuildModuleDependencies(x)
}

// TestThemeListPHP replays testdata/theme_list.json: Drupal's 82 core and test themes as
// ThemeExtensionList lists them (order, engine, owner and prefix, base and sub-themes,
// status, dependencies, requires, required_by, module_dependencies and sort weights).
func TestThemeListPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/theme_list.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Installed []string          `json:"installed"`
		Files     map[string]string `json:"files"`
		Themes    []map[string]any  `json:"themes"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for file, content := range doc.Files {
		full := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := os.DirFS(dir)
	opts := extension.DiscoveryOptions{SitePath: "sites/default", ScanTests: true, ProfileDirectoriesFromSettings: func() []extension.ProfileDirectory {
		return extension.ProfileDirectories(extension.NoProfileDirectory)
	}}
	parser := extension.NewInfoParser(root)
	engines := extension.NewThemeEngineList(root, "theme_engine", missCache{}, parser, noAlter{}, mapState{})
	engines.DiscoveryOptions = opts
	installed := phparray.New()
	for _, n := range doc.Installed {
		installed.Set(n, int64(0))
	}
	ce := phparray.New()
	ce.Set("theme", installed)
	l := extension.NewThemeList(root, "theme", missCache{}, parser, buildingHandler{}, mapState{}, stubConfig{"core.extension": ce}, engines, "")
	l.DiscoveryOptions = opts
	list, err := l.GetList(context.Background(), false)
	if !assert.NoError(t, err) {
		return
	}
	if !assert.Same(t, len(doc.Themes), list.Len()) {
		return
	}
	for i, th := range list.All() {
		want := doc.Themes[i]
		got := map[string]any{
			"name": th.Name(), "pathname": th.Pathname(), "owner": th.Value("owner"), "prefix": th.Value("prefix"),
			"status": th.Value("status"), "engine": th.Info.Value("engine"), "screenshot": th.Info.Value("screenshot"),
			"dependencies": th.Info.Value("dependencies"), "base_themes": th.Value("base_themes"), "sub_themes": th.Value("sub_themes"),
			"requires": arrayKeys(th.Value("requires")), "required_by": arrayKeys(th.Value("required_by")),
			"module_dependencies": arrayKeys(th.Value("module_dependencies")), "sort": th.Value("sort"),
		}
		for k, v := range got {
			assert.Same(t, normalJSON(want[k]), normalJSON(v), want["name"].(string)+" "+k)
		}
	}
}

// arrayKeys is array_keys() as strings.
func arrayKeys(v any) any {
	a, ok := v.(*phparray.Array)
	if !ok {
		return v
	}
	out := []any{}
	for _, k := range a.Keys() {
		out = append(out, phpString(k))
	}
	return out
}

func phpString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// normalJSON encodes a PHP value as json_encode() does (lists as arrays, other arrays as
// objects, an empty array as []), decoded back so key order does not matter.
func normalJSON(v any) string {
	var conv func(any) any
	conv = func(v any) any {
		a, ok := v.(*phparray.Array)
		if !ok {
			return v
		}
		list := true
		for i, k := range a.Keys() {
			if k != int64(i) {
				list = false
			}
		}
		if list {
			out := []any{}
			for _, x := range a.Values() {
				out = append(out, conv(x))
			}
			return out
		}
		m := map[string]any{}
		for _, k := range a.Keys() {
			m[phpString(k)] = conv(a.Value(k))
		}
		return m
	}
	b, _ := json.Marshal(conv(v))
	var x any
	_ = json.Unmarshal(b, &x)
	b, _ = json.Marshal(x)
	return string(b)
}
