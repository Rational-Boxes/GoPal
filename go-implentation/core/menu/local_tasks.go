package menu

import (
	"context"
	"errors"
	"io/fs"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// LocalTask is a LocalTaskDefault plugin definition from a links.task.yml file.
type LocalTask struct {
	ID              string
	Title           string
	RouteName       string
	BaseRoute       string
	ParentID        string
	RouteParameters *phparray.Array
	Options         *phparray.Array
	Weight          *int64
}

// weight is getWeight(): a task on its base route is -10 unless set.
func (t *LocalTask) weight() int64 {
	if t.Weight != nil {
		return *t.Weight
	}
	if t.BaseRoute == t.RouteName {
		return -10
	}
	return 0
}

// LocalTaskManager is Drupal\Core\Menu\LocalTaskManager over the static task definitions of
// links.task.yml files. Derivers, custom task classes and hook_menu_local_tasks_alter are not
// ported; definitions with a deriver or class are skipped.
type LocalTaskManager struct {
	Router *routing.Router
	// Access is the access_manager service: checkNamedRoute().
	Access routing.NamedRouteAccessChecker
	tasks  []*LocalTask
	byID   map[string]*LocalTask
}

// NewLocalTaskManager returns a manager without definitions.
func NewLocalTaskManager(router *routing.Router, access routing.NamedRouteAccessChecker) *LocalTaskManager {
	return &LocalTaskManager{Router: router, Access: access, byID: map[string]*LocalTask{}}
}

// LoadModuleTasks adds the tasks of MODULE.links.task.yml under path in root. Tasks whose
// route does not exist are skipped, as their links could not be built.
func (m *LocalTaskManager) LoadModuleTasks(root fs.FS, module, path string) error {
	data, err := fs.ReadFile(root, path+"/"+module+".links.task.yml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	decoded, err := serialization.YAMLDecode(string(data))
	if err != nil {
		return err
	}
	defs, _ := decoded.(*phparray.Array)
	if defs == nil {
		return nil
	}
	for id, v := range defs.All() {
		def, ok := v.(*phparray.Array)
		if !ok || def.Has("deriver") || def.Has("class") {
			continue
		}
		t := &LocalTask{
			ID:        phparray.ScalarString(id),
			Title:     phparray.ScalarString(def.Value("title")),
			RouteName: phparray.ScalarString(def.Value("route_name")),
			BaseRoute: phparray.ScalarString(def.Value("base_route")),
			ParentID:  phparray.ScalarString(def.Value("parent_id")),
		}
		t.RouteParameters, _ = def.Value("route_parameters").(*phparray.Array)
		t.Options, _ = def.Value("options").(*phparray.Array)
		if w, ok := def.Get("weight"); ok && w != nil {
			n := phparray.ToInt(w)
			t.Weight = &n
		}
		if m.Router.Route(t.RouteName) == nil {
			continue
		}
		m.tasks = append(m.tasks, t)
		m.byID[t.ID] = t
	}
	return nil
}

// tree is getLocalTasksForRoute(): the tasks per level, and which are active parents.
func (m *LocalTaskManager) tree(routeName string) (levels [][]*LocalTask, active map[string]bool) {
	baseRoute := func(t *LocalTask) string {
		if t.ParentID != "" {
			if p, ok := m.byID[t.ParentID]; ok {
				return p.BaseRoute
			}
		}
		return t.BaseRoute
	}
	var baseRoutes []string
	seen := map[string]bool{}
	parents := map[string]bool{}
	for _, t := range m.tasks {
		if t.RouteName == routeName {
			if b := baseRoute(t); b != "" && !seen[b] {
				seen[b] = true
				baseRoutes = append(baseRoutes, b)
			}
			parents[t.ID] = true
			if t.ParentID != "" {
				parents[t.ParentID] = true
			}
		}
	}
	children := map[string][]*LocalTask{}
	for _, t := range m.tasks {
		if seen[baseRoute(t)] && (t.ParentID == "" || parents[t.ParentID]) {
			parent := "> " + baseRoute(t)
			if t.ParentID != "" {
				parent = t.ParentID
			}
			children[parent] = append(children[parent], t)
		}
	}
	active = map[string]bool{}
	for _, base := range baseRoutes {
		level := 0
		next := "> " + base
		for next != "" {
			parent := next
			next = ""
			for _, t := range children[parent] {
				for len(levels) <= level {
					levels = append(levels, nil)
				}
				levels[level] = append(levels[level], t)
				if parents[t.ID] && routeName != t.RouteName {
					active[t.ID] = true
				}
				if _, ok := children[t.ID]; ok {
					next = t.ID
				}
			}
			level++
		}
	}
	return levels, active
}

// LocalTasks is getLocalTasks($route_name, $level): the menu_local_task elements of a level
// for the current route match.
func (m *LocalTaskManager) LocalTasks(ctx context.Context, match *routing.Match, level int) (*phparray.Array, error) {
	out := phparray.New()
	if match == nil {
		return out, nil
	}
	levels, active := m.tree(match.RouteName())
	if level >= len(levels) {
		return out, nil
	}
	var account sdk.Account
	if req := sdk.FromContext(ctx); req != nil {
		account = req.User
	}
	raw := match.ParamsArray()
	for _, t := range levels[level] {
		route := m.Router.Route(t.RouteName)
		params := phparray.New()
		if t.RouteParameters != nil {
			params = t.RouteParameters.Copy()
		}
		for _, v := range route.Variables() {
			if !params.Has(v) && raw.Has(v) {
				params.Set(v, raw.Value(v))
			}
		}
		isActive := match.RouteName() == t.RouteName
		if isActive {
			for k, v := range params.All() {
				if phparray.ScalarString(raw.Value(k)) != phparray.ScalarString(v) {
					isActive = false
				}
			}
		}
		isActive = isActive || active[t.ID]
		options := phparray.New()
		if t.Options != nil {
			options = t.Options.Copy()
		}
		if active[t.ID] {
			attrs, _ := options.Value("attributes").(*phparray.Array)
			if attrs == nil {
				attrs = phparray.New()
				options.Set("attributes", attrs)
			}
			classes, _ := attrs.Value("class").(*phparray.Array)
			if classes == nil {
				classes = phparray.New()
				attrs.Set("class", classes)
			}
			has := false
			for _, c := range classes.Values() {
				if c == "is-active" {
					has = true
				}
			}
			if !has {
				classes.Append("is-active")
			}
		}
		access := false
		if account != nil {
			var err error
			if access, err = m.Access.CheckNamedRoute(ctx, t.RouteName, params, account); err != nil {
				return nil, err
			}
		}
		out.Set(t.ID, phparray.Of(
			"#theme", "menu_local_task",
			"#link", phparray.Of(
				"title", crender.NewFormattableMarkup(t.Title, nil),
				"url", routing.FromRoute(t.RouteName, params, nil),
				"localized_options", options,
			),
			"#active", isActive,
			"#weight", t.weight(),
			"#access", access,
		))
	}
	return out, nil
}
