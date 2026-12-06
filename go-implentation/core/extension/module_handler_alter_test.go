package extension_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// recordingResolver resolves the fixture's identifiers: Rec::NAME records NAME; the mia_*
// functions are hook_module_implements_alter() implementations.
type recordingResolver struct{ log *[]string }

func (r recordingResolver) Callable(id string) (hook.Listener, error) {
	if name, ok := strings.CutPrefix(id, "Rec::"); ok {
		return func(...any) (any, error) { *r.log = append(*r.log, name); return nil, nil }, nil
	}
	move := func(impl *phparray.Array, key string, drop bool) {
		if v, ok := impl.Get(key); ok {
			impl.Delete(key)
			if !drop {
				impl.Set(key, v)
			}
		}
	}
	return func(args ...any) (any, error) {
		impl, hookName := args[0].(*phparray.Array), args[1].(string)
		*r.log = append(*r.log, id+"("+hookName+")")
		switch id {
		case "mia_reverse":
			keys := impl.Keys()
			values := impl.Values()
			for _, k := range keys {
				impl.Delete(k)
			}
			for i := len(keys) - 1; i >= 0; i-- {
				impl.Set(keys[i], values[i])
			}
		case "mia_a_last":
			move(impl, "a", false)
		case "mia_drop_c":
			move(impl, "c", true)
		default:
			return nil, fmt.Errorf("unknown %s", id)
		}
		return nil, nil
	}, nil
}

// toPHP turns decoded JSON into PHP arrays, keeping the key order of objects.
func toPHP(raw json.RawMessage) any {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var read func() any
	read = func() any {
		tok, _ := dec.Token()
		switch tok {
		case json.Delim('{'):
			a := phparray.New()
			for dec.More() {
				k, _ := dec.Token()
				a.Set(k.(string), read())
			}
			_, _ = dec.Token()
			return a
		case json.Delim('['):
			a := phparray.New()
			for dec.More() {
				a.Append(read())
			}
			_, _ = dec.Token()
			return a
		}
		if n, ok := tok.(json.Number); ok {
			if i, err := n.Int64(); err == nil {
				return i
			}
			f, _ := n.Float64()
			return f
		}
		return tok
	}
	return read()
}

// TestModuleHandlerAlterPHP replays testdata/module_handler_alter.json: how alter()
// combines the listeners of several alter hooks, applies the ordering rules and
// hook_module_implements_alter(), and reports a listener registered twice.
func TestModuleHandlerAlterPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/module_handler_alter.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Modules   []string `json:"modules"`
		Scenarios []struct {
			Name     string          `json:"name"`
			Types    []string        `json:"types"`
			HookList json.RawMessage `json:"hook_list"`
			Ops      json.RawMessage `json:"ops"`
			Result   struct {
				Calls  []string    `json:"calls"`
				Again  []string    `json:"again"`
				Errors [][2]string `json:"errors"`
			} `json:"result"`
		} `json:"scenarios"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, s := range doc.Scenarios {
		t.Run(s.Name, func(t *testing.T) {
			kvf := kv.NewMemoryFactory()
			_ = kvf.Get("hook_data").Set(ctx, "hook_list", toPHP(s.HookList))
			ops := phparray.New()
			if len(s.Ops) > 0 {
				ops = toPHP(s.Ops).(*phparray.Array)
			}
			_ = kvf.Get("hook_data").Set(ctx, "packed_order_operations", ops)
			var list []extension.ModuleListEntry
			for _, m := range doc.Modules {
				list = append(list, extension.ModuleListEntry{Name: m, Type: "module", Pathname: "modules/" + m + "/" + m + ".info.yml"})
			}
			var log []string
			errs := [][2]string{}
			h := extension.NewModuleHandler(os.DirFS(t.TempDir()), list, kvf, recordingResolver{&log}, cache.NewNullBackend("bootstrap"))
			h.Warn = func(m string) { errs = append(errs, [2]string{"warning", m}) }
			h.Notice = func(m string) { errs = append(errs, [2]string{"notice", m}) }
			data := phparray.New()
			if !assert.NoError(t, h.AlterTypes(ctx, s.Types, data, nil, nil)) {
				return
			}
			first := slices.Clone(log)
			log = nil
			assert.NoError(t, h.AlterTypes(ctx, s.Types, data, nil, nil))
			assert.Equal(t, nilIfEmpty(s.Result.Calls), first, "calls")
			assert.Equal(t, nilIfEmpty(s.Result.Again), log, "again")
			assert.Equal(t, s.Result.Errors, errs, "errors")
		})
	}
}

func nilIfEmpty(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}
