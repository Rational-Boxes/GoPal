package element

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// tr is t(): translatable markup, rendered through the markup's translation service (none
// is wired into the element callbacks yet, so the source string).
func tr(s string, args map[string]any) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, args, nil, nil)
}

// ---- value callbacks ----------------------------------------------------------------------

// TextfieldValueCallback is Textfield::valueCallback().
func TextfieldValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return textfieldValue(ctx, element, input, state)
}

// PasswordValueCallback is Password::valueCallback().
func PasswordValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return scalarStringValue(ctx, element, input, state)
}

// TokenValueCallback is Token::valueCallback().
func TokenValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return scalarStringValue(ctx, element, input, state)
}

// TextareaValueCallback is Textarea::valueCallback().
func TextareaValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return scalarStringValue(ctx, element, input, state)
}

// MachineNameValueCallback is MachineName::valueCallback().
func MachineNameValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return scalarStringValue(ctx, element, input, state)
}

// PasswordConfirmValueCallback is PasswordConfirm::valueCallback(): pass1 and pass2 as
// strings; without input, the #default_value with empty passwords added.
func PasswordConfirmValueCallback(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if input == false {
		if !element.Has("#default_value") {
			element.Set("#default_value", phparray.New())
		}
		def, ok := element.Value("#default_value").(*phparray.Array)
		if !ok {
			return nil, fmt.Errorf("%w: PasswordConfirm #default_value must be an array", render.ErrInvalidArgument)
		}
		value := def.Copy()
		addDefaults(value, phparray.Of("pass1", "", "pass2", ""))
		return value, nil
	}
	value := phparray.Of("pass1", "", "pass2", "")
	in, _ := input.(*phparray.Array)
	for _, key := range []string{"pass1", "pass2"} {
		if in == nil {
			break
		}
		if v := in.Value(key); v != nil && isScalar(v) {
			value.Set(key, phparray.ScalarString(v))
		}
	}
	return value, nil
}

// addDefaults is $a += $defaults.
func addDefaults(a, defaults *phparray.Array) {
	for k, v := range defaults.All() {
		if !a.Has(k) {
			if sub, ok := v.(*phparray.Array); ok {
				v = sub.Copy()
			}
			a.Set(k, v)
		}
	}
}

// ---- RenderElementBase --------------------------------------------------------------------

// SetAttributes is RenderElementBase::setAttributes(): the given classes, and the required
// and error classes and attributes.
func SetAttributes(element *phparray.Array, class *phparray.Array) {
	if class != nil && class.Len() > 0 {
		attrs := ensure(element, "#attributes")
		existing, ok := attrs.Value("class").(*phparray.Array)
		if !ok {
			existing = phparray.New()
		}
		merged := phparray.Merge(existing, class)
		attrs.Set("class", merged)
	}
	if phparray.ToBool(element.Value("#required")) {
		attrs := ensure(element, "#attributes")
		ensure(attrs, "class").Append("required")
		attrs.Set("required", "required")
	}
	if isset(element, "#parents") && isset(element, "#errors") && phparray.ToBool(element.Value("#validated")) {
		attrs := ensure(element, "#attributes")
		ensure(attrs, "class").Append("error")
		attrs.Set("aria-invalid", "true")
	}
}

// ajaxFormRequest is FormBuilderInterface::AJAX_FORM_REQUEST.
const ajaxFormRequest = "ajax_form"

// PreRenderAjaxForm is RenderElementBase::preRenderAjaxForm(): the element's #ajax settings
// in drupalSettings, with the Ajax libraries. urls is the url_generator service, which PHP
// takes from the container; with a nil urls, a Url object in the settings needs its own
// generator (Url::setUrlGenerator()).
func PreRenderAjaxForm(ctx context.Context, urls render.URLGenerator, element *phparray.Array) (*phparray.Array, error) {
	if isset(element, "#ajax_processed") {
		return element, nil
	}
	element.Set("#ajax_processed", false)
	if !phparray.ToBool(element.Value("#ajax")) {
		return element, nil
	}
	ajax, ok := element.Value("#ajax").(*phparray.Array)
	if !ok {
		// PHP fails writing $element['#ajax']['event'] on a scalar.
		return nil, fmt.Errorf("%w: #ajax must be an array", render.ErrInvalidArgument)
	}
	if phparray.ToBool(ajax.Value("disable-refocus")) {
		ensure(element, "#attributes").Set("data-disable-refocus", "true")
	}
	if phparray.ToBool(ajax.Value("refocus-blur")) {
		ensure(element, "#attributes").Set("data-refocus-blur", "true")
	}
	typ := phparray.ScalarString(element.Value("#type"))
	if !isset(ajax, "event") {
		switch typ {
		case "submit", "button", "image_button":
			ajax.Set("event", "mousedown")
			ajax.Set("keypress", true)
			if !isset(ajax, "prevent") {
				ajax.Set("prevent", "click")
			}
		case "password", "textfield", "number", "tel", "textarea", "email":
			ajax.Set("event", "blur")
		case "radio", "checkbox", "select", "date":
			ajax.Set("event", "change")
		case "link":
			ajax.Set("event", "click")
		default:
			return element, nil
		}
	}
	if !isset(ajax, "event") {
		return element, nil
	}
	if !isset(ajax, "refocus-blur") {
		textTypes := []string{"password", "textfield", "number", "tel", "textarea", "machine_name"}
		event := ajax.Value("event")
		if event == "blur" || (event == "change" && slices.Contains(textTypes, typ)) {
			ensure(element, "#attributes").Set("data-refocus-blur", "true")
		}
	}
	library := ensure(ensure(element, "#attached"), "library")
	library.Append("core/internal.jquery.form")
	library.Append("core/drupal.ajax")

	settings := ajax.Copy()
	addDefaults(settings, phparray.Of(
		"url", nil,
		"httpMethod", "POST",
		"options", phparray.Of("query", phparray.New()),
		"dialogType", "ajax",
	))
	if settings.Has("callback") && !isset(settings, "url") {
		settings.Set("url", routing.FromRoute("<current>", nil, nil))
		options := ensure(settings, "options")
		query := ensure(options, "query")
		if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
			addDefaults(query, phparray.ParseQuery(req.HTTP.URL.RawQuery))
		}
		query.Set(ajaxFormRequest, true)
	}
	if u, ok := settings.Value("url").(*routing.URL); ok {
		options, _ := settings.Value("options").(*phparray.Array)
		if options == nil {
			options = phparray.New()
		}
		generated, err := generateURL(ctx, urls, u.SetOptions(options))
		if err != nil {
			return nil, err
		}
		render.BubbleableMetadataFromRenderArray(element).Merge(generated.BubbleableMetadata).ApplyTo(element)
		settings.Set("url", generated.GeneratedURL())
		ensure(ensure(ensure(element, "#attached"), "drupalSettings"), "ajaxTrustedUrl").Set(generated.GeneratedURL(), true)
	} else {
		settings.Set("url", nil)
	}
	settings.Delete("options")

	if trigger, ok := settings.Value("trigger_as").(*phparray.Array); ok {
		submit := ensure(settings, "submit")
		submit.Set("_triggering_element_name", trigger.Value("name"))
		if isset(trigger, "value") {
			submit.Set("_triggering_element_value", trigger.Value("value"))
		}
		settings.Delete("trigger_as")
	} else if isset(element, "#name") {
		submit := ensure(settings, "submit")
		submit.Set("_triggering_element_name", element.Value("#name"))
		if phparray.ToBool(element.Value("#is_button")) && !phparray.ToBool(element.Value("#has_garbage_value")) {
			submit.Set("_triggering_element_value", element.Value("#value"))
		}
	}

	if p, ok := settings.Value("progress").(string); ok {
		settings.Set("progress", phparray.Of("type", p))
	}
	if progress, ok := settings.Value("progress").(*phparray.Array); ok {
		if u, ok := progress.Value("url").(*routing.URL); ok {
			generated, err := generateURL(ctx, urls, u)
			if err != nil {
				return nil, err
			}
			progress.Set("url", generated.GeneratedURL())
		}
	}

	ensure(ensure(ensure(element, "#attached"), "drupalSettings"), "ajax").Set(element.Value("#id"), settings)
	element.Set("#ajax_processed", true)
	return element, nil
}

// generateURL is $url->toString(TRUE), through urls for a routed URL when the caller has the
// url_generator service.
func generateURL(ctx context.Context, urls render.URLGenerator, u *routing.URL) (*render.GeneratedURL, error) {
	if urls != nil && u.IsRouted() {
		return urls.GenerateFromRouteCollect(ctx, u.RouteName(), u.RouteParameters(), u.Options())
	}
	return u.ToGeneratedURL(ctx)
}

// ---- common.inc ---------------------------------------------------------------------------

// Hide is hide(): the element marked as printed.
//
// Deprecated: Drupal 11.4 deprecates hide(); set #access to false for form elements and
// #printed to true for render elements.
func Hide(element *phparray.Array) *phparray.Array {
	element.Set("#printed", true)
	return element
}

// Show is show(): the element marked as not printed.
//
// Deprecated: Drupal 11.4 deprecates show(); set #access to true for form elements and
// #printed to false for render elements.
func Show(element *phparray.Array) *phparray.Array {
	element.Set("#printed", false)
	return element
}

// ---- Tableselect --------------------------------------------------------------------------

// TableselectInfo is Tableselect::getInfo(). The tableselect type is not registered in
// Types() yet: its pre-render callbacks (preRenderTable, preRenderTableselect) are not
// ported.
func TableselectInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#js_select", true,
		"#multiple", true,
		"#responsive", true,
		"#sticky", false,
		"#pre_render", callables("Tableselect", "preRenderTable", "preRenderTableselect"),
		"#process", callables("Tableselect", "processTableselect"),
		"#options", phparray.New(),
		"#empty", "",
		"#theme", "table__tableselect",
	)
}

// ProcessTableselect is Tableselect::processTableselect(): a checkbox (or radio) for each
// option.
func ProcessTableselect(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	value := phparray.New()
	multiple := phparray.ToBool(element.Value("#multiple"))
	if multiple {
		if v, ok := element.Value("#value").(*phparray.Array); ok {
			value = v
		}
	} else {
		element.Set("#js_select", false)
	}
	element.Set("#tree", true)

	options, _ := element.Value("#options").(*phparray.Array)
	if options == nil || options.Len() == 0 {
		element.Set("#value", phparray.New())
		return element, nil
	}
	if d, ok := element.Get("#default_value"); !ok || d == nil || d == int64(0) {
		element.Set("#default_value", phparray.New())
	}
	for key, choice := range options.All() {
		if isset(element, key) {
			continue
		}
		opt, _ := choice.(*phparray.Array)
		disabled := opt != nil && phparray.ToBool(opt.Value("#disabled"))
		var attributes any = element.Value("#attributes")
		if a, ok := attributes.(*phparray.Array); ok {
			attributes = a.Copy()
		}
		var child *phparray.Array
		if multiple {
			var title any = ""
			if opt != nil {
				if t, ok := opt.Value("title").(*phparray.Array); ok {
					if data, ok := t.Value("data").(*phparray.Array); ok && phparray.ToBool(data.Value("#title")) {
						title = tr("Update @title", map[string]any{"@title": data.Value("#title")})
					}
				}
			}
			var def any
			if isset(value, key) {
				def = key
			}
			child = phparray.Of(
				"#type", "checkbox",
				"#title", title,
				"#title_display", "invisible",
				"#return_value", key,
				"#default_value", def,
				"#attributes", attributes,
				"#disabled", disabled,
				"#ajax", element.Value("#ajax"),
			)
		} else {
			parents := phparray.New()
			if p, ok := element.Value("#parents").(*phparray.Array); ok {
				parents = p.Copy()
			}
			var parts []string
			for _, p := range parents.Values() {
				parts = append(parts, phparray.ScalarString(p))
			}
			parts = append(parts, phparray.ScalarString(key))
			var def any
			if phparray.LooseEqual(element.Value("#default_value"), key) {
				def = key
			}
			child = phparray.Of(
				"#type", "radio",
				"#title", "",
				"#return_value", key,
				"#default_value", def,
				"#attributes", attributes,
				"#parents", parents,
				"#id", render.HTMLIDs(ctx).UniqueID("edit-"+strings.Join(parts, "-")),
				"#disabled", disabled,
				"#ajax", element.Value("#ajax"),
			)
		}
		if opt != nil && isset(opt, "#weight") {
			child.Set("#weight", opt.Value("#weight"))
		}
		element.Set(key, child)
	}
	return element, nil
}

// ---- MachineName --------------------------------------------------------------------------

// CSRFTokenGenerator is the part of the csrf_token service MachineName uses.
type CSRFTokenGenerator interface {
	Get(ctx context.Context, value string) string
}

// MachineName holds the services MachineName's callbacks take from the container.
type MachineName struct {
	// CurrentLangcode is language_manager's getCurrentLanguage()->getId().
	CurrentLangcode func(ctx context.Context) string
	// CSRF is the csrf_token service.
	CSRF CSRFTokenGenerator
	// AlterTransliterationOverrides is module_handler's
	// alter('transliteration_overrides', $overrides, $langcode); nil when no module
	// implements it.
	AlterTransliterationOverrides func(ctx context.Context, overrides *phparray.Array, langcode string) error
}

// ProcessMachineName is MachineName::processMachineName().
func (m *MachineName) ProcessMachineName(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	langcode := ""
	if m.CurrentLangcode != nil {
		langcode = m.CurrentLangcode(ctx)
	}
	addDefaults(element, phparray.Of(
		"#title", tr("Machine-readable name", nil),
		"#description", tr("A unique machine-readable name. Can only contain lowercase letters, numbers, and underscores.", nil),
		"#machine_name", phparray.New(),
		"#field_prefix", "",
		"#field_suffix", "",
		"#suffix", "",
	))
	mn, ok := element.Value("#machine_name").(*phparray.Array)
	if !ok {
		return nil, fmt.Errorf("%w: #machine_name must be an array", render.ErrInvalidArgument)
	}
	addDefaults(mn, phparray.Of(
		"source", phparray.List("label"),
		"target", "#"+phparray.ScalarString(element.Value("#id")),
		"label", tr("Machine name", nil),
		"replace_pattern", "[^a-z0-9_]+",
		"replace", "_",
		"standalone", false,
		"field_prefix", element.Value("#field_prefix"),
		"field_suffix", element.Value("#field_suffix"),
	))

	initial, _ := state.Get("machine_name.initial_values").(*phparray.Array)
	if initial == nil || initial.Len() == 0 {
		initial = phparray.New()
	}
	name := element.Value("#name")
	if !initial.Has(name) {
		initial.Set(name, element.Value("#default_value"))
		state.Set("machine_name.initial_values", initial)
	}

	if !isset(element, "#attributes") {
		element.Set("#attributes", phparray.New())
	}
	addDefaults(ensure(element, "#attributes"), phparray.Of("dir", "ltr"))

	if !phparray.ToBool(mn.Value("source")) {
		return element, nil
	}
	sourceParents := keysOf(mn.Value("source"))
	completeForm := state.CompleteForm()
	if completeForm == nil {
		return element, nil
	}
	found, exists := utility.GetValue(completeForm, sourceParents)
	if !exists {
		return element, nil
	}
	source, _ := found.(*phparray.Array)
	if source == nil || !isset(source, "#id") {
		return nil, fmt.Errorf("%w: The machine name element %q is defined before the source element %q, it must be defined after or the source element must specify an id.",
			render.ErrLogic, joinParents(keysOf(element.Value("#array_parents"))), joinParents(sourceParents))
	}
	suffixID := phparray.ScalarString(source.Value("#id")) + "-machine-name-suffix"
	mn.Set("suffix", "#"+suffixID)
	small := ` <small id="` + suffixID + `">&nbsp;</small>`
	if phparray.ToBool(mn.Value("standalone")) {
		element.Set("#suffix", phparray.ScalarString(element.Value("#suffix"))+small)
	} else {
		source = source.Copy()
		addDefaults(source, phparray.Of("#field_suffix", ""))
		source.Set("#field_suffix", phparray.ScalarString(source.Value("#field_suffix"))+small)
		if err := utility.SetValue(completeForm, append(slices.Clone(sourceParents), "#field_suffix"), source.Value("#field_suffix"), false); err != nil {
			return nil, err
		}
	}

	attached := ensure(element, "#attached")
	ensure(attached, "library").Append("core/drupal.machine-name")
	if m.CSRF != nil {
		mn.Set("replace_token", m.CSRF.Get(ctx, phparray.ScalarString(mn.Value("replace_pattern"))))
	} else {
		mn.Set("replace_token", nil)
	}
	allowed := map[string]bool{"replace_pattern": true, "replace_token": true, "replace": true, "maxlength": true,
		"target": true, "label": true, "field_prefix": true, "field_suffix": true, "suffix": true}
	settings := phparray.New()
	for k, v := range mn.All() {
		if s, ok := k.(string); ok && allowed[s] {
			settings.Set(k, v)
		}
	}
	drupalSettings := ensure(attached, "drupalSettings")
	ensure(drupalSettings, "machineName").Set("#"+phparray.ScalarString(source.Value("#id")), settings)
	drupalSettings.Set("langcode", langcode)
	overrides, err := m.transliterationLanguageOverrides(ctx, langcode)
	if err != nil {
		return nil, err
	}
	drupalSettings.Set("transliteration_language_overrides", overrides)
	return element, nil
}

// transliterationLanguageOverrides is MachineName::getTransliterationLanguageOverrides():
// [langcode => the Transliteration component's overrides for the language, altered by
// modules]. PHP caches the result per request in drupal_static(); Go computes it each time.
func (m *MachineName) transliterationLanguageOverrides(ctx context.Context, langcode string) (*phparray.Array, error) {
	overrides := phparray.New()
	for _, o := range transliterationOverrides[langcode] {
		overrides.Set(o.code, o.text)
	}
	if m.AlterTransliterationOverrides != nil {
		if err := m.AlterTransliterationOverrides(ctx, overrides, langcode); err != nil {
			return nil, err
		}
	}
	return phparray.Of(langcode, overrides), nil
}

type override struct {
	code int64
	text string
}

// transliterationOverrides are core/lib/Drupal/Component/Transliteration/data/{da,de,eo,kg,uk}.php,
// the language-specific overrides that the Transliteration component ships.
var transliterationOverrides = map[string][]override{
	"da": {{0xC5, "Aa"}, {0xD8, "Oe"}, {0xE5, "aa"}, {0xF8, "oe"}},
	"de": {{0xC4, "Ae"}, {0xD6, "Oe"}, {0xDC, "Ue"}, {0xE4, "ae"}, {0xF6, "oe"}, {0xFC, "ue"}},
	"eo": {{0x18, "Cx"}, {0x19, "cx"}, {0x11C, "Gx"}, {0x11D, "gx"}, {0x124, "Hx"}, {0x125, "hx"},
		{0x134, "Jx"}, {0x135, "jx"}, {0x15C, "Sx"}, {0x15D, "sx"}, {0x16C, "Ux"}, {0x16D, "ux"}},
	"kg": {{0x41, "E"}, {0x416, "C"}, {0x419, "J"}, {0x425, "X"}, {0x426, "TS"}, {0x429, "SCH"},
		{0x42E, "JU"}, {0x42F, "JA"}, {0x436, "c"}, {0x439, "j"}, {0x445, "x"}, {0x446, "ts"},
		{0x449, "sch"}, {0x44E, "ju"}, {0x44F, "ja"}, {0x451, "e"}, {0x4A2, "H"}, {0x4A3, "h"},
		{0x4AE, "W"}, {0x4AF, "w"}, {0x4E8, "Q"}, {0x4E9, "q"}},
	"uk": {{0x413, "H"}, {0x433, "h"}, {0x404, "Ye"}, {0x454, "ye"}, {0x418, "Y"}, {0x438, "y"},
		{0x407, "Yi"}, {0x457, "yi"}, {0x426, "Ts"}, {0x446, "ts"}, {0x429, "Shch"}, {0x449, "shch"},
		{0x2bc, ""}, {0x27, ""}, {0x2019, ""}},
}

func keysOf(v any) []any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Values()
	}
	return nil
}

func joinParents(parents []any) string {
	parts := make([]string, len(parents))
	for i, p := range parents {
		parts[i] = phparray.ScalarString(p)
	}
	return strings.Join(parts, "][")
}

// ---- HtmlTag ------------------------------------------------------------------------------

// PreRenderHTMLTag is HtmlTag::preRenderHtmlTag().
func PreRenderHTMLTag(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	return preRenderHTMLTag(ctx, element)
}
