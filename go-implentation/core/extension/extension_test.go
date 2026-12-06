package extension_test

import (
	"testing"
	"testing/fstest"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestExtensionAccessors pins Extension's getters (PHP's basename()/dirname() on the
// pathname) and that Serialize keeps every property but the root.
func TestExtensionAccessors(t *testing.T) {
	root := fstest.MapFS{"core/modules/node/node.info.yml": {Data: []byte("name: Node")}}
	e := extension.NewExtension(root, "module", "core/modules/node/node.info.yml", "node.module")
	assert.Same(t, "module", e.Type())
	assert.Same(t, "node", e.Name())
	assert.Same(t, "core/modules/node", e.Path())
	assert.Same(t, "core/modules/node/node.info.yml", e.Pathname())
	assert.Same(t, "node.info.yml", e.Filename())
	assert.Same(t, "core/modules/node/node.module", e.ExtensionPathname())
	assert.Same(t, "node.module", e.ExtensionFilename())
	assert.True(t, e.Load())
	fi, err := e.FileInfo()
	if assert.NoError(t, err) {
		assert.Same(t, "node.info.yml", fi.Name())
	}
	assert.False(t, e.IsExperimental())

	bare := extension.NewExtension(root, "theme", "themes/x/x.info.yml", "")
	assert.Same(t, "", bare.ExtensionPathname())
	assert.False(t, bare.Load())

	info := phparray.New()
	info.Set("name", "Node")
	info.Set(extension.LifecycleIdentifier, extension.LifecycleExperimental)
	e.Info = info
	e.Set("status", int64(1))
	e.Set("weight", int64(-5))
	e.Set("origin", "core")
	assert.True(t, e.IsExperimental())
	assert.False(t, e.IsObsolete())

	data, err := e.Serialize()
	assert.NoError(t, err)
	back, err := extension.UnserializeExtension(data, nil)
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, back.Root() == nil, "the root is not serialized")
	assert.Same(t, "module", back.Type())
	assert.Same(t, "core/modules/node/node.info.yml", back.Pathname())
	assert.Same(t, "node.module", back.ExtensionFilename())
	assert.True(t, back.IsExperimental())
	assert.Same(t, "Node", back.Info.Value("name"))
	assert.Same(t, int64(-5), back.Value("weight"))
	again, _ := back.Serialize()
	assert.Same(t, data, again, "properties keep their order")
}
