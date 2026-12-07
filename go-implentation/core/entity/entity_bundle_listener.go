package entity

import "context"

// BundleStorageListener is EntityBundleListenerInterface on a storage handler.
type BundleStorageListener interface {
	OnBundleCreate(ctx context.Context, bundle, entityTypeID string) error
	OnBundleDelete(ctx context.Context, bundle, entityTypeID string) error
}

// FieldDefinitionsClearer is the part of EntityFieldManagerInterface the bundle listener
// uses.
type FieldDefinitionsClearer interface {
	ClearCachedFieldDefinitions(ctx context.Context) error
}

// EntityBundleListener is Drupal\Core\Entity\EntityBundleListener (entity_bundle.listener):
// it reacts to bundles being created and deleted.
type EntityBundleListener struct {
	EntityTypeManager EntityTypeManagerInterface
	BundleInfo        EntityTypeBundleInfoInterface
	FieldManager      FieldDefinitionsClearer
	ModuleHandler     ModuleHandler
}

// OnBundleCreate is onBundleCreate(): hook_entity_bundle_create() runs.
func (l *EntityBundleListener) OnBundleCreate(ctx context.Context, bundle, entityTypeID string) error {
	return l.on(ctx, bundle, entityTypeID, "entity_bundle_create")
}

// OnBundleDelete is onBundleDelete(): hook_entity_bundle_delete() runs.
func (l *EntityBundleListener) OnBundleDelete(ctx context.Context, bundle, entityTypeID string) error {
	return l.on(ctx, bundle, entityTypeID, "entity_bundle_delete")
}

func (l *EntityBundleListener) on(ctx context.Context, bundle, entityTypeID, hookName string) error {
	if l.BundleInfo != nil {
		l.BundleInfo.ClearCachedBundles()
	}
	storage, err := l.EntityTypeManager.Storage(entityTypeID)
	if err != nil {
		return err
	}
	if s, ok := storage.(BundleStorageListener); ok {
		if hookName == "entity_bundle_create" {
			err = s.OnBundleCreate(ctx, bundle, entityTypeID)
		} else {
			err = s.OnBundleDelete(ctx, bundle, entityTypeID)
		}
		if err != nil {
			return err
		}
	}
	if l.ModuleHandler != nil {
		if _, err := l.ModuleHandler.InvokeAll(ctx, hookName, entityTypeID, bundle); err != nil {
			return err
		}
	}
	// clearFieldDefinitionsCache().
	et, err := l.EntityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return err
	}
	if et.EntityClassImplements(ClassFieldableEntityInterface) && l.FieldManager != nil {
		return l.FieldManager.ClearCachedFieldDefinitions(ctx)
	}
	return nil
}
