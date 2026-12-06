package coretemplate_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// markupRenderer renders the render arrays the compatibility scenarios use: #markup, with
// children rendered in order (enough until core/render's Renderer is ported).
type markupRenderer struct{}

func (markupRenderer) Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	out := ""
	if m, ok := elements.Get("#markup"); ok {
		out = fmt.Sprint(m)
	}
	for k, v := range elements.All() {
		if s, ok := k.(string); ok && len(s) > 0 && s[0] == '#' {
			continue
		}
		if child, ok := v.(*phparray.Array); ok {
			m, err := markupRenderer{}.Render(ctx, child)
			if err != nil {
				return nil, err
			}
			out += m.String()
		}
	}
	return render.CreateMarkup(out), nil
}

// TestTwigExtensionPHP replays testdata/twig_extension_php.json: templates rendered with Drupal's
// Twig environment on the reference site. The probe rendered each scenario with
//
//	$renderer->executeInRenderContext(new RenderContext(), fn () =>
//	  (string) $twig->createTemplate($nonce . $template)->render($variables));
//
// where $nonce, a comment unique to the run, makes Twig compile every template afresh, and
// $variables are those built below.
func TestTwigExtensionPHP(t *testing.T) {
	data, err := os.ReadFile("testdata/twig_extension_php.json")
	if err != nil {
		t.Fatal(err)
	}
	var in struct {
		Scenarios []struct {
			Name, Template, Then, PHP string
		}
	}
	if err := json.Unmarshal(data, &in); err != nil {
		t.Fatal(err)
	}
	variables := func() *phparray.Array {
		return phparray.Of(
			"text", `<b>"Tom" & 'Jerry'</b>`,
			"markup", render.CreateMarkup("<i>safe</i>"),
			"arr", phparray.Of("#markup", "<span>hi</span>"),
			"arr2", phparray.Of("a", phparray.Of("#markup", "A"), "b", phparray.Of("#markup", "B")),
			"zero", int64(0),
			"nothing", nil,
			"list", phparray.List("<em>x</em>", render.CreateMarkup("<em>y</em>"), phparray.Of("#markup", "<strong>z</strong>")),
			"attributes", coretemplate.NewAttribute(phparray.Of("class", phparray.List("one", "two"), "id", "main")),
			"flag", false,
			"printed", phparray.Of("#markup", "<u>done</u>", "#printed", true),
		)
	}
	for i, s := range in.Scenarios {
		t.Run(s.Name, func(t *testing.T) {
			templates := map[string]string{"first": s.Template, "then": s.Then}
			env := twig.NewEnvironment(twig.NewArrayLoader(templates), twig.Options{Autoescape: "html"})
			(&coretemplate.TwigExtension{Renderer: markupRenderer{}}).Register(env)
			out, err := env.Render("first", variables(), "", false)
			if err != nil {
				out = "EXCEPTION: " + err.Error()
			}
			if s.Then != "" {
				then, err := env.Render("then", variables(), "", false)
				if err != nil {
					then = "EXCEPTION: " + err.Error()
				}
				out += "|" + then
			}
			assert.Equal(t, s.PHP, out, fmt.Sprintf("scenario %d", i))
		})
	}
}

// PHP passes the render array to render() by value, so renderVar() and escapeFilter() leave the
// caller's array, and the arrays nested in it, unchanged; the renderer changes only its copy.
func TestRenderVarLeavesItsArgumentUnchanged(t *testing.T) {
	ext := &coretemplate.TwigExtension{Renderer: mutatingRenderer{}}
	for name, call := range map[string]func(v any) (any, error){
		"renderVar":    func(v any) (any, error) { return ext.RenderVar(context.Background(), v) },
		"escapeFilter": func(v any) (any, error) { return ext.EscapeFilter(context.Background(), v, "html", true) },
	} {
		child := phparray.Of("#markup", "c")
		arr := phparray.Of("#markup", "m", "child", child)
		if _, err := call(arr); err != nil {
			t.Fatal(err)
		}
		assert.Equal(t, phparray.Of("#markup", "m", "child", phparray.Of("#markup", "c")), arr, name)
		assert.True(t, arr.Value("child") == any(child), name+": the nested array was replaced")
	}
}

// mutatingRenderer marks what it renders as printed, as Renderer::doRender() does.
type mutatingRenderer struct{}

func (mutatingRenderer) Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	elements.Set("#printed", true)
	if child, ok := elements.Value("child").(*phparray.Array); ok {
		child.Set("#printed", true)
	}
	return render.CreateMarkup("x"), nil
}

// An array already printed, with markup, is not rendered again: its #markup is returned.
func TestRenderVarReusesPrintedMarkup(t *testing.T) {
	r := &countingRenderer{}
	ext := &coretemplate.TwigExtension{Renderer: r}
	printed := phparray.Of("#markup", "<u>done</u>", "#printed", true)
	out, err := ext.RenderVar(context.Background(), printed)
	assert.NoError(t, err)
	assert.Equal[any](t, "<u>done</u>", out)
	out, err = ext.EscapeFilter(context.Background(), printed, "html", true)
	assert.NoError(t, err)
	assert.Equal[any](t, "<u>done</u>", out)
	assert.Equal(t, 0, r.calls)

	// Without markup it is rendered again.
	_, err = ext.RenderVar(context.Background(), phparray.Of("#markup", "", "#printed", true))
	assert.NoError(t, err)
	assert.Equal(t, 1, r.calls)
}

type countingRenderer struct{ calls int }

func (r *countingRenderer) Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	r.calls++
	return render.CreateMarkup(""), nil
}
