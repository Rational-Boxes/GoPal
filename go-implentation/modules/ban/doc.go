// Package ban is Drupal's ban module (core/modules/ban): banning visits from IP addresses.
//
// It is a static-mode port: the module is compiled into the binary and internal/site wires
// it in. The pieces map to Drupal's as follows:
//
//   - ban.install hook_schema(): Schema, Install
//   - BanIpManager / BanIpManagerInterface (service ban.ip_manager): IPManager, DBIPManager
//   - BanMiddleware (http_middleware, priority 250): Middleware
//   - Form\BanAdmin and Form\BanDelete: AdminForm, DeleteForm
//   - Hook\BanHooks::help(): Help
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
