package utility_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// phpZlibCases are SHA-256 sums of gzcompress($data, $level) ("gz9": gzencode($data, 9))
// from PHP 8.4 with zlib 1.2.13 (the reference site's image), for short strings and
// for files of the Drupal 11.4.14 tree (the 1 MB CKEditor bundle slides the window).
var phpZlibCases = []struct{ input, level, sum string }{
	{"s0", "-1", "aca503def43dc086a5aaa5c3d6f86bcbbc2aa6a80007ddea4a81bce2b376fceb"},
	{"s0", "1", "09d469dfeeaf4c436fd3f80ba7e168bcc34e5050993b5da3c8416fbae680f18f"},
	{"s0", "4", "4124a9b34347a1f878716df4f671e438e6eb308f70838b5e6c48c3eae46d1c23"},
	{"s0", "9", "b171e283c6145acf2b923098dbbc40ffc39b4f1db0212928f9869747376c4ac8"},
	{"s0", "gz9", "f61f27bd17de546264aa58f40f3aafaac7021e0ef69c17f6b1b4cd7664a037ec"},
	{"s1", "-1", "8ecacf17e3a7f86d1b03a3012ce1270e80b2a8468ad3942580a4c85c6231414e"},
	{"s1", "1", "8697003ea5c8f20f906cf3e1c5a02071cd8030421091c335812e8c3555cd673c"},
	{"s1", "4", "713ac2c2c11b299a2e2b9c7bf3477b3aba354196be64f0427236a0160cca23a8"},
	{"s1", "9", "324b3f61040f09ab50dce3ff0cf1d3f19cbbe001e8360bdbf3ec4c04f2e4191b"},
	{"s1", "gz9", "394e0a2720b246cfcf432e6c69f453c58fbfbfbe3286fd2258e162a9cf0a5c95"},
	{"s2", "-1", "b233319cdc16ba2e8f49b99a48ee3afa3590492753a267803765823508d2868f"},
	{"s2", "1", "2e43835cde0efd5a2b4d510e11da420daa81a67512d472ead03b19be2a52b4fd"},
	{"s2", "4", "2a5a583684a6c604211722d8c655e2242e30cacc57adcc508a87a0326cf9b128"},
	{"s2", "9", "b78e042d5eec1b7e9c31d245e084027088229fe0d1131685c2473ae62c381e07"},
	{"s2", "gz9", "a0db780339d706da62f35bfafa2cbd96f4a56bfd92eda749d6eb96f8485590fb"},
	{"s3", "-1", "486fad40634ccba5bc340ce2386c62c209c50a0ed3b0178dfa775dc0e47497dd"},
	{"s3", "1", "a7c67b53a9fa26225ff62509ced5ad416a56425126c27dbbf3666cc87b6946f4"},
	{"s3", "4", "32b30181e61bb09bb7373ce927ce2fdc5fcedbaffc168625916f8c58ad3d7517"},
	{"s3", "9", "2b7384bf696aaa28a61920360858fa1278bb5a4e4a1300e6eebd16f502842f57"},
	{"s3", "gz9", "65c66a593925757820289c20d24963cb63abe5f0ccd42468fcbfd62faa2f5697"},
	{"s4", "-1", "3c60a37932175a92ef296b98854e8b8d47a7c165f433fc5376e2c99debe981bd"},
	{"s4", "1", "6fcf1204f61cdea56ab26f2a11b7046764f0b4b76243d4cea1d3aaa475de974a"},
	{"s4", "4", "a54261d999143ebbc1df0f645b92088fe903bde0fa78c906b05d08f15a1e94b4"},
	{"s4", "9", "71abac114c75730edc9e68cac453df6c79fb2ea619aca00e4504ce6e1b087fff"},
	{"s4", "gz9", "2ce86f4167301a87a47fc4e31041cde4b1871e8f5f51ffd56f0b55affb095d2b"},
	{"core/misc/drupal.js", "-1", "ef6d4d15b09e9f81a41a3f1ad620f16784e4660e94a73e295f05ea2bd2c07fbf"},
	{"core/misc/drupal.js", "1", "7eeaf4efbc0ad5cdc12da58966c94c920edaaf491dde882a5475e80d224226fa"},
	{"core/misc/drupal.js", "4", "406c7021c53c284ac3b07a827d2bdcc0799b1cf92caab7e7f2684bb1e8b60c36"},
	{"core/misc/drupal.js", "9", "7bf2a003a786d0b94509e7a570ef0a776c586544a28a2dc916f49c8dd2f5cc75"},
	{"core/misc/drupal.js", "gz9", "6c436e1a3757b3c3dcdc75ed7c59d083380a7e34d1c667207585e0c35324c7d3"},
	{"core/themes/claro/css/base/elements.css", "-1", "c64d57dec11dc7f30c415423b0615a36c5618c12b200c719cc8d2f8021024716"},
	{"core/themes/claro/css/base/elements.css", "1", "d4f0131e8d6a589ad7aabb744b574665079fca4b268c3ad97268feeb042050f0"},
	{"core/themes/claro/css/base/elements.css", "4", "8eba68bfd980ac3128e4cf292477e863df9a66fa8b2c7b1544878edb3020675f"},
	{"core/themes/claro/css/base/elements.css", "9", "7fe9341d0c13e2f4d57083b6c3d684dde82dbe609233349f51778390a95923e6"},
	{"core/themes/claro/css/base/elements.css", "gz9", "1444028b07d103efee12b1117f03ad52b15ef7a44fcfe1a06c0672af5a25735a"},
	{"core/assets/vendor/jquery/jquery.js", "-1", "db111fbf7fba11faf46e4cccac34f08cc8ef8d149fb6cc1db48933143683984d"},
	{"core/assets/vendor/jquery/jquery.js", "1", "98cbed3ef344d661752592f098d7e1b3e148bd95fbf745f7d45a867bbcf1a0de"},
	{"core/assets/vendor/jquery/jquery.js", "4", "b972df7812a362a09f2259630cfa646f5c82344080f89157909d8d78a0465da2"},
	{"core/assets/vendor/jquery/jquery.js", "9", "a2360d4c3c2a6146da410880140ffd7caeaf74c5d87c0fc0d426aed7b46640e8"},
	{"core/assets/vendor/jquery/jquery.js", "gz9", "54f6ca50a6900d69e51b4309a99b4cf72ef3a088e5dc5e5f2aa45e526307db3b"},
	{"core/assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", "-1", "402c69c61278e214f5f3f0d7fc0c1b5f880687ec6326cf3d3c31d670825c668b"},
	{"core/assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", "1", "7534cc57bd311b2e4129fd32c46f27dab78164f5e44c90abe7afbcf9ddf1aadd"},
	{"core/assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", "4", "1837742c5f8d286b3a1cec4f7d5db809fd2da969f0c55db65170dea43869ee57"},
	{"core/assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", "9", "c3e233e668fea73ae50fd9d65545bf1970ddb2cc04747586a131d4142ceb46af"},
	{"core/assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", "gz9", "3efdd38e5d6b399c357bf2ed6cc32c0b1713f4f807fc1d8c02e25094453ab7a3"},
}

// TestGzCompressPHP checks GzCompress and GzEncode against PHP's bytes, and that Go's
// decoders read them back.
func TestGzCompressPHP(t *testing.T) {
	root := testkit.DrupalRoot(t)
	strs := map[string]string{
		"s0": "",
		"s1": "a",
		"s2": "claro/global-styling,core/drupal.reset-appearance,core/normalize",
		"s3": "claro/drupal.nav-tabs,core/drupal.message,core/drupal.touchevents-test",
		"s4": strings.Repeat("abcabcabd", 1000),
	}
	for _, c := range phpZlibCases {
		data, ok := strs[c.input]
		if !ok {
			b, err := os.ReadFile(filepath.Join(root, c.input))
			if err != nil {
				t.Fatal(err)
			}
			data = string(b)
		}
		var out []byte
		var r io.Reader
		var err error
		if c.level == "gz9" {
			out = utility.GzEncode([]byte(data), 9)
			r, err = gzip.NewReader(bytes.NewReader(out))
		} else {
			level := map[string]int{"-1": -1, "1": 1, "4": 4, "9": 9}[c.level]
			out = utility.GzCompress([]byte(data), level)
			r, err = zlib.NewReader(bytes.NewReader(out))
		}
		if err != nil {
			t.Errorf("%s level %s: %v", c.input, c.level, err)
			continue
		}
		back, err := io.ReadAll(r)
		if err != nil || string(back) != data {
			t.Errorf("%s level %s: does not decompress to the input (%v)", c.input, c.level, err)
		}
		sum := sha256.Sum256(out)
		if got := hex.EncodeToString(sum[:]); got != c.sum {
			t.Errorf("%s level %s: sha256 %s, PHP %s", c.input, c.level, got, c.sum)
		}
	}
}
