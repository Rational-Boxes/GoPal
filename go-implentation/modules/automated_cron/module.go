package automated_cron

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/help"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// SubscriberID is the service ID of the subscriber (automated_cron.services.yml).
const SubscriberID = "automated_cron.subscriber"

// Module is the automated_cron module as the host loads it (doc 03 §3).
type Module struct{ sdk.BaseModule }

// New is the module; the static registry and the plugin shim both call it.
func New() sdk.Module { return &Module{sdk.BaseModule{ModName: "automated_cron", ModPath: Path}} }

// Register declares automated_cron.services.yml's subscriber and AutomatedCronHooks. The
// services it takes from the host's container: cron, config.factory, state, date.formatter
// and url_generator.
func (m *Module) Register(r *sdk.Registrar) error {
	c := r.Container()

	// automated_cron.subscriber: KernelEvents::TERMINATE => onTerminate, priority 100.
	sdk.Subscribe(r, eventsubscriber.KernelTerminate, SubscriberID+":onTerminate", 100, func(ctx context.Context, event *eventsubscriber.TerminateEvent) error {
		configFactory, err := sdk.Get[ConfigGetter](c, "config.factory")
		if err != nil {
			return err
		}
		state, err := sdk.Get[StateGetter](c, "state")
		if err != nil {
			return err
		}
		s := &Subscriber{
			Cron:          func() (cron.Interface, error) { return sdk.Get[cron.Interface](c, "cron") },
			ConfigFactory: configFactory,
			State:         state,
		}
		return s.OnTerminate(ctx, event)
	})

	// AutomatedCronHooks::help().
	sdk.Implement(r, help.Hook, func(ctx context.Context, routeName string, _ *routing.Match) (any, error) {
		return Help(ctx, routeName, func(ctx context.Context, route string) (string, error) {
			urls, err := sdk.Get[*routing.Generator](c, "url_generator")
			if err != nil {
				return "", err
			}
			return urls.GenerateFromRoute(ctx, route, nil, nil)
		})
	})

	// AutomatedCronHooks::formSystemCronSettingsAlter().
	sdk.Implement(r, form.AlterHook("form_system_cron_settings"), func(ctx context.Context, fm *phparray.Array, _ *form.State, _ string) error {
		formatter, err := sdk.Get[*datetime.DateFormatter](c, "date.formatter")
		if err != nil {
			return err
		}
		return FormSystemCronSettingsAlter(fm, func(seconds int64) string {
			return formatter.FormatInterval(seconds, 2, "")
		})
	})
	return nil
}
