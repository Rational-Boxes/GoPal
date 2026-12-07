package filesystem

import (
	"os"
	"regexp"
	"sort"
	"strings"
)

// RegexDirectory is Drupal\Component\FileSystem\RegexDirectoryIterator: the names of the
// regular files directly in dir that match re (directories are not returned), in name order.
//
// PHP's FilesystemIterator yields entries in readdir() order, which the filesystem decides;
// Gopal sorts by name so discovery order is deterministic. Like SplFileInfo::isFile(), a
// symlink counts as a file when its target is a regular file.
func RegexDirectory(dir string, re *regexp.Regexp) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !re.MatchString(e.Name()) {
			continue
		}
		info, err := os.Stat(Pathname(dir, e.Name()))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}

// Pathname is SplFileInfo::getPathname() for an entry of a FilesystemIterator over dir:
// the directory without trailing slashes, a slash, and the name.
func Pathname(dir, name string) string {
	return strings.TrimRight(dir, string(os.PathSeparator)) + string(os.PathSeparator) + name
}
