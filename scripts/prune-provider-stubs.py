"""Delete *_manual provider stubs that the generator no longer calls (doc 12 §4.2).

Only functions still holding the untranslated stub body are deleted; translated ones are
reported so a person decides. Usage: prune-provider-stubs.py <go dir>
"""
import glob, os, re, subprocess, sys

root = sys.argv[1]
gen = {}
for f in glob.glob(os.path.join(root, "**", "*_gen_test.go"), recursive=True):
    gen.setdefault(os.path.dirname(f), []).append(open(f).read())
STUB = "return nil // not translated yet: the test fails until this returns cases"
for f in glob.glob(os.path.join(root, "**", "*_drupal_test.go"), recursive=True):
    s = open(f).read()
    used = "\n".join(gen.get(os.path.dirname(f), []))
    changed = False
    for fn in re.findall(r"(?m)^func (\w+_manual)\(\)", s):
        if "return %s()" % fn in used:
            continue
        m = re.search(r"\n// %s ports the data provider:\n(?://[^\n]*\n)*func %s\(\) \[\]testkit\.Case \{\n((?:[^\n]*\n)*?)\}\n" % (fn, fn), s)
        if m and m.group(1).strip() == STUB:
            s = s[:m.start()] + "\n" + s[m.end():]
            changed = True
            print("deleted unused provider stub", fn)
        else:
            print("warning: %s is no longer used (the provider is generated now); review and delete it" % fn)
    if changed:
        if not re.search(r"(?m)^func ", s):
            os.remove(f)  # nothing hand-written is left
            print("removed empty hand file", f)
            continue
        open(f, "w").write(s)
        # goimports drops imports the deleted stubs used; fall back to gofmt without it.
        goimports = os.path.expanduser("~/go/bin/goimports")
        if os.path.exists(goimports):
            subprocess.run([goimports, "-w", f], check=True)
        else:
            subprocess.run(["gofmt", "-w", f], check=True)
