# Reference Drupal environment

Stock **Drupal 11.4.14** (PHP 8.4, Apache) on **PostgreSQL 16**, in Docker. It is the oracle for:

- the differential API harness (doc 11 §5; Spike C's `compare.sh`)
- running Drupal's original PHPUnit suite (doc 12 §6). `drupal/core-dev` 11.4.14 is installed (PHPUnit 11.5.58).

```sh
./install.sh                                  # (re)install the site and seed content
open http://127.0.0.1:8088                    # admin password: .admin-password (git-ignored)
docker compose exec drupal drush status
docker compose exec -w /opt/drupal/web drupal sh -c 'mkdir -p sites/simpletest && chown www-data sites/simpletest'
docker compose exec -w /opt/drupal/web drupal ../vendor/bin/phpunit -c core core/modules/ban/tests/src/Kernel   # PHPUnit: 3 tests pass
docker compose down                           # stop (add -v to drop the database)
```

- The image build **fails if adding Drush and core-dev changed any of the 68 runtime packages** of the stock image, so the site really is stock Drupal. The one exception is `sebastian/diff`, a dev-only dependency.
- In 11.4 the `standard` recipe creates no content types. `install.sh` applies the `page_content_type`, `article_content_type`, `article_tags` and `article_comment` recipes after it.
- Ports bind to 127.0.0.1 only: the site on 8088, PostgreSQL on 55432 (user, password and database `drupal`; the PHPUnit database is `drupal_test`).
