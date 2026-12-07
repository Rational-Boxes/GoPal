package entity

import (
	"context"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// EntityConfigManager is the part of Drupal\Core\Config\ConfigManager (config.manager) that
// works on config entities: getConfigEntitiesToChangeOnDependencyRemoval() with
// callOnDependencyRemoval() and findConfigEntityDependenciesAsEntities(). core/config cannot
// load entities (it is below core/entity), so this half lives here, on top of a
// *config.ConfigManager whose EntityTypes is this manager's entity types.
type EntityConfigManager struct {
	*config.ConfigManager
	entityTypeManager coreentity.EntityTypeManagerInterface
}

// NewEntityConfigManager is the config.manager service over m and the entity type manager.
func NewEntityConfigManager(m *config.ConfigManager, entityTypeManager coreentity.EntityTypeManagerInterface) *EntityConfigManager {
	return &EntityConfigManager{ConfigManager: m, entityTypeManager: entityTypeManager}
}

// EntityTypeManager is the entity type manager (getEntityTypeManager()).
func (m *EntityConfigManager) EntityTypeManager() coreentity.EntityTypeManagerInterface {
	return m.entityTypeManager
}

var _ ConfigManagerInterface = (*EntityConfigManager)(nil)

// ConfigEntitiesToChangeOnDependencyRemoval is getConfigEntitiesToChangeOnDependencyRemoval():
// the dependents of names (of the dependency type typ) that fix themselves in
// onDependencyRemoval() (update) and those that must be deleted, least dependent first.
//
// adapt: PHP clones each dependent on a dry run; Gopal has no generic entity clone yet, so
// a dry run hands the dependents themselves to onDependencyRemoval(). Every caller so far
// (ConfigEntityBase::preDelete()) is not a dry run.
func (m *EntityConfigManager) ConfigEntitiesToChangeOnDependencyRemoval(ctx context.Context, typ string, names []string, dryRun bool) (update, del []ConfigEntityInterface, err error) {
	dm, err := m.ConfigDependencyManager(ctx)
	if err != nil {
		return nil, nil, err
	}
	original, err := m.dependentsAsEntities(ctx, typ, names, dm)
	if err != nil {
		return nil, nil, err
	}
	current := original
	toProcess := slices.Clone(original)
	var affected []string
	for len(toProcess) > 0 {
		dependent := toProcess[len(toProcess)-1]
		toProcess = toProcess[:len(toProcess)-1]
		fixed := false
		changed, err := m.callOnDependencyRemoval(ctx, dependent, current, typ, names)
		if err != nil {
			return nil, nil, err
		}
		if changed {
			if _, err := dependent.CalculateDependencies(ctx); err != nil {
				return nil, nil, err
			}
			dm.UpdateData(dependent.ConfigDependencyName(), dependent.Dependencies())
			if current, err = m.dependentsAsEntities(ctx, typ, names, dm); err != nil {
				return nil, nil, err
			}
			toProcess = toProcess[:0]
			for _, c := range current {
				if !slices.Contains(affected, c.UUID()) {
					toProcess = append(toProcess, c)
				}
			}
			fixed = true
			for i, c := range toProcess {
				if c.UUID() == dependent.UUID() {
					fixed = false
					toProcess = slices.Delete(toProcess, i, i+1)
					break
				}
			}
			if fixed {
				affected = append(affected, dependent.UUID())
				update = append(update, dependent)
			}
		}
		if !fixed {
			affected = append(affected, dependent.UUID())
			del = append([]ConfigEntityInterface{dependent}, del...)
		}
	}
	return update, del, nil
}

// callOnDependencyRemoval is callOnDependencyRemoval().
func (m *EntityConfigManager) callOnDependencyRemoval(ctx context.Context, e ConfigEntityInterface, dependents []ConfigEntityInterface, typ string, names []string) (bool, error) {
	deps := e.Dependencies()
	if deps == nil || deps.Len() == 0 {
		return false, nil
	}
	affected := phparray.Of("config", phparray.New(), "content", phparray.New(), "module", phparray.New(), "theme", phparray.New())
	if list, ok := deps.Value(typ).(*phparray.Array); ok {
		common := phparray.New()
		for _, v := range list.Values() {
			name := phparray.ScalarString(v)
			if !slices.Contains(names, name) {
				continue
			}
			switch typ {
			case "config":
				ce, err := m.loadConfigEntityByName(ctx, name)
				if err != nil {
					return false, err
				}
				if ce != nil {
					common.Set(name, ce)
				}
			case "content":
				// Content dependencies are not loaded yet (no entity repository here):
				// they are passed by name.
				common.Set(name, name)
			default:
				common.Append(name)
			}
		}
		affected.Set(typ, common)
	}
	if list, ok := deps.Value("config").(*phparray.Array); ok {
		configs := affected.Value("config").(*phparray.Array)
		for _, d := range dependents {
			if slices.ContainsFunc(list.Values(), func(v any) bool { return phparray.ScalarString(v) == d.ConfigDependencyName() }) {
				configs.Set(d.ConfigDependencyName(), d)
			}
		}
	}
	return e.OnDependencyRemoval(ctx, affected)
}

// loadConfigEntityByName is loadConfigEntityByName().
func (m *EntityConfigManager) loadConfigEntityByName(ctx context.Context, name string) (ConfigEntityInterface, error) {
	typeID := m.EntityTypeIDByName(name)
	if typeID == "" {
		return nil, nil
	}
	et, err := m.entityTypeManager.Definition(typeID, true)
	if err != nil {
		return nil, err
	}
	ct, ok := et.(ConfigEntityTypeInterface)
	if !ok {
		return nil, nil
	}
	prefix, err := ct.ConfigPrefix()
	if err != nil {
		return nil, err
	}
	storage, err := m.entityTypeManager.Storage(typeID)
	if err != nil {
		return nil, err
	}
	e, err := storage.Load(ctx, IDFromConfigName(name, prefix))
	if err != nil || e == nil {
		return nil, err
	}
	ce, _ := e.(ConfigEntityInterface)
	return ce, nil
}

// dependentsAsEntities is findConfigEntityDependenciesAsEntities(): the dependents that are
// config entities, loaded, grouped by entity type in the order their types first appear.
func (m *EntityConfigManager) dependentsAsEntities(ctx context.Context, typ string, names []string, dm *config.DependencyManager) ([]ConfigEntityInterface, error) {
	deps, err := m.FindConfigEntityDependencies(ctx, typ, names, dm)
	if err != nil {
		return nil, err
	}
	var order []string
	ids := map[string][]any{}
	for _, d := range deps {
		name := d.ConfigDependencyName()
		typeID := m.EntityTypeIDByName(name)
		if typeID == "" {
			continue
		}
		et, err := m.entityTypeManager.Definition(typeID, false)
		if err != nil || et == nil {
			continue
		}
		ct, ok := et.(ConfigEntityTypeInterface)
		if !ok {
			continue
		}
		prefix, err := ct.ConfigPrefix()
		if err != nil {
			return nil, err
		}
		if _, seen := ids[typeID]; !seen {
			order = append(order, typeID)
		}
		ids[typeID] = append(ids[typeID], IDFromConfigName(name, prefix))
	}
	var out []ConfigEntityInterface
	for _, typeID := range order {
		storage, err := m.entityTypeManager.Storage(typeID)
		if err != nil {
			return nil, err
		}
		loaded, err := storage.LoadMultiple(ctx, ids[typeID])
		if err != nil {
			return nil, err
		}
		for _, e := range loaded {
			if ce, ok := e.(ConfigEntityInterface); ok {
				out = append(out, ce)
			}
		}
	}
	return out, nil
}
