package system

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// SystemConfigSubscriber is Drupal\system\SystemConfigSubscriber: the config import
// validation listeners. adapt: onConfigSave (a router rebuild when system.theme's admin or
// default theme changes) is not registered; Gopal builds its routes at start-up.
type SystemConfigSubscriber struct{}

// Register adds onConfigImporterValidateNotEmpty (priority 512) and
// onConfigImporterValidateSiteUUID (256).
func (s SystemConfigSubscriber) Register(d *config.Dispatcher) {
	d.AddListener(config.EventImportValidate, func(ctx context.Context, event any) error {
		return s.OnConfigImporterValidateNotEmpty(ctx, event.(*config.ImporterEvent))
	}, 512)
	d.AddListener(config.EventImportValidate, func(ctx context.Context, event any) error {
		return s.OnConfigImporterValidateSiteUUID(ctx, event.(*config.ImporterEvent))
	}, 256)
}

// OnConfigImporterValidateNotEmpty is onConfigImporterValidateNotEmpty(): an empty import
// is rejected and stops the other validators.
func (SystemConfigSubscriber) OnConfigImporterValidateNotEmpty(ctx context.Context, event *config.ImporterEvent) error {
	names, err := event.Importer.StorageComparer().SourceStorage(config.DefaultCollection).ListAll(ctx, "")
	if err != nil {
		return err
	}
	if len(names) == 0 {
		event.Importer.LogError("This import is empty and if applied would delete all of your configuration, so has been rejected.")
		event.StopPropagation()
	}
	return nil
}

// OnConfigImporterValidateSiteUUID is onConfigImporterValidateSiteUUID().
func (SystemConfigSubscriber) OnConfigImporterValidateSiteUUID(ctx context.Context, event *config.ImporterEvent) error {
	comparer := event.Importer.StorageComparer()
	exists, err := comparer.SourceStorage(config.DefaultCollection).Exists(ctx, "system.site")
	if err != nil {
		return err
	}
	if !exists {
		event.Importer.LogError("This import does not contain system.site configuration, so has been rejected.")
	}
	valid, err := comparer.ValidateSiteUUID(ctx)
	if err != nil {
		return err
	}
	if !valid {
		event.Importer.LogError("Site UUID in source storage does not match the target storage.")
	}
	return nil
}
