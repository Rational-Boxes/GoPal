// Package claro is the Go part of the Claro administration theme (core/themes/claro): the
// hooks of ClaroHooks. The templates, CSS and JavaScript are Drupal's own files.
//
// Ported so far: what the login, front and ban admin pages use (block, form element, input,
// local tasks, status messages, table, links and dropbuttons, the container and operations
// parts of element_info_alter). Not ported yet: the other
// ClaroHooks preprocess and form alter hooks, and page_attachments_alter.
package claro

import (
	"context"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Path is the theme's directory relative to the Drupal root.
const Path = "core/themes/claro"

// ThemeExtension is Claro's part in the theme system.
func ThemeExtension() *theme.Extension {
	return &theme.Extension{
		Name: "claro",
		Path: Path,
		Preprocess: map[string]theme.PreprocessFunc{
			"preprocess_admin_block":            preprocessAdminBlock,
			"preprocess_admin_block_content":    preprocessAdminBlockContent,
			"preprocess_block":                  preprocessBlock,
			"preprocess_menu_local_tasks":       preprocessMenuLocalTasks,
			"preprocess_menu_local_task":        preprocessMenuLocalTask,
			"preprocess_form_element":           preprocessFormElement,
			"preprocess_form_element__password": preprocessFormElementPassword,
			"preprocess_input":                  preprocessInput,
			"preprocess_status_messages":        preprocessStatusMessages,
			"preprocess_table":                  preprocessTable,
			"preprocess_links":                  preprocessLinks,
			"preprocess_links__dropbutton":      preprocessLinksDropbutton,
			"preprocess_details":                preprocessDetails,
			"preprocess_select":                 preprocessSelect,
		},
		SuggestionsAlter: map[string]theme.SuggestionsAlterFunc{
			"form_element": suggestionsFormElementAlter,
			"details":      suggestionsDetailsAlter,
		},
		RegistryAlter: registryAlter,
	}
}

// registryAlter is themeRegistryAlter().
func registryAlter(registry *phparray.Array) error {
	if info, ok := registry.Value("admin_block_content").(*phparray.Array); ok && info.Len() > 0 {
		path(info, "variables").Set("attributes", phparray.New())
	}
	if info, ok := registry.Value("text_format_wrapper").(*phparray.Array); ok && info.Len() > 0 {
		path(info, "variables").Set("disabled", false)
	}
	return nil
}

func arrayOf(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

// path returns a[k1][k2]..., creating arrays on the way ($a[k1][k2] = ... in PHP).
func path(a *phparray.Array, keys ...any) *phparray.Array {
	for _, k := range keys {
		next, ok := a.Value(k).(*phparray.Array)
		if !ok {
			next = phparray.New()
			a.Set(k, next)
		}
		a = next
	}
	return a
}

// suggestionsFormElementAlter is themeSuggestionsFormElementAlter().
func suggestionsFormElementAlter(ctx context.Context, suggestions *[]string, variables *phparray.Array, hook string) error {
	if t := arrayOf(variables.Value("element")).Value("#type"); phparray.ToBool(t) {
		*suggestions = append(*suggestions, "form_element__"+phparray.ScalarString(t))
	}
	return nil
}

// preprocessMenuLocalTasks is preprocessMenuLocalTasks().
func preprocessMenuLocalTasks(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	navTabs := func() *phparray.Array { return phparray.Of("library", phparray.List("claro/drupal.nav-tabs")) }
	if phparray.ToBool(variables.Value("primary")) {
		path(variables, "primary").Set("#attached", navTabs())
	} else if phparray.ToBool(variables.Value("secondary")) {
		path(variables, "secondary").Set("#attached", navTabs())
	}
	for _, level := range []string{"primary", "secondary"} {
		tasks := path(variables, level)
		children, err := render.Children(tasks, false)
		if err != nil {
			return err
		}
		for _, key := range children {
			path(tasks, key).Set("#level", level)
		}
	}
	return nil
}

// preprocessMenuLocalTask is preprocessMenuLocalTask().
func preprocessMenuLocalTask(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	class := path(variables, "link", "#options", "attributes", "class")
	class.Append("tabs__link")
	class.Append("js-tabs-link")
	if variables.Value("is_active") == true {
		class.Append("is-active")
	}
	if level, ok := arrayOf(variables.Value("element")).Get("#level"); ok && level != nil {
		variables.Set("level", level)
	}
	return nil
}

// preprocessBlock is preprocessBlock(): contextual links are removed except for Layout
// Builder blocks.
func preprocessBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	titleSuffix, ok := variables.Value("title_suffix").(*phparray.Array)
	if !ok || titleSuffix.Value("contextual_links") == nil {
		return nil
	}
	elements := arrayOf(variables.Value("elements"))
	if arrayOf(elements.Value("#contextual_links")).Value("layout_builder_block") != nil {
		return nil
	}
	titleSuffix.Delete("contextual_links")
	elements.Delete("#contextual_links")
	if attrs, ok := variables.Value("attributes").(*phparray.Array); ok {
		kept := phparray.New()
		for k, v := range arrayOf(attrs.Value("class")).All() {
			if v != "contextual-region" {
				kept.Set(k, v)
			}
		}
		attrs.Set("class", kept)
	} else if attrs, ok := variables.Value("attributes").(*coretemplate.Attribute); ok {
		attrs.RemoveClass("contextual-region")
	}
	return nil
}

// preprocessFormElement is preprocessFormElement().
func preprocessFormElement(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	if phparray.ToBool(arrayOf(variables.Value("element")).Value("#errors")) {
		path(variables, "label", "#attributes", "class").Append("has-error")
	}
	if phparray.ToBool(variables.Value("disabled")) {
		path(variables, "label", "#attributes", "class").Append("is-disabled")
		if d, ok := variables.Value("description").(*phparray.Array); ok {
			if a, ok := d.Value("attributes").(*coretemplate.Attribute); ok {
				a.AddClass("is-disabled")
			}
		}
	}
	return nil
}

// preprocessFormElementPassword is preprocessFormElementPassword().
func preprocessFormElementPassword(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	parents := arrayOf(arrayOf(variables.Value("element")).Value("#array_parents")).Values()
	if slices.Contains(parents, any("pass1")) {
		theme.AddClass(variables, "attributes", "password-confirm__password")
	}
	if slices.Contains(parents, any("pass2")) {
		theme.AddClass(variables, "attributes", "password-confirm__confirm")
	}
	return nil
}

var textTypes = []string{"text", "email", "tel", "number", "search", "password", "date", "time", "file", "color", "datetime-local", "url", "month", "week"}

// preprocessInput is preprocessInput().
func preprocessInput(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	if element.Value("#title_display") == "attribute" {
		if title := stringOf(element.Value("#title")); title != "" {
			theme.SetAttribute(variables, "attributes", "title", title)
		}
	}
	typeAPI := stringOf(element.Value("#type"))
	typeValue, _ := theme.AttributeValue(variables, "attributes", "type")
	typeHTML := stringOf(typeValue)
	if slices.Contains(textTypes, typeHTML) {
		theme.AddClass(variables, "attributes", "form-element",
			utility.GetClass("form-element--type-"+typeHTML),
			utility.GetClass("form-element--api-"+typeAPI))
		if phparray.ToBool(element.Value("#autocomplete_route_name")) {
			variables.Set("autocomplete_message", "Loading…")
		}
	}
	if typeHTML == "checkbox" || typeHTML == "radio" {
		theme.AddClass(variables, "attributes", "form-boolean", utility.GetClass("form-boolean--type-"+typeHTML))
	}
	return nil
}

// preprocessStatusMessages is preprocessStatusMessages().
func preprocessStatusMessages(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	ids := phparray.New()
	htmlIDs := render.HTMLIDs(ctx)
	for messageType := range arrayOf(variables.Value("message_list")).All() {
		t := phparray.ScalarString(messageType)
		ids.Set(messageType, htmlIDs.UniqueID("message-"+t+"-title"))
	}
	variables.Set("title_ids", ids)
	return nil
}

func stringOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case interface{ String() string }:
		return x.String()
	}
	return phparray.ScalarString(v)
}

// preRenderClass is Drupal\claro\ClaroPreRender.
const preRenderClass = `Drupal\claro\ClaroPreRender`

// ElementInfoAlter is ClaroHooks::elementInfoAlter() for the element types Gopal has.
func ElementInfoAlter(types *phparray.Array) {
	if container, ok := types.Value("container").(*phparray.Array); ok {
		preRenders := phparray.List(preRenderClass + "::container")
		if existing, ok := container.Value("#pre_render").(*phparray.Array); ok {
			for _, v := range existing.Values() {
				preRenders.Append(v)
			}
		}
		container.Set("#pre_render", preRenders)
	}
	if operations, ok := types.Value("operations").(*phparray.Array); ok {
		// In Claro, Operations always use the extrasmall dropbutton variant.
		preRenders := phparray.List(preRenderClass + "::operations")
		if existing, ok := operations.Value("#pre_render").(*phparray.Array); ok {
			for _, v := range existing.Values() {
				preRenders.Append(v)
			}
		}
		operations.Set("#pre_render", preRenders)
		path(operations, "#attached", "library").Append("core/drupal.dialog.ajax")
	}
	if messages, ok := types.Value("status_messages").(*phparray.Array); ok {
		preRenders, ok := messages.Value("#pre_render").(*phparray.Array)
		if !ok {
			preRenders = phparray.New()
			messages.Set("#pre_render", preRenders)
		}
		preRenders.Append(preRenderClass + "::messagePlaceholder")
	}
}

// Callbacks are Claro's render callbacks by their PHP callable names.
func Callbacks() map[string]any {
	return map[string]any{
		preRenderClass + "::container":          render.PreRenderFunc(preRenderContainer),
		preRenderClass + "::messagePlaceholder": render.PreRenderFunc(messagePlaceholder),
		preRenderClass + "::operations":         render.PreRenderFunc(preRenderOperations),
	}
}

// preRenderContainer is ClaroPreRender::container().
func preRenderContainer(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if !phparray.ToBool(element.Value("#accordion")) {
		return element, nil
	}
	path(element, "#attributes", "class").Append("accordion")
	advanced := path(element, "#groups", "advanced")
	keys, err := render.Children(advanced, true)
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		item := path(advanced, key)
		path(item, "#attributes", "class").Append("accordion__item")
		if item.Value("#type") == "details" {
			item.Set("#accordion_item", true)
		}
	}
	return element, nil
}

// preRenderOperations is ClaroPreRender::operations().
func preRenderOperations(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if !phparray.ToBool(element.Value("#dropbutton_type")) {
		element.Set("#dropbutton_type", "extrasmall")
	}
	return element, nil
}

// messagePlaceholder is ClaroPreRender::messagePlaceholder().
func messagePlaceholder(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if fallback, ok := element.Value("fallback").(*phparray.Array); ok && fallback.Has("#markup") {
		fallback.Set("#markup", `<div data-drupal-messages-fallback class="hidden messages-list"></div>`)
	}
	return element, nil
}

// suggestionsDetailsAlter is themeSuggestionsDetailsAlter().
func suggestionsDetailsAlter(ctx context.Context, suggestions *[]string, variables *phparray.Array, hook string) error {
	if phparray.ToBool(arrayOf(variables.Value("element")).Value("#vertical_tab_item")) {
		*suggestions = append(*suggestions, "details__vertical_tabs")
	}
	return nil
}

// preprocessDetails is preprocessDetails().
func preprocessDetails(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	if phparray.ToBool(element.Value("#accordion_item")) {
		// Details should appear as an accordion item.
		variables.Set("accordion_item", true)
	}
	if phparray.ToBool(element.Value("#accordion")) {
		// Details should appear as a standalone accordion.
		variables.Set("accordion", true)
	}
	if element.Value("#theme") == "file_widget_multiple" {
		// Mark the details required if needed: the state of the first child.
		if first, ok := element.Value(int64(0)).(*phparray.Array); ok && first.Value("#required") != nil {
			variables.Set("required", first.Value("#required"))
		} else {
			variables.Set("required", phparray.ToBool(element.Value("#required")))
		}
		if e, ok := element.Get("#errors"); ok && e != nil && variables.Value("errors") != nil && phparray.LooseEqual(e, variables.Value("errors")) {
			variables.Delete("errors")
		}
	}
	variables.Set("disabled", phparray.ToBool(element.Value("#disabled")))
	return nil
}

// preprocessSelect is preprocessSelect().
func preprocessSelect(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element := arrayOf(variables.Value("element"))
	if element.Value("#title_display") == "attribute" {
		if title := stringOf(element.Value("#title")); title != "" {
			theme.SetAttribute(variables, "attributes", "title", title)
		}
	}
	if phparray.ToBool(element.Value("#multiple")) {
		theme.AddClass(variables, "attributes", "form-element", "form-element--type-select-multiple")
	} else {
		theme.AddClass(variables, "attributes", "form-element", "form-element--type-select")
	}
	if class, ok := theme.AttributeValue(variables, "attributes", "class"); ok {
		if list, ok := class.(*phparray.Array); ok {
			for _, c := range list.Values() {
				if c == "block-region-select" {
					theme.AddClass(variables, "attributes", "form-element--extrasmall")
					break
				}
			}
		}
	}
	return nil
}
