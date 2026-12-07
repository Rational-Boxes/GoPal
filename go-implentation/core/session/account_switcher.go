package session

import (
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// WriteSafeHandler is WriteSafeSessionHandlerInterface's write switch;
// *WriteSafeSessionHandler implements it.
type WriteSafeHandler interface {
	IsSessionWritable() bool
	SetSessionWritable(flag bool)
}

// CurrentUser is the part of AccountProxyInterface the account switcher uses;
// *AccountProxy implements it.
type CurrentUser interface {
	Account() AccountInterface
	SetAccount(account AccountInterface)
}

// AccountSwitcher is Drupal\Core\Session\AccountSwitcher: it switches the current user to
// another account and back, and keeps the session from being written while an account is
// switched to (the session must not take the other account's identity). Like Drupal's, it
// belongs to one request.
type AccountSwitcher struct {
	currentUser      CurrentUser
	writeSafeHandler WriteSafeHandler

	mu                    sync.Mutex
	accountStack          []AccountInterface
	originalSessionSaving *bool
}

var _ AccountSwitcherInterface = (*AccountSwitcher)(nil)

// NewAccountSwitcher is `new AccountSwitcher($current_user, $write_safe_handler)`.
func NewAccountSwitcher(currentUser CurrentUser, writeSafeHandler WriteSafeHandler) *AccountSwitcher {
	return &AccountSwitcher{currentUser: currentUser, writeSafeHandler: writeSafeHandler}
}

// SwitchTo is switchTo(): session saving is turned off and the current account pushed. An
// sdk.Account that is not an AccountInterface is used as a UserSession of its ID and roles.
func (s *AccountSwitcher) SwitchTo(account sdk.Account) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Prevent session information from being saved and push previous account.
	if s.originalSessionSaving == nil {
		// Ensure that only the first session saving status is saved.
		writable := s.writeSafeHandler.IsSessionWritable()
		s.originalSessionSaving = &writable
	}
	s.writeSafeHandler.SetSessionWritable(false)
	s.accountStack = append(s.accountStack, s.currentUser.Account())
	ai, ok := account.(AccountInterface)
	if !ok {
		ai = &UserSession{UID: account.ID(), RoleIDs: account.Roles()}
	}
	s.currentUser.SetAccount(ai)
}

// SwitchBack is switchBack(): the previous account is restored, and session saving too once
// every switch is reverted.
//
// adapt: PHP throws a RuntimeException ('No more accounts to revert to.') when nothing was
// switched to; AccountSwitcherInterface's Go method returns nothing, so this does nothing
// then (SwitchBackChecked reports it).
func (s *AccountSwitcher) SwitchBack() { _ = s.SwitchBackChecked() }

// ErrNoMoreAccounts is the RuntimeException of switchBack() with an empty stack.
var ErrNoMoreAccounts = errorString("No more accounts to revert to.")

type errorString string

func (e errorString) Error() string { return string(e) }

// SwitchBackChecked is switchBack() with its exception: ErrNoMoreAccounts when nothing was
// switched to.
func (s *AccountSwitcher) SwitchBackChecked() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Restore the previous account from the stack.
	if len(s.accountStack) == 0 {
		return ErrNoMoreAccounts
	}
	last := s.accountStack[len(s.accountStack)-1]
	s.accountStack = s.accountStack[:len(s.accountStack)-1]
	s.currentUser.SetAccount(last)
	// Restore original session saving status if all account switches are reverted.
	if len(s.accountStack) == 0 && s.originalSessionSaving != nil && *s.originalSessionSaving {
		s.writeSafeHandler.SetSessionWritable(true)
	}
	return nil
}

// WritableFlag is a WriteSafeHandler that is only the switch, for a session saved by
// something other than WriteSafeSessionHandler (Gopal's session.Manager): the saver checks
// IsSessionWritable before writing. The zero value is writable.
type WritableFlag struct {
	mu          sync.Mutex
	notWritable bool
}

// IsSessionWritable is isSessionWritable().
func (f *WritableFlag) IsSessionWritable() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.notWritable
}

// SetSessionWritable is setSessionWritable().
func (f *WritableFlag) SetSessionWritable(flag bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notWritable = !flag
}
