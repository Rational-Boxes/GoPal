<?php
// Converts Drupal's PhpTransliteration data files (core/lib/Drupal/Component/
// Transliteration/data/*.php) to the JSON files Gopal embeds: xNN.json for the generic
// tables ($base) and <langcode>.json for the overrides ($overrides[<langcode>]), each an
// object mapping a code point written "0xNN" to its replacement. Output: one JSON object
// file name => content on stdout. NULL entries are left out: lookupReplacement()'s "??"
// treats them as missing.
$dir = '/opt/drupal/web/core/lib/Drupal/Component/Transliteration/data';
$out = [];
foreach (glob("$dir/*.php") as $file) {
  $name = basename($file, '.php');
  $base = NULL;
  $overrides = [];
  include $file;
  $map = preg_match('/^x[0-9a-f]{2}$/', $name) ? $base : $overrides[$name];
  $entries = [];
  foreach ($map as $code => $replacement) {
    if ($replacement === NULL) {
      continue;
    }
    $entries[sprintf('0x%02X', $code)] = $replacement;
  }
  $out[$name . '.json'] = $entries;
}
echo json_encode($out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
