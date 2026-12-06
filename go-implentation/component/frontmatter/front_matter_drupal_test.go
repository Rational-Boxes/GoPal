// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FrontMatter/FrontMatterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package frontmatter_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/frontmatter"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// source is FrontMatterTest::SOURCE.
const source = "<div>Hello world</div>"

// createFrontMatterSource is FrontMatterTest::createFrontMatterSource(): yaml nil means no
// front matter block.
func createFrontMatterSource(t *testing.T, yaml *phparray.Array, content string) string {
	t.Helper()
	frontMatter := ""
	if yaml != nil {
		encoded := ""
		if yaml.Len() > 0 {
			y, err := serialization.YAMLEncode(yaml)
			assert.NoError(t, err)
			encoded = strings.TrimSpace(y) + "\n"
		}
		frontMatter = frontmatter.Separator + "\n" + encoded + frontmatter.Separator + "\n"
	}
	return frontMatter + content
}

// FrontMatterTest_testFrontMatterSerializerException ports:
//
//	public function testFrontMatterSerializerException(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('The $serializer parameter must reference a class that implements Drupal\Component\Serialization\SerializationInterface.');
//	  FrontMatter::create('', '');
//	}
func FrontMatterTest_testFrontMatterSerializerException(t *testing.T) {
	testkit.Skip(t, "PHP passes the serializer as a class name and asserts it implements SerializationInterface; Go's FrontMatter has no serializer parameter, so the wrong type cannot be passed.")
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
	src := "---\ncollection:\n-  key: foo\n  foo: bar\n---\n"
	_, err := frontmatter.New(src).Data()
	assert.ErrorIs(t, err, frontmatter.ErrParse)
	assert.ErrorContains(t, err, "An error occurred when attempting to parse front matter data on line 4")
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
	var yaml *phparray.Array
	if !a.IsNull(0) {
		yaml = testkit.ToArray(a.Get(0, nil))
	}
	line := a.Int(1)
	content := source
	if a.Has(2) {
		content = a.Str(2)
	}
	src := createFrontMatterSource(t, yaml, content)
	fm := frontmatter.New(src)
	gotContent, err := fm.Content()
	assert.NoError(t, err)
	assert.Equal(t, content, gotContent)
	want := yaml
	if want == nil {
		want = phparray.New() // $yaml ?? []
	}
	data, err := fm.Data()
	assert.NoError(t, err)
	assert.Equal(t, want, data)
	gotLine, err := fm.Line()
	assert.NoError(t, err)
	assert.Equal(t, line, int64(gotLine))
}
