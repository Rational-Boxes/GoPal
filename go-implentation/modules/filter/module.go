package filter

import (
	"context"

	"golang.org/x/net/html"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/filter"

// ServiceUninstallValidator is the filter.uninstall_validator service ID.
const ServiceUninstallValidator = "filter.uninstall_validator"

// SecureImageAlterFunc is hook_filter_secure_image_alter(): image is the <img> element of
// an image not hosted on the site.
type SecureImageAlterFunc func(ctx context.Context, image *html.Node) error

// HookFilterSecureImageAlter is hook_filter_secure_image_alter().
var HookFilterSecureImageAlter = sdk.DefineHook[SecureImageAlterFunc]("filter_secure_image_alter")

// FormatDisableFunc is hook_filter_format_disable().
type FormatDisableFunc func(ctx context.Context, format *FilterFormat) error

// HookFilterFormatDisable is hook_filter_format_disable().
var HookFilterFormatDisable = sdk.DefineHook[FormatDisableFunc]("filter_format_disable")

func init() {
	sdk.Bridge(HookFilterSecureImageAlter, func(ctx context.Context, fn SecureImageAlterFunc, args []any) (any, error) {
		image, _ := args[0].(*html.Node)
		return nil, fn(ctx, image)
	})
	sdk.Bridge(HookFilterFormatDisable, func(ctx context.Context, fn FormatDisableFunc, args []any) (any, error) {
		format, _ := args[0].(*FilterFormat)
		return nil, fn(ctx, format)
	})
}

// Module is the filter module as the host loads it (doc 03 §3).
type Module struct{ sdk.BaseModule }

// New is the module; the static registry and the plugin shim (plugin/main.go) both call it.
func New() sdk.Module { return &Module{sdk.BaseModule{ModName: "filter", ModPath: Path}} }

// Namespaces lists the plugin namespaces of the host's enabled modules (container.namespaces);
// the host sets it as the "container.namespaces" service ([]string). Without it the filter
// module's own namespace is used.
const ServiceNamespaces = "container.namespaces"

// Register declares what filter.services.yml and FilterHooks declare in Drupal. The
// filter_format entity type (FilterFormatEntityType), the processed_text element
// (ProcessedText) and the FilterFormat data type are wired by the host: the sdk has no entity
// type, element or data type registration yet.
func (m *Module) Register(r *sdk.Registrar) error {
	// plugin.manager.filter: parent default_plugin_manager.
	sdk.Provide(r, ServicePluginManager, func(c *sdk.Container) (*FilterPluginManager, error) {
		namespaces := []string{Namespace}
		if ns, err := sdk.Get[[]string](c, ServiceNamespaces); err == nil {
			namespaces = ns
		}
		var alterer plugin.Alterer
		if a, err := sdk.Get[plugin.Alterer](c, "module_handler"); err == nil {
			alterer = a
		}
		fc := &Container{}
		if mh, err := sdk.Get[interface {
			Alter(ctx context.Context, kind string, data, context1, context2 any) error
		}](c, "module_handler"); err == nil {
			fc.ModuleHandler = mh
		}
		return NewFilterPluginManager(namespaces, alterer, fc), nil
	})
	// filter.uninstall_validator.
	sdk.Provide(r, ServiceUninstallValidator, func(c *sdk.Container) (*FilterUninstallValidator, error) {
		manager, err := sdk.Get[*FilterPluginManager](c, ServicePluginManager)
		if err != nil {
			return nil, err
		}
		types, err := sdk.Get[entity.EntityTypeManagerInterface](c, "entity_type.manager")
		if err != nil {
			return nil, err
		}
		return &FilterUninstallValidator{Manager: manager, EntityTypes: types}, nil
	})
	// Drupal\filter\FilterFormatRepositoryInterface.
	sdk.Provide(r, ServiceFormatRepository, func(c *sdk.Container) (*FilterFormatRepository, error) {
		types, err := sdk.Get[entity.EntityTypeManagerInterface](c, "entity_type.manager")
		if err != nil {
			return nil, err
		}
		cf, _ := sdk.Get[*config.Factory](c, ServiceConfigFactory)
		return &FilterFormatRepository{EntityTypes: types, ConfigFactory: cf}, nil
	})
	// FilterHooks::filterSecureImageAlter().
	sdk.Implement(r, HookFilterSecureImageAlter, func(_ context.Context, image *html.Node) error {
		FilterSecureImageAlter("/", func(s string) string { return s })(image)
		return nil
	})
	return nil
}

var _ PluginManager = (*FilterPluginManager)(nil)
