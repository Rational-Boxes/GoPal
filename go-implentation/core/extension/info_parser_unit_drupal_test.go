// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/InfoParserUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// InfoParserUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  // Use a fake DRUPAL_ROOT.
//	  $this->infoParser = new InfoParser('vfs:/');
//	}
func InfoParserUnitTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInfoParserNonExisting ports:
//
//	public function testInfoParserNonExisting(): void {
//	  vfsStream::setup('modules');
//	  $this->expectException('\Drupal\Core\Extension\InfoParserException');
//	  $this->expectExceptionMessage('Unable to parse vfs://modules/does_not_exist.info.txt as it does not exist');
//	  $this->infoParser->parse(vfsStream::url('modules') . '/does_not_exist.info.txt');
//	}
func InfoParserUnitTest_testInfoParserNonExisting(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInfoException ports:
//
//	#[DataProvider('providerInfoException')]
//	public function testInfoException($yaml, $expected_exception_message): void {
//
//	  vfsStream::setup('modules');
//	  vfsStream::create([
//	    'fixtures' => [
//	      "broken.info.txt" => $yaml,
//	      "broken-duplicate.info.txt" => $yaml,
//	    ],
//	  ]);
//
//	  try {
//	    $this->infoParser->parse(vfsStream::url("modules/fixtures/broken.info.txt"));
//	  }
//	  catch (InfoParserException $exception) {
//	    $this->assertSame("$expected_exception_message vfs://modules/fixtures/broken.info.txt", $exception->getMessage());
//	  }
//
//	  $this->expectException(InfoParserException::class);
//	  $this->expectExceptionMessage("$expected_exception_message vfs://modules/fixtures/broken-duplicate.info.txt");
//	  $this->infoParser->parse(vfsStream::url("modules/fixtures/broken-duplicate.info.txt"));
//	}
func InfoParserUnitTest_testInfoException(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInfoParserBroken ports:
//
//	public function testInfoParserBroken(): void {
//	    $broken_info = <<<BROKEN_INFO
//	# info.yml for testing broken YAML parsing exception handling.
//	name: File
//	type: module
//	description: 'Defines a file field type.'
//	package: Core
//	version: VERSION
//	core_version_requirement: '*'
//	dependencies::;;
//	  - field
//	BROKEN_INFO;
//
//	    vfsStream::setup('modules');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'broken.info.txt' => $broken_info,
//	      ],
//	    ]);
//	    $filename = vfsStream::url('modules/fixtures/broken.info.txt');
//	    $this->expectException('\Drupal\Core\Extension\InfoParserException');
//	    $this->expectExceptionMessage('Unable to parse vfs://modules/fixtures/broken.info.txt');
//	    $this->infoParser->parse($filename);
//	  }
func InfoParserUnitTest_testInfoParserBroken(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testTestingPackageMissingCoreVersionRequirement ports:
//
//	public function testTestingPackageMissingCoreVersionRequirement(): void {
//	    $missing_core_version_requirement = <<<MISSING_CORE_VERSION_REQUIREMENT
//	# info.yml for testing core_version_requirement.
//	package: Testing
//	version: VERSION
//	type: module
//	name: Skynet
//	MISSING_CORE_VERSION_REQUIREMENT;
//
//	    vfsStream::setup('modules');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'missing_core_version_requirement.info.txt' => $missing_core_version_requirement,
//	      ],
//	    ]);
//	    $info_values = $this->infoParser->parse(vfsStream::url('modules/fixtures/missing_core_version_requirement.info.txt'));
//	    $this->assertSame($info_values['core_version_requirement'], \Drupal::VERSION);
//	  }
func InfoParserUnitTest_testTestingPackageMissingCoreVersionRequirement(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testFloatLikeVersion ports:
//
//	public function testFloatLikeVersion(): void {
//	    $float_like_version = <<<VERSION_TEST
//	core_version_requirement: '*'
//	name: 'Float-like version'
//	type: module
//	version: '1.0'
//	VERSION_TEST;
//
//	    vfsStream::setup('modules');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'float_like_version.info.txt' => $float_like_version,
//	      ],
//	    ]);
//	    $info_values = $this->infoParser->parse(vfsStream::url('modules/fixtures/float_like_version.info.txt'));
//	    $this->assertSame('1.0', $info_values['version'], 'Version that looks like a float should be a string');
//	  }
func InfoParserUnitTest_testFloatLikeVersion(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testFloatVersion ports:
//
//	#[IgnoreDeprecations]
//	  public function testFloatVersion(): void {
//	    $float_version = <<<VERSION_TEST
//	core_version_requirement: '*'
//	name: 'Float version'
//	type: module
//	version: 1.1
//	VERSION_TEST;
//
//	    vfsStream::setup('modules');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'float_version.info.txt' => $float_version,
//	      ],
//	    ]);
//	    $this->expectUserDeprecationMessage("Using a non-string as the 'version' value in vfs://modules/fixtures/float_version.info.txt is deprecated in drupal:11.4.0 and will be a fatal error in drupal:13.0.0. Instead, wrap the version value in single quotes. See https://www.drupal.org/node/3576311");
//
//	    $info_values = $this->infoParser->parse(vfsStream::url('modules/fixtures/float_version.info.txt'));
//	    $this->assertSame('1.1', $info_values['version'], 'Floating point version should be cast to a string');
//	  }
func InfoParserUnitTest_testFloatVersion(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInfoParserCommonInfo ports:
//
//	public function testInfoParserCommonInfo(): void {
//	    $common = <<<COMMON
//	core_version_requirement: '*'
//	name: common_test
//	type: module
//	description: 'testing info file parsing'
//	simple_string: 'A simple string'
//	version: "VERSION"
//	double_colon: dummyClassName::method
//	COMMON;
//
//	    vfsStream::setup('modules');
//
//	    foreach (['1', '2'] as $file_delta) {
//	      $filename = "common_test-$file_delta.info.txt";
//	      vfsStream::create([
//	        'fixtures' => [
//	          $filename => $common,
//	        ],
//	      ]);
//	      $info_values = $this->infoParser->parse(vfsStream::url("modules/fixtures/$filename"));
//	      $this->assertEquals('A simple string', $info_values['simple_string'], 'Simple string value was parsed correctly.');
//	      $this->assertEquals(\Drupal::VERSION, $info_values['version'], 'Constant value was parsed correctly.');
//	      $this->assertEquals('dummyClassName::method', $info_values['double_colon'], 'Value containing double-colon was parsed correctly.');
//	      $this->assertFalse($info_values['core_incompatible']);
//	    }
//	  }
func InfoParserUnitTest_testInfoParserCommonInfo(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInfoParserCoreInfo ports:
//
//	public function testInfoParserCoreInfo(): void {
//	    $common = <<<CORE
//	name: core_test
//	type: module
//	version: "VERSION"
//	description: 'testing info file parsing'
//	CORE;
//
//	    vfsStream::setup('core');
//
//	    $filename = "core_test.info.txt";
//	    vfsStream::create([
//	      'fixtures' => [
//	        $filename => $common,
//	      ],
//	    ]);
//	    $info_values = $this->infoParser->parse(vfsStream::url("core/fixtures/$filename"));
//	    $this->assertEquals(\Drupal::VERSION, $info_values['version'], 'Constant value was parsed correctly.');
//	    $this->assertFalse($info_values['core_incompatible']);
//	    $this->assertEquals(\Drupal::VERSION, $info_values['core_version_requirement']);
//	  }
func InfoParserUnitTest_testInfoParserCoreInfo(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testCoreIncompatibility ports:
//
//	#[DataProvider('providerCoreIncompatibility')]
//	  public function testCoreIncompatibility($test_case, $constraint, $expected): void {
//	    $core_incompatibility = <<<CORE_INCOMPATIBILITY
//	core_version_requirement: $constraint
//	name: common_test
//	type: module
//	description: 'testing info file parsing'
//	simple_string: 'A simple string'
//	version: "VERSION"
//	double_colon: dummyClassName::method
//	CORE_INCOMPATIBILITY;
//
//	    vfsStream::setup('modules');
//	    foreach (['1', '2'] as $file_delta) {
//	      $filename = "core_incompatible-$test_case-$file_delta.info.txt";
//	      vfsStream::create([
//	        'fixtures' => [
//	          $filename => $core_incompatibility,
//	        ],
//	      ]);
//	      $info_values = $this->infoParser->parse(vfsStream::url("modules/fixtures/$filename"));
//	      $this->assertSame($expected, $info_values['core_incompatible'], "core_incompatible correct in file: $filename");
//	    }
//	  }
func InfoParserUnitTest_testCoreIncompatibility(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testProfile ports:
//
//	public function testProfile(): void {
//	    $profile = <<<PROFILE_TEST
//	core_version_requirement: '*'
//	name: The Perfect Profile
//	type: profile
//	description: 'This profile makes Drupal perfect. You should have no complaints.'
//	PROFILE_TEST;
//
//	    vfsStream::setup('profiles');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'invalid_profile.info.txt' => $profile,
//	      ],
//	    ]);
//	    $info = $this->infoParser->parse(vfsStream::url('profiles/fixtures/invalid_profile.info.txt'));
//	    $this->assertFalse($info['core_incompatible']);
//	  }
func InfoParserUnitTest_testProfile(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testUnparsableCoreVersionRequirement ports:
//
//	public function testUnparsableCoreVersionRequirement(): void {
//	    $unparsable_core_version_requirement = <<<UNPARSABLE_CORE_VERSION_REQUIREMENT
//	# info.yml for testing invalid core_version_requirement value.
//	name: Not this module
//	description: 'Not the module you are looking for.'
//	package: Core
//	type: module
//	version: VERSION
//	core_version_requirement: not-this-version
//	UNPARSABLE_CORE_VERSION_REQUIREMENT;
//
//	    vfsStream::setup('modules');
//	    vfsStream::create([
//	      'fixtures' => [
//	        'unparsable_core_version_requirement.info.txt' => $unparsable_core_version_requirement,
//	      ],
//	    ]);
//	    $this->expectException(InfoParserException::class);
//	    $this->expectExceptionMessage("The 'core_version_requirement' constraint (not-this-version) is not a valid value in vfs://modules/fixtures/unparsable_core_version_requirement.info.txt");
//	    $this->infoParser->parse(vfsStream::url('modules/fixtures/unparsable_core_version_requirement.info.txt'));
//	  }
func InfoParserUnitTest_testUnparsableCoreVersionRequirement(t *testing.T) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testValidLifecycle ports:
//
//	#[DataProvider('providerValidLifecycle')]
//	  public function testValidLifecycle($lifecycle, $expected): void {
//	    $info = <<<INFO
//	package: Core
//	core_version_requirement: '*'
//	version: VERSION
//	type: module
//	name: Module for That
//	INFO;
//	    if (!empty($lifecycle)) {
//	      $info .= "\nlifecycle: $lifecycle\n";
//	    }
//	    if (in_array($lifecycle, [ExtensionLifecycle::DEPRECATED, ExtensionLifecycle::OBSOLETE], TRUE)) {
//	      $info .= "\nlifecycle_link: http://example.com\n";
//	    }
//	    vfsStream::setup('modules');
//	    $filename = "lifecycle-$lifecycle.info.yml";
//	    vfsStream::create([
//	      'fixtures' => [
//	        $filename => $info,
//	      ],
//	    ]);
//	    $info_values = $this->infoParser->parse(vfsStream::url("modules/fixtures/$filename"));
//	    $this->assertSame($expected, $info_values[ExtensionLifecycle::LIFECYCLE_IDENTIFIER]);
//	  }
func InfoParserUnitTest_testValidLifecycle(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testInvalidLifecycle ports:
//
//	#[DataProvider('providerInvalidLifecycle')]
//	  public function testInvalidLifecycle($lifecycle, $exception_message): void {
//	    $info = <<<INFO
//	package: Core
//	core_version_requirement: '*'
//	version: VERSION
//	type: module
//	name: Module for That
//	INFO;
//	    $info .= "\nlifecycle: $lifecycle\n";
//	    vfsStream::setup('modules');
//	    $filename = "lifecycle-$lifecycle.info.txt";
//	    vfsStream::create([
//	      'fixtures' => [
//	        $filename => $info,
//	      ],
//	    ]);
//	    $this->expectException('\Drupal\Core\Extension\InfoParserException');
//	    $this->expectExceptionMessage($exception_message);
//	    $info_values = $this->infoParser->parse(vfsStream::url("modules/fixtures/$filename"));
//	    $this->assertEmpty($info_values);
//	  }
func InfoParserUnitTest_testInvalidLifecycle(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InfoParserUnitTest_testLifecycleLink ports:
//
//	#[DataProvider('providerLifecycleLink')]
//	  public function testLifecycleLink($lifecycle, $lifecycle_link = NULL, $exception_message = NULL): void {
//	    $info = <<<INFO
//	package: Core
//	core_version_requirement: '*'
//	version: VERSION
//	type: module
//	name: Module for That
//	lifecycle: $lifecycle
//	INFO;
//	    if (($lifecycle_link)) {
//	      $info .= "\nlifecycle_link: $lifecycle_link\n";
//	    }
//	    vfsStream::setup('modules');
//	    // Use a random file name to bypass the static caching in
//	    // \Drupal\Core\Extension\InfoParser.
//	    $random = $this->randomMachineName();
//	    $filename = "lifecycle-$random.info.yml";
//	    vfsStream::create([
//	      'fixtures' => [
//	        $filename => $info,
//	      ],
//	    ]);
//	    $path = vfsStream::url("modules/fixtures/$filename");
//	    if ($exception_message) {
//	      $this->expectException(InfoParserException::class);
//	      $this->expectExceptionMessage(sprintf($exception_message, $path));
//	    }
//	    $info_values = $this->infoParser->parse($path);
//	    $this->assertSame($lifecycle, $info_values[ExtensionLifecycle::LIFECYCLE_IDENTIFIER]);
//	  }
func InfoParserUnitTest_testLifecycleLink(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// InfoParserUnitTest_providerCoreIncompatibility_manual ports the data provider:
//
//	public static function providerCoreIncompatibility(): array {
//	  // Remove possible stability suffix to properly parse 11.0-dev.
//	  $version = preg_replace('/-dev$/', '', \Drupal::VERSION);
//	  [$major, $minor] = explode('.', $version, 2);
//
//	  $next_minor = $minor + 1;
//	  $next_major = $major + 1;
//	  return [
//	    'next_minor' => [
//	      'next_minor',
//	      "^$major.$next_minor",
//	      TRUE,
//	    ],
//	    'current_major_next_major' => [
//	      'current_major_next_major',
//	      "^$major || ^$next_major",
//	      FALSE,
//	    ],
//	    'previous_major_next_major' => [
//	      'previous_major_next_major',
//	      "^1 || ^$next_major",
//	      TRUE,
//	    ],
//	    'current_minor' => [
//	      'current_minor',
//	      "~$major.$minor",
//	      FALSE,
//	    ],
//	  ];
//	}
func InfoParserUnitTest_providerCoreIncompatibility_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}
