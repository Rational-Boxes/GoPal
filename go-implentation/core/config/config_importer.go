package config

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
)

// ImporterLockName is ConfigImporter::LOCK_NAME.
const ImporterLockName = "config_importer"

// ImporterFailMessage is the first line of the validation exception.
const ImporterFailMessage = "There were errors validating the config synchronization."

// ExtensionData is what the importer and its validators read from a module or theme of
// ModuleExtensionList::getList() / ThemeExtensionList::getList().
type ExtensionData struct {
	// Label is info['name'].
	Label string
	// Sort is the dependency weight ($extension->sort).
	Sort int
	// Required is info['required'].
	Required bool
	// Requires and RequiredBy are the dependencies' and dependents' machine names.
	Requires, RequiredBy []string
	// Installed is $extension->status.
	Installed bool
}

// ExtensionLists is extension.list.module and extension.list.theme: every available
// extension of a type ("module" or "theme") by machine name.
type ExtensionLists interface {
	ExtensionList(ctx context.Context, typ string) (map[string]ExtensionData, error)
}

// ExtensionInstaller is module_installer and theme_installer: install or uninstall
// extensions of a type during an import (install($names, FALSE) / uninstall($names,
// FALSE)).
type ExtensionInstaller interface {
	InstallExtensions(ctx context.Context, typ string, names []string) error
	UninstallExtensions(ctx context.Context, typ string, names []string) error
}

// SyncingInstaller is the part of config.installer the importer drives.
type SyncingInstaller interface {
	SetSyncing(syncing bool)
	SetSourceStorage(s Storage)
}

// StepContext is the batch $context of a synchronisation step.
type StepContext struct {
	Finished float64
	Message  string
	Sandbox  map[string]any
}

// SyncStep is a configuration synchronisation step: one of the importer's own (by Name:
// processExtensions, processConfigurations, processMissingContent, finish), or a step added
// by hook_config_import_steps_alter() (Fn).
type SyncStep struct {
	Name string
	Fn   func(ctx context.Context, sc *StepContext, importer *ConfigImporter) error
}

// ImporterDeps are the services of a ConfigImporter. Installer, Extensions and
// ExtensionInstaller may be nil: without Extensions, extension changes are computed with
// every extension at weight 0; without ExtensionInstaller, they cannot be applied (the
// validators report them).
type ImporterDeps struct {
	Events             EventDispatcher
	Manager            *ConfigManager
	Lock               lock.Backend
	TypedConfig        TypedConfigManager
	Installer          SyncingInstaller
	Extensions         ExtensionLists
	ExtensionInstaller ExtensionInstaller
	// StepsAlter is hook_config_import_steps_alter().
	StepsAlter func(steps []SyncStep, importer *ConfigImporter) []SyncStep
	// MultiModuleInstallBatchSize is Settings core.multi_module_install_batch_size (20).
	MultiModuleInstallBatchSize int
}

// extensionChanges is [type][op] => names.
type extensionChanges map[string]map[string][]string

func emptyExtensionChanges() extensionChanges {
	return extensionChanges{
		"module": {"install": {}, "uninstall": {}},
		"theme":  {"install": {}, "uninstall": {}},
	}
}

// ConfigImporter is Drupal\Core\Config\ConfigImporter: it validates and applies the
// changes a StorageComparer found, as batch-like steps. Not safe for concurrent use.
type ConfigImporter struct {
	comparer *StorageComparer
	deps     ImporterDeps

	processedConfiguration map[string]*Changelist
	processedExtensions    extensionChanges
	extensionChangelist    extensionChanges
	validated              bool
	processedSystemTheme   bool
	errors                 []string
	totalExtensions        int
	totalConfiguration     int
}

// NewConfigImporter is `new ConfigImporter($storage_comparer, ...)`.
func NewConfigImporter(ctx context.Context, comparer *StorageComparer, deps ImporterDeps) (*ConfigImporter, error) {
	if deps.Lock == nil {
		deps.Lock = &lock.Null{}
	}
	if deps.MultiModuleInstallBatchSize <= 0 {
		deps.MultiModuleInstallBatchSize = 20
	}
	i := &ConfigImporter{comparer: comparer, deps: deps, processedConfiguration: map[string]*Changelist{},
		processedExtensions: emptyExtensionChanges(), extensionChangelist: emptyExtensionChanges()}
	if err := i.resetProcessed(ctx); err != nil {
		return nil, err
	}
	return i, nil
}

func (i *ConfigImporter) resetProcessed(ctx context.Context) error {
	collections, err := i.comparer.AllCollectionNames(ctx, true)
	if err != nil {
		return err
	}
	i.processedConfiguration = map[string]*Changelist{}
	for _, c := range collections {
		i.processedConfiguration[c] = emptyChangelist()
	}
	return nil
}

// LogError is logError().
func (i *ConfigImporter) LogError(message string) { i.errors = append(i.errors, message) }

// Errors is getErrors().
func (i *ConfigImporter) Errors() []string { return slices.Clone(i.errors) }

// StorageComparer is getStorageComparer().
func (i *ConfigImporter) StorageComparer() *StorageComparer { return i.comparer }

// Reset is reset().
func (i *ConfigImporter) Reset(ctx context.Context) error {
	if err := i.comparer.Reset(ctx); err != nil {
		return err
	}
	if err := i.resetProcessed(ctx); err != nil {
		return err
	}
	i.extensionChangelist = emptyExtensionChanges()
	i.processedExtensions = emptyExtensionChanges()
	i.validated = false
	i.processedSystemTheme = false
	return nil
}

var configOps = []string{"delete", "create", "rename", "update"}

// HasUnprocessedConfigurationChanges is hasUnprocessedConfigurationChanges().
func (i *ConfigImporter) HasUnprocessedConfigurationChanges(ctx context.Context) (bool, error) {
	collections, err := i.comparer.AllCollectionNames(ctx, true)
	if err != nil {
		return false, err
	}
	for _, c := range collections {
		for _, op := range configOps {
			if len(i.UnprocessedConfiguration(op, c)) > 0 {
				return true, nil
			}
		}
	}
	return false, nil
}

func (i *ConfigImporter) processed(collection string) *Changelist {
	p, ok := i.processedConfiguration[collection]
	if !ok {
		p = emptyChangelist()
		i.processedConfiguration[collection] = p
	}
	return p
}

// ProcessedConfiguration is getProcessedConfiguration($collection).
func (i *ConfigImporter) ProcessedConfiguration(collection string) Changelist {
	p := i.processed(collection)
	return Changelist{Create: slices.Clone(p.Create), Update: slices.Clone(p.Update), Delete: slices.Clone(p.Delete), Rename: slices.Clone(p.Rename)}
}

func (i *ConfigImporter) setProcessedConfiguration(collection, op, name string) {
	l := i.processed(collection).ptr(op)
	*l = append(*l, name)
}

// UnprocessedConfiguration is getUnprocessedConfiguration($op, $collection).
func (i *ConfigImporter) UnprocessedConfiguration(op, collection string) []string {
	cl := i.comparer.Changelist(collection)
	return diff(cl.Op(op), i.processed(collection).Op(op))
}

// ProcessedExtensions is getProcessedExtensions(): [type][op] => names.
func (i *ConfigImporter) ProcessedExtensions() map[string]map[string][]string {
	return i.processedExtensions
}

// ExtensionChangelist is getExtensionChangelist($type, $op).
func (i *ConfigImporter) ExtensionChangelist(typ, op string) []string {
	return slices.Clone(i.extensionChangelist[typ][op])
}

func (i *ConfigImporter) extensionList(ctx context.Context, typ string, names ...*phparray.Array) (map[string]ExtensionData, error) {
	if i.deps.Extensions != nil {
		return i.deps.Extensions.ExtensionList(ctx, typ)
	}
	// Without extension lists every listed extension exists, at weight 0.
	out := map[string]ExtensionData{}
	for _, list := range names {
		for _, k := range list.Keys() {
			n := phpKeyString(k)
			out[n] = ExtensionData{Label: n}
		}
	}
	return out, nil
}

// sortedByWeight is array_multisort(values ASC, keys DESC) of name => sort.
func sortedByWeight(data map[string]ExtensionData) []string {
	names := make([]string, 0, len(data))
	for n := range data {
		names = append(names, n)
	}
	sort.Slice(names, func(a, b int) bool {
		if data[names[a]].Sort != data[names[b]].Sort {
			return data[names[a]].Sort < data[names[b]].Sort
		}
		return names[a] > names[b]
	})
	return names
}

func arrayKeysDiff(a, b *phparray.Array) []string {
	var out []string
	for _, k := range a.Keys() {
		if !b.Has(k) {
			out = append(out, phpKeyString(k))
		}
	}
	return out
}

// intersect is array_intersect($a, $b) (order of a).
func intersect(a, b []string) []string {
	out := []string{}
	for _, n := range a {
		if slices.Contains(b, n) {
			out = append(out, n)
		}
	}
	return out
}

func extensionsOf(data *phparray.Array, typ string) *phparray.Array {
	if data == nil {
		return phparray.New()
	}
	l, _ := data.Value(typ).(*phparray.Array)
	if l == nil {
		return phparray.New()
	}
	return l
}

// createExtensionChangelist is createExtensionChangelist().
func (i *ConfigImporter) createExtensionChangelist(ctx context.Context) error {
	i.extensionChangelist = emptyExtensionChanges()
	current, err := i.comparer.TargetStorage(DefaultCollection).Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	newExtensions, err := i.comparer.SourceStorage(DefaultCollection).Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	// If there is no extension information in sync then exit. This is probably due to an
	// empty sync directory.
	if newExtensions.Len() == 0 {
		return nil
	}
	curModules, newModules := extensionsOf(current, "module"), extensionsOf(newExtensions, "module")
	moduleData, err := i.extensionList(ctx, "module", curModules, newModules)
	if err != nil {
		return err
	}
	moduleList := sortedByWeight(moduleData)
	i.extensionChangelist["module"]["uninstall"] = intersect(moduleList, arrayKeysDiff(curModules, newModules))

	// Always install required modules first. Respect the dependencies between the modules.
	var required, nonRequired []string
	for _, m := range arrayKeysDiff(newModules, curModules) {
		d, ok := moduleData[m]
		if !ok {
			// The module doesn't exist; the validators report it.
			continue
		}
		if d.Required {
			required = append(required, m)
		} else {
			nonRequired = append(nonRequired, m)
		}
	}
	// arsort(): heaviest first, ties in their order.
	byWeightDesc := func(list []string) {
		sort.SliceStable(list, func(a, b int) bool { return moduleData[list[a]].Sort > moduleData[list[b]].Sort })
	}
	byWeightDesc(required)
	byWeightDesc(nonRequired)
	install := append(append([]string{}, required...), nonRequired...)
	// The install profile comes last.
	if profile, ok := newExtensions.Value("profile").(string); ok && profile != "" {
		if idx := slices.Index(install, profile); idx >= 0 {
			install = append(slices.Delete(install, idx, idx+1), profile)
		}
	}
	i.extensionChangelist["module"]["install"] = install

	curThemes, newThemes := extensionsOf(current, "theme"), extensionsOf(newExtensions, "theme")
	themeData, err := i.extensionList(ctx, "theme", curThemes, newThemes)
	if err != nil {
		return err
	}
	themeList := sortedByWeight(themeData)
	i.extensionChangelist["theme"]["uninstall"] = intersect(themeList, arrayKeysDiff(curThemes, newThemes))
	slices.Reverse(themeList)
	i.extensionChangelist["theme"]["install"] = intersect(themeList, arrayKeysDiff(newThemes, curThemes))
	return nil
}

func (i *ConfigImporter) unprocessedExtensions(typ string) map[string][]string {
	return map[string][]string{
		"install":   diff(i.extensionChangelist[typ]["install"], i.processedExtensions[typ]["install"]),
		"uninstall": diff(i.extensionChangelist[typ]["uninstall"], i.processedExtensions[typ]["uninstall"]),
	}
}

// Import is import(): validates, then runs every step until it is finished.
func (i *ConfigImporter) Import(ctx context.Context) error {
	has, err := i.HasUnprocessedConfigurationChanges(ctx)
	if err != nil || !has {
		return err
	}
	steps, err := i.Initialize(ctx)
	if err != nil {
		return err
	}
	for _, step := range steps {
		sc := &StepContext{Sandbox: map[string]any{}}
		for {
			if err := i.DoSyncStep(ctx, step, sc); err != nil {
				return err
			}
			if sc.Finished >= 1 {
				break
			}
		}
	}
	return nil
}

// DoSyncStep is doSyncStep(): runs one step once, with config.installer syncing.
func (i *ConfigImporter) DoSyncStep(ctx context.Context, step SyncStep, sc *StepContext) error {
	if i.validated {
		i.comparer.WriteMode()
	}
	var run func() error
	switch {
	case step.Fn != nil:
		run = func() error { return step.Fn(ctx, sc, i) }
	case step.Name == "processExtensions":
		run = func() error { return i.processExtensions(ctx, sc) }
	case step.Name == "processConfigurations":
		run = func() error { return i.processConfigurations(ctx, sc) }
	case step.Name == "processMissingContent":
		run = func() error { return i.processMissingContent(ctx, sc) }
	case step.Name == "finish":
		run = func() error { return i.finish(ctx, sc) }
	default:
		return fmt.Errorf("Invalid configuration synchronization step")
	}
	if i.deps.Installer != nil {
		i.deps.Installer.SetSyncing(true)
	}
	err := run()
	if i.deps.Installer != nil {
		i.deps.Installer.SetSyncing(false)
	}
	return err
}

// Initialize is initialize(): validates, takes the import lock and lists the steps.
func (i *ConfigImporter) Initialize(ctx context.Context) ([]SyncStep, error) {
	if err := i.Validate(ctx); err != nil {
		return nil, err
	}
	ok, err := i.deps.Lock.Acquire(ctx, ImporterLockName, 30)
	if err != nil {
		return nil, err
	}
	if !ok {
		// Another process is synchronizing configuration.
		return nil, errorf(ErrConfigImporter, "%s is already importing", ImporterLockName)
	}
	for _, typ := range []string{"module", "theme"} {
		for _, names := range i.unprocessedExtensions(typ) {
			i.totalExtensions += len(names)
		}
	}
	var steps []SyncStep
	if i.totalExtensions > 0 {
		steps = append(steps, SyncStep{Name: "processExtensions"})
	}
	steps = append(steps, SyncStep{Name: "processConfigurations"}, SyncStep{Name: "processMissingContent"})
	if i.deps.StepsAlter != nil {
		steps = i.deps.StepsAlter(steps, i)
	}
	return append(steps, SyncStep{Name: "finish"}), nil
}

func (i *ConfigImporter) processExtensions(ctx context.Context, sc *StepContext) error {
	typ, op, names, ok := i.nextExtensionOperation()
	if !ok {
		sc.Finished = 1
		return nil
	}
	if err := i.processExtension(ctx, typ, op, names); err != nil {
		return err
	}
	verb := "installed"
	if op == "uninstall" {
		verb = "uninstalled"
	}
	sc.Message = fmt.Sprintf("Synchronizing extensions: %s %s.", verb, strings.Join(names, ", "))
	count := 0
	for _, t := range []string{"module", "theme"} {
		count += len(i.processedExtensions[t]["install"]) + len(i.processedExtensions[t]["uninstall"])
	}
	sc.Finished = float64(count) / float64(i.totalExtensions)
	return nil
}

func (i *ConfigImporter) processConfigurations(ctx context.Context, sc *StepContext) error {
	collections, err := i.comparer.AllCollectionNames(ctx, true)
	if err != nil {
		return err
	}
	// The first time this is called we need to calculate the total to process.
	if i.totalConfiguration == 0 {
		if err := i.comparer.Reset(ctx); err != nil {
			return err
		}
		if collections, err = i.comparer.AllCollectionNames(ctx, true); err != nil {
			return err
		}
		for _, c := range collections {
			for _, op := range configOps {
				i.totalConfiguration += len(i.UnprocessedConfiguration(op, c))
			}
		}
		if i.processedSystemTheme {
			i.totalConfiguration++
		}
	}
	collection, op, name, ok := i.nextConfigurationOperation(collections)
	if !ok {
		sc.Finished = 1
		return nil
	}
	proceed, err := i.checkOp(ctx, collection, op, name)
	if err != nil {
		return err
	}
	if proceed {
		i.processConfiguration(ctx, collection, op, name)
	}
	if collection == DefaultCollection {
		sc.Message = fmt.Sprintf("Synchronizing configuration: %s %s.", op, name)
	} else {
		sc.Message = fmt.Sprintf("Synchronizing configuration: %s %s in %s.", op, name, collection)
	}
	count := 0
	for _, c := range collections {
		p := i.processed(c)
		count += len(p.Create) + len(p.Update) + len(p.Delete) + len(p.Rename)
	}
	if i.totalConfiguration == 0 {
		sc.Finished = 1
		return nil
	}
	sc.Finished = float64(count) / float64(i.totalConfiguration)
	return nil
}

func (i *ConfigImporter) processMissingContent(ctx context.Context, sc *StepContext) error {
	missing, _ := sc.Sandbox["missing_content"].(*phparray.Array)
	total, _ := sc.Sandbox["missing_content_total"].(int)
	if missing == nil {
		var err error
		if missing, err = i.deps.Manager.FindMissingContentDependencies(ctx); err != nil {
			return err
		}
		total = missing.Len()
		sc.Sandbox["missing_content_total"] = total
	}
	if missing.Len() > 0 && i.deps.Events != nil {
		event := &MissingContentEvent{MissingContent: missing}
		// Fire an event to allow listeners to create the missing content.
		if err := i.deps.Events.Dispatch(ctx, EventImportMissingContent, event); err != nil {
			return err
		}
		missing = event.MissingContent
	}
	sc.Sandbox["missing_content"] = missing
	if current := missing.Len(); current > 0 {
		sc.Message = "Resolving missing content"
		sc.Finished = float64(total-current) / float64(total)
	} else {
		sc.Finished = 1
	}
	return nil
}

func (i *ConfigImporter) finish(ctx context.Context, sc *StepContext) error {
	if i.deps.Events != nil {
		if err := i.deps.Events.Dispatch(ctx, EventImport, &ImporterEvent{Importer: i}); err != nil {
			return err
		}
	}
	// The import is now complete.
	if err := i.deps.Lock.Release(ctx, ImporterLockName); err != nil {
		return err
	}
	if err := i.Reset(ctx); err != nil {
		return err
	}
	sc.Message = "Finalizing configuration synchronization."
	sc.Finished = 1
	return nil
}

func (i *ConfigImporter) nextExtensionOperation() (typ, op string, names []string, ok bool) {
	for _, op := range []string{"uninstall", "install"} {
		types := []string{"module", "theme"}
		if op == "uninstall" {
			types = []string{"theme", "module"}
		}
		for _, typ := range types {
			unprocessed := i.unprocessedExtensions(typ)[op]
			if len(unprocessed) == 0 {
				continue
			}
			if typ == "module" && op == "install" {
				n := min(i.deps.MultiModuleInstallBatchSize, len(unprocessed))
				return typ, op, unprocessed[:n], true
			}
			return typ, op, unprocessed[:1], true
		}
	}
	return "", "", nil, false
}

func (i *ConfigImporter) nextConfigurationOperation(collections []string) (collection, op, name string, ok bool) {
	// Deletes have to come first so that recreates can work.
	for _, c := range collections {
		for _, op := range configOps {
			if names := i.UnprocessedConfiguration(op, c); len(names) > 0 {
				return c, op, names[0], true
			}
		}
	}
	return "", "", "", false
}

// Validate is validate(): the extension changelist, rename checks and the
// config.importer.validate listeners; any error logged fails it.
func (i *ConfigImporter) Validate(ctx context.Context) error {
	if i.validated {
		return nil
	}
	i.errors = nil
	if err := i.createExtensionChangelist(ctx); err != nil {
		return err
	}
	for _, rename := range i.UnprocessedConfiguration("rename", DefaultCollection) {
		oldName, newName := ExtractRenameNames(rename)
		oldType, newType := i.deps.Manager.EntityTypeIDByName(oldName), i.deps.Manager.EntityTypeIDByName(newName)
		if oldType != newType {
			i.LogError(fmt.Sprintf("Entity type mismatch on rename. %s not equal to %s for existing configuration %s and staged configuration %s.", oldType, newType, oldName, newName))
		}
		// Has to be a configuration entity.
		if oldType == "" {
			i.LogError(fmt.Sprintf("Rename operation for simple configuration. Existing configuration %s and staged configuration %s.", oldName, newName))
		}
	}
	if i.deps.Events != nil {
		if err := i.deps.Events.Dispatch(ctx, EventImportValidate, &ImporterEvent{Importer: i}); err != nil {
			return err
		}
	}
	if len(i.errors) > 0 {
		return errorf(ErrConfigImporter, "%s", strings.Join(append([]string{ImporterFailMessage}, i.errors...), "\n"))
	}
	i.validated = true
	return nil
}

// processConfiguration is processConfiguration(): an error is logged and the operation
// marked processed, so the import continues.
func (i *ConfigImporter) processConfiguration(ctx context.Context, collection, op, name string) {
	err := func() error {
		processed := false
		if collection == DefaultCollection {
			var err error
			if processed, err = i.importInvokeOwner(ctx, collection, op, name); err != nil {
				return err
			}
		}
		if !processed {
			return i.importConfig(ctx, collection, op, name)
		}
		return nil
	}()
	if err != nil {
		i.LogError(fmt.Sprintf("Unexpected error during import with operation %s for %s: %s", op, name, err.Error()))
		i.setProcessedConfiguration(collection, op, name)
	}
}

func (i *ConfigImporter) processExtension(ctx context.Context, typ, op string, names []string) error {
	// Set the config installer to use the sync directory instead of the extensions' own
	// default config directories.
	if i.deps.Installer != nil {
		i.deps.Installer.SetSourceStorage(i.comparer.SourceStorage(DefaultCollection))
	}
	if typ == "theme" && op == "uninstall" && !i.processedSystemTheme {
		if err := i.importConfig(ctx, DefaultCollection, "update", "system.theme"); err != nil {
			return err
		}
		if f := i.deps.Manager.ConfigFactory(); f != nil {
			f.Reset("system.theme")
		}
		i.processedSystemTheme = true
	}
	if i.deps.ExtensionInstaller == nil {
		return fmt.Errorf("config importer: cannot %s the %s %s: no extension installer", op, typ, strings.Join(names, ", "))
	}
	var err error
	if op == "install" {
		err = i.deps.ExtensionInstaller.InstallExtensions(ctx, typ, names)
	} else {
		err = i.deps.ExtensionInstaller.UninstallExtensions(ctx, typ, names)
	}
	if err != nil {
		return err
	}
	i.processedExtensions[typ][op] = append(i.processedExtensions[typ][op], names...)
	return nil
}

// checkOp is checkOp(): whether the operation should run.
func (i *ConfigImporter) checkOp(ctx context.Context, collection, op, name string) (bool, error) {
	target := i.comparer.TargetStorage(collection)
	if op == "rename" {
		_, newName := ExtractRenameNames(name)
		exists, err := target.Exists(ctx, newName)
		if err != nil {
			return false, err
		}
		if exists {
			// The rename has already occurred as the result of a secondary write.
			return false, i.comparer.MoveRenameToUpdate(name, collection)
		}
		return true, nil
	}
	exists, err := target.Exists(ctx, name)
	if err != nil {
		return false, err
	}
	switch op {
	case "delete":
		if !exists {
			// The configuration has already been deleted.
			i.setProcessedConfiguration(collection, op, name)
			return false, nil
		}
	case "create":
		if exists {
			// If the target already exists, use the entity storage to delete it again; if
			// it is simple configuration, delete it directly.
			if typ := i.deps.Manager.EntityTypeIDByName(name); typ != "" {
				s, err := i.deps.Manager.EntityTypes.ImportableStorage(typ)
				if err != nil {
					return false, err
				}
				if err := s.DeleteByConfigName(ctx, name); err != nil {
					return false, err
				}
				i.LogError(fmt.Sprintf(`Deleted and replaced configuration entity "%s"`, name))
			} else {
				if _, err := target.Delete(ctx, name); err != nil {
					return false, err
				}
				i.LogError(fmt.Sprintf(`Deleted and replaced configuration "%s"`, name))
			}
			return true, nil
		}
	case "update":
		if !exists {
			i.LogError(fmt.Sprintf(`Update target "%s" is missing.`, name))
			// Mark as processed so that the synchronization continues.
			i.setProcessedConfiguration(collection, op, name)
			return false, nil
		}
	}
	return true, nil
}

func (i *ConfigImporter) configDeps(collection string) Deps {
	return Deps{Storage: i.comparer.TargetStorage(collection), Events: i.deps.Events, TypedConfig: i.deps.TypedConfig}
}

// importConfig is importConfig(): writes simple configuration through a Config object.
func (i *ConfigImporter) importConfig(ctx context.Context, collection, op, name string) error {
	c := NewConfig(name, i.configDeps(collection))
	old, err := i.comparer.TargetStorage(collection).Read(ctx, name)
	if err != nil {
		return err
	}
	if old.Len() > 0 {
		c.InitWithData(old)
	}
	if op == "delete" {
		if err := c.Delete(ctx); err != nil {
			return err
		}
	} else {
		data, err := i.comparer.SourceStorage(collection).Read(ctx, name)
		if err != nil {
			return err
		}
		if data == nil {
			data = phparray.New()
		}
		if err := c.SetData(data); err != nil {
			return err
		}
		if err := c.Save(ctx); err != nil {
			return err
		}
	}
	i.setProcessedConfiguration(collection, op, name)
	return nil
}

// oldAndNew is the old and new Config objects the entity storages get.
func (i *ConfigImporter) oldAndNew(ctx context.Context, collection, oldName, newName string) (oldConfig, newConfig *Config, err error) {
	oldConfig = NewConfig(oldName, i.configDeps(collection))
	old, err := i.comparer.TargetStorage(collection).Read(ctx, oldName)
	if err != nil {
		return nil, nil, err
	}
	if old.Len() > 0 {
		oldConfig.InitWithData(old)
	}
	data, err := i.comparer.SourceStorage(collection).Read(ctx, newName)
	if err != nil {
		return nil, nil, err
	}
	newConfig = NewConfig(newName, i.configDeps(collection))
	if data != nil {
		if err := newConfig.SetData(data); err != nil {
			return nil, nil, err
		}
	}
	return oldConfig, newConfig, nil
}

// importInvokeOwner is importInvokeOwner(): config entities are imported by their
// storage.
func (i *ConfigImporter) importInvokeOwner(ctx context.Context, collection, op, name string) (bool, error) {
	if op == "rename" {
		return i.importInvokeRename(ctx, collection, name)
	}
	typ := i.deps.Manager.EntityTypeIDByName(name)
	if typ == "" {
		return false, nil
	}
	oldConfig, newConfig, err := i.oldAndNew(ctx, collection, name, name)
	if err != nil {
		return false, err
	}
	s, err := i.deps.Manager.EntityTypes.ImportableStorage(typ)
	if err != nil {
		return false, err
	}
	switch op {
	case "create":
		err = s.ImportCreate(ctx, name, newConfig, oldConfig)
	case "update":
		err = s.ImportUpdate(ctx, name, newConfig, oldConfig)
	case "delete":
		err = s.ImportDelete(ctx, name, newConfig, oldConfig)
	}
	if err != nil {
		return false, err
	}
	i.setProcessedConfiguration(collection, op, name)
	return true, nil
}

func (i *ConfigImporter) importInvokeRename(ctx context.Context, collection, rename string) (bool, error) {
	oldName, newName := ExtractRenameNames(rename)
	typ := i.deps.Manager.EntityTypeIDByName(oldName)
	oldConfig, newConfig, err := i.oldAndNew(ctx, collection, oldName, newName)
	if err != nil {
		return false, err
	}
	if typ == "" {
		return false, fmt.Errorf("The entity storage for the '' entity type does not support imports")
	}
	s, err := i.deps.Manager.EntityTypes.ImportableStorage(typ)
	if err != nil {
		return false, err
	}
	if err := s.ImportRename(ctx, oldName, newConfig, oldConfig); err != nil {
		return false, err
	}
	i.setProcessedConfiguration(collection, "rename", rename)
	return true, nil
}

// AlreadyImporting is alreadyImporting().
func (i *ConfigImporter) AlreadyImporting(ctx context.Context) (bool, error) {
	ok, err := i.deps.Lock.LockMayBeAvailable(ctx, ImporterLockName)
	return !ok, err
}
