import json, sys
data = json.load(open(sys.argv[1]))
out_dir = sys.argv[2]

def lit(v, ind):
    if v is None: return 'nil'
    if v is True: return 'true'
    if v is False: return 'false'
    if isinstance(v, int): return 'int64(%d)' % v
    if isinstance(v, float): return repr(v)
    if isinstance(v, str): return json.dumps(v, ensure_ascii=False)
    if isinstance(v, list):
        if not v: return 'phparray.New()'
        return 'phparray.List(' + ', '.join(lit(x, ind) for x in v) + ')'
    if isinstance(v, dict):
        if not v: return 'phparray.New()'
        pad = '\t' * (ind + 1)
        parts = ['\n' + pad + json.dumps(k) + ', ' + lit(x, ind + 1) + ',' for k, x in v.items()]
        return 'phparray.Of(' + ''.join(parts) + '\n' + '\t' * ind + ')'
    raise TypeError(v)

for m in data:
    name, hooks = m['module'], m['hooks']
    src = ['// Code generated from Drupal 11.4.14 by dumping %s\'s hook_theme(); DO NOT EDIT.' % name,
           '// The source is %s (the Hook classes and, for system, ThemeCommonElements).' % m['path'], '',
           'package %s' % name, '',
           'import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"', '',
           '// hookTheme is %s\'s hook_theme() result.' % name,
           'func hookTheme() *phparray.Array {',
           '\treturn ' + lit(hooks, 1),
           '}', '']
    open('%s/%s/theme_hooks_gen.go' % (out_dir, name), 'w').write('\n'.join(src))
