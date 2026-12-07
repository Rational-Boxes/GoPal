package entity

import (
	"context"
	"errors"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// ErrAmbiguousBundleClass is Exception\AmbiguousBundleClassException.
var ErrAmbiguousBundleClass = errors.New("ambiguous bundle class")

// EntityTypeRepository is Drupal\Core\Entity\EntityTypeRepository.
type EntityTypeRepository struct {
	stringtranslation.StringTranslationTrait

	entityTypeManager      EntityTypeManagerInterface
	entityTypeBundleInfo   EntityTypeBundleInfoInterface
	classNameEntityTypeMap map[string]string
}

var _ EntityTypeRepositoryInterface = (*EntityTypeRepository)(nil)

// NewEntityTypeRepository is `new EntityTypeRepository($entity_type_manager,
// $entity_type_bundle_info)`.
func NewEntityTypeRepository(m EntityTypeManagerInterface, bundleInfo EntityTypeBundleInfoInterface) *EntityTypeRepository {
	return &EntityTypeRepository{entityTypeManager: m, entityTypeBundleInfo: bundleInfo, classNameEntityTypeMap: map[string]string{}}
}

// EntityTypeLabels is getEntityTypeLabels().
func (r *EntityTypeRepository) EntityTypeLabels(group bool) *phparray.Array {
	options := phparray.New()
	for _, def := range r.entityTypeManager.Definitions() {
		if group {
			g := ToString(def.GroupLabel())
			sub, ok := options.Value(g).(*phparray.Array)
			if !ok {
				sub = phparray.New()
				options.Set(g, sub)
			}
			sub.Set(def.ID(), def.Label())
		} else {
			options.Set(def.ID(), def.Label())
		}
	}
	if !group {
		return options
	}
	for _, k := range options.Keys() {
		sub := options.Value(k).(*phparray.Array)
		// array_multisort($group_options, SORT_ASC, SORT_NATURAL): the labels sorted
		// naturally (case-sensitive), string keys kept with their values.
		keys := sub.Keys()
		sort.SliceStable(keys, func(i, j int) bool {
			return phparray.NatCompare(ToString(sub.Value(keys[i])), ToString(sub.Value(keys[j])), false) < 0
		})
		sorted := phparray.New()
		for _, kk := range keys {
			sorted.Set(kk, sub.Value(kk))
		}
		options.Set(k, sorted)
	}
	content := r.T("Content", nil, stringtranslation.Options{"context": "Entity type group"}).String()
	out := phparray.Of(content, options.Value(content))
	for k, v := range options.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// EntityTypeFromClass is getEntityTypeFromClass().
//
// The bundle info lookup needs a context, which the interface method (like PHP's) does not
// take: it runs with context.Background().
func (r *EntityTypeRepository) EntityTypeFromClass(className string) (string, error) {
	if id, ok := r.classNameEntityTypeMap[className]; ok {
		return id, nil
	}
	sameClass := 0
	entityTypeID := ""
	for _, et := range r.entityTypeManager.Definitions() {
		match := et.Class() == className
		for _, c := range et.DecoratedClasses() {
			if c == className {
				match = true
			}
		}
		if match {
			entityTypeID = et.ID()
			if sameClass > 0 {
				return "", Errorf(ErrAmbiguousEntityClass, "Multiple entity types found for %s.", className)
			}
			sameClass++
		}
	}
	if entityTypeID == "" && r.entityTypeBundleInfo != nil {
		info, err := r.entityTypeBundleInfo.AllBundleInfo(context.Background())
		if err != nil {
			return "", err
		}
		for typeID, bundles := range info.All() {
			b, ok := bundles.(*phparray.Array)
			if !ok {
				continue
			}
			for _, inf := range b.Values() {
				ia, ok := inf.(*phparray.Array)
				if !ok {
					continue
				}
				if c, ok := ia.Value("class").(string); ok && c == className {
					entityTypeID = phparray.ScalarString(typeID)
					if sameClass > 0 {
						return "", Errorf(ErrAmbiguousBundleClass, "Multiple bundles are using the bundle class %s.", className)
					}
					sameClass++
				}
			}
		}
	}
	if entityTypeID != "" {
		r.classNameEntityTypeMap[className] = entityTypeID
		return entityTypeID, nil
	}
	return "", Errorf(ErrNoCorrespondingEntityClass, "The %s class does not correspond to an entity type.", className)
}

// ClearCachedDefinitions is clearCachedDefinitions().
func (r *EntityTypeRepository) ClearCachedDefinitions() {
	r.classNameEntityTypeMap = map[string]string{}
}
