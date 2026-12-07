// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityRepositoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// erFixture holds EntityRepositoryTest's properties.
type erFixture struct {
	entityTypeManager *fbManager
	languageManager   *erLanguageManager
	entityRepository  *entity.EntityRepository
}

var er *erFixture

// erLanguageManager is the prophecy of LanguageManagerInterface.
type erLanguageManager struct {
	current       *language.Language
	currentCalls  int
	currentTypes  []string
	fallbackCalls int
}

func (l *erLanguageManager) Language(string) *language.Language { return nil }
func (l *erLanguageManager) CurrentLanguage(typ string) *language.Language {
	l.currentCalls++
	l.currentTypes = append(l.currentTypes, typ)
	return l.current
}
func (l *erLanguageManager) DefaultLanguage() *language.Language { return l.current }
func (l *erLanguageManager) IsMultilingual() bool                { return true }

// FallbackCandidates is the prophecy's will() callback: the context's langcode, if any.
func (l *erLanguageManager) FallbackCandidates(context *phparray.Array) *phparray.Array {
	l.fallbackCalls++
	candidates := phparray.New()
	if lc := context.Value("langcode"); phparray.ToBool(lc) {
		candidates.Set(lc, lc)
	}
	return candidates
}

// erEntity is the prophecy of ContentEntityInterface.
type erEntity struct {
	entity.Base
	untranslated         entity.EntityInterface
	language             *language.Language
	translations         map[string]entity.EntityInterface
	translationLanguages []*language.Language
	addedContexts        [][]string
}

func newErEntity() *erEntity {
	e := &erEntity{}
	e.Init(e, nil, nil, "entity_test", nil)
	return e
}

func (e *erEntity) Language() *language.Language { return e.language }
func (e *erEntity) TranslationLanguages(bool) []*language.Language {
	return e.translationLanguages
}
func (e *erEntity) HasTranslation(langcode string) bool {
	return e.translations[langcode] != nil
}
func (e *erEntity) Translation(langcode string) (entity.EntityInterface, error) {
	return e.translations[langcode], nil
}
func (e *erEntity) Untranslated() entity.EntityInterface { return e.untranslated }
func (e *erEntity) AddCacheContexts(contexts []string) *cache.CacheableMetadata {
	e.addedContexts = append(e.addedContexts, contexts)
	return &e.CacheableMetadata
}

// EntityRepositoryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeManager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $this->languageManager = $this->prophesize(LanguageManagerInterface::class);
//	  $this->contextRepository = $this->prophesize(ContextRepositoryInterface::class);
//
//	  $this->entityRepository = new EntityRepository($this->entityTypeManager->reveal(), $this->languageManager->reveal(), $this->contextRepository->reveal());
//	}
func EntityRepositoryTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	er = &erFixture{
		entityTypeManager: &fbManager{definitions: map[string]entity.EntityTypeInterface{}},
		languageManager:   &erLanguageManager{},
	}
	er.entityRepository = entity.NewEntityRepository(er.entityTypeManager, er.languageManager, nil)
}

// EntityRepositoryTest_testGetTranslationFromContext ports:
//
//	public function testGetTranslationFromContext(): void {
//	  $language = new Language(['id' => 'en']);
//	  $this->languageManager->getCurrentLanguage(LanguageInterface::TYPE_CONTENT)
//	    ->willReturn($language)
//	    ->shouldBeCalledTimes(1);
//	  $this->languageManager->getFallbackCandidates(Argument::type('array'))
//	    ->will(function ($args) {
//	      $context = $args[0];
//	      $candidates = [];
//	      if (!empty($context['langcode'])) {
//	        $candidates[$context['langcode']] = $context['langcode'];
//	      }
//	      return $candidates;
//	    })
//	    ->shouldBeCalledTimes(1);
//
//	  $translated_entity = $this->prophesize(ContentEntityInterface::class);
//
//	  $entity = $this->prophesize(ContentEntityInterface::class);
//	  $entity->getUntranslated()->willReturn($entity);
//	  $entity->language()->willReturn($language);
//	  $entity->hasTranslation(LanguageInterface::LANGCODE_DEFAULT)->willReturn(FALSE);
//	  $entity->hasTranslation('custom_langcode')->willReturn(TRUE);
//	  $entity->getTranslation('custom_langcode')->willReturn($translated_entity->reveal());
//	  $entity->getTranslationLanguages()->willReturn([
//	    new Language(['id' => 'en']),
//	    new Language(['id' => 'custom_langcode']),
//	  ]);
//	  $entity->addCacheContexts(['languages:language_content'])->shouldBeCalled();
//
//	  $this->assertSame($entity->reveal(), $this->entityRepository->getTranslationFromContext($entity->reveal()));
//	  $this->assertSame($translated_entity->reveal(), $this->entityRepository->getTranslationFromContext($entity->reveal(), 'custom_langcode'));
//	}
func EntityRepositoryTest_testGetTranslationFromContext(t *testing.T) {
	lang := language.New(language.Values{ID: "en"})
	er.languageManager.current = lang
	translatedEntity := newErEntity()
	e := newErEntity()
	e.untranslated = e
	e.language = lang
	e.translations = map[string]entity.EntityInterface{
		language.LangcodeDefault: nil,
		"custom_langcode":        translatedEntity,
	}
	e.translationLanguages = []*language.Language{language.New(language.Values{ID: "en"}), language.New(language.Values{ID: "custom_langcode"})}

	got, err := er.entityRepository.TranslationFromContext(e, "", nil)
	assert.NoError(t, err)
	assert.True(t, got == entity.EntityInterface(e), "assertSame($entity, getTranslationFromContext($entity))")
	got, err = er.entityRepository.TranslationFromContext(e, "custom_langcode", nil)
	assert.NoError(t, err)
	assert.True(t, got == entity.EntityInterface(translatedEntity), "assertSame($translated_entity, getTranslationFromContext($entity, 'custom_langcode'))")

	assert.Equal(t, 1, er.languageManager.currentCalls, "getCurrentLanguage(TYPE_CONTENT) expected once")
	assert.Equal(t, []string{language.TypeContent}, er.languageManager.currentTypes)
	assert.Equal(t, 1, er.languageManager.fallbackCalls, "getFallbackCandidates() expected once")
	assert.Equal(t, [][]string{{"languages:language_content"}}, e.addedContexts, "addCacheContexts() expected")
}
