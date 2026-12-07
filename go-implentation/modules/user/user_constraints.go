package user

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Namespace is the user module's PHP namespace, where its constraint plugins are found.
const Namespace = `Drupal\user`

// CoreValidationNamespace is Drupal\Core\Validation, where UniqueField (the parent of
// UserNameUnique and UserMailUnique) is found.
const CoreValidationNamespace = constraint.Namespace

// The constraint classes.
const (
	ClassUserNameConstraint           = `Drupal\user\Plugin\Validation\Constraint\UserNameConstraint`
	ClassUserNameUnique               = `Drupal\user\Plugin\Validation\Constraint\UserNameUnique`
	ClassUserMailUnique               = `Drupal\user\Plugin\Validation\Constraint\UserMailUnique`
	ClassUserMailRequired             = `Drupal\user\Plugin\Validation\Constraint\UserMailRequired`
	ClassProtectedUserFieldConstraint = `Drupal\user\Plugin\Validation\Constraint\ProtectedUserFieldConstraint`
)

// ServiceCurrentUser is current_user as constraint validators reach it; a validator
// without it takes the request's account (sdk.FromContext).
const ServiceCurrentUser = "current_user"

func construct(promoted ...string) func(*validation.Constraint, *phparray.Array) error {
	return func(c *validation.Constraint, args *phparray.Array) error {
		if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
			return err
		}
		for _, n := range promoted {
			if v, ok := args.Get(n); ok && v != nil {
				c.Set(n, v)
			}
		}
		return nil
	}
}

func init() {
	reg := validation.RegisterConstraintClass
	reg(validation.ConstraintClass{
		Name: ClassUserNameConstraint, Parent: validation.ClassConstraintBase,
		Props: phparray.Of(
			"emptyMessage", "You must enter a username.",
			"spaceBeginMessage", "The username cannot begin with a space.",
			"spaceEndMessage", "The username cannot end with a space.",
			"multipleSpacesMessage", "The username cannot contain multiple spaces in a row.",
			"invalidMessage", "The username contains an invalid character.",
			"tooLongMessage", "The username %name is too long: it must be %max characters or less.",
		),
		Params:         []string{"options", "emptyMessage", "spaceBeginMessage", "spaceEndMessage", "multipleSpacesMessage", "invalidMessage", "tooLongMessage", "groups", "payload"},
		NamedArguments: true,
		Construct:      construct("emptyMessage", "spaceBeginMessage", "spaceEndMessage", "multipleSpacesMessage", "invalidMessage", "tooLongMessage"),
	})
	reg(validation.ConstraintClass{
		Name: ClassUserNameUnique, Parent: constraint.ClassUniqueFieldConstraint, ValidatedBy: constraint.ClassUniqueFieldValueValidator,
		Props:  phparray.Of("message", "The username %value is already taken."),
		Params: []string{"options", "caseSensitive", "message", "groups", "payload"},
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			if args.Value("message") == nil {
				args = args.Copy()
				args.Set("message", "The username %value is already taken.")
			}
			return construct("caseSensitive", "message")(c, args)
		},
		NamedArguments: true,
	})
	reg(validation.ConstraintClass{
		Name: ClassUserMailUnique, Parent: constraint.ClassUniqueFieldConstraint, ValidatedBy: constraint.ClassUniqueFieldValueValidator,
		Props:  phparray.Of("message", "The email address %value is already taken."),
		Params: []string{"options", "caseSensitive", "message", "groups", "payload"},
		Construct: func(c *validation.Constraint, args *phparray.Array) error {
			if args.Value("message") == nil {
				args = args.Copy()
				args.Set("message", "The email address %value is already taken.")
			}
			return construct("caseSensitive", "message")(c, args)
		},
		NamedArguments: true,
	})
	reg(validation.ConstraintClass{
		Name: ClassUserMailRequired, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("message", "@name field is required."),
		Params:         []string{"options", "message", "groups", "payload"},
		NamedArguments: true,
		Construct:      construct("message"),
	})
	reg(validation.ConstraintClass{
		Name: ClassProtectedUserFieldConstraint, Parent: validation.ClassConstraintBase,
		Props:          phparray.Of("message", "Your current password is missing or incorrect; it's required to change the %name."),
		Params:         []string{"options", "message", "groups", "payload"},
		NamedArguments: true,
		Construct:      construct("message"),
	})
	validation.RegisterConstraintPlugin(Namespace, "UserName", "User name", ClassUserNameConstraint, nil)
	validation.RegisterConstraintPlugin(Namespace, "UserNameUnique", "User name unique", ClassUserNameUnique, nil)
	validation.RegisterConstraintPlugin(Namespace, "UserMailUnique", "User email unique", ClassUserMailUnique, nil)
	validation.RegisterConstraintPlugin(Namespace, "UserMailRequired", "User email required", ClassUserMailRequired, nil)
	validation.RegisterConstraintPlugin(Namespace, "ProtectedUserField", "Password required for protected field change", ClassProtectedUserFieldConstraint, nil)

	validation.RegisterValidator(ClassUserNameConstraint+"Validator", func(validation.Container) (validation.ConstraintValidatorInterface, error) {
		return &UserNameConstraintValidator{}, nil
	})
	validation.RegisterValidator(ClassUserMailRequired+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &UserMailRequiredValidator{}
		if c != nil {
			v.EntityTypes, _ = c.Service("entity_type.manager").(entity.EntityTypeManagerInterface)
			v.CurrentUser, _ = c.Service(ServiceCurrentUser).(sdk.Account)
		}
		return v, nil
	})
	validation.RegisterValidator(ClassProtectedUserFieldConstraint+"Validator", func(c validation.Container) (validation.ConstraintValidatorInterface, error) {
		v := &ProtectedUserFieldConstraintValidator{}
		if c != nil {
			v.EntityTypes, _ = c.Service("entity_type.manager").(entity.EntityTypeManagerInterface)
			v.CurrentUser, _ = c.Service(ServiceCurrentUser).(sdk.Account)
		}
		return v, nil
	})
}

// fieldItems is the part of FieldItemListInterface the validators read.
type fieldItems interface {
	field.FieldItemListInterface
}

// UserNameConstraintValidator is UserNameConstraintValidator.
type UserNameConstraintValidator struct {
	validation.ConstraintValidator
}

// invalidNameChars are the characters UserNameConstraintValidator rejects (the second
// preg_match(), with the /u modifier).
var invalidNameChars = regexp.MustCompile(`[\x{80}-\x{A0}\x{AD}\x{2000}-\x{200F}\x{2028}-\x{202F}\x{205F}-\x{206F}\x{FEFF}\x{FF01}-\x{FF60}\x{FFF9}-\x{FFFD}\x{0}-\x{1F}]`)

// asciiNameChars is the first preg_match() ('/[^\x{80}-\x{F7} a-z0-9@+_.\'-]/i', without
// /u: it looks at bytes, and the bytes 0x80-0xF7 are those of UTF-8 sequences).
func invalidASCIIName(name string) bool {
	for i := 0; i < len(name); i++ {
		b := name[i]
		switch {
		case b >= 0x80 && b <= 0xF7:
		case b == ' ', b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		case strings.IndexByte("@+_.'-", b) >= 0:
		default:
			return true
		}
	}
	return false
}

// Validate is validate().
func (v *UserNameConstraintValidator) Validate(value any, c *validation.Constraint) error {
	var name string
	switch items := value.(type) {
	case nil:
		v.Context.AddViolation(c.Get("emptyMessage"), nil)
		return nil
	case fieldItems:
		if items.IsEmpty() {
			v.Context.AddViolation(c.Get("emptyMessage"), nil)
			return nil
		}
		first, _ := items.First()
		if fi, ok := first.(field.FieldItemInterface); ok {
			name = phparray.ScalarString(fi.Property("value"))
		}
	default:
		if !phparray.ToBool(value) {
			v.Context.AddViolation(c.Get("emptyMessage"), nil)
			return nil
		}
		name = phparray.ScalarString(value)
	}
	if strings.HasPrefix(name, " ") {
		v.Context.AddViolation(c.Get("spaceBeginMessage"), nil)
	}
	if strings.HasSuffix(name, " ") {
		v.Context.AddViolation(c.Get("spaceEndMessage"), nil)
	}
	if strings.Contains(name, "  ") {
		v.Context.AddViolation(c.Get("multipleSpacesMessage"), nil)
	}
	if invalidASCIIName(name) || invalidNameChars.MatchString(name) {
		v.Context.AddViolation(c.Get("invalidMessage"), nil)
	}
	if utf8.RuneCountInString(name) > UsernameMaxLength {
		v.Context.AddViolation(c.Get("tooLongMessage"), phparray.Of("%name", name, "%max", int64(UsernameMaxLength)))
	}
	return nil
}

func currentUserOf(ctx context.Context, fallback sdk.Account) sdk.Account {
	if fallback != nil {
		return fallback
	}
	if r := sdk.FromContext(ctx); r != nil && r.User != nil {
		return r.User
	}
	return Anonymous()
}

func loadUnchangedUser(ctx context.Context, etm entity.EntityTypeManagerInterface, id any) (*User, error) {
	if etm == nil {
		return nil, entity.Errorf(entity.ErrLogic, "no entity type manager to load user %v", id)
	}
	storage, err := etm.Storage("user")
	if err != nil {
		return nil, err
	}
	s, ok := storage.(entity.StorageInterface)
	if !ok {
		return nil, entity.Errorf(entity.ErrLogic, "the user storage is a %T", storage)
	}
	e, err := s.LoadUnchanged(ctx, id)
	if err != nil {
		return nil, err
	}
	u, _ := e.(*User)
	return u, nil
}

// UserMailRequiredValidator is UserMailRequiredValidator.
type UserMailRequiredValidator struct {
	validation.ConstraintValidator
	EntityTypes entity.EntityTypeManagerInterface
	CurrentUser sdk.Account
}

// Validate is validate().
func (v *UserMailRequiredValidator) Validate(value any, c *validation.Constraint) error {
	items, _ := value.(fieldItems)
	if items == nil {
		return nil
	}
	account, _ := items.Entity().(*User)
	if account == nil {
		return nil
	}
	ctx := context.Background()
	var existing string
	// Only validate for existing user.
	if !account.IsNew() {
		unchanged, err := loadUnchangedUser(ctx, v.EntityTypes, account.ID())
		if err != nil {
			return err
		}
		if unchanged != nil {
			existing = unchanged.Email()
		}
	}
	required := !(existing == "" && currentUserOf(ctx, v.CurrentUser).HasPermission("administer users"))
	if required && items.IsEmpty() {
		label := any("Email")
		if d, ok := account.FieldDefinition("mail").(field.FieldDefinitionInterface); ok {
			label = d.Label()
		}
		v.Context.AddViolation(c.Get("message"), phparray.Of("@name", label))
	}
	return nil
}

// ProtectedUserFieldConstraintValidator is ProtectedUserFieldConstraintValidator.
type ProtectedUserFieldConstraintValidator struct {
	validation.ConstraintValidator
	EntityTypes entity.EntityTypeManagerInterface
	CurrentUser sdk.Account
}

// SkipProtectedUserFieldConstraint is the _skipProtectedUserFieldConstraint property.
const SkipProtectedUserFieldConstraint = "_skipProtectedUserFieldConstraint"

// Validate is validate().
func (v *ProtectedUserFieldConstraintValidator) Validate(value any, c *validation.Constraint) error {
	items, _ := value.(fieldItems)
	if items == nil {
		return nil
	}
	d := items.FieldDefinition()
	account, _ := items.Entity().(*User)
	if account == nil || phparray.ToBool(account.Property(SkipProtectedUserFieldConstraint)) {
		// Looks like we are validating a field not being part of a user, or the
		// constraint should be skipped, so do nothing.
		return nil
	}
	ctx := context.Background()
	// Only validate for existing entities and if this is the current user.
	if account.IsNew() || account.UID() != currentUserOf(ctx, v.CurrentUser).ID() {
		return nil
	}
	unchanged, err := loadUnchangedUser(ctx, v.EntityTypes, account.ID())
	if err != nil || unchanged == nil {
		return err
	}
	changed := false
	// Special case for the password, it being empty means that the existing password
	// should not be changed, ignore empty password fields.
	if d.Name() != "pass" || phparray.ToBool(items.Property("value")) {
		// Compare the values of the field this is being validated on.
		other, err := unchanged.Get(d.Name())
		if err != nil {
			return err
		}
		changed = !phparray.LooseEqual(items.Value(), other.Value())
	}
	if changed && !account.CheckExistingPassword(unchanged) {
		v.Context.AddViolation(c.Get("message"), phparray.Of("%name", d.Label()))
	}
	return nil
}
