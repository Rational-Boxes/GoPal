package sdk

import "context"

// The hooks of the module installer (Drupal\Core\Extension\ModuleInstaller). hook_install()
// and hook_uninstall() are called on the module being installed or uninstalled only (as
// Drupal calls the procedural MODULE_install()); the others on every installed module.

// InstallHook is hook_install(bool $is_syncing) and hook_uninstall(bool $is_syncing).
type InstallHook func(ctx context.Context, isSyncing bool) error

// ModulePreinstallHook is hook_module_preinstall($module, $is_syncing) and
// hook_module_preuninstall($module, $is_syncing).
type ModulePreinstallHook func(ctx context.Context, module string, isSyncing bool) error

// ModulesInstalledHook is hook_modules_installed($modules, $is_syncing) and
// hook_modules_uninstalled($modules, $is_syncing).
type ModulesInstalledHook func(ctx context.Context, modules []string, isSyncing bool) error

var (
	// HookInstall is hook_install(): the module's tables exist and its default
	// configuration is installed.
	HookInstall = DefineHook[InstallHook]("install")
	// HookUninstall is hook_uninstall(): before the module's configuration and tables are
	// removed.
	HookUninstall = DefineHook[InstallHook]("uninstall")
	// HookModulePreinstall is hook_module_preinstall().
	HookModulePreinstall = DefineHook[ModulePreinstallHook]("module_preinstall")
	// HookModulePreuninstall is hook_module_preuninstall().
	HookModulePreuninstall = DefineHook[ModulePreinstallHook]("module_preuninstall")
	// HookModulesInstalled is hook_modules_installed().
	HookModulesInstalled = DefineHook[ModulesInstalledHook]("modules_installed")
	// HookModulesUninstalled is hook_modules_uninstalled().
	HookModulesUninstalled = DefineHook[ModulesInstalledHook]("modules_uninstalled")
)
