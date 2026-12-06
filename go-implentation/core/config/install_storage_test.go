package config_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// lister is an ExtensionLister over fixed extensions.
type lister map[string][]config.ExtensionFiles

func (l lister) Scan(_ context.Context, kind string) ([]config.ExtensionFiles, error) {
	return l[kind], nil
}

func ymlFile(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

// installFixture is core, two modules (one not installed), a theme and a profile.
func installFixture() (fstest.MapFS, lister) {
	core := fstest.MapFS{
		"config/install/core.extension.yml": ymlFile("module: {}\n"),
		"config/install/core.menu.yml":      ymlFile("x: core\n"),
	}
	lst := lister{
		"module": {
			{Name: "zeta", Files: fstest.MapFS{
				"config/install/zeta.settings.yml":             ymlFile("a: 1\nb: [x, y]\n"),
				"config/install/system.action.zeta_do.yml":     ymlFile("id: zeta_do\n"),
				"config/install/.hidden.yml":                   ymlFile("x: 1\n"),
				"config/install/README.txt":                    ymlFile("not config"),
				"config/install/language/fr/zeta.settings.yml": ymlFile("a: un\n"),
			}},
			{Name: "system", Files: fstest.MapFS{
				"config/install/system.site.yml": ymlFile("name: Drupal\n"),
				"config/install/core.menu.yml":   ymlFile("x: system\n"),
				"config/optional/system.opt.yml": ymlFile("o: 1\n"),
			}},
			{Name: "unused", Files: fstest.MapFS{
				"config/install/unused.settings.yml": ymlFile("u: 1\n"),
			}},
			{Name: "standard", Files: fstest.MapFS{}}, // the profile is also a module
		},
		"theme": {
			{Name: "claro", Files: fstest.MapFS{"config/install/claro.settings.yml": ymlFile("t: 1\n")}},
		},
		"profile": {
			{Name: "standard", Files: fstest.MapFS{
				"config/install/system.site.yml":    ymlFile("name: Standard\n"),
				"config/install/standard.extra.yml": ymlFile("e: 1\n"),
			}},
		},
	}
	return core, lst
}

func activeWithExtensions(t *testing.T) config.Storage {
	t.Helper()
	active := config.NewMemoryStorage(config.DefaultCollection)
	_, err := active.Write(context.Background(), "core.extension", phparray.Of(
		"module", phparray.Of("system", int64(0), "zeta", int64(0), "standard", int64(1000)),
		"theme", phparray.Of("claro", int64(0)),
	))
	assert.NoError(t, err)
	return active
}

// TestExtensionInstallStorageFolders follows ExtensionInstallStorage::getAllFolders(): core
// first, installed modules in core.extension order (not discovery order), then themes, each
// directory's files in sorted order (scandir); an earlier folder wins a name; the profile, when included, comes first and wins.
func TestExtensionInstallStorageFolders(t *testing.T) {
	ctx := context.Background()
	core, lst := installFixture()
	s := config.NewExtensionInstallStorage(activeWithExtensions(t), core, lst, config.InstallDirectory, config.DefaultCollection, false, "standard")

	names, err := s.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"core.extension", "core.menu", "system.site", "system.action.zeta_do", "zeta.settings", "claro.settings"}, names)
	menu, err := s.Read(ctx, "core.menu")
	assert.NoError(t, err)
	assert.Equal(t, any("core"), menu.Value("x"))
	site, err := s.Read(ctx, "system.site")
	assert.NoError(t, err)
	assert.Equal(t, any("Drupal"), site.Value("name"))
	missing, err := s.Read(ctx, "unused.settings")
	assert.NoError(t, err)
	assert.True(t, missing == nil, "uninstalled module's config is not read")
	_, err = s.FilePath(ctx, "unused.settings")
	assert.ErrorIs(t, err, config.ErrStorage)
	assert.ErrorContains(t, err, "Missing configuration file: unused.settings")
	path, err := s.FilePath(ctx, "zeta.settings")
	assert.NoError(t, err)
	assert.Equal(t, "config/install/zeta.settings.yml", path)
	system, err := s.ListAll(ctx, "system.")
	assert.NoError(t, err)
	assert.Equal(t, []string{"system.site", "system.action.zeta_do"}, system)

	// With the profile included it comes first and its system.site wins.
	p := config.NewExtensionInstallStorage(activeWithExtensions(t), core, lst, config.InstallDirectory, config.DefaultCollection, true, "standard")
	names, err = p.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"standard.extra", "system.site", "core.extension", "core.menu", "system.action.zeta_do", "zeta.settings", "claro.settings"}, names)
	site, err = p.Read(ctx, "system.site")
	assert.NoError(t, err)
	assert.Equal(t, any("Standard"), site.Value("name"))

	// A collection reads its own directory.
	fr := s.CreateCollection("language.fr")
	data, err := fr.ReadMultiple(ctx, []string{"zeta.settings", "system.site"})
	assert.NoError(t, err)
	assert.Equal(t, []any{"zeta.settings"}, data.Keys())
	assert.Equal(t, any("un"), data.Value("zeta.settings").(*phparray.Array).Value("a"))

	// Other directories.
	opt := config.NewExtensionInstallStorage(activeWithExtensions(t), core, lst, config.OptionalDirectory, config.DefaultCollection, false, "")
	names, err = opt.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"system.opt"}, names)

	// Writes are not allowed.
	_, err = s.Write(ctx, "a.b", phparray.New())
	assert.ErrorContains(t, err, "Write operation is not allowed.")
	_, err = s.DeleteAll(ctx, "")
	assert.ErrorContains(t, err, "Delete operation is not allowed.")
	collections, err := s.AllCollectionNames(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{}, collections)
}

// TestInstallStorageFolders follows InstallStorage::getAllFolders(): every available
// extension, core and the profile first.
func TestInstallStorageFolders(t *testing.T) {
	core, lst := installFixture()
	s := config.NewInstallStorage(core, lst, "standard", config.InstallDirectory, config.DefaultCollection)
	names, err := s.ListAll(context.Background(), "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"core.extension", "core.menu", "standard.extra", "system.site", "system.action.zeta_do", "zeta.settings", "unused.settings", "claro.settings"}, names)
}
