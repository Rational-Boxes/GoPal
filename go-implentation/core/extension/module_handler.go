package extension

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// ModuleListEntry is one entry of the container.modules parameter the module handler is
// built from.
type ModuleListEntry struct {
	Name     string
	Type     string
	Pathname string
	Filename string // "" for none
}

// CallableResolver turns a hook implementation's identifier ("module_hook_name" or
// "Drupal\x\Hook\Foo::bar", as the hook collector recorded it) into its listener.
type CallableResolver interface {
	Callable(identifier string) (hook.Listener, error)
}

// FunctionResolver is the optional part of a CallableResolver that legacyInvoke() needs:
// the procedural function of that name (MODULE_HOOK), if one is registered and is not
// marked #[LegacyHook]. Without it Invoke has no fallback.
type FunctionResolver interface {
	Function(name string) (hook.Listener, bool)
}

// ModuleHandler is Drupal\Core\Extension\ModuleHandler: the installed modules and the hooks
// they implement.
//
// What the hook collector found is read, as in PHP, from the hook_data key/value collection
// (hook_list: hook => identifier => module, in order; includes, group_includes and
// packed_order_operations), through the bootstrap cache. Gopal
// loads no files: a module's code is compiled in, so Load and LoadInclude only record and
// locate, and legacyInvoke()'s MODULE_HOOK() fallback goes through FunctionResolver. Not safe
// for concurrent use.
type ModuleHandler struct {
	root     fs.FS
	modules  *Extensions
	kv       kv.Factory
	resolver CallableResolver
	cache    cache.Backend

	// Deprecated, Warn and Notice receive E_USER_DEPRECATED, E_USER_WARNING and
	// E_USER_NOTICE messages; nil Warn and Notice log with slog.
	Deprecated func(message string)
	Warn       func(message string)
	Notice     func(message string)

	loaded         bool
	loadedFiles    map[string]bool
	includeFiles   map[string]string // "" for not found
	hookData       *phparray.Array   // nil until read
	lists          map[string]*hook.ImplementationList
	listOrder      []string // the order lists were built in (PHP's array order)
	alterListeners map[string][]alterEntry
	orderingRules  map[string][]hook.OrderOperation
}

type alterEntry struct {
	identifier string
	listener   hook.Listener
}

// NewModuleHandler is ModuleHandler::__construct().
func NewModuleHandler(root fs.FS, moduleList []ModuleListEntry, kvf kv.Factory, resolver CallableResolver, c cache.Backend) *ModuleHandler {
	h := &ModuleHandler{root: root, kv: kvf, resolver: resolver, cache: c, loadedFiles: map[string]bool{}, includeFiles: map[string]string{}}
	var list []*Extension
	for _, m := range moduleList {
		list = append(list, NewExtension(root, m.Type, m.Pathname, m.Filename))
	}
	h.modules = NewExtensions(list)
	h.ResetImplementations()
	return h
}

func (h *ModuleHandler) deprecated(msg string) {
	if h.Deprecated != nil {
		h.Deprecated(msg)
	}
}

// Load is load(): whether the module is in the list.
func (h *ModuleHandler) Load(name string) bool {
	if h.loadedFiles[name] {
		return true
	}
	if e := h.modules.Get(name); e != nil {
		e.Load()
		h.loadedFiles[name] = true
		return true
	}
	return false
}

// LoadAll is loadAll().
func (h *ModuleHandler) LoadAll() {
	if !h.loaded {
		for _, e := range h.modules.All() {
			h.Load(e.Name())
		}
		h.loaded = true
	}
}

// Reload is reload().
func (h *ModuleHandler) Reload() {
	h.loaded = false
	h.LoadAll()
}

// IsModuleLoaded reports whether Load has loaded the module (PHP's $loadedFiles; in
// PHP the test is function_exists() on the module's functions).
func (h *ModuleHandler) IsModuleLoaded(name string) bool { return h.loadedFiles[name] }

// IsLoaded is isLoaded().
func (h *ModuleHandler) IsLoaded() bool { return h.loaded }

// ModuleList is getModuleList().
func (h *ModuleHandler) ModuleList() *Extensions { return h.modules }

// Module is getModule(): ErrUnknownExtension when the module is not installed.
func (h *ModuleHandler) Module(name string) (*Extension, error) {
	if e := h.modules.Get(name); e != nil {
		return e, nil
	}
	return nil, &unknownExtensionError{fmt.Sprintf("The module %s does not exist.", name)}
}

// SetModuleList is setModuleList().
func (h *ModuleHandler) SetModuleList(list *Extensions) {
	if list == nil {
		list = NewExtensions(nil)
	}
	h.modules = list
	h.ResetImplementations()
}

// BuildModuleDependencies is buildModuleDependencies().
func (h *ModuleHandler) BuildModuleDependencies(modules *Extensions) *Extensions {
	return BuildModuleDependencies(modules)
}

// ModuleExists is moduleExists().
func (h *ModuleHandler) ModuleExists(module string) bool { return h.modules.Get(module) != nil }

// LoadAllIncludes is the deprecated loadAllIncludes().
func (h *ModuleHandler) LoadAllIncludes(kind, name string) {
	h.deprecated("ModuleHandler::loadAllIncludes() is deprecated in drupal:11.3.0 and is removed from drupal:13.0.0. There is no replacement. See https://www.drupal.org/node/3536432")
	for _, e := range h.modules.All() {
		h.LoadInclude(e.Name(), kind, name)
	}
}

// LoadInclude is loadInclude(): the path of the module's NAME.TYPE file (name "" is the
// module's name) relative to the root, "" when there is none. Nothing is loaded.
func (h *ModuleHandler) LoadInclude(module, kind, name string) string {
	if name == "" {
		name = module
	}
	key := kind + ":" + module + ":" + name
	if f, ok := h.includeFiles[key]; ok {
		return f
	}
	if e := h.modules.Get(module); e != nil {
		file := e.Path() + "/" + name + "." + kind
		if fi, err := fs.Stat(h.root, file); err == nil && fi.Mode().IsRegular() {
			h.includeFiles[key] = file
			return file
		}
		h.includeFiles[key] = ""
	}
	return ""
}

// HookInfo is getHookInfo(): always empty in Drupal 11.
func (h *ModuleHandler) HookInfo() *phparray.Array { return phparray.New() }

// ResetImplementations is resetImplementations().
func (h *ModuleHandler) ResetImplementations() {
	h.alterListeners = map[string][]alterEntry{}
	h.lists = map[string]*hook.ImplementationList{}
	h.listOrder = nil
}

// HasImplementations is hasImplementations($hook) with no modules given.
func (h *ModuleHandler) HasImplementations(ctx context.Context, hookName string) (bool, error) {
	list, err := h.implementationList(ctx, hookName)
	if err != nil {
		return false, err
	}
	return list.HasImplementations(), nil
}

// HasImplementationsFor is hasImplementations($hook, $modules).
func (h *ModuleHandler) HasImplementationsFor(ctx context.Context, hookName string, modules ...string) (bool, error) {
	list, err := h.implementationList(ctx, hookName)
	if err != nil {
		return false, err
	}
	return list.HasImplementationsForModules(modules), nil
}

// InvokeAllWith is invokeAllWith(): callback for each listener with its module, in order.
func (h *ModuleHandler) InvokeAllWith(ctx context.Context, hookName string, callback func(l hook.Listener, module string) error) error {
	list, err := h.implementationList(ctx, hookName)
	if err != nil {
		return err
	}
	for i, l := range list.Listeners {
		if err := callback(l, list.Modules[i]); err != nil {
			return err
		}
	}
	return nil
}

// Invoke is invoke(): the module's implementation's result, nil when it has none. A module
// implementing the hook more than once is an error (PHP's \LogicException).
func (h *ModuleHandler) Invoke(ctx context.Context, module, hookName string, args ...any) (any, error) {
	list, err := h.implementationList(ctx, hookName)
	if err != nil {
		return nil, err
	}
	listeners := list.ForModule(module)
	if len(listeners) > 1 {
		return nil, fmt.Errorf("Module %s should not implement %s more than once", module, hookName)
	}
	if len(listeners) == 1 {
		return listeners[0](args...)
	}
	// legacyInvoke(): PHP's function_exists() finds a function once its module's file is
	// loaded; Go code is compiled in, so the module must be installed.
	if h.Load(module) {
		if fr, ok := h.resolver.(FunctionResolver); ok {
			if f, ok := fr.Function(module + "_" + hookName); ok {
				return f(args...)
			}
		}
	}
	return nil, nil
}

// InvokeAll is invokeAll(): array results are merged with NestedArray::mergeDeep(), other
// non-nil results appended.
func (h *ModuleHandler) InvokeAll(ctx context.Context, hookName string, args ...any) (*phparray.Array, error) {
	out := phparray.New()
	err := h.InvokeAllWith(ctx, hookName, func(l hook.Listener, _ string) error {
		result, err := l(args...)
		if err != nil {
			return err
		}
		if a, ok := result.(*phparray.Array); ok {
			out = utility.MergeDeep(out, a)
		} else if result != nil {
			out.Append(result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (h *ModuleHandler) implementingModules(ctx context.Context, hookName string) ([]string, error) {
	list, err := h.implementationList(ctx, hookName)
	if err != nil {
		return nil, err
	}
	var modules []string
	for _, m := range list.Modules { // array_unique()
		if !contains(modules, m) {
			modules = append(modules, m)
		}
	}
	return modules, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (h *ModuleHandler) triggerDeprecation(ctx context.Context, description, hookName string) error {
	modules, err := h.implementingModules(ctx, hookName)
	if err != nil {
		return err
	}
	if len(modules) > 0 {
		h.deprecated("The deprecated hook hook_" + hookName + "() is implemented in these modules: " + strings.Join(modules, ", ") + ". " + description)
	}
	return nil
}

// InvokeDeprecated is invokeDeprecated().
func (h *ModuleHandler) InvokeDeprecated(ctx context.Context, description, module, hookName string, args ...any) (any, error) {
	result, err := h.Invoke(ctx, module, hookName, args...)
	if err != nil {
		return nil, err
	}
	return result, h.triggerDeprecation(ctx, description, hookName)
}

// InvokeAllDeprecated is invokeAllDeprecated().
func (h *ModuleHandler) InvokeAllDeprecated(ctx context.Context, description, hookName string, args ...any) (*phparray.Array, error) {
	result, err := h.InvokeAll(ctx, hookName, args...)
	if err != nil {
		return nil, err
	}
	return result, h.triggerDeprecation(ctx, description, hookName)
}

// Alter is alter($type, $data, $context1, $context2) for one type: the TYPE_alter
// listeners in order. data and the contexts are passed as given; listeners change them
// through pointers or reference types.
func (h *ModuleHandler) Alter(ctx context.Context, kind string, data, context1, context2 any) error {
	return h.AlterTypes(ctx, []string{kind}, data, context1, context2)
}

// AlterTypes is alter() with an array of types: the listeners of all their alter hooks,
// combined and ordered as Drupal combines them.
func (h *ModuleHandler) AlterTypes(ctx context.Context, types []string, data, context1, context2 any) error {
	entries, err := h.alterEntries(ctx, types)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if _, err := e.listener(data, context1, context2); err != nil {
			return err
		}
	}
	return nil
}

func (h *ModuleHandler) alterEntries(ctx context.Context, types []string) ([]alterEntry, error) {
	cid := strings.Join(types, ",")
	if entries, ok := h.alterListeners[cid]; ok {
		return entries, nil
	}
	hooks := make([]string, len(types))
	for i, t := range types {
		hooks[i] = t + "_alter"
	}
	entries, err := h.combinedListeners(ctx, hooks)
	if err != nil {
		return nil, err
	}
	h.alterListeners[cid] = entries
	return entries, nil
}

// combinedListeners is getCombinedListeners().
func (h *ModuleHandler) combinedListeners(ctx context.Context, hooks []string) ([]alterEntry, error) {
	type indexed struct {
		index int
		list  *hook.ImplementationList
	}
	var lists []indexed
	for i, name := range hooks {
		list, err := h.implementationList(ctx, name)
		if err != nil {
			return nil, err
		}
		if list.HasImplementations() {
			lists = append(lists, indexed{i, list})
		}
	}
	if len(lists) == 0 {
		return []alterEntry{}, nil
	}
	if len(lists) == 1 && lists[0].index == 0 { // array_keys($lists) === [0]
		out := make([]alterEntry, len(lists[0].list.Listeners))
		for i, l := range lists[0].list.Listeners {
			out[i] = alterEntry{lists[0].list.Identifiers[i], l}
		}
		return out, nil
	}
	listeners := map[string]hook.Listener{}
	modulesByID := hook.NewOrderedMap()
	var moduleOrder []string
	idsByModule := map[string][]string{}
	for _, il := range lists {
		for i, l := range il.list.Listeners {
			module, id := il.list.Modules[i], il.list.Identifiers[i]
			if other, ok := modulesByID.Get(id); ok {
				h.duplicateAlterListener(hooks, module, other, id)
				continue
			}
			listeners[id] = l
			modulesByID.Set(id, module)
			if _, ok := idsByModule[module]; !ok {
				moduleOrder = append(moduleOrder, module)
			}
			idsByModule[module] = append(idsByModule[module], id)
		}
	}
	modules, err := h.reOrderModulesForAlter(ctx, moduleOrder, hooks[0])
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range modules {
		ids = append(ids, idsByModule[m]...)
	}
	for _, name := range hooks {
		rules, err := h.hookOrderingRules(ctx, name)
		if err != nil {
			return nil, err
		}
		for _, rule := range rules {
			ids = rule.Apply(ids, modulesByID)
		}
	}
	out := make([]alterEntry, len(ids))
	for i, id := range ids {
		out[i] = alterEntry{id, listeners[id]}
	}
	return out, nil
}

// duplicateAlterListener is triggerErrorForDuplicateAlterHookListener(). Identifiers with
// "::" are methods; the others functions.
func (h *ModuleHandler) duplicateAlterListener(hooks []string, module, other, id string) {
	impl := "function " + id + "()"
	if strings.Contains(id, "::") {
		impl = "method " + id + "()"
	}
	// FormattableMarkup's @ placeholders are HTML-escaped, quotes included.
	esc := utility.Escape
	impl = esc(impl)
	list := esc("['" + strings.Join(hooks, "', '") + "']")
	if other != module {
		msg := "The " + impl + " is registered for more than one of the alter hooks " + list + " from the current ->alter() call, on behalf of different modules " + esc("'"+module+"'") + " and " + esc("'"+other+"'") + ". Only one instance will be part of the implementation list for this hook combination. For the purpose of ordering, the module " + esc("'"+module+"'") + " will be used."
		if h.Warn != nil {
			h.Warn(msg)
		} else {
			slog.Warn(msg)
		}
		return
	}
	msg := "The " + impl + " is registered for more than one of the alter hooks " + list + " from the current ->alter() call. Only one instance will be part of the implementation list for this hook combination."
	if h.Notice != nil {
		h.Notice(msg)
	} else {
		slog.Info(msg)
	}
}

// reOrderModulesForAlter is reOrderModulesForAlter(): module-list order ("core" last), then
// hook_module_implements_alter().
func (h *ModuleHandler) reOrderModulesForAlter(ctx context.Context, modules []string, hookName string) ([]string, error) {
	var ordered []string
	for _, e := range h.modules.All() {
		if contains(modules, e.Name()) {
			ordered = append(ordered, e.Name())
		}
	}
	if h.modules.Get("core") == nil && contains(modules, "core") {
		ordered = append(ordered, "core")
	}
	implementations := phparray.New()
	for _, m := range ordered {
		implementations.Set(m, false)
	}
	if err := h.Alter(ctx, "module_implements", implementations, hookName, nil); err != nil {
		return nil, err
	}
	out := make([]string, 0, implementations.Len())
	for _, k := range implementations.Keys() {
		out = append(out, phpString(k))
	}
	return out, nil
}

// AlterDeprecated is alterDeprecated().
func (h *ModuleHandler) AlterDeprecated(ctx context.Context, description string, types []string, data, context1, context2 any) error {
	if err := h.AlterTypes(ctx, types, data, context1, context2); err != nil {
		return err
	}
	entries := h.alterListeners[strings.Join(types, ",")]
	if len(entries) > 0 {
		ids := make([]string, len(entries))
		for i, e := range entries {
			ids[i] = e.identifier
		}
		h.deprecated("The deprecated alter hook hook_" + types[0] + "_alter() is implemented in these locations: " + strings.Join(ids, ", ") + ". " + description)
	}
	return nil
}

// ModuleDirectories is getModuleDirectories(): module => directory relative to the root
// (PHP prefixes the root's absolute path).
func (h *ModuleHandler) ModuleDirectories() *phparray.Array {
	out := phparray.New()
	for _, e := range h.modules.All() {
		out.Set(e.Name(), e.Path())
	}
	return out
}

// hookOrderingRules is getHookOrderingRules().
func (h *ModuleHandler) hookOrderingRules(ctx context.Context, hookName string) ([]hook.OrderOperation, error) {
	if rules, ok := h.orderingRules[hookName]; ok {
		return rules, nil
	}
	if err := h.loadHookData(ctx); err != nil {
		return nil, err
	}
	var rules []hook.OrderOperation
	if ops, ok := h.hookData.Value("packed_order_operations").(*phparray.Array); ok {
		if packed, ok := ops.Value(hookName).(*phparray.Array); ok {
			for _, p := range packed.Values() {
				a, _ := p.(*phparray.Array)
				if a == nil {
					continue
				}
				op, err := hook.Unpack(a)
				if err != nil {
					return nil, err
				}
				rules = append(rules, op)
			}
		}
	}
	if h.orderingRules == nil {
		h.orderingRules = map[string][]hook.OrderOperation{}
	}
	h.orderingRules[hookName] = rules
	return rules, nil
}

// loadHookData reads hook_data from the cache, or from key/value and caches it.
func (h *ModuleHandler) loadHookData(ctx context.Context) error {
	if h.hookData != nil {
		return nil
	}
	item, err := h.cache.Get(ctx, "hook_data", false)
	if err != nil {
		return err
	}
	if item != nil {
		if data, ok := item.Data.(*phparray.Array); ok {
			h.hookData = data
			return nil
		}
	}
	values, err := h.kv.Get("hook_data").GetMultiple(ctx, []string{"hook_list", "includes", "group_includes", "packed_order_operations"})
	if err != nil {
		return err
	}
	data := phparray.New()
	for _, k := range []string{"hook_list", "includes", "group_includes", "packed_order_operations"} {
		if v, ok := values[k]; ok {
			data.Set(k, v)
		}
	}
	if err := h.cache.Set(ctx, "hook_data", data, cache.Permanent, nil); err != nil {
		return err
	}
	h.hookData = data
	return nil
}

// implementationList is getHookImplementationList().
func (h *ModuleHandler) implementationList(ctx context.Context, hookName string) (*hook.ImplementationList, error) {
	if list, ok := h.lists[hookName]; ok {
		return list, nil
	}
	if err := h.loadHookData(ctx); err != nil {
		return nil, err
	}
	list := &hook.ImplementationList{}
	hookList, _ := h.hookData.Value("hook_list").(*phparray.Array)
	if impls, ok := hookList.Value(hookName).(*phparray.Array); ok && impls.Len() > 0 {
		// includes: nothing to include in Go.
		if groups, ok := h.hookData.Value("group_includes").(*phparray.Array); ok {
			if files, ok := groups.Value(hookName).(*phparray.Array); ok {
				for _, f := range files.Values() {
					h.deprecated("Autoloading hooks in the file (" + phpString(f) + ") is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Move the functions in this file to either the .module file or other appropriate location. See https://www.drupal.org/node/3489765")
				}
			}
		}
		for _, k := range impls.Keys() {
			id, module := phpString(k), phpString(impls.Value(k))
			if h.modules.Get(module) == nil && module != "core" {
				continue
			}
			l, err := h.resolver.Callable(id)
			if err != nil {
				return nil, err
			}
			list.Identifiers = append(list.Identifiers, id)
			list.Listeners = append(list.Listeners, l)
			list.Modules = append(list.Modules, module)
		}
	}
	h.lists[hookName] = list
	h.listOrder = append(h.listOrder, hookName)
	return list, nil
}

// ImplementationLists is the protected $hookImplementationLists: hook => list, in the
// order they were built.
func (h *ModuleHandler) ImplementationLists() ([]string, map[string]*hook.ImplementationList) {
	return h.listOrder, h.lists
}
