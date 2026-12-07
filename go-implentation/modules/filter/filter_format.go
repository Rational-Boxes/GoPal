package filter

import (
	"context"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The filter_format entity type's classes.
const (
	ClassFilterFormat                     = `Drupal\filter\Entity\FilterFormat`
	ClassFilterFormatAccessControlHandler = `Drupal\filter\FilterFormatAccessControlHandler`
	InterfaceFilterFormat                 = `Drupal\filter\FilterFormatInterface`
)

// The service IDs FilterFormat reads from the entity services.
const (
	ServicePluginManager = "plugin.manager.filter"
	ServiceConfigFactory = "config.factory"
)

// ErrLogic is the LogicException FilterFormat::disable() throws.
var ErrLogic = entity.ErrLogic

func tr(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// FilterFormatEntityType is the #[ConfigEntityType] attribute of FilterFormat.
func FilterFormatEntityType() (*cfgentity.ConfigEntityType, error) {
	return cfgentity.NewConfigEntityType(phparray.Of(
		"id", "filter_format",
		"class", ClassFilterFormat,
		"provider", "filter",
		"label", tr("Text format"),
		"label_collection", tr("Text formats"),
		"label_singular", tr("text format"),
		"label_plural", tr("text formats"),
		"config_prefix", "format",
		"static_cache", true,
		"entity_keys", phparray.Of("id", "format", "label", "name", "weight", "weight", "status", "status"),
		"handlers", phparray.Of(
			"form", phparray.Of(
				"add", `Drupal\filter\FilterFormatAddForm`,
				"edit", `Drupal\filter\FilterFormatEditForm`,
				"disable", `Drupal\filter\Form\FilterDisableForm`,
				"enable", `Drupal\filter\Form\FilterEnableForm`,
			),
			"list_builder", `Drupal\filter\FilterFormatListBuilder`,
			"access", ClassFilterFormatAccessControlHandler,
		),
		"links", phparray.Of(
			"edit-form", "/admin/config/content/formats/manage/{filter_format}",
			"disable", "/admin/config/content/formats/manage/{filter_format}/disable",
			"enable", "/admin/config/content/formats/manage/{filter_format}/enable",
		),
		"admin_permission", "administer filters",
		"label_count", phparray.Of("singular", "@count text format", "plural", "@count text formats"),
		"config_export", phparray.List("name", "format", "weight", "roles", "filters"),
	))
}

func init() {
	entity.RegisterClass(entity.Class{Name: ClassFilterFormat, Parent: cfgentity.ClassConfigEntityBase,
		Interfaces: []string{InterfaceFilterFormat, `Drupal\Core\Entity\EntityWithPluginCollectionInterface`},
		New: func(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
			return NewFilterFormat(values, entityTypeID, s)
		},
	})
	entity.RegisterClass(entity.Class{Name: ClassFilterFormatAccessControlHandler, Parent: entity.ClassEntityAccessControlHandler,
		Handler: func(s *entity.Services, et entity.EntityTypeInterface) (any, error) {
			h := NewFilterFormatAccessControlHandler(et)
			h.SetModuleHandler(s.ModuleHandler)
			return h, nil
		},
	})
}

// FilterFormat is Drupal\filter\Entity\FilterFormat: a text format.
type FilterFormat struct {
	cfgentity.ConfigEntityBase
	filterCollection *FilterPluginCollection
}

// filterFormatDefaults are FilterFormat's declared property defaults.
func filterFormatDefaults() *phparray.Array {
	return phparray.Of("format", nil, "name", nil, "weight", int64(0), "roles", nil, "filters", phparray.New())
}

// NewFilterFormat is `new FilterFormat($values, 'filter_format')`.
func NewFilterFormat(values *phparray.Array, entityTypeID string, s *entity.Services) *FilterFormat {
	f := &FilterFormat{}
	f.InitConfig(f, filterFormatDefaults(), values, entityTypeID, s)
	return f
}

// PostClone drops the plugin collection of the copy (PHP clones share it until it is
// rebuilt; a fresh collection gives the same filters).
func (f *FilterFormat) PostClone() {
	f.ConfigEntityBase.PostClone()
	f.filterCollection = nil
}

// ID is id(): the format machine name.
func (f *FilterFormat) ID() any { return f.Property("format") }

// FormatID is the format ID as a string.
func (f *FilterFormat) FormatID() string { return phparray.ScalarString(f.ID()) }

func (f *FilterFormat) pluginManager() PluginManager {
	m, _ := f.Services().Service(ServicePluginManager).(PluginManager)
	return m
}

func (f *FilterFormat) filtersProperty() *phparray.Array {
	a, _ := f.Property("filters").(*phparray.Array)
	if a == nil {
		a = phparray.New()
		f.SetProperty("filters", a)
	}
	return a
}

// FilterCollection is filters(): the sorted filter plugin collection.
func (f *FilterFormat) FilterCollection() (*FilterPluginCollection, error) {
	if f.filterCollection == nil {
		m := f.pluginManager()
		if m == nil {
			return nil, entity.Errorf(entity.ErrLogic, "the %s service is not available", ServicePluginManager)
		}
		c := NewFilterPluginCollection(m, f.filtersProperty())
		if err := c.Sort(); err != nil {
			return nil, err
		}
		f.filterCollection = c
	}
	return f.filterCollection, nil
}

// Filters is filters() iterated: every filter, in order.
func (f *FilterFormat) Filters() ([]FilterInterface, error) {
	c, err := f.FilterCollection()
	if err != nil {
		return nil, err
	}
	return c.Filters()
}

// Filter is filters($instance_id).
func (f *FilterFormat) Filter(instanceID string) (FilterInterface, error) {
	c, err := f.FilterCollection()
	if err != nil {
		return nil, err
	}
	return c.Filter(instanceID)
}

// PluginCollections is getPluginCollections().
func (f *FilterFormat) PluginCollections() []cfgentity.PluginCollection {
	c, err := f.FilterCollection()
	if err != nil {
		return nil
	}
	return []cfgentity.PluginCollection{{Key: "filters", Collection: c}}
}

// SetFilterConfig is setFilterConfig().
func (f *FilterFormat) SetFilterConfig(instanceID string, configuration *phparray.Array) (*FilterFormat, error) {
	f.filtersProperty().Set(instanceID, configuration)
	if f.filterCollection != nil {
		if err := f.filterCollection.SetInstanceConfiguration(instanceID, configuration); err != nil {
			return f, err
		}
	}
	return f, nil
}

// ToArray is toArray(): 'roles' is only used during install and never saved.
func (f *FilterFormat) ToArray() (*phparray.Array, error) {
	properties, err := f.ConfigEntityBase.ToArray()
	if err != nil {
		return nil, err
	}
	properties.Delete("roles")
	return properties, nil
}

// Disable is disable(): the fallback format cannot be disabled; hook_filter_format_disable()
// is invoked.
func (f *FilterFormat) Disable() cfgentity.ConfigEntityInterface {
	_, _ = f.DisableCtx(context.Background())
	return f
}

// DisableCtx is disable() with its errors.
func (f *FilterFormat) DisableCtx(ctx context.Context) (*FilterFormat, error) {
	fallback, err := f.IsFallbackFormat(ctx)
	if err != nil {
		return f, err
	}
	if fallback {
		return f, entity.Errorf(entity.ErrLogic, "The fallback text format '%s' cannot be disabled.", f.FormatID())
	}
	f.ConfigEntityBase.Disable()
	if mh := f.Services().ModuleHandler; mh != nil {
		if _, err := mh.InvokeAll(ctx, "filter_format_disable", f); err != nil {
			return f, err
		}
	}
	return f, nil
}

// PreSave is preSave(): filters are sorted by key and completed with their id and provider;
// the name is trimmed.
func (f *FilterFormat) PreSave(ctx context.Context, storage entity.StorageInterface) error {
	if err := f.ConfigEntityBase.PreSave(ctx, storage); err != nil {
		return err
	}
	if !f.IsSyncing() {
		filters := f.filtersProperty()
		keys := filters.Keys()
		sort.SliceStable(keys, func(i, j int) bool { return phparray.Compare(keys[i], keys[j]) < 0 })
		sorted := phparray.New()
		for _, k := range keys {
			conf, _ := filters.Value(k).(*phparray.Array)
			if conf == nil {
				conf = phparray.New()
			} else {
				conf = conf.Copy()
			}
			id := phparray.ScalarString(k)
			if conf.Value("id") == nil {
				conf.Set("id", id)
			}
			if conf.Value("provider") == nil {
				filter, err := f.Filter(id)
				if err != nil {
					return err
				}
				conf.Set("provider", filter.Filter().PluginDefinition().Value("provider"))
			}
			sorted.Set(k, conf)
		}
		f.SetProperty("filters", sorted)
	}
	f.SetProperty("name", strings.TrimSpace(phparray.ScalarString(f.Label())))
	return nil
}

// PostSave is postSave(): a new format with roles grants its permission to them.
func (f *FilterFormat) PostSave(ctx context.Context, storage entity.StorageInterface, update bool) error {
	if err := f.ConfigEntityBase.PostSave(ctx, storage, update); err != nil {
		return err
	}
	if update || f.IsSyncing() {
		return nil
	}
	roles, _ := f.Get("roles").(*phparray.Array)
	if roles == nil || roles.Len() == 0 {
		return nil
	}
	permission, err := f.PermissionName(ctx)
	if err != nil || permission == "" {
		return err
	}
	return changeRolePermissions(ctx, f.Services(), roles, permission)
}

// roleEntity is the part of Drupal\user\RoleInterface the filter module uses.
type roleEntity interface {
	entity.EntityInterface
	HasPermission(permission string) bool
}

// changeRolePermissions is user_role_change_permissions() for every role: the roles listed
// get the permission, the others lose it.
func changeRolePermissions(ctx context.Context, s *entity.Services, roles *phparray.Array, permission string) error {
	if s == nil || s.EntityTypeManager == nil || !s.EntityTypeManager.HasDefinition("user_role") {
		return nil
	}
	storage, err := s.EntityTypeManager.Storage("user_role")
	if err != nil {
		return err
	}
	all, err := storage.LoadMultiple(ctx, nil)
	if err != nil {
		return err
	}
	for _, e := range all {
		enabled := false
		for _, r := range roles.Values() {
			if phparray.Identical(r, e.ID()) {
				enabled = true
			}
		}
		if err := setRolePermission(ctx, e, permission, enabled); err != nil {
			return err
		}
	}
	return nil
}

// setRolePermission grants or revokes a permission of a role entity (its permissions
// property, so that the user module need not be imported) and saves it.
func setRolePermission(ctx context.Context, e entity.EntityInterface, permission string, enabled bool) error {
	type granter interface{ HasPermission(string) bool }
	r, ok := e.(granter)
	if !ok || r.HasPermission(permission) == enabled {
		return nil
	}
	if enabled {
		if !callGrant(e, permission) {
			return nil
		}
	} else if !callRevoke(e, permission) {
		return nil
	}
	_, err := e.Save(ctx)
	return err
}

// callGrant and callRevoke call GrantPermission/RevokePermission whatever their result type
// is (user.Role returns *Role).
func callGrant(v any, permission string) bool {
	type permissionsProperty interface {
		Get(property string) any
		SetProperty(name string, value any)
	}
	p, ok := v.(permissionsProperty)
	if !ok {
		return false
	}
	list, _ := p.Get("permissions").(*phparray.Array)
	if list == nil {
		list = phparray.New()
	} else {
		list = list.Copy()
	}
	list.Append(permission)
	p.SetProperty("permissions", list)
	return true
}

func callRevoke(v any, permission string) bool {
	type permissionsProperty interface {
		Get(property string) any
		SetProperty(name string, value any)
	}
	p, ok := v.(permissionsProperty)
	if !ok {
		return false
	}
	list, _ := p.Get("permissions").(*phparray.Array)
	out := phparray.New()
	if list != nil {
		for _, x := range list.Values() {
			if phparray.ScalarString(x) != permission {
				out.Append(x)
			}
		}
	}
	p.SetProperty("permissions", out)
	return true
}

// configFactory is \Drupal::configFactory().
func configFactory(s *entity.Services) *config.Factory {
	cf, _ := s.Service(ServiceConfigFactory).(*config.Factory)
	return cf
}

// FallbackFormatID is \Drupal::config('filter.settings')->get('fallback_format') (nil when
// unset).
func FallbackFormatID(ctx context.Context, cf *config.Factory) (any, error) {
	if cf == nil {
		return nil, nil
	}
	c, err := cf.Get(ctx, "filter.settings")
	if err != nil {
		return nil, err
	}
	return c.Get("fallback_format"), nil
}

// IsFallbackFormat is isFallbackFormat().
func (f *FilterFormat) IsFallbackFormat(ctx context.Context) (bool, error) {
	fallback, err := FallbackFormatID(ctx, configFactory(f.Services()))
	if err != nil {
		return false, err
	}
	return phparray.LooseEqual(f.ID(), fallback), nil
}

// PermissionName is getPermissionName(): "" (FALSE) for the fallback format.
func (f *FilterFormat) PermissionName(ctx context.Context) (string, error) {
	fallback, err := f.IsFallbackFormat(ctx)
	if err != nil || fallback {
		return "", err
	}
	return "use text format " + f.FormatID(), nil
}

// FilterTypes is getFilterTypes(): the types of the enabled filters, unique.
func (f *FilterFormat) FilterTypes() ([]int, error) {
	filters, err := f.Filters()
	if err != nil {
		return nil, err
	}
	out := []int{}
	seen := map[int]bool{}
	for _, filter := range filters {
		if filter.Filter().Status {
			t := filter.Type()
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out, nil
}

// HTMLRestrictions is getHtmlRestrictions(): the intersection of the enabled HTML
// restrictor filters' restrictions; nil (FALSE) when no filter restricts HTML.
func (f *FilterFormat) HTMLRestrictions() (*phparray.Array, error) {
	c, err := f.FilterCollection()
	if err != nil {
		return nil, err
	}
	all, err := c.All()
	if err != nil {
		return nil, err
	}
	var restrictions *phparray.Array
	for _, v := range all.Values() {
		filter := v.(FilterInterface)
		if !filter.Filter().Status || filter.Type() != TypeHTMLRestrictor {
			continue
		}
		newRestrictions := filter.HTMLRestrictions()
		if newRestrictions == nil {
			continue
		}
		if restrictions == nil {
			restrictions = newRestrictions.Copy()
			continue
		}
		restrictions = intersectRestrictions(restrictions, newRestrictions)
	}
	return restrictions, nil
}

func intersectRestrictions(restrictions, newRestrictions *phparray.Array) *phparray.Array {
	if current, ok := restrictions.Value("allowed").(*phparray.Array); ok {
		newAllowed, _ := newRestrictions.Value("allowed").(*phparray.Array)
		if newAllowed == nil {
			newAllowed = phparray.New()
		}
		intersection := current.Copy()
		for _, k := range current.Keys() {
			tag := phparray.ScalarString(k)
			if !newAllowed.Has(k) {
				if tag == "*" {
					continue
				}
				intersection.Delete(k)
				continue
			}
			currentAttributes := intersection.Value(k)
			newAttributes := newAllowed.Value(k)
			ca, currentIsArray := currentAttributes.(*phparray.Array)
			na, newIsArray := newAttributes.(*phparray.Array)
			switch {
			case !currentIsArray && !phparray.ToBool(currentAttributes):
				continue
			case !currentIsArray && phparray.ToBool(currentAttributes) && (!phparray.ToBool(newAttributes) || newIsArray):
				intersection.Set(k, newAttributes)
			case currentIsArray && phparray.LooseEqual(newAttributes, false):
				intersection.Set(k, newAttributes)
			case currentIsArray && !newIsArray && phparray.LooseEqual(newAttributes, true):
				continue
			case phparray.LooseEqual(currentAttributes, newAttributes):
				continue
			default:
				out := phparray.New()
				for ak, av := range ca.All() {
					if na != nil && na.Has(ak) {
						out.Set(ak, phparray.ToBool(av) && phparray.ToBool(na.Value(ak)))
					}
				}
				intersection.Set(k, out)
			}
		}
		restrictions.Set("allowed", intersection)
	}
	if allowed, ok := restrictions.Value("allowed").(*phparray.Array); ok && allowed.Len() == 1 && allowed.Has("*") {
		restrictions.Set("allowed", phparray.New())
	}
	return restrictions
}

// RemoveFilter is removeFilter().
func (f *FilterFormat) RemoveFilter(instanceID string) {
	f.filtersProperty().Delete(instanceID)
	if f.filterCollection != nil {
		f.filterCollection.RemoveInstanceID(instanceID)
	}
}

// Roles is getRoles(): the labels of the roles that may use the format, by role ID.
func (f *FilterFormat) Roles(ctx context.Context) (*phparray.Array, error) {
	out := phparray.New()
	s := f.Services()
	if s == nil || s.EntityTypeManager == nil || !s.EntityTypeManager.HasDefinition("user_role") {
		return out, nil
	}
	storage, err := s.EntityTypeManager.Storage("user_role")
	if err != nil {
		return nil, err
	}
	roles, err := storage.LoadMultiple(ctx, nil)
	if err != nil {
		return nil, err
	}
	fallback, err := f.IsFallbackFormat(ctx)
	if err != nil {
		return nil, err
	}
	permission, err := f.PermissionName(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range roles {
		if fallback {
			out.Set(e.ID(), e.Label())
			continue
		}
		if permission == "" {
			return phparray.New(), nil
		}
		if r, ok := e.(roleEntity); ok && r.HasPermission(permission) {
			out.Set(e.ID(), e.Label())
		}
	}
	return out, nil
}

// OnDependencyRemoval is onDependencyRemoval(): disabled filters of a removed module are
// removed so the format can stay.
func (f *FilterFormat) OnDependencyRemoval(ctx context.Context, dependencies *phparray.Array) (bool, error) {
	changed, err := f.ConfigEntityBase.OnDependencyRemoval(ctx, dependencies)
	if err != nil {
		return false, err
	}
	filters, err := f.Filters()
	if err != nil {
		return false, err
	}
	modules, _ := dependencies.Value("module").(*phparray.Array)
	for _, filter := range filters {
		base := filter.Filter()
		if base.Status || modules == nil {
			continue
		}
		for _, m := range modules.Values() {
			if phparray.ScalarString(m) == base.Provider {
				f.RemoveFilter(filter.PluginID())
				changed = true
				break
			}
		}
	}
	return changed, nil
}

// CalculateDependencies is calculateDependencies(): only the configured filters add their
// providers (calculatePluginDependencies() is overridden).
func (f *FilterFormat) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	deps := phparray.New()
	if d, ok := f.Property("dependencies").(*phparray.Array); ok {
		if e, ok := d.Get("enforced"); ok {
			deps.Set("enforced", e)
		}
	}
	f.SetProperty("dependencies", deps)
	filters, err := f.Filters()
	if err != nil {
		return nil, err
	}
	configured := f.filtersProperty()
	for _, filter := range filters {
		if configured.Has(filter.PluginID()) {
			if err := f.CalculatePluginDependencies(ctx, filter); err != nil {
				return nil, err
			}
		}
	}
	for _, provider := range f.ThirdPartyProviders() {
		f.AddDependency("module", provider)
	}
	return f, nil
}

// FilterFormatAccessControlHandler is Drupal\filter\FilterFormatAccessControlHandler.
type FilterFormatAccessControlHandler struct {
	entity.EntityAccessControlHandler
}

// NewFilterFormatAccessControlHandler is new FilterFormatAccessControlHandler($entity_type).
func NewFilterFormatAccessControlHandler(et entity.EntityTypeInterface) *FilterFormatAccessControlHandler {
	h := &FilterFormatAccessControlHandler{}
	h.SetThis(h)
	h.Init(et)
	return h
}

// CheckAccess is checkAccess().
func (h *FilterFormatAccessControlHandler) CheckAccess(ctx context.Context, e entity.EntityInterface, operation string, account sdk.Account) (access.Result, error) {
	format, ok := e.(*FilterFormat)
	if !ok {
		return h.EntityAccessControlHandler.CheckAccess(ctx, e, operation, account)
	}
	fallback, err := format.IsFallbackFormat(ctx)
	if err != nil {
		return nil, err
	}
	// All users are allowed to use the fallback filter.
	if operation == "use" {
		if fallback {
			return access.Allowed(), nil
		}
		permission, err := format.PermissionName(ctx)
		if err != nil {
			return nil, err
		}
		return access.AllowedIfHasPermission(account, permission), nil
	}
	// The fallback format may not be disabled.
	if operation == "disable" && fallback {
		return access.Forbidden(), nil
	}
	// We do not allow filter formats to be deleted through the UI, because that would
	// render any content that uses them unusable.
	if operation == "delete" {
		return access.Forbidden(), nil
	}
	switch operation {
	case "disable", "update", "view", "enable":
		return h.EntityAccessControlHandler.CheckAccess(ctx, e, operation, account)
	}
	// No opinion.
	return access.Neutral(), nil
}
