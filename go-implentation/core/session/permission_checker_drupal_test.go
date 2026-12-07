// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/PermissionCheckerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PermissionCheckerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->processor = $this->prophesize(AccessPolicyProcessorInterface::class);
//	  $this->checker = new PermissionChecker($this->processor->reveal());
//	  $this->account = $this->prophesize(AccountInterface::class)->reveal();
//	}
func PermissionCheckerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	permissionCheckerProcessor = &fakeAccessPolicyProcessor{results: map[sdk.Account]session.CalculatedPermissionsInterface{}}
	permissionChecker = session.NewPermissionChecker(permissionCheckerProcessor)
	permissionCheckerAccount = &permAccount{}
}

// PermissionCheckerTest_testHasPermission ports:
//
//	public function testHasPermission(): void {
//	  $calculated_permissions = new CalculatedPermissions(
//	    (new RefinableCalculatedPermissions())->addItem(
//	      new CalculatedPermissionsItem(['foo'])
//	    )
//	  );
//	  $this->processor->processAccessPolicies($this->account)->willReturn($calculated_permissions);
//	  $this->assertTrue($this->checker->hasPermission('foo', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('bar', $this->account));
//	}
func PermissionCheckerTest_testHasPermission(t *testing.T) {
	calculatedPermissions := session.NewCalculatedPermissions(
		session.NewRefinableCalculatedPermissions().AddItem(
			session.NewDrupalPermissionsItem([]string{"foo"}, false), false,
		),
	)
	permissionCheckerProcessor.results[permissionCheckerAccount] = calculatedPermissions

	assertHasPermission(t, true, "foo")
	assertHasPermission(t, false, "bar")
}

// PermissionCheckerTest_testHasPermissionEmpty ports:
//
//	public function testHasPermissionEmpty(): void {
//	  $calculated_permissions = new CalculatedPermissions(new RefinableCalculatedPermissions());
//	  $this->processor->processAccessPolicies($this->account)->willReturn($calculated_permissions);
//	  $this->assertFalse($this->checker->hasPermission('foo', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('bar', $this->account));
//	}
func PermissionCheckerTest_testHasPermissionEmpty(t *testing.T) {
	calculatedPermissions := session.NewCalculatedPermissions(session.NewRefinableCalculatedPermissions())
	permissionCheckerProcessor.results[permissionCheckerAccount] = calculatedPermissions

	assertHasPermission(t, false, "foo")
	assertHasPermission(t, false, "bar")
}

// PermissionCheckerTest_testHasPermissionMixed ports:
//
//	public function testHasPermissionMixed(): void {
//	  $calculated_permissions = new CalculatedPermissions(
//	    (new RefinableCalculatedPermissions())->addItem(
//	      new CalculatedPermissionsItem(['foo'])
//	    )->addItem(
//	      new CalculatedPermissionsItem(['bar'], identifier: 'other-identifier')
//	    )->addItem(
//	      new CalculatedPermissionsItem(['baz'], FALSE, 'other-scope', 'other-identifier')
//	    )
//	  );
//	  $this->processor->processAccessPolicies($this->account)->willReturn($calculated_permissions);
//	  $this->assertTrue($this->checker->hasPermission('foo', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('bar', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('baz', $this->account));
//	}
func PermissionCheckerTest_testHasPermissionMixed(t *testing.T) {
	calculatedPermissions := session.NewCalculatedPermissions(
		session.NewRefinableCalculatedPermissions().AddItem(
			session.NewDrupalPermissionsItem([]string{"foo"}, false), false,
		).AddItem(
			session.NewCalculatedPermissionsItem([]string{"bar"}, false, session.ScopeDrupal, "other-identifier"), false,
		).AddItem(
			session.NewCalculatedPermissionsItem([]string{"baz"}, false, "other-scope", "other-identifier"), false,
		),
	)
	permissionCheckerProcessor.results[permissionCheckerAccount] = calculatedPermissions

	assertHasPermission(t, true, "foo")
	assertHasPermission(t, false, "bar")
	assertHasPermission(t, false, "baz")
}

// PermissionCheckerTest_testHasPermissionOnlyContrib ports:
//
//	public function testHasPermissionOnlyContrib(): void {
//	  $calculated_permissions = new CalculatedPermissions(
//	    (new RefinableCalculatedPermissions())->addItem(
//	      new CalculatedPermissionsItem(['baz'], FALSE, 'other-scope', 'other-identifier')
//	    )
//	  );
//	  $this->processor->processAccessPolicies($this->account)->willReturn($calculated_permissions);
//	  $this->assertFalse($this->checker->hasPermission('foo', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('bar', $this->account));
//	  $this->assertFalse($this->checker->hasPermission('baz', $this->account));
//	}
func PermissionCheckerTest_testHasPermissionOnlyContrib(t *testing.T) {
	calculatedPermissions := session.NewCalculatedPermissions(
		session.NewRefinableCalculatedPermissions().AddItem(
			session.NewCalculatedPermissionsItem([]string{"baz"}, false, "other-scope", "other-identifier"), false,
		),
	)
	permissionCheckerProcessor.results[permissionCheckerAccount] = calculatedPermissions

	assertHasPermission(t, false, "foo")
	assertHasPermission(t, false, "bar")
	assertHasPermission(t, false, "baz")
}

// permissionChecker, permissionCheckerProcessor and permissionCheckerAccount are
// PermissionCheckerTest's $this->checker, $this->processor and $this->account.
var (
	permissionChecker          *session.PermissionChecker
	permissionCheckerProcessor *fakeAccessPolicyProcessor
	permissionCheckerAccount   sdk.Account
)

func assertHasPermission(t *testing.T, want bool, permission string) {
	t.Helper()
	got, err := permissionChecker.HasPermission(context.Background(), permission, permissionCheckerAccount)
	assert.NoError(t, err)
	assert.Same(t, want, got, permission)
}

// fakeAccessPolicyProcessor is the prophecy of AccessPolicyProcessorInterface:
// processAccessPolicies($account) returns what was set for that account (NULL otherwise,
// which PHP's return type turns into a TypeError; here an empty set). calls counts the
// calls by account.
type fakeAccessPolicyProcessor struct {
	results map[sdk.Account]session.CalculatedPermissionsInterface
	calls   map[sdk.Account]int
}

func (p *fakeAccessPolicyProcessor) ProcessAccessPolicies(_ context.Context, account sdk.Account, scope string) (session.CalculatedPermissionsInterface, error) {
	if p.calls == nil {
		p.calls = map[sdk.Account]int{}
	}
	p.calls[account]++
	if r, ok := p.results[account]; ok && (scope == session.ScopeDrupal || scope == "") {
		return r, nil
	}
	return session.NewCalculatedPermissions(session.NewRefinableCalculatedPermissions()), nil
}
