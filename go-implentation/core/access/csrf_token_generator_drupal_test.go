// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/CsrfTokenGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CsrfTokenGeneratorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->privateKey = $this->getMockBuilder('Drupal\Core\PrivateKey')
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['get'])
//	    ->getMock();
//
//	  $this->sessionMetadata = $this->getMockBuilder('Drupal\Core\Session\MetadataBag')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $settings = [
//	    'hash_salt' => $this->randomMachineName(),
//	  ];
//
//	  new Settings($settings);
//
//	  $this->generator = new CsrfTokenGenerator($this->privateKey, $this->sessionMetadata);
//	}
func CsrfTokenGeneratorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// A mock's unconfigured get() returns NULL ("").
	csrfPrivateKey = &fakePrivateKey{}
	csrfSessionMetadata = &fakeMetadataBag{}
	// adapt: `new Settings($settings)` sets PHP's process-wide instance; Gopal passes the
	// site's Settings to the generator.
	csrfSettings = site.New(phparray.Of("hash_salt", testkit.RandomMachineName(t, 8)), site.Options{})
	csrfGenerator = access.NewCsrfTokenGenerator(csrfPrivateKey, csrfSessionMetadata, csrfSettings)
}

// CsrfTokenGeneratorTest_testGet ports:
//
//	public function testGet(): void {
//	  $this->setupDefaultExpectations();
//
//	  $this->assertIsString($this->generator->get());
//	  $this->assertNotSame($this->generator->get(), $this->generator->get($this->randomMachineName()));
//	  $this->assertNotSame($this->generator->get($this->randomMachineName()), $this->generator->get($this->randomMachineName()));
//	}
func CsrfTokenGeneratorTest_testGet(t *testing.T) {
	setupDefaultExpectations()
	// assertIsString: Go's type.
	assert.NotEqual(t, "", csrfGet(t, csrfGenerator, ""))
	assert.NotEqual(t, csrfGet(t, csrfGenerator, ""), csrfGet(t, csrfGenerator, testkit.RandomMachineName(t, 8)))
	assert.NotEqual(t, csrfGet(t, csrfGenerator, testkit.RandomMachineName(t, 8)), csrfGet(t, csrfGenerator, testkit.RandomMachineName(t, 8)))
}

// CsrfTokenGeneratorTest_testGenerateSeedOnGet ports:
//
//	public function testGenerateSeedOnGet(): void {
//	  $key = Crypt::randomBytesBase64();
//	  $this->privateKey->expects($this->any())
//	    ->method('get')
//	    ->willReturn($key);
//
//	  $this->sessionMetadata->expects($this->once())
//	    ->method('getCsrfTokenSeed')
//	    ->willReturn(NULL);
//
//	  $this->sessionMetadata->expects($this->once())
//	    ->method('setCsrfTokenSeed')
//	    ->with($this->isString());
//
//	  $this->assertIsString($this->generator->get());
//	}
func CsrfTokenGeneratorTest_testGenerateSeedOnGet(t *testing.T) {
	csrfPrivateKey.key = utility.RandomBytesBase64(32)
	// getCsrfTokenSeed() returns NULL.
	csrfSessionMetadata.seed = ""

	assert.NotEqual(t, "", csrfGet(t, csrfGenerator, ""))
	// expects($this->once()) on getCsrfTokenSeed() and setCsrfTokenSeed($this->isString()).
	assert.Equal(t, 1, csrfSessionMetadata.gets, "getCsrfTokenSeed() calls")
	assert.Equal(t, 1, len(csrfSessionMetadata.sets), "setCsrfTokenSeed() calls")
}

// CsrfTokenGeneratorTest_testValidate ports:
//
//	public function testValidate(): void {
//	  $this->setupDefaultExpectations();
//
//	  $token = $this->generator->get();
//	  $this->assertTrue($this->generator->validate($token));
//	  $this->assertFalse($this->generator->validate($token, 'foo'));
//
//	  $token = $this->generator->get('bar');
//	  $this->assertTrue($this->generator->validate($token, 'bar'));
//	}
func CsrfTokenGeneratorTest_testValidate(t *testing.T) {
	setupDefaultExpectations()

	token := csrfGet(t, csrfGenerator, "")
	assert.True(t, csrfValidate(t, token, ""))
	assert.False(t, csrfValidate(t, token, "foo"))

	token = csrfGet(t, csrfGenerator, "bar")
	assert.True(t, csrfValidate(t, token, "bar"))
}

// CsrfTokenGeneratorTest_testValidateParameterTypes ports:
//
//	#[DataProvider('providerTestValidateParameterTypes')]
//	public function testValidateParameterTypes($token, $value): void {
//	  $this->setupDefaultExpectations();
//
//	  // The following check might throw PHP fatal errors and notices, so we
//	  // disable error assertions.
//	  set_error_handler(function () {
//	    return TRUE;
//	  });
//	  $this->assertFalse($this->generator->validate($token, $value));
//	  restore_error_handler();
//	}
func CsrfTokenGeneratorTest_testValidateParameterTypes(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "validate() takes a string token in Go; PHP's array, boolean and integer tokens cannot be passed")
}

// CsrfTokenGeneratorTest_testInvalidParameterTypes ports:
//
//	#[DataProvider('providerTestInvalidParameterTypes')]
//	public function testInvalidParameterTypes($token, $value = ''): void {
//	  $this->setupDefaultExpectations();
//
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->generator->validate($token, $value);
//	}
func CsrfTokenGeneratorTest_testInvalidParameterTypes(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "validate() takes string arguments in Go; the non-scalar values that make Crypt::hmacBase64() throw cannot be passed")
}

// CsrfTokenGeneratorTest_testGetWithNoHashSalt ports:
//
//	public function testGetWithNoHashSalt(): void {
//	  // Update settings with no hash salt.
//	  new Settings([]);
//	  $generator = new CsrfTokenGenerator($this->privateKey, $this->sessionMetadata);
//	  $this->expectException(\RuntimeException::class);
//	  $generator->get();
//	}
func CsrfTokenGeneratorTest_testGetWithNoHashSalt(t *testing.T) {
	// Update settings with no hash salt.
	generator := access.NewCsrfTokenGenerator(csrfPrivateKey, csrfSessionMetadata, site.New(phparray.New(), site.Options{}))
	_, err := generator.Get(context.Background(), "")
	// expectException(\RuntimeException::class).
	assert.ErrorIs(t, err, site.ErrMissingHashSalt)
}

// fakePrivateKey is the PrivateKey mock (onlyMethods(['get'])).
type fakePrivateKey struct{ key string }

func (k *fakePrivateKey) Get() string { return k.key }

// fakeMetadataBag is the MetadataBag mock: getCsrfTokenSeed() returns seed (NULL is "") and
// the calls are counted.
type fakeMetadataBag struct {
	seed string
	gets int
	sets []string
}

func (b *fakeMetadataBag) CSRFTokenSeed() string {
	b.gets++
	return b.seed
}

func (b *fakeMetadataBag) SetCSRFTokenSeed(seed string) { b.sets = append(b.sets, seed) }

// CsrfTokenGeneratorTest's fixtures, set by setUp().
var (
	csrfGenerator       *access.CsrfTokenGenerator
	csrfPrivateKey      *fakePrivateKey
	csrfSessionMetadata *fakeMetadataBag
	csrfSettings        *site.Settings
)

// setupDefaultExpectations is CsrfTokenGeneratorTest::setupDefaultExpectations().

// csrfGet is $this->generator->get($value), failing on an exception.

func setupDefaultExpectations() {
	csrfPrivateKey.key = utility.RandomBytesBase64(32)
	csrfSessionMetadata.seed = utility.RandomBytesBase64(32)
}

func csrfGet(t *testing.T, g *access.CsrfTokenGenerator, value string) string {
	t.Helper()
	token, err := g.Get(context.Background(), value)
	assert.NoError(t, err)
	return token
}

func csrfValidate(t *testing.T, token, value string) bool {
	t.Helper()
	ok, err := csrfGenerator.Validate(context.Background(), token, value)
	assert.NoError(t, err)
	return ok
}
