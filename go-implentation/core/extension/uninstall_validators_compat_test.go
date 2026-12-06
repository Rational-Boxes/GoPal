package extension_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// infoModules is a module list over fixed info.
type infoModules struct{ info *phparray.Array }

func (m infoModules) Exists(_ context.Context, name string) (bool, error) {
	return m.info.Has(name), nil
}

// Get is get(): like ExtensionList::get(), an unknown module is an error.
func (m infoModules) Get(_ context.Context, name string) (*extension.Extension, error) {
	if !m.info.Has(name) {
		return nil, fmt.Errorf("The module %s does not exist.: %w", name, extension.ErrUnknownExtension)
	}
	e := extension.NewExtension(os.DirFS("."), "module", "modules/"+name+"/"+name+".info.yml", "")
	e.Info, _ = m.info.Value(name).(*phparray.Array)
	return e, nil
}

// TestUninstallValidatorsPHP replays testdata/uninstall_validators.json.
func TestUninstallValidatorsPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/uninstall_validators.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Themes      json.RawMessage `json:"themes"`
		Modules     json.RawMessage `json:"modules"`
		Checks      []string        `json:"checks"`
		AfterImport [][]string      `json:"after_import"`
		Result      struct {
			Validate []struct {
				Module   string   `json:"module"`
				Required []string `json:"required"`
				Themes   []string `json:"themes"`
			} `json:"validate"`
			Import [][]string `json:"import"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	modules := infoModules{toPHP(doc.Modules).(*phparray.Array)}
	themes := &prophesizedThemes{info: toPHP(doc.Themes).(*phparray.Array)}
	required := extension.NewRequiredModuleUninstallValidator(translationstub.New(), modules)
	byThemes := extension.NewModuleRequiredByThemesUninstallValidator(translationstub.New(), modules, themes)
	for i, module := range doc.Checks {
		want := doc.Result.Validate[i]
		got, err := required.Validate(ctx, module)
		assert.NoError(t, err)
		assert.Equal(t, want.Required, markupStrings(got), module, "required")
		got, err = byThemes.Validate(ctx, module)
		assert.NoError(t, err)
		assert.Equal(t, want.Themes, markupStrings(got), module, "themes")
	}
	for i, installed := range doc.AfterImport {
		storage := config.NewMemoryStorage("")
		names := phparray.New()
		for _, n := range installed {
			names.Set(n, int64(0))
		}
		_, _ = storage.Write(ctx, "core.extension", phparray.Of("module", phparray.New(), "theme", names))
		got, err := byThemes.ValidateConfigImport(ctx, "mod", storage)
		assert.NoError(t, err)
		assert.Equal(t, doc.Result.Import[i], markupStrings(got), installed)
	}
}
