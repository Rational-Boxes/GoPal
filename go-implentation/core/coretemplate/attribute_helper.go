package coretemplate

import (
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ErrInvalidArgument is PHP's \InvalidArgumentException.
var ErrInvalidArgument = errors.New("invalid argument")

var errInvalidCollection = &argumentError{"Invalid collection argument"}

type argumentError struct{ msg string }

func (e *argumentError) Error() string        { return e.msg }
func (e *argumentError) Is(target error) bool { return target == ErrInvalidArgument }

// AttributeExists is AttributeHelper::attributeExists(): whether collection, an *Attribute or a
// *phparray.Array, has the attribute name.
func AttributeExists(name any, collection any) (bool, error) {
	switch c := collection.(type) {
	case *Attribute:
		return c.HasAttribute(name), nil
	case *phparray.Array:
		return c.Has(name), nil
	}
	return false, errInvalidCollection
}

// MergeCollections is AttributeHelper::mergeCollections(): b merged deeply into a, where each is
// an *Attribute or a *phparray.Array. The result has a's type; when a is an *Attribute it is a,
// changed.
func MergeCollections(a, b any) (any, error) {
	if !isCollection(a) || !isCollection(b) {
		return nil, errInvalidCollection
	}
	aa, aIsArray := a.(*phparray.Array)
	if ba, ok := b.(*phparray.Array); aIsArray && ok {
		return utility.MergeDeep(aa, ba), nil
	}
	mergeA, ok := a.(*Attribute)
	if !ok {
		mergeA = NewAttribute(aa)
	}
	mergeB, ok := b.(*Attribute)
	if !ok {
		mergeB = NewAttribute(b.(*phparray.Array))
	}
	mergeA.Merge(mergeB)
	if aIsArray {
		return mergeA.ToArray(), nil
	}
	return mergeA, nil
}

func isCollection(v any) bool {
	switch v.(type) {
	case *Attribute, *phparray.Array:
		return true
	}
	return false
}
