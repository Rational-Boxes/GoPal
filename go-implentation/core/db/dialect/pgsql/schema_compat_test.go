package pgsql_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// schemaErrorKinds maps the PHP exception classes thrown by Schema to the Go errors.
var schemaErrorKinds = map[string]error{
	`Drupal\Core\Database\SchemaException`:                       db.ErrSchema,
	`Drupal\Core\Database\SchemaObjectExistsException`:           db.ErrSchemaObjectExists,
	`Drupal\Core\Database\SchemaObjectDoesNotExistException`:     db.ErrSchemaObjectDoesNotExist,
	`Drupal\Core\Database\DatabaseExceptionWrapper`:              db.ErrDatabase,
	`Drupal\Core\Database\IntegrityConstraintViolationException`: db.ErrIntegrityConstraintViolation,
}

// phpJSON is json_encode(): lists as arrays, other arrays as objects in order.
func phpJSON(v any) string {
	var b strings.Builder
	var write func(any)
	write = func(v any) {
		switch x := v.(type) {
		case *phparray.Array:
			if x.IsList() {
				b.WriteByte('[')
				for i, e := range x.Values() {
					if i > 0 {
						b.WriteByte(',')
					}
					write(e)
				}
				b.WriteByte(']')
				return
			}
			b.WriteByte('{')
			for i, k := range x.Keys() {
				if i > 0 {
					b.WriteByte(',')
				}
				write(phparray.ScalarString(k))
				b.WriteByte(':')
				write(x.Value(k))
			}
			b.WriteByte('}')
		case []any:
			write(phparray.List(x...))
		case []string:
			l := phparray.New()
			for _, s := range x {
				l.Append(s)
			}
			write(l)
		default:
			out, _ := json.Marshal(x)
			b.Write(out)
		}
	}
	write(v)
	return b.String()
}

// snapshotSQL describes a table as the PHP probe did.
var snapshotSQL = [][2]string{
	{"columns", "SELECT column_name, data_type, character_maximum_length, numeric_precision, numeric_scale, is_nullable, column_default, col_description(:t::regclass, ordinal_position::int) FROM information_schema.columns WHERE table_schema = 'public' AND table_name = :t ORDER BY ordinal_position"},
	{"constraints", "SELECT conname, contype, pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid = :t::regclass ORDER BY conname"},
	{"indexes", "SELECT indexname, indexdef FROM pg_indexes WHERE schemaname = 'public' AND tablename = :t ORDER BY indexname"},
	{"comment", "SELECT obj_description(:t::regclass, 'pg_class')"},
	{"sequences", "SELECT sequence_name FROM information_schema.sequences WHERE sequence_schema = 'public' AND sequence_name LIKE 'gopalprobe%' ORDER BY 1"},
}

func listRows(ctx context.Context, conn *db.Connection, sql string, args *phparray.Array) (any, error) {
	st, err := conn.Query(ctx, sql, args, nil)
	if err != nil {
		return nil, err
	}
	mode := db.FetchList
	return st.FetchAll(&mode, -1, nil)
}

func str(v any) string { return phparray.ScalarString(v) }

// runSchemaOp is one operation of the PHP probe.
func runSchemaOp(ctx context.Context, conn *db.Connection, s *pgsql.Schema, op []any) (any, error) {
	arr := func(i int) *phparray.Array {
		a, _ := op[i].(*phparray.Array)
		return a
	}
	switch op[0] {
	case "snapshot":
		out := phparray.New()
		for _, q := range snapshotSQL {
			var args *phparray.Array
			if strings.Contains(q[1], ":t") {
				args = phparray.Of(":t", op[1])
			}
			rows, err := listRows(ctx, conn, q[1], args)
			if err != nil {
				return nil, err
			}
			out.Set(q[0], rows)
		}
		return out, nil
	case "insert":
		// Insert queries are not ported yet: the same statement, written out.
		var cols, ph []string
		args := phparray.New()
		for i, k := range arr(2).Keys() {
			cols = append(cols, `"`+str(k)+`"`)
			p := fmt.Sprintf(":db_insert_placeholder_%d", i)
			ph = append(ph, p)
			args.Set(p, arr(2).Value(k))
		}
		if len(cols) == 0 {
			return nil, db.NewDatabaseError(db.ErrDatabase, "There are no fields available to insert with.", nil)
		}
		_, err := conn.Query(ctx, "INSERT INTO {"+str(op[1])+"} ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(ph, ", ")+")", args, nil)
		return nil, err
	case "select":
		return listRows(ctx, conn, str(op[1]), nil)
	case "createTableSql":
		return s.CreateTableSQL(ctx, str(op[1]), arr(2))
	case "createTable":
		return nil, s.CreateTable(ctx, str(op[1]), arr(2))
	case "tableExists":
		return s.TableExists(ctx, str(op[1]), true)
	case "fieldExists":
		return s.FieldExists(ctx, str(op[1]), str(op[2]))
	case "indexExists":
		return s.IndexExists(ctx, str(op[1]), str(op[2]))
	case "introspectIndexSchema":
		return s.IntrospectIndexSchema(ctx, str(op[1]))
	case "findPrimaryKeyColumns":
		pk, err := s.FindPrimaryKeyColumns(ctx, str(op[1]))
		if pk == nil && err == nil {
			return false, nil
		}
		return pk, err
	case "getComment":
		c, ok, err := s.Comment(ctx, str(op[1]), str(op[2]))
		if !ok {
			return false, err
		}
		return c, err
	case "findTables":
		return s.FindTables(ctx, str(op[1]))
	case "addField":
		return nil, s.AddField(ctx, str(op[1]), str(op[2]), arr(3), arr(4))
	case "changeField":
		return nil, s.ChangeField(ctx, str(op[1]), str(op[2]), str(op[3]), arr(4), arr(5))
	case "addPrimaryKey":
		return nil, s.AddPrimaryKey(ctx, str(op[1]), arr(2))
	case "dropPrimaryKey":
		return s.DropPrimaryKey(ctx, str(op[1]))
	case "addUniqueKey":
		return nil, s.AddUniqueKey(ctx, str(op[1]), str(op[2]), arr(3))
	case "dropUniqueKey":
		return s.DropUniqueKey(ctx, str(op[1]), str(op[2]))
	case "addIndex":
		return nil, s.AddIndex(ctx, str(op[1]), str(op[2]), arr(3), arr(4))
	case "dropIndex":
		return s.DropIndex(ctx, str(op[1]), str(op[2]))
	case "dropField":
		return s.DropField(ctx, str(op[1]), str(op[2]))
	case "renameTable":
		return nil, s.RenameTable(ctx, str(op[1]), str(op[2]))
	case "dropTable":
		return s.DropTable(ctx, str(op[1]))
	case "prefixNonTable":
		var parts []string
		for _, p := range arr(2).Values() {
			parts = append(parts, str(p))
		}
		return s.PrefixNonTable(str(op[1]), parts...), nil
	}
	return nil, fmt.Errorf("unknown op %v", op[0])
}

// TestSchemaPHP replays testdata/schema_php.json: a sequence of Schema calls made through
// Drupal's pgsql driver on the reference site, each followed where useful by a snapshot
// of the catalog, against a fresh database here.
func TestSchemaPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/schema_php.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := decode(dec)
	if err != nil {
		t.Fatal(err)
	}
	data := v.(*phparray.Array)
	ops := data.Value("ops").(*phparray.Array).Values()
	results := data.Value("results").(*phparray.Array).Values()
	conn := pgtest.Open(t)
	s := conn.Schema().(*pgsql.Schema)
	ctx := context.Background()
	for i, o := range ops {
		op := o.(*phparray.Array).Values()
		want := results[i].(*phparray.Array)
		got, err := runSchemaOp(ctx, conn, s, op)
		label := fmt.Sprintf("#%d %v(%v)", i, op[0], op[1])
		if class, ok := want.Get("error"); ok {
			if class == `Drupal\Core\Database\Query\NoFieldsException` {
				assert.Error(t, err, label)
				continue
			}
			if !assert.ErrorIs(t, err, schemaErrorKinds[class.(string)], label, " ", class) {
				continue
			}
			if op[0] != "insert" {
				assert.Equal(t, lineExcerpt.ReplaceAllString(want.Value("message").(string), ""), err.Error(), label)
			}
			continue
		}
		if !assert.NoError(t, err, label) {
			continue
		}
		if op[0] == "insert" {
			continue // the PHP result is lastInsertId()
		}
		assert.Equal(t, phpJSON(want.Value("result")), phpJSON(got), label)
	}
}
