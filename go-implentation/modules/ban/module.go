package ban

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/help"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ManagerID is the service ID of the IP manager (ban.services.yml).
const ManagerID = "ban.ip_manager"

// Module is the ban module as the host loads it (doc 03 §3), compiled in or as a plugin.
type Module struct{ sdk.BaseModule }

// New is the module; the static registry and the plugin shim (plugin/main.go) both call it.
func New() sdk.Module { return &Module{sdk.BaseModule{ModName: "ban", ModPath: Path}} }

// Register declares what ban.install, ban.services.yml, the forms of ban.routing.yml and
// BanHooks declare in Drupal. The YAML files (routing, permissions, menu links) are read by
// the host from Path.
func (m *Module) Register(r *sdk.Registrar) error {
	// hook_schema().
	schema := Schema()
	tables := make([]string, 0, len(schema))
	for name := range schema {
		tables = append(tables, name)
	}
	slices.Sort(tables)
	for _, name := range tables {
		r.Schema(name, schema[name])
	}

	// ban.ip_manager: class BanIpManager, arguments ['@database'], tag backend_overridable.
	sdk.Provide(r, ManagerID, func(c *sdk.Container) (IPManager, error) {
		conn, err := sdk.Get[*db.Connection](c, "database")
		if err != nil {
			return nil, err
		}
		return NewIPManager(conn), nil
	}, sdk.BackendOverridable())

	// ban.middleware: tag http_middleware, priority 250.
	r.Middleware(MiddlewareID, MiddlewarePriority, func(c *sdk.Container) (func(http.Handler) http.Handler, error) {
		manager, err := sdk.Get[IPManager](c, ManagerID)
		if err != nil {
			return nil, err
		}
		return NewMiddleware(manager, logger(c)).Wrap, nil
	})

	// The _form classes of ban.routing.yml.
	r.Form(`\Drupal\ban\Form\BanAdmin`, func(c *sdk.Container) (any, error) {
		manager, err := sdk.Get[IPManager](c, ManagerID)
		if err != nil {
			return nil, err
		}
		return &AdminForm{Manager: manager}, nil
	})
	r.Form(`\Drupal\ban\Form\BanDelete`, func(c *sdk.Container) (any, error) {
		manager, err := sdk.Get[IPManager](c, ManagerID)
		if err != nil {
			return nil, err
		}
		return &DeleteForm{Manager: manager, Logger: logger(c)}, nil
	})

	// BanHooks::help().
	c := r.Container()
	sdk.Implement(r, help.Hook, func(ctx context.Context, routeName string, _ *routing.Match) (any, error) {
		return Help(ctx, routeName, func(ctx context.Context, route string) (string, error) {
			urls, err := sdk.Get[*routing.Generator](c, "url_generator")
			if err != nil {
				return "", err
			}
			return urls.GenerateFromRoute(ctx, route, nil, nil)
		})
	})
	return nil
}

// logger is the host's logger service, or nil (the code using it falls back to slog's).
func logger(c *sdk.Container) *slog.Logger {
	l, _ := sdk.Get[*slog.Logger](c, "logger")
	return l
}
