package filter

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ServiceFormatRepository is the service ID of the format repository
// (Drupal\filter\FilterFormatRepositoryInterface).
const ServiceFormatRepository = `Drupal\filter\FilterFormatRepositoryInterface`

// loadEnabledFormats is loadByProperties(['status' => TRUE]) sorted by ConfigEntityBase::sort.
func loadEnabledFormats(ctx context.Context, types entity.EntityTypeManagerInterface) ([]*FilterFormat, error) {
	storage, err := types.Storage("filter_format")
	if err != nil {
		return nil, err
	}
	list, err := storage.LoadByProperties(ctx, phparray.Of("status", true))
	if err != nil {
		return nil, err
	}
	out := make([]*FilterFormat, 0, len(list))
	for _, e := range list {
		if f, ok := e.(*FilterFormat); ok {
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(a, b *FilterFormat) int { return cfgentity.Sort(a, b) })
	return out, nil
}

// FilterFormatRepository is Drupal\filter\FilterFormatRepository.
//
// adapt: the cache.memory/cache.default chain is a per-repository memory cache keyed like
// PHP's (filter_formats:all:<langcode>, filter_formats:user:<uid>:<langcode>), cleared with
// Reset(); the 'filter_format' list cache tag invalidation is the caller's Reset().
type FilterFormatRepository struct {
	EntityTypes   entity.EntityTypeManagerInterface
	ConfigFactory *config.Factory
	// CurrentUser is current_user; Langcode the current language's ID ("" is "en").
	CurrentUser func(ctx context.Context) sdk.Account
	Langcode    func(ctx context.Context) string

	mu    sync.Mutex
	cache map[string][]*FilterFormat
}

// Reset empties the repository cache (the filter_format_list tag invalidation).
func (r *FilterFormatRepository) Reset() {
	r.mu.Lock()
	r.cache = nil
	r.mu.Unlock()
}

func (r *FilterFormatRepository) langcode(ctx context.Context) string {
	if r.Langcode != nil {
		return r.Langcode(ctx)
	}
	return "en"
}

func (r *FilterFormatRepository) cached(cid string) ([]*FilterFormat, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	list, ok := r.cache[cid]
	return list, ok
}

func (r *FilterFormatRepository) store(cid string, list []*FilterFormat) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cache == nil {
		r.cache = map[string][]*FilterFormat{}
	}
	r.cache[cid] = list
}

// AllFormats is getAllFormats(): the enabled formats, sorted.
func (r *FilterFormatRepository) AllFormats(ctx context.Context) ([]*FilterFormat, error) {
	cid := "filter_formats:all:" + r.langcode(ctx)
	if list, ok := r.cached(cid); ok {
		return list, nil
	}
	list, err := loadEnabledFormats(ctx, r.EntityTypes)
	if err != nil {
		return nil, err
	}
	r.store(cid, list)
	return list, nil
}

// FormatsForAccount is getFormatsForAccount(): the formats the account may use.
func (r *FilterFormatRepository) FormatsForAccount(ctx context.Context, account sdk.Account) ([]*FilterFormat, error) {
	cid := "filter_formats:user:" + phparray.ScalarString(account.ID()) + ":" + r.langcode(ctx)
	if list, ok := r.cached(cid); ok {
		return list, nil
	}
	all, err := r.AllFormats(ctx)
	if err != nil {
		return nil, err
	}
	var out []*FilterFormat
	for _, f := range all {
		result, err := f.Access(ctx, "use", account)
		if err != nil {
			return nil, err
		}
		if result.IsAllowed() {
			out = append(out, f)
		}
	}
	r.store(cid, out)
	return out, nil
}

// FormatsByRole is getFormatsByRole().
func (r *FilterFormatRepository) FormatsByRole(ctx context.Context, roleID string) ([]*FilterFormat, error) {
	all, err := r.AllFormats(ctx)
	if err != nil {
		return nil, err
	}
	var out []*FilterFormat
	for _, f := range all {
		roles, err := f.Roles(ctx)
		if err != nil {
			return nil, err
		}
		if roles.Has(roleID) {
			out = append(out, f)
		}
	}
	return out, nil
}

// DefaultFormat is getDefaultFormat(): the first format the account (nil: the current
// user) may use; nil (PHP's FALSE from reset()) when there is none.
func (r *FilterFormatRepository) DefaultFormat(ctx context.Context, account sdk.Account) (*FilterFormat, error) {
	if account == nil && r.CurrentUser != nil {
		account = r.CurrentUser(ctx)
	}
	formats, err := r.FormatsForAccount(ctx, account)
	if err != nil || len(formats) == 0 {
		return nil, err
	}
	return formats[0], nil
}

// FallbackFormatID is getFallbackFormatId().
func (r *FilterFormatRepository) FallbackFormatID(ctx context.Context) (any, error) {
	return FallbackFormatID(ctx, r.ConfigFactory)
}

// Permissions is FilterPermissions::permissions(): "use text format <id>" for every enabled
// format but the fallback. url gives $format->toUrl()->toString() (nil: the edit-form path).
func Permissions(ctx context.Context, types entity.EntityTypeManagerInterface, url func(f *FilterFormat) string) (*phparray.Array, error) {
	permissions := phparray.New()
	formats, err := loadEnabledFormats(ctx, types)
	if err != nil {
		return nil, err
	}
	for _, format := range formats {
		permission, err := format.PermissionName(ctx)
		if err != nil {
			return nil, err
		}
		if permission == "" {
			continue
		}
		href := "/admin/config/content/formats/manage/" + format.FormatID()
		if url != nil {
			href = url(format)
		}
		title, err := crender.PlaceholderFormat(`Use the <a href=":url">@label</a> text format`,
			crender.Args{":url": href, "@label": phparray.ScalarString(format.Label())}, nil)
		if err != nil {
			return nil, err
		}
		permissions.Set(permission, phparray.Of(
			"title", title,
			"description", phparray.Of(
				"#prefix", "<em>",
				"#markup", "Warning: This permission may have security implications depending on how the text format is configured.",
				"#suffix", "</em>",
			),
			// This permission is generated on behalf of $format text format, therefore add
			// this text format as a config dependency.
			"dependencies", phparray.Of("config", phparray.List(format.ConfigDependencyName())),
		))
	}
	return permissions, nil
}

// FilterUninstallValidator is Drupal\filter\FilterUninstallValidator: a module whose filter
// is enabled in an enabled format cannot be uninstalled.
type FilterUninstallValidator struct {
	Manager     PluginManager
	EntityTypes entity.EntityTypeManagerInterface
}

// Validate is validate().
func (v *FilterUninstallValidator) Validate(ctx context.Context, module string) ([]crender.Markup, error) {
	var reasons []crender.Markup
	// Get filter plugins supplied by this module.
	var plugins []string
	for id, def := range v.Manager.Definitions().All() {
		d, _ := def.(*phparray.Array)
		if d != nil && phparray.LooseEqual(d.Value("provider"), module) {
			plugins = append(plugins, phparray.ScalarString(id))
		}
	}
	if len(plugins) == 0 {
		return reasons, nil
	}
	formats, err := loadEnabledFormatsUnsorted(ctx, v.EntityTypes)
	if err != nil {
		return nil, err
	}
	var usedIn []string
	for _, format := range formats {
		c, err := format.FilterCollection()
		if err != nil {
			return nil, err
		}
		for _, id := range plugins {
			if !c.Has(id) {
				continue
			}
			f, err := c.Filter(id)
			if err != nil {
				return nil, err
			}
			if f.Filter().Status {
				usedIn = append(usedIn, phparray.ScalarString(format.Label()))
				break
			}
		}
	}
	if len(usedIn) > 0 {
		reasons = append(reasons, crender.NewFormattableMarkup("Provides a filter plugin that is in use in the following filter formats: %formats",
			crender.Args{"%formats": strings.Join(usedIn, ", ")}))
	}
	return reasons, nil
}

// loadEnabledFormatsUnsorted is loadByProperties(['status' => TRUE]) in storage order.
func loadEnabledFormatsUnsorted(ctx context.Context, types entity.EntityTypeManagerInterface) ([]*FilterFormat, error) {
	storage, err := types.Storage("filter_format")
	if err != nil {
		return nil, err
	}
	list, err := storage.LoadByProperties(ctx, phparray.Of("status", true))
	if err != nil {
		return nil, err
	}
	out := make([]*FilterFormat, 0, len(list))
	for _, e := range list {
		if f, ok := e.(*FilterFormat); ok {
			out = append(out, f)
		}
	}
	return out, nil
}
