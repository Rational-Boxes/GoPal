package extension_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestModuleHandlerBehaviour covers what ModuleHandlerTest does not: the deprecated
// invokers and alter, a module implementing a hook twice, the hook_data cache, and the
// legacy fallback for a module that is not installed.
func TestModuleHandlerBehaviour(t *testing.T) {
	ctx := context.Background()
	var log []string
	newHandler := func(hookList *phparray.Array, c cache.Backend) (*extension.ModuleHandler, *[]string) {
		kvf := kv.NewMemoryFactory()
		_ = kvf.Get("hook_data").Set(ctx, "hook_list", hookList)
		var list []extension.ModuleListEntry
		for _, m := range []string{"a", "b"} {
			list = append(list, extension.ModuleListEntry{Name: m, Type: "module", Pathname: "modules/" + m + "/" + m + ".info.yml"})
		}
		h := extension.NewModuleHandler(os.DirFS(t.TempDir()), list, kvf, recordingResolver{&log}, c)
		var deprecations []string
		h.Deprecated = func(m string) { deprecations = append(deprecations, m) }
		return h, &deprecations
	}

	hooks := phparray.Of(
		"x", phparray.Of("Rec::a1", "a", "Rec::b1", "b", "Rec::b2", "b"),
		"x_alter", phparray.Of("Rec::b3", "b", "Rec::a3", "a"),
		"none_alter", phparray.New(),
	)
	h, deprecations := newHandler(hooks, cache.NewNullBackend("bootstrap"))

	_, err := h.Invoke(ctx, "b", "x")
	assert.Same(t, "Module b should not implement x more than once", err.Error())
	got, err := h.InvokeDeprecated(ctx, "Use y.", "a", "x")
	assert.NoError(t, err)
	assert.Nil(t, got)
	assert.Equal(t, []string{"The deprecated hook hook_x() is implemented in these modules: a, b. Use y."}, *deprecations)

	*deprecations = nil
	_, err = h.InvokeAllDeprecated(ctx, "Use z.", "unimplemented")
	assert.NoError(t, err)
	assert.Equal(t, []string(nil), *deprecations)

	log = nil
	assert.NoError(t, h.AlterDeprecated(ctx, "Gone.", []string{"x"}, phparray.New(), nil, nil))
	assert.Equal(t, []string{"b3", "a3"}, log)
	assert.Equal(t, []string{"The deprecated alter hook hook_x_alter() is implemented in these locations: Rec::b3, Rec::a3. Gone."}, *deprecations)
	*deprecations = nil
	assert.NoError(t, h.AlterDeprecated(ctx, "Gone.", []string{"none"}, phparray.New(), nil, nil))
	assert.Equal(t, []string(nil), *deprecations)

	// hook_data is read once and cached; a cached copy wins over key/value.
	c := cache.NewMemoryBackend(fixedTime{})
	h, _ = newHandler(hooks, c)
	ok, err := h.HasImplementations(ctx, "x")
	assert.NoError(t, err)
	assert.True(t, ok)
	item, _ := c.Get(ctx, "hook_data", false)
	if assert.True(t, item != nil, "hook_data cached") {
		data := item.Data.(*phparray.Array)
		assert.Same(t, hooks, data.Value("hook_list"))
		assert.False(t, data.Has("includes"), "keys not in key/value are left out")
	}
	h2, _ := newHandler(phparray.New(), c)
	ok, _ = h2.HasImplementationsFor(ctx, "x", "b")
	assert.True(t, ok, "from the cache")

	// The legacy fallback only calls a function of an installed module.
	mh := getModuleHandler(t, nil, nil, nil, nil, false)
	got, err = mh.Invoke(ctx, "module_handler_test_added", "hook", true)
	assert.NoError(t, err)
	assert.Nil(t, got, "module_handler_test_added is not installed")
	assert.False(t, mh.IsLoaded())
	assert.False(t, mh.IsModuleLoaded("module_handler_test_added"))
	got, _ = mh.Invoke(ctx, "module_handler_test", "hook", "v")
	assert.Same(t, "v", got)
	assert.True(t, mh.IsModuleLoaded("module_handler_test"), "invoke() loads the module")
}
