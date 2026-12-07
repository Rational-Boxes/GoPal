// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/AccountProxyTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// accountProxyDispatcher is the prophesized EventDispatcherInterface.
type accountProxyDispatcher struct{}

func (accountProxyDispatcher) Dispatch(event any, _ string) any { return event }

// accountProxyAccount is a prophesized AccountInterface (or UserSession): only the
// methods the test stubs answer; the rest return zero values, as a prophecy does.
type accountProxyAccount struct {
	session.UserSession
	id    int64
	roles map[string]bool
}

func (a *accountProxyAccount) ID() int64               { return a.id }
func (a *accountProxyAccount) HasRole(rid string) bool { return a.roles[rid] }

// AccountProxyTest_testId ports:
//
//	public function testId(): void {
//	  $dispatcher = $this->prophesize(EventDispatcherInterface::class);
//	  $dispatcher->dispatch(Argument::any(), Argument::any())->willReturn(new Event());
//	  $account_proxy = new AccountProxy($dispatcher->reveal());
//	  $this->assertSame(0, $account_proxy->id());
//	  $account_proxy->setInitialAccountId(1);
//	  $this->assertFalse(\Drupal::hasContainer());
//	  // If the following call loaded the user entity it would call
//	  // AccountProxy::loadUserEntity() which would fail because the container
//	  // does not exist.
//	  $this->assertSame(1, $account_proxy->id());
//	  $current_user = $this->prophesize(AccountInterface::class);
//	  $current_user->id()->willReturn(2);
//	  $account_proxy->setAccount($current_user->reveal());
//	  $this->assertSame(2, $account_proxy->id());
//	}
func AccountProxyTest_testId(t *testing.T) {
	dispatcher := accountProxyDispatcher{}
	accountProxy := session.NewAccountProxy(dispatcher)
	assert.Same(t, int64(0), accountProxy.ID())
	assert.NoError(t, accountProxy.SetInitialAccountID(1))
	// adapt: \Drupal::hasContainer() has no Go counterpart; LoadUser is left nil, and
	// loading would show as a fallback to anonymous (id 0).
	// If the following call loaded the user entity it would call
	// AccountProxy::loadUserEntity() which would fail because the container
	// does not exist.
	assert.Same(t, int64(1), accountProxy.ID())
	currentUser := &accountProxyAccount{id: 2}
	accountProxy.SetAccount(currentUser)
	assert.Same(t, int64(2), accountProxy.ID())
}

// AccountProxyTest_testSetInitialAccountIdException ports:
//
//	public function testSetInitialAccountIdException(): void {
//	  $this->expectException(\LogicException::class);
//	  $dispatcher = $this->prophesize(EventDispatcherInterface::class);
//	  $dispatcher->dispatch(Argument::any(), Argument::any())->willReturn(new Event());
//	  $account_proxy = new AccountProxy($dispatcher->reveal());
//	  $current_user = $this->prophesize(AccountInterface::class);
//	  $account_proxy->setAccount($current_user->reveal());
//	  $account_proxy->setInitialAccountId(1);
//	}
func AccountProxyTest_testSetInitialAccountIdException(t *testing.T) {
	dispatcher := accountProxyDispatcher{}
	accountProxy := session.NewAccountProxy(dispatcher)
	currentUser := &accountProxyAccount{}
	accountProxy.SetAccount(currentUser)
	// adapt: expectException(\LogicException::class) is an error matching session.ErrLogic.
	assert.ErrorIs(t, accountProxy.SetInitialAccountID(1), session.ErrLogic)
}

// AccountProxyTest_testHasRole ports:
//
//	public function testHasRole(): void {
//	  $dispatcher = $this->prophesize(EventDispatcherInterface::class);
//	  $dispatcher->dispatch(Argument::any(), Argument::any())->willReturn(new Event());
//	  $account_proxy = new AccountProxy($dispatcher->reveal());
//	  $this->assertTrue($account_proxy->hasRole(RoleInterface::ANONYMOUS_ID));
//
//	  $current_user = $this->prophesize(UserSession::class);
//	  $current_user->id()->willReturn(2);
//	  $current_user->hasRole(RoleInterface::AUTHENTICATED_ID)->willReturn(TRUE);
//	  $account_proxy->setAccount($current_user->reveal());
//	  $this->assertTrue($account_proxy->hasRole(RoleInterface::AUTHENTICATED_ID));
//	}
func AccountProxyTest_testHasRole(t *testing.T) {
	dispatcher := accountProxyDispatcher{}
	accountProxy := session.NewAccountProxy(dispatcher)
	assert.True(t, accountProxy.HasRole(session.AnonymousRole))

	currentUser := &accountProxyAccount{id: 2, roles: map[string]bool{session.AuthenticatedRole: true}}
	accountProxy.SetAccount(currentUser)
	assert.True(t, accountProxy.HasRole(session.AuthenticatedRole))
}
