package extension_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

type recordingAlter struct{ calls []string }

func (r *recordingAlter) Alter(_ context.Context, kind string, data, ctx1, ctx2 any) error {
	e := ctx1.(*extension.Extension)
	r.calls = append(r.calls, kind+":"+e.Name()+":"+ctx2.(string))
	data.(*phparray.Array).Set("altered", true)
	return nil
}

type mapState map[string]any

func (s mapState) Get(_ context.Context, k string, def any) (any, error) {
	if v, ok := s[k]; ok {
		return v, nil
	}
	return def, nil
}
func (s mapState) Set(_ context.Context, k string, v any) error { s[k] = v; return nil }
func (s mapState) Delete(_ context.Context, k string) error     { delete(s, k); return nil }

type fixedTime struct{}

func (fixedTime) RequestTime() int64 { return 1 }

// TestListBehaviour covers what ExtensionListTest does not: hook_system_info_alter(),
// defaults, ksort()ed path names kept in state, the cache bin, and Reset rescanning.
func TestListBehaviour(t *testing.T) {
	ctx := context.Background()
	root := fstest.MapFS{
		"m/zeta/zeta.info.yml":   {Data: []byte("name: Zeta\ntype: module\ncore_version_requirement: '*'\npackage: Other")},
		"m/alpha/alpha.info.yml": {Data: []byte("name: alpha\ntype: module\ncore_version_requirement: '*'")},
	}
	scans := 0
	var scan []*extension.Extension
	bin := cache.NewMemoryBackend(fixedTime{})
	alter := &recordingAlter{}
	st := mapState{}
	l := extension.NewList(root, "module", bin, extension.NewInfoParser(root), alter, st, "standard")
	l.Defaults.Set("package", "Default")
	l.DoScanExtensions = func(context.Context) ([]*extension.Extension, error) {
		scans++
		return scan, nil
	}
	scan = []*extension.Extension{
		extension.NewExtension(root, "module", "m/zeta/zeta.info.yml", ""),
		extension.NewExtension(root, "module", "m/alpha/alpha.info.yml", ""),
	}

	list, err := l.GetList(ctx, false)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, []string{"system_info:zeta:module", "system_info:alpha:module"}, alter.calls)
	assert.Same(t, true, list.Get("zeta").Info.Value("altered"))
	assert.Same(t, "Other", list.Get("zeta").Info.Value("package"), "a set value is kept")
	assert.Same(t, "Default", list.Get("alpha").Info.Value("package"), "defaults fill the gaps")
	assert.Same(t, int64(0), list.Get("alpha").Info.Value("mtime"), "embedded files have no mtime")

	names, _ := l.PathNames(ctx)
	assert.Equal(t, []any{"alpha", "zeta"}, names.Keys(), "path names are ksort()ed")
	assert.True(t, st[l.PathNamesCacheID()] != nil, "path names are kept in state")
	item, _ := bin.Get(ctx, l.ListCacheID(), false)
	assert.True(t, item != nil, "the list is cached")

	// PHP 8.4: strcasecmp("alpha", "Zeta") is -25.
	assert.Same(t, -25, extension.SortByName(list.Get("alpha"), list.Get("zeta")), "strcasecmp ignores case")
	assert.Same(t, 25, extension.SortByName(list.Get("zeta"), list.Get("alpha")))

	// A second list on the same cache bin does not scan.
	l2 := extension.NewList(root, "module", bin, extension.NewInfoParser(root), alter, st, "standard")
	l2.DoScanExtensions = l.DoScanExtensions
	_, _ = l2.GetList(ctx, false)
	assert.Same(t, 1, scans)

	// Reset forgets the list, the info and the paths.
	scan = scan[:1]
	assert.NoError(t, l.Reset(ctx))
	list, _ = l.GetList(ctx, false)
	assert.Same(t, 2, scans)
	assert.Same(t, 1, list.Len())
	_, err = l.Pathname(ctx, "alpha")
	assert.ErrorIs(t, err, extension.ErrUnknownExtension)
	assert.ErrorContains(t, err, "The module alpha does not exist.")
	info, _ := l.AllAvailableInfo(ctx)
	assert.Same(t, 1, info.Len())
}
