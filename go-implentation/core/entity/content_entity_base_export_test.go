package entity

import "github.com/Rational-Boxes/GoPal/go-implentation/core/field"

// InitUnconstructed prepares c as PHP's disableOriginalConstructor() leaves a mock: no
// constructor ran, only the outermost value is known.
func (c *ContentEntityBase) InitUnconstructed(this ContentEntityInterface) {
	c.Base.this = this
	c.cthis = this
	c.fields = map[string]map[string]field.FieldItemListInterface{}
	c.translations = map[string]*translationData{}
	c.entityKeys = map[string]any{}
	c.translatableEntityKeys = map[string]map[string]any{}
}

// PokeActiveLangcode sets the protected $activeLangcode (ReflectionProperty in PHP).
func (c *ContentEntityBase) PokeActiveLangcode(langcode string) { c.activeLangcode = langcode }

// PokeFields sets the protected $fields (ReflectionProperty in PHP).
func (c *ContentEntityBase) PokeFields(fields map[string]map[string]field.FieldItemListInterface) {
	c.fields = fields
}
