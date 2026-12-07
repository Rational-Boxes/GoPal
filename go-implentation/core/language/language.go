// Package language is Drupal\Core\Language (Drupal 11.4.14): the language value object and
// the language manager interface. Only what the ported entity code needs exists so far; the
// language manager itself (negotiation, the standard language list) is still to come.
package language

// LanguageInterface constants.
const (
	LangcodeSystem        = "system"
	LangcodeNotSpecified  = "und"
	LangcodeNotApplicable = "zxx"
	LangcodeDefault       = "x-default"
	LangcodeSiteDefault   = "site_default"
	ValidLangcodeRegex    = `[a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*`

	StateConfigurable = 1
	StateLocked       = 2
	StateAll          = 3
	StateSiteDefault  = 4

	TypeContent   = "language_content"
	TypeInterface = "language_interface"
	TypeURL       = "language_url"

	DirectionLTR = "ltr"
	DirectionRTL = "rtl"
)

// Language is Drupal\Core\Language\Language.
type Language struct {
	name      string
	id        string
	direction string
	weight    int
	locked    bool
}

// Values are the constructor values of a Language; a zero field keeps the default.
type Values struct {
	ID        string
	Name      string
	Direction string
	Weight    int
	Locked    bool
}

// New is `new Language($values)`. PHP fills a missing name and direction from
// LanguageManager::getStandardLanguageList(), which is not ported yet: the name stays empty.
func New(v Values) *Language {
	l := &Language{id: v.ID, name: v.Name, direction: v.Direction, weight: v.Weight, locked: v.Locked}
	if l.direction == "" {
		l.direction = DirectionLTR
	}
	return l
}

// ID is getId().
func (l *Language) ID() string { return l.id }

// Name is getName().
func (l *Language) Name() string { return l.name }

// Direction is getDirection().
func (l *Language) Direction() string { return l.direction }

// Weight is getWeight().
func (l *Language) Weight() int { return l.weight }

// IsLocked is isLocked().
func (l *Language) IsLocked() bool { return l.locked }

// ManagerInterface is the part of LanguageManagerInterface ported code uses.
type ManagerInterface interface {
	// Language is getLanguage(): nil when the language is unknown.
	Language(langcode string) *Language
	// CurrentLanguage is getCurrentLanguage($type).
	CurrentLanguage(typ string) *Language
	// DefaultLanguage is getDefaultLanguage().
	DefaultLanguage() *Language
	// IsMultilingual is isMultilingual().
	IsMultilingual() bool
}
