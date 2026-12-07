package server

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Config is gopal.server.yaml (doc 13 §4): the operator's server-tier configuration.
//
//	listen: [":8080"]
//	plugin_paths: [/opt/gopal/plugins]
//	middleware:
//	  real_ip: { trusted_proxies: [10.0.0.0/8], headers: [X-Forwarded-For, X-Forwarded-Proto] }
//	  access_log: { format: json }
//	  compression: { enabled: false }
//	  rate_limit:
//	    plugin: rate_limit
//	    match: { path_prefix: [/user/login] }
//	    config: { per_ip: 20/s }
type Config struct {
	// Listen are the addresses served; empty uses the serve command's -addr.
	Listen []string `yaml:"listen"`
	// PluginPaths are searched, in order, for middleware plugins (<dir>/<name>/<name>.so).
	PluginPaths []string `yaml:"plugin_paths"`
	// Middleware are the blocks by middleware ID.
	Middleware map[string]*Block `yaml:"middleware"`
	// Source is where the configuration came from (a path, or "defaults").
	Source string `yaml:"-"`
}

// Block is one middleware's block. A built-in's block may hold its configuration directly
// (real_ip: { trusted_proxies: […] }); a plugin's names the plugin and puts its
// configuration under config:. The keys plugin, match, enabled and config are the
// framework's.
type Block struct {
	// Plugin is the plugin providing the middleware: compiled in
	// (ext.RegisterStaticMiddleware) or loaded from plugin_paths. Empty for a built-in.
	Plugin string
	// Enabled is false to leave a built-in out (enabled: false).
	Enabled bool
	// Match scopes the middleware to matching requests.
	Match *mw.MatchConfig
	// Config is the middleware's configuration, decoded into its ConfigType.
	Config *yaml.Node
}

var reserved = []string{"plugin", "match", "enabled", "config"}

// UnmarshalYAML reads a block: a mapping, null or {} (the defaults), or false (disabled).
func (b *Block) UnmarshalYAML(n *yaml.Node) error {
	b.Enabled = true
	switch {
	case n.Kind == yaml.ScalarNode && n.Tag == "!!null":
		return nil
	case n.Kind == yaml.ScalarNode && n.Tag == "!!bool":
		return n.Decode(&b.Enabled)
	case n.Kind != yaml.MappingNode:
		return fmt.Errorf("line %d: a middleware block is a mapping, null or false", n.Line)
	}
	rest := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Line: n.Line, Column: n.Column}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		var err error
		switch k.Value {
		case "plugin":
			err = v.Decode(&b.Plugin)
		case "enabled":
			err = v.Decode(&b.Enabled)
		case "match":
			b.Match = &mw.MatchConfig{}
			err = decodeStrict(v, b.Match)
		case "config":
			b.Config = v
		default:
			rest.Content = append(rest.Content, k, v)
		}
		if err != nil {
			return fmt.Errorf("line %d: %s: %w", k.Line, k.Value, err)
		}
	}
	if len(rest.Content) > 0 {
		if b.Config != nil || b.Plugin != "" {
			return fmt.Errorf("line %d: unknown key %q (a plugin's settings go under config:; the block keys are %v)", rest.Content[0].Line, rest.Content[0].Value, reserved)
		}
		b.Config = rest
	}
	return nil
}

// LoadConfig reads gopal.server.yaml. A missing file gives the defaults (every built-in
// with its default configuration).
func LoadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{Source: "defaults"}, nil
	}
	if err != nil {
		return nil, err
	}
	c, err := ParseConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.Source = path
	return c, nil
}

// ParseConfig parses gopal.server.yaml's content; unknown top-level keys are errors.
func ParseConfig(raw []byte) (*Config, error) {
	c := &Config{Source: "inline"}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	for id, b := range c.Middleware {
		if b == nil { // `id:` with nothing: the defaults
			c.Middleware[id] = &Block{Enabled: true}
		}
	}
	return c, nil
}

// decodeStrict decodes n into v, refusing unknown fields.
func decodeStrict(n *yaml.Node, v any) error {
	raw, err := yaml.Marshal(n)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// decodeConfig makes the middleware's config (doc 13 §3 step 2): a copy of *ConfigType (so
// its field values are the defaults), the block's YAML decoded into it, then Validate().
func decodeConfig(def mw.Definition, n *yaml.Node) (any, error) {
	if def.ConfigType == nil {
		if n != nil && len(n.Content) > 0 {
			return nil, fmt.Errorf("%s takes no configuration", def.ID)
		}
		return nil, nil
	}
	t := reflect.TypeOf(def.ConfigType)
	if t.Kind() != reflect.Pointer {
		return nil, fmt.Errorf("%s: ConfigType must be a pointer, not %s", def.ID, t)
	}
	cp := reflect.New(t.Elem())
	cp.Elem().Set(reflect.ValueOf(def.ConfigType).Elem())
	// Defaults that are slices or maps would be shared with the definition: clone them by
	// round-tripping through YAML first.
	if raw, err := yaml.Marshal(cp.Interface()); err == nil {
		fresh := reflect.New(t.Elem())
		if yaml.Unmarshal(raw, fresh.Interface()) == nil {
			cp = fresh
		}
	}
	if n != nil {
		if err := decodeStrict(n, cp.Interface()); err != nil {
			return nil, fmt.Errorf("%s: config: %w", def.ID, err)
		}
	}
	if v, ok := cp.Interface().(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return nil, fmt.Errorf("%s: config: %w", def.ID, err)
		}
	}
	return cp.Interface(), nil
}

// sameConfig reports whether two decoded configs are equal (for Reconfigurer).
func sameConfig(a, b any) bool { return reflect.DeepEqual(a, b) }

// blockIDs are the configured IDs, sorted.
func (c *Config) blockIDs() []string {
	ids := make([]string, 0, len(c.Middleware))
	for id := range c.Middleware {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
