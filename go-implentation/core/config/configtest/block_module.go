package configtest

import (
	"os"
	"path/filepath"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ClassBlock is the block module's Block config entity class.
const ClassBlock = `Drupal\block\Entity\Block`

// BlockPluginManager is plugin.manager.block of a kernel test with the system module:
// the block plugins the ported tests place. adapt: Gopal has no block plugin manager.
var BlockPluginManager = PluginManagerStub{
	"system_branding_block":   phparray.Of("id", "system_branding_block", "provider", "system"),
	"system_powered_by_block": phparray.Of("id", "system_powered_by_block", "provider", "system"),
	"local_tasks_block":       phparray.Of("id", "local_tasks_block", "provider", "core"),
}

// defaultThemeRegions are ThemeExtensionList::$defaults['regions'].
var defaultThemeRegions = []string{"sidebar_first", "sidebar_second", "content", "header", "primary_menu", "secondary_menu", "footer", "highlighted", "help", "page_top", "page_bottom", "breadcrumb"}

// ThemeHandler is the theme_handler service: the themes in core.extension.
type ThemeHandler struct{ k *Kernel }

// ThemeExists is themeExists().
func (h *ThemeHandler) ThemeExists(name string) bool {
	for _, th := range h.k.themes {
		if th == name {
			return true
		}
	}
	return false
}

// Regions is getTheme($theme)->listAllRegions() as region names (nil when the theme is
// not installed): the info file's regions, else ThemeExtensionList's defaults.
func (h *ThemeHandler) Regions(theme string) []string {
	if !h.ThemeExists(theme) {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(testkit.DrupalRoot(h.k.T), "core", "themes", theme, theme+".info.yml"))
	if err == nil {
		if info, err := serialization.YAMLDecode(string(raw)); err == nil {
			if regions, ok := info.(*phparray.Array).Value("regions").(*phparray.Array); ok {
				var out []string
				for _, k := range regions.Keys() {
					out = append(out, phparray.ScalarString(k))
				}
				return out
			}
		}
	}
	return defaultThemeRegions
}

func init() {
	// Block::validateRegion().
	validation.RegisterStaticCallable(ClassBlock, "validateRegion", func(region any, context validation.ExecutionContextInterface) {
		var theme any
		if root, ok := context.Root().(schema.TypedConfigInterface); ok {
			if e, err := root.Get("theme"); err == nil {
				theme = e.Value()
			}
		}
		if !phparray.ToBool(theme) {
			context.AddViolation("This block does not say which theme it appears in.", nil)
			return
		}
		var handler *ThemeHandler
		if root, ok := context.Root().(typeddata.TypedDataInterface); ok {
			if m, ok := root.TypedDataManager().(*schema.TypedConfigManager); ok && m.Container != nil {
				handler, _ = m.Container.Service("theme_handler").(*ThemeHandler)
			}
		}
		found := false
		if handler != nil {
			for _, r := range handler.Regions(phparray.ScalarString(theme)) {
				found = found || phparray.LooseEqual(r, region)
			}
		}
		if !found {
			context.AddViolation("This is not a valid region of the %theme theme.", phparray.Of("%theme", theme))
		}
	})
}
