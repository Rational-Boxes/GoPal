package site_test

// Not ported Drupal tests: the site's configuration (internal/site/config.go): the config
// installed with the site, module installs, and module (un)installs through a config import.

import (
	"context"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// runImport is a whole config import of source, failing on errors.
func runImport(t *testing.T, cs *site.ConfigServices, source config.Storage) {
	t.Helper()
	ctx := t.Context()
	importer, err := cs.NewImporter(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := importer.Import(ctx); err != nil {
		t.Fatalf("%v: %v", err, importer.Errors())
	}
}

func TestSiteConfig(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	src := site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	if err := site.InstallConfig(ctx, conn, src, "Config site", "site@example.com"); err != nil {
		t.Fatal(err)
	}
	cs := site.NewConfigServices(conn, src)
	siteConfig, err := cs.Active.Read(ctx, "system.site")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal[any](t, "Config site", siteConfig.Value("name"))
	assert.Equal[any](t, "site@example.com", siteConfig.Value("mail"))
	assert.True(t, phparray.ScalarString(siteConfig.Value("uuid")) != "", "system.site has a uuid")

	// core.extension lists the enabled modules, and Claro.
	enabled, _, err := site.EnabledModules(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	extension, err := cs.Active.Read(ctx, "core.extension")
	if err != nil {
		t.Fatal(err)
	}
	modules := extension.Value("module").(*phparray.Array)
	for _, m := range enabled {
		assert.True(t, modules.Has(m), m+" in core.extension")
	}
	assert.True(t, extension.Value("theme").(*phparray.Array).Has("claro"), "claro in core.extension")
	exists, err := cs.Active.Exists(ctx, "block.block.claro_content")
	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, exists, "Claro's blocks are installed")

	// Uninstalling ban through an import removes it from the site.
	assert.True(t, slices.Contains(enabled, "ban"), "ban is enabled")
	sync := config.NewMemoryStorage(config.DefaultCollection)
	if _, err := config.ReplaceStorageContents(ctx, cs.Active, sync, nil); err != nil {
		t.Fatal(err)
	}
	ext, _ := sync.Read(ctx, "core.extension")
	ext.Value("module").(*phparray.Array).Delete("ban")
	if _, err := sync.Write(ctx, "core.extension", ext); err != nil {
		t.Fatal(err)
	}
	runImport(t, cs, sync)
	enabled, _, err = site.EnabledModules(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	assert.False(t, slices.Contains(enabled, "ban"), "ban is uninstalled")

	// And installing it again through an import installs it.
	ext.Value("module").(*phparray.Array).Set("ban", int64(0))
	if _, err := sync.Write(ctx, "core.extension", ext); err != nil {
		t.Fatal(err)
	}
	runImport(t, cs, sync)
	enabled, _, err = site.EnabledModules(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, slices.Contains(enabled, "ban"), "ban is installed again")

	// A module that does not exist is refused by ConfigImportSubscriber.
	ext.Value("module").(*phparray.Array).Set("no_such_module", int64(0))
	if _, err := sync.Write(ctx, "core.extension", ext); err != nil {
		t.Fatal(err)
	}
	importer, err := cs.NewImporter(ctx, sync)
	if err != nil {
		t.Fatal(err)
	}
	err = importer.Import(ctx)
	assert.ErrorIs(t, err, config.ErrConfigImporter)
	assert.True(t, slices.Contains(importer.Errors(), `Unable to install the <em class="placeholder">no_such_module</em> module since it does not exist.`), "missing module error")
}
