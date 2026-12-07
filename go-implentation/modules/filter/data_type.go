package filter

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ClassFilterFormatDataType is the filter_format data type's class.
const ClassFilterFormatDataType = `Drupal\filter\Plugin\DataType\FilterFormat`

func init() {
	typeddata.RegisterDataType(Namespace, phparray.Of("id", "filter_format", "label", "Filter format", "class", ClassFilterFormatDataType))
	typeddata.RegisterClass(typeddata.Class{Name: ClassFilterFormatDataType, Parent: typeddata.ClassStringData,
		Interfaces: []string{typeddata.InterfaceOptionsProvider},
		CreateInstance: func(d typeddata.DataDefinitionInterface, n any, p typeddata.TraversableTypedDataInterface) (typeddata.TypedDataInterface, error) {
			return NewFilterFormatData(d, n, p), nil
		}})
}

// FilterFormatData is the filter_format data type (Drupal\filter\Plugin\DataType\
// FilterFormat): a format ID whose options are the formats an account may use.
type FilterFormatData struct{ typeddata.StringData }

// NewFilterFormatData is `new FilterFormat($definition, $name, $parent)`.
func NewFilterFormatData(definition typeddata.DataDefinitionInterface, name any, parent typeddata.TraversableTypedDataInterface) *FilterFormatData {
	d := &FilterFormatData{}
	d.Init(d, definition, name, parent)
	return d
}

// service is \Drupal::service($id) through the typed data manager's container.
func (d *FilterFormatData) service(id string) any {
	if m, ok := d.TypedDataManager().(interface{ Service(string) any }); ok {
		return m.Service(id)
	}
	return nil
}

// formatsAsOptions is getFormatsAsOptions(): format labels by ID, of the account's formats
// (all enabled formats without an account).
func (d *FilterFormatData) formatsAsOptions(account sdk.Account) (*phparray.Array, error) {
	repository, _ := d.service(ServiceFormatRepository).(*FilterFormatRepository)
	out := phparray.New()
	if repository == nil {
		return out, nil
	}
	ctx := context.Background()
	var formats []*FilterFormat
	var err error
	if account != nil {
		formats, err = repository.FormatsForAccount(ctx, account)
	} else {
		formats, err = repository.AllFormats(ctx)
	}
	if err != nil {
		return nil, err
	}
	for _, f := range formats {
		out.Set(f.FormatID(), f.Label())
	}
	return out, nil
}

// PossibleValues is getPossibleValues().
func (d *FilterFormatData) PossibleValues(account sdk.Account) (*phparray.Array, error) {
	return keysOf(d.PossibleOptions(account))
}

// PossibleOptions is getPossibleOptions().
func (d *FilterFormatData) PossibleOptions(account sdk.Account) (*phparray.Array, error) {
	return d.formatsAsOptions(account)
}

// SettableValues is getSettableValues().
func (d *FilterFormatData) SettableValues(account sdk.Account) (*phparray.Array, error) {
	return keysOf(d.SettableOptions(account))
}

// SettableOptions is getSettableOptions(). adapt: the AllowedValues validator passes the
// current user, which is nil when the container has no current_user; the anonymous user is
// used then (\Drupal::currentUser() of a kernel without a session).
func (d *FilterFormatData) SettableOptions(account sdk.Account) (*phparray.Array, error) {
	if account == nil {
		if a, ok := d.service("current_user").(sdk.Account); ok && a != nil {
			account = a
		} else {
			account = session.NewAnonymousUserSession()
		}
	}
	return d.formatsAsOptions(account)
}

func keysOf(a *phparray.Array, err error) (*phparray.Array, error) {
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, k := range a.Keys() {
		out.Append(k)
	}
	return out, nil
}
