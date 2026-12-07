package validation

import (
	"bytes"
	"image"
	_ "image/gif"  // getimagesize() of GIF files
	_ "image/jpeg" // getimagesize() of JPEG files
	_ "image/png"  // getimagesize() of PNG files
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Symfony's PositiveOrZero (a GreaterThanOrEqual 0 comparison) and the parts of File and
// Image that validate a file path.
const (
	ClassGreaterThanOrEqual        = `Symfony\Component\Validator\Constraints\GreaterThanOrEqual`
	GreaterThanOrEqualTooLowError  = "ea4e51d1-3342-48bd-87f1-9e672cd90cad"
	FileNotFoundError              = "d2a3fb6e-7ddc-4210-8fbf-2ab345ce1998"
	FileNotReadableError           = "c20c92a4-5bfa-4202-9477-28e800e0f6ff"
	FileInvalidMimeTypeError       = "744f00bc-4389-4c74-92de-9a43cde55534"
	ImageSizeNotDetectedError      = "6d55c3f4-e58e-4fe3-91ee-74b492199956"
	positiveOrZeroMessage          = "This value should be either positive or zero."
	fileNotFoundMessage            = "The file could not be found."
	fileNotReadableMessage         = "The file is not readable."
	imageMimeTypesMessage          = "This file is not a valid image."
	imageSizeNotDetectedMessage    = "The size of the image could not be detected."
	defaultMimeTypesMessage        = "The mime type of the file is invalid ({{ type }}). Allowed mime types are {{ types }}."
	greaterThanOrEqualMessage      = "This value should be greater than or equal to {{ compared_value }}."
	serviceAppRoot                 = "app.root"
	greaterThanOrEqualComparedType = "int"
)

func init() {
	RegisterConstraintClass(ConstraintClass{
		Name: ClassGreaterThanOrEqual, Parent: ClassConstraintBase,
		Props:  phparray.Of("message", greaterThanOrEqualMessage, "value", nil, "propertyPath", nil),
		Params: []string{"value", "propertyPath", "message", "groups", "payload", "options"}, NamedArguments: true,
		DefaultOption: "value",
		ErrorNames:    map[string]string{GreaterThanOrEqualTooLowError: "TOO_LOW_ERROR"},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassPositiveOrZero, Parent: ClassGreaterThanOrEqual,
		Props:  phparray.Of("message", positiveOrZeroMessage),
		Params: []string{"options", "message", "groups", "payload"}, NamedArguments: true,
		ValidatedBy: ClassGreaterThanOrEqual + "Validator",
		Construct: func(c *Constraint, args *phparray.Array) error {
			if err := c.ConstructBase(args.Value("options"), args.Value("groups"), args.Value("payload")); err != nil {
				return err
			}
			c.Set("value", int64(0))
			if m := args.Value("message"); m != nil {
				c.Set("message", m)
			}
			return nil
		},
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassFile, Parent: ClassConstraintBase,
		Props: phparray.Of(
			"mimeTypes", phparray.New(),
			"notFoundMessage", fileNotFoundMessage,
			"notReadableMessage", fileNotReadableMessage,
			"mimeTypesMessage", defaultMimeTypesMessage,
		),
		Params: []string{"options", "groups", "payload"}, NamedArguments: true,
	})
	RegisterConstraintClass(ConstraintClass{
		Name: ClassImage, Parent: ClassFile,
		Props: phparray.Of(
			"mimeTypes", "image/*",
			"mimeTypesMessage", imageMimeTypesMessage,
			"sizeNotDetectedMessage", imageSizeNotDetectedMessage,
		),
	})
	RegisterValidator(ClassGreaterThanOrEqual+"Validator", func(Container) (ConstraintValidatorInterface, error) {
		return &GreaterThanOrEqualValidator{}, nil
	})
	RegisterValidator(ClassImage+"Validator", func(c Container) (ConstraintValidatorInterface, error) {
		v := &ImageValidator{}
		if c != nil {
			v.Root, _ = c.Service(serviceAppRoot).(string)
		}
		return v, nil
	})
}

// GreaterThanOrEqualValidator is Symfony's GreaterThanOrEqualValidator (with the parts of
// AbstractComparisonValidator a fixed compared value uses).
type GreaterThanOrEqualValidator struct{ ConstraintValidator }

// Validate is validate().
func (v *GreaterThanOrEqualValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassGreaterThanOrEqual); err != nil {
		return err
	}
	if value == nil {
		return nil
	}
	compared := c.Get("value")
	if compared == nil || phparray.Compare(value, compared) >= 0 {
		return nil
	}
	v.Context.BuildViolation(c.Get("message"), nil).
		SetParameter("{{ value }}", FormatValue(value, 1|2)).
		SetParameter("{{ compared_value }}", FormatValue(compared, 1|2)).
		SetParameter("{{ compared_value_type }}", greaterThanOrEqualComparedType).
		SetCode(GreaterThanOrEqualTooLowError).
		AddViolation()
	return nil
}

// ImageValidator is Symfony's ImageValidator for a file path (FileValidator's existence,
// readability and image/* MIME type checks, then getimagesize()). Paths are relative to
// Root, the directory KernelTestBase and index.php run in (the app.root service).
type ImageValidator struct {
	ConstraintValidator
	Root string
}

// Validate is validate().
func (v *ImageValidator) Validate(value any, c *Constraint) error {
	if err := unexpectedConstraint(c, ClassImage); err != nil {
		return err
	}
	if value == nil || value == "" {
		return nil
	}
	path, ok := stringable(value)
	if !ok {
		return UnexpectedValueError(value, "string")
	}
	full := path
	if !filepath.IsAbs(full) && v.Root != "" {
		full = filepath.Join(v.Root, full)
	}
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		v.Context.BuildViolation(c.Get("notFoundMessage"), nil).
			SetParameter("{{ file }}", FormatValue(path, 0)).
			SetCode(FileNotFoundError).
			AddViolation()
		return nil
	}
	data, err := os.ReadFile(full)
	if err != nil {
		v.Context.BuildViolation(c.Get("notReadableMessage"), nil).
			SetParameter("{{ file }}", FormatValue(path, 0)).
			SetCode(FileNotReadableError).
			AddViolation()
		return nil
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		v.Context.BuildViolation(c.Get("mimeTypesMessage"), nil).
			SetParameter("{{ file }}", FormatValue(path, 0)).
			SetParameter("{{ type }}", FormatValue(mime, 0)).
			SetParameter("{{ types }}", FormatValue("image/*", 0)).
			SetParameter("{{ name }}", FormatValue(filepath.Base(path), 0)).
			SetCode(FileInvalidMimeTypeError).
			AddViolation()
		return nil
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		v.Context.BuildViolation(c.Get("sizeNotDetectedMessage"), nil).
			SetCode(ImageSizeNotDetectedError).
			AddViolation()
	}
	return nil
}
