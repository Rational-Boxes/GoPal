package automated_cron

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
)

// ConfigGetter is the part of ConfigFactoryInterface the subscriber uses; *config.Factory
// implements it.
type ConfigGetter interface {
	Get(ctx context.Context, name string) (*config.Config, error)
}

// StateGetter is the part of StateInterface the subscriber uses.
type StateGetter interface {
	Get(ctx context.Context, key string, def any) (any, error)
}

// Subscriber is Drupal\automated_cron\EventSubscriber\AutomatedCron.
type Subscriber struct {
	// Cron is the cron service closure (#[AutowireServiceClosure('cron')]).
	Cron          func() (cron.Interface, error)
	ConfigFactory ConfigGetter
	State         StateGetter
}

// OnTerminate is onTerminate(): cron runs when the interval since the last run has passed.
// Not on the command line.
func (s *Subscriber) OnTerminate(ctx context.Context, event *eventsubscriber.TerminateEvent) error {
	if event.CLI {
		return nil
	}
	settings, err := s.ConfigFactory.Get(ctx, "automated_cron.settings")
	if err != nil {
		return err
	}
	interval := settings.Get("interval")
	if phparray.Compare(interval, int64(0)) > 0 {
		last, err := s.State.Get(ctx, "system.cron_last", int64(0))
		if err != nil {
			return err
		}
		cronNext := phparray.ToInt(last) + phparray.ToInt(interval)
		if event.RequestTime > cronNext {
			c, err := s.Cron()
			if err != nil {
				return err
			}
			_, err = c.Run(ctx)
			return err
		}
	}
	return nil
}

// Help is AutomatedCronHooks::help(). url is Url::fromRoute($route)->toString().
func Help(ctx context.Context, routeName string, url func(ctx context.Context, route string) (string, error)) (any, error) {
	switch routeName {
	case "help.page.automated_cron":
		cronSettings, err := url(ctx, "system.cron_settings")
		if err != nil {
			return nil, err
		}
		output := ""
		output += "<h2>" + t("About", nil).String() + "</h2>"
		output += "<p>" + t(`The Automated Cron module runs cron operations for your site using normal browser/page requests instead of having to set up a separate cron job. The Automated Cron module checks at the end of each server response when cron operation was last ran and, if it has been too long since last run, it executes the cron tasks after sending a server response. For more information, see the <a href=":automated_cron-documentation">online documentation for the Automated Cron module</a>.`, crender.Args{
			":automated_cron-documentation": "https://www.drupal.org/documentation/modules/automated_cron",
		}).String() + "</p>"
		output += "<h2>" + t("Uses", nil).String() + "</h2>"
		output += "<dl>"
		output += "<dt>" + t("Configuring Automated Cron", nil).String() + "</dt>"
		output += "<dd>" + t(`On the <a href=":cron-settings">Cron page</a>, you can set the frequency (time interval) for running cron jobs.`, crender.Args{
			":cron-settings": cronSettings,
		}).String() + "</dd>"
		output += "<dt>" + t("Disabling Automated Cron", nil).String() + "</dt>"
		output += "<dd>" + t("To disable automated cron, the recommended method is to uninstall the module, to reduce site overhead. If you only want to disable it temporarily, you can set the frequency to Never on the Cron page, and then change the frequency back when you want to start it up again.", nil).String() + "</dd>"
		output += "</dl>"
		return output, nil
	}
	return nil, nil
}

// IntervalOptions are the "Run cron every" choices, in seconds.
var IntervalOptions = []int64{3600, 10800, 21600, 43200, 86400, 604800}

// FormSystemCronSettingsAlter is formSystemCronSettingsAlter(): the "Run cron every" select
// of automated_cron.settings:interval. formatInterval is date.formatter's formatInterval().
func FormSystemCronSettingsAlter(fm *phparray.Array, formatInterval func(seconds int64) string) error {
	options := phparray.Of(int64(0), t("Never", nil))
	for _, o := range IntervalOptions {
		options.Set(o, formatInterval(o))
	}
	cronElement, _ := fm.Value("cron").(*phparray.Array)
	if cronElement == nil {
		cronElement = phparray.New()
		fm.Set("cron", cronElement)
	}
	cronElement.Set("interval", phparray.Of(
		"#type", "select",
		"#title", t("Run cron every", nil),
		"#description", t(`More information about setting up scheduled tasks can be found by <a href=":url">reading the cron tutorial on drupal.org</a>.`, crender.Args{
			":url": "https://www.drupal.org/docs/8/administering-a-drupal-8-site/cron-automated-tasks",
		}),
		"#config_target", "automated_cron.settings:interval",
		"#options", options,
	))
	return nil
}
