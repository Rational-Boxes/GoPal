<?php

// Prints go-implentation/component/utility/testdata/php_iconv_corpus.json: what Drupal's
// Unicode::convertToUtf8($data, $encoding) (that is, @iconv($encoding,
// 'utf-8', $data)) returns on the reference PHP for a broad set of inputs.
// Every string is hex-encoded; "result" is null where PHP returns FALSE.
//
// The corpus test knows which names ConvertToUTF8 leaves unsupported (from
// unicode_convert_tables_gen.go) and expects failure for their non-empty
// cases instead of PHP's result.
//
// Run from reference-env/:
//   docker compose cp ../scripts/reference-fixtures/php_iconv_corpus.php drupal:/tmp/php_iconv_corpus.php
//   docker compose exec -T drupal php /tmp/php_iconv_corpus.php > ../go-implentation/component/utility/testdata/php_iconv_corpus.json
//   docker compose exec -T drupal rm -v /tmp/php_iconv_corpus.php

require '/opt/drupal/vendor/autoload.php';

use Drupal\Component\Utility\Unicode;

$cases = [];
function add(string $data, string $encoding): void {
  global $cases;
  $r = Unicode::convertToUtf8($data, $encoding);
  $case = [
    'encoding' => bin2hex($encoding),
    'data' => bin2hex($data),
    'result' => $r === FALSE ? NULL : bin2hex($r),
  ];
  $cases[] = $case;
}

// Drupal's UnicodeTest::providerTestConvertToUtf8().
add("\x97", 'Windows-1252');
add("\x99", 'Windows-1252');
add("\x80", 'Windows-1252');

// Charset names: iconv_open() normalisation and PHP's limits.
foreach (['', '/', ',', '//', 'latin1', 'LATIN1', 'Latin-1', 'ISO 8859-1',
  'iso_8859-1', 'ISO-8859-1//IGNORE', 'ISO-8859-1//TRANSLIT', 'ISO-8859-1/',
  'ISO-8859-1///', '/ISO-8859-1', 'ISO-8859-1/X', 'ISO-8859-1/X/Y',
  'ISO-8859-1//X/Y', 'ISO-8859-1//x,y', 'ISO-8859-1 ', ' ISO-8859-1',
  "ISO-8859-1\t\n", "ISO-8859-1\x0b", "ISO-8859-1\xa0", "ISO-8859-1\xe9",
  "ISO-8859-1\0junk", "\0ISO-8859-1", 'I"SO-8859-1', 'ISO-8859-1,',
  'ISO-8859-1,x', 'iso-8859-1,,', 'ISO-8859-1/,/',
  'ISO-8859-1' . str_repeat(' ', 53), 'ISO-8859-1' . str_repeat(' ', 54),
  str_repeat('A', 63), str_repeat('A', 64), 'nonexistent', 'utf-8-x',
  'iso-10646/ucs2', 'iso-10646/ucs2/', 'iso-10646/ucs2//', 'iso-10646//ucs2',
  'iso-10646', 'INTERNAL', 'INTERNAL//', 'wchar_t', 'cp-1252', 'cp1252',
  'windows1252', 'win-1252', 'ISO8859-15', 'iso8859_15', 'ISO_8859-15:1998',
  'l1', 'us', 'ascii', 'US-ASCII', 'ANSI_X3.4-1968', 'koi8-r', 'KOI8R',
  'mac', 'macintosh', 'utf8', 'UTF_8', 'u t f - 8', 'utf-8:', '.utf-8'] as $name) {
  add("A\xe9", $name);
  add('A', $name);
}

// UTF-8: overlongs, surrogates, beyond U+10FFFF, 5- and 6-byte forms,
// truncated and broken sequences, BOM.
foreach (['', 'plain', "\xc3\xa9", "\xe2\x82\xac", "\xf0\x9f\x98\x80",
  "\xef\xbb\xbfa", "\xc0\x80", "\xc1\xbf", "\xc2\x80", "\xe0\x80\x80",
  "\xe0\x9f\xbf", "\xe0\xa0\x80", "\xed\x9f\xbf", "\xed\xa0\x80",
  "\xed\xbf\xbf", "\xee\x80\x80", "\xef\xbf\xbe", "\xef\xbf\xbf",
  "\xf0\x80\x80\x80", "\xf0\x8f\xbf\xbf", "\xf4\x8f\xbf\xbf",
  "\xf4\x90\x80\x80", "\xf7\xbf\xbf\xbf", "\xf8\x88\x80\x80\x80",
  "\xf8\x87\xbf\xbf\xbf", "\xfb\xbf\xbf\xbf\xbf", "\xfc\x84\x80\x80\x80\x80",
  "\xfc\x83\xbf\xbf\xbf\xbf", "\xfd\xbf\xbf\xbf\xbf\xbf", "\xfe", "\xff",
  "\x80", "\xbf", "a\xc3", "a\xe2\x82", "a\xf0\x9f\x98", "\xc3a", "\xe2\x82a",
  "\xc3\xa9\xc3", "\xc3\xc3\xa9", "a\x00b", "\xe2\x82\xac\x80"] as $data) {
  add($data, 'UTF-8');
}

// UTF-16, UCS-2 and UNICODE: BOMs, default byte order, surrogates, odd
// lengths.
foreach (['UTF-16', 'UTF-16LE', 'UTF-16BE', 'UTF16', 'UCS-2', 'UCS-2LE',
  'UCS-2BE', 'UNICODEBIG', 'UNICODELITTLE', 'UNICODE', 'CSUNICODE',
  'ISO-10646/UCS2/'] as $enc) {
  foreach (['', 'a', "a\x00", "\x00a", "\xff\xfe", "\xfe\xff", "\xff\xfea\x00",
    "\xfe\xff\x00a", "\xff\xfe\xff\xfea\x00", "\xfe\xff\xff\xfea\x00",
    "a\x00b", "a\x00b\x00", "\x3d\xd8\x00\xde", "\xd8\x3d\xde\x00",
    "\x00\xd8", "\x00\xd8a\x00", "\x00\xdca\x00", "\x00\xdc\x00\xd8",
    "\xff\xdb\xff\xdf", "\xfe\xff\xd8\x3d\xde\x00", "\xff\xfe\x3d\xd8\x00\xde",
    "\xfe\xff\xfe\xff", "\xff\xff", "\xac\x20"] as $data) {
    add($data, $enc);
  }
}

// UTF-32 and UCS-4: BOMs, range limits, partial units.
foreach (['UTF-32', 'UTF-32LE', 'UTF-32BE', 'UTF32', 'UCS-4', 'UCS-4LE',
  'UCS-4BE', 'ISO-10646', 'WCHAR_T'] as $enc) {
  foreach (['', 'a', "a\x00\x00", "a\x00\x00\x00", "\x00\x00\x00a",
    "\xff\xfe\x00\x00a\x00\x00\x00", "\x00\x00\xfe\xff\x00\x00\x00a",
    "\xff\xfe\x00\x00", "\x00\x00\xfe\xff", "\x00\xd8\x00\x00",
    "\x00\x00\xd8\x00", "\xff\xff\x10\x00", "\x00\x10\xff\xff",
    "\x00\x00\x11\x00", "\x00\x11\x00\x00", "\xff\xff\xff\x7f",
    "\x7f\xff\xff\xff", "\x00\x00\x00\x80", "\x80\x00\x00\x00",
    "\x00\x00\x00\x04", "\x04\x00\x00\x00", "a\x00\x00\x00b"] as $data) {
    add($data, $enc);
  }
}

// UTF-7 and UTF-7-IMAP.
foreach (['UTF-7', 'UTF7', 'UTF-7-IMAP'] as $enc) {
  foreach (['', 'Hi Mom -+Jjo--!', 'A+ImIDkQ.', '+AGEAYg-', '+AGEAYg',
    '+AGE', '+AGE-', '+AGE.', '+AGEA', '+AGEA-', '+AG-', '+A-', '+-', '+',
    'a+-b', '+2D3eAA-', '+2D3eAA', '+2D0-', '+2D3eAAAg-', '+3gA-', '+2D3YPQ-',
    '&AGE-', '&AGEAYg-', '&-', '&', '&AGE.', '&2D3eAA-', '&AGE,-',
    "\x80", '~', '\\', '!', "\t\r\n", '+AGE,', '+AGE/', '+////-', '+/v8-',
    '+AOk-', '&AOk-', '+AOkA6Q-x', 'abc+'] as $data) {
    add($data, $enc);
  }
}

// ASCII: bytes from 0x80 fail.
foreach (['ASCII', 'US-ASCII', 'ANSI_X3.4-1968', 'CSASCII'] as $enc) {
  add("\x00\x7f", $enc);
  add("a\x80", $enc);
  add("\xff", $enc);
}

// Long inputs, where PHP's first output buffer (input length + 32) is too
// small and it calls iconv() again.
add(str_repeat("\xe9", 300), 'ISO-8859-1');
add(str_repeat("\x00\x4e", 300), 'UTF-16BE');
add("\xff\xfe" . str_repeat("\x00\x4e", 300), 'UTF-16');
add(str_repeat("\x3d\xd8\x00\xde", 100) . "\x00\xd8", 'UTF-16LE');
add('+' . str_repeat('ThO', 200) . '-', 'UTF-7');
add(str_repeat("\x00\x00\x00\x7f\xff\xff\xff", 1) . str_repeat("\x7f\xff\xff\xff", 100), 'UCS-4');
add(str_repeat("\xe9", 300) . "\x81", 'WINDOWS-1252');

// Every name glibc lists: empty data and a short mixed string. For the first
// name of each distinct byte table (as far as single bytes show it), also
// every byte the name converts on its own, then that string with the first
// byte it rejects appended.
$names = preg_split('/[\s,]+/', shell_exec('iconv -l'), -1, PREG_SPLIT_NO_EMPTY);
$seen = [];
foreach ($names as $name) {
  $bare = rtrim($name, '/');
  $good = '';
  $bad = NULL;
  for ($b = 0; $b < 256; $b++) {
    if (Unicode::convertToUtf8(chr($b), $bare) !== FALSE) {
      $good .= chr($b);
    }
    elseif ($bad === NULL) {
      $bad = chr($b);
    }
  }
  add('', $bare);
  add("Caf\xe9 \xa4\x80", $bare);
  $signature = $good . '|' . Unicode::convertToUtf8($good, $bare);
  if (!isset($seen[$signature])) {
    $seen[$signature] = TRUE;
    add($good, $bare);
    if ($bad !== NULL) {
      add($good . $bad, $bare);
    }
  }
}

// One case per line.
echo "{\n";
echo ' "source": ' . json_encode('Drupal 11.4.14 Unicode::convertToUtf8() on PHP ' . PHP_VERSION . ', ' . ICONV_IMPL . ' ' . ICONV_VERSION . ' iconv (' . php_uname('m') . '). encoding, data and result are hex-encoded; result null means FALSE.') . ",\n";
echo " \"cases\": [\n";
foreach ($cases as $i => $case) {
  echo '  ' . json_encode($case) . ($i < count($cases) - 1 ? ',' : '') . "\n";
}
echo " ]\n}\n";
