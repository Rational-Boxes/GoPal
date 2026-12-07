package kernel_test

import (
	"context"
	"io/fs"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// kernel is the part of a KernelTestBase container the extension list tests use: the active
// config storage, config.factory, extension.list.profile, extension.list.module,
// extension.list.theme_engine and extension.list.theme over the Drupal checkout, with the
// tests directories scanned (a kernel test is drupal_valid_test_ua()).
//
// adapt: Gopal has no kernel container; rebuildContainer() builds the services again, with
// the install profile from core.extension (DrupalKernel::getInstallProfile(): FALSE without
// a profile key).
type kernel struct {
	t        testing.TB
	root     fs.FS
	active   *config.MemoryStorage
	factory  *config.Factory
	profiles *extension.List
	modules  *extension.ModuleList
	engines  *extension.List
	themes   *extension.ThemeList
}

// k is the kernel of the running test (PHP's $this->container).
var k *kernel

type stateStore map[string]any

func (s stateStore) Get(_ context.Context, key string, def any) (any, error) {
	if v, ok := s[key]; ok {
		return v, nil
	}
	return def, nil
}
func (s stateStore) Set(_ context.Context, key string, value any) error { s[key] = value; return nil }
func (s stateStore) Delete(_ context.Context, key string) error         { delete(s, key); return nil }

type moduleHandler struct{ list *extension.Extensions }

func (h *moduleHandler) Alter(context.Context, string, any, any, any) error { return nil }
func (h *moduleHandler) ModuleList() *extension.Extensions                  { return h.list }
func (h *moduleHandler) BuildModuleDependencies(m *extension.Extensions) *extension.Extensions {
	return extension.BuildModuleDependencies(m)
}

// bootKernel is bootKernel(): core.extension with the test's modules (none here) and no
// themes, and the container.
func bootKernel(t testing.TB) {
	k = &kernel{t: t, root: os.DirFS(testkit.DrupalRoot(t)), active: config.NewMemoryStorage(config.DefaultCollection)}
	if _, err := k.active.Write(context.Background(), "core.extension", phparray.Of("module", phparray.New(), "theme", phparray.New())); err != nil {
		t.Fatal(err)
	}
	k.rebuildContainer()
}

// rebuildContainer is $this->container->get('kernel')->rebuildContainer().
func (k *kernel) rebuildContainer() {
	ctx := context.Background()
	events := &config.Dispatcher{}
	k.factory = config.NewFactory(config.Deps{Storage: k.active, Events: events})
	events.AddListener(config.EventSave, func(ctx context.Context, event any) error {
		k.factory.OnConfigSave(ctx, event.(*config.CrudEvent))
		return nil
	}, 0)
	ext, err := k.active.Read(ctx, "core.extension")
	if err != nil {
		k.t.Fatal(err)
	}
	profile, hasProfile := "", ext.Has("profile")
	if p, ok := ext.Value("profile").(string); ok {
		profile = p
	}
	parser := extension.NewInfoParser(k.root)
	st := stateStore{}
	mh := &moduleHandler{list: extension.NewExtensions(nil)}
	k.profiles = extension.NewProfileList(k.root, "profile", cache.NewNullBackend("default"), parser, mh, st, profile)
	opts := extension.DiscoveryOptions{ScanTests: true, ProfileDirectoriesFromSettings: func() []extension.ProfileDirectory {
		switch {
		case !hasProfile:
			return []extension.ProfileDirectory{{Key: "0", Path: extension.NoProfileDirectory}}
		case profile != "":
			p, err := k.profiles.Path(ctx, profile)
			if err != nil {
				return nil
			}
			return []extension.ProfileDirectory{{Key: "0", Path: p}}
		}
		return nil
	}}
	k.profiles.DiscoveryOptions = opts
	k.modules = extension.NewModuleList(k.root, "module", cache.NewNullBackend("default"), parser, mh, st, k.factory, k.profiles, profile, nil)
	k.modules.DiscoveryOptions = opts
	k.engines = extension.NewThemeEngineList(k.root, "theme_engine", cache.NewNullBackend("default"), parser, mh, st)
	k.engines.DiscoveryOptions = opts
	k.themes = extension.NewThemeList(k.root, "theme", cache.NewNullBackend("default"), parser, mh, st, k.factory, k.engines, profile)
	k.themes.DiscoveryOptions = opts
}

// setCoreExtension is \Drupal::configFactory()->getEditable('core.extension')->set(...)
// ->save() for key, value pairs.
func setCoreExtension(t testing.TB, pairs ...any) {
	t.Helper()
	ctx := context.Background()
	c, err := k.factory.GetEditable(ctx, "core.extension")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(pairs); i += 2 {
		if err := c.Set(pairs[i].(string), pairs[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Save(ctx); err != nil {
		t.Fatal(err)
	}
}
