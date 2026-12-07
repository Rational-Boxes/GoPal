<?php
// Runs CssOptimizer::optimize() on each CSS input of inputs.json. Each input is saved as
// corpus/<n>/style.css next to a corpus/<n>/sub/inc.css that the inputs may @import.
require '/opt/drupal/vendor/autoload.php';

use Drupal\Core\Asset\CssOptimizer;
use Drupal\Core\File\FileUrlGeneratorInterface;

class PrefixUrlGenerator implements FileUrlGeneratorInterface {
  public function generateString(string $uri): string { return 'generated-relative-url:' . $uri; }
  public function generateAbsoluteString(string $uri): string { return $uri; }
  public function generate(string $uri): \Drupal\Core\Url { throw new \Exception(); }
  public function transformRelative(string $file_url, bool $root_relative = TRUE): string { return $file_url; }
}

chdir('/tmp/csscorpus');
$inputs = json_decode(file_get_contents('inputs.json'), TRUE);
$results = [];
foreach ($inputs as $n => $css) {
  @mkdir("corpus/$n/sub", 0777, TRUE);
  file_put_contents("corpus/$n/style.css", $css);
  file_put_contents("corpus/$n/sub/inc.css", "i { background : url(i.png) }\n");
  $optimizer = new CssOptimizer(new PrefixUrlGenerator());
  $results[] = [
    'input' => $css,
    'output' => $optimizer->optimize([
      'type' => 'file',
      'preprocess' => TRUE,
      'media' => 'all',
      'data' => "corpus/$n/style.css",
    ]),
  ];
}
echo json_encode($results, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
