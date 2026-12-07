// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Entity/EntityRevisionsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/entitytest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// EntityRevisionsTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installEntitySchema('entity_test_mulrev');
//	}
func EntityRevisionsTest_setUp(t *testing.T) {
	// EntityKernelTestBase::setUp() installs user and entity_test.
	k = entitytest.NewKernel(t)
	k.InstallEntitySchema("user", "entity_test")
	k.InstallEntitySchema("entity_test_mulrev")
}

// EntityRevisionsTest_testLoadedRevisionId ports:
//
//	public function testLoadedRevisionId(): void {
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->save();
//
//	  // Load the created entity and create a new revision.
//	  $loaded = EntityTestMulRev::load($entity->id());
//	  $loaded->setNewRevision(TRUE);
//
//	  // Before saving, the loaded Revision ID should be the same as the created
//	  // entity, not the same as the loaded entity (which does not have a revision
//	  // ID yet).
//	  $this->assertEquals($entity->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $this->assertNotEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $this->assertNull($loaded->getRevisionId());
//
//	  // After updating the loaded Revision ID the result should be the same.
//	  $loaded->updateLoadedRevisionId();
//	  $this->assertEquals($entity->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $this->assertNotEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $this->assertNull($loaded->getRevisionId());
//
//	  $loaded->save();
//
//	  // In entity_test_entity_update() the loaded Revision ID was stored in
//	  // state. This should be the same as we had before calling $loaded->save().
//	  /** @var \Drupal\Core\Entity\ContentEntityInterface $loaded_original */
//	  $loadedRevisionId = \Drupal::state()->get('entity_test.loadedRevisionId');
//	  $this->assertEquals($entity->getRevisionId(), $loadedRevisionId);
//	  $this->assertNotEquals($loaded->getRevisionId(), $loadedRevisionId);
//
//	  // The revision ID and loaded Revision ID should be different for the two
//	  // versions of the entity, but the same for a saved entity.
//	  $this->assertNotEquals($loaded->getRevisionId(), $entity->getRevisionId());
//	  $this->assertNotEquals($loaded->getLoadedRevisionId(), $entity->getLoadedRevisionId());
//	  $this->assertEquals($entity->getRevisionId(), $entity->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	}
func EntityRevisionsTest_testLoadedRevisionId(t *testing.T) {
	ent := mulrev(t, nil)
	k.Save(ent)

	loaded := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.NoError(t, loaded.SetNewRevision(true))

	assert.True(t, phparray.LooseEqual(ent.ContentEntity().RevisionID(), loaded.LoadedRevisionID()))
	assert.False(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))
	assert.Nil(t, loaded.RevisionID())

	loaded.UpdateLoadedRevisionID()
	assert.True(t, phparray.LooseEqual(ent.ContentEntity().RevisionID(), loaded.LoadedRevisionID()))
	assert.False(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))
	assert.Nil(t, loaded.RevisionID())

	k.Save(loaded.This())

	loadedRevisionID := k.State["entity_test.loadedRevisionId"]
	assert.True(t, phparray.LooseEqual(ent.ContentEntity().RevisionID(), loadedRevisionID))
	assert.False(t, phparray.LooseEqual(loaded.RevisionID(), loadedRevisionID))

	assert.False(t, phparray.LooseEqual(loaded.RevisionID(), ent.ContentEntity().RevisionID()))
	assert.False(t, phparray.LooseEqual(loaded.LoadedRevisionID(), ent.ContentEntity().LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(ent.ContentEntity().RevisionID(), ent.ContentEntity().LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))
}

// EntityRevisionsTest_testLoadedRevisionIdWithNoNewRevision ports:
//
//	public function testLoadedRevisionIdWithNoNewRevision(): void {
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->save();
//
//	  // Load the created entity and create a new revision.
//	  $loaded = EntityTestMulRev::load($entity->id());
//	  $loaded->setNewRevision(TRUE);
//	  $loaded->save();
//
//	  // Make a change to the loaded entity.
//	  $loaded->set('name', 'dublin');
//
//	  // The revision id and loaded Revision id should still be the same.
//	  $this->assertEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//
//	  $loaded->save();
//
//	  // After saving, the loaded Revision id set in entity_test_entity_update()
//	  // and returned from the entity should be the same as the entity's revision
//	  // id because a new revision wasn't created, the existing revision was
//	  // updated.
//	  $loadedRevisionId = \Drupal::state()->get('entity_test.loadedRevisionId');
//	  $this->assertEquals($loaded->getRevisionId(), $loadedRevisionId);
//	  $this->assertEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//
//	  // Creating a clone should keep the loaded Revision ID.
//	  $clone = clone $loaded;
//	  $this->assertSame($loaded->getLoadedRevisionId(), $clone->getLoadedRevisionId());
//
//	  // Creating a duplicate should set a NULL loaded Revision ID.
//	  $duplicate = $loaded->createDuplicate();
//	  $this->assertNull($duplicate->getLoadedRevisionId());
//	}
func EntityRevisionsTest_testLoadedRevisionIdWithNoNewRevision(t *testing.T) {
	ent := mulrev(t, nil)
	k.Save(ent)

	loaded := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.NoError(t, loaded.SetNewRevision(true))
	k.Save(loaded.This())

	_, err := loaded.Set("name", "dublin", true)
	assert.NoError(t, err)

	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))

	k.Save(loaded.This())

	loadedRevisionID := k.State["entity_test.loadedRevisionId"]
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), loadedRevisionID))
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))

	clone := entity.Clone(loaded.This()).(entity.ContentEntityInterface)
	assert.Same(t, loaded.LoadedRevisionID(), clone.ContentEntity().LoadedRevisionID())

	duplicate, err := loaded.CreateDuplicate(k.Ctx)
	assert.NoError(t, err)
	assert.Nil(t, duplicate.(entity.ContentEntityInterface).ContentEntity().LoadedRevisionID())
}

// EntityRevisionsTest_testTranslatedLoadedRevisionId ports:
//
//	public function testTranslatedLoadedRevisionId(): void {
//	  ConfigurableLanguage::createFromLangcode('fr')->save();
//
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->save();
//
//	  // Load the created entity and create a new revision.
//	  $loaded = EntityTestMulRev::load($entity->id());
//	  $loaded->setNewRevision(TRUE);
//	  $loaded->save();
//
//	  // Check it all works with translations.
//	  $french = $loaded->addTranslation('fr');
//	  // Adding a revision should return the same for each language.
//	  $this->assertEquals($french->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getLoadedRevisionId(), $french->getLoadedRevisionId());
//	  $french->save();
//	  // After saving nothing should change.
//	  $this->assertEquals($french->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getLoadedRevisionId(), $french->getLoadedRevisionId());
//	  $first_revision_id = $french->getRevisionId();
//	  $french->setNewRevision();
//	  // Setting a new revision will reset the loaded Revision ID.
//	  $this->assertEquals($first_revision_id, $french->getLoadedRevisionId());
//	  $this->assertEquals($first_revision_id, $loaded->getLoadedRevisionId());
//	  $this->assertNotEquals($french->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertGreaterThan($french->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertNotEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $this->assertGreaterThan($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	  $french->save();
//	  // Saving the new revision will reset the origin revision ID again.
//	  $this->assertEquals($french->getRevisionId(), $french->getLoadedRevisionId());
//	  $this->assertEquals($loaded->getRevisionId(), $loaded->getLoadedRevisionId());
//	}
func EntityRevisionsTest_testTranslatedLoadedRevisionId(t *testing.T) {
	k.Languages.Add("fr")

	ent := mulrev(t, nil)
	k.Save(ent)

	loaded := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.NoError(t, loaded.SetNewRevision(true))
	k.Save(loaded.This())

	frenchEntity, err := loaded.AddTranslation("fr", nil)
	assert.NoError(t, err)
	french := frenchEntity.ContentEntity()
	assert.True(t, phparray.LooseEqual(french.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.LoadedRevisionID(), french.LoadedRevisionID()))
	k.Save(french.This())
	assert.True(t, phparray.LooseEqual(french.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.LoadedRevisionID(), french.LoadedRevisionID()))
	firstRevisionID := french.RevisionID()
	assert.NoError(t, french.SetNewRevision(true))
	assert.True(t, phparray.LooseEqual(firstRevisionID, french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(firstRevisionID, loaded.LoadedRevisionID()))
	assert.False(t, phparray.LooseEqual(french.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.ToInt(french.LoadedRevisionID()) > phparray.ToInt(french.RevisionID()))
	assert.False(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))
	assert.True(t, phparray.ToInt(loaded.LoadedRevisionID()) > phparray.ToInt(loaded.RevisionID()))
	k.Save(french.This())
	assert.True(t, phparray.LooseEqual(french.RevisionID(), french.LoadedRevisionID()))
	assert.True(t, phparray.LooseEqual(loaded.RevisionID(), loaded.LoadedRevisionID()))
}

// EntityRevisionsTest_testSaveInHookEntityInsert ports:
//
//	public function testSaveInHookEntityInsert(): void {
//	  // Create an entity which will be saved again in
//	  // entity_test_entity_insert().
//	  $entity = EntityTestMulRev::create(['name' => 'EntityLoadedRevisionTest']);
//	  $entity->save();
//	  $loadedRevisionId = \Drupal::state()->get('entity_test.loadedRevisionId');
//	  $this->assertEquals($entity->getLoadedRevisionId(), $loadedRevisionId);
//	  $this->assertEquals($entity->getRevisionId(), $entity->getLoadedRevisionId());
//	}
func EntityRevisionsTest_testSaveInHookEntityInsert(t *testing.T) {
	ent := mulrev(t, phparray.Of("name", "EntityLoadedRevisionTest"))
	k.Save(ent)
	loadedRevisionID := k.State["entity_test.loadedRevisionId"]
	assert.True(t, phparray.LooseEqual(ent.ContentEntity().LoadedRevisionID(), loadedRevisionID))
	assert.True(t, phparray.LooseEqual(ent.ContentEntity().RevisionID(), ent.ContentEntity().LoadedRevisionID()))
}

// EntityRevisionsTest_testIsLatestRevision ports:
//
//	public function testIsLatestRevision(): void {
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->save();
//	  $this->assertTrue($entity->isLatestRevision());
//
//	  // Load the created entity and create a new pending revision.
//	  $pending_revision = EntityTestMulRev::load($entity->id());
//	  $pending_revision->setNewRevision(TRUE);
//	  $pending_revision->isDefaultRevision(FALSE);
//
//	  // The pending revision should still be marked as the latest one before it
//	  // is saved.
//	  $this->assertTrue($pending_revision->isLatestRevision());
//	  $pending_revision->save();
//	  $this->assertTrue($pending_revision->isLatestRevision());
//
//	  // Load the default revision and check that it is not marked as the latest
//	  // revision.
//	  $default_revision = EntityTestMulRev::load($entity->id());
//	  $this->assertFalse($default_revision->isLatestRevision());
//	}
func EntityRevisionsTest_testIsLatestRevision(t *testing.T) {
	ent := mulrev(t, nil)
	k.Save(ent)
	assert.True(t, must(ent.ContentEntity().IsLatestRevision(k.Ctx)))

	pending := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.NoError(t, pending.SetNewRevision(true))
	pending.IsDefaultRevision(false)

	assert.True(t, must(pending.IsLatestRevision(k.Ctx)))
	k.Save(pending.This())
	assert.True(t, must(pending.IsLatestRevision(k.Ctx)))

	defaultRevision := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.False(t, must(defaultRevision.IsLatestRevision(k.Ctx)))
}

// EntityRevisionsTest_testIsLatestAffectedRevisionTranslation ports:
//
//	public function testIsLatestAffectedRevisionTranslation(): void {
//	  ConfigurableLanguage::createFromLangcode('it')->save();
//
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->setName($this->randomString());
//	  $entity->save();
//	  $this->assertTrue($entity->isLatestTranslationAffectedRevision());
//
//	  // Load the created entity and create a new pending revision.
//	  $pending_revision = EntityTestMulRev::load($entity->id());
//	  $pending_revision->setName($this->randomString());
//	  $pending_revision->setNewRevision(TRUE);
//	  $pending_revision->isDefaultRevision(FALSE);
//
//	  // Check that no revision affecting Italian is available, given that no
//	  // Italian translation has been created yet.
//	  /** @var \Drupal\Core\Entity\ContentEntityStorageInterface $storage */
//	  $storage = $this->entityTypeManager->getStorage($entity->getEntityTypeId());
//	  $this->assertNull($storage->getLatestTranslationAffectedRevisionId($entity->id(), 'it'));
//	  $this->assertEquals($pending_revision->getLoadedRevisionId(), $storage->getLatestRevisionId($entity->id()));
//
//	  // The pending revision should still be marked as the latest affected one
//	  // before it is saved.
//	  $this->assertTrue($pending_revision->isLatestTranslationAffectedRevision());
//	  $pending_revision->save();
//	  $this->assertTrue($pending_revision->isLatestTranslationAffectedRevision());
//
//	  // Load the default revision and check that it is not marked as the latest
//	  // (translation-affected) revision.
//	  $default_revision = EntityTestMulRev::load($entity->id());
//	  $this->assertFalse($default_revision->isLatestRevision());
//	  $this->assertFalse($default_revision->isLatestTranslationAffectedRevision());
//
//	  // Add a translation in a new pending revision and verify that both the
//	  // English and Italian revision translations are the latest affected
//	  // revisions for their respective languages, while the English revision is
//	  // not the latest revision.
//	  /** @var \Drupal\entity_test\Entity\EntityTestMulRev $en_revision */
//	  $en_revision = clone $pending_revision;
//	  /** @var \Drupal\entity_test\Entity\EntityTestMulRev $it_revision */
//	  $it_revision = $pending_revision->addTranslation('it');
//	  $it_revision->setName($this->randomString());
//	  $it_revision->setNewRevision(TRUE);
//	  $it_revision->isDefaultRevision(FALSE);
//	  $it_revision->save();
//	  $this->assertTrue($it_revision->isLatestRevision());
//	  $this->assertTrue($it_revision->isLatestTranslationAffectedRevision());
//	  $this->assertFalse($en_revision->isLatestRevision());
//	  $this->assertTrue($en_revision->isLatestTranslationAffectedRevision());
//	}
func EntityRevisionsTest_testIsLatestAffectedRevisionTranslation(t *testing.T) {
	k.Languages.Add("it")

	ent := mulrev(t, nil)
	_, err := ent.ContentEntity().Set("name", testkit.RandomString(t, 8), true)
	assert.NoError(t, err)
	k.Save(ent)
	assert.True(t, must(ent.ContentEntity().IsLatestTranslationAffectedRevision(k.Ctx)))

	pending := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	_, err = pending.Set("name", testkit.RandomString(t, 8), true)
	assert.NoError(t, err)
	assert.NoError(t, pending.SetNewRevision(true))
	pending.IsDefaultRevision(false)

	storage := k.Storage(ent.EntityTypeID())
	itLatest, err := storage.LatestTranslationAffectedRevisionID(k.Ctx, ent.ID(), "it")
	assert.NoError(t, err)
	assert.Nil(t, itLatest)
	latest, err := storage.LatestRevisionID(k.Ctx, ent.ID())
	assert.NoError(t, err)
	assert.True(t, phparray.LooseEqual(pending.LoadedRevisionID(), latest))

	assert.True(t, must(pending.IsLatestTranslationAffectedRevision(k.Ctx)))
	k.Save(pending.This())
	assert.True(t, must(pending.IsLatestTranslationAffectedRevision(k.Ctx)))

	defaultRevision := k.Load("entity_test_mulrev", ent.ID()).ContentEntity()
	assert.False(t, must(defaultRevision.IsLatestRevision(k.Ctx)))
	assert.False(t, must(defaultRevision.IsLatestTranslationAffectedRevision(k.Ctx)))

	enRevision := entity.Clone(pending.This()).(entity.ContentEntityInterface).ContentEntity()
	itEntity, err := pending.AddTranslation("it", nil)
	assert.NoError(t, err)
	itRevision := itEntity.ContentEntity()
	_, err = itRevision.Set("name", testkit.RandomString(t, 8), true)
	assert.NoError(t, err)
	assert.NoError(t, itRevision.SetNewRevision(true))
	itRevision.IsDefaultRevision(false)
	k.Save(itRevision.This())
	assert.True(t, must(itRevision.IsLatestRevision(k.Ctx)))
	assert.True(t, must(itRevision.IsLatestTranslationAffectedRevision(k.Ctx)))
	assert.False(t, must(enRevision.IsLatestRevision(k.Ctx)))
	assert.True(t, must(enRevision.IsLatestTranslationAffectedRevision(k.Ctx)))
}

// EntityRevisionsTest_testDefaultRevisionFlag ports:
//
//	public function testDefaultRevisionFlag(): void {
//	  // Create a basic EntityTestMulRev entity and save it.
//	  $entity = EntityTestMulRev::create();
//	  $entity->save();
//	  $this->assertTrue($entity->wasDefaultRevision());
//
//	  // Create a new default revision.
//	  $entity->setNewRevision(TRUE);
//	  $entity->save();
//	  $this->assertTrue($entity->wasDefaultRevision());
//
//	  // Create a new non-default revision.
//	  $entity->setNewRevision(TRUE);
//	  $entity->isDefaultRevision(FALSE);
//	  $entity->save();
//	  $this->assertFalse($entity->wasDefaultRevision());
//
//	  // Turn the previous non-default revision into a default revision.
//	  $entity->isDefaultRevision(TRUE);
//	  $entity->save();
//	  $this->assertTrue($entity->wasDefaultRevision());
//	}
func EntityRevisionsTest_testDefaultRevisionFlag(t *testing.T) {
	e := mulrev(t, nil)
	k.Save(e)
	c := e.ContentEntity()
	assert.True(t, c.WasDefaultRevision())

	assert.NoError(t, c.SetNewRevision(true))
	k.Save(e)
	assert.True(t, c.WasDefaultRevision())

	assert.NoError(t, c.SetNewRevision(true))
	c.IsDefaultRevision(false)
	k.Save(e)
	assert.False(t, c.WasDefaultRevision())

	c.IsDefaultRevision(true)
	k.Save(e)
	assert.True(t, c.WasDefaultRevision())
}
