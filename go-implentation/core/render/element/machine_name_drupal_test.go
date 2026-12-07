// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/MachineNameTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// csrfTokenProphecy is the prophesized CsrfTokenGenerator: get('[^a-z0-9_]+') returns
// 'tis-a-fine-token'; other arguments return NULL, as an unmatched Prophecy promise
// fails.
type csrfTokenProphecy struct{ t *testing.T }

func (c csrfTokenProphecy) Get(ctx context.Context, value string) string {
	if value != "[^a-z0-9_]+" {
		c.t.Errorf("unexpected csrf_token->get(%q)", value)
		return ""
	}
	return "tis-a-fine-token"
}

// MachineNameTest_testValueCallback ports:
//
//	#[DataProvider('providerTestValueCallback')]
//	public function testValueCallback($expected, $input): void {
//	  $element = [];
//	  $form_state = $this->prophesize(FormStateInterface::class)->reveal();
//	  $this->assertSame($expected, MachineName::valueCallback($element, $input, $form_state));
//	}
func MachineNameTest_testValueCallback(t *testing.T, a testkit.Args) {
	el := phparray.New()
	// adapt: the prophesized FormStateInterface is a new form state, which the callback
	// does not use.
	got, err := element.MachineNameValueCallback(context.Background(), el, testkit.Array(a.Get(1, nil)), form.NewState())
	assert.NoError(t, err)
	assert.Same(t, testkit.Array(a.Get(0, nil)), got)
}

// MachineNameTest_testProcessMachineName ports:
//
//	public function testProcessMachineName(): void {
//	  $form_state = new FormState();
//
//	  $element = [
//	    '#id' => 'test',
//	    '#field_suffix' => 'test_suffix',
//	    '#field_prefix' => 'test_prefix',
//	    '#machine_name' => [
//	      'source' => [
//	        'test_source',
//	      ],
//	      'maxlength' => 32,
//	      'additional_property' => TRUE,
//	      '#additional_property_with_hash' => TRUE,
//	    ],
//	    // The process function requires these to be set. During regular form
//	    // building they are always set.
//	    '#name' => 'test_machine_name',
//	    '#default_value' => NULL,
//	  ];
//
//	  $complete_form = [
//	    'test_source' => [
//	      '#type' => 'textfield',
//	      '#id' => 'source',
//	    ],
//	    'test_machine_name' => $element,
//	  ];
//
//	  $form_state->setCompleteForm($complete_form);
//
//	  $language = $this->prophesize(LanguageInterface::class);
//	  $language->getId()->willReturn('xx-lolspeak');
//
//	  $language_manager = $this->prophesize(LanguageManagerInterface::class);
//	  $language_manager->getCurrentLanguage()->willReturn($language);
//
//	  $csrf_token = $this->prophesize(CsrfTokenGenerator::class);
//	  $csrf_token->get('[^a-z0-9_]+')->willReturn('tis-a-fine-token');
//
//	  $moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//
//	  $container = $this->prophesize(ContainerInterface::class);
//	  $container->get('language_manager')->willReturn($language_manager->reveal());
//	  $container->get('csrf_token')->willReturn($csrf_token->reveal());
//	  $container->get('module_handler')->willReturn($moduleHandler->reveal());
//	  \Drupal::setContainer($container->reveal());
//
//	  $element = MachineName::processMachineName($element, $form_state, $complete_form);
//	  $settings = $element['#attached']['drupalSettings']['machineName']['#source'];
//
//	  $allowed_options = [
//	    'replace_pattern',
//	    'replace',
//	    'maxlength',
//	    'target',
//	    'label',
//	    'field_prefix',
//	    'field_suffix',
//	    'suffix',
//	    'replace_token',
//	  ];
//	  $this->assertEmpty(array_diff_key($settings, array_flip($allowed_options)));
//	  foreach ($allowed_options as $key) {
//	    $this->assertArrayHasKey($key, $settings);
//	  }
//	}
func MachineNameTest_testProcessMachineName(t *testing.T) {
	formState := form.NewState()

	el := phparray.Of(
		"#id", "test",
		"#field_suffix", "test_suffix",
		"#field_prefix", "test_prefix",
		"#machine_name", phparray.Of(
			"source", phparray.List("test_source"),
			"maxlength", int64(32),
			"additional_property", true,
			"#additional_property_with_hash", true,
		),
		// The process function requires these to be set. During regular form
		// building they are always set.
		"#name", "test_machine_name",
		"#default_value", nil,
	)

	completeForm := phparray.Of(
		"test_source", phparray.Of(
			"#type", "textfield",
			"#id", "source",
		),
		"test_machine_name", el.Copy(),
	)

	formState.SetCompleteForm(completeForm)

	// adapt: the container's language_manager, csrf_token and module_handler services are
	// the MachineName fields; the module handler prophecy has no alter implementations.
	machineName := &element.MachineName{
		CurrentLangcode: func(ctx context.Context) string { return "xx-lolspeak" },
		CSRF:            csrfTokenProphecy{t: t},
	}

	el, err := machineName.ProcessMachineName(context.Background(), el, formState, completeForm)
	if !assert.NoError(t, err) {
		return
	}
	attached, _ := el.Value("#attached").(*phparray.Array)
	if !assert.True(t, attached != nil, "#attached is set") {
		return
	}
	drupalSettings, _ := attached.Value("drupalSettings").(*phparray.Array)
	machineNameSettings, _ := drupalSettings.Value("machineName").(*phparray.Array)
	settings, _ := machineNameSettings.Value("#source").(*phparray.Array)
	if !assert.True(t, settings != nil, "drupalSettings.machineName.#source is set") {
		return
	}

	allowedOptions := []string{
		"replace_pattern",
		"replace",
		"maxlength",
		"target",
		"label",
		"field_prefix",
		"field_suffix",
		"suffix",
		"replace_token",
	}
	allowed := map[any]bool{}
	for _, key := range allowedOptions {
		allowed[key] = true
	}
	// assertEmpty(array_diff_key($settings, array_flip($allowed_options))).
	var extra []any
	for _, key := range settings.Keys() {
		if !allowed[key] {
			extra = append(extra, key)
		}
	}
	assert.Equal(t, []any(nil), extra)
	for _, key := range allowedOptions {
		assert.True(t, settings.Has(key), "settings has key "+key)
	}
}
