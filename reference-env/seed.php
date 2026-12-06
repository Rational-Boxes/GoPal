<?php
// Seed content for the reference site, used by Spike C and the differential harness (doc 11 §5).
use Drupal\node\Entity\Node;
use Drupal\comment\Entity\Comment;
use Drupal\taxonomy\Entity\Term;

$tag = Term::create(['vid' => 'tags', 'name' => 'GoPal']);
$tag->save();
$node = Node::create([
  'type' => 'article',
  'title' => 'Reference article',
  'uid' => 1,
  'created' => 1764950400,
  'body' => [
    'value' => "<p>Hello <strong>GoPal</strong>, from the reference site.</p>\n<p>Second paragraph &amp; an <a href=\"https://www.drupal.org\">external link</a>.</p>",
    'summary' => 'A short summary.',
    'format' => 'basic_html',
  ],
  'field_tags' => [['target_id' => $tag->id()]],
  'path' => ['alias' => '/reference-article'],
]);
$node->save();
Comment::create([
  'entity_type' => 'node', 'entity_id' => $node->id(), 'field_name' => 'comment', 'comment_type' => 'comment',
  'uid' => 1, 'subject' => 'First comment', 'status' => 1,
  'comment_body' => ['value' => 'A comment.', 'format' => 'basic_html'],
])->save();
// Second article: non-ASCII title, no alias, no tags, no body, comments closed.
$node2 = Node::create([
  'type' => 'article',
  'title' => 'Ünïcode — 日本語 🚀 <tag> & "quotes"',
  'uid' => 1,
  'created' => 1764954000,
  'comment' => ['status' => 1],
]);
$node2->save();
printf("seeded node %d uuid %s\n", $node2->id(), $node2->uuid());
printf("seeded node %d uuid %s, term %d uuid %s\n", $node->id(), $node->uuid(), $tag->id(), $tag->uuid());
