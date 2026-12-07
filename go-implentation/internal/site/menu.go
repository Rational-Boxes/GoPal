package site

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The menu link system (Drupal\Core\Menu): static links of the enabled modules'
// *.links.menu.yml in the menu_tree table, and the administrative pages built from them.
//
// Deviations: the cache.menu bin is a memory backend (one per site, it also invalidates the
// tags); core.menu.static_menu_link_overrides lives in a memory config storage, so overrides
// do not survive a restart (nothing in Gopal writes them yet). The tree is rebuilt when the
// site starts, which is when Gopal builds its router (Drupal rebuilds the menu links on
// RoutingEvents::FINISHED), and by Install and InstallModule/UninstallModule.

// MenuTreeTable is the menu tree storage's table.
const MenuTreeTable = "menu_tree"

// menuClock is the cache bin's request time.
type menuClock struct{}

func (menuClock) RequestTime() int64 { return time.Now().Unix() }

// menuModules are the modules as menu link discovery sees them.
func menuModules(modules []ModuleInfo) []menu.Module {
	out := make([]menu.Module, 0, len(modules))
	for _, m := range modules {
		out = append(out, menu.Module{Name: m.Name, Path: m.Path})
	}
	return out
}

// newMenuLinkManager is plugin.manager.menu.link over the menu_tree table of conn.
func newMenuLinkManager(conn *db.Connection, menuCache *cache.MemoryBackend, root fs.FS, modules []ModuleInfo) (*menu.MenuTreeStorage, *menu.MenuLinkManager) {
	var invalidator cache.TagsInvalidator
	var bin cache.Backend
	if menuCache != nil {
		invalidator, bin = menuCache, menuCache
	}
	storage := menu.NewMenuTreeStorage(conn, bin, invalidator, MenuTreeTable, phparray.New())
	overrides := menu.NewStaticMenuLinkOverrides(menu.FactoryAdapter{Factory: config.NewFactory(config.Deps{Storage: config.NewMemoryStorage("")})})
	return storage, menu.NewMenuLinkManager(storage, overrides, root, menuModules(modules))
}

// rebuildMenu creates the menu_tree table when it is missing and rebuilds the static menu
// links of modules (MenuLinkManager::rebuild()) from drupalRoot's *.links.menu.yml.
func rebuildMenu(ctx context.Context, conn *db.Connection, drupalRoot string, modules []ModuleInfo) error {
	storage, manager := newMenuLinkManager(conn, nil, os.DirFS(drupalRoot), modules)
	if err := storage.EnsureTableExists(ctx); err != nil {
		return err
	}
	return manager.Rebuild(ctx)
}

// buildMenu wires the menu link services and rebuilds the tree (site start).
func (s *Site) buildMenu(ctx context.Context) error {
	if s.cfg.DB == nil {
		return nil
	}
	s.menuCache = cache.NewMemoryBackend(menuClock{})
	s.MenuTree, s.MenuLinks = newMenuLinkManager(s.cfg.DB, s.menuCache, s.root, s.modules)
	if err := s.MenuTree.EnsureTableExists(ctx); err != nil {
		return err
	}
	if err := s.MenuLinks.Rebuild(ctx); err != nil {
		return err
	}
	manipulators := &menu.DefaultMenuLinkTreeManipulators{AccessManager: s.Access}
	s.MenuLinkTree = &menu.MenuLinkTree{
		TreeStorage:     s.MenuTree,
		MenuLinkManager: s.MenuLinks,
		ActiveTrail:     s.activeTrail,
		Callables:       manipulators.Callables(),
	}
	manager := &system.SystemManager{MenuTree: s.MenuLinkTree, ActiveTrail: s.activeTrail}
	s.SystemController = &system.SystemController{
		SystemManager: manager,
		MenuLinkTree:  s.MenuLinkTree,
		HasPermission: func(ctx context.Context, permission string) bool {
			r := sdk.FromContext(ctx)
			return r != nil && r.User != nil && r.User.HasPermission(permission)
		},
		AddError: func(ctx context.Context, message any) { messenger.Messenger{}.AddMessage(ctx, message, "error") },
		StatusURL: func(ctx context.Context) (string, error) {
			return s.URLs.GenerateFromRoute(ctx, "system.status", nil, nil)
		},
	}
	return nil
}

type activeTrailKey struct{}

// withActiveTrail gives the request its menu.active_trail (the service is per request in
// PHP; its cache is the site's).
func (s *Site) withActiveTrail(ctx context.Context) context.Context {
	if s.MenuLinks == nil {
		return ctx
	}
	var routeMatch routing.RouteMatchInterface
	if m := routing.CurrentMatch(ctx); m != nil {
		routeMatch = routing.NewRouteMatch(m.Route.Name, m.Route, m.ParamsArray(), m.ParamsArray())
	}
	trail := menu.NewMenuActiveTrail(s.MenuLinks, routeMatch, s.menuCache, &lock.Null{}, frontPage{})
	return context.WithValue(ctx, activeTrailKey{}, trail)
}

// activeTrail is menu.active_trail of the request.
func (s *Site) activeTrail(ctx context.Context) menu.MenuActiveTrailInterface {
	if t, ok := ctx.Value(activeTrailKey{}).(*menu.MenuActiveTrail); ok {
		return t
	}
	return s.withActiveTrail(ctx).Value(activeTrailKey{}).(*menu.MenuActiveTrail)
}

// frontPage is path.matcher's isFrontPage().
type frontPage struct{}

func (frontPage) IsFrontPage(ctx context.Context) bool {
	r := sdk.FromContext(ctx)
	return r != nil && r.FrontPage
}

// compactMode is system_admin_compact_mode(): the Drupal.visitor.admin_compact_mode cookie
// (PHP reads it as Drupal_visitor_admin_compact_mode), or system.site admin_compact_mode
// (FALSE: Gopal has no system.site config storage yet).
func compactMode(ctx context.Context) bool {
	r := sdk.FromContext(ctx)
	if r == nil || r.HTTP == nil {
		return false
	}
	for _, name := range []string{"Drupal.visitor.admin_compact_mode", "Drupal_visitor_admin_compact_mode"} {
		if c, err := r.HTTP.Cookie(name); err == nil {
			return phparray.ToBool(c.Value)
		}
	}
	return false
}

// destination is \Drupal::destination()->getAsArray() for the request.
func (s *Site) destination(ctx context.Context) (*phparray.Array, error) {
	stack := routing.NewRequestStack()
	if r := sdk.FromContext(ctx); r != nil && r.HTTP != nil {
		stack.Push(routing.RequestFromHTTP(r.HTTP))
	} else {
		return phparray.Of("destination", "/"), nil
	}
	return routing.NewRedirectDestination(stack, s.URLs).GetAsArray(ctx)
}

// compactLink is the system_compact_link element's callbacks.
func (s *Site) compactLink() *element.CompactLink {
	return &element.CompactLink{Links: s.Links, CompactMode: compactMode, Destination: s.destination}
}

// menuControllers are SystemController's administrative pages.
func (s *Site) menuControllers() map[string]controller {
	return map[string]controller{
		`Drupal\system\Controller\SystemController::systemAdminMenuBlockPage`: func(ctx context.Context, m *routing.Match) (*response, error) {
			if s.SystemController == nil {
				return &response{main: phparray.Of("#markup", t("You do not have any administrative items.", nil))}, nil
			}
			build, err := s.SystemController.SystemAdminMenuBlockPage(s.withActiveTrail(ctx))
			if err != nil {
				return nil, err
			}
			return &response{main: build}, nil
		},
		`Drupal\system\Controller\SystemController::overview`: func(ctx context.Context, m *routing.Match) (*response, error) {
			if s.SystemController == nil {
				return &response{main: phparray.Of("#markup", t("You do not have any administrative items.", nil))}, nil
			}
			build, err := s.SystemController.Overview(s.withActiveTrail(ctx), m.Route.Default("link_id"))
			if err != nil {
				return nil, err
			}
			return &response{main: build}, nil
		},
		// compactPage(): the cookie is set or cleared and the browser goes to the front page.
		// RedirectResponseSubscriber is not ported: the destination query is followed here.
		`Drupal\system\Controller\SystemController::compactPage`: func(ctx context.Context, m *routing.Match) (*response, error) {
			cookie := &http.Cookie{Name: "Drupal.visitor.admin_compact_mode", Path: "/"}
			if m.Parameters["mode"] == "on" {
				cookie.Value = "1"
				cookie.Expires = time.Now().Add(31536000 * time.Second)
			} else {
				cookie.Value = "deleted"
				cookie.Expires = time.Unix(1, 0)
				cookie.MaxAge = -1
			}
			resp, err := s.redirectTo(ctx, "<front>", nil)
			if err != nil {
				return nil, err
			}
			if r := sdk.FromContext(ctx); r != nil && r.HTTP != nil {
				if dest := r.HTTP.URL.Query().Get("destination"); dest != "" && !utility.IsExternal(dest) {
					scheme := "http"
					if r.HTTP.TLS != nil {
						scheme = "https"
					}
					resp.redirect = scheme + "://" + r.HTTP.Host + "/" + strings.TrimLeft(dest, "/")
				}
			}
			resp.headers = map[string]string{"Set-Cookie": cookie.String()}
			return resp, nil
		},
	}
}

// addSystemControllerRoutes adds the routes the system module declares with #[Route]
// attributes that the menu links point to: SystemController's, and PerformanceController's
// and SystemInfoController's (their pages are not ported).
func (s *Site) addSystemControllerRoutes() {
	const ns = `Drupal\system\Controller\`
	add := func(name, path, permission, title, controller string, defaults ...any) {
		d := phparray.Of(defaults...)
		if title != "" {
			d.Set("_title", title)
		}
		d.Set("_controller", ns+controller)
		s.Router.Add(&routing.Route{Name: name, Path: path, Module: "system", Defaults: d,
			Requirements: phparray.Of("_permission", permission)})
	}
	const admin = "access administration pages"
	add("system.admin_config", "/admin/config", admin, "Configuration", "SystemController::overview", "link_id", "system.admin_config")
	add("system.admin_compact_page", "/admin/compact/{mode}", admin, "", "SystemController::compactPage", "mode", "off")
	for _, r := range []struct{ name, path, permission, title string }{
		{"system.admin", "/admin", admin, "Administration"},
		{"system.admin_structure", "/admin/structure", admin, "Structure"},
		{"system.admin_reports", "/admin/reports", "access site reports", "Reports"},
		{"system.admin_config_media", "/admin/config/media", admin, "Media"},
		{"system.admin_config_services", "/admin/config/services", admin, "Web services"},
		{"system.admin_config_development", "/admin/config/development", admin, "Development"},
		{"system.admin_config_regional", "/admin/config/regional", admin, "Region and language"},
		{"system.admin_config_search", "/admin/config/search", admin, "Search and metadata"},
		{"system.admin_config_system", "/admin/config/system", admin, "System"},
		{"system.admin_config_ui", "/admin/config/user-interface", admin, "User interface"},
		{"system.admin_config_workflow", "/admin/config/workflow", admin, "Workflow"},
		{"system.admin_config_content", "/admin/config/content", admin, "Content authoring"},
		{"system.admin_content", "/admin/content", admin, "Content"},
	} {
		add(r.name, r.path, r.permission, r.title, "SystemController::systemAdminMenuBlockPage")
	}
	add("system.themes_page", "/admin/appearance", "administer themes", "Appearance", "SystemController::themesPage")
	add("system.performance_settings", "/admin/config/development/performance", "administer site configuration", "Performance", "PerformanceController::build")
	add("system.status", "/admin/reports/status", "administer site configuration", "Status report", "SystemInfoController::status")
}
