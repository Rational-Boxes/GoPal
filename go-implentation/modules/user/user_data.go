package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// UsersDataSchema is user_schema(): the users_data table of the user.data service.
func UsersDataSchema() *phparray.Array {
	return phparray.Of(
		"description", "Stores module data as key/value pairs per user.",
		"fields", phparray.Of(
			"uid", phparray.Of("description", "The {users}.uid this record affects.",
				"type", "int", "unsigned", true, "not null", true, "default", int64(0)),
			"module", phparray.Of("description", "The name of the module declaring the variable.",
				// DRUPAL_EXTENSION_NAME_MAX_LENGTH
				"type", "varchar_ascii", "length", int64(50), "not null", true, "default", ""),
			"name", phparray.Of("description", "The identifier of the data.",
				"type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"value", phparray.Of("description", "The value.",
				"type", "blob", "not null", false, "size", "big"),
			"serialized", phparray.Of("description", "Whether value is serialized.",
				"type", "int", "size", "tiny", "unsigned", true, "default", int64(0)),
		),
		"primary key", phparray.List("uid", "module", "name"),
		"indexes", phparray.Of(
			"module", phparray.List("module"),
			"name", phparray.List("name"),
		),
		"foreign keys", phparray.Of(
			"data_user", phparray.Of("table", "users", "columns", phparray.Of("uid", "uid")),
		),
	)
}

// UserData is Drupal\user\UserData, the user.data service.
//
// adapt: values that are not scalars are stored as Gopal's JSON value encoding instead of
// PHP serialize() (decision 3); serialized is 1 for them, as in Drupal.
type UserData struct {
	Connection *db.Connection
}

func isScalar(v any) bool {
	switch v.(type) {
	case bool, int, int64, float64, string:
		return true
	}
	return false
}

func (d *UserData) decode(record *phparray.Array) (any, error) {
	value := record.Value("value")
	if phparray.ToBool(record.Value("serialized")) {
		return serialization.ValueDecode([]byte(phparray.ScalarString(value)))
	}
	return value, nil
}

// Get is get($module, $uid, $name): with uid and name the value (nil when missing); with
// uid the values by name; with name the values by uid; otherwise the values by uid and
// name. A nil uid or name is PHP's NULL.
func (d *UserData) Get(ctx context.Context, module string, uid, name any) (any, error) {
	q := d.Connection.Select("users_data", "ud", nil).AddFields("ud")
	if _, err := q.Condition("module", module, ""); err != nil {
		return nil, err
	}
	if uid != nil {
		if _, err := q.Condition("uid", uid, ""); err != nil {
			return nil, err
		}
	}
	if name != nil {
		if _, err := q.Condition("name", name, ""); err != nil {
			return nil, err
		}
	}
	st, err := q.Execute(ctx)
	if err != nil {
		return nil, err
	}
	var records []*phparray.Array
	for {
		r, ok, err := st.FetchAssoc()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		records = append(records, r)
	}
	// If $module, $uid, and $name were passed, return the value.
	if name != nil && uid != nil {
		for _, r := range records {
			if phparray.LooseEqual(r.Value("uid"), uid) {
				return d.decode(r)
			}
		}
		return nil, nil
	}
	out := phparray.New()
	for _, r := range records {
		v, err := d.decode(r)
		if err != nil {
			return nil, err
		}
		switch {
		case uid != nil:
			// If $module and $uid were passed, return data keyed by name.
			out.Set(r.Value("name"), v)
		case name != nil:
			// If $module and $name were passed, return data keyed by uid.
			out.Set(r.Value("uid"), v)
		default:
			// If only $module was passed, return data keyed by uid and name.
			byName, _ := out.Value(r.Value("uid")).(*phparray.Array)
			if byName == nil {
				byName = phparray.New()
				out.Set(r.Value("uid"), byName)
			}
			byName.Set(r.Value("name"), v)
		}
	}
	return out, nil
}

// Set is set($module, $uid, $name, $value).
func (d *UserData) Set(ctx context.Context, module string, uid any, name string, value any) error {
	serialized := int64(0)
	if !isScalar(value) {
		serialized = 1
		encoded, err := serialization.ValueEncode(value)
		if err != nil {
			return err
		}
		value = string(encoded)
	}
	_, err := d.Connection.Upsert("users_data", nil).
		SetKey("uid", "module", "name").
		Fields(phparray.Of("uid", uid, "module", module, "name", name, "value", value, "serialized", serialized), nil).
		Execute(ctx)
	return err
}

// Delete is delete($module, $uid, $name): nil arguments are PHP's NULL; slices and single
// values are both accepted, as PHP casts scalars to arrays.
func (d *UserData) Delete(ctx context.Context, module, uid, name any) error {
	q := d.Connection.Delete("users_data", nil)
	for _, c := range []struct {
		field string
		value any
	}{{"module", module}, {"uid", uid}, {"name", name}} {
		if c.value == nil {
			continue
		}
		if _, err := q.AddCondition(c.field, toList(c.value), "IN"); err != nil {
			return err
		}
	}
	_, err := q.Execute(ctx)
	return err
}

// toList is (array) $value.
func toList(v any) *phparray.Array {
	out := phparray.New()
	switch x := v.(type) {
	case *phparray.Array:
		return x
	case []any:
		for _, i := range x {
			out.Append(i)
		}
	case []string:
		for _, i := range x {
			out.Append(i)
		}
	case []int64:
		for _, i := range x {
			out.Append(i)
		}
	default:
		out.Append(v)
	}
	return out
}
