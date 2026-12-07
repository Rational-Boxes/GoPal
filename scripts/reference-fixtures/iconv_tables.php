<?php

// Prints go-implentation/component/utility/unicode_convert_tables_gen.go: what
// PHP's iconv($name, 'utf-8', $data) does for every charset name glibc's
// `iconv -l` lists, as far as ConvertToUTF8 implements it.
//
// Every name (plus "", which glibc reads as the C locale's charset) is
// classified by running it through iconv() itself:
//
// 1. A name iconv() cannot open (iconv($name, 'utf-8', '') === FALSE) is left
//    out, so ConvertToUTF8 treats it as unknown.
// 2. A name is a single-byte charset when each byte 0x00-0xFF on its own
//    either converts or fails, every ordered pair of converting bytes
//    converts to the concatenation of the two single-byte results (no
//    composition, no shift states), a failing byte still fails when one to
//    three copies of any byte follow it (it does not start a longer
//    sequence), and a failing byte after a converting one still fails.
//    Names with identical tables share one table.
// 3. Otherwise the name gets the Unicode decoder (UTF-8, UTF-16, UTF-7, ...)
//    whose representative name below gives the same results on a set of
//    probe strings, if one does.
// 4. Everything else (Shift_JIS, EUC-*, ISO-2022-*, CP1255, ...) is listed
//    as known but unsupported.
//
// Names are written as glibc's cache stores them (the `iconv -l` spelling,
// e.g. "ISO-8859-1//" or "ISO-10646/UCS2/"); ConvertToUTF8 normalises the
// caller's name the same way iconv_open() does before looking it up.
//
// Run from reference-env/:
//   docker compose cp ../scripts/reference-fixtures/iconv_tables.php drupal:/tmp/iconv_tables.php
//   docker compose exec -T drupal php /tmp/iconv_tables.php > ../go-implentation/component/utility/unicode_convert_tables_gen.go
//   docker compose exec -T drupal rm -v /tmp/iconv_tables.php
//   (cd ../go-implentation && gofmt -w component/utility/unicode_convert_tables_gen.go)

function conv(string $name, string $data): string|false {
  return @iconv($name, 'utf-8', $data);
}

// The Unicode decoders ConvertToUTF8 implements by hand, each with the name
// whose behaviour defines it.
$unicodeKinds = [
  'iconvUTF8' => 'UTF-8//',
  'iconvUTF16' => 'UTF-16//',
  'iconvUTF16LE' => 'UTF-16LE//',
  'iconvUTF16BE' => 'UTF-16BE//',
  'iconvUTF32' => 'UTF-32//',
  'iconvUTF32LE' => 'UTF-32LE//',
  'iconvUTF32BE' => 'UTF-32BE//',
  'iconvUCS2LE' => 'UCS-2LE//',
  'iconvUCS2BE' => 'UCS-2BE//',
  'iconvUnicode' => 'UNICODE//',
  'iconvUCS4LE' => 'UCS-4LE//',
  'iconvUCS4BE' => 'UCS-4BE//',
  'iconvUTF7' => 'UTF-7//',
  'iconvUTF7IMAP' => 'UTF-7-IMAP//',
];

// Probe strings that tell the Unicode decoders apart.
$probes = [
  '', 'a', "a\x00", "\x00a", "a\x00\x00\x00", "\x00\x00\x00a",
  "\xff\xfe", "\xfe\xff", "\xff\xfea\x00", "\xfe\xff\x00a",
  "\xff\xfe\x00\x00a\x00\x00\x00", "\x00\x00\xfe\xff\x00\x00\x00a",
  "\x00\xd8\x00\xdc", "\xd8\x00\xdc\x00", "\x00\xdc", "\xdc\x00",
  "\x00\x00\x11\x00", "\x00\x11\x00\x00", "\xff\xff\xff\x7f", "\x7f\xff\xff\xff",
  "\x00\xd8\x00\x00", "\x00\x00\xd8\x00", "\xc3\xa9", "\xf4\x90\x80\x80",
  "\xf8\x88\x80\x80\x80", "\xed\xa0\x80", "+AGE-", "&AGE-", "+-", "&-", "~\\",
  "+AGE,", "&AGE,", "a+b", "\x80", "\xe9", "\t\r\n", "a\x00b",
];

function fingerprint(string $name, array $probes): string {
  $out = [];
  foreach ($probes as $p) {
    $r = conv($name, $p);
    $out[] = $r === false ? 'F' : bin2hex($r);
  }
  return implode(',', $out);
}

// Returns the 256 single-byte results (FALSE for failing bytes), or NULL if
// $name is not a single-byte charset.
function singleByteTable(string $name): ?array {
  $table = [];
  $good = [];
  for ($b = 0; $b < 256; $b++) {
    $table[$b] = conv($name, chr($b));
    if ($table[$b] !== false) {
      $good[] = $b;
    }
  }
  $in = '';
  $want = '';
  foreach ($good as $x) {
    foreach ($good as $y) {
      $in .= chr($x) . chr($y);
      $want .= $table[$x] . $table[$y];
    }
  }
  if (conv($name, $in) !== $want) {
    return NULL;
  }
  for ($b = 0; $b < 256; $b++) {
    if ($table[$b] !== false) {
      continue;
    }
    foreach ($good as $c) {
      if (conv($name, chr($c) . chr($b)) !== false) {
        return NULL;
      }
    }
    for ($c = 0; $c < 256; $c++) {
      for ($n = 1; $n <= 3; $n++) {
        if (conv($name, chr($b) . str_repeat(chr($c), $n)) !== false) {
          return NULL;
        }
      }
    }
  }
  return $table;
}

$names = preg_split('/[\s,]+/', shell_exec('iconv -l'), -1, PREG_SPLIT_NO_EMPTY);
// "" means the charset of the current locale; iconv_open() turns it into "//".
$names[] = '//';

$kindPrints = [];
foreach ($unicodeKinds as $kind => $rep) {
  $fp = fingerprint($rep, $probes);
  if (isset($kindPrints[$fp])) {
    fwrite(STDERR, "probes do not tell $kind from {$kindPrints[$fp]}\n");
    exit(1);
  }
  $kindPrints[$fp] = $kind;
}

$tables = [];
$tableIndex = [];
$entries = [];
$unsupported = [];
foreach ($names as $name) {
  if (conv($name, '') !== '') {
    fwrite(STDERR, "skipping $name: iconv() cannot open it\n");
    continue;
  }
  $table = singleByteTable($name);
  if ($table !== NULL) {
    $runes = [];
    foreach ($table as $b => $out) {
      if ($out === false) {
        $runes[] = -1;
        continue;
      }
      $cps = mb_str_split($out, 1, 'UTF-8');
      if (count($cps) !== 1) {
        fwrite(STDERR, sprintf("%s: byte %02X gives %d code points\n", $name, $b, count($cps)));
        exit(1);
      }
      $runes[] = mb_ord($cps[0], 'UTF-8');
    }
    $key = implode(',', $runes);
    if (!isset($tableIndex[$key])) {
      $tableIndex[$key] = count($tables);
      $tables[] = ['runes' => $runes, 'names' => []];
    }
    $tables[$tableIndex[$key]]['names'][] = $name;
    $entries[$name] = sprintf('{kind: iconvSingleByte, table: %d}', $tableIndex[$key]);
    continue;
  }
  $fp = fingerprint($name, $probes);
  if (isset($kindPrints[$fp])) {
    $entries[$name] = sprintf('{kind: %s}', $kindPrints[$fp]);
    continue;
  }
  $entries[$name] = '{kind: iconvUnsupported}';
  $unsupported[] = $name;
}

ksort($entries, SORT_STRING);

echo "// Code generated by scripts/reference-fixtures/iconv_tables.php; DO NOT EDIT.\n";
echo '// Source: PHP ' . PHP_VERSION . ' iconv() on ' . ICONV_IMPL . ' ' . ICONV_VERSION . ' (' . php_uname('m') . ").\n\n";
echo "package utility\n\n";
echo "// iconvCharsets maps every charset name iconv_open() accepts, normalised as\n";
echo "// glibc does, to how ConvertToUTF8 decodes it.\n";
echo "var iconvCharsets = map[string]iconvCharset{\n";
foreach ($entries as $name => $entry) {
  printf("\t%s: %s,\n", json_encode($name, JSON_UNESCAPED_SLASHES), $entry);
}
echo "}\n\n";
echo "// iconvTables are the single-byte charsets: the code point each byte\n";
echo "// decodes to, or -1 where glibc rejects the byte.\n";
echo "var iconvTables = [][256]int32{\n";
foreach ($tables as $i => $t) {
  $label = implode(', ', array_slice($t['names'], 0, 4)) . (count($t['names']) > 4 ? ', ...' : '');
  printf("\t// %d: %s\n\t{\n", $i, $label);
  foreach (array_chunk($t['runes'], 8) as $row) {
    echo "\t\t" . implode(', ', array_map(fn($r) => $r < 0 ? '-1' : sprintf('0x%04X', $r), $row)) . ",\n";
  }
  echo "\t},\n";
}
echo "}\n";

$single = count(array_filter($entries, fn($e) => str_contains($e, 'iconvSingleByte')));
fwrite(STDERR, sprintf("%d names: %d single-byte (%d tables), %d Unicode, %d unsupported\n",
  count($entries), $single, count($tables), count($entries) - $single - count($unsupported), count($unsupported)));
fwrite(STDERR, 'unsupported: ' . implode(' ', $unsupported) . "\n");
