// Package element is Drupal\Core\Render\Element: the render and form element types. Each type
// is an ElementType with getInfo(); its callbacks are registered under their PHP callable
// names (Drupal\Core\Render\Element\Textfield::preRenderTextfield), which render arrays use.
//
// Ported so far: the types the login form uses (form, textfield, password, hidden, token,
// value, item, actions, submit, button, container) and the page's (html, page, page_title,
// status_messages, link).
package element

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

const ns = `Drupal\Core\Render\Element\`

// Types are the element types by #type.
func Types() map[string]render.ElementType {
	types := formTypes()
	for k, v := range pageTypes() {
		types[k] = v
	}
	return types
}

func formTypes() map[string]render.ElementType {
	return map[string]render.ElementType{
		"form":      {Class: ns + "Form", Info: formInfo},
		"textfield": {Class: ns + "Textfield", Form: true, Info: textfieldInfo},
		"password":  {Class: ns + "Password", Form: true, Info: passwordInfo},
		"hidden":    {Class: ns + "Hidden", Form: true, Info: hiddenInfo},
		"token":     {Class: ns + "Token", Form: true, Info: tokenInfo},
		"value":     {Class: ns + "Value", Form: true, Info: valueInfo},
		"item":      {Class: ns + "Item", Form: true, Info: itemInfo},
		"actions":   {Class: ns + "Actions", Info: actionsInfo},
		"submit":    {Class: ns + "Submit", Form: true, Info: submitInfo},
		"button":    {Class: ns + "Button", Form: true, Info: buttonInfo},
		"container": {Class: ns + "Container", Info: containerInfo},
	}
}

func callables(class string, methods ...string) *phparray.Array {
	out := phparray.New()
	for _, m := range methods {
		out.Append(ns + class + "::" + m)
	}
	return out
}

func formInfo() *phparray.Array {
	return phparray.Of("#method", "post", "#theme_wrappers", phparray.List("form"))
}

func textfieldInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#size", int64(60),
		"#maxlength", int64(128),
		"#autocomplete_route_name", false,
		"#process", callables("Textfield", "processAutocomplete", "processAjaxForm", "processPattern", "processGroup"),
		"#pre_render", callables("Textfield", "preRenderTextfield", "preRenderGroup"),
		"#theme", "input__textfield",
		"#theme_wrappers", phparray.List("form_element"),
	)
}

func passwordInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#size", int64(60),
		"#maxlength", int64(128),
		"#process", callables("Password", "processAjaxForm", "processPattern"),
		"#pre_render", callables("Password", "preRenderPassword"),
		"#theme", "input__password",
		"#theme_wrappers", phparray.List("form_element"),
	)
}

func hiddenInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#process", callables("Hidden", "processAjaxForm"),
		"#pre_render", callables("Hidden", "preRenderHidden"),
		"#theme", "input__hidden",
	)
}

func tokenInfo() *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#pre_render", callables("Token", "preRenderHidden"),
		"#theme", "input__hidden",
	)
}

func valueInfo() *phparray.Array { return phparray.Of("#input", true) }

func itemInfo() *phparray.Array {
	return phparray.Of("#input", true, "#markup", "", "#theme_wrappers", phparray.List("form_element"))
}

func actionsInfo() *phparray.Array {
	return phparray.Of(
		"#process", callables("Actions", "preRenderActionsDropbutton", "processActions", "processContainer"),
		"#weight", int64(100),
		"#theme_wrappers", phparray.List("container"),
	)
}

func buttonInfoFor(class string) *phparray.Array {
	return phparray.Of(
		"#input", true,
		"#name", "op",
		"#is_button", true,
		"#submit_button", true,
		"#executes_submit_callback", false,
		"#limit_validation_errors", false,
		"#process", callables(class, "processButton", "processAjaxForm"),
		"#pre_render", callables(class, "preRenderButton"),
		"#theme_wrappers", phparray.List("input__submit"),
	)
}

func buttonInfo() *phparray.Array { return buttonInfoFor("Button") }

// submitInfo is ['#executes_submit_callback' => TRUE] + parent::getInfo().
func submitInfo() *phparray.Array {
	out := phparray.Of("#executes_submit_callback", true)
	for k, v := range buttonInfoFor("Submit").All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

func containerInfo() *phparray.Array {
	return phparray.Of(
		"#optional", false,
		"#process", callables("Container", "processGroup", "processContainer"),
		"#pre_render", callables("Container", "preRenderGroup", "preRenderContainer"),
		"#theme_wrappers", phparray.List("container"),
	)
}

// Callbacks are the element types' callbacks by their PHP callable names.
func Callbacks() map[string]any {
	out := map[string]any{}
	add := func(class, method string, fn any) { out[ns+class+"::"+method] = fn }
	for _, class := range []string{"Textfield", "Password", "Hidden", "Token", "Value", "Item", "Submit", "Button", "Container", "Actions"} {
		add(class, "processAjaxForm", form.ProcessFunc(processAjaxForm))
		add(class, "processGroup", form.ProcessFunc(processGroup))
		add(class, "preRenderGroup", render.PreRenderFunc(preRenderGroup))
		add(class, "processPattern", form.ProcessFunc(processPattern))
		add(class, "valueCallback", form.ValueFunc(nullValue))
	}
	add("Textfield", "processAutocomplete", form.ProcessFunc(processAutocomplete))
	add("Textfield", "preRenderTextfield", render.PreRenderFunc(preRenderTextfield))
	add("Textfield", "valueCallback", form.ValueFunc(textfieldValue))
	add("Password", "preRenderPassword", render.PreRenderFunc(preRenderPassword))
	add("Password", "valueCallback", form.ValueFunc(scalarStringValue))
	add("Token", "valueCallback", form.ValueFunc(scalarStringValue))
	for _, class := range []string{"Hidden", "Token"} {
		add(class, "preRenderHidden", render.PreRenderFunc(preRenderHidden))
	}
	for _, class := range []string{"Submit", "Button"} {
		add(class, "processButton", form.ProcessFunc(processButton))
		add(class, "preRenderButton", render.PreRenderFunc(preRenderButton))
	}
	add("Actions", "preRenderActionsDropbutton", form.ProcessFunc(preRenderActionsDropbutton))
	add("Actions", "processActions", form.ProcessFunc(processActions))
	for _, class := range []string{"Container", "Actions"} {
		add(class, "processContainer", form.ProcessFunc(processContainer))
		add(class, "preRenderContainer", render.PreRenderFunc(preRenderContainer))
	}
	return out
}

// ---- helpers ------------------------------------------------------------------------------

func ensure(a *phparray.Array, key any) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

func isset(a *phparray.Array, key any) bool {
	v, ok := a.Get(key)
	return ok && v != nil
}

func isScalar(v any) bool {
	switch v.(type) {
	case bool, int, int64, float64, string:
		return true
	}
	return false
}

// setAttributes is RenderElementBase::setAttributes(): the given classes, and required and
// error classes and attributes.
func setAttributes(element *phparray.Array, classes ...string) {
	attrs := ensure(element, "#attributes")
	if len(classes) > 0 {
		list := ensure(attrs, "class")
		for _, c := range classes {
			list.Append(c)
		}
	}
	if phparray.ToBool(element.Value("#required")) {
		ensure(attrs, "class").Append("required")
		attrs.Set("required", "required")
	}
	if isset(element, "#parents") && isset(element, "#errors") && phparray.ToBool(element.Value("#validated")) {
		ensure(attrs, "class").Append("error")
		attrs.Set("aria-invalid", "true")
	}
}

// ---- value callbacks ----------------------------------------------------------------------

// nullValue is FormElementBase::valueCallback().
func nullValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	return nil, nil
}

// textfieldValue is Textfield::valueCallback(): line breaks removed.
func textfieldValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if input == false || input == nil {
		return nil, nil
	}
	if !isScalar(input) {
		input = ""
	}
	return strings.NewReplacer("\r", "", "\n", "").Replace(phparray.ScalarString(input)), nil
}

// scalarStringValue is Password::valueCallback() and Token::valueCallback().
func scalarStringValue(ctx context.Context, element *phparray.Array, input any, state *form.State) (any, error) {
	if input == false || input == nil {
		return nil, nil
	}
	if !isScalar(input) {
		return "", nil
	}
	return phparray.ScalarString(input), nil
}

// ---- process callbacks --------------------------------------------------------------------

// processAjaxForm is RenderElementBase::processAjaxForm(), preRenderAjaxForm(): Ajax
// behaviours are not ported, so an element with #ajax is an error.
func processAjaxForm(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	return preRenderAjaxForm(element)
}

func preRenderAjaxForm(element *phparray.Array) (*phparray.Array, error) {
	if element.Has("#ajax_processed") {
		return element, nil
	}
	element.Set("#ajax_processed", false)
	if !phparray.ToBool(element.Value("#ajax")) {
		return element, nil
	}
	return nil, errNotPorted("#ajax")
}

// processPattern is FormElementBase::processPattern() (validatePattern is not ported, so a
// #pattern element is an error).
func processPattern(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if isset(element, "#pattern") && !isset(ensure(element, "#attributes"), "pattern") {
		return nil, errNotPorted("#pattern")
	}
	return element, nil
}

// processAutocomplete is FormElementBase::processAutocomplete() (autocomplete routes are not
// ported, so an element with one is an error).
func processAutocomplete(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if phparray.ToBool(element.Value("#autocomplete_route_name")) {
		return nil, errNotPorted("#autocomplete_route_name")
	}
	return element, nil
}

// processGroup is RenderElementBase::processGroup(): the element's group is recorded in the
// form state, and #groups points at the form state's groups.
func processGroup(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	var parts []string
	if parents, ok := element.Value("#parents").(*phparray.Array); ok {
		for _, p := range parents.Values() {
			parts = append(parts, phparray.ScalarString(p))
		}
	}
	groups := state.Groups()
	ensure(groups, strings.Join(parts, "][")).Set("#group_exists", true)
	element.Set("#groups", groups)
	if group, ok := element.Get("#group"); ok && group != nil {
		ensure(groups, group).Append(element)
	}
	return element, nil
}

// processButton is Button::processButton().
func processButton(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if v, ok := element.Get("#limit_validation_errors"); ok && v != nil && v != false {
		ensure(element, "#attributes").Set("formnovalidate", "formnovalidate")
	}
	return element, nil
}

// processActions is Actions::processActions().
func processActions(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	ensure(ensure(element, "#attributes"), "class").Append("form-actions")
	return element, nil
}

// preRenderActionsDropbutton is Actions::preRenderActionsDropbutton(). Dropbuttons are not
// ported, so an action with #dropbutton is an error.
func preRenderActionsDropbutton(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	children, err := render.Children(element, true)
	if err != nil {
		return nil, err
	}
	for _, key := range children {
		if child, ok := element.Value(key).(*phparray.Array); ok && isset(child, "#dropbutton") {
			return nil, errNotPorted("#dropbutton")
		}
	}
	return element, nil
}

// processContainer is Container::processContainer().
func processContainer(ctx context.Context, element *phparray.Array, state *form.State, complete *phparray.Array) (*phparray.Array, error) {
	if !isset(element, "#id") {
		var parts []string
		if parents, ok := element.Value("#parents").(*phparray.Array); ok {
			for _, p := range parents.Values() {
				parts = append(parts, phparray.ScalarString(p))
			}
		}
		element.Set("#id", render.HTMLIDs(ctx).UniqueID(strings.Join(parts, "-")+"-wrapper"))
	}
	return element, nil
}

// ---- pre-render callbacks -----------------------------------------------------------------

// preRenderGroup is RenderElementBase::preRenderGroup().
func preRenderGroup(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if !isset(element, "#parents") || !isset(element, "#groups") {
		return element, nil
	}
	var parts []string
	for _, p := range element.Value("#parents").(*phparray.Array).Values() {
		parts = append(parts, phparray.ScalarString(p))
	}
	groups, _ := element.Value("#groups").(*phparray.Array)
	own, _ := groups.Value(strings.Join(parts, "][")).(*phparray.Array)
	if own != nil {
		children, err := render.Children(own, false)
		if err != nil {
			return nil, err
		}
		if len(children) > 0 {
			for _, key := range children {
				child, _ := own.Value(key).(*phparray.Array)
				if child == nil {
					continue
				}
				child = child.Copy()
				child.Set("#group_details", true)
				element.Append(child)
			}
			element.Set("#sorted", false)
		}
	}
	if group, ok := element.Get("#group"); ok && group != nil {
		ensure(ensure(element, "#attached"), "library").Append("core/drupal.form")
		g, _ := groups.Value(group).(*phparray.Array)
		switch {
		case g == nil || !g.Has("#group_exists"):
		case phparray.ToBool(element.Value("#group_details")):
		default:
			if kids, _ := render.Children(g, false); len(kids) > 0 {
				element.Set("#printed", true)
			}
		}
	}
	return element, nil
}

// preRenderTextfield is Textfield::preRenderTextfield().
func preRenderTextfield(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	ensure(element, "#attributes").Set("type", "text")
	render.SetAttributes(element, phparray.List("id", "name", "value", "size", "maxlength", "placeholder"))
	setAttributes(element, "form-text")
	return element, nil
}

// preRenderPassword is Password::preRenderPassword().
func preRenderPassword(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	ensure(element, "#attributes").Set("type", "password")
	render.SetAttributes(element, phparray.List("id", "name", "size", "maxlength", "placeholder"))
	setAttributes(element, "form-text")
	return element, nil
}

// preRenderHidden is Hidden::preRenderHidden().
func preRenderHidden(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	ensure(element, "#attributes").Set("type", "hidden")
	render.SetAttributes(element, phparray.List("name", "value"))
	return element, nil
}

// preRenderButton is Button::preRenderButton().
func preRenderButton(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	attrs := ensure(element, "#attributes")
	if phparray.ToBool(element.Value("#submit_button")) {
		attrs.Set("type", "submit")
	} else {
		attrs.Set("type", "button")
	}
	render.SetAttributes(element, phparray.List("id", "name", "value"))
	class := ensure(attrs, "class")
	class.Append("button")
	if t := element.Value("#button_type"); phparray.ToBool(t) {
		class.Append("button--" + phparray.ScalarString(t))
	}
	class.Append("js-form-submit")
	class.Append("form-submit")
	if phparray.ToBool(attrs.Value("disabled")) {
		class.Append("is-disabled")
	}
	return element, nil
}

// preRenderContainer is Container::preRenderContainer().
func preRenderContainer(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if !phparray.ToBool(element.Value("#printed")) && phparray.ToBool(element.Value("#optional")) {
		visible, err := render.VisibleChildren(element)
		if err != nil {
			return nil, err
		}
		if len(visible) == 0 {
			element.Set("#printed", true)
		}
	}
	return element, nil
}

type notPortedError string

func (e notPortedError) Error() string {
	return "element: " + string(e) + " is not supported by Gopal yet"
}

func errNotPorted(what string) error { return notPortedError(what) }
