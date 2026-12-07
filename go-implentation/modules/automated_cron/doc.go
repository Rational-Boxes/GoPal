// Package automated_cron is Drupal's automated_cron module (core/modules/automated_cron):
// cron runs at the end of a request once the configured interval has passed.
//
// It is an sdk module (doc 03), compiled in (internal/staticmodules) or loaded as a plugin
// built from plugin/main.go. The pieces map to Drupal's as follows:
//
//   - EventSubscriber\AutomatedCron (kernel.terminate, priority 100): Subscriber
//     (sdk.Subscribe with eventsubscriber.KernelTerminate)
//   - Hook\AutomatedCronHooks::help(): Help (help.Hook)
//   - Hook\AutomatedCronHooks::formSystemCronSettingsAlter(): FormSystemCronSettingsAlter
//     (form.AlterHook("form_system_cron_settings"))
//
// automated_cron.info.yml, the default configuration (automated_cron.settings, interval
// 10800) and its schema are read from the Drupal root by the host's config installer.
package automated_cron

import (
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/automated_cron"

// t is $this->t(): the string is not translated yet (no locale), only formatted.
func t(s string, args crender.Args) *crender.FormattableMarkup {
	return crender.NewFormattableMarkup(s, args)
}
