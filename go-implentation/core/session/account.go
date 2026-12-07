package session

import (
	"errors"
	"slices"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

const (
	// AnonymousRole is AccountInterface::ANONYMOUS_ROLE (RoleInterface::ANONYMOUS_ID).
	AnonymousRole = "anonymous"
	// AuthenticatedRole is AccountInterface::AUTHENTICATED_ROLE.
	AuthenticatedRole = "authenticated"
)

// AccountInterface is Drupal\Core\Session\AccountInterface. sdk.Account is the part
// ported code needs everywhere; Roles() there is getRoles(FALSE).
type AccountInterface interface {
	sdk.Account
	// GetRoles is getRoles($exclude_locked_roles).
	GetRoles(excludeLockedRoles bool) []string
	HasRole(rid string) bool
	IsAnonymous() bool
	PreferredLangcode(fallbackToDefault bool) string
	PreferredAdminLangcode(fallbackToDefault bool) string
	AccountName() string
	Email() string
	TimeZone() string
	LastAccessedTime() int64
}

// LanguageManager is the part of the language manager an account reads.
type LanguageManager interface {
	// HasLanguage is isset(getLanguages()[$langcode]).
	HasLanguage(langcode string) bool
	// DefaultLangcode is getDefaultLanguage()->getId().
	DefaultLangcode() string
}

// UserSession is Drupal\Core\Session\UserSession: an account held in memory.
//
// The services PHP takes from the container (\Drupal::service()) are fields here; unset
// ones behave as "nothing granted" and "no languages".
type UserSession struct {
	UID                         int64
	RoleIDs                     []string
	Access                      int64
	Name                        string
	PreferredLangcodeValue      string
	PreferredAdminLangcodeValue string
	Mail                        string
	Timezone                    string

	// PermissionChecker is the permission_checker service.
	PermissionChecker interface {
		HasPermission(permission string, account sdk.Account) bool
	}
	// Languages is the language_manager service.
	Languages LanguageManager
	// AnonymousName is the user.settings:anonymous config, the display name of an account
	// without a name.
	AnonymousName string
	// FormatName is hook_user_format_name_alter(); nil leaves the name as it is.
	FormatName func(name string, account AccountInterface) string
}

var _ AccountInterface = (*UserSession)(nil)

// NewUserSession is __construct(array $values): each value sets the property of its key
// (uid, roles, access, name, preferred_langcode, preferred_admin_langcode, mail, timezone).
// Unknown keys are ignored: Go has no dynamic properties.
func NewUserSession(values *phparray.Array) *UserSession {
	s := &UserSession{RoleIDs: []string{AnonymousRole}}
	if values == nil {
		return s
	}
	for k, v := range values.All() {
		switch phparray.ScalarString(k) {
		case "uid":
			s.UID = phparray.ToInt(v)
		case "roles":
			s.RoleIDs = nil
			if a, ok := v.(*phparray.Array); ok {
				for _, r := range a.Values() {
					s.RoleIDs = append(s.RoleIDs, phparray.ScalarString(r))
				}
			}
		case "access":
			// getLastAccessedTime() is (int) $this->access.
			s.Access = phparray.ToInt(v)
		case "name":
			s.Name = phparray.ScalarString(v)
		case "preferred_langcode":
			s.PreferredLangcodeValue = phparray.ScalarString(v)
		case "preferred_admin_langcode":
			s.PreferredAdminLangcodeValue = phparray.ScalarString(v)
		case "mail":
			s.Mail = phparray.ScalarString(v)
		case "timezone":
			s.Timezone = phparray.ScalarString(v)
		}
	}
	return s
}

// NewAnonymousUserSession is new AnonymousUserSession(): uid 0 with the anonymous role.
func NewAnonymousUserSession() *UserSession {
	return &UserSession{RoleIDs: []string{AnonymousRole}}
}

// ID is id().
func (s *UserSession) ID() int64 { return s.UID }

// Roles is getRoles().
func (s *UserSession) Roles() []string { return s.GetRoles(false) }

// GetRoles is getRoles(): without the anonymous and authenticated roles when
// excludeLockedRoles is set.
func (s *UserSession) GetRoles(excludeLockedRoles bool) []string {
	roles := slices.Clone(s.RoleIDs)
	if excludeLockedRoles {
		roles = slices.DeleteFunc(roles, func(r string) bool { return r == AnonymousRole || r == AuthenticatedRole })
	}
	if roles == nil {
		roles = []string{}
	}
	return roles
}

// HasRole is hasRole().
func (s *UserSession) HasRole(rid string) bool { return slices.Contains(s.GetRoles(false), rid) }

// HasPermission is hasPermission(): the permission checker's answer.
func (s *UserSession) HasPermission(permission string) bool {
	if s.PermissionChecker == nil {
		return false
	}
	return s.PermissionChecker.HasPermission(permission, s)
}

// IsAuthenticated is isAuthenticated().
func (s *UserSession) IsAuthenticated() bool { return s.UID > 0 }

// IsAnonymous is isAnonymous().
func (s *UserSession) IsAnonymous() bool { return s.UID == 0 }

func (s *UserSession) langcode(code string, fallback bool) string {
	if code != "" && s.Languages != nil && s.Languages.HasLanguage(code) {
		return code
	}
	if fallback && s.Languages != nil {
		return s.Languages.DefaultLangcode()
	}
	return ""
}

// PreferredLangcode is getPreferredLangcode().
func (s *UserSession) PreferredLangcode(fallbackToDefault bool) string {
	return s.langcode(s.PreferredLangcodeValue, fallbackToDefault)
}

// PreferredAdminLangcode is getPreferredAdminLangcode().
func (s *UserSession) PreferredAdminLangcode(fallbackToDefault bool) string {
	return s.langcode(s.PreferredAdminLangcodeValue, fallbackToDefault)
}

// AccountName is getAccountName().
func (s *UserSession) AccountName() string { return s.Name }

// DisplayName is getDisplayName(): the name, or the anonymous name, altered by
// hook_user_format_name_alter().
func (s *UserSession) DisplayName() string {
	name := s.Name
	if name == "" {
		name = s.AnonymousName
	}
	if s.FormatName != nil {
		name = s.FormatName(name, s)
	}
	return name
}

// Email is getEmail().
func (s *UserSession) Email() string { return s.Mail }

// TimeZone is getTimeZone().
func (s *UserSession) TimeZone() string { return s.Timezone }

// LastAccessedTime is getLastAccessedTime().
func (s *UserSession) LastAccessedTime() int64 { return s.Access }

// AccountSetEvent is Drupal\Core\Session\AccountSetEvent, dispatched as
// AccountEvents::SET_USER when an AccountProxy gets its account.
type AccountSetEvent struct{ Account AccountInterface }

// AccountEventsSetUser is AccountEvents::SET_USER.
const AccountEventsSetUser = "account.set"

// EventDispatcher is the part of the event dispatcher AccountProxy uses.
type EventDispatcher interface {
	Dispatch(event any, name string) any
}

// ErrLogic is PHP's \LogicException.
var ErrLogic = errors.New("logic exception")

// AccountProxy is Drupal\Core\Session\AccountProxy, the current_user service: it holds the
// current account, loaded lazily from the initial account ID.
type AccountProxy struct {
	dispatcher EventDispatcher
	// LoadUser is loadUserEntity(): the user entity of an ID (the user storage).
	LoadUser func(id int64) AccountInterface

	mu      sync.Mutex
	account AccountInterface
	id      int64
}

var _ AccountInterface = (*AccountProxy)(nil)

// NewAccountProxy is __construct(). dispatcher may be nil.
func NewAccountProxy(dispatcher EventDispatcher) *AccountProxy {
	return &AccountProxy{dispatcher: dispatcher}
}

// SetAccount is setAccount(): a proxied account is unwrapped to prevent loops.
func (p *AccountProxy) SetAccount(account AccountInterface) {
	if proxy, ok := account.(*AccountProxy); ok {
		account = proxy.Account()
	}
	p.mu.Lock()
	p.account = account
	p.id = account.ID()
	p.mu.Unlock()
	if p.dispatcher != nil {
		p.dispatcher.Dispatch(&AccountSetEvent{Account: account}, AccountEventsSetUser)
	}
}

// Account is getAccount(): the account, loaded from the initial account ID, or anonymous.
func (p *AccountProxy) Account() AccountInterface {
	p.mu.Lock()
	account, id := p.account, p.id
	p.mu.Unlock()
	if account != nil {
		return account
	}
	if id != 0 {
		// After the container is rebuilt, DrupalKernel sets the initial account to the id
		// of the logged in user.
		var loaded AccountInterface
		if p.LoadUser != nil {
			loaded = p.LoadUser(id)
		}
		if loaded == nil {
			// adapt: PHP passes the storage's NULL to setAccount(), a TypeError; Go falls
			// back to the anonymous user.
			loaded = NewAnonymousUserSession()
		}
		p.SetAccount(loaded)
		return loaded
	}
	anon := NewAnonymousUserSession()
	p.mu.Lock()
	if p.account == nil {
		p.account = anon
	}
	account = p.account
	p.mu.Unlock()
	return account
}

// ID is id().
func (p *AccountProxy) ID() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.id
}

// SetInitialAccountID is setInitialAccountId(): ErrLogic once an account was set.
func (p *AccountProxy) SetInitialAccountID(accountID int64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.account != nil {
		return errors.Join(ErrLogic, errors.New("AccountProxyInterface::setInitialAccountId() cannot be called after an account was set on the AccountProxy"))
	}
	p.id = accountID
	return nil
}

// Roles is getRoles().
func (p *AccountProxy) Roles() []string { return p.Account().Roles() }

// GetRoles is getRoles().
func (p *AccountProxy) GetRoles(excludeLockedRoles bool) []string {
	return p.Account().GetRoles(excludeLockedRoles)
}

// HasRole is hasRole().
func (p *AccountProxy) HasRole(rid string) bool { return p.Account().HasRole(rid) }

// HasPermission is hasPermission().
func (p *AccountProxy) HasPermission(permission string) bool {
	return p.Account().HasPermission(permission)
}

// IsAuthenticated is isAuthenticated().
func (p *AccountProxy) IsAuthenticated() bool { return p.Account().IsAuthenticated() }

// IsAnonymous is isAnonymous().
func (p *AccountProxy) IsAnonymous() bool { return p.Account().IsAnonymous() }

// PreferredLangcode is getPreferredLangcode().
func (p *AccountProxy) PreferredLangcode(fallbackToDefault bool) string {
	return p.Account().PreferredLangcode(fallbackToDefault)
}

// PreferredAdminLangcode is getPreferredAdminLangcode().
func (p *AccountProxy) PreferredAdminLangcode(fallbackToDefault bool) string {
	return p.Account().PreferredAdminLangcode(fallbackToDefault)
}

// AccountName is getAccountName().
func (p *AccountProxy) AccountName() string { return p.Account().AccountName() }

// DisplayName is getDisplayName().
func (p *AccountProxy) DisplayName() string { return p.Account().DisplayName() }

// Email is getEmail().
func (p *AccountProxy) Email() string { return p.Account().Email() }

// TimeZone is getTimeZone().
func (p *AccountProxy) TimeZone() string { return p.Account().TimeZone() }

// LastAccessedTime is getLastAccessedTime().
func (p *AccountProxy) LastAccessedTime() int64 { return p.Account().LastAccessedTime() }
