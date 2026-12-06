package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	gcli "github.com/Rational-Boxes/GoPal/go-implentation/core/twig/cli"
	zcli "github.com/twigphp/twig/cli"
	"github.com/tyler-sommer/stick"
	sticktwig "github.com/tyler-sommer/stick/twig"
)

// Config is the subset of Twig environment options the fixtures use.
type Config struct {
	Autoescape      any  `json:"autoescape"` // string strategy or false
	StrictVariables bool `json:"strict_variables"`
}

// Engine renders index.twig from a set of named templates with a JSON context.
type Engine interface {
	Name() string
	Render(tpls []NamedTemplate, dataJSON string, cfg Config) (string, error)
	// Parse checks one template's syntax only (Drupal corpus check). ok=false with err=nil
	// means the engine has no parse-only mode.
	Parse(name, src string) error
}

// withTimeout runs f, turning panics and hangs into errors.
func withTimeout(f func() (string, error)) (out string, err error) {
	type res struct {
		out string
		err error
	}
	ch := make(chan res, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				ch <- res{"", fmt.Errorf("panic: %v", p)}
			}
		}()
		o, e := f()
		ch <- res{o, e}
	}()
	select {
	case r := <-ch:
		return r.out, r.err
	case <-time.After(5 * time.Second):
		return "", fmt.Errorf("timeout")
	}
}

// ---- stick (github.com/tyler-sommer/stick, MIT) -------------------------------------

type stickEngine struct{}

func (stickEngine) Name() string { return "stick v1.0.11" }

func (stickEngine) Render(tpls []NamedTemplate, dataJSON string, cfg Config) (string, error) {
	return withTimeout(func() (string, error) {
		m := map[string]string{}
		for _, t := range tpls {
			m[t.Name] = t.Source
		}
		env := sticktwig.New(&stick.MemoryLoader{Templates: m})
		if cfg.Autoescape == false {
			env.Visitors = nil // drop the auto-escape visitor
		}
		ctx := map[string]stick.Value{"global": "global"}
		if dataJSON != "" && dataJSON != "[]" {
			d := json.NewDecoder(strings.NewReader(dataJSON))
			d.UseNumber()
			v, err := decodeStick(d)
			if err != nil {
				return "", err
			}
			if h, ok := v.(*stick.Hash); ok {
				for _, k := range hashKeys(h) {
					val, _ := h.Get(k)
					ctx[k] = val
				}
			}
		}
		var b bytes.Buffer
		err := env.Execute("index.twig", &b, ctx)
		return b.String(), err
	})
}

func (stickEngine) Parse(name, src string) error {
	_, err := sticktwig.New(&stick.MemoryLoader{Templates: map[string]string{name: src}}).Parse(name)
	return err
}

func hashKeys(h *stick.Hash) []string { return h.Keys() }

// decodeStick turns JSON into stick values: objects keep their order as *stick.Hash.
func decodeStick(d *json.Decoder) (stick.Value, error) {
	tok, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		if x == '{' {
			h := stick.NewHash(0)
			for d.More() {
				k, _ := d.Token()
				v, err := decodeStick(d)
				if err != nil {
					return nil, err
				}
				h.Set(k.(string), v)
			}
			_, err := d.Token()
			return h, err
		}
		var l []stick.Value
		for d.More() {
			v, err := decodeStick(d)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		_, err := d.Token()
		return l, err
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return int(i), nil
		}
		f, err := x.Float64()
		return f, err
	}
	return tok, nil
}

// ---- Zahgon/Twig (github.com/Zahgon/Twig, BSD-3, module path github.com/twigphp/twig) ----
// Its only public rendering entry point is the command-line package, so templates and the
// context are written to a temporary directory.

type zahgonEngine struct{}

func (zahgonEngine) Name() string { return "Zahgon/Twig be8427e" }

// gopalEngine is Gopal's fork of Zahgon/Twig (core/twig), measured the same way.
type gopalEngine struct{}

func (gopalEngine) Name() string { return "Gopal core/twig" }

func (gopalEngine) Render(tpls []NamedTemplate, dataJSON string, cfg Config) (string, error) {
	return cliRender(gcli.Run, tpls, dataJSON, cfg)
}

func (gopalEngine) Parse(name, src string) error { return cliParse(gopalEngine{}, src) }

func (z zahgonEngine) Render(tpls []NamedTemplate, dataJSON string, cfg Config) (string, error) {
	return cliRender(zcli.Run, tpls, dataJSON, cfg)
}

type cliRun func(args []string, stdin io.Reader, stdout, stderr io.Writer) int

func cliRender(run cliRun, tpls []NamedTemplate, dataJSON string, cfg Config) (string, error) {
	return withTimeout(func() (string, error) {
		dir, err := os.MkdirTemp("", "zt-")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		root := filepath.Join(dir, "t")
		for _, t := range tpls {
			p := filepath.Join(root, filepath.FromSlash(t.Name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, []byte(t.Source), 0o644); err != nil {
				return "", err
			}
		}
		if dataJSON == "" || dataJSON == "[]" {
			dataJSON = "{}"
		}
		ctxFile := filepath.Join(dir, "ctx.json")
		os.WriteFile(ctxFile, []byte(dataJSON), 0o644)
		args := []string{"--global", `global="global"`}
		switch a := cfg.Autoescape.(type) {
		case bool:
			if !a {
				args = append(args, "--autoescape=false")
			}
		case string:
			args = append(args, "--autoescape="+a)
		}
		if cfg.StrictVariables {
			args = append(args, "--strict-variables")
		}
		args = append(args, root, "index.twig", ctxFile)
		var out, errb bytes.Buffer
		if code := run(args, strings.NewReader(""), &out, &errb); code != 0 {
			return out.String(), fmt.Errorf("%s", strings.TrimSpace(errb.String()))
		}
		return out.String(), nil
	})
}

// Parse renders with an empty, non-strict context; Twig compiles the whole template first, so
// exit status 2 (SyntaxError) is a parse-level failure and anything else is not.
func (z zahgonEngine) Parse(name, src string) error { return cliParse(z, src) }

func cliParse(z Engine, src string) error {
	_, err := z.Render([]NamedTemplate{{"index.twig", src}}, "{}", Config{Autoescape: "html"})
	if err != nil && strings.HasPrefix(shortClass(err.Error()), "SyntaxError:") {
		return err
	}
	return nil
}
