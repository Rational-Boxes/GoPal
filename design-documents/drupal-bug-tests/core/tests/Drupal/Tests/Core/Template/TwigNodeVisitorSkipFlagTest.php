<?php

declare(strict_types=1);

namespace Drupal\Tests\Core\Template;

use Drupal\Core\Datetime\DateFormatterInterface;
use Drupal\Core\File\FileUrlGeneratorInterface;
use Drupal\Core\Render\RendererInterface;
use Drupal\Core\Routing\UrlGeneratorInterface;
use Drupal\Core\Template\TwigExtension;
use Drupal\Core\Theme\ThemeManagerInterface;
use Drupal\Tests\UnitTestCase;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Group;
use Twig\Environment;
use Twig\Loader\ArrayLoader;
use Twig\Source;

/**
 * Tests that an escape filter only exempts its own print from render_var().
 *
 * TwigNodeVisitor wraps every print in render_var(), except a print whose
 * expression ends in an escape filter. It notes such a filter in a flag on the
 * visitor and clears the flag at the next print. An escape filter outside a
 * print (in a set, an if, a for) sets the flag too, so the next print is not
 * wrapped, in the same template or in the next one compiled.
 */
#[Group('Template')]
class TwigNodeVisitorSkipFlagTest extends UnitTestCase {

  /**
   * A Twig environment with Drupal's extension.
   */
  protected Environment $twig;

  /**
   * The environment's loader.
   */
  protected ArrayLoader $loader;

  /**
   * {@inheritdoc}
   */
  protected function setUp(): void {
    parent::setUp();
    $extension = new TwigExtension(
      $this->createMock(RendererInterface::class),
      $this->createMock(UrlGeneratorInterface::class),
      $this->createMock(ThemeManagerInterface::class),
      $this->createMock(DateFormatterInterface::class),
      $this->createMock(FileUrlGeneratorInterface::class),
    );
    $this->loader = new ArrayLoader();
    $this->twig = new Environment($this->loader, [
      'autoescape' => 'html',
      'cache' => FALSE,
      'optimizations' => 0,
    ]);
    $this->twig->addExtension($extension);
  }

  /**
   * Compiles templates in order and returns the PHP source of the last one.
   */
  protected function compileLast(string ...$templates): string {
    $source = '';
    foreach ($templates as $i => $template) {
      $this->loader->setTemplate('template_' . $i, $template);
      $source = $this->twig->compileSource(new Source($template, 'template_' . $i));
    }
    return $source;
  }

  /**
   * Provides templates whose last print, {{ arr|raw }}, must use render_var().
   */
  public static function providerTemplates(): array {
    return [
      // Controls: these pass.
      'print alone' => [['{{ arr|raw }}']],
      'after a printed escape filter' => [['{{ text|e }}{{ arr|raw }}']],
      // The bug.
      'after an escape filter in a set' => [['{% set a = text|e %}{{ arr|raw }}']],
      'after an escape filter in an if' => [['{% if text|e %}{% endif %}{{ arr|raw }}']],
      'after an escape filter in a for' => [['{% for t in [text|e] %}{% endfor %}{{ arr|raw }}']],
      'in the next template compiled' => [['{% set a = text|e %}', '{{ arr|raw }}']],
    ];
  }

  /**
   * Tests that the print is wrapped in render_var().
   */
  #[DataProvider('providerTemplates')]
  public function testPrintIsWrapped(array $templates): void {
    $source = $this->compileLast(...$templates);
    $this->assertStringContainsString('->renderVar(', $source, 'The print of arr|raw is not wrapped in render_var().');
  }

}
