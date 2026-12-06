package theme

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
)

// TemplateExtension is TwigThemeEngine::EXTENSION.
const TemplateExtension = ".html.twig"

// TwigEngine is Drupal\Core\Template\TwigThemeEngine: it finds a theme's templates and renders
// template files with a Twig environment.
type TwigEngine struct {
	// Root is the Drupal root: template paths in the registry are relative to it.
	Root fs.FS
	// Env renders templates; its loader resolves names relative to the Drupal root.
	Env *twig.Environment
}

// FindTemplates is TwigThemeEngine::theme(), drupal_find_theme_templates(): every
// *.html.twig file under path that implements a hook in existing, or a suggestion of one
// (HOOK__*), as registry entries.
//
// Sub-theme directories inside path are not excluded: no installed Gopal theme has one.
func (e *TwigEngine) FindTemplates(existing *phparray.Array, dir string) (*phparray.Array, error) {
	files, err := scanTemplates(e.Root, dir)
	if err != nil {
		return nil, err
	}
	implementations := phparray.New()
	for _, f := range files.All() {
		f := f.(templateFile)
		template := strings.Replace(f.name, TemplateExtension, "", 1)
		hook := strings.ReplaceAll(template, "-", "_")
		if existing.Has(hook) {
			implementations.Set(hook, phparray.Of("template", template, "path", path.Dir(f.uri)))
		}
		for h, v := range existing.All() {
			info, _ := v.(*phparray.Array)
			if info == nil {
				continue
			}
			if t, ok := info.Get("template"); ok && t == template {
				implementations.Set(h, phparray.Of("template", template, "path", path.Dir(f.uri)))
			}
		}
	}
	patterns := files.Keys()
	for h, v := range existing.All() {
		info, _ := v.(*phparray.Array)
		if info == nil {
			continue
		}
		pattern, ok := info.Value("pattern").(string)
		if !ok {
			pattern = h.(string) + "__"
		}
		if info.Has("base hook") || pattern == "" {
			continue
		}
		re, err := regexp.Compile("^" + strings.ReplaceAll(pattern, "_", "-"))
		if err != nil {
			return nil, err
		}
		for _, p := range patterns {
			match := p.(string)
			if !re.MatchString(match) {
				continue
			}
			name := strings.Replace(match, TemplateExtension, "", 1)
			argName := "render element"
			if info.Has("variables") {
				argName = "variables"
			}
			entry := phparray.Of("template", name, "path", path.Dir(files.Value(match).(templateFile).uri))
			entry.Set(argName, copyValue(info.Value(argName)))
			entry.Set("base hook", h)
			implementations.Set(strings.ReplaceAll(name, "-", "_"), entry)
		}
	}
	return implementations, nil
}

// templateFile is a file scanDirectory() found: its name and its path from the Drupal root.
type templateFile struct{ name, uri string }

// scanTemplates is FileSystem::scanDirectory($dir, '/\.html\.twig$/', ['key' => 'filename']):
// files keyed by file name, files in a directory after (and replacing) those of its
// subdirectories. PHP reads directories in readdir() order; Go reads them in name order.
func scanTemplates(root fs.FS, dir string) (*phparray.Array, error) {
	entries, err := fs.ReadDir(root, dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return phparray.New(), nil
		}
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	out := phparray.New()
	here := phparray.New()
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || name == "CVS" || name == "node_modules" {
			continue
		}
		uri := dir + "/" + name
		if e.IsDir() {
			sub, err := scanTemplates(root, uri)
			if err != nil {
				return nil, err
			}
			for k, v := range sub.All() {
				out.Set(k, v)
			}
		} else if strings.HasSuffix(name, TemplateExtension) {
			here.Set(name, templateFile{name, uri})
		}
	}
	for k, v := range here.All() {
		out.Set(k, v)
	}
	return out, nil
}

// RenderTemplate is renderTemplate(): templateFile (without the extension) rendered with
// variables. Twig debug output is not produced.
func (e *TwigEngine) RenderTemplate(ctx context.Context, file string, variables *phparray.Array) (crender.Markup, error) {
	out, err := e.Env.RenderContext(ctx, file+TemplateExtension, variables, "", false)
	if err != nil {
		return nil, err
	}
	return render.CreateMarkup(out), nil
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}
