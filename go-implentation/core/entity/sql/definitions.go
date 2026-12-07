package sql

import (
	"context"
	"strconv"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// deletedDefinition is a field storage definition marked deleted (FieldStorageConfig's or
// BaseFieldDefinition's setDeleted(TRUE) on a copy).
type deletedDefinition struct {
	field.FieldStorageDefinitionInterface
}

func (deletedDefinition) IsDeleted() bool { return true }

// AsDeleted returns the definition as the deleted fields repository keeps it.
func AsDeleted(d field.FieldStorageDefinitionInterface) field.FieldStorageDefinitionInterface {
	if d.IsDeleted() {
		return d
	}
	if b, ok := d.(*field.BaseFieldDefinition); ok {
		return b.Clone().SetDeleted(true)
	}
	return deletedDefinition{d}
}

// storedDefinition is a field storage definition restored from its stored array: a
// BaseFieldDefinition with the stored base field, deleted and unique storage identifier
// flags.
type storedDefinition struct {
	*field.BaseFieldDefinition
	baseField bool
	uniqueID  string
}

func (d *storedDefinition) IsBaseField() bool { return d.baseField }

func (d *storedDefinition) UniqueStorageIdentifier() string {
	if d.uniqueID != "" {
		return d.uniqueID
	}
	return d.BaseFieldDefinition.UniqueStorageIdentifier()
}

// EncodeFieldStorageDefinition returns the storage relevant part of a field storage
// definition as an array that serialization.ValueEncode can write (decision 3: Gopal keeps
// definitions as JSON, not serialized PHP objects).
func EncodeFieldStorageDefinition(d field.FieldStorageDefinitionInterface) *phparray.Array {
	settings := phparray.New()
	if s := d.Settings(); s != nil {
		settings = scalarCopy(s)
	}
	return phparray.Of(
		"field_name", d.Name(),
		"type", d.Type(),
		"entity_type", d.TargetEntityTypeID(),
		"provider", d.Provider(),
		"cardinality", int64(d.Cardinality()),
		"translatable", d.IsTranslatable(),
		"revisionable", d.IsRevisionable(),
		"custom_storage", d.HasCustomStorage(),
		"base_field", d.IsBaseField(),
		"deleted", d.IsDeleted(),
		"unique_storage_identifier", d.UniqueStorageIdentifier(),
		"settings", settings,
	)
}

// scalarCopy copies an array keeping only what ValueEncode writes (scalars and arrays).
func scalarCopy(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		switch x := v.(type) {
		case *phparray.Array:
			out.Set(k, scalarCopy(x))
		case nil, bool, int64, float64, string:
			out.Set(k, x)
		case int:
			out.Set(k, int64(x))
		case interface{ String() string }:
			out.Set(k, x.String())
		}
	}
	return out
}

// DecodeFieldStorageDefinition restores what EncodeFieldStorageDefinition wrote.
func DecodeFieldStorageDefinition(m field.FieldTypePluginManagerInterface, a *phparray.Array) (field.FieldStorageDefinitionInterface, error) {
	d := field.CreateBaseFieldDefinition(m, phparray.ScalarString(a.Value("type")))
	d.SetName(phparray.ScalarString(a.Value("field_name")))
	d.SetTargetEntityTypeID(phparray.ScalarString(a.Value("entity_type")))
	d.SetProvider(phparray.ScalarString(a.Value("provider")))
	d.SetCardinality(int(phparray.ToInt(a.Value("cardinality"))))
	d.SetTranslatable(phparray.ToBool(a.Value("translatable")))
	d.SetRevisionable(phparray.ToBool(a.Value("revisionable")))
	if _, err := d.SetCustomStorage(phparray.ToBool(a.Value("custom_storage"))); err != nil {
		return nil, err
	}
	d.SetDeleted(phparray.ToBool(a.Value("deleted")))
	if s, ok := a.Value("settings").(*phparray.Array); ok {
		d.SetSettings(s.Copy())
	}
	base := phparray.ToBool(a.Value("base_field"))
	uid := phparray.ScalarString(a.Value("unique_storage_identifier"))
	if base && uid == d.UniqueStorageIdentifier() {
		return d, nil
	}
	return &storedDefinition{BaseFieldDefinition: d, baseField: base, uniqueID: uid}, nil
}

// DeletedFieldsRepository is entity_field.deleted_fields_repository
// (DeletedFieldsRepository): the field and field storage definitions deleted with data,
// kept in state (field.field.deleted, by unique identifier, and field.storage.deleted, by
// unique storage identifier) until field_purge_batch() has purged their data.
//
// PHP serializes the definition objects; Gopal keeps JSON (decision 3). A definition that
// implements DeletedDefinitionRecorder (FieldStorageConfig, FieldConfig) is stored as its
// record and restored by the decoder registered under its codec name; others are stored as
// a base field storage definition (EncodeFieldStorageDefinition). Definitions added in this
// process are returned as the objects added.
type DeletedFieldsRepository struct {
	Store            kv.Store
	FieldTypeManager field.FieldTypePluginManagerInterface
	// Services are given to the decoders of recorded definitions.
	Services *entity.Services

	objects       map[string]field.FieldStorageDefinitionInterface
	fieldsObjects map[string]field.FieldDefinitionInterface
}

// DeletedDefinitionRecorder is a definition with its own deleted record.
type DeletedDefinitionRecorder interface {
	// DeletedRecord is the codec name and the record its decoder restores.
	DeletedRecord() (codec string, record *phparray.Array)
}

// DeletedDefinitionDecoder restores a recorded definition.
type DeletedDefinitionDecoder func(r *DeletedFieldsRepository, record *phparray.Array) (any, error)

var (
	codecMu sync.RWMutex
	codecs  = map[string]DeletedDefinitionDecoder{}
)

// RegisterDeletedDefinitionCodec registers the decoder of a codec name.
func RegisterDeletedDefinitionCodec(name string, decode DeletedDefinitionDecoder) {
	codecMu.Lock()
	defer codecMu.Unlock()
	codecs[name] = decode
}

const (
	deletedStorageKey = "field.storage.deleted"
	deletedFieldKey   = "field.field.deleted"
)

func (r *DeletedFieldsRepository) load(ctx context.Context, key string) (*phparray.Array, error) {
	v, err := r.Store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if a, ok := v.(*phparray.Array); ok {
		return a, nil
	}
	return phparray.New(), nil
}

func (r *DeletedFieldsRepository) encode(d any) *phparray.Array {
	if rec, ok := d.(DeletedDefinitionRecorder); ok {
		if name, record := rec.DeletedRecord(); name != "" {
			return phparray.Of("codec", name, "record", scalarCopy(record))
		}
	}
	if sd, ok := d.(field.FieldStorageDefinitionInterface); ok {
		return EncodeFieldStorageDefinition(sd)
	}
	return phparray.New()
}

func (r *DeletedFieldsRepository) decode(a *phparray.Array) (any, error) {
	if name := phparray.ScalarString(a.Value("codec")); name != "" {
		codecMu.RLock()
		decode := codecs[name]
		codecMu.RUnlock()
		if decode == nil {
			return nil, storageError("no decoder for deleted field definitions of kind %s", name)
		}
		record, _ := a.Value("record").(*phparray.Array)
		if record == nil {
			record = phparray.New()
		}
		return decode(r, record.Copy())
	}
	return DecodeFieldStorageDefinition(r.FieldTypeManager, a)
}

// FieldStorageDefinitions is getFieldStorageDefinitions(): unique storage id => definition.
func (r *DeletedFieldsRepository) FieldStorageDefinitions(ctx context.Context) (*phparray.Array, error) {
	stored, err := r.load(ctx, deletedStorageKey)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range stored.All() {
		id := phparray.ScalarString(k)
		if d, ok := r.objects[id]; ok {
			out.Set(id, d)
			continue
		}
		a, _ := v.(*phparray.Array)
		if a == nil {
			continue
		}
		d, err := r.decode(a)
		if err != nil {
			return nil, err
		}
		if sd, ok := d.(field.FieldStorageDefinitionInterface); ok {
			if r.objects == nil {
				r.objects = map[string]field.FieldStorageDefinitionInterface{}
			}
			r.objects[id] = sd
			out.Set(id, sd)
		}
	}
	return out, nil
}

// FieldDefinitions is getFieldDefinitions($field_storage_unique_id): unique id => deleted
// field definition, only those of the given field storage when it is not "".
func (r *DeletedFieldsRepository) FieldDefinitions(ctx context.Context, fieldStorageUniqueID string) (*phparray.Array, error) {
	stored, err := r.load(ctx, deletedFieldKey)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range stored.All() {
		id := phparray.ScalarString(k)
		d, ok := r.fieldsObjects[id]
		if !ok {
			a, _ := v.(*phparray.Array)
			if a == nil {
				continue
			}
			decoded, err := r.decode(a)
			if err != nil {
				return nil, err
			}
			if d, ok = decoded.(field.FieldDefinitionInterface); !ok {
				if p, isProvider := decoded.(entity.FieldDefinitionProvider); isProvider {
					d, ok = p.FieldDefinition(), true
				}
			}
			if !ok {
				continue
			}
			if r.fieldsObjects == nil {
				r.fieldsObjects = map[string]field.FieldDefinitionInterface{}
			}
			r.fieldsObjects[id] = d
		}
		if fieldStorageUniqueID != "" {
			sd := d.FieldStorageDefinition()
			if sd == nil || sd.UniqueStorageIdentifier() != fieldStorageUniqueID {
				continue
			}
		}
		out.Set(id, d)
	}
	return out, nil
}

// AddFieldDefinition is addFieldDefinition(): the definition must already be marked deleted.
func (r *DeletedFieldsRepository) AddFieldDefinition(ctx context.Context, d field.FieldDefinitionInterface) error {
	stored, err := r.load(ctx, deletedFieldKey)
	if err != nil {
		return err
	}
	if r.fieldsObjects == nil {
		r.fieldsObjects = map[string]field.FieldDefinitionInterface{}
	}
	r.fieldsObjects[d.UniqueIdentifier()] = d
	stored.Set(d.UniqueIdentifier(), r.encode(d))
	return r.Store.Set(ctx, deletedFieldKey, stored)
}

// AddFieldStorageDefinition is addFieldStorageDefinition(): a definition not marked deleted
// is kept as a deleted copy.
func (r *DeletedFieldsRepository) AddFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	d = AsDeleted(d)
	stored, err := r.load(ctx, deletedStorageKey)
	if err != nil {
		return err
	}
	if r.objects == nil {
		r.objects = map[string]field.FieldStorageDefinitionInterface{}
	}
	r.objects[d.UniqueStorageIdentifier()] = d
	stored.Set(d.UniqueStorageIdentifier(), r.encode(d))
	return r.Store.Set(ctx, deletedStorageKey, stored)
}

// RemoveFieldDefinition is removeFieldDefinition().
func (r *DeletedFieldsRepository) RemoveFieldDefinition(ctx context.Context, d field.FieldDefinitionInterface) error {
	stored, err := r.load(ctx, deletedFieldKey)
	if err != nil {
		return err
	}
	delete(r.fieldsObjects, d.UniqueIdentifier())
	stored.Delete(d.UniqueIdentifier())
	return r.Store.Set(ctx, deletedFieldKey, stored)
}

// RemoveFieldStorageDefinition is removeFieldStorageDefinition(): the deleted fields of the
// storage go too.
func (r *DeletedFieldsRepository) RemoveFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	stored, err := r.load(ctx, deletedStorageKey)
	if err != nil {
		return err
	}
	delete(r.objects, d.UniqueStorageIdentifier())
	stored.Delete(d.UniqueStorageIdentifier())
	if err := r.Store.Set(ctx, deletedStorageKey, stored); err != nil {
		return err
	}
	fields, err := r.FieldDefinitions(ctx, d.UniqueStorageIdentifier())
	if err != nil {
		return err
	}
	if fields.Len() == 0 {
		return nil
	}
	all, err := r.load(ctx, deletedFieldKey)
	if err != nil {
		return err
	}
	for _, k := range fields.Keys() {
		id := phparray.ScalarString(k)
		delete(r.fieldsObjects, id)
		all.Delete(id)
	}
	return r.Store.Set(ctx, deletedFieldKey, all)
}

// LastInstalledSchemaRepository is entity.last_installed_schema.repository
// (EntityLastInstalledSchemaRepository): the installed entity type and field storage
// definitions in the key_value collection entity.definitions.installed, as JSON arrays
// (decision 10). Definitions installed in this process are returned as the objects.
type LastInstalledSchemaRepository struct {
	Store            kv.Store
	FieldTypeManager field.FieldTypePluginManagerInterface

	entityTypes map[string]entity.EntityTypeInterface
	storages    map[string]*phparray.Array
}

// InstalledDefinitionsCollection is the key_value collection of the installed definitions.
const InstalledDefinitionsCollection = "entity.definitions.installed"

// NewLastInstalledSchemaRepository returns the repository over a key_value store.
func NewLastInstalledSchemaRepository(store kv.Store, ftm field.FieldTypePluginManagerInterface) *LastInstalledSchemaRepository {
	return &LastInstalledSchemaRepository{Store: store, FieldTypeManager: ftm,
		entityTypes: map[string]entity.EntityTypeInterface{}, storages: map[string]*phparray.Array{}}
}

// LastInstalledDefinition is getLastInstalledDefinition(): nil when not installed.
func (r *LastInstalledSchemaRepository) LastInstalledDefinition(ctx context.Context, entityTypeID string) (entity.EntityTypeInterface, error) {
	if et, ok := r.entityTypes[entityTypeID]; ok {
		return et, nil
	}
	v, err := r.Store.Get(ctx, entityTypeID+".entity_type")
	if err != nil || v == nil {
		return nil, err
	}
	a, _ := v.(*phparray.Array)
	if a == nil {
		return nil, nil
	}
	var et entity.EntityTypeInterface
	if phparray.ScalarString(a.Value("group")) == "configuration" {
		et, err = entity.NewEntityType(a.Copy())
	} else {
		et, err = entity.NewContentEntityType(a.Copy())
	}
	if err != nil {
		return nil, err
	}
	r.entityTypes[entityTypeID] = et
	return et, nil
}

// LastInstalledDefinitions is getLastInstalledDefinitions().
func (r *LastInstalledSchemaRepository) LastInstalledDefinitions(ctx context.Context) (map[string]entity.EntityTypeInterface, error) {
	all, err := r.Store.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]entity.EntityTypeInterface{}
	for k := range all {
		if n := len(k) - len(".entity_type"); n > 0 && k[n:] == ".entity_type" {
			et, err := r.LastInstalledDefinition(ctx, k[:n])
			if err != nil {
				return nil, err
			}
			if et != nil {
				out[k[:n]] = et
			}
		}
	}
	return out, nil
}

// SetLastInstalledDefinition is setLastInstalledDefinition().
func (r *LastInstalledSchemaRepository) SetLastInstalledDefinition(ctx context.Context, et entity.EntityTypeInterface) error {
	r.entityTypes[et.ID()] = et
	return r.Store.Set(ctx, et.ID()+".entity_type", EncodeEntityType(et))
}

// DeleteLastInstalledDefinition is deleteLastInstalledDefinition().
func (r *LastInstalledSchemaRepository) DeleteLastInstalledDefinition(ctx context.Context, entityTypeID string) error {
	delete(r.entityTypes, entityTypeID)
	delete(r.storages, entityTypeID)
	if err := r.Store.Delete(ctx, entityTypeID+".entity_type"); err != nil {
		return err
	}
	return r.Store.Delete(ctx, entityTypeID+".field_storage_definitions")
}

// LastInstalledFieldStorageDefinitions is getLastInstalledFieldStorageDefinitions().
func (r *LastInstalledSchemaRepository) LastInstalledFieldStorageDefinitions(ctx context.Context, entityTypeID string) (*phparray.Array, error) {
	if s, ok := r.storages[entityTypeID]; ok {
		return s.Copy(), nil
	}
	v, err := r.Store.Get(ctx, entityTypeID+".field_storage_definitions")
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	a, _ := v.(*phparray.Array)
	if a == nil {
		return out, nil
	}
	for name, dv := range a.All() {
		da, _ := dv.(*phparray.Array)
		if da == nil {
			continue
		}
		d, err := DecodeFieldStorageDefinition(r.FieldTypeManager, da)
		if err != nil {
			return nil, err
		}
		out.Set(name, d)
	}
	r.storages[entityTypeID] = out
	return out.Copy(), nil
}

// SetLastInstalledFieldStorageDefinitions is setLastInstalledFieldStorageDefinitions().
func (r *LastInstalledSchemaRepository) SetLastInstalledFieldStorageDefinitions(ctx context.Context, entityTypeID string, definitions *phparray.Array) error {
	r.storages[entityTypeID] = definitions.Copy()
	encoded := phparray.New()
	for name, v := range definitions.All() {
		if d, ok := v.(field.FieldStorageDefinitionInterface); ok {
			encoded.Set(name, EncodeFieldStorageDefinition(d))
		}
	}
	return r.Store.Set(ctx, entityTypeID+".field_storage_definitions", encoded)
}

// SetLastInstalledFieldStorageDefinition is setLastInstalledFieldStorageDefinition().
func (r *LastInstalledSchemaRepository) SetLastInstalledFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	id := d.TargetEntityTypeID()
	defs, err := r.LastInstalledFieldStorageDefinitions(ctx, id)
	if err != nil {
		return err
	}
	defs.Set(d.Name(), d)
	return r.SetLastInstalledFieldStorageDefinitions(ctx, id, defs)
}

// DeleteLastInstalledFieldStorageDefinition is deleteLastInstalledFieldStorageDefinition().
func (r *LastInstalledSchemaRepository) DeleteLastInstalledFieldStorageDefinition(ctx context.Context, d field.FieldStorageDefinitionInterface) error {
	id := d.TargetEntityTypeID()
	defs, err := r.LastInstalledFieldStorageDefinitions(ctx, id)
	if err != nil {
		return err
	}
	defs.Delete(d.Name())
	return r.SetLastInstalledFieldStorageDefinitions(ctx, id, defs)
}

// EncodeEntityType returns an entity type's definition array as ValueEncode can write it.
func EncodeEntityType(et entity.EntityTypeInterface) *phparray.Array {
	if p, ok := et.(interface{ Properties() *phparray.Array }); ok {
		return scalarCopy(p.Properties())
	}
	return phparray.Of("id", et.ID(), "class", et.Class())
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
