#!/usr/bin/env bash
# (Re)installs the reference site: Drupal 11.4.14 from the core "standard" recipe plus the page,
# article, tags and comment recipes, on PostgreSQL 16, with the
# headless modules enabled and fixed seed content. Site: http://127.0.0.1:8088
set -euo pipefail
cd "$(dirname "$0")"
docker compose up -d --build --wait
[ -f .admin-password ] || openssl rand -hex 12 > .admin-password
D() { docker compose exec -T drupal "$@"; }
D drush site:install /opt/drupal/web/core/recipes/standard -y \
  --db-url=pgsql://drupal:drupal@db:5432/drupal \
  --site-name="GoPal reference" --account-name=admin --account-pass="$(cat .admin-password)"
# A fixed, public hash salt instead of the generated one: aggregate file names are HMACs keyed
# with it, and Gopal's tests pin them (go-implentation/internal/site/aggregation_test.go).
# The reference site is local and throwaway; never reuse this value on a real site.
D chmod u+w web/sites/default/settings.php
D sed -i "s/^\$settings\['hash_salt'\] = .*/\$settings['hash_salt'] = 'gopal-reference-env-public-test-salt';/" web/sites/default/settings.php
D chmod a-w web/sites/default/settings.php
# In 11.4 content types are separate recipes (the standard recipe/profile no longer ships them).
for r in page_content_type article_content_type article_tags article_comment; do
  D drush recipe "/opt/drupal/web/core/recipes/$r"
done
D drush pm:install -y jsonapi rest serialization basic_auth
docker compose cp seed.php drupal:/tmp/seed.php
D drush php:script /tmp/seed.php
D chown -R www-data:www-data web/sites/default/files
D drush cache:rebuild
echo "Reference site ready: http://127.0.0.1:8088 (admin / see reference-env/.admin-password)"
