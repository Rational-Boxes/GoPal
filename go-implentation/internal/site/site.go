// Package site assembles a Gopal site: the services Drupal's container would hold (theme,
// renderer, forms, routing, blocks, assets, sessions, users) wired for the host's modules
// (system, user, block, help), the enabled sdk modules (ban; compiled in or loaded as Go
// plugins, modules.go) and the Claro theme, and the HTTP handler that serves it.
package site

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/authentication"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/breadcrumb"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/enhancer"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/mail"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/maincontent"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/template/loader"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/help"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/themes/claro"
)

// Config is what settings.php and the site's configuration give.
type Config struct {
	// DrupalRoot is the directory with Drupal's core/ (templates, CSS, JavaScript and the
	// modules' YAML files).
	DrupalRoot string
	// SiteName is system.site name; SiteMail system.site mail (the From address of the
	// site's email).
	SiteName, SiteMail string
	// HashSalt is $settings['hash_salt']; PrivateKey is the private_key state value.
	HashSalt, PrivateKey string
	DB                   *db.Connection
	Logger               *slog.Logger
	// AssetQueryString is the asset.css_js_query_string state value; empty makes one.
	AssetQueryString string
	// Performance is system.performance (CSS/JS aggregation); nil is Drupal's default,
	// aggregation on. PublicFiles is the public files directory aggregates are written to
	// (DefaultPublicFiles when empty). See assets.go.
	Performance *Performance
	PublicFiles string
	// Modules is the enabled module list; nil reads it from the database (modules.go).
	Modules []string
	// PluginDir and HostABI are where sdk modules that are not compiled in are loaded from,
	// and the ABI fingerprint they must have (internal/buildinfo.ABI).
	PluginDir, HostABI string
}

// Site is a running Gopal site.
type Site struct {
	cfg      Config
	root     fs.FS
	Router   *routing.Router
	URLs     *routing.Generator
	Links    *routing.LinkGenerator
	Access   *access.Manager
	Titles   *routing.TitleResolver
	Renderer *render.Renderer
	Forms    *form.Builder
	HTML     *maincontent.HTMLRenderer
	Users    *user.AccountStorage
	Sessions *session.Manager
	CSRF     *access.CsrfTokenGenerator
	Flood    flood.Backend
	Login    *user.LoginForm
	Logout   *user.LogoutConfirmForm
	Password *user.PasswordForm
	// DateFormatter is date.formatter; UserController the user module's controller of the
	// one-time login routes (user_controller.go).
	DateFormatter  *datetime.DateFormatter
	UserController *user.UserController
	// Mail is plugin.manager.mail; UserMail the user module's mail (mail.go).
	Mail        *mail.MailManager
	UserMail    *user.Mailer
	controllers map[string]controller
	aggregation *aggregation

	// Authentication is the authentication manager (current_user.go); Loggers is
	// logger.factory (logger.go).
	Authentication *authentication.Manager
	Loggers        *logger.ChannelFactory
	// csrfTokens is CSRF with the signatures of the Form API and the URL generator;
	// routeAccess is Access as local tasks and breadcrumbs ask it (access.go).
	csrfTokens  csrfTokens
	routeAccess routeAccess
	// paramConverters is paramconverter_manager, paramConversion
	// route_enhancer.param_conversion (param_conversion.go).
	paramConverters paramconverter.Manager
	paramConversion *enhancer.ParamConversionEnhancer

	// Modules are the enabled modules in module order; Registrations what the sdk modules
	// among them registered, with the service container; Permissions the modules' static
	// permissions (modules.go).
	Modules       []ModuleInfo
	Registrations *sdk.Registrations
	Permissions   []Permission
	modules       []ModuleInfo
	// pageCacheKillSwitch is page_cache_kill_switch; cookieAuth is
	// user.authentication.cookie (its kernel.response listener, handler.go).
	pageCacheKillSwitch *pagecache.KillSwitch
	cookieAuth          *user.Cookie
	// handler is the request handling wrapped in the site-tier middlewares (middleware.go);
	// moduleMiddlewares are the sdk modules' (ban.middleware).
	handler           http.Handler
	moduleMiddlewares []Middleware

	// The menu link system (menu.go): menu.tree_storage, plugin.manager.menu.link,
	// menu.link_tree, the cache.menu bin and the system module's admin pages.
	MenuTree         *menu.MenuTreeStorage
	MenuLinks        *menu.MenuLinkManager
	MenuLinkTree     *menu.MenuLinkTree
	SystemController *system.SystemController
	menuCache        cache.Backend
	// caches are the cache services (cache.go).
	caches *siteCaches
	// entities are the Entity API services (entity.go).
	entities        *entityServices
	adminPreprocess *system.AdminPreprocess

	// Cron (cron.go): the state service, the configuration services at run time, the
	// queue service, plugin.manager.queue_worker and the cron service.
	state        stateService
	configs      *ConfigServices
	queues       *queue.Factory
	queueWorkers *queue.WorkerManager
	cron         cron.Interface
}

// New builds the site.
func New(cfg Config) (*Site, error) {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.AssetQueryString == "" {
		cfg.AssetQueryString = strconv.FormatInt(time.Now().Unix(), 36)
	}
	s := &Site{cfg: cfg, root: os.DirFS(cfg.DrupalRoot), pageCacheKillSwitch: &pagecache.KillSwitch{}}
	s.state = stateService{conn: cfg.DB}
	s.buildLoggers()
	s.buildCSRF()
	if err := s.setUpModules(context.Background()); err != nil {
		return nil, err
	}
	if cfg.DB != nil {
		if err := s.buildEntities(context.Background()); err != nil {
			return nil, err
		}
	}
	if err := s.buildRouting(); err != nil {
		return nil, err
	}
	claroInfo, err := s.readInfo("core/themes/claro/claro.info.yml")
	if err != nil {
		return nil, err
	}
	if err := s.buildRendering(claroInfo); err != nil {
		return nil, err
	}
	if cfg.DB != nil {
		s.Sessions = &session.Manager{DB: cfg.DB}
	}
	s.buildAuthentication()
	s.Flood = flood.NewMemoryBackend(func(ctx context.Context) string { return clientIP(ctx) }, nil)
	s.Login = &user.LoginForm{
		Storage:     s.Users,
		Flood:       s.Flood,
		FloodConfig: user.DefaultFloodConfig,
		Passwords:   password.PHPPassword{},
		Finalize:    s.loginFinalize,
		URL: func(ctx context.Context, route string) string {
			u, _ := s.URLs.GenerateFromRoute(ctx, route, nil, nil)
			return u
		},
		Logger: cfg.Logger,
	}
	s.Logout = &user.LogoutConfirmForm{Logout: s.logout}
	if err := s.buildMail(); err != nil {
		return nil, err
	}
	s.Password = &user.PasswordForm{
		Storage:     s.Users,
		Flood:       s.Flood,
		FloodConfig: user.DefaultFloodConfig,
		Notify:      s.UserMail.NotifyAccount,
		Logger:      s.logger("user"),
	}
	if err := s.buildUserController(); err != nil {
		return nil, err
	}
	if err := s.buildMenu(context.Background()); err != nil {
		return nil, err
	}
	s.controllers = s.buildControllers()
	if err := s.buildCron(); err != nil {
		return nil, err
	}
	s.Forms.FormAlter = append(s.Forms.FormAlter, s.formAlters()...)
	if err := s.wireModules(); err != nil {
		return nil, err
	}
	s.handler = s.buildHandler()
	return s, nil
}

func (s *Site) readInfo(path string) (*phparray.Array, error) {
	data, err := fs.ReadFile(s.root, path)
	if err != nil {
		return nil, fmt.Errorf("site: %w (is DrupalRoot a Drupal 11 checkout?)", err)
	}
	v, err := serialization.YAMLDecode(string(data))
	if err != nil {
		return nil, err
	}
	info, _ := v.(*phparray.Array)
	if info == nil {
		return nil, fmt.Errorf("site: %s is empty", path)
	}
	return info, nil
}

// buildRouting loads the routes and builds the URL generator and the access manager.
func (s *Site) buildRouting() error {
	s.Router = routing.NewRouter()
	for _, m := range s.modules {
		if err := s.Router.LoadModuleRoutes(s.root, m.Name, m.Path, nil); err != nil {
			return err
		}
	}
	// Routes Drupal declares in PHP: SystemController's #[Route] attributes and
	// UserRouteProvider's entity routes.
	s.addSystemControllerRoutes()
	s.Router.Add(&routing.Route{Name: "entity.user.canonical", Path: "/user/{user}", Module: "user",
		Defaults:     phparray.Of("_entity_view", "user.full", "_title_callback", `Drupal\user\Controller\UserController::userTitle`),
		Requirements: phparray.Of("user", `\d+`, "_entity_access", "user.view")})
	s.Router.Add(&routing.Route{Name: "entity.user.edit_form", Path: "/user/{user}/edit", Module: "user",
		Defaults:     phparray.Of("_entity_form", "user.default", "_title_callback", `Drupal\user\Controller\UserController::userTitle`),
		Requirements: phparray.Of("user", `\d+`, "_entity_access", "user.update"),
		Options:      phparray.Of("_admin_route", true)})
	// Http4xxController's #[Route] attributes: the pages of the exception subrequests.
	for _, e := range []struct{ code, title string }{{"4xx", "Client error"}, {"401", "Unauthorized"}, {"403", "Access denied"}, {"404", "Page not found"}} {
		s.Router.Add(&routing.Route{Name: "system." + e.code, Path: "/system/" + e.code, Module: "system",
			Defaults:     phparray.Of("_title", e.title, "_controller", `Drupal\system\Controller\Http4xxController::on`+e.code),
			Requirements: phparray.Of("_access", "TRUE")})
	}
	// RouteMethodSubscriber: routes without methods are restricted to GET and POST.
	for _, route := range s.Router.RoutesByNames(nil).All() {
		if len(route.Methods) == 0 {
			route.Methods = []string{http.MethodGet, http.MethodPost}
		}
	}
	s.URLs = &routing.Generator{Router: s.Router, RouteProcessor: csrfRouteProcessor{&access.RouteProcessorCsrf{CsrfToken: quietCSRF{s.CSRF}}}}
	s.buildParamConversion()
	if err := s.buildAccess(); err != nil {
		return err
	}
	s.Titles = &routing.TitleResolver{Callbacks: map[string]func(context.Context, *routing.Match) (any, error){
		`Drupal\user\Controller\UserController::userTitle`: func(ctx context.Context, m *routing.Match) (any, error) {
			account, err := s.Users.Load(ctx, phparray.ToInt(m.Parameters["user"]))
			if err != nil || account == nil {
				return nil, err
			}
			return account.DisplayName(), nil
		},
	}}
	return nil
}

// buildRendering wires the theme layer, renderer, forms, blocks and assets.
func (s *Site) buildRendering(claroInfo *phparray.Array) error {
	root := s.cfg.DrupalRoot
	themeModules := []*theme.Extension{block.ThemeExtension(), help.ThemeExtension(), system.ThemeExtension(), user.ThemeExtension()}
	var regions []string
	regionArray := phparray.New()
	if r, ok := claroInfo.Value("regions").(*phparray.Array); ok {
		for k, v := range r.All() {
			regions = append(regions, phparray.ScalarString(k))
			regionArray.Set(k, v)
		}
	}
	var libraries []string
	if l, ok := claroInfo.Value("libraries").(*phparray.Array); ok {
		for _, v := range l.Values() {
			libraries = append(libraries, phparray.ScalarString(v))
		}
	}
	active := &theme.ActiveTheme{Extension: claro.ThemeExtension(), Engine: "twig", Regions: regionArray, Libraries: libraries}
	s.Renderer = &render.Renderer{
		RequiredCacheContexts:     []string{"languages:language_interface", "theme", "user.permissions"},
		AutoPlaceholderConditions: render.DefaultAutoPlaceholderConditions,
	}
	var namespaces []loader.Namespace
	for _, ext := range append(append([]*theme.Extension{}, themeModules...), active.Extension) {
		namespaces = append(namespaces, loader.Namespace{Name: ext.Name, Path: ext.Path})
	}
	twigExt := &coretemplate.TwigExtension{Renderer: s.Renderer, URLGenerator: s.URLs}
	registryLoader := &loader.ThemeRegistryLoader{Root: root}
	env, err := theme.NewTwigEnvironment(root, namespaces, registryLoader, twigExt)
	if err != nil {
		return err
	}
	engine := &theme.TwigEngine{Root: s.root, Env: env}
	registry, err := theme.BuildRegistry(themeModules, active, engine)
	if err != nil {
		return err
	}
	registryLoader.Registry = registry
	manager := &theme.Manager{Theme: active, Registry: registry, Engine: engine, Modules: themeModules, Renderer: s.Renderer, Logger: s.cfg.Logger}
	themePreprocess := &theme.ThemePreprocess{
		Renderer: s.Renderer,
		Manager:  manager,
		BasePath: "/",
		Site: func(ctx context.Context) (theme.SiteInfo, error) {
			return theme.SiteInfo{Name: s.cfg.SiteName}, nil
		},
		InternalPath: func(ctx context.Context, u *routing.URL) (string, error) {
			return s.URLs.InternalPath(ctx, u.RouteName(), u.RouteParameters())
		},
		FrontURL: func(ctx context.Context) (string, error) {
			return s.URLs.GenerateFromRoute(ctx, "<front>", nil, nil)
		},
		Language: func(ctx context.Context) (string, string) { return "en", "ltr" },
	}
	formPreprocess := &form.Preprocess{HTML5Validation: true}
	manager.Callables = map[string]theme.PreprocessFunc{}
	s.adminPreprocess = &system.AdminPreprocess{CompactMode: compactMode}
	for _, c := range []map[string]theme.PreprocessFunc{themePreprocess.Callables(), formPreprocess.Callables(), block.Callables(), menu.Callables(), breadcrumb.Callables(), user.Callables(), s.adminPreprocess.Callables()} {
		for k, v := range c {
			manager.Callables[k] = v
		}
	}
	s.Renderer.Theme = manager
	twigExt.ThemeManager = manager

	s.Renderer.ElementInfo = &render.ElementInfoManager{
		Types:  element.Types(),
		Alters: []func(*phparray.Array){claro.ElementInfoAlter},
	}
	s.Links = &routing.LinkGenerator{URLs: s.URLs, Renderer: s.Renderer}
	s.adminPreprocess.Links = s.Links
	s.Forms = &form.Builder{
		ElementInfo:     s.Renderer.ElementInfo,
		CSRF:            s.csrfTokens,
		Messenger:       messenger.Messenger{},
		URLs:            s.URLs,
		HTML5Validation: true,
		Logger:          s.cfg.Logger,
	}

	// Blocks.
	tasks := menu.NewLocalTaskManager(s.Router, s.routeAccess)
	for _, m := range s.modules {
		if err := tasks.LoadModuleTasks(s.root, m.Name, m.Path); err != nil {
			return err
		}
	}
	crumbs := &breadcrumb.PathBasedBuilder{Router: s.Router, Access: s.routeAccess, Titles: s.Titles, URLs: s.URLs, FrontPath: "/"}
	plugins := map[string]*block.Plugin{}
	for _, set := range []map[string]*block.Plugin{block.CorePlugins(tasks), system.BlockPlugins(crumbs), help.BlockPlugins(s.helpHooks()...)} {
		for k, v := range set {
			plugins[k] = v
		}
	}
	repo := &block.Repository{Theme: "claro", Regions: regions, Plugins: plugins}
	if err := repo.LoadThemeBlocks(s.root, claro.Path); err != nil {
		return err
	}
	view := &block.ViewBuilder{Repository: repo}
	variant := &block.PageVariant{Repository: repo, View: view}

	callbacks := map[string]any{
		"form_builder:renderPlaceholderFormAction": render.LazyBuilderFunc(s.Forms.RenderPlaceholderFormAction),
		"form_builder:renderFormTokenPlaceholder":  render.LazyBuilderFunc(s.Forms.RenderFormTokenPlaceholder),
	}
	for _, m := range []map[string]any{element.Callbacks(), element.PageCallbacks(s.Links), s.compactLink().Callbacks(), claro.Callbacks(), view.Callbacks()} {
		for k, v := range m {
			callbacks[k] = v
		}
	}
	s.Renderer.Callbacks = callbacks
	s.Forms.Callbacks = callbacks

	// Assets.
	var extensions []asset.Extension
	for _, m := range s.modules {
		extensions = append(extensions, asset.Extension{Name: m.Name, Type: "module", Path: m.Path})
	}
	extensions = append(extensions, asset.Extension{Name: "claro", Type: "theme", Path: claro.Path})
	assetTheme := &asset.ActiveTheme{Name: "claro", LibrariesOverride: phparray.Of(claro.Path, claroInfo.Value("libraries-override"))}
	if ext, ok := claroInfo.Value("libraries-extend").(*phparray.Array); ok {
		assetTheme.LibrariesExtend = ext
	}
	discovery := asset.NewLibraryDiscovery(s.root, extensions, func(context.Context) *asset.ActiveTheme { return assetTheme })
	resolver := asset.NewAssetResolver(discovery)
	resolver.JSSettingsAlter = []asset.SettingsFunc{s.systemJSSettingsAlter, s.userJSSettingsAlter}
	fileURL := asset.DefaultFileURL("/")
	s.HTML = &maincontent.HTMLRenderer{
		Renderer:             s.Renderer,
		Regions:              regions,
		Variant:              variant.Build,
		PageAttachments:      []maincontent.HookFunc{s.systemPageAttachments(active)},
		PageAttachmentsAlter: []maincontent.HookFunc{s.claroPageAttachmentsAlter},
		Assets:               resolver,
		CSS:                  &asset.CSSCollectionRenderer{QueryString: s.cfg.AssetQueryString, FileURL: fileURL},
		JS:                   &asset.JSCollectionRenderer{QueryString: s.cfg.AssetQueryString, FileURL: fileURL, RequestTime: time.Now().Unix()},
	}
	s.setUpAggregation(resolver, extensions, "claro")
	return nil
}

// systemPageAttachments is BareHtmlPageRenderer::systemPageAttachments(), system's
// hook_page_attachments.
func (s *Site) systemPageAttachments(active *theme.ActiveTheme) maincontent.HookFunc {
	return func(ctx context.Context, page *phparray.Array) error {
		attached := ensure(page, "#attached")
		libs := ensure(attached, "library")
		libs.Append("system/base")
		if m := routing.CurrentMatch(ctx); m != nil && m.Route.IsAdmin() {
			libs.Append("system/admin")
		}
		for _, l := range active.Libraries {
			libs.Append(l)
		}
		ensure(attached, "html_head_link").Append(phparray.List(phparray.Of(
			"rel", "icon", "href", "/core/misc/favicon.ico", "type", "image/vnd.microsoft.icon",
		)))
		head := ensure(attached, "html_head")
		meta := func(key string, attrs *phparray.Array, extra ...any) {
			el := phparray.Of("#tag", "meta", "#attributes", attrs)
			for i := 0; i+1 < len(extra); i += 2 {
				el.Set(extra[i], extra[i+1])
			}
			head.Append(phparray.List(el, key))
		}
		meta("system_meta_content_type", phparray.Of("charset", "utf-8"), "#weight", int64(-1000))
		meta("system_meta_generator", phparray.Of("name", "Generator", "content", "Drupal 11 (https://www.drupal.org)"), "#type", "html_tag")
		meta("MobileOptimized", phparray.Of("name", "MobileOptimized", "content", "width"))
		meta("HandheldFriendly", phparray.Of("name", "HandheldFriendly", "content", "true"))
		meta("viewport", phparray.Of("name", "viewport", "content", "width=device-width, initial-scale=1.0"))
		ensure(ensure(page, "#cache"), "contexts").Append("user.roles:authenticated")
		if req := sdk.FromContext(ctx); req != nil && req.User.IsAuthenticated() {
			libs.Append("core/drupal.active-link")
		}
		return nil
	}
}

// claroPageAttachmentsAlter is ClaroHooks::pageAttachmentsAlter().
func (s *Site) claroPageAttachmentsAlter(ctx context.Context, attachments *phparray.Array) error {
	head := ensure(ensure(attachments, "#attached"), "html_head")
	for _, n := range []string{"dropbutton", "views-ui"} {
		head.Append(phparray.List(phparray.Of(
			"#tag", "link",
			"#noscript", true,
			"#attributes", phparray.Of("rel", "stylesheet", "href", "/"+claro.Path+"/css/components/"+n+"-noscript.css?"+s.cfg.AssetQueryString),
		), strings.ReplaceAll(n, "-", "_")+"_noscript"))
	}
	return nil
}

// systemJSSettingsAlter is SystemHooks::jsSettingsAlter() without ajaxPageState (core/drupal.ajax
// is not used by any page Gopal serves).
func (s *Site) systemJSSettingsAlter(ctx context.Context, settings *phparray.Array, _ *asset.AttachedAssets) error {
	req := sdk.FromContext(ctx)
	currentPath, isAdmin := "", false
	// The main request's route match: an exception page's subrequest has its own.
	if m := mainMatch(ctx); m != nil {
		currentPath, _ = s.URLs.InternalPath(ctx, m.RouteName(), m.ParamsArray())
		isAdmin = m.Route.IsAdmin()
	}
	pathSettings := phparray.Of(
		"baseUrl", "/",
		"pathPrefix", "",
		"currentPath", currentPath,
		"currentPathIsAdmin", isAdmin,
		"isFront", req != nil && req.FrontPage,
		"currentLanguage", "en",
	)
	if req != nil && req.HTTP != nil && req.HTTP.URL.RawQuery != "" {
		query := phparray.ParseQuery(req.HTTP.URL.RawQuery)
		keys := query.Keys()
		sort.Slice(keys, func(i, j int) bool { return phparray.ScalarString(keys[i]) < phparray.ScalarString(keys[j]) })
		sorted := phparray.New()
		for _, k := range keys {
			sorted.Set(k, query.Value(k))
		}
		pathSettings.Set("currentQuery", sorted)
	}
	path := ensure(settings, "path")
	for k, v := range pathSettings.All() {
		if path.Value(k) == nil {
			path.Set(k, v)
		}
	}
	if settings.Value("pluralDelimiter") == nil {
		settings.Set("pluralDelimiter", "\x03")
	}
	return nil
}

// userJSSettingsAlter is UserHooks::jsSettingsAlter(). The permissions hash is a SHA-256 of
// the account's roles with the private key and hash salt; it identifies the role set as
// PermissionsHashGenerator's does, but its value differs.
func (s *Site) userJSSettingsAlter(ctx context.Context, settings *phparray.Array, _ *asset.AttachedAssets) error {
	var account sdk.Account = user.Anonymous()
	if req := sdk.FromContext(ctx); req != nil && req.User != nil {
		account = req.User
	}
	roles := append([]string{}, account.Roles()...)
	sort.Strings(roles)
	sum := sha256.Sum256([]byte(s.cfg.PrivateKey + s.cfg.HashSalt + strings.Join(roles, ",")))
	u := ensure(settings, "user")
	u.Set("uid", account.ID())
	u.Set("permissionsHash", hex.EncodeToString(sum[:]))
	return nil
}

func ensure(a *phparray.Array, key string) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

func t(s string, args crender.Args) any { return crender.NewFormattableMarkup(s, args) }
