<?php
// Pins Drupal\Component\Gettext behaviour for the Go port's corpus test.
require '/opt/drupal/vendor/autoload.php';
error_reporting(E_ALL & ~E_DEPRECATED & ~E_WARNING);

use Drupal\Component\Gettext\PoHeader;
use Drupal\Component\Gettext\PoItem;
use Drupal\Component\Gettext\PoStreamReader;

$out = ['format' => [], 'plurals' => [], 'read' => []];

// PoItem::__toString() for singular and plural items.
$strings = [
  '',
  'Simple',
  "Line one\nLine two\n",
  'Quote " and backslash \\ and tab	end',
  "Bell\x07 nul\x00 esc\x1b del\x7f",
  str_repeat('word ', 30),
  str_repeat('a', 100) . ' ' . str_repeat('b', 10),
  'Short words then a verylongwordthatexceedsseventycharacterswithoutanyspacesatallinsideitreally end',
  "Literal \\n backslash-n",
  "Trailing space at seventy ......................................... x y z",
  "Multi\nline\n\nwith empty line and a fairly long tail that will need wrapping because it is long",
  'éáíó 中文 ' . str_repeat('ü', 40),
];
foreach ($strings as $s) {
  $item = new PoItem();
  $item->setSource($s);
  $item->setTranslation(strrev($s));
  $item->setContext($s === 'Simple' ? 'ctx "x"' : '');
  $out['format'][] = ['source' => $s, 'translation' => strrev($s), 'context' => $s === 'Simple' ? 'ctx "x"' : '', 'plural' => FALSE, 'out' => (string) $item];
}
$item = new PoItem();
$item->setSource(['One item', '@count items']);
$item->setTranslation(['Un', '@count', 'Beaucoup @count']);
$item->setPlural(TRUE);
$out['format'][] = ['source' => ['One item', '@count items'], 'translation' => ['Un', '@count', 'Beaucoup @count'], 'context' => '', 'plural' => TRUE, 'out' => (string) $item];

// PoHeader::parsePluralForms().
$formulas = [
  'nplurals=1; plural=0;',
  'nplurals=2; plural=(n != 1);',
  'nplurals=2; plural=n>1;',
  'nplurals=0; plural=0;',
  'nplurals=abc; plural=n;',
  'nplurals=2;',
  'plural=n;',
  'nplurals=2; plural=n',
  'nplurals=3; plural=n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2;',
  'nplurals=6; plural=n==0 ? 0 : n==1 ? 1 : n==2 ? 2 : n%100>=3 && n%100<=10 ? 3 : n%100>=11 ? 4 : 5;',
  'nplurals=2; plural=n/2;',
  'nplurals=3; plural=(n*3+1)/2%3;',
  'nplurals=2; plural=n-5>0;',
  'nplurals=2; plural=((n>1);',
  'nplurals=2; plural=n>>1;',
  'nplurals=4; plural=(n%100==1 ? 0 : n%100==2 ? 1 : n%100==3 || n%100==4 ? 2 : 3);',
  'nplurals=2; plural=!n;',
];
foreach ($formulas as $f) {
  $h = new PoHeader();
  try {
    $r = $h->parsePluralForms($f);
    if ($r === FALSE) {
      $out['plurals'][] = ['formula' => $f, 'result' => FALSE];
    }
    else {
      $forms = $r[1];
      $default = $forms['default'];
      unset($forms['default']);
      $out['plurals'][] = ['formula' => $f, 'nplurals' => $r[0], 'forms' => (object) $forms, 'default' => $default];
    }
  }
  catch (\Throwable $e) {
    $out['plurals'][] = ['formula' => $f, 'error' => $e->getMessage()];
  }
}

// PoStreamReader over sample files.
$files = [
  'basic' => "# Header comment\nmsgid \"\"\nmsgstr \"\"\n\"Project-Id-Version: x\\n\"\n\"Plural-Forms: nplurals=3; plural=n%10==1 ? 0 : 1;\\n\"\n\n#: file.php:1\n#, fuzzy\nmsgid \"Hello\"\nmsgstr \"Bonjour\"\n\nmsgctxt \"Long month name\"\nmsgid \"May\"\nmsgstr \"Mai\"\n\n# a\nmsgid \"One\"\nmsgid_plural \"Many\"\nmsgstr[1] \"Plusieurs\"\nmsgstr[0] \"Un\"\n\nmsgid \"\"\n\"Multi \"\n\"line\\n\"\nmsgstr \"\"\n\"Multi \\\"x\\\" \"\n'single \\n quoted'\n",
  'bom' => "\xEF\xBB\xBFmsgid \"\"\nmsgstr \"Plural-Forms: nplurals=2; plural=(n > 1);\\n\"\n\nmsgid \"a\\tb\\101\\x41\\q\"\nmsgstr \"ok\"",
  'errors' => "msgid \"\"\nmsgstr \"\"\n\nmsgid \"x\"\nmsgid \"y\"\nmsgstr \"z\"\n\nmsgstr \"orphan\"\n\nmsgid \"q\"\nmsgstr unquoted\n\nmsgid \"r\"\nmsgstr \"s\"\n\"t\nmsgid \"end\"\nmsgstr \"\"\n",
  'eof_in_msgid' => "msgid \"\"\nmsgstr \"\"\n\nmsgid \"dangling\"",
  'empty' => '',
  'comments' => "msgid \"\"\nmsgstr \"\"\n\n#" . str_repeat('c', 60) . "\n#" . str_repeat('d', 60) . "\n#" . str_repeat('e', 60) . "\n#f\nmsgid \"k\"\nmsgstr \"v\"\n",
];
foreach ($files as $name => $content) {
  $path = tempnam(sys_get_temp_dir(), 'po');
  file_put_contents($path, $content);
  $reader = new PoStreamReader();
  $reader->setURI($path);
  $reader->setLangcode('fr');
  try { $reader->open(); } catch (\Throwable $e) { $out["read"][] = ["name" => $name, "content" => $content, "open_exception" => get_class($e)]; unlink($path); continue; }
  $items = [];
  $exception = NULL;
  try {
  while ($item = $reader->readItem()) {
    $items[] = [
      'context' => $item->getContext(),
      'source' => $item->getSource(),
      'translation' => $item->getTranslation(),
      'plural' => (bool) $item->isPlural(),
      'comment' => $item->getComment(),
      'langcode' => $item->getLangcode(),
    ];
  }
  }
  catch (\Throwable $e) {
    $exception = get_class($e);
  }
  $errors = (new \ReflectionProperty($reader, 'errors'))->getValue($reader) ?? [];
  $header = $reader->getHeader();
  $out['read'][] = [
    'name' => $name,
    'content' => $content,
    'plural_forms' => $header ? $header->getPluralForms() : NULL,
    'items' => $items,
    'exception' => $exception,
    'errors' => array_map(fn($e) => str_replace($path, 'URI', (string) $e), $errors),
  ];
  $reader->close();
  unlink($path);
}

echo json_encode($out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE), "\n";
