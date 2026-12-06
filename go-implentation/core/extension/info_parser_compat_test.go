package extension_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestInfoParserPHPEdgeCases replays testdata/info_parser_edge.json: crafted info files
// parsed by Drupal's InfoParserDynamic. All 696 core info files were also compared with PHP
// once (identical); these pin the branches real files do not reach.
//
// An empty or scalar YAML document is a TypeError in PHP (array_keys() on a non-array); Go
// reports it as a missing-keys ErrInfoParser, so those cases only require an error.
func TestInfoParserPHPEdgeCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/info_parser_edge.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Name         string          `json:"name"`
			YAML         *string         `json:"yaml"`
			Result       json.RawMessage `json:"result"`
			Deprecations []string        `json:"deprecations"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.Cases {
		t.Run(c.Name, func(t *testing.T) {
			file := "modules/edge/" + c.Name + ".info.yml"
			files := fstest.MapFS{}
			if c.YAML != nil {
				files[file] = &fstest.MapFile{Data: []byte(*c.YAML)}
			}
			p := extension.NewInfoParser(files)
			deprecations := []string{}
			p.Deprecated = func(m string) { deprecations = append(deprecations, m) }
			info, err := p.Parse(file)
			assert.Equal(t, c.Deprecations, deprecations)

			var message string
			if json.Unmarshal(c.Result, &message) == nil {
				class, msg, _ := strings.Cut(message, ": ")
				if class == "TypeError" {
					assert.ErrorIs(t, err, extension.ErrInfoParser)
					return
				}
				assert.ErrorIs(t, err, extension.ErrInfoParser)
				if err != nil {
					assert.Same(t, msg, err.Error())
				}
				return
			}
			if !assert.NoError(t, err) {
				return
			}
			got, _ := serialization.JSONEncode(info)
			var want, have any
			_ = json.Unmarshal(c.Result, &want)
			_ = json.Unmarshal([]byte(got), &have)
			g, _ := json.Marshal(have)
			w, _ := json.Marshal(want)
			assert.Same(t, string(w), string(g))
		})
	}
}

// TestInfoParserCache: InfoParser keeps a file's result (Reset forgets it), callers get
// their own copy, and NoCache (InfoParserDynamic) reads the file every time.
func TestInfoParserCache(t *testing.T) {
	const file = "modules/c/c.info.yml"
	files := fstest.MapFS{file: {Data: []byte("name: C\ntype: module\ncore_version_requirement: '*'")}}
	p := extension.NewInfoParser(files)
	first, err := p.Parse(file)
	if !assert.NoError(t, err) {
		return
	}
	first.Set("name", "changed by caller")
	files[file] = &fstest.MapFile{Data: []byte("name: D\ntype: module\ncore_version_requirement: '*'")}
	again, _ := p.Parse(file)
	assert.Same(t, "C", again.Value("name"), "cached, and not changed through an earlier result")
	again.Set("name", "changed through a cached result")
	again, _ = p.Parse(file)
	assert.Same(t, "C", again.Value("name"), "not changed through a cached result")
	p.Reset()
	again, _ = p.Parse(file)
	assert.Same(t, "D", again.Value("name"), "read again after Reset")

	dynamic := extension.NewInfoParser(files)
	dynamic.NoCache = true
	_, _ = dynamic.Parse(file)
	files[file] = &fstest.MapFile{Data: []byte("name: E\ntype: module\ncore_version_requirement: '*'")}
	again, _ = dynamic.Parse(file)
	assert.Same(t, "E", again.Value("name"), "NoCache reads the file every time")
}
