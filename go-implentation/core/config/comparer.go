package config

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// Changelist is one collection's changes, as getChangelist(NULL, $collection) returns them.
// Names are in the order the importer applies them: creates and updates in dependency
// order, deletes in reverse dependency order. Renames are "old::new".
type Changelist struct {
	Create []string
	Update []string
	Delete []string
	Rename []string
}

// Op is getChangelist($op): one of "create", "update", "delete" or "rename".
func (c *Changelist) Op(op string) []string {
	switch op {
	case "create":
		return c.Create
	case "update":
		return c.Update
	case "delete":
		return c.Delete
	case "rename":
		return c.Rename
	}
	return nil
}

func (c *Changelist) ptr(op string) *[]string {
	switch op {
	case "create":
		return &c.Create
	case "update":
		return &c.Update
	case "delete":
		return &c.Delete
	case "rename":
		return &c.Rename
	}
	panic("config: unknown changelist operation " + op)
}

func emptyChangelist() *Changelist {
	return &Changelist{Create: []string{}, Update: []string{}, Delete: []string{}, Rename: []string{}}
}

// StorageComparer is Drupal\Core\Config\StorageComparer: the differences between a source
// storage (what to import) and a target storage (the active configuration), in every
// collection. Not safe for concurrent use, like the PHP object.
type StorageComparer struct {
	source, target Storage
	sourceCache    cache.Backend
	targetCache    cache.Backend
	sourceStorages map[string]Storage
	targetStorages map[string]Storage
	changelist     map[string]*Changelist
	sourceNames    map[string][]string
	targetNames    map[string][]string
	writeMode      bool
}

// NewStorageComparer is `new StorageComparer($source_storage, $target_storage)`. Both are
// switched to the default collection. Reads are cached in memory for the comparer's life.
//
// PHP leaves a FileStorage source uncached, relying on FileStorage's own file cache; Gopal's
// FileStorage has no file cache, so the source is always cached here.
func NewStorageComparer(source, target Storage) *StorageComparer {
	if source.CollectionName() != DefaultCollection {
		source = source.CreateCollection(DefaultCollection)
	}
	if target.CollectionName() != DefaultCollection {
		target = target.CreateCollection(DefaultCollection)
	}
	clock := &datetime.Time{}
	c := &StorageComparer{
		sourceCache:    cache.NewMemoryBackend(clock),
		targetCache:    cache.NewMemoryBackend(clock),
		target:         target,
		sourceStorages: map[string]Storage{},
		targetStorages: map[string]Storage{},
		changelist:     map[string]*Changelist{DefaultCollection: emptyChangelist()},
		sourceNames:    map[string][]string{},
		targetNames:    map[string][]string{},
	}
	c.source = NewCachedStorage(source, c.sourceCache)
	return c
}

// SourceStorage is getSourceStorage($collection).
func (c *StorageComparer) SourceStorage(collection string) Storage {
	s, ok := c.sourceStorages[collection]
	if !ok {
		s = c.source
		if collection != DefaultCollection {
			s = c.source.CreateCollection(collection)
		}
		c.sourceStorages[collection] = s
	}
	return s
}

// TargetStorage is getTargetStorage($collection): cached unless in write mode.
func (c *StorageComparer) TargetStorage(collection string) Storage {
	s, ok := c.targetStorages[collection]
	if !ok {
		s = c.target
		if collection != DefaultCollection {
			s = s.CreateCollection(collection)
		}
		if !c.writeMode {
			s = NewCachedStorage(s, c.targetCache)
		}
		c.targetStorages[collection] = s
	}
	return s
}

// WriteMode is writeMode(): from now on target storages are used uncached, so the importer
// can write through them.
func (c *StorageComparer) WriteMode() *StorageComparer {
	if !c.writeMode {
		c.writeMode = true
		c.targetCache = cache.NewNullBackend("storage_comparer")
		c.targetStorages = map[string]Storage{}
	}
	return c
}

// Changelist is getChangelist(NULL, $collection); the result is a copy.
func (c *StorageComparer) Changelist(collection string) Changelist {
	cl, ok := c.changelist[collection]
	if !ok {
		return Changelist{}
	}
	return Changelist{
		Create: slices.Clone(cl.Create), Update: slices.Clone(cl.Update),
		Delete: slices.Clone(cl.Delete), Rename: slices.Clone(cl.Rename),
	}
}

// addChangelist is addChangeList(): appends the changes not already listed and, when
// sortOrder is given, reorders the list to follow it.
func (c *StorageComparer) addChangelist(collection, op string, changes []string, sortOrder []string) error {
	list := c.changelist[collection].ptr(op)
	for _, n := range changes {
		if !slices.Contains(*list, n) {
			*list = append(*list, n)
		}
	}
	if sortOrder != nil {
		count := len(*list)
		sorted := []string{}
		for _, n := range sortOrder {
			if slices.Contains(*list, n) {
				sorted = append(sorted, n)
			}
		}
		*list = sorted
		if count != len(sorted) {
			return fmt.Errorf("Sorting the %s changelist should not change its length.", op)
		}
	}
	return nil
}

// CreateChangelist is createChangelist().
func (c *StorageComparer) CreateChangelist(ctx context.Context) error {
	collections, err := c.AllCollectionNames(ctx, true)
	if err != nil {
		return err
	}
	for _, collection := range collections {
		c.changelist[collection] = emptyChangelist()
		if err := c.getAndSortConfigData(ctx, collection); err != nil {
			return err
		}
		c.addChangelistCreate(collection)
		if err := c.addChangelistUpdate(ctx, collection); err != nil {
			return err
		}
		c.addChangelistDelete(collection)
		if collection == DefaultCollection {
			if err := c.addChangelistRename(ctx, collection); err != nil {
				return err
			}
		}
	}
	return nil
}

func diff(a, b []string) []string {
	out := []string{}
	for _, n := range a {
		if !slices.Contains(b, n) {
			out = append(out, n)
		}
	}
	return out
}

func reversed(a []string) []string {
	r := slices.Clone(a)
	slices.Reverse(r)
	return r
}

func (c *StorageComparer) addChangelistDelete(collection string) {
	_ = c.addChangelist(collection, "delete", diff(reversed(c.targetNames[collection]), c.sourceNames[collection]), nil)
}

func (c *StorageComparer) addChangelistCreate(collection string) {
	_ = c.addChangelist(collection, "create", diff(c.sourceNames[collection], c.targetNames[collection]), nil)
}

// addChangelistUpdate lists objects present on both sides whose data differs. An object whose
// UUID changed is a different object: it is deleted and created, not updated.
func (c *StorageComparer) addChangelistUpdate(ctx context.Context, collection string) error {
	var recreates []string
	for _, name := range c.sourceNames[collection] {
		if !slices.Contains(c.targetNames[collection], name) {
			continue
		}
		sourceData, err := c.SourceStorage(collection).Read(ctx, name)
		if err != nil {
			return err
		}
		targetData, err := c.TargetStorage(collection).Read(ctx, name)
		if err != nil {
			return err
		}
		if phparray.Identical(sourceData, targetData) {
			continue
		}
		if uuid := sourceData.Value("uuid"); uuid != nil && !phparray.Identical(uuid, targetData.Value("uuid")) {
			recreates = append(recreates, name)
		} else if err := c.addChangelist(collection, "update", []string{name}, nil); err != nil {
			return err
		}
	}
	if len(recreates) > 0 {
		if err := c.addChangelist(collection, "create", recreates, c.sourceNames[collection]); err != nil {
			return err
		}
		if err := c.addChangelist(collection, "delete", recreates, reversed(c.targetNames[collection])); err != nil {
			return err
		}
	}
	return nil
}

// addChangelistRename turns a delete and a create of objects with the same UUID into a
// rename.
func (c *StorageComparer) addChangelistRename(ctx context.Context, collection string) error {
	cl := c.changelist[collection]
	if len(cl.Create) == 0 || len(cl.Delete) == 0 {
		return nil
	}
	createUUIDs := map[string]string{}
	for _, name := range c.sourceNames[collection] {
		data, err := c.SourceStorage(collection).Read(ctx, name)
		if err != nil {
			return err
		}
		if uuid, ok := data.Value("uuid").(string); ok && slices.Contains(cl.Create, name) {
			createUUIDs[uuid] = name
		}
	}
	if len(createUUIDs) == 0 {
		return nil
	}
	var renames []string
	for _, name := range c.targetNames[collection] {
		data, err := c.TargetStorage(collection).Read(ctx, name)
		if err != nil {
			return err
		}
		uuid, ok := data.Value("uuid").(string)
		if !ok {
			continue
		}
		if newName, ok := createUUIDs[uuid]; ok {
			c.removeFromChangelist(collection, "create", newName)
			c.removeFromChangelist(collection, "delete", name)
			renames = append(renames, name+"::"+newName)
		}
	}
	return c.addChangelist(collection, "rename", renames, nil)
}

func (c *StorageComparer) removeFromChangelist(collection, op, name string) {
	list := c.changelist[collection].ptr(op)
	if i := slices.Index(*list, name); i >= 0 {
		*list = slices.Delete(*list, i, i+1)
	}
}

// MoveRenameToUpdate is moveRenameToUpdate(): the importer could not rename, so the new
// name becomes an update.
func (c *StorageComparer) MoveRenameToUpdate(rename, collection string) error {
	_, newName := ExtractRenameNames(rename)
	c.removeFromChangelist(collection, "rename", rename)
	return c.addChangelist(collection, "update", []string{newName}, c.sourceNames[collection])
}

// Reset is reset(): forgets everything read and recalculates the changelist.
func (c *StorageComparer) Reset(ctx context.Context) error {
	c.changelist = map[string]*Changelist{DefaultCollection: emptyChangelist()}
	c.sourceNames, c.targetNames = map[string][]string{}, map[string][]string{}
	if err := c.sourceCache.DeleteAll(ctx); err != nil {
		return err
	}
	if err := c.targetCache.DeleteAll(ctx); err != nil {
		return err
	}
	return c.CreateChangelist(ctx)
}

// HasChanges is hasChanges().
func (c *StorageComparer) HasChanges(ctx context.Context) (bool, error) {
	collections, err := c.AllCollectionNames(ctx, true)
	if err != nil {
		return false, err
	}
	for _, collection := range collections {
		if cl, ok := c.changelist[collection]; ok {
			if len(cl.Create)+len(cl.Update)+len(cl.Delete)+len(cl.Rename) > 0 {
				return true, nil
			}
		}
	}
	return false, nil
}

// ValidateSiteUUID is validateSiteUuid(): both sides have system.site with the same UUID.
func (c *StorageComparer) ValidateSiteUUID(ctx context.Context) (bool, error) {
	source, err := c.source.Read(ctx, "system.site")
	if err != nil {
		return false, err
	}
	target, err := c.target.Read(ctx, "system.site")
	if err != nil {
		return false, err
	}
	if source == nil || source.Len() == 0 || target == nil || target.Len() == 0 {
		return false, nil
	}
	return phparray.Identical(source.Value("uuid"), target.Value("uuid")), nil
}

// getAndSortConfigData reads both sides; the default collection is sorted by dependencies.
func (c *StorageComparer) getAndSortConfigData(ctx context.Context, collection string) error {
	sourceStorage, targetStorage := c.SourceStorage(collection), c.TargetStorage(collection)
	targetNames, err := targetStorage.ListAll(ctx, "")
	if err != nil {
		return err
	}
	sourceNames, err := sourceStorage.ListAll(ctx, "")
	if err != nil {
		return err
	}
	targetData, err := targetStorage.ReadMultiple(ctx, targetNames)
	if err != nil {
		return err
	}
	sourceData, err := sourceStorage.ReadMultiple(ctx, sourceNames)
	if err != nil {
		return err
	}
	if collection == DefaultCollection {
		m := &DependencyManager{}
		c.targetNames[collection] = m.SetData(targetData).SortAll()
		c.sourceNames[collection] = m.SetData(sourceData).SortAll()
	} else {
		c.targetNames[collection] = targetNames
		c.sourceNames[collection] = sourceNames
	}
	return nil
}

// ExtractRenameNames is extractRenameNames(): "old::new" split into its names.
func ExtractRenameNames(rename string) (oldName, newName string) {
	oldName, newName, _ = strings.Cut(rename, "::")
	return oldName, newName
}

// AllCollectionNames is getAllCollectionNames($include_default): the collections of either
// side, source first, without duplicates.
func (c *StorageComparer) AllCollectionNames(ctx context.Context, includeDefault bool) ([]string, error) {
	sourceNames, err := c.source.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	targetNames, err := c.target.AllCollectionNames(ctx)
	if err != nil {
		return nil, err
	}
	out := []string{}
	if includeDefault {
		out = append(out, DefaultCollection)
	}
	// Storages never list the default collection, so it cannot be duplicated here.
	for _, n := range append(sourceNames, targetNames...) {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, nil
}
