// Package text is Drupal's text module (core/modules/text): formatted text field types.
//
// It is an sdk module (doc 03): New and Module.Register (module.go) declare its services;
// plugin/main.go is the plugin-mode shim. The pieces map to Drupal's as follows:
//
//   - TextItemBase, TextItem (text), TextLongItem (text_long), TextWithSummaryItem
//     (text_with_summary): the field types, registered with field.RegisterFieldType under
//     the Drupal\text namespace (text.go)
//   - TextProcessed: the computed processed/summary_processed properties, which render a
//     processed_text element (modules/filter) through the typed data manager's "renderer"
//     service
//   - TextFieldItemList: a FieldItemList (its default value form validation is not ported)
//   - TextSummary (service Drupal\text\TextSummary) and text_summary(): summary.go
//
// Not ported: the formatters (text_default, text_summary_or_trimmed, text_trimmed), the
// widgets (text_textfield, text_textarea, text_textarea_with_summary) and TextHooks::help()
// — no field formatter/widget plugin managers exist yet; the migrate field plugins.
package text
