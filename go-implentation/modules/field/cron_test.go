package field

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

type cronConfig struct{ data *phparray.Array }

func (c cronConfig) Get(_ context.Context, name string) (*config.Config, error) {
	return config.NewConfig(name, config.Deps{}).InitWithData(c.data), nil
}

// deletedRepo is a DeletedFieldsRepository with no deleted fields; it records the storage
// filter PurgeBatch passed.
type deletedRepo struct {
	DeletedFieldsRepository
	calls []string
}

func (r *deletedRepo) FieldDefinitions(_ context.Context, id string) (*phparray.Array, error) {
	r.calls = append(r.calls, id)
	return phparray.New(), nil
}

// TestCronHookBatchSize: field.settings:purge_batch_size wins, then the
// field_purge_batch_size setting, then 50 (SystemHooks::cron()).
func TestCronHookBatchSize(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name    string
		config  *phparray.Array
		setting int64
		want    int64
	}{
		{"config", phparray.Of("purge_batch_size", int64(10)), 20, 10},
		{"setting", phparray.New(), 20, 20},
		{"default", phparray.New(), 0, 50},
		{"no config", nil, 0, 50},
	} {
		h := &CronHook{BatchSize: c.setting}
		if c.config != nil {
			h.Config = cronConfig{c.config}
		}
		got, err := h.batchSize(ctx)
		if err != nil || got != c.want {
			t.Errorf("%s: batchSize() = %d, %v; want %d", c.name, got, err, c.want)
		}
	}
}

// TestCronHookPurges: hook_cron() runs one purgeBatch() over all field storages.
func TestCronHookPurges(t *testing.T) {
	repo := &deletedRepo{}
	h := &CronHook{Purger: &FieldPurger{Deleted: repo}}
	if err := h.Implementation().Fn.(sdk.CronHook)(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(repo.calls) != 1 || repo.calls[0] != "" {
		t.Fatalf("FieldDefinitions calls = %q, want one with NULL", repo.calls)
	}
}

func (r *deletedRepo) FieldStorageDefinitions(context.Context) (*phparray.Array, error) {
	return phparray.New(), nil
}
