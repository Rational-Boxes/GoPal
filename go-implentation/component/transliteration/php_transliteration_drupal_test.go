// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Transliteration/PhpTransliterationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package transliteration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/transliteration"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PhpTransliterationTest_testRemoveDiacritics ports:
//
//	#[DataProvider('providerTestPhpTransliterationRemoveDiacritics')]
//	public function testRemoveDiacritics($original, $expected): void {
//	  $transliterator_class = new PhpTransliteration();
//	  $result = $transliterator_class->removeDiacritics($original);
//	  $this->assertEquals($expected, $result);
//	}
func PhpTransliterationTest_testRemoveDiacritics(t *testing.T, a testkit.Args) {
	original, expected := a.Str(0), a.Str(1)
	transliteratorClass := transliteration.New("")
	result := transliteratorClass.RemoveDiacritics(original)
	assert.Equal(t, expected, result)
}

// PhpTransliterationTest_testPhpTransliteration ports:
//
//	#[DataProvider('providerTestPhpTransliteration')]
//	public function testPhpTransliteration(string $langcode, string $original, string $expected, string $unknown_character = '?', ?int $max_length = NULL): void {
//	  $transliterator_class = new PhpTransliteration();
//	  $actual = $transliterator_class->transliterate($original, $langcode, $unknown_character, $max_length);
//	  $this->assertSame($expected, $actual);
//	}
func PhpTransliterationTest_testPhpTransliteration(t *testing.T, a testkit.Args) {
	langcode, original, expected := a.Str(0), a.Str(1), a.Str(2)
	unknownCharacter := "?"
	if a.Has(3) {
		unknownCharacter = a.Str(3)
	}
	maxLength := 0 // adapt: PHP's NULL (no limit)
	if a.Has(4) && !a.IsNull(4) {
		maxLength = int(a.Int(4))
	}
	transliteratorClass := transliteration.New("")
	actual := transliteratorClass.Transliterate(original, langcode, unknownCharacter, maxLength)
	assert.Same(t, expected, actual)
}

// PhpTransliterationTest_testSafeInclude ports:
//
//	public function testSafeInclude(): void {
//	  // The overrides in the transliteration data directory transliterates 0x82
//	  // into "safe" but the overrides one directory higher transliterates the
//	  // same character into "security hole". So by using "../index" as the
//	  // language code we can test the ../ is stripped from the langcode.
//	  vfsStream::setup('transliteration', NULL, [
//	    'index.php' => '<?php $overrides = ["../index" => [0x82 => "security hole"]];',
//	    'dir' => [
//	      'index.php' => '<?php $overrides = ["../index" => [0x82 => "safe"]];',
//	    ],
//	  ]);
//	  $transliteration = new PhpTransliteration(vfsStream::url('transliteration/dir'));
//	  $transliterated = $transliteration->transliterate(chr(0xC2) . chr(0x82), '../index');
//	  $this->assertSame('safe', $transliterated);
//	}
func PhpTransliterationTest_testSafeInclude(t *testing.T) {
	// The overrides in the transliteration data directory transliterate 0x82
	// into "safe" but the overrides one directory higher transliterate the
	// same character into "security hole". So by using "../index" as the
	// language code we can test the ../ is stripped from the langcode.
	// adapt: vfsStream -> t.TempDir(); PHP override files -> <langcode>.json.
	root := t.TempDir()
	dir := filepath.Join(root, "dir")
	assert.NoError(t, os.Mkdir(dir, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "index.json"), []byte(`{"0x82": "security hole"}`), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"0x82": "safe"}`), 0o644))
	tr := transliteration.New(dir)
	transliterated := tr.Transliterate("\xC2\x82", "../index", "?", 0)
	assert.Same(t, "safe", transliterated)
}
