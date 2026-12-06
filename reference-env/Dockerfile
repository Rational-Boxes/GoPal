# Reference PHP environment (doc 10 Stage 0): Drupal 11.4.14 on PHP 8.4, with Drush and
# drupal/core-dev so the original PHPUnit suite can run as the oracle (doc 12 §6).
FROM drupal:11.4.14-php8.4-apache-bookworm
RUN apt-get update \
 && apt-get install -y --no-install-recommends postgresql-client git unzip \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /opt/drupal
RUN cp composer.lock /tmp/composer.lock.before \
 && composer config --no-interaction allow-plugins.php-http/discovery true \
 && composer config --no-interaction allow-plugins.phpstan/extension-installer true \
 && composer config --no-interaction allow-plugins.tbachert/spi true \
 && composer require --no-interaction --no-progress drush/drush
COPY check-lock.php /tmp/check-lock.php
# core-dev 11.4.14 needs sebastian/diff ^6 (the runtime lock has 7.0.1). Compared with the stock
# image's lock, nothing else that Drupal ships may change version.
RUN composer require --dev --no-interaction --no-progress drupal/core-dev:11.4.14 sebastian/diff:^6.0.2 \
 && php /tmp/check-lock.php /tmp/composer.lock.before composer.lock \
 && composer show --locked phpunit/phpunit | grep -m1 '^versions'
ENV PATH="/opt/drupal/vendor/bin:${PATH}"
