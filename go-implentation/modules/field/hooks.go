package field

import (
	"context"
	"errors"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	corefield "github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	fieldentity "github.com/Rational-Boxes/GoPal/go-implentation/core/field/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// FieldStorageConfigUpdateForbidFunc is hook_field_storage_config_update_forbid(): an error
// (a FieldStorageDefinitionUpdateForbiddenException) forbids the update.
type FieldStorageConfigUpdateForbidFunc func(ctx context.Context, fieldStorage, prior *FieldStorageConfig) error

// FieldPurgeFieldFunc is hook_field_purge_field().
type FieldPurgeFieldFunc func(ctx context.Context, field corefield.FieldDefinitionInterface) error

// FieldPurgeFieldStorageFunc is hook_field_purge_field_storage().
type FieldPurgeFieldStorageFunc func(ctx context.Context, fieldStorage corefield.FieldStorageDefinitionInterface) error

var (
	// HookFieldStorageConfigUpdateForbid is hook_field_storage_config_update_forbid().
	HookFieldStorageConfigUpdateForbid = sdk.DefineHook[FieldStorageConfigUpdateForbidFunc]("field_storage_config_update_forbid")
	// HookFieldPurgeField is hook_field_purge_field().
	HookFieldPurgeField = sdk.DefineHook[FieldPurgeFieldFunc]("field_purge_field")
	// HookFieldPurgeFieldStorage is hook_field_purge_field_storage().
	HookFieldPurgeFieldStorage = sdk.DefineHook[FieldPurgeFieldStorageFunc]("field_purge_field_storage")
)

func init() {
	sdk.Bridge(HookFieldStorageConfigUpdateForbid, func(ctx context.Context, fn FieldStorageConfigUpdateForbidFunc, args []any) (any, error) {
		fs, _ := args[0].(*FieldStorageConfig)
		prior, _ := args[1].(*FieldStorageConfig)
		return nil, fn(ctx, fs, prior)
	})
	sdk.Bridge(HookFieldPurgeField, func(ctx context.Context, fn FieldPurgeFieldFunc, args []any) (any, error) {
		d, _ := args[0].(corefield.FieldDefinitionInterface)
		return nil, fn(ctx, d)
	})
	sdk.Bridge(HookFieldPurgeFieldStorage, func(ctx context.Context, fn FieldPurgeFieldStorageFunc, args []any) (any, error) {
		d, _ := args[0].(corefield.FieldStorageDefinitionInterface)
		return nil, fn(ctx, d)
	})
}

// ErrFieldStorageUpdateForbidden is FieldStorageDefinitionUpdateForbiddenException.
var ErrFieldStorageUpdateForbidden = errors.New("field storage definition update forbidden")

// dynamicallyFieldable is DynamicallyFieldableEntityStorageInterface as far as the field
// module checks it.
type dynamicallyFieldable interface {
	FieldDataCounter
	PurgeFieldData(ctx context.Context, d corefield.FieldDefinitionInterface, batchSize int64) (int, error)
}

// Hooks are the field module's hook implementations (FieldHooks) that the entity system
// needs: hook_entity_field_storage_info(), hook_entity_bundle_field_info() and
// hook_entity_bundle_delete(). hook_cron() is FieldPurger.PurgeBatch(ctx,
// field.purge_batch_size) and is not wired here (core/cron is ported separately).
type Hooks struct {
	EntityTypes coreentity.EntityTypeManagerInterface
}

// Implementations are the typed implementations, as sdk.Implement would register them for
// the field module.
func (h *Hooks) Implementations() []sdk.HookImplementation {
	return []sdk.HookImplementation{
		sdk.NewHookImplementation("field", coreentity.HookEntityFieldStorageInfo, h.EntityFieldStorageInfo),
		sdk.NewHookImplementation("field", coreentity.HookEntityBundleFieldInfo, h.EntityBundleFieldInfo),
		sdk.NewHookImplementation("field", coreentity.HookEntityBundleDelete, h.EntityBundleDelete),
	}
}

// configIDs is \Drupal::entityQuery($type)->condition('id', "$prefix.", 'STARTS_WITH')->execute().
func (h *Hooks) configIDs(ctx context.Context, entityTypeID, prefix string) ([]any, error) {
	s, err := h.EntityTypes.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	q, err := s.Query("AND")
	if err != nil {
		return nil, err
	}
	res, err := q.Condition("id", prefix+".", "STARTS_WITH", "").Execute(ctx)
	if err != nil {
		return nil, err
	}
	a, _ := res.(*phparray.Array)
	if a == nil {
		return []any{}, nil
	}
	return a.Values(), nil
}

func (h *Hooks) dynamicallyFieldable(entityTypeID string) bool {
	s, err := h.EntityTypes.Storage(entityTypeID)
	if err != nil {
		return false
	}
	_, ok := s.(dynamicallyFieldable)
	return ok
}

// EntityFieldStorageInfo is hook_entity_field_storage_info(): the entity type's field
// storages, by field name.
func (h *Hooks) EntityFieldStorageInfo(ctx context.Context, et coreentity.EntityTypeInterface) (*phparray.Array, error) {
	out := phparray.New()
	if !h.dynamicallyFieldable(et.ID()) {
		return out, nil
	}
	ids, err := h.configIDs(ctx, "field_storage_config", et.ID())
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	s, err := h.EntityTypes.Storage("field_storage_config")
	if err != nil {
		return nil, err
	}
	storages, err := s.LoadMultiple(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, e := range storages {
		fs := e.(*FieldStorageConfig)
		out.Set(fs.Name(), fs)
	}
	return out, nil
}

// EntityBundleFieldInfo is hook_entity_bundle_field_info(): the bundle's fields, by field
// name (as their field definitions). adapt: PHP memoizes the field IDs per entity type in
// the entity memory cache; Gopal queries them each time, which gives the same result.
func (h *Hooks) EntityBundleFieldInfo(ctx context.Context, et coreentity.EntityTypeInterface, bundle string, _ *phparray.Array) (*phparray.Array, error) {
	out := phparray.New()
	if !h.dynamicallyFieldable(et.ID()) {
		return out, nil
	}
	ids, err := h.configIDs(ctx, "field_config", et.ID())
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	s, err := h.EntityTypes.Storage("field_config")
	if err != nil {
		return nil, err
	}
	fields, err := s.LoadMultiple(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, e := range fields {
		fc := e.(*FieldConfig)
		if fc.TargetBundle() == bundle {
			out.Set(fc.Name(), fc.FieldDefinition())
		}
	}
	return out, nil
}

// EntityBundleDelete is hook_entity_bundle_delete(): the bundle's fields are deleted, and
// entity reference fields targeting the bundle stop doing so.
func (h *Hooks) EntityBundleDelete(ctx context.Context, entityTypeID, bundle string) error {
	s, err := h.EntityTypes.Storage("field_config")
	if err != nil {
		return err
	}
	fields, err := s.LoadByProperties(ctx, phparray.Of("entity_type", entityTypeID, "bundle", bundle))
	if err != nil {
		return err
	}
	for _, f := range fields {
		if err := f.Delete(ctx); err != nil {
			return err
		}
	}
	fm, ok := f0Services(fields, h).Service(ServiceEntityFieldManager).(interface {
		FieldMapByFieldType(ctx context.Context, fieldTypeID string) (*phparray.Array, error)
	})
	if !ok {
		return nil
	}
	m, err := fm.FieldMapByFieldType(ctx, "entity_reference")
	if err != nil {
		return err
	}
	var ids []any
	for t, info := range m.All() {
		for name, data := range info.(*phparray.Array).All() {
			bundles, _ := data.(*phparray.Array).Value("bundles").(*phparray.Array)
			if bundles == nil {
				continue
			}
			for _, b := range bundles.Values() {
				ids = append(ids, phparray.ScalarString(t)+"."+phparray.ScalarString(b)+"."+phparray.ScalarString(name))
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	configs, err := s.LoadMultiple(ctx, ids)
	if err != nil {
		return err
	}
	for _, e := range configs {
		fc := e.(*FieldConfig)
		if !phparray.LooseEqual(fc.Setting("target_type"), entityTypeID) {
			continue
		}
		hs, _ := fc.Setting("handler_settings").(*phparray.Array)
		if hs == nil {
			continue
		}
		targets, _ := hs.Value("target_bundles").(*phparray.Array)
		if targets == nil || !targets.Has(bundle) {
			continue
		}
		hs = hs.Copy()
		targets = targets.Copy()
		targets.Delete(bundle)
		hs.Set("target_bundles", targets)
		fc.SetSetting("handler_settings", hs)
		if _, err := fc.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

// f0Services are the entity services, from a loaded entity or the storage.
func f0Services(entities []coreentity.EntityInterface, h *Hooks) *coreentity.Services {
	if len(entities) > 0 {
		return entities[0].EntityBase().Services()
	}
	if s, err := h.EntityTypes.Storage("field_config"); err == nil {
		if ss, ok := s.(interface{ Services() *coreentity.Services }); ok {
			return ss.Services()
		}
	}
	return &coreentity.Services{}
}

// FieldPurger is Drupal\Core\Field\FieldPurger (field_purge_batch()): it purges the data of
// deleted fields in batches, then the deleted fields and field storages without data.
type FieldPurger struct {
	EntityTypes coreentity.EntityTypeManagerInterface
	Deleted     DeletedFieldsRepository
	Modules     coreentity.ModuleHandler
	// Warn logs the field logger's warnings; nil drops them.
	Warn func(message string, args map[string]any)
}

// PurgeBatch is purgeBatch($batch_size, $field_storage_unique_id): fieldStorageUniqueID ""
// is NULL.
func (p *FieldPurger) PurgeBatch(ctx context.Context, batchSize int64, fieldStorageUniqueID string) error {
	fields, err := p.Deleted.FieldDefinitions(ctx, fieldStorageUniqueID)
	if err != nil {
		return err
	}
	for _, v := range fields.Values() {
		fd := v.(corefield.FieldDefinitionInterface)
		typeID := fd.TargetEntityTypeID()
		if !p.EntityTypes.HasDefinition(typeID) {
			p.warn("Cannot remove field @field_name because the entity type is unknown: %entity_type_id", map[string]any{"@field_name": fd.Name(), "%entity_type_id": typeID})
			continue
		}
		s, err := p.EntityTypes.Storage(typeID)
		if err != nil {
			return err
		}
		purger, ok := s.(dynamicallyFieldable)
		if !ok {
			return coreentity.Errorf(coreentity.ErrLogic, "the %s storage cannot purge field data", typeID)
		}
		n, err := purger.PurgeFieldData(ctx, fd, batchSize)
		if err != nil {
			return err
		}
		if int64(n) < batchSize || n == 0 {
			if err := p.purgeFieldDefinition(ctx, fd); err != nil {
				return err
			}
		}
		batchSize -= int64(n)
		if batchSize == 0 {
			break
		}
	}
	storages, err := p.Deleted.FieldStorageDefinitions(ctx)
	if err != nil {
		return err
	}
	for _, v := range storages.Values() {
		sd := v.(corefield.FieldStorageDefinitionInterface)
		if fieldStorageUniqueID != "" && sd.UniqueStorageIdentifier() != fieldStorageUniqueID {
			continue
		}
		typeID := sd.TargetEntityTypeID()
		if !p.EntityTypes.HasDefinition(typeID) {
			p.warn("Cannot remove field_storage @field_storage_name because the entity type is unknown: %storage_entity_type_id", map[string]any{"@field_storage_name": sd.Name(), "%storage_entity_type_id": typeID})
			continue
		}
		left, err := p.Deleted.FieldDefinitions(ctx, sd.UniqueStorageIdentifier())
		if err != nil {
			return err
		}
		if left.Len() == 0 {
			if err := p.purgeFieldStorageDefinition(ctx, sd); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *FieldPurger) warn(message string, args map[string]any) {
	if p.Warn != nil {
		p.Warn(message, args)
	}
}

// purgeFieldDefinition is purgeFieldDefinition() (field_purge_field()).
func (p *FieldPurger) purgeFieldDefinition(ctx context.Context, fd corefield.FieldDefinitionInterface) error {
	if err := p.Deleted.RemoveFieldDefinition(ctx, fd); err != nil {
		return err
	}
	if p.Modules != nil {
		if _, err := p.Modules.InvokeAll(ctx, HookFieldPurgeField.Name(), fd); err != nil {
			return err
		}
	}
	return nil
}

// purgeFieldStorageDefinition is purgeFieldStorageDefinition() (field_purge_field_storage()).
func (p *FieldPurger) purgeFieldStorageDefinition(ctx context.Context, sd corefield.FieldStorageDefinitionInterface) error {
	fields, err := p.Deleted.FieldDefinitions(ctx, sd.UniqueStorageIdentifier())
	if err != nil {
		return err
	}
	if fields.Len() > 0 {
		return corefield.Errorf(corefield.ErrField, "Attempt to purge a field storage %s that still has fields.", sd.Name())
	}
	if err := p.Deleted.RemoveFieldStorageDefinition(ctx, sd); err != nil {
		return err
	}
	s, err := p.EntityTypes.Storage(sd.TargetEntityTypeID())
	if err != nil {
		return err
	}
	if f, ok := s.(interface {
		FinalizePurge(ctx context.Context, sd corefield.FieldStorageDefinitionInterface) error
	}); ok {
		if err := f.FinalizePurge(ctx, sd); err != nil {
			return err
		}
	}
	if p.Modules != nil {
		if _, err := p.Modules.InvokeAll(ctx, HookFieldPurgeFieldStorage.Name(), sd); err != nil {
			return err
		}
	}
	return nil
}

// UninstallValidator is Drupal\field\FieldUninstallValidator: a module providing field
// types in use (or with fields pending deletion) cannot be uninstalled.
type UninstallValidator struct {
	EntityTypes coreentity.EntityTypeManagerInterface
	FieldTypes  corefield.FieldTypePluginManagerInterface
	Translation stringtranslation.Translation
}

// Validate is validate($module).
func (v *UninstallValidator) Validate(ctx context.Context, module string) ([]render.Markup, error) {
	reasons := []render.Markup{}
	s, err := v.EntityTypes.Storage("field_storage_config")
	if err != nil {
		return nil, err
	}
	storages, err := s.LoadByProperties(ctx, phparray.Of("module", module, "include_deleted", true))
	if err != nil {
		return nil, err
	}
	if len(storages) == 0 {
		return reasons, nil
	}
	var types []string
	inUse := map[string][]string{}
	for _, e := range storages {
		fs := e.(*FieldStorageConfig)
		if fs.IsDeleted() {
			continue
		}
		if _, ok := inUse[fs.Type()]; !ok {
			types = append(types, fs.Type())
		}
		inUse[fs.Type()] = append(inUse[fs.Type()], coreentity.ToString(fs.Label()))
	}
	if len(types) == 0 {
		return append(reasons, stringtranslation.NewTranslatableMarkup("Fields pending deletion", nil, nil, v.Translation)), nil
	}
	for _, t := range types {
		label := any(t)
		if def, ok := v.FieldTypes.Definitions().Value(t).(*phparray.Array); ok {
			label = def.Value("label")
		}
		reasons = append(reasons, stringtranslation.NewPluralTranslatableMarkup(len(inUse[t]),
			"The %field_type_label field type is used in the following field: @fields",
			"The %field_type_label field type is used in the following fields: @fields",
			render.Args{"%field_type_label": label, "@fields": strings.Join(inUse[t], ", ")}, nil, v.Translation))
	}
	return reasons, nil
}

// ValidateConfigImport is validateConfigImport(): a config import purges fields itself.
func (v *UninstallValidator) ValidateConfigImport(context.Context, string, config.Storage) ([]render.Markup, error) {
	return []render.Markup{}, nil
}

var _ = fieldentity.FieldConfigOf
