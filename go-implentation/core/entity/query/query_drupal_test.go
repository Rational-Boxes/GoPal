// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/Query/Sql/QueryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package query_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/query"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var q *query.Query

// QueryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $entity_type = new EntityType(['id' => 'example_entity_query']);
//	  $conjunction = 'AND';
//	  $connection = $this->getMockBuilder('Drupal\Core\Database\Connection')->disableOriginalConstructor()->getMock();
//	  $namespaces = ['Drupal\Core\Entity\Query\Sql'];
//
//	  $this->query = new Query($entity_type, $conjunction, $connection, $namespaces);
//
//	  $container = $this->createMock(ContainerInterface::class);
//	  $container->expects($this->any())
//	    ->method('get')
//	    ->with('module_handler')
//	    ->willReturn($this->createMock(ModuleHandler::class));
//	  \Drupal::setContainer($container);
//	}
func QueryTest_setUp(t *testing.T) {
	entityType, err := entity.NewEntityType(phparray.Of("id", "example_entity_query"))
	assert.NoError(t, err)
	// adapt: no connection mock or container is needed; the query reaches the module
	// handler through its Env, which is empty here.
	q = query.NewQuery(entityType, "AND", nil, &query.Env{})
}

// QueryTest_testNoBaseTable ports:
//
//	public function testNoBaseTable(): void {
//	  $this->expectException(QueryException::class);
//	  $this->expectExceptionMessage('No base table for example_entity_query, invalid query.');
//	  $this->query->execute();
//	}
func QueryTest_testNoBaseTable(t *testing.T) {
	_, err := q.Execute(context.Background())
	assert.ErrorIs(t, err, query.ErrQuery)
	assert.ErrorContains(t, err, "No base table for example_entity_query, invalid query.")
}

// QueryTest_testNoRevisionTable ports:
//
//	public function testNoRevisionTable(): void {
//	  $this->expectException(QueryException::class);
//	  $this->expectExceptionMessage('No revision table for example_entity_query, invalid query.');
//	  $this->query->allRevisions()->execute();
//	}
func QueryTest_testNoRevisionTable(t *testing.T) {
	_, err := q.AllRevisions().Execute(context.Background())
	assert.ErrorIs(t, err, query.ErrQuery)
	assert.ErrorContains(t, err, "No revision table for example_entity_query, invalid query.")
}
