package entity

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
)

// TranslatableDataInterface is Drupal\Core\TypedData\TranslatableInterface as entities
// implement it (content entities).
type TranslatableDataInterface interface {
	// TranslationLanguages is getTranslationLanguages($include_default).
	TranslationLanguages(includeDefault bool) []*language.Language
	HasTranslation(langcode string) bool
	// Translation is getTranslation().
	Translation(langcode string) (EntityInterface, error)
	// Untranslated is getUntranslated().
	Untranslated() EntityInterface
}

// RepositoryLanguageManager is the language manager EntityRepository uses: the common
// interface plus getFallbackCandidates().
type RepositoryLanguageManager interface {
	language.ManagerInterface
	// FallbackCandidates is getFallbackCandidates($context): langcodes in priority order.
	FallbackCandidates(context *phparray.Array) *phparray.Array
}

// The revision API getActiveMultiple() uses (RevisionableInterface,
// TranslatableRevisionableInterface and their storages); unexported until the content
// entity API defines them.
type (
	repoRevisionable interface {
		LoadedRevisionID() any
		WasDefaultRevision() bool
		IsDefaultRevision() bool
	}
	repoTranslatableRevisionable interface {
		IsTranslatable() bool
	}
	repoRevisionableStorage interface {
		LatestRevisionID(ctx context.Context, id any) (any, error)
		LoadRevision(ctx context.Context, revisionID any) (EntityInterface, error)
	}
	repoTranslatableRevisionableStorage interface {
		LatestTranslationAffectedRevisionID(ctx context.Context, id any, langcode string) (any, error)
	}
	cacheContextAdder interface {
		AddCacheContexts(contexts []string) *cache.CacheableMetadata
	}
)

// EntityRepositoryInterface is Drupal\Core\Entity\EntityRepositoryInterface.
type EntityRepositoryInterface interface {
	LoadEntityByUUID(ctx context.Context, entityTypeID, uuid string) (EntityInterface, error)
	LoadEntityByConfigTarget(ctx context.Context, entityTypeID, target string) (EntityInterface, error)
	TranslationFromContext(e EntityInterface, langcode string, context *phparray.Array) (EntityInterface, error)
	Active(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (EntityInterface, error)
	ActiveMultiple(ctx context.Context, entityTypeID string, entityIDs []any, contexts *phparray.Array) ([]EntityInterface, error)
	Canonical(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (EntityInterface, error)
	CanonicalMultiple(ctx context.Context, entityTypeID string, entityIDs []any, contexts *phparray.Array) ([]EntityInterface, error)
}

// EntityRepository is Drupal\Core\Entity\EntityRepository. The deprecated language
// context objects of getContentLanguageFromContexts() are not supported; contexts carry
// 'langcode' and 'operation' values.
type EntityRepository struct {
	entityTypeManager EntityTypeManagerInterface
	languageManager   RepositoryLanguageManager
	contextRepository any
}

var _ EntityRepositoryInterface = (*EntityRepository)(nil)

// NewEntityRepository is `new EntityRepository($entity_type_manager, $language_manager,
// $context_repository)`; the context repository is not used yet.
func NewEntityRepository(m EntityTypeManagerInterface, lm RepositoryLanguageManager, contextRepository any) *EntityRepository {
	return &EntityRepository{entityTypeManager: m, languageManager: lm, contextRepository: contextRepository}
}

// LoadEntityByUUID is loadEntityByUuid().
func (r *EntityRepository) LoadEntityByUUID(ctx context.Context, entityTypeID, uuid string) (EntityInterface, error) {
	et, err := r.entityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	uuidKey := et.Key("uuid")
	if uuidKey == "" {
		return nil, Errorf(ErrEntityStorage, "Entity type %s does not support UUIDs.", entityTypeID)
	}
	storage, err := r.entityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	entities, err := storage.LoadByProperties(ctx, phparray.Of(uuidKey, uuid))
	if err != nil || len(entities) == 0 {
		return nil, err
	}
	return entities[0], nil
}

// LoadEntityByConfigTarget is loadEntityByConfigTarget(): config entities by ID, others by
// UUID.
func (r *EntityRepository) LoadEntityByConfigTarget(ctx context.Context, entityTypeID, target string) (EntityInterface, error) {
	et, err := r.entityTypeManager.Definition(entityTypeID, true)
	if err != nil {
		return nil, err
	}
	if _, isConfig := et.(interface{ ConfigPrefix() (string, error) }); isConfig {
		storage, err := r.entityTypeManager.Storage(entityTypeID)
		if err != nil {
			return nil, err
		}
		return storage.Load(ctx, target)
	}
	return r.LoadEntityByUUID(ctx, entityTypeID, target)
}

// TranslationFromContext is getTranslationFromContext(): langcode "" is NULL (the current
// content language).
func (r *EntityRepository) TranslationFromContext(e EntityInterface, langcode string, context *phparray.Array) (EntityInterface, error) {
	translation := e
	td, ok := e.(TranslatableDataInterface)
	if !ok || len(td.TranslationLanguages(true)) <= 1 {
		return translation, nil
	}
	if langcode == "" {
		langcode = r.languageManager.CurrentLanguage(language.TypeContent).ID()
		if a, ok := e.(cacheContextAdder); ok {
			a.AddCacheContexts([]string{"languages:" + language.TypeContent})
		}
	}
	if e.Language().ID() == langcode {
		return translation, nil
	}
	if context == nil {
		context = phparray.New()
	} else {
		context = context.Copy()
	}
	context.Set("data", e)
	if !context.Has("operation") {
		context.Set("operation", "entity_view")
	}
	if !context.Has("langcode") {
		context.Set("langcode", langcode)
	}
	candidates := r.languageManager.FallbackCandidates(context)
	if candidates == nil {
		candidates = phparray.New()
	}
	candidates.Set(td.Untranslated().Language().ID(), language.LangcodeDefault)
	for _, c := range candidates.Values() {
		candidate := phparray.ScalarString(c)
		if td.HasTranslation(candidate) {
			return td.Translation(candidate)
		}
	}
	return translation, nil
}

// Active is getActive().
func (r *EntityRepository) Active(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (EntityInterface, error) {
	l, err := r.ActiveMultiple(ctx, entityTypeID, []any{entityID}, contexts)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return l[0], nil
}

// ActiveMultiple is getActiveMultiple().
func (r *EntityRepository) ActiveMultiple(ctx context.Context, entityTypeID string, entityIDs []any, contexts *phparray.Array) ([]EntityInterface, error) {
	if contexts == nil {
		contexts = phparray.New()
	}
	var langcode string
	if r.languageManager.IsMultilingual() {
		langcode = r.contentLanguageFromContexts(contexts)
	} else {
		langcode = r.languageManager.DefaultLanguage().ID()
	}
	storage, err := r.entityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	entities, err := storage.LoadMultiple(ctx, entityIDs)
	if err != nil {
		return nil, err
	}
	active := []EntityInterface{}
	for _, e := range entities {
		if _, ok := e.(repoRevisionable); ok {
			if et := e.EntityType(); et != nil && et.IsRevisionable() {
				if e, err = r.latestTranslationAffectedRevision(ctx, e, langcode); err != nil {
					return nil, err
				}
			}
		}
		if _, ok := e.(TranslatableDataInterface); ok {
			if e, err = r.TranslationFromContext(e, langcode, nil); err != nil {
				return nil, err
			}
		}
		active = append(active, e)
	}
	return active, nil
}

// Canonical is getCanonical().
func (r *EntityRepository) Canonical(ctx context.Context, entityTypeID string, entityID any, contexts *phparray.Array) (EntityInterface, error) {
	l, err := r.CanonicalMultiple(ctx, entityTypeID, []any{entityID}, contexts)
	if err != nil || len(l) == 0 {
		return nil, err
	}
	return l[0], nil
}

// CanonicalMultiple is getCanonicalMultiple().
func (r *EntityRepository) CanonicalMultiple(ctx context.Context, entityTypeID string, entityIDs []any, contexts *phparray.Array) ([]EntityInterface, error) {
	storage, err := r.entityTypeManager.Storage(entityTypeID)
	if err != nil {
		return nil, err
	}
	entities, err := storage.LoadMultiple(ctx, entityIDs)
	if err != nil {
		return nil, err
	}
	if len(entities) == 0 || !r.languageManager.IsMultilingual() {
		return entities, nil
	}
	if contexts == nil {
		contexts = phparray.New()
	}
	langcode := r.contentLanguageFromContexts(contexts)
	canonical := []EntityInterface{}
	for _, e := range entities {
		t, err := r.TranslationFromContext(e, langcode, contexts)
		if err != nil {
			return nil, err
		}
		canonical = append(canonical, t)
	}
	return canonical, nil
}

// contentLanguageFromContexts is getContentLanguageFromContexts().
func (r *EntityRepository) contentLanguageFromContexts(contexts *phparray.Array) string {
	if v := contexts.Value("langcode"); v != nil {
		return phparray.ScalarString(v)
	}
	return r.languageManager.CurrentLanguage(language.TypeContent).ID()
}

// latestTranslationAffectedRevision is getLatestTranslationAffectedRevision().
func (r *EntityRepository) latestTranslationAffectedRevision(ctx context.Context, e EntityInterface, langcode string) (EntityInterface, error) {
	storage, err := r.entityTypeManager.Storage(e.EntityTypeID())
	if err != nil {
		return nil, err
	}
	rs, ok := storage.(repoRevisionableStorage)
	if !ok {
		return nil, Errorf(ErrLogic, "the %s storage is not revisionable", e.EntityTypeID())
	}
	var revision EntityInterface
	if tr, ok := e.(repoTranslatableRevisionable); ok && tr.IsTranslatable() {
		if trs, ok := storage.(repoTranslatableRevisionableStorage); ok {
			revisionID, err := trs.LatestTranslationAffectedRevisionID(ctx, e.ID(), langcode)
			if err != nil {
				return nil, err
			}
			if phparray.ToBool(revisionID) {
				if revision, err = r.loadRevision(ctx, rs, e, revisionID); err != nil {
					return nil, err
				}
			}
			if rr, ok := revision.(repoRevisionable); revision == nil || !ok || (rr.WasDefaultRevision() && !rr.IsDefaultRevision()) {
				revision = nil
			}
		}
	}
	if revision == nil {
		revisionID, err := rs.LatestRevisionID(ctx, e.ID())
		if err != nil {
			return nil, err
		}
		return r.loadRevision(ctx, rs, e, revisionID)
	}
	return revision, nil
}

// loadRevision is loadRevision().
func (r *EntityRepository) loadRevision(ctx context.Context, rs repoRevisionableStorage, e EntityInterface, revisionID any) (EntityInterface, error) {
	if rev, ok := e.(repoRevisionable); ok && !phparray.LooseEqual(rev.LoadedRevisionID(), revisionID) {
		return rs.LoadRevision(ctx, revisionID)
	}
	return e, nil
}
