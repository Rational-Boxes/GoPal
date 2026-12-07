// Package display holds Drupal\Core\Entity\EntityDisplayBase and EntityDisplayModeBase
// (Drupal 11.4.14) and the Drupal\Core\Entity\Display interfaces. Those classes live in
// Drupal\Core\Entity but extend ConfigEntityBase; Go's core/config/entity imports
// core/entity, so they cannot live there.
//
// Ported so far: the display mode base completely except its URL and field-manager cache
// clearing, and the parts of EntityDisplayBase that do not need the Field API (accessors,
// id(), set(), components, createCopy(), preSave() ordering). The constructor's validation
// and init(), field-definition handling, toArray()'s filtering and calculateDependencies()
// wait for core/field.
package display

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// Class names.
const (
	ClassEntityDisplayBase     = `Drupal\Core\Entity\EntityDisplayBase`
	ClassEntityDisplayModeBase = `Drupal\Core\Entity\EntityDisplayModeBase`
)

func init() {
	coreentity.RegisterClass(coreentity.Class{Name: ClassEntityDisplayBase, Parent: cfgentity.ClassConfigEntityBase, Abstract: true})
	coreentity.RegisterClass(coreentity.Class{Name: ClassEntityDisplayModeBase, Parent: cfgentity.ClassConfigEntityBase, Abstract: true})
}

// CustomMode is EntityDisplayBase::CUSTOM_MODE.
const CustomMode = "_custom"

// EntityDisplayModeBase is Drupal\Core\Entity\EntityDisplayModeBase.
type EntityDisplayModeBase struct {
	cfgentity.ConfigEntityBase
}

// DisplayModeDefaults are EntityDisplayModeBase's declared property defaults.
func DisplayModeDefaults() *phparray.Array {
	return phparray.Of("status", true, "cache", true)
}

// NewEntityDisplayModeBase creates an EntityDisplayModeBase (PHP instantiates a subclass;
// a Go subclass embeds the struct and calls InitConfig with DisplayModeDefaults()).
func NewEntityDisplayModeBase(values *phparray.Array, entityTypeID string, s *coreentity.Services) *EntityDisplayModeBase {
	e := &EntityDisplayModeBase{}
	e.InitConfig(e, DisplayModeDefaults(), values, entityTypeID, s)
	return e
}

// TargetType is getTargetType().
func (e *EntityDisplayModeBase) TargetType() string {
	return coreentity.ToString(e.Property("targetEntityType"))
}

// SetTargetType is setTargetType().
func (e *EntityDisplayModeBase) SetTargetType(targetEntityType string) *EntityDisplayModeBase {
	e.SetProperty("targetEntityType", targetEntityType)
	return e
}

// Description is getDescription().
func (e *EntityDisplayModeBase) Description() string {
	return coreentity.ToString(e.Property("description"))
}

// CalculateDependencies is calculateDependencies(): the target entity type's provider is a
// module dependency.
func (e *EntityDisplayModeBase) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	if _, err := e.ConfigEntityBase.CalculateDependencies(ctx); err != nil {
		return nil, err
	}
	m := e.Services().EntityTypeManager
	if m == nil {
		return nil, coreentity.Errorf(coreentity.ErrLogic, "no entity type manager")
	}
	target, err := m.Definition(e.TargetType(), true)
	if err != nil {
		return nil, err
	}
	e.AddDependency("module", target.Provider())
	return e.ConfigThis(), nil
}

// TargetTyper is implemented by display modes.
type TargetTyper interface{ TargetType() string }

// SortDisplayModes is EntityDisplayModeBase::sort(): by target entity type, then as
// ConfigEntityBase::sort().
func SortDisplayModes(a, b cfgentity.ConfigEntityInterface) int {
	var at, bt string
	if x, ok := a.(TargetTyper); ok {
		at = x.TargetType()
	}
	if x, ok := b.(TargetTyper); ok {
		bt = x.TargetType()
	}
	if o := phparray.NatCompare(at, bt, true); o != 0 {
		return o
	}
	return cfgentity.Sort(a, b)
}

// EntityDisplayBase is Drupal\Core\Entity\EntityDisplayBase (see the package comment for
// what is ported).
type EntityDisplayBase struct {
	cfgentity.ConfigEntityBase
}

// DisplayDefaults are EntityDisplayBase's declared property defaults.
func DisplayDefaults() *phparray.Array {
	return phparray.Of("mode", CustomMode, "status", nil, "content", phparray.New(),
		"hidden", phparray.New(), "plugins", phparray.New(), "initialized", false)
}

// InitWithoutConstructor sets up a display as PHP's disableOriginalConstructor() mocks
// leave it: property defaults only.
func (d *EntityDisplayBase) InitWithoutConstructor(this cfgentity.ConfigEntityInterface, entityTypeID string, s *coreentity.Services) {
	d.ConfigEntityBase.InitWithoutConstructor(this, DisplayDefaults(), entityTypeID, s)
}

// TargetEntityTypeID is getTargetEntityTypeId().
func (d *EntityDisplayBase) TargetEntityTypeID() string {
	return coreentity.ToString(d.Property("targetEntityType"))
}

// Mode is getMode().
func (d *EntityDisplayBase) Mode() string { return coreentity.ToString(d.ConfigThis().Get("mode")) }

// OriginalMode is getOriginalMode().
func (d *EntityDisplayBase) OriginalMode() string {
	return coreentity.ToString(d.ConfigThis().Get("originalMode"))
}

// TargetBundle is getTargetBundle().
func (d *EntityDisplayBase) TargetBundle() string { return coreentity.ToString(d.Property("bundle")) }

// SetTargetBundle is setTargetBundle().
func (d *EntityDisplayBase) SetTargetBundle(bundle string) (cfgentity.ConfigEntityInterface, error) {
	if _, err := d.ConfigThis().Set("bundle", bundle); err != nil {
		return nil, err
	}
	return d.ConfigThis(), nil
}

// ID is id(): "{targetEntityType}.{bundle}.{mode}".
func (d *EntityDisplayBase) ID() any {
	return coreentity.ToString(d.Property("targetEntityType")) + "." + coreentity.ToString(d.Property("bundle")) + "." + coreentity.ToString(d.Property("mode"))
}

// Set is set(): setting the ID of a new display sets its target, bundle and mode.
func (d *EntityDisplayBase) Set(property string, value any) (cfgentity.ConfigEntityInterface, error) {
	if d.ConfigThis().IsNew() {
		if et := d.ConfigThis().EntityType(); et != nil && property == et.Key("id") {
			v := coreentity.ToString(value)
			if strings.Count(v, ".") != 2 {
				return nil, coreentity.Errorf(coreentity.ErrInvalidArgument, "'%s' is not a valid entity display ID.", v)
			}
			parts := strings.Split(v, ".")
			d.SetProperty("targetEntityType", parts[0])
			d.SetProperty("bundle", parts[1])
			d.SetProperty("mode", parts[2])
		}
	}
	if _, err := d.ConfigEntityBase.Set(property, value); err != nil {
		return nil, err
	}
	return d.ConfigThis(), nil
}

func (d *EntityDisplayBase) arr(name string) *phparray.Array {
	a, ok := d.Property(name).(*phparray.Array)
	if !ok || a == nil {
		a = phparray.New()
		d.SetProperty(name, a)
	}
	return a
}

// Components is getComponents().
func (d *EntityDisplayBase) Components() *phparray.Array { return d.arr("content") }

// Component is getComponent().
func (d *EntityDisplayBase) Component(name string) *phparray.Array {
	c, _ := d.arr("content").Value(name).(*phparray.Array)
	return c
}

// RemoveComponent is removeComponent().
func (d *EntityDisplayBase) RemoveComponent(name string) *EntityDisplayBase {
	d.arr("hidden").Set(name, true)
	d.arr("content").Delete(name)
	d.arr("plugins").Delete(name)
	return d
}

// HighestWeight is getHighestWeight(): nil when there are no weights.
func (d *EntityDisplayBase) HighestWeight(ctx context.Context) (any, error) {
	var weights []any
	for _, o := range d.arr("content").Values() {
		if opts, ok := o.(*phparray.Array); ok {
			if w := opts.Value("weight"); w != nil {
				weights = append(weights, w)
			}
		}
	}
	if mh := d.Services().ModuleHandler; mh != nil {
		more, err := mh.InvokeAll(ctx, "field_info_max_weight", d.TargetEntityTypeID(), d.TargetBundle(), d.Property("displayContext"), d.Property("mode"))
		if err != nil {
			return nil, err
		}
		weights = append(weights, more.Values()...)
	}
	if len(weights) == 0 {
		return nil, nil
	}
	max := weights[0]
	for _, w := range weights[1:] {
		if phparray.Compare(w, max) > 0 {
			max = w
		}
	}
	return max, nil
}

// SetComponent is setComponent() for components without a field definition (field
// definitions and the plugin manager's prepareConfiguration() wait for core/field).
func (d *EntityDisplayBase) SetComponent(ctx context.Context, name string, options *phparray.Array) (*EntityDisplayBase, error) {
	if options == nil {
		options = phparray.New()
	} else {
		options = options.Copy()
	}
	if options.Value("weight") == nil {
		max, err := d.HighestWeight(ctx)
		if err != nil {
			return nil, err
		}
		if max != nil {
			options.Set("weight", phparray.ToInt(max)+1)
		} else {
			options.Set("weight", int64(0))
		}
	}
	for _, k := range []string{"settings", "third_party_settings"} {
		if !options.Has(k) {
			options.Set(k, phparray.New())
		}
	}
	d.arr("content").Set(name, options)
	d.arr("hidden").Delete(name)
	d.arr("plugins").Delete(name)
	return d, nil
}

// CreateCopy is createCopy().
func (d *EntityDisplayBase) CreateCopy(ctx context.Context, mode string) (coreentity.EntityInterface, error) {
	dup, err := d.ConfigThis().CreateDuplicate(ctx)
	if err != nil {
		return nil, err
	}
	dup.EntityBase().SetProperty("mode", mode)
	dup.EntityBase().SetProperty("originalMode", mode)
	return dup, nil
}
