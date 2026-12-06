// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Transliteration/PhpTransliterationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package transliteration_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}
