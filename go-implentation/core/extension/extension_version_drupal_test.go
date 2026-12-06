// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionVersionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// keyedCases is ExtensionVersionTest::createKeyedTestCases(): each argument is its own
// data set name.
func keyedCases(args ...string) []testkit.Case {
	out := make([]testkit.Case, len(args))
	for i, a := range args {
		out[i] = testkit.Case{Name: a, Args: testkit.Args{a}}
	}
	return out
}

// optional turns a (value, ok) pair into PHP's string|NULL.
func optional(v string, ok bool) any {
	if !ok {
		return nil
	}
	return v
}

func parseVersion(t *testing.T, v string) *extension.Version {
	t.Helper()
	version, err := extension.ParseVersion(v)
	if err != nil {
		t.Fatal(err)
	}
	return version
}

// ExtensionVersionTest_testGetMajorVersion ports:
//
//	#[DataProvider('providerVersionInfos')]
//	public function testGetMajorVersion(string $version, array $expected_version_info): void {
//	  $version = ExtensionVersion::createFromVersionString($version);
//	  $this->assertSame($expected_version_info['major'], $version->getMajorVersion());
//	}
func ExtensionVersionTest_testGetMajorVersion(t *testing.T, a testkit.Args) {
	want := testkit.ToArray(a.Get(1, nil))
	assert.Same(t, want.Value("major"), any(parseVersion(t, a.Str(0)).Major()))
}

// ExtensionVersionTest_testGetMinorVersion ports:
//
//	#[DataProvider('providerVersionInfos')]
//	public function testGetMinorVersion(string $version, array $expected_version_info): void {
//	  $version = ExtensionVersion::createFromVersionString($version);
//	  $this->assertSame($expected_version_info['minor'], $version->getMinorVersion());
//	}
func ExtensionVersionTest_testGetMinorVersion(t *testing.T, a testkit.Args) {
	want := testkit.ToArray(a.Get(1, nil))
	assert.Same(t, want.Value("minor"), optional(parseVersion(t, a.Str(0)).Minor()))
}

// ExtensionVersionTest_testGetVersionExtra ports:
//
//	#[DataProvider('providerVersionInfos')]
//	public function testGetVersionExtra(string $version, array $expected_version_info): void {
//	  $version = ExtensionVersion::createFromVersionString($version);
//	  $this->assertSame($expected_version_info['extra'], $version->getVersionExtra());
//	}
func ExtensionVersionTest_testGetVersionExtra(t *testing.T, a testkit.Args) {
	want := testkit.ToArray(a.Get(1, nil))
	assert.Same(t, want.Value("extra"), optional(parseVersion(t, a.Str(0)).Extra()))
}

// ExtensionVersionTest_testInvalidVersionNumber ports:
//
//	#[DataProvider('providerInvalidVersionNumber')]
//	public function testInvalidVersionNumber(string $version): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage("Unexpected version number in: $version");
//	  ExtensionVersion::createFromVersionString($version);
//	}
func ExtensionVersionTest_testInvalidVersionNumber(t *testing.T, a testkit.Args) {
	_, err := extension.ParseVersion(a.Str(0))
	assert.ErrorIs(t, err, extension.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "Unexpected version number in: "+a.Str(0))
}

// ExtensionVersionTest_testInvalidVersionCorePrefix ports:
//
//	#[DataProvider('providerInvalidVersionCorePrefix')]
//	public function testInvalidVersionCorePrefix(string $version): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage("Unexpected version core prefix in $version. The only core prefix expected in \Drupal\Core\Extension\ExtensionVersion is: 8.x-");
//	  ExtensionVersion::createFromVersionString($version);
//	}
func ExtensionVersionTest_testInvalidVersionCorePrefix(t *testing.T, a testkit.Args) {
	_, err := extension.ParseVersion(a.Str(0))
	assert.ErrorIs(t, err, extension.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "Unexpected version core prefix in "+a.Str(0)+`. The only core prefix expected in \Drupal\Core\Extension\ExtensionVersion is: 8.x-`)
}

// ExtensionVersionTest_testInvalidBranchCorePrefix ports:
//
//	#[DataProvider('providerInvalidBranchCorePrefix')]
//	public function testInvalidBranchCorePrefix(string $branch): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage("Unexpected version core prefix in {$branch}0. The only core prefix expected in \Drupal\Core\Extension\ExtensionVersion is: 8.x-");
//	  ExtensionVersion::createFromSupportBranch($branch);
//	}
func ExtensionVersionTest_testInvalidBranchCorePrefix(t *testing.T, a testkit.Args) {
	_, err := extension.ParseSupportBranch(a.Str(0))
	assert.ErrorIs(t, err, extension.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "Unexpected version core prefix in "+a.Str(0)+`0. The only core prefix expected in \Drupal\Core\Extension\ExtensionVersion is: 8.x-`)
}

// ExtensionVersionTest_testCreateFromSupportBranch ports:
//
//	#[DataProvider('providerCreateFromSupportBranch')]
//	public function testCreateFromSupportBranch(string $branch, string $expected_major): void {
//	  $version = ExtensionVersion::createFromSupportBranch($branch);
//	  $this->assertInstanceOf(ExtensionVersion::class, $version);
//	  $this->assertSame($expected_major, $version->getMajorVersion());
//	  // Version extra can't be determined from a branch.
//	  $this->assertNull($version->getVersionExtra());
//	}
func ExtensionVersionTest_testCreateFromSupportBranch(t *testing.T, a testkit.Args) {
	v, err := extension.ParseSupportBranch(a.Str(0))
	assert.NoError(t, err)
	assert.Same(t, a.Str(1), v.Major())
	// Version extra can't be determined from a branch.
	assert.Nil(t, optional(v.Extra()))
}

// ExtensionVersionTest_testInvalidBranch ports:
//
//	#[DataProvider('provideInvalidBranch')]
//	public function testInvalidBranch(string $branch): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage("Invalid support branch: $branch");
//	  ExtensionVersion::createFromSupportBranch($branch);
//	}
func ExtensionVersionTest_testInvalidBranch(t *testing.T, a testkit.Args) {
	_, err := extension.ParseSupportBranch(a.Str(0))
	assert.ErrorIs(t, err, extension.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "Invalid support branch: "+a.Str(0))
}

// ExtensionVersionTest_provideInvalidBranch_manual ports the data provider:
//
//	public static function provideInvalidBranch(): array {
//	  return self::createKeyedTestCases([
//	    '8.x-1.0',
//	    '8.x-2.x',
//	    '2.x-1.0',
//	    '1.1',
//	    '1.x',
//	    '1.1.x',
//	    '1.1.1',
//	    '1.1.1.1',
//	  ]);
//	}
func ExtensionVersionTest_provideInvalidBranch_manual() []testkit.Case {
	return keyedCases("8.x-1.0", "8.x-2.x", "2.x-1.0", "1.1", "1.x", "1.1.x", "1.1.1", "1.1.1.1")
}

// ExtensionVersionTest_providerInvalidBranchCorePrefix_manual ports the data provider:
//
//	public static function providerInvalidBranchCorePrefix(): array {
//	  return static::createKeyedTestCases([
//	    '6.x-1.',
//	    '7.x-1.',
//	    '9.x-1.',
//	    '10.x-1.',
//	  ]);
//	}
func ExtensionVersionTest_providerInvalidBranchCorePrefix_manual() []testkit.Case {
	return keyedCases("6.x-1.", "7.x-1.", "9.x-1.", "10.x-1.")
}

// ExtensionVersionTest_providerInvalidVersionCorePrefix_manual ports the data provider:
//
//	public static function providerInvalidVersionCorePrefix(): array {
//	  return static::createKeyedTestCases([
//	    '6.x-1.0',
//	    '7.x-1.x',
//	    '9.x-1.x',
//	    '10.x-1.x',
//	  ]);
//	}
func ExtensionVersionTest_providerInvalidVersionCorePrefix_manual() []testkit.Case {
	return keyedCases("6.x-1.0", "7.x-1.x", "9.x-1.x", "10.x-1.x")
}

// ExtensionVersionTest_providerInvalidVersionNumber_manual ports the data provider:
//
//	public static function providerInvalidVersionNumber(): array {
//	  return static::createKeyedTestCases([
//	    '',
//	    '8',
//	    'x',
//	    'xx',
//	    '8.x-',
//	    '8.x',
//	    '.x',
//	    '.0',
//	    '.1',
//	    '.1.0',
//	    '1.0.',
//	    'x.1',
//	    '1.x.0',
//	    '1.1.x',
//	    '1.1.x-extra',
//	    'x.1.1',
//	    '1.1.1.1',
//	    '1.1.1.0',
//	  ]);
//	}
func ExtensionVersionTest_providerInvalidVersionNumber_manual() []testkit.Case {
	return keyedCases("", "8", "x", "xx", "8.x-", "8.x", ".x", ".0", ".1", ".1.0", "1.0.", "x.1", "1.x.0", "1.1.x", "1.1.x-extra", "x.1.1", "1.1.1.1", "1.1.1.0")
}
