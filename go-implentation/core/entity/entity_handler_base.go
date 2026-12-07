package entity

import "github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"

// EntityHandlerBase is Drupal\Core\Entity\EntityHandlerBase: embed it in a handler to get
// setModuleHandler() and the string translation trait. PHP's fallback to
// \Drupal::moduleHandler() has no Go counterpart: an unset module handler is nil.
type EntityHandlerBase struct {
	stringtranslation.StringTranslationTrait
	moduleHandler ModuleHandler
}

// ModuleHandler is moduleHandler().
func (h *EntityHandlerBase) ModuleHandler() ModuleHandler { return h.moduleHandler }

// SetModuleHandler is setModuleHandler().
func (h *EntityHandlerBase) SetModuleHandler(m ModuleHandler) { h.moduleHandler = m }

// ModuleHandlerSetter is a handler with setModuleHandler() (method_exists() in
// EntityTypeManager::createHandlerInstance()).
type ModuleHandlerSetter interface {
	SetModuleHandler(m ModuleHandler)
}

// StringTranslationSetter is a handler with setStringTranslation().
type StringTranslationSetter interface {
	SetStringTranslation(t stringtranslation.Translation)
}
