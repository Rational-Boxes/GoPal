package asset

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// AssetsScheme is the prefix of assets:// URIs.
const AssetsScheme = "assets://"

// AssetDumper is Drupal\Core\Asset\AssetDumper's dumpToUri(), with the assets:// stream
// wrapper mapped to a directory (the public files directory, as AssetsStream does).
type AssetDumper struct {
	// Dir is the directory assets:// stands for.
	Dir string
	// Compress is system.performance's css.compress or js.compress (by extension): also
	// write a gzencode($data, 9) copy next to the file, with ".gz" appended. Brotli copies
	// (PHP's brotli extension) are not written.
	Compress func(extension string) bool
}

// Path is the file an assets:// URI stands for. ok is false for other URIs and for
// paths that leave the directory.
func (d *AssetDumper) Path(uri string) (string, bool) {
	rest, found := strings.CutPrefix(uri, AssetsScheme)
	if !found || !fs.ValidPath(rest) || d.Dir == "" {
		return "", false
	}
	return filepath.Join(d.Dir, filepath.FromSlash(rest)), true
}

// DumpToURI is dumpToUri(): writes data to uri unless the file exists, and its gzip copy
// when compression is on. It returns the URI, or false (ok false) when a file cannot be
// written.
func (d *AssetDumper) DumpToURI(data, extension, uri string) (string, bool) {
	name, ok := d.Path(uri)
	if !ok {
		return "", false
	}
	// prepareDirectory(assets://EXT, CREATE_DIRECTORY).
	if dir, ok := d.Path(AssetsScheme + extension); ok {
		_ = os.MkdirAll(dir, 0o775)
	}
	if !fileExists(name) && saveData([]byte(data), name) != nil {
		return "", false
	}
	if d.Compress != nil && d.Compress(extension) {
		if !fileExists(name+".gz") && saveData(utility.GzEncode([]byte(data), 9), name+".gz") != nil {
			return "", false
		}
	}
	return uri, true
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// saveData is FileSystem::saveData() with FileExists::Replace: a temporary file in the
// same directory, then renamed over the destination.
func saveData(data []byte, name string) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".gopal-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o664); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), name); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}
