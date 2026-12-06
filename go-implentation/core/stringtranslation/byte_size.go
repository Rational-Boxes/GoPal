package stringtranslation

import (
	"math"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ByteSize is ByteSizeMarkup::create(): a size in bytes as translatable markup, "@count
// bytes" below a kilobyte, otherwise "@size KB" up to "@size YB" (two decimals). langcode
// "" is NULL (the current language). The result is a *TranslatableMarkup or, for bytes, a
// *PluralTranslatableMarkup.
func ByteSize(size float64, langcode string, t Translation) render.Markup {
	opts := Options{"langcode": nil}
	if langcode != "" {
		opts["langcode"] = langcode
	}
	abs := math.Abs(size)
	if abs < utility.Kilobyte {
		return NewPluralTranslatableMarkup(size, "1 byte", "@count bytes", render.Args{}, opts, t)
	}
	sign := abs / size
	var unit string
	var rounded float64
	for _, unit = range []string{"KB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"} {
		abs /= utility.Kilobyte
		rounded = utility.RoundPHP(abs, 2)
		if rounded < utility.Kilobyte {
			break
		}
	}
	// The match() keeps each source string literal for string extraction.
	args := render.Args{"@size": rounded * sign}
	switch unit {
	case "KB":
		return NewTranslatableMarkup("@size KB", args, opts, t)
	case "MB":
		return NewTranslatableMarkup("@size MB", args, opts, t)
	case "GB":
		return NewTranslatableMarkup("@size GB", args, opts, t)
	case "TB":
		return NewTranslatableMarkup("@size TB", args, opts, t)
	case "PB":
		return NewTranslatableMarkup("@size PB", args, opts, t)
	case "EB":
		return NewTranslatableMarkup("@size EB", args, opts, t)
	case "ZB":
		return NewTranslatableMarkup("@size ZB", args, opts, t)
	}
	return NewTranslatableMarkup("@size YB", args, opts, t)
}
