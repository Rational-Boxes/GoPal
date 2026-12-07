<?php

// Records what Drupal\Component\Utility\EmailValidator::isValid() (egulias
// NoRFCWarningsValidation) says about a list of addresses, as JSON for
// go-implentation/component/utility/testdata/php_email_corpus.json.
//
// Each case is {"in": <hex of the input bytes>, "valid": true|false}; inputs
// are hex-encoded so that invalid UTF-8 and control characters survive.
// "valid" is the string "error" if PHP threw.
//
// The fixed list is followed by pseudo-random strings built from fragments
// that matter to the lexer and parser (seeded, so the output is stable).
//
// Run from reference-env/:
//   docker compose cp ../scripts/reference-fixtures/email_corpus.php drupal:/tmp/email_corpus.php
//   docker compose exec -T drupal php /tmp/email_corpus.php > ../go-implentation/component/utility/testdata/php_email_corpus.json
//   docker compose exec -T drupal rm -v /tmp/email_corpus.php

require '/opt/drupal/vendor/autoload.php';

// egulias reads null['errors'] for over-long IDN labels (see the Go port's
// emailIDNLabelTooLong); keep PHP's warnings out of the JSON.
ini_set('display_errors', 'stderr');

$a63 = str_repeat('a', 63);
$a62 = str_repeat('a', 62);
$a64 = str_repeat('a', 64);
$a65 = str_repeat('a', 65);
// A domain of exactly 253 octets: 3 labels of 63, one of 61, separated by dots.
$d253 = "$a63.$a63.$a63." . str_repeat('b', 61);
$d254 = "$a63.$a63.$a63." . str_repeat('b', 62);

$cases = [
  // Plain and simple.
  'example@example.com',
  'example@example.com@',
  'example@example .com',
  'example @example.com',
  'a@b.co',
  'a@b.c',
  'a@b',
  'a@localhost',
  'a@b.c.d.e.f',
  'user.name@example.com',
  'user.name.last@sub.example.co.uk',
  'user+tag@example.com',
  'user-name@example.com',
  'user_name@example.com',
  "o'brien@example.com",
  'UPPER@EXAMPLE.COM',
  '1234567890@example.com',
  'a@123.com',
  'a@123.456',
  'a@1.2.3.4',
  'a@b.c4',
  'IPv6@example.com',
  'a@IPv6.com',
  // Every atext special character.
  "!#$%&'*+-/=?^_`{|}~@example.com",
  'a!b@example.com',
  'a#b@example.com',
  'a$b@example.com',
  'a%b@example.com',
  'a&b@example.com',
  'a*b@example.com',
  'a/b@example.com',
  'a=b@example.com',
  'a?b@example.com',
  'a^b@example.com',
  'a`b@example.com',
  'a{b}@example.com',
  'a|b@example.com',
  'a~b@example.com',
  // Specials not allowed unquoted.
  'a,b@example.com',
  'a;b@example.com',
  'a:b@example.com',
  'a<b@example.com',
  'a>b@example.com',
  'a[b@example.com',
  'a]b@example.com',
  'a@b@example.com',
  'a@example.com,',
  'a@exa,mple.com',
  'a@exa_mple.com',
  'a@exa+mple.com',
  'a@exa!mple.com',
  'a@exa#mple.com',
  "a@exa'mple.com",
  'a@exa/mple.com',
  'a@exa\\mple.com',
  'a@exa:mple.com',
  'a@exa;mple.com',
  'a@exa=mple.com',
  'a@exa?mple.com',
  'a@exa~mple.com',
  // @ edge cases.
  '',
  '@',
  '@@',
  'a@',
  '@example.com',
  'a@@example.com',
  'a@example.com@example.com',
  'example.com',
  'a@.',
  // Dots.
  '.a@example.com',
  'a.@example.com',
  'a..b@example.com',
  'a.b.c@example.com',
  'a@.example.com',
  'a@example.com.',
  'a@example..com',
  'a@example...com',
  '.@example.com',
  // Hyphens.
  'a@ex-ample.com',
  'a@ex--ample.com',
  'a@-example.com',
  'a@example-.com',
  'a@example.-com',
  'a@example.com-',
  'a@example.co-m',
  '-a@example.com',
  'a-@example.com',
  'a@xn--bcher-kva.example',
  // Lengths.
  "a@$a63.com",
  "a@$a64.com",
  "a@b.$a62.com",
  "a@b.$a63.com",
  "a@b.$a62",
  "a@b.$a63",
  "a@$a62.$a62",
  "$a64@example.com",
  "$a65@example.com",
  "a@$d253",
  "a@$d254",
  "$a64@" . "$a63.$a63.$a63." . str_repeat('b', 59),
  "$a64@" . "$a63.$a63.$a63." . str_repeat('b', 60),
  "$a64@" . "$a63.$a63.$a63." . str_repeat('b', 61),
  // Quoted local parts.
  '"a"@example.com',
  '"a b"@example.com',
  '"a@b"@example.com',
  '"a\\"b"@example.com',
  '"a\\\\b"@example.com',
  '"a"b@example.com',
  'a"b"@example.com',
  'a."b"@example.com',
  '"a".b@example.com',
  '""@example.com',
  '"a@example.com',
  'a"@example.com',
  '"a\\"@example.com',
  "\"a\tb\"@example.com",
  "\"a\r\nb\"@example.com",
  "\"a\nb\"@example.com",
  "\"a\x00b\"@example.com",
  '"\\"@example.com',
  // Comments.
  '(comment)a@example.com',
  'a(comment)@example.com',
  'a@(comment)example.com',
  'a@example.com(comment)',
  'a@example(comment).com',
  'a(comment@example.com',
  'a)comment@example.com',
  'a((nested))@example.com',
  'a(un(closed)@example.com',
  'a(comment)b@example.com',
  'a(co\\ mment)@example.com',
  // Folding white space and line endings.
  ' a@example.com',
  'a@example.com ',
  "a\t@example.com",
  "a@\texample.com",
  "a@ example.com",
  "a @example.com",
  "a\r\n @example.com",
  "a\r\n\t@example.com",
  "a\r\n@example.com",
  "a\r\n\r\n @example.com",
  "a\r@example.com",
  "a\n@example.com",
  "a@example.com\r\n",
  "a@example.com\n",
  "a@example.com\r",
  "a@example\r\n .com",
  "\r\n a@example.com",
  // Backslashes.
  'a\\b@example.com',
  'a\\@example.com',
  'a\\\\@example.com',
  'a\\ b@example.com',
  'a\\.b@example.com',
  'a@example\\.com',
  '\\a@example.com',
  // Domain literals.
  'a@[127.0.0.1]',
  'a@[255.255.255.255]',
  'a@[256.0.0.1]',
  'a@[IPv6:::1]',
  'a@[IPv6:2001:db8::1]',
  'a@[IPv6:2001:db8:0:0:0:0:0:1]',
  'a@[IPv6:2001:db8::127.0.0.1]',
  'a@[IPv6:1:2:3:4:5:6:7:8:9]',
  'a@[IPv6:z::1]',
  'a@[example]',
  'a@[127.0.0.1',
  'a@127.0.0.1]',
  'a@[127.0.0.1]x',
  'a@[[127.0.0.1]',
  'a@[\\127.0.0.1]',
  'a@[127.0.0.1 ]',
  'a@b.[127.0.0.1]',
  'a@b[127.0.0.1]',
  // Unicode.
  'üser@example.com',
  'user@exämple.com',
  'user@bücher.de',
  'δοκιμή@παράδειγμα.δοκιμή',
  '我買@屋企.香港',
  '用户@例子.广告',
  'अजय@डाटा.भारत',
  'чебурашка@ящик-с-апельсинами.рф',
  'a@ex' . "\u{00A0}" . 'ample.com',
  'a@ex' . "\u{2003}" . 'ample.com',
  "\u{00A0}a@example.com",
  'a@ex' . "\u{200B}" . 'ample.com',
  "a\u{00AD}b@example.com",
  'a€b@example.com',
  'a©b@example.com',
  'a😀b@example.com',
  'a@😀.com',
  'a@ex' . "\u{0301}" . 'ample.com',
  'a@ſ.com',
  'ſ@example.com',
  'aſb@example.com',
  'K@example.com',
  'a@K.com',
  'İ@example.com',
  '¡@example.com',
  '¿@example.com',
  'a¡b@example.com',
  'a@ex¿ample.com',
  'a@ex«ample.com',
  'a@ex—ample.com',
  "a@ex\u{E000}ample.com",
  "a@ex\u{0378}ample.com",
  "a@ex\u{FFFE}ample.com",
  "a@ex\u{10FFFF}ample.com",
  "a@ex\u{1F8B0}ample.com",
  "a@ex\u{2FFFF}ample.com",
  "a@ex\u{1E030}ample.com",
  "a@ex\u{31350}ample.com",
  // Letters added after Unicode 15.0 (PCRE2 10.44 still sees them as unassigned).
  "a@ex\u{1E5D0}ample.com",
  "a@ex\u{10D50}ample.com",
  "a\u{16D40}b@example.com",
  "a@ex\u{0085}ample.com",
  "a@ex\u{2028}ample.com",
  'a@ex。ample.com',
  'a@ex．ample.com',
  'a@EXAMPLE。COM',
  'a@straße.de',
  'a@ẞ.de',
  // Non-ASCII labels near the 63-octet limit.
  'a@' . str_repeat('ü', 50) . '.com',
  'a@' . str_repeat('ü', 57) . '.com',
  'a@' . str_repeat('ü', 58) . '.com',
  'a@' . str_repeat('a', 55) . 'ü.com',
  'a@' . str_repeat('a', 56) . 'ü.com',
  'a@' . str_repeat('a', 57) . 'ü.com',
  'a@b.' . str_repeat('a', 55) . 'ü.com',
  'a@b.' . str_repeat('a', 56) . 'ü.com',
  'a@' . str_repeat('ß', 30) . '.com',
  'a@' . str_repeat('ß', 31) . '.com',
  'a@' . str_repeat('ß', 32) . '.com',
  'a@' . str_repeat('Ü', 57) . '.com',
  'a@' . str_repeat('u' . "\u{0308}", 57) . '.com',
  'a@' . str_repeat('a', 60) . "\u{200D}" . '.com',
  'a@' . str_repeat('a', 60) . "\u{200D}\u{200D}\u{200D}\u{200D}" . '.com',
  'a@' . str_repeat('a', 40) . '。' . str_repeat('a', 30) . 'ü.com',
  'a@ü。xn--' . str_repeat('a', 60) . '.com',
  'a@ü。xn--bcher-kva' . str_repeat('a', 50) . '.com',
  'a@' . str_repeat('a', 300) . 'ü.com',
  'a@' . str_repeat('ü', 260) . '.com',
  // Control characters and invalid bytes.
  "a\x00b@example.com",
  "a@exa\x00mple.com",
  "a\x01b@example.com",
  "a@exa\x01mple.com",
  "a\x7fb@example.com",
  "a\x0bb@example.com",
  "a\x0cb@example.com",
  "a\x1fb@example.com",
  "a\xffb@example.com",
  "a@exa\xffmple.com",
  "a\xc3@example.com",
  "\xa1@example.com",
  "\xbf",
  "\xa1",
  "\xe9t\xe9@example.com",
  "a@\xed\xa0\x80.com",
  "a@\xc0\xae.com",
  "a@\xf4\x90\x80\x80.com",
  "a\x80@example.com",
  "\x80",
  // Misc.
  'a@example.com.au',
  'test@test.test.test.test',
  'first.last@iana.org',
  'a@b.museum',
  'x@x.xx',
  'Abc.example.com',
  'A@b@c@example.com',
  'just"not"right@example.com',
  'this is"not\\allowed@example.com',
  'this\\ still\\"not\\\\allowed@example.com',
  'i_like_underscore@but_its_not_allowed_in_this_part.example.com',
  'QA[icon]CHOCOLATE[icon]@test.com',
  'a@::',
  'a@IPv6:::1',
  'a::b@example.com',
  'a@b::c.com',
  'a@b.c:',
];

// Pseudo-random combinations of interesting fragments.
$fragments = [
  'a', 'b', 'ab', 'x4', 'IPv6', '1', '127', '.', '..', '@', '"', '\\', '(', ')',
  '[', ']', ':', '::', '-', ' ', "\t", "\r\n", "\r", "\n", ',', 'ü', 'ſ', '€',
  "\u{00A0}", '.com', 'example', '_', '+', '¡', "\x00", "\xff",
];
mt_srand(20261206);
for ($n = 0; $n < 600; $n++) {
  $s = '';
  $len = mt_rand(1, 9);
  for ($i = 0; $i < $len; $i++) {
    $s .= $fragments[mt_rand(0, count($fragments) - 1)];
  }
  // Bias towards strings with an "@" so that domain parsing is exercised.
  if ($n % 2 === 0) {
    $s .= '@' . $fragments[mt_rand(0, count($fragments) - 1)] . 'example' . $fragments[mt_rand(0, count($fragments) - 1)] . 'com';
  }
  $cases[] = $s;
}

$out = [];
foreach ($cases as $s) {
  try {
    $valid = (new \Drupal\Component\Utility\EmailValidator())->isValid($s);
  }
  catch (\Throwable $e) {
    $valid = 'error';
  }
  $out[] = ['in' => bin2hex($s), 'valid' => $valid];
}

print json_encode([
  'source' => 'Drupal ' . \Drupal::VERSION . ' on PHP ' . PHP_VERSION . ': Drupal\Component\Utility\EmailValidator::isValid() (egulias/email-validator NoRFCWarningsValidation). Inputs hex-encoded; generated by scripts/reference-fixtures/email_corpus.php.',
  'cases' => $out,
], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES) . "\n";
