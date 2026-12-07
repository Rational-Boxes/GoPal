package filtertest

import (
	"context"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// Kernel is a KernelTestBase kernel with the filter module (and optionally filter_test and
// user) enabled: entitytest's kernel plus the filter_format (and user_role) entity types,
// plugin.manager.filter, the processed_text element in a renderer, the format repository
// and a config installer reading the modules' config/install directories.
type Kernel struct {
	*entitytest.Kernel
	// Filters is plugin.manager.filter.
	Filters *filter.FilterPluginManager
	// ProcessedText is the processed_text element; Renderer the renderer it is in.
	ProcessedText *filter.ProcessedText
	Renderer      *render.Renderer
	// FormatRepository is the Drupal\filter\FilterFormatRepositoryInterface service.
	FormatRepository *filter.FilterFormatRepository
	// ConfigInstaller is config.installer.
	ConfigInstaller *config.ConfigInstaller
	// Messages are the messenger's status messages (filter_test's hooks add them); Alerts
	// the filter logger channel's alerts.
	Messages []string
	Alerts   []string
	// Enabled are the enabled modules.
	Enabled []string
}

// EntityTypes are the entity types the modules add to the kernel: filter_format, and
// user_role for "user".
func EntityTypes(t testing.TB, modules []string) []entity.EntityTypeInterface {
	t.Helper()
	ft, err := filter.FilterFormatEntityType()
	if err != nil {
		t.Fatal(err)
	}
	types := []entity.EntityTypeInterface{ft}
	if slices.Contains(modules, "user") {
		types = append(types, user.RoleEntityTypeDefinition())
	}
	return types
}

// NewKernel builds the kernel of $modules. "filter" is always enabled; "filter_test" adds
// the fixture module's plugins, hooks and namespace; "user" adds the user_role entity type.
func NewKernel(t testing.TB, modules []string, extra ...entity.EntityTypeInterface) *Kernel {
	t.Helper()
	return Attach(entitytest.NewKernel(t, append(EntityTypes(t, modules), extra...)...), modules)
}

// Attach adds the filter module's services to ek, an entity test kernel created with
// EntityTypes(modules) (FieldKernelTestBase's kernel for the text module's tests).
func Attach(ek *entitytest.Kernel, modules []string) *Kernel {
	t := ek.T
	k := &Kernel{Kernel: ek, Enabled: slices.Clone(ek.Modules.Modules)}
	for _, m := range append([]string{"filter"}, modules...) {
		if !slices.Contains(k.Enabled, m) {
			k.Enabled = append(k.Enabled, m)
		}
	}
	ek.Modules.Modules = k.Enabled
	// The filter module's data type (filter_format) joins the typed data manager's.
	ek.TypedData.PluginManager().Discovery = plugin.NewAttributeClassDiscovery(typeddata.DataTypePluginSubdir,
		[]string{typeddata.CoreNamespace, field.CoreNamespace, entity.TypedDataNamespace, `Drupal\Core\Validation`, entitytest.Namespace, filter.Namespace})
	// The field item data types (field_item:*) are derived on top of the new discovery.
	field.AttachFieldItemDeriver(ek.TypedData, ek.FieldTypes)

	namespaces := []string{filter.Namespace}
	if slices.Contains(modules, "filter_test") {
		namespaces = append(namespaces, Namespace)
		k.registerHooks()
	}
	logger := func(_ context.Context, message string, args map[string]any) {
		k.Alerts = append(k.Alerts, formatLog(message, args))
	}
	k.Filters = filter.NewFilterPluginManager(namespaces, nil, &filter.Container{ModuleHandler: ek.Modules, BasePath: "/", Logger: logger})
	ek.Services.Extra[filter.ServicePluginManager] = k.Filters
	k.FormatRepository = &filter.FilterFormatRepository{EntityTypes: ek.EntityTypes, ConfigFactory: ek.ConfigFactory}
	ek.Services.Extra[filter.ServiceFormatRepository] = k.FormatRepository
	if services, ok := ek.TypedData.Container.(validation.ServiceMap); ok {
		services[filter.ServiceFormatRepository] = k.FormatRepository
	}
	k.ProcessedText = &filter.ProcessedText{ConfigFactory: ek.ConfigFactory, EntityTypes: ek.EntityTypes, Logger: logger}
	callbacks := k.ProcessedText.Callbacks()
	callbacks[CallbackRenderDynamicThing] = render.LazyBuilderFunc(func(_ context.Context, args []any) (*phparray.Array, error) {
		return RenderDynamicThing(phparray.ScalarString(args[0])), nil
	})
	callbacks[CallbackRenderStaticThing] = render.LazyBuilderFunc(func(context.Context, []any) (*phparray.Array, error) {
		return RenderStaticThing(), nil
	})
	k.Renderer = &render.Renderer{
		ElementInfo: &render.ElementInfoManager{Types: map[string]render.ElementType{"processed_text": k.ProcessedText.ElementType()}},
		Callbacks:   callbacks,
		// renderer.config required_cache_contexts (core.services.yml).
		RequiredCacheContexts: []string{"languages:language_interface", "theme", "user.permissions"},
	}
	ek.Services.Extra["renderer"] = k.Renderer

	manager, _ := ek.Services.Extra["config.manager"].(*cfgentity.EntityConfigManager)
	k.ConfigInstaller = &config.ConfigInstaller{
		Factory: ek.ConfigFactory,
		Active:  ek.Config,
		Manager: manager.ConfigManager,
		Extension: func(_, name string) fs.FS {
			dir := configtest.ModuleDir(t, name)
			if dir == "" {
				return nil
			}
			return os.DirFS(dir)
		},
		EnabledExtensions: func(context.Context) ([]string, error) {
			return append([]string{"core"}, k.Enabled...), nil
		},
	}
	return k
}

// InstallConfig is installConfig($modules): the modules' config/install.
func (k *Kernel) InstallConfig(modules ...string) {
	k.T.Helper()
	for _, m := range modules {
		if err := k.ConfigInstaller.InstallDefaultConfig(k.Ctx, "module", m); err != nil {
			k.T.Fatalf("installConfig(%s): %v", m, err)
		}
	}
	k.FormatRepository.Reset()
}

// registerHooks are FilterTestHooks.
func (k *Kernel) registerHooks() {
	for _, h := range []struct{ hook, message string }{
		{"filter_format_insert", "hook_filter_format_insert invoked."},
		{"filter_format_update", "hook_filter_format_update invoked."},
		{"filter_format_disable", "hook_filter_format_disable invoked."},
	} {
		message := h.message
		k.Modules.On("filter_test", h.hook, func(...any) (any, error) {
			k.Messages = append(k.Messages, message)
			return nil, nil
		})
	}
}

// FormatStorage is the filter_format storage.
func (k *Kernel) FormatStorage() entity.StorageInterface {
	k.T.Helper()
	s, err := k.EntityTypes.Storage("filter_format")
	if err != nil {
		k.T.Fatal(err)
	}
	return s
}

// CreateFormat is FilterFormat::create($values).
func (k *Kernel) CreateFormat(values *phparray.Array) *filter.FilterFormat {
	k.T.Helper()
	e, err := k.FormatStorage().Create(k.Ctx, values)
	if err != nil {
		k.T.Fatal(err)
	}
	return e.(*filter.FilterFormat)
}

// LoadFormat is FilterFormat::load($id) (nil when missing), from a reset cache.
func (k *Kernel) LoadFormat(id string) *filter.FilterFormat {
	k.T.Helper()
	f, err := filter.LoadFormat(k.Ctx, k.EntityTypes, id)
	if err != nil {
		k.T.Fatal(err)
	}
	return f
}

func formatLog(message string, args map[string]any) string {
	for key, v := range args {
		message = strings.ReplaceAll(message, key, phparray.ScalarString(v))
	}
	return message
}
