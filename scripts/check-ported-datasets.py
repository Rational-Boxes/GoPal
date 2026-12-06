"""Compare generated Go tests with PHPUnit's own list of tests and data sets (doc 12 §4.2).

  docker compose exec -T -w /opt/drupal/web drupal ../vendor/bin/phpunit -c core \
      --list-tests core/tests/Drupal/Tests/Component > phpunit.txt
  python3 -I scripts/check-ported-datasets.py phpunit.txt go-implentation/component

For every Go-ported class (any *_drupal_gen_test.go), each PHP test method and data-set name
must match PHPUnit's. Classes PHPUnit lists but Go does not have are reported separately
(skipped by triage, or not generated yet). Exit status 1 on any mismatch.
"""
import ast, glob, os, re, sys
from collections import defaultdict

phpunit_file, go_root = sys.argv[1], sys.argv[2]
php = defaultdict(set)  # short class -> {"method" or "method<TAB>dataset"}
for line in open(phpunit_file, encoding="utf-8", errors="replace"):
    m = re.match(r'^ - ([\w\\]+)::(\w+)(.*)$', line.rstrip("\n"))
    if not m:
        continue
    cls, method, ds = m.group(1).rsplit("\\", 1)[-1], m.group(2), m.group(3)
    if ds.startswith('"') and ds.endswith('"'):
        ds = ds[1:-1]
    php[cls].add(method + ("\t" + ds if ds else ""))

go = defaultdict(set)
for f in glob.glob(os.path.join(go_root, "**", "*_drupal_gen_test.go"), recursive=True):
    src = open(f, encoding="utf-8").read()
    cm = re.search(r"func Test(\w+)\(t \*testing\.T\) \{", src)
    if not cm:
        continue
    cls = cm.group(1)
    providers = {}
    for pm in re.finditer(r"func (\w+)\(\) \[\]testkit\.Case \{\n\treturn \[\]testkit\.Case\{\n(.*?)\n\t\}\n\}", src, re.S):
        providers[pm.group(1)] = [ast.literal_eval(n) for n in re.findall(r'\{Name: ("(?:[^"\\]|\\.)*")', pm.group(2))]
    for rm in re.finditer(r'\tt\.Run\(("(?:[^"\\]|\\.)*"), func\(t \*testing\.T\) \{\n(\t\tcases := (\w+)\(\))?', src):
        method = ast.literal_eval(rm.group(1))
        prov = rm.group(3)
        if not prov:
            go[cls].add(method)
        elif prov in providers:
            for n in providers[prov]:
                go[cls].add(method + "\t" + n)
        else:
            go[cls].add(method + "\t<hand-written provider>")

bad = 0
for cls in sorted(go):
    if cls not in php:
        print("NOT IN PHPUNIT LIST:", cls)
        bad += 1
        continue
    hand = {x.split("\t")[0] for x in go[cls] if x.endswith("<hand-written provider>")}
    want = {x for x in php[cls] if x.split("\t")[0] not in hand}
    have = {x for x in go[cls] if not x.endswith("<hand-written provider>")}
    # PHPUnit names unnamed data sets "#0"; it lists a test without data sets bare.
    missing, extra = want - have, have - want
    if missing or extra:
        bad += 1
        print("MISMATCH %s: %d missing, %d extra" % (cls, len(missing), len(extra)))
        for x in sorted(missing)[:5]:
            print("   missing:", x.replace("\t", " / "))
        for x in sorted(extra)[:5]:
            print("   extra:  ", x.replace("\t", " / "))
total = sum(len(v) for v in go.values())
print("checked %d Go classes, %d tests/data sets; %d classes mismatched" % (len(go), total, bad))
print("PHPUnit classes without a Go port (triaged skip/replace or not generated):",
      ", ".join(sorted(set(php) - set(go))))
sys.exit(1 if bad else 0)
