// This file is part of the Go port of Twig (Gopal fork).
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package twig

import (
	"errors"
	"strings"
	"sync"
)

// Loader is Twig\Loader\LoaderInterface: where templates come from. Errors are loader errors (NewLoaderError);
// any other error is reported as one with its message.
type Loader interface {
	// SourceContext is getSourceContext: the template's code, name and path.
	SourceContext(name string) (*Source, error)
	// CacheKey is getCacheKey: a key unique to the template, under which the environment keeps it compiled.
	CacheKey(name string) (string, error)
	// Exists is exists.
	Exists(name string) bool
}

// NewLoaderError returns a Twig\Error\LoaderError with the message msg.
func NewLoaderError(msg string) *Error { return newLoaderError(msg) }

// asLoaderError is err as a Twig error: a loader error unless it already is a Twig error.
func asLoaderError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return newLoaderError(err.Error())
}

// ArrayLoader is Twig\Loader\ArrayLoader: templates held in memory, by name.
type ArrayLoader struct {
	mu        sync.RWMutex
	templates map[string]string
}

// NewArrayLoader is new ArrayLoader($templates).
func NewArrayLoader(templates map[string]string) *ArrayLoader {
	l := &ArrayLoader{templates: map[string]string{}}
	for k, v := range templates {
		l.templates[k] = v
	}
	return l
}

// SetTemplate is ArrayLoader::setTemplate.
func (l *ArrayLoader) SetTemplate(name, template string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.templates[name] = template
}

// SourceContext is ArrayLoader::getSourceContext.
func (l *ArrayLoader) SourceContext(name string) (*Source, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	code, ok := l.templates[name]
	if !ok {
		return nil, newLoaderError(sprintf(`Template "%s" is not defined.`, name))
	}
	return &Source{Code: code, Name: name}, nil
}

// CacheKey is ArrayLoader::getCacheKey.
func (l *ArrayLoader) CacheKey(name string) (string, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	code, ok := l.templates[name]
	if !ok {
		return "", newLoaderError(sprintf(`Template "%s" is not defined.`, name))
	}
	return name + ":" + code, nil
}

// Exists is ArrayLoader::exists.
func (l *ArrayLoader) Exists(name string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	_, ok := l.templates[name]
	return ok
}

// ChainLoader is Twig\Loader\ChainLoader: the first loader that has a template provides it.
type ChainLoader struct {
	mu       sync.Mutex
	loaders  []Loader
	hasCache map[string]bool
}

// NewChainLoader is new ChainLoader($loaders).
func NewChainLoader(loaders ...Loader) *ChainLoader {
	return &ChainLoader{loaders: append([]Loader(nil), loaders...), hasCache: map[string]bool{}}
}

// AddLoader is ChainLoader::addLoader.
func (l *ChainLoader) AddLoader(loader Loader) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loaders = append(l.loaders, loader)
	l.hasCache = map[string]bool{}
}

func (l *ChainLoader) list() []Loader {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Loader(nil), l.loaders...)
}

// SourceContext is ChainLoader::getSourceContext.
func (l *ChainLoader) SourceContext(name string) (*Source, error) {
	var msgs []string
	for _, loader := range l.list() {
		if !loader.Exists(name) {
			continue
		}
		src, err := loader.SourceContext(name)
		if err == nil {
			return src, nil
		}
		msgs = append(msgs, asLoaderError(err).Raw)
	}
	return nil, chainError(name, msgs)
}

// CacheKey is ChainLoader::getCacheKey.
func (l *ChainLoader) CacheKey(name string) (string, error) {
	var msgs []string
	for _, loader := range l.list() {
		if !loader.Exists(name) {
			continue
		}
		key, err := loader.CacheKey(name)
		if err == nil {
			return key, nil
		}
		msgs = append(msgs, asLoaderError(err).Raw)
	}
	return "", chainError(name, msgs)
}

// Exists is ChainLoader::exists.
func (l *ChainLoader) Exists(name string) bool {
	l.mu.Lock()
	if v, ok := l.hasCache[name]; ok {
		l.mu.Unlock()
		return v
	}
	l.mu.Unlock()
	found := false
	for _, loader := range l.list() {
		if loader.Exists(name) {
			found = true
			break
		}
	}
	l.mu.Lock()
	l.hasCache[name] = found
	l.mu.Unlock()
	return found
}

func chainError(name string, msgs []string) *Error {
	suffix := ""
	if len(msgs) > 0 {
		suffix = " (" + strings.Join(msgs, ", ") + ")"
	}
	return newLoaderError(sprintf(`Template "%s" is not defined%s.`, name, suffix))
}

// Parse is Environment::parse(Environment::tokenize($source)): the template's node tree after the node visitors
// (the escaper and the application's visitors included), for tools and tests that inspect it.
func (env *Environment) Parse(src *Source) (mod *Module, err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	env.mu.Lock()
	defer env.mu.Unlock()
	return env.compileSource(src), nil
}
