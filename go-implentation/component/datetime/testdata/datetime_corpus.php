<?php
// Generates component/datetime/testdata/datetime_corpus.json from PHP 8.4 (reference-env).
// Run: docker compose exec -T drupal php < datetime_corpus.php > datetime_corpus.json
error_reporting(E_ALL & ~E_DEPRECATED);
date_default_timezone_set('Australia/Sydney');

$parse = [
  'YYYY-MM-DD', '2017-MM-DD', 'YYYY-03-DD', 'YYYY-MM-07', '2017-13-55', 'YYYY-MM-DD hh:mm:ss',
  '2017-03-07 25:70:80', 'invalid time string', '2009-03-07 10:30', '2009-02-30', '24:00', '23:59:60',
  'abc', 'tomorrow noon', 'next monday', '+1 week 2 days', 'last day of next month', '@1234567890',
  '@-1.5', '2010-01-01T10:00:00Z', '2010-01-01T10:00:00.123456+02:00', '10/Oct/2000:13:55:36 -0700',
  'Sat, 30 Apr 2016 17:52:13 GMT', '2008W27-3', '2008-W28', '1 January 2010', 'Jan 1st, 2010 5pm',
  '5pm', '5:30 a.m.', '17:30:15.5', 'EST', 'America/Chicago', 'europe/paris', '2010-01-01 EST EDT',
  '2010-01-01 CET CEST UTC', '2010-01-01 10:00 10:00', '2010-01-01 2011-01-01', '1978', '00:00 1978',
  '2010-01-01 +0530', '2010-01-01 GMT+2', '2010-01-01 (CET)', 'II', 'xii 2010', '31.12.2010', '31.12.10',
  'third friday of january 2011', 'weekdays', '3 weekdays ago', 'yesterday 14:00', 'midnight',
  'back of 7pm', 'front of 9', '2010-366', '2010.123', '20100102T030405', '20100102t030405',
  '1/2', '1/2/3', '2010/1/2', '2010-1-2', '-0001-01-01', '+12345-01-01', 'May 2010', '2010 May',
  ' 2010-01-01 ', "\t", '', '0', '2010-01-01 µs', '1 µsec', 'Monday 10am', 'this week', 'next week monday',
  '2010-01-01 99:99', '12:00 AM', '0:00 PM', '2010-01-01 10:00:00 America/New_York', 'T10:30:00',
  'fortnight', '2 fortnights ago', '1 year 2 months 3 days 4 hours 5 minutes 6 seconds ago',
  '11-03-31', '0000-00-00', '0000-00-00 00:00:00', '1970-01-01 00:00:00 +00:00:00', '2010-02-31 25:00',
  'Thu, 21 Dec 2000 16:01:07 +0200', '2004-02-12T15:19:21+00:00', 'garbage 2010', '@', '@abc', 'ſunday', 'SUNDAY', 'next K', '2010-01-01 10:00', '10 pm',
];
$out = ['parse' => [], 'format' => [], 'fromformat' => [], 'diff' => [], 'interval' => [], 'zones' => []];
foreach ($parse as $s) {
  $p = date_parse($s);
  $e = []; foreach ($p['errors'] as $pos => $m) { $e[] = [$pos, $m]; }
  $w = []; foreach ($p['warnings'] as $pos => $m) { $w[] = [$pos, $m]; }
  $out['parse'][] = ['input' => $s, 'errors' => $e, 'warnings' => $w];
}

$fmt = 'Y-m-d H:i:s.u T e P O p Z I U N jS z W o t L y B g G h a A D l M F n w c r v x X';
$abs = [
  '2009-03-07 10:30', '2009-06-07 10:30', '1883-11-19 10:30', '2345-01-02 02:04', '1970-01-01 00:00:00',
  '2010-01-01 next monday', '2009-10-11 +1 day', 'first monday of 2010-01', 'last day of 2010-02',
  '@1234567890', '@-1234567890', '2010-01-01T10:00:00.123456+02:00', '2010-03-28 02:30',
  '2010-10-31 02:30', '2010-10-31 02:30 CEST', '2010-10-31 02:30 CET', '2010-01-01 EST', '2010-07-01 EDT',
  '2008W27-3', '2010-366', '31.12.2010', '1 January 2010 5pm', '2010-01-31 +1 month', '2000-02-29 +1 year',
  '2010-01-01 00:00 +05:45', '2010-01-01 10:00 GMT-3', '-0044-03-15 12:00', '0000-01-01', '9999-12-31 23:59:59',
  '2010-01-03', '2008-12-29', '2005-01-01', '2010-01-01 3 weekdays', '2010-01-08 -3 weekdays',
  '2010-01-01 10:00 Europe/Amsterdam', '2017-02-30', '2017-03-07 23:59:60',
];
$zones = ['UTC', 'America/Chicago', 'Europe/Berlin', 'Australia/Canberra', 'Asia/Kathmandu', '+05:30', 'EST', 'america/chicago'];
foreach ($abs as $s) {
  foreach (['UTC', 'America/Chicago', 'Europe/Paris', 'Australia/Sydney', '+05:30', 'EST'] as $tz) {
    try {
      $d = new DateTime($s, new DateTimeZone($tz));
      $row = ['input' => $s, 'tz' => $tz, 'out' => $d->format($fmt), 'zone' => $d->getTimezone()->getName(), 'offset' => $d->getOffset()];
      $l = DateTime::getLastErrors();
      $row['warnings'] = $l ? count($l['warnings']) : 0;
      $set = [];
      foreach ($zones as $z) { $c = clone $d; $c->setTimezone(new DateTimeZone($z)); $set[] = $c->format('c e T I'); }
      $row['set'] = $set;
      $c = clone $d; $c->setTime(12, 0, 0); $row['settime'] = $c->format('c U');
      $c = clone $d; $c->setTimestamp(1500000000); $row['setts'] = $c->format('c U');
    } catch (Exception $e) { $row = ['input' => $s, 'tz' => $tz, 'error' => $e->getMessage()]; }
    $out['format'][] = $row;
  }
}

$ff = [
  ['Y', '2009'], ['Y-m', '2009-10'], ['\TH:i:s', 'T10:30:00'], ['H:i:s', '10:30:00'], ['d M Y', '23 abc 2012'],
  ['Y-m-d\TH:i:s', '0000-00-00T45:30:00'], ['Y-m-d\TH:i:s', '0000-00-99T05:30:00'], ['Y-m-d\TH:i:s', '0000-75-00T15:30:00'],
  ['Y-m-d\TH:i:s', '11-08-01T15:30:00'], ['Y-m-d H:i:s', '11-03-31 17:44:00'], ['Y-m-d H:i:s', '2017-05-23 22:58:00'],
  ['U', '3600'], ['U', '-86400'], ['U.u', '1234567890.123456'], ['!d/m/Y', '15/08/2010'], ['d/m/Y|', '15/08/2010'],
  ['D, d M Y H:i:s O', 'Sat, 30 Apr 2016 17:52:13 +0200'], ['l jS F Y g:ia', 'Monday 8th March 2010 5:07pm'],
  ['Y-m-d H:i:s T', '2010-01-01 10:00:00 EST'], ['Y-m-d H:i:s e', '2010-01-01 10:00:00 Europe/Paris'],
  ['Y-m-d+', '2010-01-01 trailing'], ['Y-m-d', '2010-01-01 trailing'], ['Y-m-d H:i', '2010-01-01'],
  ['Y z', '2010 45'], ['z Y', '45 2010'], ['y', '69'], ['y', '70'], ['Y#m#d', '2010/01;02'], ['Y?m?d', '2010x01y02'],
  ['Y-m-d *', '2010-01-02 garbage'], ['H\h i\m', '10h 30m'], ['h:i a', '13:00 pm'], ['g:i A', '12:30 AM'],
  ['G:i', '9:5'], ['G:i', '9:05'], ['Y-m-d v', '2010-01-01 12'], ['Y-m-d u', '2010-01-01 5'], ['X-m-d', '+12345-01-01'],
  ['Y-m-d H:i:s P', '2010-06-01 10:00:00 -03:30'], ['', ''], ['Y', ''], ['\\', 'x'], ['Y-m-d', '2010-02-30'],
];
foreach ($ff as [$f, $s]) {
  foreach (['UTC', 'America/New_York', 'Australia/Sydney'] as $tz) {
    $d = DateTime::createFromFormat($f, $s, new DateTimeZone($tz));
    $l = DateTime::getLastErrors();
    $e = []; $w = [];
    if ($l) { foreach ($l['errors'] as $pos => $m) { $e[] = [$pos, $m]; } foreach ($l['warnings'] as $pos => $m) { $w[] = [$pos, $m]; } }
    $row = ['format' => $f, 'input' => $s, 'tz' => $tz, 'errors' => $e, 'warnings' => $w];
    if ($d) {
      // Fields the format leaves out come from "now": only formats that fix them are compared.
      $row['out'] = $d->format('Y-m-d H:i:s.u e P U');
      $row['self'] = $d->format($f);
    }
    $out['fromformat'][] = $row;
  }
}

$pairs = [
  ['2000-01-01 00:00:00', 'Australia/Sydney', '2000-01-01 00:00:00', 'America/Los_Angeles'],
  ['1970-01-01 00:00:00', 'Australia/Sydney', '1970-01-01 00:00:00', 'America/Los_Angeles'],
  ['2009-10-11 12:00:00', 'Australia/Sydney', '2009-10-13 12:00:00', 'Australia/Sydney'],
  ['2010-01-31', 'UTC', '2010-03-01', 'UTC'], ['2010-03-01', 'UTC', '2010-01-31', 'UTC'],
  ['2010-03-27 12:00', 'Europe/Amsterdam', '2010-03-28 12:00', 'Europe/Amsterdam'],
  ['2010-10-30 12:00', 'Europe/Amsterdam', '2010-10-31 12:00', 'Europe/Amsterdam'],
  ['2010-10-31 01:30', 'Europe/Amsterdam', '2010-10-31 03:30', 'Europe/Amsterdam'],
  ['2010-03-28 01:30', 'Europe/Amsterdam', '2010-03-28 03:30', 'Europe/Amsterdam'],
  ['2000-02-29 10:00', 'UTC', '2004-02-28 09:00', 'UTC'], ['2010-01-01 00:00:00.5', 'UTC', '2010-01-01 00:00:01.25', 'UTC'],
  ['2010-01-01', '+05:30', '2010-06-01', 'EST'], ['2010-01-01', 'America/Chicago', '2011-12-25 13:14:15', 'Asia/Tokyo'],
  ['2010-12-31 23:00', 'UTC', '2010-01-01 01:00', 'UTC'], ['2019-11-03 01:30 EDT', 'America/New_York', '2019-11-03 01:30 EST', 'America/New_York'],
];
foreach ($pairs as [$a, $az, $b, $bz]) {
  $x = new DateTime($a, new DateTimeZone($az)); $y = new DateTime($b, new DateTimeZone($bz));
  foreach ([false, true] as $abs) {
    $i = $x->diff($y, $abs);
    $out['diff'][] = ['a' => $a, 'az' => $az, 'b' => $b, 'bz' => $bz, 'absolute' => $abs,
      'y' => $i->y, 'm' => $i->m, 'd' => $i->d, 'h' => $i->h, 'i' => $i->i, 's' => $i->s, 'f' => $i->f,
      'invert' => $i->invert, 'days' => $i->days, 'format' => $i->format('%Y %y %M %m %D %d %H %h %I %i %S %s %F %f %a %r %R %% %z')];
  }
}

foreach (['PT0S', 'PT19H', 'P1Y2M3DT4H5M6S', 'P2W', 'P1W3D', 'P0001-02-03T04:05:06', 'PT36H', 'P', 'PT', 'P1X', '1D', 'R5/P1D',
  '2008-03-01T13:00:00Z/2009-05-11T15:30:00Z', 'P1M2', ' P1D ', 'P-1D', 'P1.5D'] as $spec) {
  try {
    $i = new DateInterval($spec);
    $out['interval'][] = ['spec' => $spec, 'y' => $i->y, 'm' => $i->m, 'd' => $i->d, 'h' => $i->h, 'i' => $i->i, 's' => $i->s,
      'invert' => $i->invert, 'days' => $i->days, 'format' => $i->format('%y %m %d %h %i %s %R%r')];
  } catch (Exception $e) { $out['interval'][] = ['spec' => $spec, 'error' => $e->getMessage()]; }
}

foreach (['UTC', 'utc', 'America/Chicago', 'america/chicago', 'EST', 'est', 'CEST', '+05:30', '-0800', 'GMT+2', '+100:00', 'Mars/Olympus', 'Europe/Paris ', 'Z', 'X'] as $z) {
  try { $t = new DateTimeZone($z); $out['zones'][] = ['zone' => $z, 'name' => $t->getName()]; }
  catch (Exception $e) { $out['zones'][] = ['zone' => $z, 'error' => $e->getMessage()]; }
}
echo json_encode($out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
