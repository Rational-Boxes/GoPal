// Package render is Drupal\Core\Render (Drupal 11.4.14): render arrays, the renderer, markup and
// bubbleable metadata.
package render

import "errors"

// ErrInvalidArgument is PHP's \InvalidArgumentException.
var ErrInvalidArgument = errors.New("invalid argument")

// ErrLogic is PHP's \LogicException.
var ErrLogic = errors.New("logic error")

// ErrAssertion is PHP's \AssertionError, raised by the assert() calls Drupal's render code
// makes (with zend.assertions enabled, as in Drupal's tests).
var ErrAssertion = errors.New("AssertionError")
