<?php

/**
 * @file
 * Runs a fixed corpus through check_markup() with the reference site's
 * basic_html, restricted_html and full_html text formats.
 *
 * Run with drush php:script from /opt/drupal/web. Prints JSON:
 *   {"formats": {ID: {"filters": FILTERS}}, "results": [{"text": T, "format": ID, "markup": M}]}
 * FILTERS is the format's filter configuration as stored, so the Go test can create the same
 * formats. Nothing on the site is changed.
 */

use Drupal\filter\Entity\FilterFormat;

$formats = ['basic_html', 'restricted_html', 'full_html'];

$corpus = [
  // Plain text, paragraphs and line breaks (filter_autop).
  'Hello world',
  "First line\nSecond line",
  "Paragraph one.\n\nParagraph two.",
  "Line one\r\nLine two\r\n\r\nNew paragraph",
  "<p>Already a paragraph</p>\n\nLoose text",
  "<div>Block</div>\nText after a block",
  "<pre>keep\n\nthis</pre>\n\nafter",
  "<ul>\n<li>one</li>\n<li>two</li>\n</ul>",
  "<blockquote>Quoted\n\ntext</blockquote>",
  // Allowed and disallowed tags (filter_html).
  '<strong>bold</strong> <em>em</em> <b>b</b> <i>i</i> <u>u</u>',
  '<h2 id="intro">Heading</h2><h1>H1</h1><h7>h7</h7>',
  '<a href="https://example.com" title="t" target="_blank" rel="nofollow">link</a>',
  '<a href="javascript:alert(1)">js</a>',
  '<a href="/node/1" onclick="evil()">relative</a>',
  '<script>alert("x")</script>after script',
  '<style>p{color:red}</style>styled',
  '<img src="https://example.com/a.png" alt="external" onerror="evil()">',
  '<img src="/sites/default/files/missing.png" alt="local missing">',
  '<img src="data:image/png;base64,AAAA" alt="data">',
  '<iframe src="https://example.com"></iframe>frame',
  '<p style="color:red" class="c">styled paragraph</p>',
  '<cite>c</cite> <code>x &lt; y</code> <dl><dt>t</dt><dd>d</dd></dl>',
  '<table><tr><td>cell</td></tr></table>',
  '<span lang="fr" dir="rtl">bonjour</span>',
  '<p data-align="center">centered</p><img data-align="right" src="https://example.com/b.png" alt="">',
  // Broken and nested markup (filter_htmlcorrector, Html::normalize()).
  '<p>unclosed <strong>bold',
  '<div><p>nested</div>',
  '<em>overlap <strong>tags</em> here</strong>',
  'a < b and c > d & e',
  '<!-- a comment --><p>after comment</p>',
  '<<script>script>alert(1)<</script>/script>',
  '<img src=x onerror=alert(1)//',
  // URLs and e-mail addresses (filter_url).
  'Visit https://www.drupal.org/project/drupal today.',
  'Mail me at someone@example.com please.',
  'www.example.com/path?query=1&b=2#frag',
  'Link in parentheses (http://example.com/x).',
  'Already linked <a href="http://example.com">http://example.com</a>',
  'ftp://files.example.com/file.txt and mailto:a@b.co',
  "A very long URL http://example.com/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/end",
  '<code>http://example.com/in-code</code>',
  // Unicode.
  "Ünïcödé ✓ 日本語のテキスト\n\n😀 emoji",
  '<p>&nbsp;&amp;&copy;&#8212;&#x263A;</p>',
];

$out = ['formats' => [], 'results' => []];
foreach ($formats as $id) {
  $format = FilterFormat::load($id);
  $out['formats'][$id] = ['filters' => $format->get('filters')];
  foreach ($corpus as $text) {
    $out['results'][] = [
      'text' => $text,
      'format' => $id,
      'markup' => (string) check_markup($text, $id, 'en'),
    ];
  }
}
echo json_encode($out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
