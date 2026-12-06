package filesystem

import "regexp"

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// RegexDirectory is Drupal\Component\FileSystem\RegexDirectoryIterator: the names of the
// regular files directly in dir that match re (directories are not returned), in name order.
func RegexDirectory(dir string, re *regexp.Regexp) ([]string, error) { return nil, nil }
