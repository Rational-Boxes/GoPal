package query

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// Tables is Drupal\Core\Entity\Query\Sql\Tables: it joins the tables a field path needs.
// The data table of the uniform layout always exists; for a non-translatable entity type
// it has one row per entity, so joining it keeps the query simple.
type Tables struct {
	query          *Query
	sqlQuery       *db.Select
	entityTables   map[string]string
	fieldTables    map[string]string
	nextBaseTables map[string]string
	caseSensitive  map[string]caseSensitivity
}

func newTables(q *Query, sqlQuery *db.Select) *Tables {
	t := &Tables{query: q, sqlQuery: sqlQuery, entityTables: map[string]string{}, fieldTables: map[string]string{},
		nextBaseTables: map[string]string{}, caseSensitive: map[string]caseSensitivity{}}
	if bt, ok := sqlQuery.GetMetaData("entity_query_base_table").(string); ok && bt != "" {
		t.entityTables["base_table."+bt] = "base_table"
	}
	return t
}

func isNumeric(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// AddField is addField(): the "alias.column" of a field path, joining what it needs; ""
// is Drupal's 0 (a delta condition on a single-value base field without a column).
func (t *Tables) AddField(fieldPath, typ, langcode string) (string, error) {
	ctx := t.query.ctx
	env := t.query.env
	entityTypeID := phparray.ScalarString(t.sqlQuery.GetMetaData("entity_type"))
	allRevisions := phparray.ToBool(t.sqlQuery.GetMetaData("all_revisions"))
	indexPrefix := ""
	conditionPrefix := ""
	if i := strings.Index(typ, ":"); i >= 0 {
		typ, conditionPrefix = typ[:i], typ[i+1:]
	}
	specifiers := strings.Split(fieldPath, ".")
	baseTable := "base_table"
	count := len(specifiers) - 1
	var propertyDefinitions *phparray.Array
	entityType, err := env.EntityTypeManager.ActiveDefinition(ctx, entityTypeID)
	if err != nil {
		return "", err
	}
	defs, err := env.FieldManager.ActiveFieldStorageDefinitions(ctx, entityTypeID)
	if err != nil {
		return "", err
	}
	var table, sqlColumn, relationshipSpecifier, nextIndexPrefix string
	next := func(k int) string {
		if k < len(specifiers) {
			return specifiers[k]
		}
		return ""
	}
	for key := 0; key <= count; key++ {
		specifier := specifiers[key]
		storage, _ := defs.Value(specifier).(field.FieldStorageDefinitionInterface)
		column := ""
		if storage != nil {
			column = storage.MainPropertyName()
		}
		queryRevisions := allRevisions && storage != nil && (storage.IsRevisionable() || storage.Name() == entityType.Key("revision"))
		entityIDField, fieldIDField := entityType.Key("id"), "entity_id"
		if queryRevisions {
			entityIDField, fieldIDField = entityType.Key("revision"), "revision_id"
		}
		mapping, err := t.query.mappingOf(entityType.ID())
		if err != nil {
			return "", err
		}
		if storage != nil && mapping.RequiresDedicatedTableStorage(storage) {
			delta := ""
			if key < count {
				n := next(key + 1)
				if isNumeric(n) {
					delta = n
					indexPrefix += "." + delta
					key++
					n = next(key + 1)
				} else if n == entitysql.Delta {
					indexPrefix += entitysql.Delta
					key++
					if key < count {
						n = next(key + 1)
					} else {
						column = entitysql.Delta
					}
				}
				cols, err := storage.Columns()
				if err != nil {
					return "", err
				}
				if cols.Has(n) || slices.Contains(mapping.ReservedColumns(), n) {
					column = n
					key++
				}
				if key < count {
					relationshipSpecifier = next(key + 1)
					propertyDefinitions = storage.PropertyDefinitions()
					nextIndexPrefix = relationshipSpecifier + "." + column
				}
			}
			if indexPrefix == "" && storage.IsMultiple() {
				indexPrefix = conditionPrefix
			}
			table, err = t.ensureFieldTable(indexPrefix, storage, typ, langcode, baseTable, entityIDField, fieldIDField, delta, mapping, entityType)
			if err != nil {
				return "", err
			}
			if sqlColumn, err = mapping.FieldColumnName(storage, column); err != nil {
				return "", err
			}
		} else {
			// ensureEntityTable() determines whether an entity property will be queried
			// from the data table or the base table depending on where it first finds
			// the property. The data table is preferred, which is why it gets added
			// before the base table.
			type entityTable struct {
				name    string
				columns []string
			}
			var entityTables []entityTable
			var dataTable, entityBaseTable, revisionTable string
			if queryRevisions {
				dataTable, entityBaseTable = mapping.RevisionDataTable(), mapping.RevisionTable()
			} else {
				dataTable, entityBaseTable = mapping.DataTable(), mapping.BaseTable()
				if storage != nil && storage.IsRevisionable() {
					for _, v := range entity.RevisionMetadataKeysOf(entityType).Values() {
						if phparray.ScalarString(v) == storage.Name() {
							revisionTable = mapping.RevisionTable()
						}
					}
				}
			}
			if dataTable != "" {
				if langcode == "" && entityType.IsTranslatable() {
					// Without a langcode, the data table join can return one row per
					// translation, so the query is no longer simple. The uniform layout's
					// data table of a non-translatable type has one row per entity.
					t.sqlQuery.AddMetaData("simple_query", false)
				}
				cols, err := mapping.AllColumns(dataTable)
				if err != nil {
					return "", err
				}
				entityTables = append(entityTables, entityTable{dataTable, cols})
			}
			if revisionTable != "" {
				cols, err := mapping.AllColumns(revisionTable)
				if err != nil {
					return "", err
				}
				entityTables = append(entityTables, entityTable{revisionTable, cols})
			}
			cols, err := mapping.AllColumns(entityBaseTable)
			if err != nil {
				return "", err
			}
			entityTables = append(entityTables, entityTable{entityBaseTable, cols})
			sqlColumn = specifier
			if key < count {
				n := next(key + 1)
				if n == entitysql.Delta {
					key++
					if key < count {
						n = next(key + 1)
					} else {
						return "", nil
					}
				}
				if isNumeric(n) {
					if f, _ := strconv.ParseFloat(n, 64); f > 0 {
						t.sqlQuery.AlwaysFalse()
					}
					key++
					n = next(key + 1)
				}
				var colsOf *phparray.Array
				if storage != nil {
					if colsOf, err = storage.Columns(); err != nil {
						return "", err
					}
				} else {
					colsOf = phparray.New()
				}
				if colsOf.Has(n) || slices.Contains(mapping.ReservedColumns(), n) {
					if sqlColumn, err = mapping.FieldColumnName(storage, n); err != nil {
						return "", err
					}
					key++
				}
			} else if storage != nil && column != "" {
				colsOf, err := storage.Columns()
				if err != nil {
					return "", err
				}
				if colsOf.Has(column) {
					if sqlColumn, err = mapping.FieldColumnName(storage, column); err != nil {
						return "", err
					}
				}
			}
			found := false
			for _, et := range entityTables {
				if !slices.Contains(et.columns, sqlColumn) {
					continue
				}
				k := indexPrefix + baseTable + "." + et.name
				if langcode != "" {
					k += "." + langcode
				}
				if _, ok := t.entityTables[k]; !ok {
					t.entityTables[k] = t.addJoin(typ, et.name, "[%alias].["+entityIDField+"] = ["+baseTable+"].["+entityIDField+"]", langcode, "", mapping, entityType)
				}
				table = t.entityTables[k]
				found = true
				break
			}
			if !found {
				return "", queryErrorf("'%s' not found", sqlColumn)
			}
		}
		// If there is both a field storage and a field column then check for case
		// sensitivity.
		if storage != nil && column != "" {
			if pd, ok := storage.PropertyDefinitions().Value(column).(typeddata.DataDefinitionInterface); ok && pd != nil {
				switch v := pd.Setting("case_sensitive").(type) {
				case bool:
					if v {
						t.caseSensitive[fieldPath] = caseSensitive
					} else {
						t.caseSensitive[fieldPath] = caseInsensitive
					}
				default:
					if v == nil {
						t.caseSensitive[fieldPath] = caseUnknown
					}
				}
			}
		}
		// If there are more specifiers to come, it is a relationship.
		if storage != nil && key < count {
			if propertyDefinitions == nil {
				propertyDefinitions = storage.PropertyDefinitions()
				relationshipSpecifier = next(key + 1)
				nextIndexPrefix = relationshipSpecifier
			}
			targetTypeID := ""
			if i := strings.Index(relationshipSpecifier, ":"); i >= 0 {
				relationshipSpecifier, targetTypeID = relationshipSpecifier[:i], relationshipSpecifier[i+1:]
			}
			ref, ok := propertyDefinitions.Value(relationshipSpecifier).(typeddata.DataReferenceDefinitionInterface)
			if !ok || ref == nil {
				return "", queryErrorf("Invalid specifier '%s'", relationshipSpecifier)
			}
			if targetTypeID == "" {
				if ed, ok := ref.TargetDefinition().(interface{ EntityTypeID() string }); ok {
					targetTypeID = ed.EntityTypeID()
				}
			}
			if targetTypeID == "" {
				return "", queryErrorf("Cannot determine entity type for relationship '%s' for field '%s'", relationshipSpecifier, fieldPath)
			}
			if entityType, err = env.EntityTypeManager.ActiveDefinition(ctx, targetTypeID); err != nil {
				return "", err
			}
			if entityType == nil {
				return "", queryErrorf("Cannot determine entity type for relationship '%s' for field '%s'", relationshipSpecifier, fieldPath)
			}
			if defs, err = env.FieldManager.ActiveFieldStorageDefinitions(ctx, targetTypeID); err != nil {
				return "", err
			}
			if baseTable, err = t.addNextBaseTable(entityType, table, sqlColumn); err != nil {
				return "", err
			}
			propertyDefinitions = nil
			key++
			indexPrefix += nextIndexPrefix + "."
		}
	}
	return table + "." + sqlColumn, nil
}

// IsFieldCaseSensitive is isFieldCaseSensitive().
func (t *Tables) IsFieldCaseSensitive(fieldName string) caseSensitivity {
	return t.caseSensitive[fieldName]
}

func (t *Tables) ensureFieldTable(indexPrefix string, storage field.FieldStorageDefinitionInterface, typ, langcode, baseTable, entityIDField, fieldIDField, delta string, mapping *entitysql.TableMapping, et entity.EntityTypeInterface) (string, error) {
	key := indexPrefix + storage.Name()
	if delta != "" {
		key += "." + delta
	}
	if langcode != "" {
		key += "." + langcode
	}
	if _, ok := t.fieldTables[key]; !ok {
		table := mapping.DedicatedDataTableName(storage, false)
		if phparray.ToBool(t.sqlQuery.GetMetaData("all_revisions")) {
			table = mapping.DedicatedRevisionTableName(storage, false)
		}
		if storage.Cardinality() != 1 {
			t.sqlQuery.AddMetaData("simple_query", false)
		}
		t.fieldTables[key] = t.addJoin(typ, table, "[%alias].["+fieldIDField+"] = ["+baseTable+"].["+entityIDField+"]", langcode, delta, mapping, et)
	}
	return t.fieldTables[key], nil
}

func (t *Tables) addJoin(typ, table, joinCondition, langcode, delta string, mapping *entitysql.TableMapping, et entity.EntityTypeInterface) string {
	args := phparray.New()
	if langcode != "" {
		var langcodeKey string
		var value any = langcode
		if table == mapping.DataTable() || table == mapping.RevisionDataTable() {
			langcodeKey = mapping.LangcodeColumn()
			if langcode == language.LangcodeDefault {
				langcodeKey = mapping.DefaultLangcodeColumn()
				value = int64(1)
			}
		} else {
			langcodeKey = "langcode"
		}
		placeholder := fmt.Sprintf(":langcode%d", t.sqlQuery.NextPlaceholder())
		joinCondition += " AND [%alias].[" + langcodeKey + "] = " + placeholder
		args.Set(placeholder, value)
	}
	if delta != "" {
		placeholder := fmt.Sprintf(":delta%d", t.sqlQuery.NextPlaceholder())
		joinCondition += " AND [%alias].[delta] = " + placeholder
		d, _ := strconv.ParseInt(delta, 10, 64)
		args.Set(placeholder, d)
	}
	if args.Len() == 0 {
		args = nil
	}
	return t.sqlQuery.AddJoin(typ, table, "", joinCondition, args)
}

func (t *Tables) addNextBaseTable(et entity.EntityTypeInterface, table, sqlColumn string) (string, error) {
	key := table + "." + sqlColumn
	if _, ok := t.nextBaseTables[key]; !ok {
		mapping, err := t.query.mappingOf(et.ID())
		if err != nil {
			return "", err
		}
		cond := "[%alias].[" + et.Key("id") + "] = [" + table + "].[" + sqlColumn + "]"
		t.nextBaseTables[key] = t.sqlQuery.LeftJoin(mapping.BaseTable(), "", cond, nil)
	}
	return t.nextBaseTables[key], nil
}
