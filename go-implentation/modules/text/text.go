package text

import (
	"context"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter"
)

// Namespace is the text module's PHP namespace.
const Namespace = `Drupal\text`

// The text module's classes.
const (
	ClassTextItemBase        = Namespace + `\Plugin\Field\FieldType\TextItemBase`
	ClassTextItem            = Namespace + `\Plugin\Field\FieldType\TextItem`
	ClassTextLongItem        = Namespace + `\Plugin\Field\FieldType\TextLongItem`
	ClassTextWithSummaryItem = Namespace + `\Plugin\Field\FieldType\TextWithSummaryItem`
	ClassTextFieldItemList   = Namespace + `\Plugin\Field\FieldType\TextFieldItemList`
	ClassTextProcessed       = Namespace + `\TextProcessed`
)

// ServiceRenderer is the renderer service TextProcessed renders with.
const ServiceRenderer = "renderer"

func t(s string, args crender.Args) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, args, nil, nil)
}

func descriptions(lines ...string) *phparray.Array {
	out := phparray.New()
	for _, l := range lines {
		out.Append(t(l, nil))
	}
	return out
}

// merge is `$a + $b`.
func merge(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	if b != nil {
		for k, v := range b.All() {
			if !out.Has(k) {
				out.Set(k, v)
			}
		}
	}
	return out
}

func parentClass(class string) *field.Class {
	if c := field.LookupClass(class); c != nil {
		return c
	}
	return &field.Class{}
}

func registerItem(c field.Class, create func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error)) {
	field.RegisterClass(c)
	typeddata.RegisterClass(typeddata.Class{Name: c.Name, Parent: c.Parent, Interfaces: []string{field.InterfaceFieldItem}, CreateInstance: create})
}

// TextItemBase is TextItemBase: value, format and the computed processed property.
type TextItemBase struct{ field.FieldItemBase }

// textItemBasePropertyDefinitions is TextItemBase::propertyDefinitions().
func textItemBasePropertyDefinitions(storage field.FieldStorageDefinitionInterface) *phparray.Array {
	value := typeddata.Create("string")
	value.SetLabel(t("Text", nil))
	value.SetRequired(true)
	format := typeddata.Create("filter_format")
	format.SetLabel(t("Text format", nil))
	format.SetSetting("allowed_formats", storage.Setting("allowed_formats"))
	processed := typeddata.Create("string")
	processed.SetLabel(t("Processed text", nil))
	processed.SetDescription(t("The text with the text format applied.", nil))
	processed.SetComputed(true)
	processed.SetClass(`\` + ClassTextProcessed)
	processed.SetSetting("text source", "value")
	processed.SetInternal(false)
	return phparray.Of("value", value, "format", format, "processed", processed)
}

// ApplyDefaultValue is applyDefaultValue(): only the format, NULL.
func (i *TextItemBase) ApplyDefaultValue(notify bool) (typeddata.TypedDataInterface, error) {
	// @todo Add in the filter default format here.
	if err := i.This().SetValue(phparray.Of("format", nil), notify); err != nil {
		return nil, err
	}
	return i.This(), nil
}

// IsEmpty is isEmpty(): the value is NULL or "".
func (i *TextItemBase) IsEmpty() bool {
	v := i.Property("value")
	return v == nil || v == ""
}

// OnChange is onChange(): the processed properties that depend on the changed property are
// unset.
func (i *TextItemBase) OnChange(propertyName any, notify bool) {
	name := phparray.ScalarString(propertyName)
	if def, ok := i.DataDefinition().(typeddata.ComplexDataDefinitionInterface); ok {
		for property, d := range def.PropertyDefinitions().All() {
			pd, _ := d.(typeddata.DataDefinitionInterface)
			if pd == nil || strings.TrimPrefix(pd.Class(), `\`) != ClassTextProcessed {
				continue
			}
			if name == "format" || phparray.ScalarString(pd.Setting("text source")) == name {
				_ = i.WritePropertyValue(phparray.ScalarString(property), nil)
			}
		}
	}
	i.FieldItemBase.OnChange(propertyName, notify)
}

// textItemBaseCalculateDependencies is TextItemBase::calculateDependencies(): the allowed
// formats are config dependencies.
func textItemBaseCalculateDependencies(definition field.FieldDefinitionInterface) *phparray.Array {
	var dependencies *phparray.Array
	if p := parentClass(field.ClassFieldItemBase).CalculateDependencies; p != nil {
		dependencies = p(definition)
	}
	if dependencies == nil {
		dependencies = phparray.New()
	}
	formatDependencies := phparray.New()
	if allowed, ok := definition.Setting("allowed_formats").(*phparray.Array); ok {
		for _, id := range allowed.Values() {
			formatDependencies.Append("filter.format." + phparray.ScalarString(id))
		}
	}
	config, _ := dependencies.Value("config").(*phparray.Array)
	merged := phparray.New()
	if config != nil {
		for _, v := range config.Values() {
			merged.Append(v)
		}
	}
	for _, v := range formatDependencies.Values() {
		merged.Append(v)
	}
	dependencies.Set("config", merged)
	return dependencies
}

// GenerateSampleValue is TextItemBase::generateSampleValue(). fallbackFormat is
// FilterFormatRepository::getFallbackFormatId() (the field definition gives no container;
// SampleFallbackFormat supplies it).
func GenerateSampleValue(definition field.FieldDefinitionInterface) (*phparray.Array, error) {
	random := utility.NewRandom()
	var value string
	maxLength := phparray.ToInt(definition.Setting("max_length"))
	if maxLength == 0 {
		// Textarea handling.
		value = random.Paragraphs(2)
	} else {
		// Textfield handling.
		max := int64(math.Ceil(float64(maxLength) / 3))
		value = random.Sentences(int(mtRand(1, max)), false)
		if int64(len(value)) > maxLength {
			value = value[:maxLength]
		}
	}
	var format any
	if SampleFallbackFormat != nil {
		format = SampleFallbackFormat()
	}
	return phparray.Of("value", value, "summary", value, "format", format), nil
}

// SampleFallbackFormat is \Drupal::service(FilterFormatRepositoryInterface::class)->
// getFallbackFormatId() for GenerateSampleValue; the host (or a test kernel) sets it.
var SampleFallbackFormat func() any

func mtRand(min, max int64) int64 {
	if max <= min {
		return min
	}
	return min + rand.Int64N(max-min+1)
}

// TextItem is TextItem, the "text" field type.
type TextItem struct{ TextItemBase }

// Constraints is getConstraints(): a Length constraint for the maximum length.
func (i *TextItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.TextItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	maxLength := i.Setting("max_length")
	if !phparray.ToBool(maxLength) {
		return constraints, nil
	}
	var label any
	if d := i.FieldDefinition(); d != nil {
		label = d.Label()
	}
	c, err := propertyConstraint(i, "value", "Length", phparray.Of(
		"max", maxLength,
		"maxMessage", t("%name: the text may not be longer than @max characters.", crender.Args{"%name": label, "@max": maxLength}),
	))
	if err != nil {
		return nil, err
	}
	return append(constraints, c), nil
}

// TextLongItem is TextLongItem, the "text_long" field type.
type TextLongItem struct{ TextItemBase }

// TextWithSummaryItem is TextWithSummaryItem, the "text_with_summary" field type.
type TextWithSummaryItem struct{ TextItemBase }

// IsEmpty is isEmpty(): the value and the summary are empty.
func (i *TextWithSummaryItem) IsEmpty() bool {
	v := i.Property("summary")
	return i.TextItemBase.IsEmpty() && (v == nil || v == "")
}

// Constraints is getConstraints(): a NotNull constraint on the summary when it is required.
func (i *TextWithSummaryItem) Constraints() ([]*validation.Constraint, error) {
	constraints, err := i.TextItemBase.Constraints()
	if err != nil {
		return nil, err
	}
	if !phparray.ToBool(i.Setting("required_summary")) {
		return constraints, nil
	}
	var label any
	if d := i.FieldDefinition(); d != nil {
		label = d.Label()
	}
	c, err := propertyConstraint(i, "summary", "NotNull", phparray.Of(
		"message", t("The summary field is required for @name", crender.Args{"@name": label}),
	))
	if err != nil {
		return nil, err
	}
	return append(constraints, c), nil
}

// propertyConstraint is the ComplexData constraint with a constraint on one property.
func propertyConstraint(data typeddata.TypedDataInterface, property, name string, options *phparray.Array) (*validation.Constraint, error) {
	m := data.TypedDataManager()
	if m == nil || m.ValidationConstraintManager() == nil {
		return nil, typeddata.Errorf(typeddata.ErrLogic, "no validation constraint manager")
	}
	return m.ValidationConstraintManager().Create("ComplexData", phparray.Of("properties", phparray.Of(property, phparray.Of(name, options))))
}

func init() {
	registerItem(field.Class{Name: ClassTextItemBase, Parent: field.ClassFieldItemBase,
		DefaultFieldSettings: func() *phparray.Array {
			return merge(phparray.Of("allowed_formats", phparray.New()), parentClass(field.ClassFieldItemBase).DefaultFieldSettings())
		},
		CalculateDependencies: textItemBaseCalculateDependencies,
		PropertyDefinitions:   textItemBasePropertyDefinitions,
		GenerateSampleValue:   GenerateSampleValue,
	}, nil)

	field.RegisterFieldType(Namespace, phparray.Of("id", "text", "label", "Short text",
		"description", descriptions("Uses a one-line text field for input", "Efficient storage", "Fixed maximum length (up to 16383 characters)", "May be faster for searching and sorting", "Recommended for titles and names that need markup for bold, italic or links"),
		"category", "formatted_text", "default_widget", "text_textfield", "default_formatter", "text_default",
		"list_class", `\`+ClassTextFieldItemList, "class", ClassTextItem, "provider", "text"))
	registerItem(field.Class{Name: ClassTextItem, Parent: ClassTextItemBase,
		DefaultStorageSettings: func() *phparray.Array {
			return merge(phparray.Of("max_length", int64(255)), parentClass(ClassTextItemBase).DefaultStorageSettings())
		},
		Schema: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of(
				"columns", phparray.Of(
					"value", phparray.Of("type", "varchar", "length", storage.Setting("max_length")),
					"format", phparray.Of("type", "varchar", "length", int64(255)),
				),
				"indexes", phparray.Of("format", phparray.List("format")),
			)
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &TextItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	field.RegisterFieldType(Namespace, phparray.Of("id", "text_long", "label", "Long text",
		"description", descriptions("Uses a text area (multiple rows) for input", "No fixed maximum length", "Recommended for styled longer texts, like body without summary"),
		"category", "formatted_text", "default_widget", "text_textarea", "default_formatter", "text_default",
		"list_class", `\`+ClassTextFieldItemList, "class", ClassTextLongItem, "provider", "text"))
	registerItem(field.Class{Name: ClassTextLongItem, Parent: ClassTextItemBase,
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of(
				"columns", phparray.Of(
					"value", phparray.Of("type", "text", "size", "big"),
					"format", phparray.Of("type", "varchar_ascii", "length", int64(255)),
				),
				"indexes", phparray.Of("format", phparray.List("format")),
			)
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &TextLongItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	field.RegisterFieldType(Namespace, phparray.Of("id", "text_with_summary", "label", "Long text with summary",
		"description", descriptions("Extends Long text", "Uses separate text areas (multiple rows) for input and summary", "Summary defaults to a trimmed value of the long text", "Recommended for content types that will be displayed in cards or teasers"),
		"category", "formatted_text", "default_widget", "text_textarea_with_summary", "default_formatter", "text_default",
		"list_class", `\`+ClassTextFieldItemList, "class", ClassTextWithSummaryItem, "provider", "text"))
	registerItem(field.Class{Name: ClassTextWithSummaryItem, Parent: ClassTextItemBase,
		DefaultFieldSettings: func() *phparray.Array {
			return merge(phparray.Of("display_summary", int64(0), "required_summary", false), parentClass(ClassTextItemBase).DefaultFieldSettings())
		},
		PropertyDefinitions: func(storage field.FieldStorageDefinitionInterface) *phparray.Array {
			properties := textItemBasePropertyDefinitions(storage)
			summary := typeddata.Create("string")
			summary.SetLabel(t("Summary", nil))
			properties.Set("summary", summary)
			processed := typeddata.Create("string")
			processed.SetLabel(t("Processed summary", nil))
			processed.SetDescription(t("The summary text with the text format applied.", nil))
			processed.SetComputed(true)
			processed.SetClass(`\` + ClassTextProcessed)
			processed.SetSetting("text source", "summary")
			properties.Set("summary_processed", processed)
			return properties
		},
		Schema: func(field.FieldStorageDefinitionInterface) *phparray.Array {
			return phparray.Of(
				"columns", phparray.Of(
					"value", phparray.Of("type", "text", "size", "big"),
					"summary", phparray.Of("type", "text", "size", "big"),
					"format", phparray.Of("type", "varchar_ascii", "length", int64(255)),
				),
				"indexes", phparray.Of("format", phparray.List("format")),
			)
		},
	}, func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
		i := &TextWithSummaryItem{}
		return i, i.InitFieldItem(i, d, n, p)
	})

	// TextFieldItemList only adds default value form validation (not ported: no field UI
	// forms); it is a FieldItemList otherwise.
	field.RegisterClass(field.Class{Name: ClassTextFieldItemList, Parent: field.ClassFieldItemList})
	typeddata.RegisterClass(typeddata.Class{Name: ClassTextFieldItemList, Parent: field.ClassFieldItemList,
		Interfaces: []string{field.InterfaceFieldItemList},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return field.NewFieldItemList(d, n, p), nil
		}})

	typeddata.RegisterClass(typeddata.Class{Name: ClassTextProcessed, Parent: typeddata.ClassTypedData,
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewTextProcessed(d, n, p)
		}})
}

// Renderer is the part of the renderer service TextProcessed uses.
type Renderer interface {
	RenderInIsolation(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// TextProcessed is Drupal\text\TextProcessed: the computed processed text of a text item.
type TextProcessed struct {
	typeddata.TypedData
	processed   *filter.FilterProcessResult
	attachments *phparray.Array
	// err is the error of the last processing (PHP throws it from getValue()).
	err error
}

// ErrInvalidArgument is the InvalidArgumentException of the constructor.
var ErrInvalidArgument = typeddata.ErrInvalidArgument

// NewTextProcessed is `new TextProcessed($definition, $name, $parent)`.
func NewTextProcessed(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) (*TextProcessed, error) {
	d := &TextProcessed{}
	d.Init(d, definition, name, parent)
	if definition.Setting("text source") == nil {
		return nil, typeddata.Errorf(typeddata.ErrInvalidArgument, "The definition's 'text source' key has to specify the name of the text property to be processed.")
	}
	return d, nil
}

// textItem is what TextProcessed reads of its parent item.
type textItem interface {
	Property(name string) any
	Langcode() string
}

func (d *TextProcessed) renderer() Renderer {
	if m, ok := d.TypedDataManager().(interface{ Service(string) any }); ok {
		r, _ := m.Service(ServiceRenderer).(Renderer)
		return r
	}
	return nil
}

// Value is getValue(): the item's text source processed with its format, as FilteredMarkup.
func (d *TextProcessed) Value() any {
	if d.processed != nil {
		return filter.CreateFilteredMarkup(d.processed.ProcessedText())
	}
	item, ok := d.Parent().(textItem)
	if !ok {
		return nil
	}
	text := item.Property(phparray.ScalarString(d.DataDefinition().Setting("text source")))
	// Avoid doing unnecessary work on empty strings.
	if text == nil || text == "" {
		d.processed = filter.NewFilterProcessResult("")
	} else {
		build := phparray.Of(
			"#type", "processed_text",
			"#text", text,
			"#format", item.Property("format"),
			"#filter_types_to_skip", phparray.New(),
			"#langcode", item.Langcode(),
		)
		r := d.renderer()
		if r == nil {
			d.err = typeddata.Errorf(typeddata.ErrLogic, "the renderer service is not available")
			return nil
		}
		// Capture the cacheability metadata associated with the processed text.
		processedText, err := r.RenderInIsolation(context.Background(), build)
		if err != nil {
			d.err = err
			return nil
		}
		d.processed = filter.FilterProcessResultFromRenderArray(build).SetProcessedText(processedText.String())
	}
	return filter.CreateFilteredMarkup(d.processed.ProcessedText())
}

// Err is the error of the last getValue() (PHP's exception).
func (d *TextProcessed) Err() error { return d.err }

// SetValue is setValue(): value is a FilterProcessResult or nil.
func (d *TextProcessed) SetValue(value any, notify bool) error {
	d.processed, _ = value.(*filter.FilterProcessResult)
	// Notify the parent of any changes.
	d.NotifyParent(notify)
	return nil
}

// String is getString().
func (d *TextProcessed) String() string {
	if v, ok := d.Value().(crender.Markup); ok {
		return v.String()
	}
	return ""
}

// CacheTags is getCacheTags().
func (d *TextProcessed) CacheTags() []string {
	d.Value()
	if d.processed == nil {
		return nil
	}
	return d.processed.CacheTags()
}

// CacheContexts is getCacheContexts().
func (d *TextProcessed) CacheContexts() []string {
	d.Value()
	if d.processed == nil {
		return nil
	}
	return d.processed.CacheContexts()
}

// CacheMaxAge is getCacheMaxAge().
func (d *TextProcessed) CacheMaxAge() int {
	d.Value()
	if d.processed == nil {
		return -1
	}
	return d.processed.CacheMaxAge()
}

// Attachments is getAttachments().
func (d *TextProcessed) Attachments() *phparray.Array {
	d.Value()
	if d.attachments == nil {
		d.attachments = phparray.New()
	}
	if d.processed != nil {
		d.attachments = render.MergeAttachments(d.attachments, d.processed.Attachments())
	}
	return d.attachments
}

// SetAttachments is setAttachments() (AttachmentsTrait).
func (d *TextProcessed) SetAttachments(attachments *phparray.Array) *TextProcessed {
	d.attachments = attachments
	return d
}

// AddAttachments is addAttachments() (AttachmentsTrait).
func (d *TextProcessed) AddAttachments(attachments *phparray.Array) *TextProcessed {
	if d.attachments == nil {
		d.attachments = phparray.New()
	}
	d.attachments = render.MergeAttachments(d.attachments, attachments)
	return d
}
