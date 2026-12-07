package system

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
)

// The system module's cron parts: SystemHooks::cron() (hook_cron), CronAccessCheck
// (_access_system_cron), CronController (system.cron, system.run_cron) and CronForm
// (system.cron_settings).

// StateGetter is the part of StateInterface the cron parts read; *state.State implements
// it.
type StateGetter interface {
	Get(ctx context.Context, key string, def any) (any, error)
}

// CronHook is SystemHooks::cron(): it removes older rows from the flood, cache and queue
// tables.
//
// Not ported (Gopal has no counterpart yet): the expirable key/value database store's
// garbage collection (keyvalue.expirable.database: no key_value_expire store), the
// file.htaccess_writer's ensure() (no file system service), the security advisories fetch
// (system.advisories; no HTTP client service) and FieldPurger::purgeBatch() (no field
// storage). Temporary files are file_cron()'s, and Gopal has no file module. Sessions are
// not collected by cron in Drupal either (PHP's session garbage collection does it).
type CronHook struct {
	// Flood is \Drupal::flood().
	Flood flood.Backend
	// CacheBins is Cache::getBins(): the cache bins the site has.
	CacheBins func() []cache.Backend
	// QueueWorkers is plugin.manager.queue_worker; Queues the queue service.
	QueueWorkers interface{ Definitions() *phparray.Array }
	Queues       cron.QueueFactory
}

// Cron is cron().
func (h *CronHook) Cron(ctx context.Context) error {
	// Clean up the flood.
	if h.Flood != nil {
		if err := h.Flood.GarbageCollection(ctx); err != nil {
			return err
		}
	}
	if h.CacheBins != nil {
		for _, b := range h.CacheBins() {
			if err := b.GarbageCollection(ctx); err != nil {
				return err
			}
		}
	}
	// Clean up any garbage in the queue service.
	if h.QueueWorkers != nil && h.Queues != nil {
		for _, k := range h.QueueWorkers.Definitions().Keys() {
			q, err := h.Queues.Get(phparray.ScalarString(k), false)
			if err != nil {
				return err
			}
			if gc, ok := q.(queue.GarbageCollector); ok {
				if err := gc.GarbageCollection(ctx); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// CronAccessCheck is Drupal\system\Access\CronAccessCheck (access_check.cron, applies to
// _access_system_cron): the key must be the system.cron_key state value, and the site not
// in maintenance mode.
type CronAccessCheck struct {
	State StateGetter
	// Logger is \Drupal::logger('cron').
	Logger logger.Logger
}

// Access is access($key).
func (c CronAccessCheck) Access(ctx context.Context, args *access.Arguments) (access.Result, error) {
	key := args.Get("key")
	cronKey, err := c.State.Get(ctx, "system.cron_key", nil)
	if err != nil {
		return nil, err
	}
	if !phparray.LooseEqual(key, cronKey) {
		c.Logger.Log(ctx, logger.Notice, "Cron could not run because an invalid key was used.", phparray.New())
		return access.Forbidden().SetCacheMaxAge(0), nil
	}
	maintenance, err := c.State.Get(ctx, "system.maintenance_mode", nil)
	if err != nil {
		return nil, err
	}
	if phparray.ToBool(maintenance) {
		c.Logger.Log(ctx, logger.Notice, "Cron could not run because the site is in maintenance mode.", phparray.New())
		return access.Forbidden().SetCacheMaxAge(0), nil
	}
	return access.Allowed().SetCacheMaxAge(0), nil
}

// CronController is Drupal\system\CronController.
type CronController struct {
	Cron cron.Interface
}

// Run is run(): cron runs once; the response is 204 No Content (the caller makes it).
func (c CronController) Run(ctx context.Context) error {
	_, err := c.Cron.Run(ctx)
	return err
}

// RunManually is runManually(): cron runs, with a status or error message; the caller
// redirects to system.status.
func (c CronController) RunManually(ctx context.Context) error {
	ran, err := c.Cron.Run(ctx)
	if err != nil {
		return err
	}
	cronRunMessage(ctx, ran)
	return nil
}

func cronRunMessage(ctx context.Context, ran bool) {
	if ran {
		messenger.Messenger{}.AddMessage(ctx, t("Cron ran successfully."), messenger.TypeStatus)
	} else {
		messenger.Messenger{}.AddMessage(ctx, t("Cron run failed."), messenger.TypeError)
	}
}

// CronForm is Drupal\system\Form\CronForm (system_cron_settings): run cron, the last run,
// the external cron URL and system.cron's logging setting.
type CronForm struct {
	*form.ConfigForm
	State         StateGetter
	Cron          cron.Interface
	DateFormatter *datetime.DateFormatter
	// ModuleExists is moduleHandler->moduleExists().
	ModuleExists func(module string) bool
	// CronURL is Url::fromRoute('system.cron', ['key' => $key], ['absolute' => TRUE])
	// ->toString().
	CronURL func(ctx context.Context, key any) (string, error)
}

var (
	_ form.Form            = (*CronForm)(nil)
	_ form.HandlerProvider = (*CronForm)(nil)
)

// NewCronForm is the form with its ConfigFormBase: system.cron is its editable config.
func NewCronForm(configFactory form.ConfigFactory, typedConfig config.TypedConfigManager, validate form.ConfigValidator) *CronForm {
	base := form.NewConfigFormBase(configFactory, typedConfig, func() []string { return []string{"system.cron"} })
	return &CronForm{ConfigForm: &form.ConfigForm{ConfigFormBase: base, Messenger: messenger.Messenger{}, Validate: validate}}
}

// FormID is getFormId().
func (f *CronForm) FormID() string { return "system_cron_settings" }

// Handlers are the form's other handlers: ::runCron.
func (f *CronForm) Handlers() map[string]form.Handler {
	return map[string]form.Handler{"runCron": f.RunCron}
}

// BuildForm is buildForm().
func (f *CronForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	fm.Set("description", phparray.Of(
		"#markup", "<p>"+t("Cron takes care of running periodic tasks like checking for updates and indexing content for search.").String()+"</p>",
	))
	fm.Set("run", phparray.Of(
		"#type", "submit",
		"#value", t("Run cron"),
		"#submit", phparray.List("::runCron"),
	))
	timeAgo, err := f.State.Get(ctx, "system.cron_last", nil)
	if err != nil {
		return nil, err
	}
	var status string
	if phparray.ToBool(timeAgo) {
		status = "<p>" + crender.NewFormattableMarkup("Last run: %time ago.", crender.Args{
			"%time": f.DateFormatter.FormatTimeDiffSince(phparray.ToInt(timeAgo), datetime.DiffOptions{}).String,
		}).String() + "</p>"
	} else {
		status = "<p>" + t("Last run: never").String() + "</p>"
	}
	fm.Set("status", phparray.Of("#markup", status))

	key, err := f.State.Get(ctx, "system.cron_key", nil)
	if err != nil {
		return nil, err
	}
	cronURL, err := f.CronURL(ctx, key)
	if err != nil {
		return nil, err
	}
	fm.Set("cron_url", phparray.Of(
		"#markup", "<p>"+crender.NewFormattableMarkup(`To run cron from outside the site, go to <a href=":cron" class="system-cron-settings__link">@cron</a>`, crender.Args{
			":cron": cronURL,
			"@cron": cronURL,
		}).String()+"</p>",
	))

	if f.ModuleExists == nil || !f.ModuleExists("automated_cron") {
		fm.Set("automated_cron", phparray.Of(
			"#markup", t("Install the <em>Automated Cron</em> module to allow cron execution at the end of a server response."),
		))
	}

	fm.Set("cron", phparray.Of(
		"#title", t("Cron settings"),
		"#type", "details",
		"#open", true,
	))
	fm.Value("cron").(*phparray.Array).Set("logging", phparray.Of(
		"#type", "checkbox",
		"#title", t("Detailed cron logging"),
		"#config_target", "system.cron:logging",
		"#description", t("Run times of individual cron jobs will be written to watchdog"),
	))

	return f.ConfigForm.BuildForm(ctx, fm, state)
}

// RunCron is runCron(), the "Run cron" button's submit handler.
func (f *CronForm) RunCron(ctx context.Context, _ *phparray.Array, _ *form.State) error {
	ran, err := f.Cron.Run(ctx)
	if err != nil {
		return err
	}
	cronRunMessage(ctx, ran)
	return nil
}
