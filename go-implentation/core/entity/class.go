package entity

import (
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Class is a PHP class known to Gopal by name: an entity class or an entity handler class.
type Class struct {
	// Name is the fully qualified PHP class name, without a leading backslash.
	Name string
	// Parent is the parent class name ("" for none).
	Parent string
	// Interfaces are the interfaces the class itself implements (parents' are inherited).
	Interfaces []string
	// Abstract classes cannot be instantiated.
	Abstract bool
	// New creates an entity of an entity class: `new $class($values, $entity_type_id)`.
	New func(values *phparray.Array, entityTypeID string, s *Services) EntityInterface
	// NewContent creates a content entity: `new $class($values, $entity_type_id, $bundle,
	// $translations)`. Content entity classes set it; New is used when it is nil.
	NewContent func(values *phparray.Array, entityTypeID, bundle string, translations []string, s *Services) EntityInterface
	// Static holds the static methods of an entity class; nil methods are inherited.
	Static *StaticMethods
	// Handler creates an instance of a handler class: EntityHandlerInterface::createInstance()
	// or `new $class($entity_type)`.
	Handler func(s *Services, entityType EntityTypeInterface) (any, error)
	// CreateFromEntity is the static createFromEntity() of a typed data class for entities
	// (EntityAdapter), which getTypedData() calls.
	CreateFromEntity func(e EntityInterface) (typeddata.TypedDataInterface, error)
}

// StaticMethods are the static methods of EntityInterface that storages call on the entity
// class.
type StaticMethods struct {
	PreCreate  func(storage StorageInterface, values *phparray.Array) error
	PreDelete  func(storage StorageInterface, entities []EntityInterface) error
	PostDelete func(storage StorageInterface, entities []EntityInterface) error
	PostLoad   func(storage StorageInterface, entities []EntityInterface) error
}

var (
	classMu sync.RWMutex
	classes = map[string]*Class{}
)

func normalizeClass(name string) string { return strings.TrimPrefix(name, `\`) }

// RegisterClass records a class. Registering a name again replaces it.
func RegisterClass(c Class) {
	c.Name = normalizeClass(c.Name)
	c.Parent = normalizeClass(c.Parent)
	for i, n := range c.Interfaces {
		c.Interfaces[i] = normalizeClass(n)
	}
	classMu.Lock()
	defer classMu.Unlock()
	classes[c.Name] = &c
}

// LookupClass returns a registered class, or nil.
func LookupClass(name string) *Class {
	classMu.RLock()
	defer classMu.RUnlock()
	return classes[normalizeClass(name)]
}

// ClassExists is class_exists() (interfaces are registered as abstract classes too, so
// interface_exists() is the same lookup).
func ClassExists(name string) bool { return LookupClass(name) != nil }

// ancestry returns the class, its parents and every interface they implement.
func ancestry(name string) map[string]bool {
	seen := map[string]bool{}
	var walk func(n string)
	walk = func(n string) {
		n = normalizeClass(n)
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		if c := LookupClass(n); c != nil {
			walk(c.Parent)
			for _, i := range c.Interfaces {
				walk(i)
			}
		}
	}
	walk(name)
	return seen
}

// IsA is is_a($class, $parent, TRUE): the class is the parent, or extends or implements it.
// An unknown class is not anything.
func IsA(class, parent string) bool {
	if LookupClass(class) == nil {
		return false
	}
	return ancestry(class)[normalizeClass(parent)]
}

// IsSubclassOf is is_subclass_of($class, $parent): like IsA, but not the class itself.
func IsSubclassOf(class, parent string) bool {
	if normalizeClass(class) == normalizeClass(parent) {
		return false
	}
	return IsA(class, parent)
}

// staticMethods resolves the static methods of a class, inheriting nil ones from parents.
func staticMethods(class string) StaticMethods {
	var m StaticMethods
	for n := normalizeClass(class); n != ""; {
		c := LookupClass(n)
		if c == nil {
			break
		}
		if s := c.Static; s != nil {
			if m.PreCreate == nil {
				m.PreCreate = s.PreCreate
			}
			if m.PreDelete == nil {
				m.PreDelete = s.PreDelete
			}
			if m.PostDelete == nil {
				m.PostDelete = s.PostDelete
			}
			if m.PostLoad == nil {
				m.PostLoad = s.PostLoad
			}
		}
		n = c.Parent
	}
	return m
}

// Static returns the static methods of an entity class, with EntityBase's defaults for
// methods no class in its hierarchy defines.
func Static(class string) StaticMethods {
	m := staticMethods(class)
	if m.PreCreate == nil {
		m.PreCreate = func(StorageInterface, *phparray.Array) error { return nil }
	}
	if m.PreDelete == nil {
		m.PreDelete = func(StorageInterface, []EntityInterface) error { return nil }
	}
	if m.PostDelete == nil {
		m.PostDelete = BasePostDelete
	}
	if m.PostLoad == nil {
		m.PostLoad = func(StorageInterface, []EntityInterface) error { return nil }
	}
	return m
}

// constructor resolves the Go constructor of a class, inheriting from parents.
func constructor(class string) func(*phparray.Array, string, *Services) EntityInterface {
	for n := normalizeClass(class); n != ""; {
		c := LookupClass(n)
		if c == nil {
			return nil
		}
		if c.New != nil {
			return c.New
		}
		n = c.Parent
	}
	return nil
}

// handlerFactory resolves the Go handler constructor of a class, inheriting from parents.
func handlerFactory(class string) func(*Services, EntityTypeInterface) (any, error) {
	for n := normalizeClass(class); n != ""; {
		c := LookupClass(n)
		if c == nil {
			return nil
		}
		if c.Handler != nil {
			return c.Handler
		}
		n = c.Parent
	}
	return nil
}

// contentConstructor resolves the content constructor of a class, inheriting from parents.
func contentConstructor(class string) func(*phparray.Array, string, string, []string, *Services) EntityInterface {
	for n := normalizeClass(class); n != ""; {
		c := LookupClass(n)
		if c == nil {
			return nil
		}
		if c.NewContent != nil {
			return c.NewContent
		}
		if c.New != nil {
			return nil
		}
		n = c.Parent
	}
	return nil
}
