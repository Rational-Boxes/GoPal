// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityTypeRepositoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// entityTypeRepositoryTest holds the state setUp() builds.
var entityTypeRepositoryTest struct {
	entityTypeRepository *entity.EntityTypeRepository
	entityTypeManager    *fcManager
	entityTypeBundleInfo *fcBundleInfo
}

// The entity classes the PHP test declares (Fruit extends EntityBase, Apple extends Fruit,
// RoyalGala extends Apple, Blackcurrant extends Fruit).
const (
	repoFruitClass        = `Drupal\Tests\Core\Entity\Fruit`
	repoAppleClass        = `Drupal\Tests\Core\Entity\Apple`
	repoRoyalGalaClass    = `Drupal\Tests\Core\Entity\RoyalGala`
	repoBlackcurrantClass = `Drupal\Tests\Core\Entity\Blackcurrant`
)

// setUpEntityTypeDefinitions is EntityTypeRepositoryTest::setUpEntityTypeDefinitions().
// adapt: Prophecy's later willReturn() replaces an earlier one; here the test sets the
// fake's fields after this call, so the class set here is the default.
func setUpRepositoryEntityTypeDefinitions(definitions ...*fcEntityType) {
	st := &entityTypeRepositoryTest
	st.entityTypeManager.defs = nil
	for _, d := range definitions {
		d.class = strp(entity.ClassEntityInterface)
		st.entityTypeManager.defs = append(st.entityTypeManager.defs, d)
	}
	st.entityTypeBundleInfo.all = phparray.New()
}

// EntityTypeRepositoryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeManager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $this->entityTypeBundleInfo = $this->prophesize(EntityTypeBundleInfoInterface::class);
//
//	  $this->entityTypeRepository = new EntityTypeRepository($this->entityTypeManager->reveal(), $this->entityTypeBundleInfo->reveal());
//	}
func EntityTypeRepositoryTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	st := &entityTypeRepositoryTest
	st.entityTypeManager = &fcManager{}
	st.entityTypeBundleInfo = &fcBundleInfo{}
	st.entityTypeRepository = entity.NewEntityTypeRepository(st.entityTypeManager, st.entityTypeBundleInfo)
}

// EntityTypeRepositoryTest_testGetEntityTypeLabels ports:
//
//	public function testGetEntityTypeLabels(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getLabel()->willReturn('Apple');
//	  $apple->getBundleOf()->willReturn(NULL);
//
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//	  $banana->getLabel()->willReturn('Banana');
//	  $banana->getBundleOf()->willReturn(NULL);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $expected = [
//	    'apple' => 'Apple',
//	    'banana' => 'Banana',
//	  ];
//	  $this->assertSame($expected, $this->entityTypeRepository->getEntityTypeLabels());
//	}
func EntityTypeRepositoryTest_testGetEntityTypeLabels(t *testing.T) {
	apple := newFcEntityType("apple")
	apple.label = "Apple"
	banana := newFcEntityType("banana")
	banana.label = "Banana"
	setUpRepositoryEntityTypeDefinitions(apple, banana)
	expected := phparray.Of("apple", "Apple", "banana", "Banana")
	assert.Same(t, expected, entityTypeRepositoryTest.entityTypeRepository.EntityTypeLabels(false))
}

// EntityTypeRepositoryTest_testGetEntityTypeFromClass ports:
//
//	public function testGetEntityTypeFromClass(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $apple->getDecoratedClasses()->willReturn(['\Drupal\apple\Entity\Apple']);
//
//	  $banana->getDecoratedClasses()->willReturn(['\Drupal\banana\Entity\Banana']);
//	  $banana->getClass()->willReturn('\Drupal\mango\Entity\Mango');
//	  $banana->id()
//	    ->willReturn('banana')
//	    ->shouldBeCalledTimes(2);
//
//	  $entity_type_id = $this->entityTypeRepository->getEntityTypeFromClass('\Drupal\banana\Entity\Banana');
//	  $this->assertSame('banana', $entity_type_id);
//	  $entity_type_id = $this->entityTypeRepository->getEntityTypeFromClass('\Drupal\mango\Entity\Mango');
//	  $this->assertSame('banana', $entity_type_id);
//	}
func EntityTypeRepositoryTest_testGetEntityTypeFromClass(t *testing.T) {
	apple := newFcEntityType("apple")
	banana := newFcEntityType("banana")
	setUpRepositoryEntityTypeDefinitions(apple, banana)
	apple.decorated = []string{`\Drupal\apple\Entity\Apple`}
	banana.decorated = []string{`\Drupal\banana\Entity\Banana`}
	banana.class = strp(`\Drupal\mango\Entity\Mango`)
	banana.idCalls = 0
	t.Cleanup(func() { assert.Equal(t, 2, banana.idCalls, "banana id() shouldBeCalledTimes(2)") })

	entityTypeID, err := entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(`\Drupal\banana\Entity\Banana`)
	assert.NoError(t, err)
	assert.Same(t, "banana", entityTypeID)
	entityTypeID, err = entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(`\Drupal\mango\Entity\Mango`)
	assert.NoError(t, err)
	assert.Same(t, "banana", entityTypeID)
}

// EntityTypeRepositoryTest_testGetEntityTypeFromClassNoMatch ports:
//
//	public function testGetEntityTypeFromClassNoMatch(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $banana = $this->prophesize(EntityTypeInterface::class);
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	    'banana' => $banana,
//	  ]);
//
//	  $apple->getDecoratedClasses()->willReturn(['\Drupal\apple\Entity\Apple']);
//	  $banana->getDecoratedClasses()->willReturn(['\Drupal\banana\Entity\Banana']);
//
//	  $this->expectException(NoCorrespondingEntityClassException::class);
//	  $this->expectExceptionMessage('The \Drupal\pear\Entity\Pear class does not correspond to an entity type.');
//	  $this->entityTypeRepository->getEntityTypeFromClass('\Drupal\pear\Entity\Pear');
//	}
func EntityTypeRepositoryTest_testGetEntityTypeFromClassNoMatch(t *testing.T) {
	apple := newFcEntityType("apple")
	banana := newFcEntityType("banana")
	setUpRepositoryEntityTypeDefinitions(apple, banana)
	apple.decorated = []string{`\Drupal\apple\Entity\Apple`}
	banana.decorated = []string{`\Drupal\banana\Entity\Banana`}

	_, err := entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(`\Drupal\pear\Entity\Pear`)
	assert.ErrorIs(t, err, entity.ErrNoCorrespondingEntityClass)
	assert.ErrorContains(t, err, `The \Drupal\pear\Entity\Pear class does not correspond to an entity type.`)
}

// EntityTypeRepositoryTest_testGetEntityTypeFromClassAmbiguous ports:
//
//	public function testGetEntityTypeFromClassAmbiguous(): void {
//	  $jazz = $this->prophesize(EntityTypeInterface::class);
//	  $jazz->getDecoratedClasses()->willReturn(['\Drupal\apple\Entity\Apple']);
//	  $jazz->id()->willReturn('jazz');
//
//	  $gala = $this->prophesize(EntityTypeInterface::class);
//	  $gala->getDecoratedClasses()->willReturn(['\Drupal\apple\Entity\Apple']);
//	  $gala->id()->willReturn('gala');
//
//	  $this->setUpEntityTypeDefinitions([
//	    'jazz' => $jazz,
//	    'gala' => $gala,
//	  ]);
//
//	  $this->expectException(AmbiguousEntityClassException::class);
//	  $this->expectExceptionMessage('Multiple entity types found for \Drupal\apple\Entity\Apple.');
//	  $this->entityTypeRepository->getEntityTypeFromClass('\Drupal\apple\Entity\Apple');
//	}
func EntityTypeRepositoryTest_testGetEntityTypeFromClassAmbiguous(t *testing.T) {
	jazz := newFcEntityType("jazz")
	jazz.decorated = []string{`\Drupal\apple\Entity\Apple`}
	gala := newFcEntityType("gala")
	gala.decorated = []string{`\Drupal\apple\Entity\Apple`}
	setUpRepositoryEntityTypeDefinitions(jazz, gala)

	_, err := entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(`\Drupal\apple\Entity\Apple`)
	assert.ErrorIs(t, err, entity.ErrAmbiguousEntityClass)
	assert.ErrorContains(t, err, `Multiple entity types found for \Drupal\apple\Entity\Apple.`)
}

// EntityTypeRepositoryTest_testGetEntityTypeFromClassAmbiguousBundleClass ports:
//
//	public function testGetEntityTypeFromClassAmbiguousBundleClass(): void {
//	  $blackcurrant = $this->prophesize(EntityTypeInterface::class);
//	  $blackcurrant->getDecoratedClasses()->willReturn([Apple::class]);
//	  $blackcurrant->getClass()->willReturn(Blackcurrant::class);
//	  $blackcurrant->id()->willReturn('blackcurrant');
//
//	  $gala = $this->prophesize(EntityTypeInterface::class);
//	  $gala->getDecoratedClasses()->willReturn([Apple::class]);
//	  $gala->getClass()->willReturn(RoyalGala::class);
//	  $gala->id()->willReturn('gala');
//
//	  $this->setUpEntityTypeDefinitions([
//	    'blackcurrant' => $blackcurrant,
//	    'gala' => $gala,
//	  ]);
//
//	  $this->entityTypeBundleInfo->getAllBundleInfo()->willReturn([
//	    'gala' => [
//	      'royal_gala' => [
//	        'label' => 'Royal Gala',
//	        'class' => RoyalGala::class,
//	      ],
//	    ],
//	  ]);
//
//	  $this->assertSame('gala', $this->entityTypeRepository->getEntityTypeFromClass(RoyalGala::class));
//	}
func EntityTypeRepositoryTest_testGetEntityTypeFromClassAmbiguousBundleClass(t *testing.T) {
	blackcurrant := newFcEntityType("blackcurrant")
	gala := newFcEntityType("gala")
	setUpRepositoryEntityTypeDefinitions(blackcurrant, gala)
	blackcurrant.decorated = []string{repoAppleClass}
	blackcurrant.class = strp(repoBlackcurrantClass)
	gala.decorated = []string{repoAppleClass}
	gala.class = strp(repoRoyalGalaClass)
	entityTypeRepositoryTest.entityTypeBundleInfo.all = testkit.Parse(
		"gala", testkit.Map{{Key: "royal_gala", Value: testkit.Map{{Key: "label", Value: "Royal Gala"}, {Key: "class", Value: repoRoyalGalaClass}}}},
	)
	got, err := entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(repoRoyalGalaClass)
	assert.NoError(t, err)
	assert.Same(t, "gala", got)
}

// EntityTypeRepositoryTest_testGetEntityTypeFromClassDecoratedClass ports:
//
//	public function testGetEntityTypeFromClassDecoratedClass(): void {
//	  $apple = $this->prophesize(EntityTypeInterface::class);
//	  $apple->getDecoratedClasses()->willReturn([Apple::class, RoyalGala::class]);
//	  $apple->getClass()->willReturn(Apple::class);
//	  $apple->id()->willReturn('apple');
//
//	  $this->setUpEntityTypeDefinitions([
//	    'apple' => $apple,
//	  ]);
//
//	  $this->assertSame('apple', $this->entityTypeRepository->getEntityTypeFromClass(RoyalGala::class));
//	}
func EntityTypeRepositoryTest_testGetEntityTypeFromClassDecoratedClass(t *testing.T) {
	apple := newFcEntityType("apple")
	setUpRepositoryEntityTypeDefinitions(apple)
	apple.decorated = []string{repoAppleClass, repoRoyalGalaClass}
	apple.class = strp(repoAppleClass)
	got, err := entityTypeRepositoryTest.entityTypeRepository.EntityTypeFromClass(repoRoyalGalaClass)
	assert.NoError(t, err)
	assert.Same(t, "apple", got)
}
