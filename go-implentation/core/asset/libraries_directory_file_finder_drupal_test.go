// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibrariesDirectoryFileFinderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"io/fs"
	"testing/fstest"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
)

// LibrariesDirectoryFileFinderTest_testFind ports:
//
//	public function testFind(): void {
//	  // Place a library file in all the possible locations.
//	  $structure = [
//	    'sites' => [
//	      'example.com' => [
//	        'libraries' => [
//	          'third_party_library' => [
//	            'css' => [
//	              'example.css' => '/*Some css*/',
//	            ],
//	          ],
//	        ],
//	      ],
//	    ],
//	    'libraries' => [
//	      'third_party_library' => [
//	        'css' => [
//	          'example.css' => '/*Some css*/',
//	        ],
//	      ],
//	    ],
//	    'profiles' => [
//	      'library_testing' => [
//	        'libraries' => [
//	          'third_party_library' => [
//	            'css' => [
//	              'example.css' => '/*Some css*/',
//	            ],
//	          ],
//	        ],
//	      ],
//	    ],
//	  ];
//	  vfsStream::setup('root', NULL, $structure);
//
//	  $extension_list = $this->prophesize(ProfileExtensionList::class);
//	  $extension_list->getPath('library_testing')->willReturn('profiles/library_testing');
//
//	  $finder = new LibrariesDirectoryFileFinder('vfs://root', 'sites/example.com', $extension_list->reveal(), 'library_testing');
//
//	  // The site specific location is the first location used.
//	  $path = $finder->find('third_party_library/css/example.css');
//	  $this->assertEquals('sites/example.com/libraries/third_party_library/css/example.css', $path);
//
//	  // After removing the site specific location the root libraries folder
//	  // should be used.
//	  unlink('vfs://root/sites/example.com/libraries/third_party_library/css/example.css');
//	  $path = $finder->find('third_party_library/css/example.css');
//	  $this->assertEquals('libraries/third_party_library/css/example.css', $path);
//
//	  // The profile's libraries is now the only remaining location.
//	  unlink('vfs://root/libraries/third_party_library/css/example.css');
//	  $path = $finder->find('third_party_library/css/example.css');
//	  $this->assertEquals('profiles/library_testing/libraries/third_party_library/css/example.css', $path);
//
//	  // If the libraries file cannot be found FALSE is returned.
//	  unlink('vfs://root/profiles/library_testing/libraries/third_party_library/css/example.css');
//	  $this->assertFalse($finder->find('third_party_library/css/example.css'));
//
//	  // Test finding by the directory only. As all the directories still we'll
//	  // find the first location.
//	  $path = $finder->find('third_party_library');
//	  $this->assertEquals('sites/example.com/libraries/third_party_library', $path);
//	}
func LibrariesDirectoryFileFinderTest_testFind(t *testing.T) {
	// vfsStream keeps directories when their files go; MapFS lists them explicitly.
	dir := &fstest.MapFile{Mode: fs.ModeDir | 0o755}
	root := fstest.MapFS{
		"sites/example.com/libraries/third_party_library":                        dir,
		"sites/example.com/libraries/third_party_library/css":                    dir,
		"sites/example.com/libraries/third_party_library/css/example.css":        &fstest.MapFile{},
		"libraries/third_party_library/css/example.css":                          &fstest.MapFile{},
		"profiles/library_testing/libraries/third_party_library/css/example.css": &fstest.MapFile{},
	}
	finder := &asset.LibrariesDirectoryFileFinder{Root: root, SitePath: "sites/example.com", ProfilePath: "profiles/library_testing"}
	check := func(want string, wantOK bool, path string) {
		t.Helper()
		got, ok := finder.Find(path)
		if got != want || ok != wantOK {
			t.Errorf("find(%q) = %q, %v; want %q, %v", path, got, ok, want, wantOK)
		}
	}
	check("sites/example.com/libraries/third_party_library/css/example.css", true, "third_party_library/css/example.css")
	delete(root, "sites/example.com/libraries/third_party_library/css/example.css")
	check("libraries/third_party_library/css/example.css", true, "third_party_library/css/example.css")
	delete(root, "libraries/third_party_library/css/example.css")
	check("profiles/library_testing/libraries/third_party_library/css/example.css", true, "third_party_library/css/example.css")
	delete(root, "profiles/library_testing/libraries/third_party_library/css/example.css")
	check("", false, "third_party_library/css/example.css")
	check("sites/example.com/libraries/third_party_library", true, "third_party_library")
}
