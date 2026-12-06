package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Each render runs in a child process: an engine bug can be a fatal runtime error
// (stick overflows its stack on one fixture), which recover() cannot catch.

type job struct {
	Engine    string          `json:"engine"`
	Templates []NamedTemplate `json:"templates"`
	Data      string          `json:"data"`
	Config    Config          `json:"config"`
	ParseOnly bool            `json:"parse_only"`
}

type jobResult struct {
	Out string `json:"out"`
	Err string `json:"err"`
}

var engineByName = map[string]Engine{}

func registerEngines(es []Engine) {
	for _, e := range es {
		engineByName[e.Name()] = e
	}
}

// isolated wraps an Engine so every call runs in a child process.
type isolated struct{ name string }

func (i isolated) Name() string { return i.name }

func (i isolated) Render(t []NamedTemplate, data string, cfg Config) (string, error) {
	return runJob(job{Engine: i.name, Templates: t, Data: data, Config: cfg})
}

func (i isolated) Parse(name, src string) error {
	_, err := runJob(job{Engine: i.name, Templates: []NamedTemplate{{name, src}}, ParseOnly: true})
	return err
}

var fatalLine = regexp.MustCompile(`(?m)^(fatal error: .*|panic: .*)$`)

func runJob(j job) (string, error) {
	in, _ := json.Marshal(j)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-worker")
	cmd.Stdin = bytes.NewReader(in)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", errors.New("CRASH: timeout")
	}
	if err != nil {
		m := fatalLine.FindString(errb.String())
		if m == "" {
			m = strings.SplitN(strings.TrimSpace(errb.String()), "\n", 2)[0]
		}
		return "", fmt.Errorf("CRASH: %s", m)
	}
	var r jobResult
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		return "", fmt.Errorf("CRASH: bad worker output")
	}
	if r.Err != "" {
		return r.Out, errors.New(r.Err)
	}
	return r.Out, nil
}

func worker() {
	var j job
	if err := json.NewDecoder(os.Stdin).Decode(&j); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	e := engineByName[j.Engine]
	var r jobResult
	if j.ParseOnly {
		if err := e.Parse(j.Templates[0].Name, j.Templates[0].Source); err != nil {
			r.Err = err.Error()
		}
	} else {
		out, err := e.Render(j.Templates, j.Data, j.Config)
		r.Out = out
		if err != nil {
			r.Err = err.Error()
		}
	}
	json.NewEncoder(os.Stdout).Encode(r)
}
