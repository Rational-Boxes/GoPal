package main

// Not ported Drupal tests: the config:* commands end to end on a throwaway database, and
// config:export compared with `drush config:export` of the reference site
// (testdata/drush_cex, recorded from Drupal 11.4.14 with the standard profile).

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// installedSite runs `gopal install` on a throwaway database and returns the flags that
// reach it.
func installedSite(t *testing.T) []string {
	t.Helper()
	opts := pgtest.Options(t)
	flags := []string{"-db-host", phparray.ScalarString(opts.Value("host")), "-db-name", phparray.ScalarString(opts.Value("database")),
		"-db-user", phparray.ScalarString(opts.Value("username")), "-drupal-root", testkit.DrupalRoot(t)}
	t.Setenv("GOPAL_ADMIN_PASS", "secret")
	if err := install(append([]string{"-site-name", "Gopal test"}, flags...)); err != nil {
		t.Fatal(err)
	}
	return flags
}

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := configCommand(name, args, &out); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out.String())
	}
	return out.String()
}

func TestConfigCommands(t *testing.T) {
	flags := installedSite(t)
	assert.Same(t, "'system.site:name': 'Gopal test'\n", run(t, "config:get", append([]string{"system.site", "name"}, flags...)...))

	// config:set casts to the schema type: weight_select_max is an integer.
	run(t, "config:set", append([]string{"system.site", "weight_select_max", "50"}, flags...)...)
	run(t, "config:set", append([]string{"system.site", "slogan", "Hello"}, flags...)...)
	assert.Same(t, "'system.site:weight_select_max': 50\n", run(t, "config:get", append([]string{"system.site", "weight_select_max"}, flags...)...))
	var out bytes.Buffer
	err := configCommand("config:get", append([]string{"no.such"}, flags...), &out)
	assert.ErrorContains(t, err, "Config no.such does not exist")

	dir := filepath.Join(t.TempDir(), "sync")
	assert.Same(t, " [success] Configuration successfully exported to "+dir+".\n", run(t, "config:export", append(flags, "-dir", dir)...))
	for _, name := range []string{"core.extension.yml", "system.site.yml", "user.role.anonymous.yml", "block.block.claro_content.yml"} {
		_, err := os.Stat(filepath.Join(dir, name))
		assert.True(t, err == nil, name+" exported")
	}
	assert.Same(t, " [notice] The active configuration is identical to the configuration in the export directory ("+dir+").\n",
		run(t, "config:export", append(flags, "-dir", dir)...))

	// Change the export and import it.
	siteFile := filepath.Join(dir, "system.site.yml")
	b, err := os.ReadFile(siteFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(siteFile, bytes.Replace(b, []byte("slogan: Hello"), []byte("slogan: Imported"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "system.menu.footer.yml")); err != nil {
		t.Fatal(err)
	}
	assert.Same(t, ` +------------+--------------------+-----------+
 | Collection | Config             | Operation |
 +------------+--------------------+-----------+
 |            | system.site        | Update    |
 |            | system.menu.footer | Delete    |
 +------------+--------------------+-----------+
 [notice] Synchronized configuration: delete system.menu.footer.
 [notice] Synchronized configuration: update system.site.
 [notice] Finalizing configuration synchronization.
 [success] The configuration was imported successfully.
`, run(t, "config:import", append(flags, "-dir", dir)...))
	assert.Same(t, "'system.site:slogan': Imported\n", run(t, "config:get", append([]string{"system.site", "slogan"}, flags...)...))
	assert.Same(t, " [notice] There are no changes to import.\n", run(t, "config:import", append(flags, "-dir", dir)...))

	// A sync directory of another site is refused.
	b, _ = os.ReadFile(siteFile)
	other := regexp.MustCompile(`(?m)^uuid: .*$`).ReplaceAll(b, []byte("uuid: 00000000-0000-4000-8000-000000000000"))
	if err := os.WriteFile(siteFile, other, 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	err = configCommand("config:import", append(flags, "-dir", dir), &out)
	assert.ErrorContains(t, err, "The import failed due to the following reasons:\nSite UUID in source storage does not match the target storage.")

	// -partial imports one changed object and deletes nothing.
	partial := filepath.Join(t.TempDir(), "partial")
	if err := os.MkdirAll(partial, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(partial, "system.site.yml"), bytes.Replace(b, []byte("slogan: Imported"), []byte("slogan: Partial"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "config:import", append(flags, "-dir", partial, "-partial")...)
	assert.Same(t, "'system.site:slogan': Partial\n", run(t, "config:get", append([]string{"system.site", "slogan"}, flags...)...))
}

// TestConfigExportCompat compares config:export's files with drush's for the objects both
// sites install from the same defaults. Site-specific values are normalised: UUIDs, and
// system.site's name, mail and front page (the standard profile sets /node).
func TestConfigExportCompat(t *testing.T) {
	flags := installedSite(t)
	dir := filepath.Join(t.TempDir(), "sync")
	run(t, "config:export", append(flags, "-dir", dir)...)
	uuid := regexp.MustCompile(`(?m)^uuid: [0-9a-f-]+$`)
	site := regexp.MustCompile(`(?m)^(name|mail): .*$|^  front: .*$`)
	files, err := filepath.Glob("testdata/drush_cex/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatal("no reference files", err)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			want, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, filepath.Base(f)))
			if err != nil {
				t.Fatal(err)
			}
			n := func(b []byte) string {
				s := uuid.ReplaceAllString(string(b), "uuid: UUID")
				return site.ReplaceAllString(s, "$1: SITE")
			}
			assert.Same(t, n(want), n(got))
		})
	}
}
