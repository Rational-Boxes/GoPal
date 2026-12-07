// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityTypeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// stubEntityHandlerBase is Drupal\Tests\Core\Entity\StubEntityHandlerBase, a handler
// class fixture.
const stubEntityHandlerBase = `Drupal\Tests\Core\Entity\StubEntityHandlerBase`

// entityFormModeClass is Drupal\Core\Entity\Entity\EntityFormMode. Only its class name and
// ancestry matter here (entityClassImplements()).
const entityFormModeClass = `Drupal\Core\Entity\Entity\EntityFormMode`

func init() {
	entity.RegisterClass(entity.Class{Name: stubEntityHandlerBase, Parent: entity.ClassEntityHandlerBase})
	if !entity.ClassExists(`Drupal\Core\Config\Entity\ConfigEntityBase`) {
		entity.RegisterClass(entity.Class{Name: `Drupal\Core\Config\Entity\ConfigEntityBase`, Parent: entity.ClassEntityBase, Abstract: true,
			Interfaces: []string{entity.ClassConfigEntityInterface, entity.ClassThirdPartySettingsInterface}})
	}
	if !entity.ClassExists(`Drupal\Core\Entity\EntityDisplayModeBase`) {
		entity.RegisterClass(entity.Class{Name: `Drupal\Core\Entity\EntityDisplayModeBase`, Parent: `Drupal\Core\Config\Entity\ConfigEntityBase`, Abstract: true})
	}
	if !entity.ClassExists(entityFormModeClass) {
		entity.RegisterClass(entity.Class{Name: entityFormModeClass, Parent: `Drupal\Core\Entity\EntityDisplayModeBase`})
	}
}

// setUpEntityType is EntityTypeTest::setUpEntityType().
func setUpEntityType(t *testing.T, definition *phparray.Array) *entity.EntityType {
	t.Helper()
	if !definition.Has("id") {
		definition.Set("id", "example_entity_type")
	}
	et, err := entity.NewEntityType(definition)
	if err != nil {
		t.Fatal(err)
	}
	return et
}

// EntityTypeTest_testGet ports:
//
//	#[DataProvider('providerTestGet')]
//	public function testGet(array $definition, $key, $expected): void {
//	  $entity_type = $this->setUpEntityType($definition);
//	  $this->assertSame($expected, $entity_type->get($key));
//	}
func EntityTypeTest_testGet(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, testkit.ToArray(a.Get(0, nil)))
	assert.Same(t, a.Get(2, nil), entityType.Get(a.Str(1)))
}

// EntityTypeTest_testSet ports:
//
//	#[DataProvider('providerTestSet')]
//	public function testSet($key, $value): void {
//	  $entity_type = $this->setUpEntityType([]);
//	  $this->assertInstanceOf('Drupal\Core\Entity\EntityTypeInterface', $entity_type->set($key, $value));
//	  $this->assertSame($value, $entity_type->get($key));
//	  $this->assertNoPublicProperties($entity_type);
//	}
func EntityTypeTest_testSet(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, phparray.New())
	key, value := a.Str(0), a.Get(1, nil)
	var ret entity.EntityTypeInterface = entityType.Set(key, value)
	assert.True(t, ret != nil, "assertInstanceOf(EntityTypeInterface)")
	assert.Same(t, value, entityType.Get(key))
	// adapt: assertNoPublicProperties() inspects the PHP object by reflection; a Go
	// EntityType has no exported fields, which the compiler guarantees.
}

// EntityTypeTest_testGetKeys ports:
//
//	#[DataProvider('providerTestGetKeys')]
//	public function testGetKeys($entity_keys, $expected): void {
//	  $entity_type = $this->setUpEntityType(['entity_keys' => $entity_keys]);
//	  $expected += [
//	    'default_langcode' => 'default_langcode',
//	    'revision_translation_affected' => 'revision_translation_affected',
//	  ];
//	  $this->assertSame($expected, $entity_type->getKeys());
//	}
func EntityTypeTest_testGetKeys(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, phparray.Of("entity_keys", testkit.ToArray(a.Get(0, nil))))
	expected := testkit.ToArray(a.Get(1, nil))
	for _, k := range []string{"default_langcode", "revision_translation_affected"} {
		if !expected.Has(k) {
			expected.Set(k, k)
		}
	}
	assert.Same(t, expected, entityType.Keys())
}

// EntityTypeTest_testGetKey ports:
//
//	#[DataProvider('providerTestGetKeys')]
//	public function testGetKey($entity_keys, $expected): void {
//	  $entity_type = $this->setUpEntityType(['entity_keys' => $entity_keys]);
//	  $this->assertSame($expected['bundle'], $entity_type->getKey('bundle'));
//	  $this->assertFalse($entity_type->getKey('bananas'));
//	}
func EntityTypeTest_testGetKey(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, phparray.Of("entity_keys", testkit.ToArray(a.Get(0, nil))))
	expected := testkit.ToArray(a.Get(1, nil))
	assert.Same(t, expected.Value("bundle"), entityType.Key("bundle"))
	// adapt: getKey() returns FALSE for a missing key; Go's Key() returns "".
	assert.Same(t, "", entityType.Key("bananas"))
}

// EntityTypeTest_testHasKey ports:
//
//	#[DataProvider('providerTestGetKeys')]
//	public function testHasKey($entity_keys, $expected): void {
//	  $entity_type = $this->setUpEntityType(['entity_keys' => $entity_keys]);
//	  $this->assertSame(!empty($expected['bundle']), $entity_type->hasKey('bundle'));
//	  $this->assertSame(!empty($expected['id']), $entity_type->hasKey('id'));
//	  $this->assertFalse($entity_type->hasKey('bananas'));
//	}
func EntityTypeTest_testHasKey(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, phparray.Of("entity_keys", testkit.ToArray(a.Get(0, nil))))
	expected := testkit.ToArray(a.Get(1, nil))
	assert.Same(t, phparray.ToBool(expected.Value("bundle")), entityType.HasKey("bundle"))
	assert.Same(t, phparray.ToBool(expected.Value("id")), entityType.HasKey("id"))
	assert.False(t, entityType.HasKey("bananas"))
}

// EntityTypeTest_testIsInternal ports:
//
//	public function testIsInternal(): void {
//	  $entity_type = $this->setUpEntityType(['internal' => TRUE]);
//	  $this->assertTrue($entity_type->isInternal());
//	  $entity_type = $this->setUpEntityType(['internal' => FALSE]);
//	  $this->assertFalse($entity_type->isInternal());
//	  $entity_type = $this->setUpEntityType([]);
//	  $this->assertFalse($entity_type->isInternal());
//	}
func EntityTypeTest_testIsInternal(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("internal", true))
	assert.True(t, entityType.IsInternal())
	entityType = setUpEntityType(t, phparray.Of("internal", false))
	assert.False(t, entityType.IsInternal())
	entityType = setUpEntityType(t, phparray.New())
	assert.False(t, entityType.IsInternal())
}

// EntityTypeTest_testIsRevisionable ports:
//
//	public function testIsRevisionable(): void {
//	  $entity_type = $this->setUpEntityType(['entity_keys' => ['id' => 'id']]);
//	  $this->assertFalse($entity_type->isRevisionable());
//	  $entity_type = $this->setUpEntityType(['entity_keys' => ['id' => 'id', 'revision' => FALSE]]);
//	  $this->assertFalse($entity_type->isRevisionable());
//	  $entity_type = $this->setUpEntityType(['entity_keys' => ['id' => 'id', 'revision' => TRUE]]);
//	  $this->assertTrue($entity_type->isRevisionable());
//	}
func EntityTypeTest_testIsRevisionable(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("entity_keys", phparray.Of("id", "id")))
	assert.False(t, entityType.IsRevisionable())
	entityType = setUpEntityType(t, phparray.Of("entity_keys", phparray.Of("id", "id", "revision", false)))
	assert.False(t, entityType.IsRevisionable())
	entityType = setUpEntityType(t, phparray.Of("entity_keys", phparray.Of("id", "id", "revision", true)))
	assert.True(t, entityType.IsRevisionable())
}

// EntityTypeTest_testGetHandler ports:
//
//	public function testGetHandler(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'storage' => StubEntityHandlerBase::class,
//	      'form' => [
//	        'default' => StubEntityHandlerBase::class,
//	      ],
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getHandlerClass('storage'));
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getHandlerClass('form', 'default'));
//	  $this->assertNull($entity_type->getHandlerClass('foo'));
//	  $this->assertNull($entity_type->getHandlerClass('foo', 'bar'));
//	}
func EntityTypeTest_testGetHandler(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of(
		"storage", stubEntityHandlerBase,
		"form", phparray.Of("default", stubEntityHandlerBase),
	)))
	assert.Same(t, stubEntityHandlerBase, entityType.HandlerClass("storage", ""))
	assert.Same(t, stubEntityHandlerBase, entityType.HandlerClass("form", "default"))
	// adapt: NULL is "".
	assert.Same(t, "", entityType.HandlerClass("foo", ""))
	assert.Same(t, "", entityType.HandlerClass("foo", "bar"))
}

// EntityTypeTest_testGetStorageClass ports:
//
//	public function testGetStorageClass(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'storage' => StubEntityHandlerBase::class,
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getStorageClass());
//	}
func EntityTypeTest_testGetStorageClass(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of("storage", stubEntityHandlerBase)))
	assert.Same(t, stubEntityHandlerBase, entityType.StorageClass())
}

// EntityTypeTest_testSetStorageClass ports:
//
//	public function testSetStorageClass(): void {
//	  $entity_type = $this->setUpEntityType([]);
//	  $this->assertSame($entity_type, $entity_type->setStorageClass(StubEntityHandlerBase::class));
//	}
func EntityTypeTest_testSetStorageClass(t *testing.T) {
	entityType := setUpEntityType(t, phparray.New())
	ret, err := entityType.SetStorageClass(stubEntityHandlerBase)
	assert.NoError(t, err)
	assert.True(t, ret == entity.EntityTypeInterface(entityType), "assertSame($entity_type, setStorageClass())")
}

// EntityTypeTest_testGetListBuilderClass ports:
//
//	public function testGetListBuilderClass(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'list_builder' => StubEntityHandlerBase::class,
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getListBuilderClass());
//	}
func EntityTypeTest_testGetListBuilderClass(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of("list_builder", stubEntityHandlerBase)))
	assert.Same(t, stubEntityHandlerBase, entityType.ListBuilderClass())
}

// EntityTypeTest_testGetAccessControlClass ports:
//
//	public function testGetAccessControlClass(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'access' => StubEntityHandlerBase::class,
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getAccessControlClass());
//	}
func EntityTypeTest_testGetAccessControlClass(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of("access", stubEntityHandlerBase)))
	assert.Same(t, stubEntityHandlerBase, entityType.AccessControlClass())
}

// EntityTypeTest_testGetFormClass ports:
//
//	public function testGetFormClass(): void {
//	  $operation = 'default';
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'form' => [
//	        $operation => StubEntityHandlerBase::class,
//	      ],
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getFormClass($operation));
//	}
func EntityTypeTest_testGetFormClass(t *testing.T) {
	operation := "default"
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of("form", phparray.Of(operation, stubEntityHandlerBase))))
	assert.Same(t, stubEntityHandlerBase, entityType.FormClass(operation))
}

// EntityTypeTest_testHasFormClasses ports:
//
//	public function testHasFormClasses(): void {
//	  $operation = 'default';
//	  $entity_type1 = $this->setUpEntityType([
//	    'handlers' => [
//	      'form' => [
//	        $operation => StubEntityHandlerBase::class,
//	      ],
//	    ],
//	  ]);
//	  $entity_type2 = $this->setUpEntityType([
//	    'handlers' => [],
//	  ]);
//	  $this->assertTrue($entity_type1->hasFormClasses());
//	  $this->assertFalse($entity_type2->hasFormClasses());
//	}
func EntityTypeTest_testHasFormClasses(t *testing.T) {
	operation := "default"
	entityType1 := setUpEntityType(t, phparray.Of("handlers", phparray.Of("form", phparray.Of(operation, stubEntityHandlerBase))))
	entityType2 := setUpEntityType(t, phparray.Of("handlers", phparray.New()))
	assert.True(t, entityType1.HasFormClasses())
	assert.False(t, entityType2.HasFormClasses())
}

// EntityTypeTest_testGetViewBuilderClass ports:
//
//	public function testGetViewBuilderClass(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'handlers' => [
//	      'view_builder' => StubEntityHandlerBase::class,
//	    ],
//	  ]);
//	  $this->assertSame(StubEntityHandlerBase::class, $entity_type->getViewBuilderClass());
//	}
func EntityTypeTest_testGetViewBuilderClass(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("handlers", phparray.Of("view_builder", stubEntityHandlerBase)))
	assert.Same(t, stubEntityHandlerBase, entityType.ViewBuilderClass())
}

// EntityTypeTest_testIdExceedsMaxLength ports:
//
//	public function testIdExceedsMaxLength(): void {
//	  $id = $this->randomMachineName(33);
//	  $message = 'Attempt to create an entity type with an ID longer than 32 characters: ' . $id;
//	  $this->expectException('Drupal\Core\Entity\Exception\EntityTypeIdLengthException');
//	  $this->expectExceptionMessage($message);
//	  $this->setUpEntityType(['id' => $id]);
//	}
func EntityTypeTest_testIdExceedsMaxLength(t *testing.T) {
	id := testkit.RandomMachineName(t, 33)
	message := "Attempt to create an entity type with an ID longer than 32 characters: " + id
	_, err := entity.NewEntityType(phparray.Of("id", id))
	assert.ErrorIs(t, err, entity.ErrEntityTypeIDLength)
	assert.ErrorContains(t, err, message)
}

// EntityTypeTest_testDerivativeIdMaxlength ports:
//
//	#[TestWith([TRUE, TRUE])]
//	#[TestWith([TRUE, FALSE])]
//	#[TestWith([FALSE, TRUE])]
//	#[TestWith([FALSE, FALSE])]
//	public function testDerivativeIdMaxlength(bool $invalid_entity_type, bool $invalid_bundle): void {
//	  $entity_type_id = $invalid_entity_type ? $this->randomMachineName(EntityTypeInterface::ID_MAX_LENGTH + 1) : $this->randomMachineName(EntityTypeInterface::ID_MAX_LENGTH);
//	  $bundle = $invalid_bundle ? $this->randomMachineName(EntityTypeInterface::BUNDLE_MAX_LENGTH + 1) : $this->randomMachineName(EntityTypeInterface::BUNDLE_MAX_LENGTH);
//
//	  try {
//	    $t = NULL;
//	    $entity_type = $this->setUpEntityType(['id' => "$entity_type_id:$bundle"]);
//	  }
//	  catch (\Throwable $t) {
//	    $entity_type = NULL;
//	  }
//	  if ($invalid_bundle) {
//	    $this->assertInstanceOf(EntityTypeIdLengthException::class, $t);
//	    $this->assertSame('Attempt to create an entity type bundle class with an ID longer than ' . EntityTypeInterface::ID_MAX_LENGTH . " characters: $bundle.", $t->getMessage());
//	  }
//	  elseif ($invalid_entity_type) {
//	    $this->assertInstanceOf(EntityTypeIdLengthException::class, $t);
//	    $this->assertSame('Attempt to create an entity type with an ID longer than ' . EntityTypeInterface::ID_MAX_LENGTH . " characters: $entity_type_id.", $t->getMessage());
//	  }
//	  else {
//	    $this->assertInstanceOf(EntityTypeInterface::class, $entity_type);
//	  }
//
//	}
func EntityTypeTest_testDerivativeIdMaxlength(t *testing.T) {
	// adapt: PHPUnit runs this test once per #[TestWith] data set, which the generator does
	// not read yet; the four data sets run here as subtests.
	for _, c := range []struct{ invalidEntityType, invalidBundle bool }{{true, true}, {true, false}, {false, true}, {false, false}} {
		t.Run(fmt.Sprintf("%v,%v", c.invalidEntityType, c.invalidBundle), func(t *testing.T) {
			entityTypeID := testkit.RandomMachineName(t, entity.IDMaxLength)
			if c.invalidEntityType {
				entityTypeID = testkit.RandomMachineName(t, entity.IDMaxLength+1)
			}
			bundle := testkit.RandomMachineName(t, entity.BundleMaxLength)
			if c.invalidBundle {
				bundle = testkit.RandomMachineName(t, entity.BundleMaxLength+1)
			}
			entityType, err := entity.NewEntityType(phparray.Of("id", entityTypeID+":"+bundle))
			switch {
			case c.invalidBundle:
				assert.ErrorIs(t, err, entity.ErrEntityTypeIDLength)
				if err != nil {
					assert.Same(t, fmt.Sprintf("Attempt to create an entity type bundle class with an ID longer than %d characters: %s.", entity.IDMaxLength, bundle), err.Error())
				}
			case c.invalidEntityType:
				assert.ErrorIs(t, err, entity.ErrEntityTypeIDLength)
				if err != nil {
					assert.Same(t, fmt.Sprintf("Attempt to create an entity type with an ID longer than %d characters: %s.", entity.IDMaxLength, entityTypeID), err.Error())
				}
			default:
				assert.NoError(t, err)
				assert.True(t, entityType != nil, "assertInstanceOf(EntityTypeInterface)")
			}
		})
	}
}

// EntityTypeTest_testGetOriginalClassUnchanged ports:
//
//	#[IgnoreDeprecations]
//	public function testGetOriginalClassUnchanged(): void {
//	  $this->expectUserDeprecationMessage('The "getOriginalClass" method is deprecated in drupal:11.4.0 and will be removed in drupal:12.0.0. Use getDecoratedClasses() instead. See https://www.drupal.org/node/3557464');
//	  $class = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['class' => $class]);
//	  $this->assertEquals($class, $entity_type->getOriginalClass());
//	}
func EntityTypeTest_testGetOriginalClassUnchanged(t *testing.T) {
	// adapt: the deprecation notice expected here is a PHP mechanic; the behaviour is kept.
	class := testkit.RandomMachineName(t, 8)
	entityType := setUpEntityType(t, phparray.Of("class", class))
	assert.Equal(t, class, entityType.OriginalClass())
}

// EntityTypeTest_testGetOriginalClassChanged ports:
//
//	#[IgnoreDeprecations]
//	public function testGetOriginalClassChanged(): void {
//	  $this->expectUserDeprecationMessage('The "getOriginalClass" method is deprecated in drupal:11.4.0 and will be removed in drupal:12.0.0. Use getDecoratedClasses() instead. See https://www.drupal.org/node/3557464');
//	  $class = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['class' => $class]);
//	  $entity_type->setClass($this->randomMachineName());
//	  $this->assertEquals($class, $entity_type->getOriginalClass());
//	}
func EntityTypeTest_testGetOriginalClassChanged(t *testing.T) {
	// adapt: the deprecation notice expected here is a PHP mechanic; the behaviour is kept.
	class := testkit.RandomMachineName(t, 8)
	entityType := setUpEntityType(t, phparray.Of("class", class))
	entityType.SetClass(testkit.RandomMachineName(t, 8))
	assert.Equal(t, class, entityType.OriginalClass())
}

// EntityTypeTest_testGetDecoratedClassesSetClass ports:
//
//	public function testGetDecoratedClassesSetClass(): void {
//	  $class_1 = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['class' => $class_1]);
//	  // No override: decoratedClasses is empty.
//	  $expected = [];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//
//	  $class_2 = $this->randomMachineName();
//	  $entity_type->setClass($class_2);
//	  $expected = [
//	    $class_1,
//	  ];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//
//	  $class_3 = $this->randomMachineName();
//	  $entity_type->setClass($class_3);
//	  $expected = [
//	    $class_1,
//	    $class_2,
//	  ];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//	}
func EntityTypeTest_testGetDecoratedClassesSetClass(t *testing.T) {
	class1 := testkit.RandomMachineName(t, 8)
	entityType := setUpEntityType(t, phparray.Of("class", class1))
	// No override: decoratedClasses is empty.
	assert.Equal(t, []string{}, entityType.DecoratedClasses())
	class2 := testkit.RandomMachineName(t, 8)
	entityType.SetClass(class2)
	assert.Equal(t, []string{class1}, entityType.DecoratedClasses())
	class3 := testkit.RandomMachineName(t, 8)
	entityType.SetClass(class3)
	assert.Equal(t, []string{class1, class2}, entityType.DecoratedClasses())
}

// EntityTypeTest_testGetDecoratedClassesSet ports:
//
//	public function testGetDecoratedClassesSet(): void {
//	  $class_1 = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['class' => $class_1]);
//	  // No override: decoratedClasses is empty.
//	  $expected = [];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//
//	  $class_2 = $this->randomMachineName();
//	  $entity_type->set('class', $class_2);
//	  $expected = [
//	    $class_1,
//	  ];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//
//	  $class_3 = $this->randomMachineName();
//	  $entity_type->set('class', $class_3);
//	  $expected = [
//	    $class_1,
//	    $class_2,
//	  ];
//	  $this->assertEquals($expected, $entity_type->getDecoratedClasses());
//	}
func EntityTypeTest_testGetDecoratedClassesSet(t *testing.T) {
	class1 := testkit.RandomMachineName(t, 8)
	entityType := setUpEntityType(t, phparray.Of("class", class1))
	// No override: decoratedClasses is empty.
	assert.Equal(t, []string{}, entityType.DecoratedClasses())
	class2 := testkit.RandomMachineName(t, 8)
	entityType.Set("class", class2)
	assert.Equal(t, []string{class1}, entityType.DecoratedClasses())
	class3 := testkit.RandomMachineName(t, 8)
	entityType.Set("class", class3)
	assert.Equal(t, []string{class1, class2}, entityType.DecoratedClasses())
}

// EntityTypeTest_testId ports:
//
//	public function testId(): void {
//	  $id = $this->randomMachineName(32);
//	  $entity_type = $this->setUpEntityType(['id' => $id]);
//	  $this->assertEquals($id, $entity_type->id());
//	}
func EntityTypeTest_testId(t *testing.T) {
	id := testkit.RandomMachineName(t, 32)
	entityType := setUpEntityType(t, phparray.Of("id", id))
	assert.Equal(t, id, entityType.ID())
}

// EntityTypeTest_testGetLabel ports:
//
//	public function testGetLabel(): void {
//	  // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	  $translatable_label = new TranslatableMarkup($this->randomMachineName());
//	  $entity_type = $this->setUpEntityType(['label' => $translatable_label]);
//	  $this->assertSame($translatable_label, $entity_type->getLabel());
//
//	  $label = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['label' => $label]);
//	  $this->assertSame($label, $entity_type->getLabel());
//	}
func EntityTypeTest_testGetLabel(t *testing.T) {
	translatableLabel := stringtranslation.NewTranslatableMarkup(testkit.RandomMachineName(t, 8), nil, nil, nil)
	entityType := setUpEntityType(t, phparray.Of("label", translatableLabel))
	assert.True(t, entityType.Label() == any(translatableLabel), "assertSame($translatable_label, getLabel())")
	label := testkit.RandomMachineName(t, 8)
	entityType = setUpEntityType(t, phparray.Of("label", label))
	assert.Same(t, label, entityType.Label())
}

// EntityTypeTest_testGetGroupLabel ports:
//
//	public function testGetGroupLabel(): void {
//	  // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	  $translatable_group_label = new TranslatableMarkup($this->randomMachineName());
//	  $entity_type = $this->setUpEntityType(['group_label' => $translatable_group_label]);
//	  $this->assertSame($translatable_group_label, $entity_type->getGroupLabel());
//
//	  $default_label = $this->randomMachineName();
//	  $entity_type = $this->setUpEntityType(['group_label' => $default_label]);
//	  $this->assertSame($default_label, $entity_type->getGroupLabel());
//
//	  $default_label = new TranslatableMarkup('Other', [], ['context' => 'Entity type group']);
//	  $entity_type = $this->setUpEntityType(['group_label' => $default_label]);
//	  $this->assertSame($default_label, $entity_type->getGroupLabel());
//	}
func EntityTypeTest_testGetGroupLabel(t *testing.T) {
	translatableGroupLabel := stringtranslation.NewTranslatableMarkup(testkit.RandomMachineName(t, 8), nil, nil, nil)
	entityType := setUpEntityType(t, phparray.Of("group_label", translatableGroupLabel))
	assert.True(t, entityType.GroupLabel() == any(translatableGroupLabel), "assertSame($translatable_group_label, getGroupLabel())")
	defaultLabel := testkit.RandomMachineName(t, 8)
	entityType = setUpEntityType(t, phparray.Of("group_label", defaultLabel))
	assert.Same(t, defaultLabel, entityType.GroupLabel())
	defaultMarkup := stringtranslation.NewTranslatableMarkup("Other", nil, stringtranslation.Options{"context": "Entity type group"}, nil)
	entityType = setUpEntityType(t, phparray.Of("group_label", defaultMarkup))
	assert.True(t, entityType.GroupLabel() == any(defaultMarkup), "assertSame($default_label, getGroupLabel())")
}

// EntityTypeTest_testGetCollectionLabel ports:
//
//	public function testGetCollectionLabel(): void {
//	  $translatable_label = new TranslatableMarkup('Entity test collection', [], [], $this->getStringTranslationStub());
//	  $entity_type = $this->setUpEntityType(['label_collection' => $translatable_label]);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('Entity test collection', $entity_type->getCollectionLabel());
//	}
func EntityTypeTest_testGetCollectionLabel(t *testing.T) {
	translatableLabel := stringtranslation.NewTranslatableMarkup("Entity test collection", nil, nil, translationstub.New())
	entityType := setUpEntityType(t, phparray.Of("label_collection", translatableLabel))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "Entity test collection", entity.ToString(entityType.CollectionLabel()))
}

// EntityTypeTest_testGetSingularLabel ports:
//
//	public function testGetSingularLabel(): void {
//	  $translatable_label = new TranslatableMarkup('entity test singular', [], [], $this->getStringTranslationStub());
//	  $entity_type = $this->setUpEntityType(['label_singular' => $translatable_label]);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('entity test singular', $entity_type->getSingularLabel());
//	}
func EntityTypeTest_testGetSingularLabel(t *testing.T) {
	translatableLabel := stringtranslation.NewTranslatableMarkup("entity test singular", nil, nil, translationstub.New())
	entityType := setUpEntityType(t, phparray.Of("label_singular", translatableLabel))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "entity test singular", entity.ToString(entityType.SingularLabel()))
}

// EntityTypeTest_testGetSingularLabelDefault ports:
//
//	public function testGetSingularLabelDefault(): void {
//	  $entity_type = $this->setUpEntityType(['label' => 'Entity test Singular']);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('entity test singular', $entity_type->getSingularLabel());
//	}
func EntityTypeTest_testGetSingularLabelDefault(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("label", "Entity test Singular"))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "entity test singular", entity.ToString(entityType.SingularLabel()))
}

// EntityTypeTest_testGetPluralLabel ports:
//
//	public function testGetPluralLabel(): void {
//	  $translatable_label = new TranslatableMarkup('entity test plural', [], [], $this->getStringTranslationStub());
//	  $entity_type = $this->setUpEntityType(['label_plural' => $translatable_label]);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('entity test plural', $entity_type->getPluralLabel());
//	}
func EntityTypeTest_testGetPluralLabel(t *testing.T) {
	translatableLabel := stringtranslation.NewTranslatableMarkup("entity test plural", nil, nil, translationstub.New())
	entityType := setUpEntityType(t, phparray.Of("label_plural", translatableLabel))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "entity test plural", entity.ToString(entityType.PluralLabel()))
}

// EntityTypeTest_testGetPluralLabelDefault ports:
//
//	public function testGetPluralLabelDefault(): void {
//	  $entity_type = $this->setUpEntityType(['label' => 'Entity test Plural']);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('entity test plural entities', $entity_type->getPluralLabel());
//	}
func EntityTypeTest_testGetPluralLabelDefault(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("label", "Entity test Plural"))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "entity test plural entities", entity.ToString(entityType.PluralLabel()))
}

// EntityTypeTest_testGetCountLabel ports:
//
//	public function testGetCountLabel(): void {
//	  $entity_type = $this->setUpEntityType([
//	    'label_count' => [
//	      'singular' => 'one entity test',
//	      'plural' => '@count entity test',
//	    ],
//	  ]);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('one entity test', $entity_type->getCountLabel(1));
//	  $this->assertEquals('2 entity test', $entity_type->getCountLabel(2));
//	  $this->assertEquals('200 entity test', $entity_type->getCountLabel(200));
//	  $this->assertArrayNotHasKey('context', $entity_type->getCountLabel(1)->getOptions());
//
//	  // Test a custom context.
//	  $entity_type = $this->setUpEntityType([
//	    'label_count' => [
//	      'singular' => 'one entity test',
//	      'plural' => '@count entity test',
//	      'context' => 'custom context',
//	    ],
//	  ]);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertSame('custom context', $entity_type->getCountLabel(1)->getOption('context'));
//	}
func EntityTypeTest_testGetCountLabel(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("label_count", phparray.Of(
		"singular", "one entity test",
		"plural", "@count entity test",
	)))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "one entity test", entityType.CountLabel(1).String())
	assert.Equal(t, "2 entity test", entityType.CountLabel(2).String())
	assert.Equal(t, "200 entity test", entityType.CountLabel(200).String())
	_, hasContext := entityType.CountLabel(1).Options()["context"]
	assert.False(t, hasContext, "assertArrayNotHasKey('context')")
	// Test a custom context.
	entityType = setUpEntityType(t, phparray.Of("label_count", phparray.Of(
		"singular", "one entity test",
		"plural", "@count entity test",
		"context", "custom context",
	)))
	entityType.SetStringTranslation(translationstub.New())
	assert.Same(t, "custom context", entityType.CountLabel(1).Option("context"))
}

// EntityTypeTest_testGetCountLabelDefault ports:
//
//	public function testGetCountLabelDefault(): void {
//	  $entity_type = $this->setUpEntityType(['label' => 'Entity test Plural']);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals('1 entity test plural', $entity_type->getCountLabel(1));
//	  $this->assertEquals('2 entity test plural entities', $entity_type->getCountLabel(2));
//	  $this->assertEquals('200 entity test plural entities', $entity_type->getCountLabel(200));
//	  $this->assertSame('Entity type label', $entity_type->getCountLabel(1)->getOption('context'));
//	}
func EntityTypeTest_testGetCountLabelDefault(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("label", "Entity test Plural"))
	entityType.SetStringTranslation(translationstub.New())
	assert.Equal(t, "1 entity test plural", entityType.CountLabel(1).String())
	assert.Equal(t, "2 entity test plural entities", entityType.CountLabel(2).String())
	assert.Equal(t, "200 entity test plural entities", entityType.CountLabel(200).String())
	assert.Same(t, "Entity type label", entityType.CountLabel(1).Option("context"))
}

// EntityTypeTest_testGetBundleLabel ports:
//
//	#[DataProvider('providerTestGetBundleLabel')]
//	public function testGetBundleLabel($definition, $expected): void {
//	  $entity_type = $this->setUpEntityType($definition);
//	  $entity_type->setStringTranslation($this->getStringTranslationStub());
//	  $this->assertEquals($expected, $entity_type->getBundleLabel());
//	}
func EntityTypeTest_testGetBundleLabel(t *testing.T, a testkit.Args) {
	entityType := setUpEntityType(t, testkit.ToArray(a.Get(0, nil)))
	entityType.SetStringTranslation(translationstub.New())
	label, err := entityType.BundleLabel()
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), label)
}

// EntityTypeTest_testSetLinkTemplateWithInvalidPath ports:
//
//	public function testSetLinkTemplateWithInvalidPath(): void {
//	  $entity_type = $this->setUpEntityType(['id' => $this->randomMachineName()]);
//	  $this->expectException(\InvalidArgumentException::class);
//	  $entity_type->setLinkTemplate('test', 'invalid-path');
//	}
func EntityTypeTest_testSetLinkTemplateWithInvalidPath(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("id", testkit.RandomMachineName(t, 8)))
	_, err := entityType.SetLinkTemplate("test", "invalid-path")
	assert.ErrorIs(t, err, entity.ErrInvalidArgument)
}

// EntityTypeTest_testConstraintMethods ports:
//
//	public function testConstraintMethods(): void {
//	  $definition = [
//	    'constraints' => [
//	      'EntityChanged' => [],
//	    ],
//	  ];
//	  $entity_type = $this->setUpEntityType($definition);
//	  $this->assertEquals($definition['constraints'], $entity_type->getConstraints());
//	  $entity_type->addConstraint('Test');
//	  $this->assertEquals($definition['constraints'] + ['Test' => NULL], $entity_type->getConstraints());
//	  $entity_type->setConstraints([]);
//	  $this->assertEquals([], $entity_type->getConstraints());
//	}
func EntityTypeTest_testConstraintMethods(t *testing.T) {
	definition := phparray.Of("constraints", phparray.Of("EntityChanged", phparray.New()))
	entityType := setUpEntityType(t, definition)
	assert.Equal(t, definition.Value("constraints").(*phparray.Array), entityType.Constraints())
	entityType.AddConstraint("Test", nil)
	expected := definition.Value("constraints").(*phparray.Array).Copy()
	expected.Set("Test", nil)
	assert.Equal(t, expected, entityType.Constraints())
	entityType.SetConstraints(phparray.New())
	assert.Equal(t, phparray.New(), entityType.Constraints())
}

// EntityTypeTest_testEntityClassImplements ports:
//
//	public function testEntityClassImplements(): void {
//	  $entity_type = $this->setUpEntityType(['class' => EntityFormMode::class]);
//	  $this->assertTrue($entity_type->entityClassImplements(ConfigEntityInterface::class));
//	  $this->assertFalse($entity_type->entityClassImplements(\DateTimeInterface::class));
//	}
func EntityTypeTest_testEntityClassImplements(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("class", entityFormModeClass))
	assert.True(t, entityType.EntityClassImplements(entity.ClassConfigEntityInterface))
	assert.False(t, entityType.EntityClassImplements(`DateTimeInterface`))
}

// EntityTypeTest_testGetBundleListCacheTags ports:
//
//	public function testGetBundleListCacheTags(): void {
//	  $entity_type = $this->setUpEntityType(['entity_keys' => ['id' => 'id']]);
//	  $bundle = $this->randomMachineName();
//	  $this->assertEquals([$entity_type->id() . '_list:' . $bundle], $entity_type->getBundleListCacheTags($bundle));
//	}
func EntityTypeTest_testGetBundleListCacheTags(t *testing.T) {
	entityType := setUpEntityType(t, phparray.Of("entity_keys", phparray.Of("id", "id")))
	bundle := testkit.RandomMachineName(t, 8)
	assert.Equal(t, []string{entityType.ID() + "_list:" + bundle}, entityType.BundleListCacheTags(bundle))
}
