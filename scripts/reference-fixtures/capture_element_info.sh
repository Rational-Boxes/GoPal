#!/usr/bin/env bash
# Add element types to go-implentation/themes/claro/testdata/element_info_php.json:
# ElementInfoManager::getInfo() of each type named on the command line, with Claro as the
# active theme (as dump_element_info.php does), merged into the existing file.
#
# The PHP runs through `drush php:eval`, so nothing is copied into the container.
#
#   scripts/reference-fixtures/capture_element_info.sh checkbox select details
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT="$ROOT/go-implentation/themes/claro/testdata/element_info_php.json"
cd "$ROOT/reference-env"

types=""
for t in "$@"; do types="$types'$t',"; done

php="
\$theme = \\Drupal::service('theme.initialization')->getActiveThemeByName('claro');
\\Drupal::theme()->setActiveTheme(\$theme);
\$manager = \\Drupal::service('plugin.manager.element_info');
\$manager->clearCachedDefinitions();
\$results = [];
foreach ([$types] as \$type) {
  \$results[\$type] = \$manager->getInfo(\$type);
}
print json_encode(\$results, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
"
new="$(mktemp)"
docker compose exec -T drupal drush php:eval "$php" > "$new"

# Merge: the existing types keep their order, the new ones are appended.
python3 - "$OUT" "$new" <<'PY'
import json, sys
out, new = sys.argv[1], sys.argv[2]
with open(out) as f:
    data = json.load(f)
with open(new) as f:
    data.update(json.load(f))
with open(out, "w") as f:
    json.dump(data, f, indent=4, ensure_ascii=False)
PY
rm -f "$new"
echo "updated $OUT"
