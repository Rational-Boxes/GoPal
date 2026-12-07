package query

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// Factory is entity.query.sql (Drupal\Core\Entity\Query\Sql\QueryFactory, with the pgsql
// driver's Condition).
type Factory struct {
	Connection *db.Connection
	Env        *Env
}

var _ entity.QueryFactoryInterface = (*Factory)(nil)

// Get is get().
func (f *Factory) Get(et entity.EntityTypeInterface, conjunction string) (entity.QueryInterface, error) {
	return NewQuery(et, conjunction, f.Connection, f.Env), nil
}

// GetAggregate is getAggregate().
func (f *Factory) GetAggregate(et entity.EntityTypeInterface, conjunction string) (entity.QueryInterface, error) {
	return NewQueryAggregate(et, conjunction, f.Connection, f.Env), nil
}
