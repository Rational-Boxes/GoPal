package pgsql

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// CreateTableSQL exposes createTableSql() to the tests, as the PHP probe reaches the
// protected method by reflection.
func (s *Schema) CreateTableSQL(ctx context.Context, name string, table *phparray.Array) ([]string, error) {
	return s.createTableSQL(ctx, name, table)
}
