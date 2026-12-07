package site

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cron"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/queue"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// This file is the container wiring of cron: the state service, the queue service and
// plugin.manager.queue_worker, the cron service (Drupal\Core\Cron) with the modules'
// hook_cron() implementations, the system module's cron routes (system.cron,
// system.run_cron, system.cron_settings) and the kernel.terminate stage that runs the
// modules' terminate listeners (automated_cron) once the response is sent.

// stateService is the state service. Drupal's State is a cache collector over the bootstrap
// cache bin, per request; Gopal's has a null bin (adapt: every read goes to key_value, so
// what another process wrote is seen at once) and is made per call.
type stateService struct{ conn *db.Connection }

func (s stateService) state() *state.State {
	return state.New(kv.DatabaseFactory{Conn: s.conn}, cache.NewNullBackend("bootstrap"), &lock.Null{})
}

// Get is get().
func (s stateService) Get(ctx context.Context, key string, def any) (any, error) {
	if s.conn == nil {
		return def, nil
	}
	return s.state().Get(ctx, key, def)
}

// Set is set().
func (s stateService) Set(ctx context.Context, key string, value any) error {
	if s.conn == nil {
		return errors.New("site: no database for state")
	}
	return s.state().Set(ctx, key, value)
}

// Delete is delete().
func (s stateService) Delete(ctx context.Context, key string) error {
	if s.conn == nil {
		return errors.New("site: no database for state")
	}
	return s.state().Delete(ctx, key)
}

// cronTime is datetime.time for a cron run: the request time is when the run (or the
// request) started.
type cronTime struct{ request int64 }

func (t cronTime) RequestTime() int64 { return t.request }
func (cronTime) CurrentTime() int64   { return time.Now().Unix() }
func (cronTime) CurrentMicroTime() float64 {
	return float64(time.Now().UnixMicro()) / 1e6
}

// requestTimeKey carries the request's REQUEST_TIME.
type requestTimeKey struct{}

func withRequestTime(ctx context.Context, t int64) context.Context {
	return context.WithValue(ctx, requestTimeKey{}, t)
}

// requestTime is the request's REQUEST_TIME, or now outside a request.
func requestTime(ctx context.Context) int64 {
	if t, ok := ctx.Value(requestTimeKey{}).(int64); ok {
		return t
	}
	return time.Now().Unix()
}

// writableKey carries the request's session write switch (the session handler's
// isSessionWritable()), which the account switcher turns off.
type writableKey struct{}

func withSessionWritable(ctx context.Context, flag *session.WritableFlag) context.Context {
	return context.WithValue(ctx, writableKey{}, flag)
}

func sessionWritable(ctx context.Context) *session.WritableFlag {
	if f, ok := ctx.Value(writableKey{}).(*session.WritableFlag); ok {
		return f
	}
	return &session.WritableFlag{}
}

// cronService is the cron service. Each run gets its own lock backend (Drupal's lock
// service belongs to the request; its locks are released at the end of it) and account
// switcher over the request's current user.
type cronService struct{ s *Site }

// Run is run().
func (c cronService) Run(ctx context.Context) (bool, error) {
	s := c.s
	if s.cfg.DB == nil {
		return false, errors.New("site: cron needs the database")
	}
	locks := lock.NewDatabase(s.cfg.DB)
	defer func() { _ = locks.ReleaseAll(context.WithoutCancel(ctx), "") }()
	current := currentUser(ctx)
	if current == nil {
		current = s.newCurrentUser(ctx)
	}
	clock := cronTime{request: requestTime(ctx)}
	metrics := mw.MetricsOf(ctx)
	run := &cron.Cron{
		Hooks:           s.cronHooks,
		Lock:            locks,
		QueueFactory:    s.queues,
		State:           s.state,
		AccountSwitcher: session.NewAccountSwitcher(current, sessionWritable(ctx)),
		Logger:          s.logger("cron"),
		QueueManager:    s.queueWorkers,
		Time:            clock,
		Logging: func(ctx context.Context) (bool, error) {
			cfg, err := s.configs.Factory.Get(ctx, "system.cron")
			if err != nil {
				return false, err
			}
			return phparray.ToBool(cfg.Get("logging")), nil
		},
		Metrics: metrics,
	}
	return run.Run(ctx)
}

// buildCron builds the state, queue, queue worker and cron services, the system module's
// cron controllers, form and access check, and puts the services in the sdk container.
// Without a database the cron routes have no controllers.
func (s *Site) buildCron() error {
	c := s.Registrations.Container
	c.Set("state", s.state)
	c.Set("date.formatter", s.DateFormatter)
	if s.cfg.DB == nil {
		return nil
	}
	if s.configs == nil {
		s.configs = NewConfigServices(s.cfg.DB, ModuleSource{DrupalRoot: s.cfg.DrupalRoot, PluginDir: s.cfg.PluginDir, HostABI: s.cfg.HostABI})
	}
	c.Set("config.factory", s.configs.Factory)

	// plugin.manager.queue_worker over the sdk modules' queue workers.
	s.queueWorkers = queue.NewWorkerManager()
	for _, def := range s.Registrations.QueueWorkers {
		def := def
		var deriver queue.Deriver
		if def.Deriver != nil {
			deriver = def.Deriver
		}
		s.queueWorkers.Register(def.Definition, func(pluginID string, definition *phparray.Array) (queue.Worker, error) {
			v, err := build(def.Module, func() (any, error) { return def.Factory(c, pluginID, definition) })
			if err != nil {
				return nil, err
			}
			w, ok := v.(queue.Worker)
			if !ok {
				return nil, fmt.Errorf("site: queue worker %s of module %s is a %T, not a queue worker", pluginID, def.Module, v)
			}
			return w, nil
		}, deriver)
	}
	// The queue service: queue.database for every queue (no queue settings).
	s.queues = &queue.Factory{Services: map[string]queue.FactoryInterface{
		"queue.database": &queue.DatabaseFactory{Conn: s.cfg.DB},
	}}
	s.cron = cronService{s}
	c.Set("cron", cron.Interface(s.cron))

	// The system module's cron routes.
	controller := system.CronController{Cron: s.cron}
	s.controllers[`Drupal\system\CronController::run`] = func(ctx context.Context, m *routing.Match) (*response, error) {
		if err := controller.Run(ctx); err != nil {
			return nil, err
		}
		// new Response('', 204).
		return &response{raw: httpfoundation.NewResponse("", http.StatusNoContent)}, nil
	}
	s.controllers[`Drupal\system\CronController::runManually`] = func(ctx context.Context, m *routing.Match) (*response, error) {
		if err := controller.RunManually(ctx); err != nil {
			return nil, err
		}
		return s.redirectTo(ctx, "system.status", nil)
	}
	cronForm := system.NewCronForm(s.configs.Factory, s.configs.TypedConfig, s.validateConfig)
	cronForm.State = s.state
	cronForm.Cron = s.cron
	cronForm.DateFormatter = s.DateFormatter
	cronForm.ModuleExists = s.moduleExists
	cronForm.CronURL = func(ctx context.Context, key any) (string, error) {
		return s.URLs.GenerateFromRoute(ctx, "system.cron", phparray.Of("key", key), phparray.Of("absolute", true))
	}
	s.controllers[`Drupal\system\Form\CronForm`] = s.formController(cronForm)
	return nil
}

// validateConfig is TypedConfigManager::createFromNameAndData($name, $data)->validate().
func (s *Site) validateConfig(ctx context.Context, name string, data *phparray.Array) ([]form.ConfigViolation, error) {
	typed, err := s.configs.TypedConfig.CreateFromNameAndData(name, data)
	if err != nil {
		return nil, err
	}
	list, err := typed.Validate()
	if err != nil || list == nil {
		return nil, err
	}
	var out []form.ConfigViolation
	for _, v := range list.Violations() {
		out = append(out, form.ConfigViolation{PropertyPath: v.PropertyPath(), Message: v.Message()})
	}
	return out, nil
}

// moduleExists is module_handler->moduleExists().
func (s *Site) moduleExists(name string) bool {
	for _, m := range s.modules {
		if m.Name == name {
			return true
		}
	}
	return false
}

// cronHooks are the hook_cron() implementations in module order: the host's system module's
// (SystemHooks::cron()) and the sdk modules'.
func (s *Site) cronHooks() []sdk.Implementation[sdk.CronHook] {
	byModule := map[string][]sdk.Implementation[sdk.CronHook]{}
	for _, impl := range sdk.Implementations(s.Registrations, sdk.HookCron) {
		byModule[impl.Module] = append(byModule[impl.Module], impl)
	}
	var list []sdk.Implementation[sdk.CronHook]
	for _, m := range s.modules {
		if m.Name == "system" {
			hook := &system.CronHook{
				Flood:        s.Flood,
				CacheBins:    s.cacheBins,
				QueueWorkers: s.queueWorkers,
				Queues:       s.queues,
			}
			list = append(list, sdk.Implementation[sdk.CronHook]{Module: "system", Fn: hook.Cron})
		}
		list = append(list, byModule[m.Name]...)
	}
	return list
}

// cacheBins is Cache::getBins(): the cache bins the site made.
func (s *Site) cacheBins() []cache.Backend {
	if s.caches == nil {
		return nil
	}
	return s.caches.allBins()
}

// RunCron is `gopal cron`: one cron run, as from the command line.
func (s *Site) RunCron(ctx context.Context) (bool, error) {
	if s.cron == nil {
		return false, errors.New("site: cron needs the database")
	}
	return s.cron.Run(ctx)
}

// terminate is the kernel.terminate stage (HttpKernel::terminate()): the modules' listeners
// run once the response is sent, with the request's context detached from the client
// (ignore_user_abort: a client that goes away does not stop cron). An error is logged.
func (s *Site) terminate(ctx context.Context, w http.ResponseWriter, r *http.Request, response httpfoundation.ResponseInterface) {
	listeners := sdk.Subscribers(s.Registrations, eventsubscriber.KernelTerminate)
	if len(listeners) == 0 {
		return
	}
	// fastcgi_finish_request(): the client has the whole response before the listeners run.
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	ctx = context.WithoutCancel(ctx)
	event := eventsubscriber.NewTerminateEvent(routing.RequestFromHTTP(r), response, requestTime(ctx), false)
	for _, l := range listeners {
		l := l
		var err error
		func() {
			defer sdk.Recover(l.Module, &err)
			err = l.Fn(ctx, event)
		}()
		if err != nil {
			s.logError(ctx, "kernel.terminate listener "+l.ID+" failed", err)
			return
		}
	}
}

// formAlters are the sdk modules' hook_form_alter() implementations as Builder.FormAlter
// functions, one per module in module order (ModuleHandler::alter() calls each module's
// implementations of the hooks in turn).
func (s *Site) formAlters() []func(ctx context.Context, hook string, fm *phparray.Array, state *form.State, formID string) error {
	var list []func(ctx context.Context, hook string, fm *phparray.Array, state *form.State, formID string) error
	for _, m := range s.modules {
		module := m.Name
		list = append(list, func(ctx context.Context, hook string, fm *phparray.Array, state *form.State, formID string) (err error) {
			for _, impl := range sdk.Implementations(s.Registrations, form.AlterHook(hook)) {
				if impl.Module != module {
					continue
				}
				func() {
					defer sdk.Recover(module, &err)
					err = impl.Fn(ctx, fm, state, formID)
				}()
				if err != nil {
					return err
				}
			}
			return nil
		})
	}
	return list
}

// cronAccess is access_check.cron (CronAccessCheck) over the state service.
func (s *Site) cronAccess(ctx context.Context, args *access.Arguments) (access.Result, error) {
	return system.CronAccessCheck{State: s.state, Logger: s.logger("cron")}.Access(ctx, args)
}
