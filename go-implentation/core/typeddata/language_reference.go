package typeddata

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
)

// standardLanguageCodes are the keys of LanguageManager::getStandardLanguageList() in
// Drupal 11.4.14, in order (read from the reference site; Gopal's language package has no
// standard language list yet).
const standardLanguageCodes = "af am ar ast az be bg bn bo br bs ca cs cy da de dz el en en-gb en-x-simple eo es et eu fa fi fil fo fr fy ga gd gl gsw-berne gu haw he hi hr ht hu hy id is it ja jv ka kk km kn ko ku ky lo lt lv mg mk ml mn mr ms mt my ne nl nb nn oc or os pa pl prs ps pt pt-pt pt-br rhg rm-rumgr ro ru rw sco se si sk sl sq sr sv sw ta ta-lk te th tr tyv ug uk ur vi xx-lolspeak zh-hans zh-hant"

// AllValidLangcodes is LanguageReference::getAllValidLangcodes(): the standard language
// codes, the site's locked, configurable and site default languages, and the special
// language codes. adapt: without a language manager that lists languages, the languages of
// a site without the language module (en, site_default, und, zxx) are used.
func AllValidLangcodes() *phparray.Array {
	codes := strings.Fields(standardLanguageCodes)
	codes = append(codes, "en", language.LangcodeSiteDefault, language.LangcodeNotSpecified, language.LangcodeNotApplicable,
		language.LangcodeNotApplicable, language.LangcodeSiteDefault, language.LangcodeDefault, language.LangcodeSystem, language.LangcodeNotSpecified)
	out := phparray.New()
	seen := map[string]bool{}
	for i, c := range codes {
		if !seen[c] {
			seen[c] = true
			out.Set(int64(i), c)
		}
	}
	return out
}

func init() {
	validation.RegisterStaticCallable(ClassLanguageReference, "getAllValidLangcodes",
		validation.ChoicesCallback(func() (*phparray.Array, error) { return AllValidLangcodes(), nil }))
}
