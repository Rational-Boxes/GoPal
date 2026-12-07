package site

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/help"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

const (
	banMiddlewareID       = ban.MiddlewareID
	banMiddlewarePriority = ban.MiddlewarePriority
)

// setUpBan wires the ban module: its IP manager on the site's database, its forms under
// their routes' _form names, and its middleware.
func (s *Site) setUpBan() {
	if s.cfg.DB == nil {
		return
	}
	manager := ban.NewIPManager(s.cfg.DB)
	s.Bans = manager
	s.BanAdmin = &ban.AdminForm{Manager: manager}
	s.BanDelete = &ban.DeleteForm{Manager: manager, Logger: s.cfg.Logger}
	s.controllers[`Drupal\ban\Form\BanAdmin`] = s.formController(s.BanAdmin)
	s.controllers[`Drupal\ban\Form\BanDelete`] = s.formController(s.BanDelete)
	s.banMiddleware = ban.NewMiddleware(manager, s.cfg.Logger)
}

// helpHooks are the enabled modules' hook_help() implementations, in module order.
func (s *Site) helpHooks() []help.Implementation {
	return []help.Implementation{
		{Module: "ban", Help: func(ctx context.Context, routeName string, _ *routing.Match) (any, error) {
			return ban.Help(ctx, routeName, func(ctx context.Context, route string) (string, error) {
				return s.URLs.GenerateFromRoute(ctx, route, nil, nil)
			})
		}},
	}
}

// httpErrorStatus is the status of an HTTP exception a controller or form threw.
func httpErrorStatus(err error) (int, bool) {
	var e *form.HTTPException
	if errors.As(err, &e) {
		return e.Status, true
	}
	return 0, false
}

// httpErrorPage is the error page of an HTTP exception (Http4xxController).
func (s *Site) httpErrorPage(ctx context.Context, status int) (*response, error) {
	switch status {
	case http.StatusNotFound:
		return s.errorPage(ctx, status, "Page not found", "The requested page could not be found.")
	case http.StatusForbidden:
		return s.errorPage(ctx, status, "Access denied", "You are not authorized to access this page.")
	}
	return s.errorPage(ctx, status, http.StatusText(status), http.StatusText(status))
}

// Install creates the tables of the site's modules that keep data in their own tables
// (hook_schema() and the user entity's storage): users, sessions and ban_ip. Tables that
// exist are kept, so it can run again after modules were added.
func Install(ctx context.Context, conn *db.Connection) error {
	if err := (&user.DBStorage{DB: conn}).Install(ctx); err != nil {
		return err
	}
	if err := (&session.Manager{DB: conn}).Install(ctx); err != nil {
		return err
	}
	return ban.Install(ctx, conn)
}
