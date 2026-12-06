// Ported from Drupal 11.4.14 the base class YamlTestBase (inherited by core/tests/Drupal/Tests/Component/Serialization/YamlPeclTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// YamlTestBase_providerDecodeTests_manual ports the data provider:
//
//	public static function providerDecodeTests() {
//	    $data = [
//	      // NULL files.
//	      ['', NULL],
//	      ["\n", NULL],
//	      ["---\n...\n", NULL],
//
//	      // Node anchors.
//	      [
//	        "
//	jquery.ui:
//	  version: &jquery_ui 1.10.2
//
//	jquery.ui.accordion:
//	  version: *jquery_ui
//	",
//	        [
//	          'jquery.ui' => [
//	            'version' => '1.10.2',
//	          ],
//	          'jquery.ui.accordion' => [
//	            'version' => '1.10.2',
//	          ],
//	        ],
//	      ],
//	    ];
//
//	    // 1.2 Bool values.
//	    foreach (static::providerBoolTest() as $test) {
//	      $data[] = ['bool: ' . $test[0], ['bool' => $test[1]]];
//	    }
//	    $data = array_merge($data, static::providerBoolTest());
//
//	    return $data;
//	  }
func YamlTestBase_providerDecodeTests_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

var _ testing.TB // keeps the import while this file holds only providers
