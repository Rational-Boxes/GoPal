// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionSerializationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"io/fs"
	"os"
	"path/filepath"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// extSerRoot is vfs://dummy_app_root: a directory with core/modules/system/system.info.yml.
// adapt: the PHP test copies Drupal's real file, which nothing reads; a minimal one does.
var extSerRoot string

func newDummyRoot(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	sys := filepath.Join(dir, "core", "modules", "system")
	if err := os.MkdirAll(sys, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sys, "system.info.yml"), []byte("name: System\ntype: module\npackage: Core\nversion: VERSION\nrequired: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ExtensionSerializationTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  vfsStream::setup('dummy_app_root');
//	  vfsStream::create([
//	    'core' => [
//	      'modules' => [
//	        'system' => [
//	          'system.info.yml' => file_get_contents($this->root . '/core/modules/system/system.info.yml'),
//	        ],
//	      ],
//	    ],
//	  ]);
//	}
func ExtensionSerializationTest_setUp(t *testing.T) {
	extSerRoot = newDummyRoot(t)
}

// ExtensionSerializationTest_testServiceAppRouteUsage ports:
//
//	public function testServiceAppRouteUsage(): void {
//	  $container = new ContainerBuilder();
//	  // Set a dummy container app.root to test against.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root');
//	  \Drupal::setContainer($container);
//	  // Instantiate an Extension object for testing unserialization.
//	  $extension = new Extension($container->getParameter('app.root'), 'module', 'core/modules/system/system.info.yml', 'system.module');
//	  $extension = unserialize(serialize($extension));
//	  $reflected_root = new \ReflectionProperty($extension, 'root');
//	  $this->assertEquals('vfs://dummy_app_root', $reflected_root->getValue($extension));
//
//	  // Change the app root and test serializing and unserializing again.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root2');
//	  \Drupal::setContainer($container);
//	  $extension = unserialize(serialize($extension));
//	  $reflected_root = new \ReflectionProperty($extension, 'root');
//	  $this->assertEquals('vfs://dummy_app_root2', $reflected_root->getValue($extension));
//	}
func ExtensionSerializationTest_testServiceAppRouteUsage(t *testing.T) {
	// adapt: PHP's __wakeup() reads the container's app.root parameter; Go's
	// UnserializeExtension() takes the root from its caller, which here plays the container.
	root := os.DirFS(extSerRoot)
	ext := extension.NewExtension(root, "module", "core/modules/system/system.info.yml", "system.module")
	data, err := ext.Serialize()
	assert.NoError(t, err)
	ext, err = extension.UnserializeExtension(data, root)
	assert.NoError(t, err)
	assert.True(t, ext.Root() == root, "the root is the container's")

	root2 := os.DirFS(newDummyRoot(t))
	data, err = ext.Serialize()
	assert.NoError(t, err)
	ext, err = extension.UnserializeExtension(data, root2)
	assert.NoError(t, err)
	assert.True(t, ext.Root() == root2, "the root is not serialized: it is the new container's")
	assert.Same(t, "system", ext.Name())
	_, err = fs.Stat(ext.Root(), ext.Pathname())
	assert.NoError(t, err)
}

// ExtensionSerializationTest_testPublicProperties ports:
//
//	public function testPublicProperties(): void {
//	  $container = new ContainerBuilder();
//	  // Set a dummy container app.root to test against.
//	  $container->setParameter('app.root', 'vfs://dummy_app_root');
//	  \Drupal::setContainer($container);
//	  $extension = new Extension($container->getParameter('app.root'), 'module', 'core/modules/system/system.info.yml', 'system.module');
//	  // Assign a public property dynamically.
//	  $extension->test = 'foo';
//	  $extension = unserialize(serialize($extension));
//	  $this->assertSame('foo', $extension->test);
//	}
func ExtensionSerializationTest_testPublicProperties(t *testing.T) {
	root := os.DirFS(extSerRoot)
	ext := extension.NewExtension(root, "module", "core/modules/system/system.info.yml", "system.module")
	ext.Set("test", "foo")
	data, err := ext.Serialize()
	assert.NoError(t, err)
	ext, err = extension.UnserializeExtension(data, root)
	if assert.NoError(t, err) {
		assert.Same(t, "foo", ext.Value("test"))
	}
}
