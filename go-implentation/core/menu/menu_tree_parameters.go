package menu

import (
	"errors"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// MenuTreeParameters is Drupal\Core\Menu\MenuTreeParameters: which part of a menu tree to
// load. MinDepth and MaxDepth are nil when not set (PHP's NULL).
type MenuTreeParameters struct {
	// Root is the plugin ID of the root link ("" for the menu's own root).
	Root string
	// MinDepth and MaxDepth are relative to the root.
	MinDepth, MaxDepth *int64
	// ExpandedParents are the IDs of the links whose children are loaded (all when empty).
	ExpandedParents []string
	// ActiveTrail are the IDs of the links in the active trail.
	ActiveTrail []string
	// Conditions are definition field conditions: a value, or a two-element list of the
	// value and an operator.
	Conditions *phparray.Array
}

// NewMenuTreeParameters is `new MenuTreeParameters()`.
func NewMenuTreeParameters() *MenuTreeParameters {
	return &MenuTreeParameters{ExpandedParents: []string{}, ActiveTrail: []string{}, Conditions: phparray.New()}
}

// SetRoot is setRoot(): (string) $root.
func (p *MenuTreeParameters) SetRoot(root any) *MenuTreeParameters {
	p.Root = stringValue(root)
	return p
}

// SetMinDepth is setMinDepth(): at least 1.
func (p *MenuTreeParameters) SetMinDepth(minDepth any) *MenuTreeParameters {
	d := max(1, phparray.ToInt(minDepth))
	p.MinDepth = &d
	return p
}

// SetMaxDepth is setMaxDepth(); nil unsets it.
func (p *MenuTreeParameters) SetMaxDepth(maxDepth any) *MenuTreeParameters {
	if maxDepth == nil {
		p.MaxDepth = nil
		return p
	}
	d := phparray.ToInt(maxDepth)
	p.MaxDepth = &d
	return p
}

// AddExpandedParents is addExpandedParents(): array_unique(array_merge(...)).
func (p *MenuTreeParameters) AddExpandedParents(parents []string) *MenuTreeParameters {
	seen := map[string]bool{}
	var out []string
	for _, id := range append(append([]string{}, p.ExpandedParents...), parents...) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if out == nil {
		out = []string{}
	}
	p.ExpandedParents = out
	return p
}

// SetActiveTrail is setActiveTrail().
func (p *MenuTreeParameters) SetActiveTrail(activeTrail []string) *MenuTreeParameters {
	p.ActiveTrail = append([]string{}, activeTrail...)
	return p
}

// AddCondition is addCondition(); an empty operator stores the value alone.
func (p *MenuTreeParameters) AddCondition(definitionField string, value any, operator string) *MenuTreeParameters {
	if p.Conditions == nil {
		p.Conditions = phparray.New()
	}
	if operator == "" {
		p.Conditions.Set(definitionField, value)
	} else {
		p.Conditions.Set(definitionField, phparray.List(value, operator))
	}
	return p
}

// OnlyEnabledLinks is onlyEnabledLinks().
func (p *MenuTreeParameters) OnlyEnabledLinks() *MenuTreeParameters {
	return p.AddCondition("enabled", int64(1), "")
}

// SetTopLevelOnly is setTopLevelOnly().
func (p *MenuTreeParameters) SetTopLevelOnly() *MenuTreeParameters { return p.SetMaxDepth(int64(1)) }

// ExcludeRoot is excludeRoot().
func (p *MenuTreeParameters) ExcludeRoot() *MenuTreeParameters { return p.SetMinDepth(int64(1)) }

// Clone is `clone $parameters`.
func (p *MenuTreeParameters) Clone() *MenuTreeParameters {
	c := *p
	if p.MinDepth != nil {
		d := *p.MinDepth
		c.MinDepth = &d
	}
	if p.MaxDepth != nil {
		d := *p.MaxDepth
		c.MaxDepth = &d
	}
	c.ExpandedParents = append([]string{}, p.ExpandedParents...)
	c.ActiveTrail = append([]string{}, p.ActiveTrail...)
	if p.Conditions != nil {
		c.Conditions = p.Conditions.Copy()
	}
	return &c
}

// normalize is the type consistency part of __serialize(): empty active trail entries are
// dropped, expanded parents sorted and conditions sorted by value (asort()).
func (p *MenuTreeParameters) normalize() {
	var trail []string
	for _, id := range p.ActiveTrail {
		if id != "" && id != "0" {
			trail = append(trail, id)
		}
	}
	if trail == nil {
		trail = []string{}
	}
	p.ActiveTrail = trail
	sort.SliceStable(p.ExpandedParents, func(i, j int) bool {
		return phparray.Compare(p.ExpandedParents[i], p.ExpandedParents[j]) < 0
	})
	if p.Conditions == nil {
		p.Conditions = phparray.New()
	}
	p.Conditions = asort(p.Conditions)
}

// MarshalPHPObject is __serialize(), which also normalizes the parameters, as PHP does.
func (p *MenuTreeParameters) MarshalPHPObject() (*serialization.PHPObject, error) {
	p.normalize()
	var minDepth, maxDepth any
	if p.MinDepth != nil {
		minDepth = *p.MinDepth
	}
	if p.MaxDepth != nil {
		maxDepth = *p.MaxDepth
	}
	return &serialization.PHPObject{Class: `Drupal\Core\Menu\MenuTreeParameters`, Properties: phparray.Of(
		"root", p.Root,
		"minDepth", minDepth,
		"maxDepth", maxDepth,
		"expandedParents", stringList(p.ExpandedParents),
		"activeTrail", stringList(p.ActiveTrail),
		"conditions", toPHP(p.Conditions),
	)}, nil
}

// Serialize is serialize($parameters).
func (p *MenuTreeParameters) Serialize() (string, error) {
	return serialization.PHPSerialize(p)
}

// UnserializeMenuTreeParameters is unserialize() of serialized parameters (__unserialize()).
func UnserializeMenuTreeParameters(s string) (*MenuTreeParameters, error) {
	v, err := serialization.PHPUnserialize(s)
	if err != nil {
		return nil, err
	}
	o, ok := v.(*serialization.PHPObject)
	if !ok {
		return nil, errNotParameters
	}
	p := NewMenuTreeParameters()
	props := o.Properties
	p.Root = stringValue(props.Value("root"))
	if v, ok := props.Get("minDepth"); ok && v != nil {
		d := phparray.ToInt(v)
		p.MinDepth = &d
	}
	if v, ok := props.Get("maxDepth"); ok && v != nil {
		d := phparray.ToInt(v)
		p.MaxDepth = &d
	}
	p.ExpandedParents = stringsOf(props.Value("expandedParents"))
	p.ActiveTrail = stringsOf(props.Value("activeTrail"))
	if c, ok := props.Value("conditions").(*phparray.Array); ok {
		p.Conditions = c
	}
	return p, nil
}

var errNotParameters = errors.New("menu: the serialized value is not a MenuTreeParameters object")

func stringList(ids []string) *phparray.Array {
	out := phparray.New()
	for _, id := range ids {
		out.Append(id)
	}
	return out
}

func stringsOf(v any) []string {
	out := []string{}
	if a, ok := v.(*phparray.Array); ok {
		for _, x := range a.Values() {
			out = append(out, stringValue(x))
		}
	}
	return out
}

// asort is asort() on a copy: values sorted with PHP 8's comparison, keys kept.
func asort(a *phparray.Array) *phparray.Array {
	keys := a.Keys()
	sort.SliceStable(keys, func(i, j int) bool {
		return phparray.Compare(a.Value(keys[i]), a.Value(keys[j])) < 0
	})
	out := phparray.New()
	for _, k := range keys {
		out.Set(k, a.Value(k))
	}
	return out
}
