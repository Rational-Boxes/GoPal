"""Inventory a Drupal module's artifacts into project-memory.db (table module_artifacts).

Step 1 of the standard porting procedure (design-documents/09-module-porting-procedure.md).

Usage:
    python3 -I design-documents/tools/inventory_module.py <module> [--root drupal-latest] [--db project-memory.db]
    python3 -I design-documents/tools/inventory_module.py <module> --module-dir path/to/contrib/<module>

Re-running replaces the module's rows that are still 'todo' and keeps rows whose status has advanced.
"""
import argparse
import os
import re
import sqlite3

YAML_KINDS = {
    '.info.yml': 'info', '.routing.yml': 'routing', '.services.yml': 'services',
    '.permissions.yml': 'permissions', '.libraries.yml': 'libraries',
    '.links.menu.yml': 'links', '.links.task.yml': 'links', '.links.action.yml': 'links',
    '.links.contextual.yml': 'links', '.breakpoints.yml': 'info', '.layouts.yml': 'plugin',
    '.ckeditor5.yml': 'plugin', '.config_translation.yml': 'plugin', '.link_relation_types.yml': 'plugin',
    '.component.yml': 'component', '.icons.yml': 'icons', '.starterkit.yml': 'info',
    '.migrate_drupal.yml': 'migration', 'recipe.yml': 'recipe', '.field_type_categories.yml': 'info',
}
ASSET_EXTENSIONS = ('.css', '.js', '.map', '.svg', '.png', '.gif', '.jpg', '.jpeg', '.webp', '.avif', '.ico',
                    '.woff', '.woff2', '.ttf', '.otf', '.eot', '.json', '.csv', '.txt', '.md', '.html')
DEFAULT_DISPOSITION = {
    'info': 'reuse_verbatim', 'routing': 'reuse_verbatim', 'permissions': 'reuse_verbatim',
    'libraries': 'reuse_verbatim', 'links': 'reuse_verbatim', 'config_install': 'reuse_verbatim',
    'config_optional': 'reuse_verbatim', 'config_schema': 'reuse_verbatim', 'template': 'reuse_verbatim',
    'asset': 'reuse_verbatim', 'help_topic': 'reuse_verbatim', 'migration': 'skip',
    'component': 'reuse_verbatim', 'icons': 'reuse_verbatim', 'recipe': 'reuse_verbatim',
    'data_file': 'todo', 'other_file': 'reuse_verbatim',
    'services': 'port', 'schema': 'port', 'update': 'skip', 'hook_impl': 'port', 'hook_def': 'port',
    'plugin': 'port', 'plugin_type': 'port', 'entity_type': 'port', 'form': 'port', 'controller': 'port',
    'subscriber': 'port', 'access_check': 'port', 'service_class': 'port', 'test': 'port',
    # Procedural code in .module/.inc/.theme files (doc 14 §4).
    'proc_hook': 'port', 'preprocess': 'port', 'suggestions': 'port', 'callback': 'port',
    'api_function': 'port', 'helper': 'port', 'constant': 'port', 'deprecated_shim': 'skip',
}
re_hook = re.compile(r"#\[Hook\(\s*'([^']+)'")
re_plugin_attr = re.compile(r"#\[(\w+)\(\s*(?:id:\s*)?['\"]([\w:.\-]+)['\"]")
re_proc_fn = re.compile(r'^function\s+(\w+)\s*\(', re.M)
# A function with its (optional) preceding docblock and attributes.
re_fn_doc = re.compile(r'(/\*\*(?:(?!\*/).)*\*/\s*)?((?:#\[[^\]]*\]\s*)*)^function\s+(\w+)\s*\(', re.S | re.M)
re_implements = re.compile(r'Implements\s+hook_(\w+)\(\)')
re_use_instead = re.compile(r'[Uu]se\s+(.{3,160}?)\s+instead', re.S)
re_const = re.compile(r"^\s*(?:const\s+(\w+)\s*=|define\(\s*['\"](\w+)['\"])", re.M)


class Corpus:
    """Lazily loaded text of the module itself and of every other extension, for reference checks."""

    def __init__(self, module_dir, root):
        self.module_dir, self.root = module_dir, root
        self._mine = self._others = None

    @staticmethod
    def _read_tree(top, skip=None):
        chunks = []
        for d, dirnames, files in os.walk(top):
            if '/tests' in d.replace(os.sep, '/') or '/node_modules' in d.replace(os.sep, '/'):
                continue
            if skip and os.path.abspath(d).startswith(os.path.abspath(skip)):
                continue
            for f in files:
                if f.endswith(('.php', '.module', '.inc', '.install', '.theme', '.yml', '.twig')):
                    with open(os.path.join(d, f), encoding='utf-8', errors='replace') as fh:
                        chunks.append(fh.read())
        return '\n'.join(chunks)

    def mine(self):
        if self._mine is None:
            self._mine = self._read_tree(self.module_dir)
        return self._mine

    def others(self):
        if self._others is None:
            parts = [self._read_tree(os.path.join(self.root, 'core', sub), skip=self.module_dir)
                     for sub in ('modules', 'themes', 'profiles', 'lib', 'includes')
                     if os.path.isdir(os.path.join(self.root, 'core', sub))]
            self._others = '\n'.join(parts)
        return self._others


def classify_procedural(rel, src, module, corpus):
    """Yield (kind, symbol, note) for functions/constants in .module/.inc/.theme files (doc 14 §4)."""
    ext_name = os.path.basename(rel).split('.')[0]  # module or theme machine name
    for m in re_const.finditer(src):
        yield 'constant', m.group(1) or m.group(2), None
    for m in re_fn_doc.finditer(src):
        doc, attrs, fn = m.group(1) or '', m.group(2) or '', m.group(3)
        if '@deprecated' in doc:
            use = re_use_instead.search(doc)
            yield 'deprecated_shim', fn, ('port target instead: ' + ' '.join(use.group(1).split())) if use else \
                'deprecated; port only if still referenced'
            continue
        if fn.startswith('template_preprocess'):
            yield 'preprocess', fn, 'template-level preprocess for hook ' + (fn[len('template_preprocess_'):] or '(all)')
            continue
        if fn.startswith(ext_name + '_preprocess'):
            yield 'preprocess', fn, 'extension preprocess for hook ' + (fn[len(ext_name + '_preprocess_'):] or '(all)')
            continue
        if fn.startswith(ext_name + '_theme_suggestions'):
            yield 'suggestions', fn, None
            continue
        impl = re_implements.search(doc)
        if impl or 'LegacyHook' in attrs:
            yield 'proc_hook', fn, 'hook_' + impl.group(1) if impl else 'LegacyHook'
            continue
        quoted = re.compile(r"['\"](?:\\\\?[\w\\\\]*::)?" + re.escape(fn) + r"['\"]")
        if quoted.search(corpus.mine()) or quoted.search(corpus.others()):
            yield 'callback', fn, 'referenced by name in code/config/YAML: keep the exact name as the registry key'
            continue
        if re.search(r'\b' + re.escape(fn) + r'\s*\(', corpus.others()):
            yield 'api_function', fn, 'called from other extensions'
            continue
        yield 'helper', fn, None


def classify_php(rel, src, module, corpus=None):
    """Yield (kind, symbol) or (kind, symbol, note) for a PHP file."""
    parts = rel.split('/')
    if rel.endswith('.api.php'):
        for fn in re_proc_fn.findall(src):
            if fn.startswith('hook_'):
                yield 'hook_def', fn[5:]
        return
    if rel.endswith('.install'):
        for fn in re_proc_fn.findall(src):
            if fn == f'{module}_schema':
                yield 'schema', fn
            elif re.match(rf'{module}_update_\d+', fn):
                yield 'update', fn
            elif fn.endswith(('_install', '_uninstall', '_requirements')):
                yield 'hook_impl', fn[len(module) + 1:]
        return
    if rel.endswith('.post_update.php'):
        for fn in re_proc_fn.findall(src):
            yield 'update', fn
        return
    if rel.endswith(('.module', '.inc', '.theme')) or os.path.basename(rel) == 'theme-settings.php':
        yield from classify_procedural(rel, src, module, corpus)
        return
    if 'src' not in parts:
        return
    sub = parts[parts.index('src') + 1:]
    cls = os.path.splitext(parts[-1])[0]
    if sub[0] == 'Hook':
        for h in re_hook.findall(src):
            yield 'hook_impl', h
        return
    if sub[0] == 'Plugin':
        m = re_plugin_attr.search(src)
        ptype = '/'.join(sub[1:-1])
        yield ('plugin', f'{ptype}:{m.group(2)}' if m else f'{ptype}:{cls}')
        return
    if sub[0] == 'Entity':
        if re.search(r'#\[(Content|Config)EntityType', src):
            yield 'entity_type', cls
            return
    if sub[0] == 'Form' or cls.endswith('Form'):
        yield 'form', cls
        return
    if sub[0] == 'Controller':
        yield 'controller', cls
        return
    if sub[0] == 'EventSubscriber' or 'EventSubscriberInterface' in src:
        yield 'subscriber', cls
        return
    if sub[0] == 'Access' or 'AccessInterface' in src:
        yield 'access_check', cls
        return
    if 'extends DefaultPluginManager' in src:
        yield 'plugin_type', cls
        return
    yield 'service_class', cls


def inventory(module_dir, module, corpus):
    """Yield (kind, source_path, symbol, note) for every artifact in the extension directory."""
    for dirpath, dirnames, filenames in os.walk(module_dir):
        rel_dir = os.path.relpath(dirpath, module_dir)
        if 'tests' in rel_dir.split(os.sep):
            continue  # tests (incl. nested submodules' tests) are tracked in drupal_tests
        for fn in sorted(filenames):
            rel = os.path.normpath(os.path.join(rel_dir, fn)).replace(os.sep, '/')
            path = os.path.join(dirpath, fn)
            rel_cfg = '/' + rel  # also match nested submodules: modules/<sub>/config/...
            if '/config/install/' in rel_cfg:
                yield 'config_install', rel, fn, None
            elif '/config/optional/' in rel_cfg:
                yield 'config_optional', rel, fn, None
            elif '/config/schema/' in rel_cfg:
                yield 'config_schema', rel, fn, None
            elif rel.startswith(('migrations/', 'src/Plugin/migrate')):
                yield 'migration', rel, fn, None
            elif rel.startswith('help_topics/'):
                yield 'help_topic', rel, fn, None
            elif fn.endswith(('.html.twig', '.twig')):
                yield 'template', rel, fn, None
            elif fn.endswith(ASSET_EXTENSIONS):
                yield 'asset', rel, fn, None
            elif any(fn.endswith(sfx) for sfx in YAML_KINDS):
                kind = next(k for s, k in YAML_KINDS.items() if fn.endswith(s))
                yield kind, rel, fn, None
            elif fn.endswith(('.php', '.module', '.install', '.inc', '.theme')):
                with open(path, encoding='utf-8', errors='replace') as f:
                    src = f.read()
                found = False
                for item in classify_php(rel, src, module, corpus):
                    found = True
                    kind, sym, note = (item + (None,))[:3]
                    yield kind, rel, sym, note
                if not found:
                    yield 'service_class', rel, fn, None
            elif fn.endswith(('.yml', '.yaml')):
                yield 'data_file', rel, fn, 'unclassified YAML: check doc 14 §2 format table'
            else:
                yield 'other_file', rel, fn, 'non-PHP file: reuse verbatim unless doc 14 §2 says otherwise'


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('module')
    ap.add_argument('--root', default='drupal-latest')
    ap.add_argument('--db', default='project-memory.db')
    ap.add_argument('--module-dir', help='explicit extension directory (contrib module, or a theme)')
    ap.add_argument('--theme', action='store_true', help='look in core/themes instead of core/modules')
    a = ap.parse_args()
    mdir = a.module_dir or os.path.join(a.root, 'core', 'themes' if a.theme else 'modules', a.module)
    if not os.path.isdir(mdir):
        raise SystemExit(f'no such extension dir: {mdir}')
    db = sqlite3.connect(a.db)
    if a.theme or os.path.exists(os.path.join(mdir, a.module + '.theme')):
        db.execute("INSERT OR IGNORE INTO modules(name, origin, notes) VALUES (?, 'theme', 'theme (doc 14)')",
                   (a.module,))
    db.execute("DELETE FROM module_artifacts WHERE module=? AND status='todo'", (a.module,))
    kept = {(k, p, s) for k, p, s in db.execute(
        'SELECT kind, source_path, symbol FROM module_artifacts WHERE module=?', (a.module,))}
    corpus = Corpus(mdir, a.root)
    n = 0
    for kind, rel, sym, note in inventory(mdir, a.module, corpus):
        if (kind, rel, sym) in kept:
            continue
        db.execute('INSERT INTO module_artifacts(module, kind, source_path, symbol, disposition, notes) '
                   'VALUES (?,?,?,?,?,?)', (a.module, kind, rel, sym, DEFAULT_DISPOSITION.get(kind, 'todo'), note))
        n += 1
    db.execute("UPDATE modules SET status='analyzed', updated=datetime('now') WHERE name=? AND status='not_started'",
               (a.module,))
    db.commit()
    print(f'{a.module}: {n} artifacts recorded')
    for row in db.execute('SELECT kind, disposition, count(*) FROM module_artifacts WHERE module=? '
                          'GROUP BY kind, disposition ORDER BY kind', (a.module,)):
        print('  %-16s %-15s %d' % row)


if __name__ == '__main__':
    main()
