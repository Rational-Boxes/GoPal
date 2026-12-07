// Package ban is Drupal's ban module (core/modules/ban): banning visits from IP addresses.
//
// It is an sdk module (doc 03): New and Module.Register (module.go) declare its pieces to
// the host, which runs it compiled in (static mode, internal/staticmodules) or loads it as a
// Go plugin built from plugin/main.go by `gopal-build module modules/ban` (plugin mode). The
// pieces map to Drupal's as follows:
//
//   - ban.install hook_schema(): Schema (r.Schema), Install
//   - BanIpManager / BanIpManagerInterface (service ban.ip_manager): IPManager, DBIPManager
//     (sdk.Provide)
//   - BanMiddleware (http_middleware, priority 250): Middleware (r.Middleware)
//   - Form\BanAdmin and Form\BanDelete: AdminForm, DeleteForm (r.Form)
//   - Hook\BanHooks::help(): Help (sdk.Implement with help.Hook)
//
// ban.info.yml, ban.routing.yml, ban.permissions.yml and ban.links.menu.yml are read from the
// Drupal root, like the other ported modules' YAML files. The migrate plugins (d7_blocked_ips)
// are not ported: the Gopal importer (doc 08) will copy the ban_ip table as it is.
package ban

import (
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/ban"

// Permission is the permission ban.permissions.yml defines; ban.routing.yml requires it.
const Permission = "ban IP addresses"

// t is $this->t(): the string is not translated yet (no locale), only formatted.
func t(s string, args crender.Args) *crender.FormattableMarkup {
	return crender.NewFormattableMarkup(s, args)
}
