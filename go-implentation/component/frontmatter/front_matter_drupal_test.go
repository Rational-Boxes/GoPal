// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FrontMatter/FrontMatterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package frontmatter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FrontMatterTest_testFrontMatterSerializerException ports:
//
//	public function testFrontMatterSerializerException(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('The $serializer parameter must reference a class that implements Drupal\Component\Serialization\SerializationInterface.');
//	  FrontMatter::create('', '');
//	}
func FrontMatterTest_testFrontMatterSerializerException(t *testing.T) {
	testkit.TODO(t)
}

// FrontMatterTest_testFrontMatterBroken ports:
//
//	public function testFrontMatterBroken(): void {
//	  $this->expectException(FrontMatterParseException::class);
//	  $this->expectExceptionMessage('An error occurred when attempting to parse front matter data on line 4');
//	  $source = "---\ncollection:\n-  key: foo\n  foo: bar\n---\n";
//	  FrontMatter::create($source)->getData();
//	}
func FrontMatterTest_testFrontMatterBroken(t *testing.T) {
	testkit.TODO(t)
}

// FrontMatterTest_testFrontMatterData ports:
//
//	#[DataProvider('providerFrontMatterData')]
//	public function testFrontMatterData($yaml, $line, $content = self::SOURCE): void {
//	  $source = static::createFrontMatterSource($yaml, $content);
//	  $frontMatter = FrontMatter::create($source);
//	  $this->assertEquals($content, $frontMatter->getContent());
//	  $this->assertEquals($yaml ?? [], $frontMatter->getData());
//	  $this->assertEquals($line, $frontMatter->getLine());
//	}
func FrontMatterTest_testFrontMatterData(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}
