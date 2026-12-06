package claro_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/breadcrumb"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/template/loader"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/themes/claro"
)

// newRenderer wires the renderer, the Twig environment and the theme manager for Claro with
// the Go modules, as the site will.
func newRenderer(t *testing.T) *render.Renderer {
	t.Helper()
	root := testkit.DrupalRoot(t)
	modules := []*theme.Extension{block.ThemeExtension(), system.ThemeExtension(), user.ThemeExtension()}
	active := &theme.ActiveTheme{Extension: claro.ThemeExtension(), Engine: "twig"}
	renderer := &render.Renderer{RequiredCacheContexts: []string{"languages:language_interface", "theme", "user.permissions"}}
	var namespaces []loader.Namespace
	for _, ext := range append(append([]*theme.Extension{}, modules...), active.Extension) {
		namespaces = append(namespaces, loader.Namespace{Name: ext.Name, Path: ext.Path})
	}
	twigExt := &coretemplate.TwigExtension{Renderer: renderer}
	registryLoader := &loader.ThemeRegistryLoader{Root: root}
	env, err := theme.NewTwigEnvironment(root, namespaces, registryLoader, twigExt)
	if err != nil {
		t.Fatal(err)
	}
	engine := &theme.TwigEngine{Root: os.DirFS(root), Env: env}
	registry, err := theme.BuildRegistry(modules, active, engine)
	if err != nil {
		t.Fatal(err)
	}
	registryLoader.Registry = registry
	manager := &theme.Manager{Theme: active, Registry: registry, Engine: engine, Modules: modules, Renderer: renderer}
	themePreprocess := &theme.ThemePreprocess{Renderer: renderer, Manager: manager}
	formPreprocess := &form.Preprocess{HTML5Validation: true}
	manager.Callables = map[string]theme.PreprocessFunc{}
	for _, c := range []map[string]theme.PreprocessFunc{themePreprocess.Callables(), formPreprocess.Callables(), block.Callables(), menu.Callables(), breadcrumb.Callables()} {
		for k, v := range c {
			manager.Callables[k] = v
		}
	}
	renderer.Theme = manager
	twigExt.ThemeManager = manager
	return renderer
}

// TestRenderMatchesPHP renders each render array of testdata/render_scenarios.json and
// compares the markup with Drupal's (testdata/render_php.json, rendered on the reference
// site with Claro active).
func TestRenderMatchesPHP(t *testing.T) {
	renderer := newRenderer(t)
	var scenarios []struct {
		Name  string          `json:"name"`
		Build json.RawMessage `json:"build"`
	}
	readJSON(t, "testdata/render_scenarios.json", &scenarios)
	want := map[string]string{}
	readJSON(t, "testdata/render_php.json", &want)
	for _, s := range scenarios {
		t.Run(s.Name, func(t *testing.T) {
			v, err := phparray.DecodeJSON(s.Build)
			if err != nil {
				t.Fatal(err)
			}
			build, _ := v.(*phparray.Array)
			ctx := render.WithHTMLIDs(context.Background(), utility.NewHTMLIDs())
			out, err := renderer.RenderInIsolation(ctx, build)
			if err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != want[s.Name] {
				t.Errorf("\n got %q\nwant %q", got, want[s.Name])
			}
		})
	}
}

func readJSON(t *testing.T, file string, v any) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}
