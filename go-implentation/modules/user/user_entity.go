package user

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The user entity type (Drupal\user\Entity\User) and its classes.
const (
	ClassUser                     = `Drupal\user\Entity\User`
	ClassUserStorage              = `Drupal\user\UserStorage`
	ClassUserStorageSchema        = `Drupal\user\UserStorageSchema`
	ClassUserAccessControlHandler = `Drupal\user\UserAccessControlHandler`
	ClassUserNameItem             = `Drupal\user\UserNameItem`
	ClassStatusItem               = `Drupal\user\StatusItem`
	ClassTimeZoneItem             = `Drupal\user\TimeZoneItem`
	InterfaceUser                 = `Drupal\user\UserInterface`
)

// TimezoneDefault is UserInterface::TIMEZONE_DEFAULT; TimezoneEmpty TIMEZONE_EMPTY;
// TimezoneSelect TIMEZONE_SELECT.
const (
	TimezoneDefault = 0
	TimezoneEmpty   = 1
	TimezoneSelect  = 2
)

// Services the user entity reaches through \Drupal in PHP, by their IDs in
// entity.Services.Extra.
const (
	// ServiceUserData is user.data (*UserData).
	ServiceUserData = "user.data"
	// ServiceSessionRepository is UserSessionRepositoryInterface: deleteAll($uid).
	ServiceSessionRepository = `Drupal\Core\Session\UserSessionRepositoryInterface`
	// ServiceMailNotify is _user_mail_notify($op, $account), which User::postSave() calls
	// when the status changes.
	ServiceMailNotify = "user.mail_notify"
	// ServiceConfigFactory is config.factory (system.date, user.settings, user.flood).
	ServiceConfigFactory = "config.factory"
	// ServiceFlood is flood (cleared for the user when the password changes).
	ServiceFlood = "flood"
	// ServicePermissionChecker is permission_checker.
	ServicePermissionChecker = "permission_checker"
)

// SessionRepository is UserSessionRepositoryInterface.
type SessionRepository interface {
	// DeleteAll is deleteAll($uid): every session of the user.
	DeleteAll(ctx context.Context, uid int64) error
}

// MailNotifier is _user_mail_notify().
type MailNotifier func(ctx context.Context, op string, account *User) error

// ConfigGetter is the part of config.factory the user entity reads: a value of a config
// object (nil when missing).
type ConfigGetter interface {
	ConfigValue(ctx context.Context, name, key string) any
}

// PermissionChecker is permission_checker as User::hasPermission() calls it.
type PermissionChecker interface {
	HasPermission(ctx context.Context, permission string, account sdk.Account) (bool, error)
}

// FloodClearer is the part of flood the user entity uses.
type FloodClearer interface {
	Clear(ctx context.Context, name, identifier string) error
}

// User is Drupal\user\Entity\User.
type User struct {
	entity.ContentEntityBase
}

var _ entity.ContentEntityInterface = (*User)(nil)

func newUser(values *phparray.Array, entityTypeID, bundle string, translations []string, s *entity.Services) entity.EntityInterface {
	u := &User{}
	u.InitContent(u, values, entityTypeID, bundle, translations, s)
	return u
}

func init() {
	entity.RegisterClass(entity.Class{Name: ClassUser, Parent: entity.ClassContentEntityBase,
		Interfaces: []string{InterfaceUser, `Drupal\Core\Entity\EntityChangedInterface`, `Drupal\Core\Session\AccountInterface`},
		NewContent: newUser,
		Static:     &entity.StaticMethods{PostDeleteCtx: userPostDelete},
	})
	entity.RegisterFieldableClass(ClassUser, entity.FieldableClassStatics{
		BaseFieldDefinitions: BaseFieldDefinitions,
		BundleFieldDefinitions: func(entity.EntityTypeInterface, string, *phparray.Array) (*phparray.Array, error) {
			return phparray.New(), nil
		},
	})
}

// EntityTypeDefinition is the #[ContentEntityType] attribute of User.
//
// adapt: the handlers Gopal has no class for yet (list_builder, views_data, the forms,
// route_provider, translation) keep their PHP class names; nothing instantiates them.
func EntityTypeDefinition() *entity.ContentEntityType {
	return entity.MustContentEntityType(phparray.Of(
		"id", "user",
		"label", tr("User"),
		"label_collection", tr("Users"),
		"label_singular", tr("user"),
		"label_plural", tr("users"),
		"entity_keys", phparray.Of("id", "uid", "langcode", "langcode", "uuid", "uuid"),
		"handlers", phparray.Of(
			"storage", ClassUserStorage,
			"storage_schema", ClassUserStorageSchema,
			"access", ClassUserAccessControlHandler,
			"list_builder", `Drupal\user\UserListBuilder`,
			"views_data", `Drupal\user\UserViewsData`,
			"route_provider", phparray.Of("html", `Drupal\user\Entity\UserRouteProvider`),
			"form", phparray.Of(
				"default", `Drupal\user\ProfileForm`,
				"cancel", `Drupal\user\Form\UserCancelForm`,
				"register", `Drupal\user\RegisterForm`,
			),
			"translation", `Drupal\user\ProfileTranslationHandler`,
		),
		"links", phparray.Of(
			"canonical", "/user/{user}",
			"edit-form", "/user/{user}/edit",
			"cancel-form", "/user/{user}/cancel",
			"collection", "/admin/people",
		),
		"admin_permission", "administer users",
		"base_table", "users",
		"data_table", "users_field_data",
		"translatable", true,
		"label_count", phparray.Of("singular", "@count user", "plural", "@count users"),
		"field_ui_base_route", "entity.user.admin_form",
		"common_reference_target", true,
		"class", ClassUser,
		"provider", "user",
	))
}

func tr(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// BaseFieldDefinitions is User::baseFieldDefinitions().
func BaseFieldDefinitions(et entity.EntityTypeInterface) (*phparray.Array, error) {
	fields, err := entity.ContentEntityBaseFieldDefinitions(et)
	if err != nil {
		return nil, err
	}
	m := entity.FieldTypeManagerOf(et)
	base := func(name string) *field.BaseFieldDefinition {
		d, _ := fields.Value(name).(*field.BaseFieldDefinition)
		return d
	}
	base("uid").SetLabel(tr("User ID")).SetDescription(tr("The user ID."))
	base("uuid").SetDescription(tr("The user UUID."))
	base("langcode").SetLabel(tr("Language code")).
		SetDescription(tr("The user language code.")).
		SetDisplayOptions("form", phparray.Of("region", "hidden"))

	allowedLangcodes := phparray.Of("AllowedValues", phparray.Of("callback", ClassUser+"::getAllowedConfigurableLanguageCodes"))
	fields.Set("preferred_langcode", field.CreateBaseFieldDefinition(m, "language").
		SetLabel(tr("Preferred language code")).
		SetDescription(tr("The user's preferred language code for receiving emails and viewing the site.")).
		// @todo Define this via an options provider once
		//   https://www.drupal.org/node/2329937 is completed.
		AddPropertyConstraints("value", allowedLangcodes.Copy()))

	fields.Set("preferred_admin_langcode", field.CreateBaseFieldDefinition(m, "language").
		SetLabel(tr("Preferred admin language code")).
		SetDescription(tr("The user's preferred language code for viewing administration pages.")).
		// @todo A default value of NULL is ignored, so we have to specify an empty field
		//   item structure instead. Fix this in https://www.drupal.org/node/2318605.
		SetDefaultValue(phparray.List(phparray.Of("value", nil))).
		AddPropertyConstraints("value", allowedLangcodes.Copy()))

	// The name should not vary per language. The username is the visual identifier for a
	// user and needs to be consistent in all languages.
	name := field.CreateBaseFieldDefinition(m, "string").
		SetLabel(tr("Name")).
		SetDescription(tr("The name of this user.")).
		SetRequired(true).
		SetConstraints(phparray.Of(
			// No Length constraint here because the UserName constraint also covers that.
			"UserName", phparray.New(),
			"UserNameUnique", phparray.New(),
		))
	setItemClass(name, ClassUserNameItem)
	fields.Set("name", name)

	fields.Set("pass", field.CreateBaseFieldDefinition(m, "password").
		SetLabel(tr("Password")).
		SetDescription(tr("The password of this user (hashed).")).
		AddConstraint("ProtectedUserField", nil))

	fields.Set("mail", field.CreateBaseFieldDefinition(m, "email").
		SetLabel(tr("Email")).
		SetDescription(tr("The email of this user.")).
		SetDefaultValue("").
		AddConstraint("UserMailUnique", nil).
		AddConstraint("UserMailRequired", nil).
		AddConstraint("ProtectedUserField", nil))

	timezone := field.CreateBaseFieldDefinition(m, "string").
		SetLabel(tr("Timezone")).
		SetDescription(tr("The timezone of this user.")).
		SetSetting("max_length", int64(32)).
		// @todo Define this via an options provider once
		//   https://www.drupal.org/node/2329937 is completed.
		AddPropertyConstraints("value", phparray.Of("AllowedValues", phparray.Of("callback", ClassUser+"::getAllowedTimezones")))
	setItemClass(timezone, ClassTimeZoneItem)
	fields.Set("timezone", timezone)

	status := field.CreateBaseFieldDefinition(m, "boolean").
		SetLabel(tr("User status")).
		SetDescription(tr("Whether the user is active or blocked.")).
		SetDefaultValue(false)
	setItemClass(status, ClassStatusItem)
	fields.Set("status", status)

	fields.Set("created", field.CreateBaseFieldDefinition(m, "created").
		SetLabel(tr("Created")).
		SetDescription(tr("The time that the user was created.")))

	fields.Set("changed", field.CreateBaseFieldDefinition(m, "changed").
		SetLabel(tr("Changed")).
		SetDescription(tr("The time that the user was last edited.")).
		SetTranslatable(true))

	fields.Set("access", field.CreateBaseFieldDefinition(m, "timestamp").
		SetLabel(tr("Last access")).
		SetDescription(tr("The time that the user last accessed the site.")).
		SetDefaultValue(int64(0)))

	fields.Set("login", field.CreateBaseFieldDefinition(m, "timestamp").
		SetLabel(tr("Last login")).
		SetDescription(tr("The time that the user last logged in.")).
		SetDefaultValue(int64(0)))

	fields.Set("init", field.CreateBaseFieldDefinition(m, "email").
		SetLabel(tr("Initial email")).
		SetDescription(tr("The email address used for initial account creation.")).
		SetDefaultValue(""))

	fields.Set("roles", field.CreateBaseFieldDefinition(m, "entity_reference").
		SetLabel(tr("Roles")).
		SetCardinality(field.CardinalityUnlimited).
		SetDescription(tr("The roles the user has.")).
		SetSetting("target_type", "user_role"))
	return fields, nil
}

// setItemClass is $definition->getItemDefinition()->setClass($class).
func setItemClass(d *field.BaseFieldDefinition, class string) {
	s, ok := d.ItemDefinition().(interface {
		SetClass(string) typeddata.DataDefinitionInterface
	})
	if !ok {
		panic(fmt.Sprintf("user: the item definition %T has no setClass()", d.ItemDefinition()))
	}
	s.SetClass(class)
}

// --- UserInterface and AccountInterface ---

// IsNew is isNew(): the anonymous user has the ID 0, so only a NULL ID is new.
func (u *User) IsNew() bool {
	return u.EnforcedIsNew() || u.ID() == nil
}

// Label is label(): the display name.
func (u *User) Label() any { return u.DisplayName() }

// UID is id() as an integer.
func (u *User) UID() int64 { return phparray.ToInt(u.ID()) }

// Roles is getRoles(): "authenticated" or "anonymous", then the stored roles.
func (u *User) Roles() []string { return u.RolesExcluding(false) }

// RolesExcluding is getRoles($exclude_locked_roles).
func (u *User) RolesExcluding(excludeLockedRoles bool) []string {
	roles := []string{}
	// Users with an ID always have the authenticated user role.
	if !excludeLockedRoles {
		if u.IsAuthenticated() {
			roles = append(roles, session.AuthenticatedRole)
		} else {
			roles = append(roles, session.AnonymousRole)
		}
	}
	items, err := u.Get("roles")
	if err != nil || items == nil {
		return roles
	}
	for i := 0; i < items.Count(); i++ {
		item, _ := items.Get(i)
		fi, ok := item.(field.FieldItemInterface)
		if !ok {
			continue
		}
		if id := fi.Property("target_id"); phparray.ToBool(id) {
			roles = append(roles, phparray.ScalarString(id))
		}
	}
	return roles
}

// HasRole is hasRole().
func (u *User) HasRole(rid string) bool { return slices.Contains(u.Roles(), rid) }

// AddRole is addRole().
func (u *User) AddRole(rid string) error {
	if rid == session.AuthenticatedRole || rid == session.AnonymousRole {
		return entity.Errorf(entity.ErrInvalidArgument, "Anonymous or authenticated role ID must not be assigned manually.")
	}
	roles := u.RolesExcluding(true)
	roles = append(roles, rid)
	return u.setRoles(arrayUnique(roles))
}

// RemoveRole is removeRole().
func (u *User) RemoveRole(rid string) error {
	return u.setRoles(slices.DeleteFunc(u.RolesExcluding(true), func(r string) bool { return r == rid }))
}

func (u *User) setRoles(roles []string) error {
	list := phparray.New()
	for _, r := range roles {
		list.Append(r)
	}
	_, err := u.Set("roles", list, true)
	return err
}

func arrayUnique(in []string) []string {
	var out []string
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// HasPermission is hasPermission(): the permission_checker service decides.
func (u *User) HasPermission(permission string) bool {
	return u.HasPermissionCtx(context.Background(), permission)
}

// HasPermissionCtx is hasPermission() with the caller's context.
func (u *User) HasPermissionCtx(ctx context.Context, permission string) bool {
	checker, _ := u.Services().Service(ServicePermissionChecker).(PermissionChecker)
	if checker == nil {
		return false
	}
	ok, err := checker.HasPermission(ctx, permission, accountView{u})
	return err == nil && ok
}

// IsAuthenticated is isAuthenticated().
func (u *User) IsAuthenticated() bool { return phparray.ToInt(u.ID()) > 0 }

// IsAnonymous is isAnonymous().
func (u *User) IsAnonymous() bool {
	switch id := u.ID().(type) {
	case int64:
		return id == 0
	case int:
		return id == 0
	case string:
		return id == "0"
	}
	return false
}

// Password is getPassword().
func (u *User) Password() string { return phparray.ScalarString(u.FieldValue("pass", "value")) }

// SetPassword is setPassword(): the value is hashed when the user is saved.
func (u *User) SetPassword(password string) error {
	items, err := u.Get("pass")
	if err != nil {
		return err
	}
	return items.SetProperty("value", password)
}

// Email is getEmail().
func (u *User) Email() string { return phparray.ScalarString(u.FieldValue("mail", "value")) }

// SetEmail is setEmail().
func (u *User) SetEmail(mail string) error {
	items, err := u.Get("mail")
	if err != nil {
		return err
	}
	return items.SetProperty("value", mail)
}

// CreatedTime is getCreatedTime().
func (u *User) CreatedTime() any { return u.FieldValue("created", "value") }

// ChangedTime is getChangedTime() (EntityChangedTrait).
func (u *User) ChangedTime() any { return u.FieldValue("changed", "value") }

// LastAccessedTime is getLastAccessedTime().
func (u *User) LastAccessedTime() int64 { return phparray.ToInt(u.FieldValue("access", "value")) }

// SetLastAccessTime is setLastAccessTime().
func (u *User) SetLastAccessTime(timestamp int64) error { return u.setValue("access", timestamp) }

// LastLoginTime is getLastLoginTime().
func (u *User) LastLoginTime() any { return u.FieldValue("login", "value") }

// SetLastLoginTime is setLastLoginTime().
func (u *User) SetLastLoginTime(timestamp int64) error { return u.setValue("login", timestamp) }

func (u *User) setValue(fieldName string, value any) error {
	items, err := u.Get(fieldName)
	if err != nil {
		return err
	}
	return items.SetProperty("value", value)
}

// IsActive is isActive().
func (u *User) IsActive() bool { return phparray.LooseEqual(u.FieldValue("status", "value"), int64(1)) }

// IsBlocked is isBlocked().
func (u *User) IsBlocked() bool {
	return phparray.LooseEqual(u.FieldValue("status", "value"), int64(0))
}

// Activate is activate().
func (u *User) Activate() error {
	if u.IsAnonymous() {
		return entity.Errorf(entity.ErrLogic, "The anonymous user account should remain blocked at all times.")
	}
	return u.setValue("status", int64(1))
}

// Block is block().
func (u *User) Block() error { return u.setValue("status", int64(0)) }

// TimeZone is getTimeZone().
func (u *User) TimeZone() any { return u.FieldValue("timezone", "value") }

// PreferredLangcode is getPreferredLangcode($fallback_to_default).
func (u *User) PreferredLangcode(fallbackToDefault bool) string {
	return u.preferred("preferred_langcode", fallbackToDefault)
}

// PreferredAdminLangcode is getPreferredAdminLangcode($fallback_to_default).
func (u *User) PreferredAdminLangcode(fallbackToDefault bool) string {
	return u.preferred("preferred_admin_langcode", fallbackToDefault)
}

func (u *User) preferred(fieldName string, fallbackToDefault bool) string {
	lm := u.Services().LanguageManager
	preferred := phparray.ScalarString(u.FieldValue(fieldName, "value"))
	if preferred != "" && lm != nil {
		if l := lm.Language(preferred); l != nil && !l.IsLocked() {
			return l.ID()
		}
	}
	if fallbackToDefault && lm != nil {
		return lm.DefaultLanguage().ID()
	}
	return ""
}

// InitialEmail is getInitialEmail().
func (u *User) InitialEmail() string { return phparray.ScalarString(u.FieldValue("init", "value")) }

// AccountName is getAccountName().
func (u *User) AccountName() string { return phparray.ScalarString(u.FieldValue("name", "value")) }

// DisplayName is getDisplayName(): the account name, or user.settings anonymous.
//
// adapt: hook_user_format_name_alter() has no implementations in Gopal.
func (u *User) DisplayName() string {
	if name := u.AccountName(); name != "" {
		return name
	}
	if cf, ok := u.Services().Service(ServiceConfigFactory).(ConfigGetter); ok {
		if v := cf.ConfigValue(context.Background(), "user.settings", "anonymous"); v != nil {
			return phparray.ScalarString(v)
		}
	}
	return "Anonymous"
}

// SetUsername is setUsername().
func (u *User) SetUsername(username string) error {
	_, err := u.Set("name", username, true)
	return err
}

// SetExistingPassword is setExistingPassword().
func (u *User) SetExistingPassword(password string) error {
	items, err := u.Get("pass")
	if err != nil {
		return err
	}
	return items.SetProperty("existing", password)
}

// passwordChecker is the password service's check().
type passwordChecker interface {
	Check(password, hash string) bool
}

// CheckExistingPassword is checkExistingPassword().
func (u *User) CheckExistingPassword(unchanged *User) bool {
	items, err := u.Get("pass")
	if err != nil || items == nil {
		return false
	}
	existing, ok := items.Property("existing").(string)
	if !ok || len(existing) == 0 {
		return false
	}
	checker, _ := field.ServiceOf(items.FieldDefinition(), "password").(passwordChecker)
	return checker != nil && checker.Check(trimSpace(existing), unchanged.Password())
}

// ID as an int64 for sdk.Account.
var _ sdk.Account = accountView{}

// Account returns the user as an sdk.Account (AccountInterface).
func (u *User) Account() sdk.Account { return accountView{u} }

// accountView is the user as AccountInterface: sdk.Account's ID() is an integer.
type accountView struct{ u *User }

func (a accountView) ID() int64                       { return a.u.UID() }
func (a accountView) Roles() []string                 { return a.u.Roles() }
func (a accountView) IsAuthenticated() bool           { return a.u.IsAuthenticated() }
func (a accountView) HasPermission(p string) bool     { return a.u.HasPermission(p) }
func (a accountView) DisplayName() string             { return a.u.DisplayName() }
func (a accountView) AccountName() string             { return a.u.AccountName() }
func (a accountView) Email() string                   { return a.u.Email() }
func (a accountView) PreferredLangcode(f bool) string { return a.u.PreferredLangcode(f) }
func (a accountView) LastAccessedTime() int64         { return a.u.LastAccessedTime() }
func (a accountView) Entity() *User                   { return a.u }
func (a accountView) TimeZone() any                   { return a.u.TimeZone() }
func (a accountView) PreferredAdminLangcode(f bool) string {
	return a.u.PreferredAdminLangcode(f)
}

// --- Lifecycle ---

// PreSave is preSave(): the locked roles are not stored, account cancellation data goes
// to user.data, and an empty time zone gets the site's default when users may configure
// theirs.
func (u *User) PreSave(ctx context.Context, storage entity.StorageInterface) error {
	if err := u.ContentEntityBase.PreSave(ctx, storage); err != nil {
		return err
	}
	// Make sure that the authenticated/anonymous roles are not persisted.
	if items, err := u.Get("roles"); err == nil && items != nil {
		if err := items.Filter(func(item typedDataItem) bool {
			fi, ok := item.(field.FieldItemInterface)
			if !ok {
				return true
			}
			id := phparray.ScalarString(fi.Property("target_id"))
			return id != session.AnonymousRole && id != session.AuthenticatedRole
		}); err != nil {
			return err
		}
	}

	// Store account cancellation information.
	if data, ok := u.Services().Service(ServiceUserData).(*UserData); ok && data != nil {
		for _, key := range []string{"user_cancel_method", "user_cancel_notify"} {
			if v := u.Property(key); v != nil {
				if err := data.Set(ctx, "user", u.ID(), key[5:], v); err != nil {
					return err
				}
			}
		}
	}

	if cf, ok := u.Services().Service(ServiceConfigFactory).(ConfigGetter); ok {
		if phparray.ToBool(cf.ConfigValue(ctx, "system.date", "timezone.user.configurable")) && !phparray.ToBool(u.TimeZone()) &&
			phparray.LooseEqual(cf.ConfigValue(ctx, "system.date", "timezone.user.default"), int64(TimezoneDefault)) {
			if _, err := u.Set("timezone", cf.ConfigValue(ctx, "system.date", "timezone.default"), true); err != nil {
				return err
			}
		}
	}
	return nil
}

// PostSave is postSave(): a changed password or a block ends the user's sessions, and a
// status change notifies the user.
func (u *User) PostSave(ctx context.Context, storage entity.StorageInterface, update bool) error {
	if err := u.ContentEntityBase.PostSave(ctx, storage, update); err != nil {
		return err
	}
	if !update {
		return nil
	}
	original, _ := u.Original().(*User)
	if original == nil {
		return nil
	}
	sessions, _ := u.Services().Service(ServiceSessionRepository).(SessionRepository)
	// If the password has been changed, delete all open sessions for the user and
	// recreate the current one.
	if !phparray.LooseEqual(u.FieldValue("pass", "value"), original.FieldValue("pass", "value")) {
		if sessions != nil {
			if err := sessions.DeleteAll(ctx, u.UID()); err != nil {
				return err
			}
		}
		if req := sdk.FromContext(ctx); req != nil && req.User != nil && req.User.ID() == u.UID() {
			if s := session.FromContext(ctx); s != nil {
				s.Migrate()
			}
		}
		// adapt: Gopal's flood backends have no clearByPrefix(); the user's failed login
		// events (identifier "<uid>-<ip>") are cleared only with user.flood uid_only.
		if flood, ok := u.Services().Service(ServiceFlood).(FloodClearer); ok {
			uidOnly := false
			if cf, ok := u.Services().Service(ServiceConfigFactory).(ConfigGetter); ok {
				uidOnly = phparray.ToBool(cf.ConfigValue(ctx, "user.flood", "uid_only"))
			}
			if uidOnly {
				if err := flood.Clear(ctx, "user.failed_login_user", phparray.ScalarString(u.ID())); err != nil {
					return err
				}
			}
		}
	}

	// If the user was blocked, delete the user's sessions to force a logout.
	if !phparray.LooseEqual(original.FieldValue("status", "value"), u.FieldValue("status", "value")) && phparray.LooseEqual(u.FieldValue("status", "value"), int64(0)) {
		if sessions != nil {
			if err := sessions.DeleteAll(ctx, u.UID()); err != nil {
				return err
			}
		}
	}

	// Send emails after we have the new user object.
	if !phparray.LooseEqual(u.FieldValue("status", "value"), original.FieldValue("status", "value")) {
		// The user's status is changing; conditionally send notification email.
		op := "status_blocked"
		if phparray.LooseEqual(u.FieldValue("status", "value"), int64(1)) {
			op = "status_activated"
		}
		if notify, ok := u.Services().Service(ServiceMailNotify).(MailNotifier); ok && notify != nil {
			if err := notify(ctx, op, u); err != nil {
				return err
			}
		}
	}
	return nil
}

// userPostDelete is User::postDelete(): the users' data is deleted.
func userPostDelete(ctx context.Context, storage entity.StorageInterface, entities []entity.EntityInterface) error {
	if err := entity.BasePostDelete(storage, entities); err != nil {
		return err
	}
	var uids []any
	for _, e := range entities {
		uids = append(uids, e.ID())
	}
	if s, ok := storage.(interface{ Services() *entity.Services }); ok {
		if data, ok := s.Services().Service(ServiceUserData).(*UserData); ok && data != nil {
			return data.Delete(ctx, nil, uids, nil)
		}
	}
	return nil
}

// AnonymousUser is User::getAnonymousUser(): a user entity with ID 0 and no name, not
// stored.
func AnonymousUser(s *entity.Services, et entity.EntityTypeInterface) *User {
	values := phparray.Of(
		"uid", phparray.Of(language.LangcodeDefault, int64(0)),
		"name", phparray.Of(language.LangcodeDefault, ""),
		// Explicitly set the langcode to ensure that field definitions do not need to be
		// fetched to figure out a default.
		"langcode", phparray.Of(language.LangcodeDefault, language.LangcodeNotSpecified),
	)
	return newUser(values, et.ID(), "", nil, s).(*User)
}

// AllowedTimezones is User::getAllowedTimezones(): \DateTimeZone::listIdentifiers().
func AllowedTimezones() []string { return timezoneIdentifiers() }

// requestTime is the time service's request time.
func requestTime() int64 { return time.Now().Unix() }

func init() {
	validation.RegisterStaticCallable(ClassUser, "getAllowedTimezones", validation.ChoicesCallback(func() (*phparray.Array, error) {
		out := phparray.New()
		for _, z := range AllowedTimezones() {
			out.Append(z)
		}
		return out, nil
	}))
	validation.RegisterStaticCallable(ClassUser, "getAllowedConfigurableLanguageCodes", validation.ContainerChoicesCallback(allowedConfigurableLanguageCodes))
}

// allowedConfigurableLanguageCodes is User::getAllowedConfigurableLanguageCodes(): the
// configurable languages' codes, of the container's language_manager.
func allowedConfigurableLanguageCodes(services validation.Container) (*phparray.Array, error) {
	out := phparray.New()
	if services == nil {
		return out, nil
	}
	lister, ok := services.Service("language_manager").(interface {
		Languages(flags int) []*language.Language
	})
	if !ok {
		return out, nil
	}
	for _, l := range lister.Languages(language.StateConfigurable) {
		out.Append(l.ID())
	}
	return out, nil
}
