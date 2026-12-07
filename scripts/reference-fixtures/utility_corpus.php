<?php
// Records what Drupal's Utility component returns on tricky input, for
// go-implentation/component/utility/testdata/php_utility_corpus.json (replayed by
// php_utility_corpus_test.go).
//
// Run from reference-env/:
//   docker compose exec -T drupal php < ../scripts/reference-fixtures/utility_corpus.php > ../go-implentation/component/utility/testdata/php_utility_corpus.json
//
// Every case is {"fn": name, "args": [...], "out": value}. Strings, in arguments and in
// results (array keys and values too), are written as {"hex": "..."} so that invalid UTF-8
// survives; other values are plain JSON. A thrown exception is {"throws": class}.

require '/opt/drupal/vendor/autoload.php';

use Drupal\Component\Utility\Bytes;
use Drupal\Component\Utility\Color;
use Drupal\Component\Utility\Html;
use Drupal\Component\Utility\Image;
use Drupal\Component\Utility\Number;
use Drupal\Component\Utility\Unicode;
use Drupal\Component\Utility\UrlHelper;
use Drupal\Component\Utility\UserAgent;
use Drupal\Component\Utility\Xss;

error_reporting(0);

function enc($value) {
  if (is_string($value)) {
    return ['hex' => bin2hex($value)];
  }
  if (is_array($value)) {
    $out = [];
    foreach ($value as $k => $v) {
      $out[] = [enc($k), enc($v)];
    }
    return ['array' => $out];
  }
  return $value;
}

$cases = [];
function record(string $fn, array $args, callable $call) {
  global $cases;
  try {
    $out = enc($call(...$args));
  }
  catch (\Throwable $e) {
    $out = ['throws' => get_class($e)];
  }
  $cases[] = ['fn' => $fn, 'args' => array_map('enc', $args), 'out' => $out];
}

// Xss::filter() and filterAdmin(): fixed inputs, then seeded random combinations of fragments.
$xss = [
  '<a href="javascript:alert(1)">x</a>',
  "<a href='JaVaScRiPt:alert(1)'>x</a>",
  '<a href=javascript:alert(1)>x</a>',
  "<a\nhref\n=\n\"http://example.com\"\n>x</a>",
  "<a\fhref=\"x\"\vtitle='y'>x</a>",
  "<a href=\"java\0script:x\">x</a>",
  '<a href="&#106;avascript:x">x</a>',
  '<a href="&#x6A;avascript:x">x</a>',
  '<a href="&#0000106;avascript:x">x</a>',
  '<a href="jav&#x09;ascript:x">x</a>',
  '<a href="java&Tab;script:x">x</a>',
  '<a href="java&#10;script:x">x</a>',
  '<a href="/foo:bar">x</a>',
  '<a href="?a:b">x</a>',
  '<a href="mailto:a@b">x</a>',
  '<a href="HTTPS://x">x</a>',
  '<a href="data:text/html,x">x</a>',
  '<a title="javascript:x" class="b:c" data-x="vbscript:x">x</a>',
  '<a style="x" onclick="y" srcdoc="z" hx-get="/a" data-hx-on="b" -x="1">x</a>',
  '<a x="1" class="c" id="d">x</a>',
  '<a href="x" href="y">x</a>',
  '<a selected disabled>x</a>',
  '<a selected="">x</a>',
  '<a b"c d=\'e\'>x</a>',
  '<a "x" \'y\' z>x</a>',
  '<a href="x"title="y">x</a>',
  '<a href=\'x\'title=\'y\'>x</a>',
  '<a href="x>y">z</a>',
  '<a href="unterminated>x</a>',
  "<a href='unterminated>x</a>",
  '<img src="x" onerror="y" />',
  '<img/src="x"/>',
  '<img src=x/>',
  '<IMG SRC="x">',
  '<A HREF="x">y</A>',
  '</a >',
  '</ a>',
  '< a>',
  '<<a>>',
  '<a<b>',
  'a < b > c',
  '<',
  '>',
  '<!-- comment -->',
  "<!-- multi\nline -->",
  '<!---->',
  '<!-->',
  '<!--a-->b-->',
  '<!',
  '<!DOCTYPE html>',
  '<?php echo 1; ?>',
  '<?xml:namespace ns="x">',
  '<script>alert(1)</script>',
  '<scr<script>ipt>',
  '<style>a{}</style>',
  '&{alert(1)};',
  '& {x}',
  "&\n{x",
  '&amp; &lt; &#39; &#x27; &#X27; &#x7; &foo; &#; &#x; &1a; &a1; & ; &',
  '&#x0000041; &#x00041;',
  '<a href="x"/>',
  '<a href="x" / >',
  '<a href="x"//>',
  "<a href=\"x\" /\n>",
  '<a/>',
  '<em>ok</em><strong>ok</strong><blockquote cite="http://x">q</blockquote>',
  '<ul><li>1</li></ul><dl><dt>a</dt><dd>b</dd></dl>',
  '<p>not allowed</p>',
  '<a href="ftp://x">x</a>',
  '<a href=" javascript:x">x</a>',
  '<a href="javascript :x">x</a>',
  '<a href="java script:x">x</a>',
  '<a href=":x">x</a>',
  '<a href="javascript:javascript:x">x</a>',
  '<a ' . str_repeat('z', 97) . '="x" b="y">x</a>',
  '<a ' . str_repeat('z', 96) . '="x">x</a>',
  "\xc3\xa9<a>\xe2\x82\xac</a>",
  "invalid \xff utf8",
  '',
];
mt_srand(20261206);
$fragments = ['<', '>', 'a', 'img', 'em', ' ', "\n", "\t", "\f", "\v", '"', "'", '=', '/', 'href', 'src', 'title', 'class', 'javascript:', 'http:', ':', '&', '#', ';', '&#106;', '&amp;', '&{', '}', '!--', '-->', 'on', 'style', 'data-', 'x', 'A', 'HREF', "\0", "\xc3\xa9", '?', '-', '_'];
for ($i = 0; $i < 400; $i++) {
  $s = '';
  $n = mt_rand(1, 14);
  for ($j = 0; $j < $n; $j++) {
    $s .= $fragments[mt_rand(0, count($fragments) - 1)];
  }
  $xss[] = $s;
}
foreach ($xss as $s) {
  record('Xss::filter', [$s], fn($s) => Xss::filter($s));
  record('Xss::filter tags', [$s], fn($s) => Xss::filter($s, ['a', 'img', 'span', 'p', 'b']));
  record('Xss::filterAdmin', [$s], fn($s) => Xss::filterAdmin($s));
}

// Html::normalize() attribute order on formatting elements. (Misnested markup is left out:
// masterminds/html5 and x/net/html repair it differently.)
foreach ([
  '<a x="1" class="c">t</a>',
  '<b z="1" a="2" m="3">t</b>',
  '<a y="1" x="2">a</a><a x="2" y="1">b</a>',
  '<i c d e>t</i>',
  '<span z="1" a="2">t</span>',
  '<p><b y="1" x="2">t</b></p><b x="2" y="1">u</b><b y="1" x="2">v</b>',
] as $s) {
  record('Html::normalize', [$s], fn($s) => Html::normalize($s));
}

// Unicode.
$texts = [
  '', 'a', 'A', 'hello world', 'ßtraße', 'ŉ', 'ǅungla', 'ǆ', 'İstanbul', 'ΣΑΣ', 'σ', 'ﬀoo', 'ﬁ',
  'ǰ', 'ΐ', 'ᾳ', 'ᾼ', 'ა', 'Ა', 'ꭰ', 'Ꭰ', 'ǈ', 'ẞ', 'µ', 'ÿ', 'Ÿ', 'ı', 'K', 'Å', 'ꞵ', '𐐨', '𐐀', '𞤢',
  'hello-world foo_bar', "tab\tsep", "new\nline", 'x.y,z', '¿qué?', '«élan»', 'a—b', "a\u{3000}b",
  "\xff", "a\xffb", "\xe3\x81", "\xc3\xa9\xff", "\xed\xa0\x80x", "\xf4\x90\x80\x80y", "\xf0\x9f\x98", "\xc0\xafz",
  "\xe0\x80\x80", "\xe0\xa0", "\xf0\x80\x80\x80", "\x80\x80", "é\xe3\x81é",
  '以呂波耳・ほへとち。リヌルヲ。', 'Help! Help! Help!', 'Stop. Hammertime.', '12345 7890', '...', 'a...b...',
];
foreach ($texts as $s) {
  record('Unicode::ucfirst', [$s], fn($s) => Unicode::ucfirst($s));
  record('Unicode::lcfirst', [$s], fn($s) => Unicode::lcfirst($s));
  record('Unicode::ucwords', [$s], fn($s) => Unicode::ucwords($s));
  record('Unicode::strcasecmp', [$s, 'HELLO'], fn($a, $b) => Unicode::strcasecmp($a, $b));
  foreach ([-1, 0, 1, 2, 3, 5, 10] as $len) {
    record('Unicode::truncateBytes', [$s, $len], fn($s, $l) => Unicode::truncateBytes($s, $l));
  }
  foreach ([[0, FALSE, FALSE, 1], [1, FALSE, TRUE, 1], [2, TRUE, TRUE, 1], [3, TRUE, FALSE, 1], [5, TRUE, TRUE, 1], [5, TRUE, TRUE, 3], [8, TRUE, TRUE, 0], [12, TRUE, TRUE, 5], [12, FALSE, TRUE, 1], [-3, TRUE, TRUE, -2]] as [$max, $wordsafe, $ellipsis, $min]) {
    record('Unicode::truncate', [$s, $max, $wordsafe, $ellipsis, $min], fn($s, $m, $w, $e, $n) => Unicode::truncate($s, $m, $w, $e, $n));
  }
}
foreach (["\xEF\xBB\xBFx", "\xFE\xFFx", "\xFF\xFE\x00\x00x", "\x00\x00\xFE\xFFx", "+/v8-x", "+/v9", "+/v+", "+/v/", "+/vx", 'plain', ''] as $s) {
  record('Unicode::encodingFromBOM', [$s], fn($s) => Unicode::encodingFromBOM($s));
}

// UrlHelper.
$urls = [
  'http://example.com/path?a=1&b[]=2&b[]=3&c[d]=4#frag',
  'http://', 'https://example.com', 'http://example.com?x.y=1&a b=2&c[d.e]=3',
  'node/1?destination=a/b&x', 'node/1#top', '?a=1', '#x', '', 'foo/bar:1', 'a?b?c#d#e',
  'x?q=a+b%20c%00d&%5B=1&a[=2&a]b[=3&=4&&k', 'x?a[]=1&a[5]=2&a[]=3&a=4', 'x?a[b][c]=1&a[b]=2',
  'x?' . 'a' . str_repeat('[x]', 64) . '=1', 'x?' . 'a' . str_repeat('[x]', 65) . '=1',
  'path?x#frag?y://z', 'path?y=http://x', 'http://a?b#c://d', '//example.com/x', 'mailto:a@b?subject=x',
  "x?a=1\0b=2&c=3", 'x?a%00b=1&%20c=2', 'x?0=a&00=b&-1=c&1.5=d',
];
foreach ($urls as $s) {
  record('UrlHelper::parse', [$s], fn($s) => UrlHelper::parse($s));
}
$paths = [
  'http://example.com', 'https://x', 'javascript:alert(1)', 'mailto:a@b', '//example.com', '\\\\example.com',
  '/\\example.com', 'node/1', '/node/1', 'foo/bar:baz', 'foo?bar:baz', 'foo#bar:baz', ':foo', 'HTTP://x',
  "\x01http://x", "\u{200B}x", "\u{E000}x", "\u{0378}x", "\xffhttp", ' http://x', "\thttp://x", 'http:x',
  'example.com:8080', 'ftp://x', 'a:b:c', '', "\u{00AD}x", "\u{FFFF}", "\u{10FFFF}", "\u{1F600}x",
];
foreach ($paths as $s) {
  record('UrlHelper::isExternal', [$s], fn($s) => UrlHelper::isExternal($s));
  record('UrlHelper::encodePath', [$s], fn($s) => UrlHelper::encodePath($s));
  record('UrlHelper::isValid', [$s, FALSE], fn($s, $a) => UrlHelper::isValid($s, $a));
  record('UrlHelper::isValid', [$s, TRUE], fn($s, $a) => UrlHelper::isValid($s, $a));
}
foreach ([
  'http://example.com/', 'HTTP://EXAMPLE.COM/a', "http://example.com/\n", 'http://ex_ample.com/', 'http://ex%41mple.com',
  'http://[::1]/', 'http://[::g]/', 'http://user:pass@example.com:80/x?y=z#w', 'http://u@x.com', 'http://a:b:c@x.com',
  'feed://x', 'FTP://x', 'gopher://x', 'http://x/a b', 'http://x/%zz', 'http://x/%41', "http://x/\xc3\xa9", 'http://\u{212A}.com',
  "http://\xe2\x84\xaa.com", 'http://x|y', 'http://x?y|z', 'http://x/|', "rel/ative\n", "rel\n/ative", 'r%2f', 'r%2', 'a b', '~user', 'ſ',
] as $s) {
  record('UrlHelper::isValid', [$s, FALSE], fn($s, $a) => UrlHelper::isValid($s, $a));
  record('UrlHelper::isValid', [$s, TRUE], fn($s, $a) => UrlHelper::isValid($s, $a));
}
foreach ([
  ['http://example.com/foo', 'http://example.com/'], ['http://example.com/foo', 'http://example.com'],
  ['http://example.com', 'http://example.com/'], ['http://example.com', 'http://example.com/sub/'],
  ['http://Example.com/Sub/x', 'http://example.com/sub/'], ['http://example.com/SUB/x', 'http://example.com/sub/'],
  ['http://evil.com/', 'http://example.com/'], ['http://example.com.evil.com/', 'http://example.com/'],
  ['http://10/', 'http://1e1/'], ['http://1.0/', 'http://1/'], ['http://0/', 'http://0/'],
  ['\\\\example.com/x', 'http://example.com/'], ["\x01http://example.com/", 'http://example.com/'],
  ['/relative', 'http://example.com/'], ['http://example.com/', '/relative'], ['http:///x', 'http://example.com/'],
  ['http://example.com:80/x', 'http://example.com/'], ['//example.com/x', 'http://example.com/'],
  ["\xff", 'http://example.com/'], ['http://example.com/sub', 'http://example.com/sub/'],
] as [$url, $base]) {
  record('UrlHelper::externalIsLocal', [$url, $base], fn($u, $b) => UrlHelper::externalIsLocal($u, $b));
}
foreach ([
  [['a' => 1, 'b' => ['c' => 2, 'd' => 3], 0 => ['a' => 4, 'x' => 5]], ['b[c]', 'a']],
  [['a' => 1, 0 => ['a' => 4, 'x' => 5], '0' => 'z'], ['0[a]']],
  [[0 => ['a' => 4, 'x' => 5], 1 => ['a' => 6]], ['a', '1[a]']],
  [[0 => ['0' => 'p', '1' => 'q']], ['0', '1']],
  [['x' => ['y' => ['z' => 1, 'w' => 2]]], ['x[y][z]']],
  [['a' => 1], []],
  [['1' => 'a', 2 => 'b'], ['1']],
] as [$query, $exclude]) {
  record('UrlHelper::filterQueryParameters', [$query, $exclude], fn($q, $e) => UrlHelper::filterQueryParameters($q, $e));
}
// gzuncompress()'s limit works in rounds, so lengths around it matter.
$compressed = [UrlHelper::compressQueryParameter('drupal/drupal1,drupal/drupal2')];
foreach ([9999, 10000, 10001, 10050, 10500, 11000, 11250, 12000, 20000] as $n) {
  $compressed[] = UrlHelper::compressQueryParameter(str_repeat('a', $n));
}
mt_srand(7);
foreach ([100, 9000, 9999, 10000, 10001, 10100] as $n) {
  $bytes = '';
  for ($i = 0; $i < $n; $i++) {
    $bytes .= chr(mt_rand(0, 255));
  }
  foreach ([0, 9] as $level) {
    $compressed[] = str_replace(['+', '/', '='], ['-', '_', ''], base64_encode(gzcompress($bytes, $level)));
  }
}
foreach (array_merge($compressed, ['llama', '', 'eJw', 'eJxLTEwEAAJJAUY', 'eJxLTEwEAAJJAUX', 'e J x L T E w E A A J J A U Y', '=eJxLTEwEAAJJAUY==', 'eJxLTEwEAAJJAUYextra', '!!!eJxLTEwEAAJJAUY']) as $s) {
  record('UrlHelper::uncompressQueryParameter', [$s], fn($s) => UrlHelper::uncompressQueryParameter($s));
}

// UserAgent, with UserAgentTest's languages and mappings.
$langcodes = ['en', 'en-US', 'fr-CA', 'fr', 'es-MX', 'pt', 'eh-oh-laa-laa', 'zh-hans', 'zh-hant', 'zh-hant-tw'];
$mappings = ['no' => 'nb', 'pt' => 'pt-pt', 'zh' => 'zh-hans', 'zh-tw' => 'zh-hant', 'zh-hk' => 'zh-hant', 'zh-mo' => 'zh-hant', 'zh-cht' => 'zh-hant', 'zh-cn' => 'zh-hans', 'zh-sg' => 'zh-hans', 'zh-chs' => 'zh-hans'];
foreach ([
  'en', 'fr;q=0.5, en;q=0.3', 'fr-CA,fr;q=0.9', 'de', '*', '*;q=0.1, fr;q=0.05', 'es-MX;q=0.5,es-ES', 'zh-TW', 'zh-hant-HK',
  'en;q=0.333, fr;q=0.3329', 'en;q=1.5.3, fr;q=.5', 'en;q=., fr', ' en , fr ', "en\t,fr", "en,\tfr", 'en;fr', 'en ;q=0.5', 'en;q=0.5 ;',
  'en;q=99999999999999999999', '-en', '--', 'pt', 'PT-BR;q=0.8', 'eh-oh-laa-laa-x', 'eh', "en\n", "en\nfr", 'en,,fr', 'EN-us', 'en-', 'zh;q=0.5,zh-cn;q=0.6',
] as $s) {
  record('UserAgent::getBestMatchingLangcode', [$s], fn($s) => UserAgent::getBestMatchingLangcode($s, $langcodes, $mappings));
  record('UserAgent::getBestMatchingLangcode nomap', [$s], fn($s) => UserAgent::getBestMatchingLangcode($s, $langcodes));
}

// Bytes, Color, Number, Image.
foreach (['1', '1 K', '1.5 M', '1.2.3 M', '..5 K', 'K', '.M', '', '1e3 k', '-5 M', '5 kb extra', '9223372036854775807 K', '0.0001 Y', '7 Tera', '12bytes', '3 PB', "4\nG"] as $s) {
  record('Bytes::toNumber', [$s], fn($s) => Bytes::toNumber($s));
  record('Bytes::validate', [$s], fn($s) => Bytes::validate($s));
}
foreach (['5.', '.5', '5 ', '5..5kb', '5 k b', '5KILOBYTES', "5\tmb", "5\fmb", "5mb\n", '5 0'] as $s) {
  record('Bytes::validate', [$s], fn($s) => Bytes::validate($s));
}
foreach (['abc', '#abc', "abc\n", "#aabbcc\n", 'ABCDEF', '#abcd', 'ggg', "abc\n\n", '#', ''] as $s) {
  record('Color::validateHex', [$s], fn($s) => Color::validateHex($s));
  record('Color::hexToRgb', [$s], fn($s) => Color::hexToRgb($s));
  record('Color::normalizeHexLength', [$s], fn($s) => Color::normalizeHexLength($s));
}
foreach (['1, 2, 3', '1,2,3', 'rgb(10, 20, 30)', '300, 1, 1', '99999999999999999999, 1, 1', '1, 2', 'x', '1,  2, 3'] as $s) {
  record('Color::rgbToHex', [$s], fn($s) => Color::rgbToHex($s));
}
foreach ([[10.3, 10.3, 0.0], [1000.12345, 1e-10, 0.0], [3.9999999999999, 1e-13, 0.0], [1e300, 1.0, 0.0], [5.0, 0.1, 0.0], [0.3, 0.1, 0.0], [1.0, 0.1, 0.05], [7.5, 2.5, -2.5], [1e16, 3.0, 0.0]] as $a) {
  record('Number::validStep', $a, fn($v, $s, $o) => Number::validStep($v, $s, $o));
}
foreach ([0, 1, 35, 36, 1295, 1296, -5, PHP_INT_MAX, PHP_INT_MIN, 123456789] as $i) {
  record('Number::intToAlphadecimal', [$i], fn($i) => Number::intToAlphadecimal($i));
}
foreach (['00', '0z', '110', '1ZZ', '0', '#', '0#', '0zzzzzzzzzzzzzzzzzzz', 'c1y2p0ij32e8e7', 'c1y2p0ij32e8e8', '0 1', 'x', '01.5'] as $s) {
  record('Number::alphadecimalToInt', [$s], fn($s) => Number::alphadecimalToInt($s));
}
foreach ([
  [[1000, 2000], 200, NULL, TRUE], [[1000, 800], NULL, 140, FALSE], [[8, 20], 200, 140, TRUE], [[2000, 800], 200, 140, FALSE],
  [[100, 50], 200, 140, FALSE], [[3, 7], 10, 10, TRUE], [[7, 3], 10, 10, TRUE], [[333, 1000], 101, NULL, FALSE],
  [[1000, 333], NULL, 101, FALSE], [[100, 100], NULL, NULL, TRUE], [[5, 0], 10, NULL, TRUE], [[1, 2], 1, 1, FALSE],
] as [$dims, $w, $h, $up]) {
  record('Image::scaleDimensions', [$dims[0], $dims[1], $w, $h, $up], function ($dw, $dh, $w, $h, $up) {
    $dimensions = ['width' => $dw, 'height' => $dh];
    $ret = Image::scaleDimensions($dimensions, $w, $h, $up);
    return [$ret, $dimensions['width'], $dimensions['height']];
  });
}
foreach ([['center', 101, 50], ['center', 100, 51], ['center', 3, 0], ['center', -3, 0], ['right', 10, 30], ['foo', 1, 1], ['Left', 1, 1]] as $a) {
  record('Image::getKeywordOffset', $a, fn($a, $c, $n) => Image::getKeywordOffset($a, $c, $n));
}

echo json_encode([
  'source' => 'Drupal 11.4.14 on PHP ' . PHP_VERSION . ': Drupal\\Component\\Utility on tricky input (scripts/reference-fixtures/utility_corpus.php)',
  'cases' => $cases,
], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES), "\n";
