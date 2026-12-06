package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Fixture is one Twig integration test file (tests/Fixtures/**/*.test), read the way
// Twig's IntegrationTestCase reads it.
type Fixture struct {
	File      string
	Message   string
	Condition string
	Templates []NamedTemplate // index.twig first is not guaranteed; lookup by name
	Cases     []Case
	Exception string // non-empty for --EXCEPTION-- fixtures
}

type NamedTemplate struct{ Name, Source string }

// Case is one --DATA-- [--CONFIG--] --EXPECT-- triple.
type Case struct {
	Data, Config, Expect string // Data and Config are PHP expressions ("return [...]")
}

var marker = regexp.MustCompile(`--(TEST|CONDITION|DEPRECATION|TEMPLATE(?:\((.*?)\))?|DATA|CONFIG|EXPECT|EXCEPTION)--`)

func readFixture(path, rel string) (*Fixture, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	src := string(raw)
	f := &Fixture{File: rel}
	locs := marker.FindAllStringSubmatchIndex(src, -1)
	if len(locs) == 0 {
		return nil, fmt.Errorf("no markers")
	}
	var cur *Case
	for i, l := range locs {
		kind := src[l[2]:l[3]]
		end := len(src)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		body := src[l[1]:end]
		switch {
		case kind == "TEST":
			f.Message = strings.TrimSpace(body)
		case kind == "CONDITION":
			f.Condition = strings.TrimSpace(body)
		case kind == "DEPRECATION":
		case strings.HasPrefix(kind, "TEMPLATE"):
			name := "index.twig"
			if l[4] >= 0 && src[l[4]:l[5]] != "" {
				name = src[l[4]:l[5]]
			}
			f.Templates = append(f.Templates, NamedTemplate{name, body})
		case kind == "DATA":
			f.Cases = append(f.Cases, Case{Data: body})
			cur = &f.Cases[len(f.Cases)-1]
		case kind == "CONFIG":
			if cur != nil {
				cur.Config = body
			}
		case kind == "EXPECT":
			if cur != nil {
				cur.Expect = body
			}
		case kind == "EXCEPTION":
			f.Exception = strings.TrimSpace(body)
		}
	}
	// Twig's parseTemplates() splits with /--TEMPLATE…--(.*?)(?=\-\-TEMPLATE|$)/s. PCRE's "$"
	// (without the m or D modifier) also matches before a final newline, so the LAST template
	// loses one trailing "\n". In --EXCEPTION-- fixtures the outer pattern's \s* has already
	// removed all trailing whitespace from the template block.
	if n := len(f.Templates); n > 0 {
		last := &f.Templates[n-1]
		if f.Exception != "" {
			last.Source = strings.TrimRight(last.Source, " \t\r\n\v\f")
		} else {
			last.Source = strings.TrimSuffix(last.Source, "\n")
		}
	}
	if f.Exception != "" && len(f.Cases) == 0 {
		f.Cases = []Case{{}}
	}
	if len(f.Templates) == 0 {
		return nil, fmt.Errorf("no templates")
	}
	return f, nil
}
