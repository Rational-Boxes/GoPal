package extension_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestThemeHandlerPHP replays testdata/theme_handler.json.
func TestThemeHandlerPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/theme_handler.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Installed   []string        `json:"installed"`
		SystemTheme json.RawMessage `json:"system_theme"`
		List        []struct {
			Name string          `json:"name"`
			Type string          `json:"type"`
			Info json.RawMessage `json:"info"`
		} `json:"list"`
		Ask    []string `json:"ask"`
		Result struct {
			List []map[string]any `json:"list"`
			Dirs json.RawMessage  `json:"dirs"`
			Ask  []struct {
				Name   string  `json:"name"`
				Exists bool    `json:"exists"`
				HasUI  bool    `json:"has_ui"`
				Error  *string `json:"error"`
			} `json:"ask"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	root := os.DirFS(t.TempDir())
	var list []*extension.Extension
	for _, e := range doc.List {
		pathname := "themes/" + e.Name + "/" + e.Name + ".info.yml"
		info := toPHP(e.Info).(*phparray.Array)
		if e.Type == "theme" {
			list = append(list, extension.NewTheme(root, pathname, info, "").Extension)
		} else {
			x := extension.NewExtension(root, e.Type, pathname, "")
			x.Info = info
			list = append(list, x)
		}
	}
	installed := phparray.New()
	for _, n := range doc.Installed {
		installed.Set(n, int64(0))
	}
	cfg := stubConfig{
		"core.extension": phparray.Of("theme", installed),
		"system.theme":   toPHP(doc.SystemTheme).(*phparray.Array),
	}
	h := extension.NewThemeHandler(root, cfg, &mockThemeList{list: extension.NewExtensions(list)})

	themes, err := h.ListInfo(ctx)
	if !assert.NoError(t, err) || !assert.Same(t, len(doc.Result.List), themes.Len()) {
		return
	}
	for i, th := range themes.All() {
		want := doc.Result.List[i]
		_, hasEngine := th.Get("engine")
		_, hasBase := th.Get("base_theme")
		got := map[string]any{
			"name": th.Name(), "libraries": th.Value("libraries"), "engine": th.Value("engine"),
			"base_theme": th.Value("base_theme"), "has_engine": hasEngine, "has_base_theme": hasBase,
		}
		for k, v := range got {
			assert.Same(t, normalJSON(want[k]), normalJSON(v), th.Name()+" "+k)
		}
	}
	dirs, err := h.ThemeDirectories(ctx)
	assert.NoError(t, err)
	assert.Same(t, toPHP(doc.Result.Dirs), dirs)
	for _, a := range doc.Result.Ask {
		exists, err := h.ThemeExists(ctx, a.Name)
		assert.NoError(t, err)
		assert.Same(t, a.Exists, exists, a.Name+" exists")
		ui, err := h.HasUI(ctx, a.Name)
		assert.NoError(t, err)
		assert.Same(t, a.HasUI, ui, a.Name+" hasUi")
		_, err = h.Theme(ctx, a.Name)
		if a.Error == nil {
			assert.NoError(t, err, a.Name)
		} else if assert.ErrorIs(t, err, extension.ErrUnknownExtension, a.Name) {
			assert.Same(t, *a.Error, err.Error())
		}
	}
}

// TestThemeHandlerReset covers the listInfo() cache, reset() and refreshInfo().
func TestThemeHandlerReset(t *testing.T) {
	ctx := context.Background()
	root := os.DirFS(t.TempDir())
	themes := &mockThemeList{list: extension.NewExtensions([]*extension.Extension{
		extension.NewTheme(root, "themes/a/a.info.yml", phparray.New(), "").Extension,
	})}
	installed := phparray.Of("a", int64(0))
	cfg := stubConfig{"core.extension": phparray.Of("theme", installed)}
	h := extension.NewThemeHandler(root, cfg, themes)
	_, _ = h.ListInfo(ctx)
	_, _ = h.ListInfo(ctx)
	assert.Same(t, 1, themes.lists, "listInfo() is cached")
	assert.NoError(t, h.Reset(ctx))
	assert.Same(t, 1, themes.resets)
	_, _ = h.ListInfo(ctx)
	assert.Same(t, 2, themes.lists, "reset() forgets the list")
	assert.NoError(t, h.RefreshInfo(ctx))
	assert.Same(t, 2, themes.resets, "refreshInfo() resets when themes are installed")

	// Installed themes but nothing listed yet: refreshInfo() still resets.
	fresh := &mockThemeList{}
	h = extension.NewThemeHandler(root, cfg, fresh)
	assert.NoError(t, h.RefreshInfo(ctx))
	assert.Same(t, 1, fresh.resets, "installed themes, list not built")

	// Nothing installed and nothing listed: refreshInfo() does nothing.
	empty := &mockThemeList{}
	h = extension.NewThemeHandler(root, stubConfig{"core.extension": phparray.Of("theme", phparray.New())}, empty)
	assert.NoError(t, h.RefreshInfo(ctx))
	assert.Same(t, 0, empty.resets)
	// A theme added by hand still counts as listed.
	h.AddTheme(extension.NewTheme(root, "themes/a/a.info.yml", phparray.New(), "").Extension)
	assert.NoError(t, h.RefreshInfo(ctx))
	assert.Same(t, 1, empty.resets)
}
