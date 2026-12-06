-- Drupal on PostgreSQL requires pg_trgm. The test database is separate from the site.
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE DATABASE drupal_test OWNER drupal;
\connect drupal_test
CREATE EXTENSION IF NOT EXISTS pg_trgm;
