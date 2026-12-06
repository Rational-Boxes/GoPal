package extension_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestExtensionDiscoveryPHP replays testdata/discovery_edge.json: a crafted tree (origin
// overrides, profile nesting and weights, type: line variants, hidden, skipped and ignored
// directories, invalid names) scanned by Drupal's ExtensionDiscovery without an info
// parser. Drupal's own tree was also compared once, with and without the parser and with
// three sets of profile directories: identical, order included.
func TestExtensionDiscoveryPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/discovery_edge.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Files map[string]string `json:"files"`
		Cases []struct {
			Name        string `json:"name"`
			ProfileDirs []struct {
				Key  string `json:"key"`
				Path string `json:"path"`
			} `json:"profile_dirs"`
			Tests  bool                       `json:"tests"`
			Ignore []string                   `json:"ignore"`
			Result map[string][][]interface{} `json:"result"`
		} `json:"cases"`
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
	for _, c := range doc.Cases {
		t.Run(c.Name, func(t *testing.T) {
			dirs := []extension.ProfileDirectory{}
			for _, p := range c.ProfileDirs {
				dirs = append(dirs, extension.ProfileDirectory{Key: p.Key, Path: p.Path})
			}
			d := extension.NewExtensionDiscovery(os.DirFS(dir), false, dirs, extension.DiscoveryOptions{SitePath: "sites/default", IgnoreDirectories: c.Ignore})
			for _, kind := range []string{"profile", "module", "theme", "theme_engine"} {
				list, err := d.ScanTests(kind, c.Tests)
				if !assert.NoError(t, err) {
					return
				}
				got := [][]interface{}{}
				for _, e := range list {
					var fn interface{}
					if e.ExtensionFilename() != "" {
						fn = e.ExtensionFilename()
					}
					got = append(got, []interface{}{e.Name(), e.Pathname(), fn, e.Value("subpath"), e.Value("origin")})
				}
				want := c.Result[kind]
				if want == nil {
					want = [][]interface{}{}
				}
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(want)
				assert.Same(t, string(w), string(g), kind)
			}
		})
	}
}
