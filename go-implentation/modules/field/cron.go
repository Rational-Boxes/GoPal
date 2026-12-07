package field

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// DefaultPurgeBatchSize is Settings::get('field_purge_batch_size', 50)'s default.
const DefaultPurgeBatchSize = int64(50)

// CronHook is the field purge pass of hook_cron(): a batch of deleted field data, fields and
// field storages is purged. In Drupal 11.4 it is the end of SystemHooks::cron() (the
// FieldPurger service moved to core); Gopal registers it with the field module, which owns
// the purger.
type CronHook struct {
	Purger *FieldPurger
	// Config is \Drupal::config(): field.settings:purge_batch_size (deprecated config) wins
	// when it is set.
	Config interface {
		Get(ctx context.Context, name string) (*config.Config, error)
	}
	// BatchSize is Settings::get('field_purge_batch_size', 50); 0 is the default.
	BatchSize int64
}

// Cron is the purge pass: purgeBatch($config_purge_batch_size).
func (h *CronHook) Cron(ctx context.Context) error {
	// Do a pass of purging on deleted entity field data, if any exists.
	size, err := h.batchSize(ctx)
	if err != nil {
		return err
	}
	return h.Purger.PurgeBatch(ctx, size, "")
}

// batchSize is field.settings:purge_batch_size, or else
// Settings::get('field_purge_batch_size', 50).
func (h *CronHook) batchSize(ctx context.Context) (int64, error) {
	if h.Config != nil {
		c, err := h.Config.Get(ctx, "field.settings")
		if err != nil {
			return 0, err
		}
		if size := phparray.ToInt(c.Get("purge_batch_size")); size != 0 {
			return size, nil
		}
	}
	if h.BatchSize != 0 {
		return h.BatchSize, nil
	}
	return DefaultPurgeBatchSize, nil
}

// Implementation is the hook_cron() implementation, as sdk.Implement would register it for
// the field module.
func (h *CronHook) Implementation() sdk.HookImplementation {
	return sdk.NewHookImplementation("field", sdk.HookCron, sdk.CronHook(h.Cron))
}
