package site

import (
	"context"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// buildUserController wires date.formatter and the user module's UserController (the
// one-time login routes user.reset, user.reset.form and user.reset.login).
//
// adapt: the date formats are system's core.date_format.* default configuration, read
// from the Drupal checkout; the default timezone is system.date timezone.default as the
// reference site has it, UTC (users have no timezone field yet, so TimeZoneResolver's
// per-user timezone does not apply); user.settings password_reset_timeout and user.flood
// are the user module's defaults.
func (s *Site) buildUserController() error {
	formats, err := s.dateFormats()
	if err != nil {
		return err
	}
	s.DateFormatter = &datetime.DateFormatter{
		Formats:         formats,
		DefaultTimezone: func() string { return "UTC" },
		RequestTime:     func() int64 { return time.Now().Unix() },
	}
	s.UserController = &user.UserController{
		Storage:               s.Users,
		DateFormatter:         s.DateFormatter,
		Flood:                 s.Flood,
		FloodConfig:           user.DefaultFloodConfig,
		OneTimeAuthentication: &user.OneTimeAuthentication{HashSalt: s.cfg.HashSalt, RequestTime: time.Now},
		RequestTime:           func() int64 { return time.Now().Unix() },
		PasswordResetTimeout:  user.DefaultPasswordResetTimeout,
		Logger:                s.logger("user"),
		Messenger:             messenger.Messenger{},
		URL: func(ctx context.Context, route string, parameters, options *phparray.Array) (string, error) {
			return s.URLs.GenerateFromRoute(ctx, route, parameters, options)
		},
		Session:       func(ctx context.Context) user.Session { return session.FromContext(ctx) },
		ClientIP:      clientIP,
		Logout:        s.logout,
		LoginFinalize: s.loginFinalize,
	}
	return nil
}

// dateFormats reads the patterns of system's config/install/core.date_format.*.yml.
func (s *Site) dateFormats() (map[string]string, error) {
	dir := system.Path + "/config/install"
	entries, err := fs.ReadDir(s.root, dir)
	if err != nil {
		return nil, err
	}
	formats := map[string]string{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "core.date_format.") || !strings.HasSuffix(name, ".yml") {
			continue
		}
		data, err := fs.ReadFile(s.root, path.Join(dir, name))
		if err != nil {
			return nil, err
		}
		v, err := serialization.YAMLDecode(string(data))
		if err != nil {
			return nil, err
		}
		if entity, ok := v.(*phparray.Array); ok {
			formats[phparray.ScalarString(entity.Value("id"))] = phparray.ScalarString(entity.Value("pattern"))
		}
	}
	return formats, nil
}

// userControllerRoutes are the controllers of the UserController methods ported so far.
func (s *Site) userControllerRoutes() map[string]controller {
	param := func(ctx context.Context, name string) string {
		return phparray.ScalarString(routeParameter(ctx, name))
	}
	return map[string]controller{
		`Drupal\user\Controller\UserController::resetPass`: s.userControllerResponse(func(ctx context.Context, m *routing.Match) (*user.ControllerResponse, error) {
			return s.UserController.ResetPass(ctx, param(ctx, "uid"), param(ctx, "timestamp"), param(ctx, "hash"))
		}),
		`Drupal\user\Controller\UserController::getResetPassForm`: s.userControllerResponse(func(ctx context.Context, m *routing.Match) (*user.ControllerResponse, error) {
			return s.UserController.GetResetPassForm(ctx, param(ctx, "uid"))
		}),
		`Drupal\user\Controller\UserController::resetPassLogin`: s.userControllerResponse(func(ctx context.Context, m *routing.Match) (*user.ControllerResponse, error) {
			return s.UserController.ResetPassLogin(ctx, param(ctx, "uid"), param(ctx, "timestamp"), param(ctx, "hash"))
		}),
		`Drupal\user\Controller\UserController::userEditPage`: s.userControllerResponse(func(ctx context.Context, m *routing.Match) (*user.ControllerResponse, error) {
			return s.UserController.UserEditPage(ctx)
		}),
	}
}

// userControllerResponse turns a UserController result into the controller's response: a
// RedirectResponse (302), or the form built by HtmlFormController's getForm().
func (s *Site) userControllerResponse(method func(ctx context.Context, m *routing.Match) (*user.ControllerResponse, error)) controller {
	return func(ctx context.Context, m *routing.Match) (*response, error) {
		result, err := method(ctx, m)
		if err != nil {
			return nil, err
		}
		if result.Form != nil {
			return s.formController(result.Form)(ctx, m)
		}
		return &response{redirect: result.Redirect}, nil
	}
}
