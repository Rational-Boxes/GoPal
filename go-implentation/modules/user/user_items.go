package user

import (
	"math/rand/v2"
	"strings"
	"unicode"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field/fieldtype"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// typedDataItem is an item of a typed data list.
type typedDataItem = typeddata.TypedDataInterface

// UserNameItem is Drupal\user\UserNameItem, the item class of the name field.
type UserNameItem struct{ fieldtype.StringItem }

// IsEmpty is isEmpty(): the anonymous user's name is the empty string.
func (i *UserNameItem) IsEmpty() bool {
	var value any
	if p, err := i.This().(typeddata.ComplexDataInterface).Get("value"); err == nil && p != nil {
		value = p.Value()
	}
	// Take into account that the name of the anonymous user is an empty string.
	if e, ok := i.Entity().(interface{ IsAnonymous() bool }); ok && e.IsAnonymous() {
		return value == nil
	}
	return value == nil || value == ""
}

// StatusItem is Drupal\user\StatusItem, the item class of the status field.
type StatusItem struct{ fieldtype.BooleanItem }

// TimeZoneItem is Drupal\user\TimeZoneItem, the item class of the timezone field.
type TimeZoneItem struct{ fieldtype.StringItem }

func init() {
	field.RegisterClass(field.Class{Name: ClassUserNameItem, Parent: fieldtype.ClassStringItem,
		GenerateSampleValue: userNameSampleValue})
	typeddata.RegisterClass(typeddata.Class{Name: ClassUserNameItem, Parent: fieldtype.ClassStringItem,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &UserNameItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})
	field.RegisterClass(field.Class{Name: ClassStatusItem, Parent: fieldtype.ClassBooleanItem,
		// Always generate a sample with an enabled status.
		GenerateSampleValue: func(field.FieldDefinitionInterface) (*phparray.Array, error) {
			return phparray.Of("value", int64(1)), nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassStatusItem, Parent: fieldtype.ClassBooleanItem,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &StatusItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})
	field.RegisterClass(field.Class{Name: ClassTimeZoneItem, Parent: fieldtype.ClassStringItem,
		// We need to vary the selected timezones since we're generating a sample.
		//
		// adapt: PHP returns the bare time zone string, which the item list's
		// generateSampleItems() assigns as the item's value; Go returns it as the value
		// property.
		GenerateSampleValue: func(field.FieldDefinitionInterface) (*phparray.Array, error) {
			zones := AllowedTimezones()
			return phparray.Of("value", zones[rand.IntN(len(zones))]), nil
		}})
	typeddata.RegisterClass(typeddata.Class{Name: ClassTimeZoneItem, Parent: fieldtype.ClassStringItem,
		Interfaces: []string{field.InterfaceFieldItem},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			i := &TimeZoneItem{}
			return i, i.InitFieldItem(i, d, n, p)
		}})
}

// userNameSampleValue is UserNameItem::generateSampleValue().
func userNameSampleValue(d field.FieldDefinitionInterface) (*phparray.Array, error) {
	random := &utility.Random{}
	maxLength := int64(UsernameMaxLength)
	if l := phparray.ToInt(d.Setting("max_length")); l < maxLength {
		maxLength = l
	}
	// Generate a list of words, which can be used to generate a string.
	words := strings.Split(random.Sentences(8, false), " ")
	// Begin with a username that is either 2 or 3 words.
	count := 2 + rand.IntN(2)
	// Capitalize the words used in usernames 50% of the time.
	if rand.IntN(2) == 1 {
		for i, w := range words {
			words[i] = ucfirst(w)
		}
	}
	// Username is a single long word 50% of the time. In the case of a single long word,
	// sometimes the generated username may also contain periods in the middle of the
	// username.
	separator := " "
	if rand.IntN(2) == 1 {
		separator = ""
		count = 2 + rand.IntN(7)
		// The username will start with a capital letter 50% of the time.
		if rand.IntN(2) == 1 {
			for i, w := range words {
				words[i] = strings.ToLower(w)
			}
		}
	}
	if count > len(words) {
		count = len(words)
	}
	s := []rune(strings.Join(words[:count], separator))
	if int64(len(s)) > maxLength {
		s = s[:maxLength]
	}
	// Normalize the string to not be longer than the maximum length, and to not end with
	// a space or a period.
	return phparray.Of("value", strings.TrimRight(string(s), " .")), nil
}

func ucfirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// trimSpace is PHP's trim().
func trimSpace(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }
