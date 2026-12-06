package extension

import (
	"bufio"
	"bytes"
	"context"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/action"
)

// The origins of an extension, ExtensionDiscovery::ORIGIN_*: a later origin overrides an
// extension of the same name from an earlier one.
const (
	OriginCore       = 0
	OriginProfile    = 1
	OriginSitesAll   = 2
	OriginRoot       = 3
	OriginParentSite = 4
	OriginSite       = 5
)

// NoProfileDirectory is the directory setProfileDirectoriesFromSettings() uses when the
// install profile is FALSE, so that no profile's extensions are found.
const NoProfileDirectory = "_does_not_exist_profile_CNKDSIUSYFUISEFCB"

// ProfileDirectory is one entry of $profile_directories: a profile's directory and its
// array key. The key is the profile's weight in sort(), compared as PHP compares array keys
// (numerically when both are integers, else as strings); ModuleExtensionList uses the
// profile's machine name, settings a list index.
type ProfileDirectory struct {
	Key  string
	Path string
}

// ProfileDirectories makes a list of directories keyed 0, 1, 2…
func ProfileDirectories(paths ...string) []ProfileDirectory {
	out := make([]ProfileDirectory, len(paths))
	for i, p := range paths {
		out[i] = ProfileDirectory{Key: strconv.Itoa(i), Path: p}
	}
	return out
}

// DiscoveryOptions are what ExtensionDiscovery reads from settings and the container.
type DiscoveryOptions struct {
	// SitePath is the site directory (the site.path parameter); "" means sites/default.
	SitePath string
	// ParentSite is Settings test_parent_site ("" for none).
	ParentSite string
	// ScanTests is Settings extension_discovery_scan_tests || drupal_valid_test_ua(): whether
	// tests directories are scanned by default.
	ScanTests bool
	// IgnoreDirectories is Settings file_scan_ignore_directories.
	IgnoreDirectories []string
	// ProfileDirectoriesFromSettings is setProfileDirectoriesFromSettings(): the install
	// profile's directory, [NoProfileDirectory] when there is none. nil (no container)
	// gives no directories.
	ProfileDirectoriesFromSettings func() []ProfileDirectory
}

// ExtensionDiscovery is Drupal\Core\Extension\ExtensionDiscovery: it finds the extensions
// under Drupal's root (core, sites/all, the root itself, the site directory) by their
// .info.yml files.
//
// PHP keeps scan results in a static array for the whole process; Gopal processes live
// long, so an ExtensionDiscovery keeps its own and a new one sees new files.
type ExtensionDiscovery struct {
	root        fs.FS
	parser      *InfoParser
	profileDirs []ProfileDirectory // nil is PHP's NULL: not set yet
	opts        DiscoveryOptions

	files map[scanKey]map[string][]*Extension // dir, tests → type → extensions
}

type scanKey struct {
	dir   string
	tests bool
}

// NewExtensionDiscovery is `new ExtensionDiscovery($root, $use_info_parser,
// $profile_directories, $site_path)`; nil profileDirs is NULL (taken from settings on the
// first scan of a type other than profile).
func NewExtensionDiscovery(root fs.FS, useInfoParser bool, profileDirs []ProfileDirectory, opts DiscoveryOptions) *ExtensionDiscovery {
	d := &ExtensionDiscovery{root: root, profileDirs: profileDirs, opts: opts, files: map[scanKey]map[string][]*Extension{}}
	if useInfoParser {
		d.parser = NewInfoParser(root)
	}
	return d
}

// ProfileDirectoriesValue is getProfileDirectories(); nil when not set.
func (d *ExtensionDiscovery) ProfileDirectoriesValue() []ProfileDirectory { return d.profileDirs }

// SetProfileDirectories is setProfileDirectories(); nil unsets them.
func (d *ExtensionDiscovery) SetProfileDirectories(dirs []ProfileDirectory) *ExtensionDiscovery {
	d.profileDirs = dirs
	return d
}

// SetProfileDirectoriesFromSettings is setProfileDirectoriesFromSettings().
func (d *ExtensionDiscovery) SetProfileDirectoriesFromSettings() *ExtensionDiscovery {
	d.profileDirs = []ProfileDirectory{}
	if d.opts.ProfileDirectoriesFromSettings != nil {
		d.profileDirs = append(d.profileDirs, d.opts.ProfileDirectoriesFromSettings()...)
	}
	return d
}

// Scan is scan($type) with tests included as settings say.
func (d *ExtensionDiscovery) Scan(kind string) ([]*Extension, error) {
	return d.ScanTests(kind, d.opts.ScanTests)
}

type searchDir struct {
	origin int
	dir    string
}

// ScanTests is scan($type, $include_tests): the extensions of a type (profile, module,
// theme or theme_engine), one per name, in PHP's order. An extension's "subpath" and
// "origin" dynamic properties are its directory relative to its search directory and that
// directory.
func (d *ExtensionDiscovery) ScanTests(kind string, includeTests bool) ([]*Extension, error) {
	if d.profileDirs == nil && kind != "profile" {
		d.SetProfileDirectoriesFromSettings()
	}
	site := d.opts.SitePath
	if site == "" {
		site = "sites/default"
	}
	dirs := []searchDir{{OriginCore, "core"}, {OriginSitesAll, "sites/all"}, {OriginRoot, ""}}
	if d.opts.ParentSite != "" {
		dirs = append(dirs, searchDir{OriginParentSite, d.opts.ParentSite})
	}
	dirs = append(dirs, searchDir{OriginSite, site})

	var all []*Extension
	seen := map[string]bool{} // $files += …, keyed by the file's path
	for _, sd := range dirs {
		key := scanKey{sd.dir, includeTests}
		byType, ok := d.files[key]
		if !ok {
			var err error
			if byType, err = d.scanDirectory(sd.dir, includeTests); err != nil {
				return nil, err
			}
			d.files[key] = byType
		}
		for _, e := range byType[kind] {
			if !seen[e.Pathname()] {
				seen[e.Pathname()] = true
				all = append(all, e)
			}
		}
	}
	all = d.filterByProfileDirectories(all)
	weights := map[string]int{} // array_flip($search_dirs): a later duplicate wins
	for _, sd := range dirs {
		weights[sd.dir] = sd.origin
	}
	all = d.sort(all, weights)
	return process(all), nil
}

func isProfileSubpath(e *Extension) bool {
	s, _ := e.Value("subpath").(string)
	return strings.HasPrefix(s, "profiles")
}

// filterByProfileDirectories is filterByProfileDirectories().
func (d *ExtensionDiscovery) filterByProfileDirectories(all []*Extension) []*Extension {
	if len(d.profileDirs) == 0 {
		return all
	}
	return slices.DeleteFunc(all, func(e *Extension) bool {
		if !isProfileSubpath(e) {
			return false
		}
		for _, p := range d.profileDirs {
			if strings.HasPrefix(e.Path(), p.Path) {
				return false
			}
		}
		return true
	})
}

// sort is sort(): array_multisort() by origin, then profile weight, then the Extension
// objects themselves, which PHP compares property by property: all have the same type, so
// by pathname.
func (d *ExtensionDiscovery) sort(all []*Extension, weights map[string]int) []*Extension {
	type sortKey struct {
		origin  int
		profile *string // NULL for extensions outside profiles
	}
	keys := map[*Extension]sortKey{}
	for _, e := range all {
		switch {
		case !isProfileSubpath(e):
			origin, _ := e.Value("origin").(string)
			keys[e] = sortKey{origin: weights[origin]}
		case len(d.profileDirs) == 0:
			keys[e] = sortKey{origin: OriginProfile}
		default:
			for _, p := range d.profileDirs {
				if strings.HasPrefix(e.Path(), p.Path) {
					k := p.Key
					keys[e] = sortKey{origin: OriginProfile, profile: &k}
					break
				}
			}
		}
	}
	slices.SortStableFunc(all, func(a, b *Extension) int {
		ka, kb := keys[a], keys[b]
		if ka.origin != kb.origin {
			return ka.origin - kb.origin
		}
		if c := compareProfileKeys(ka.profile, kb.profile); c != 0 {
			return c
		}
		return strings.Compare(a.Pathname(), b.Pathname())
	})
	return all
}

// compareProfileKeys compares two profile weights as PHP compares array keys or NULL. NULL
// and a key never meet in practice: within OriginProfile all weights are NULL (no profile
// directories) or all are keys.
func compareProfileKeys(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil || b == nil:
		other := a
		sign := 1
		if a == nil {
			other, sign = b, -1
		}
		if *other == "0" {
			return 0
		}
		if _, err := strconv.Atoi(*other); err == nil {
			return sign
		}
		return sign // NULL is less than any non-empty string
	}
	ia, ea := strconv.Atoi(*a)
	ib, eb := strconv.Atoi(*b)
	if ea == nil && eb == nil {
		return ia - ib
	}
	return strings.Compare(*a, *b)
}

// process is process(): keyed by name, the last of a name wins but keeps the first's place.
func process(all []*Extension) []*Extension {
	index := map[string]int{}
	var out []*Extension
	for _, e := range all {
		if i, ok := index[e.Name()]; ok {
			out[i] = e
			continue
		}
		index[e.Name()] = len(out)
		out = append(out, e)
	}
	return out
}

// skippedFolders is RecursiveExtensionFilterCallback::$skippedFolders.
var skippedFolders = []string{"src", "lib", "vendor", "assets", "css", "files", "images", "js", "misc", "templates", "includes", "fixtures", "Drupal"}

// accept is RecursiveExtensionFilterCallback::accept() for an entry at sub (relative to the
// search directory) with full path full (relative to the root).
func accept(name, sub, full string, isDir bool, skipped []string) bool {
	if name == "" || name[0] == '.' {
		return false
	}
	if isDir {
		if sub == "" {
			return name == "profiles" || name == "modules" || name == "themes"
		}
		if name == "config" {
			return strings.HasSuffix(full, "modules/config")
		}
		return !slices.Contains(skipped, name)
	}
	return strings.HasSuffix(name, ".info.yml")
}

// scanDirectory is scanDirectory(): the extensions under one search directory, by type.
func (d *ExtensionDiscovery) scanDirectory(dir string, includeTests bool) (map[string][]*Extension, error) {
	files := map[string][]*Extension{}
	base := dir
	if base == "" {
		base = "."
	}
	if fi, err := fs.Stat(d.root, base); err != nil || !fi.IsDir() {
		return files, nil
	}
	skipped := append(slices.Clone(skippedFolders), d.opts.IgnoreDirectories...)
	if !includeTests {
		skipped = append(skipped, "tests")
	}
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	var walk func(sub string) error
	walk = func(sub string) error {
		at := path.Join(base, sub)
		entries, err := fs.ReadDir(d.root, at)
		if err != nil {
			return nil // CATCH_GET_CHILD: unreadable directories are skipped
		}
		for _, entry := range entries {
			name := entry.Name()
			isDir := entry.IsDir()
			if entry.Type()&fs.ModeSymlink != 0 { // FOLLOW_SYMLINKS
				if fi, err := fs.Stat(d.root, path.Join(at, name)); err == nil {
					isDir = fi.IsDir()
				}
			}
			childSub := name
			if sub != "" {
				childSub = sub + "/" + name
			}
			if !accept(name, sub, prefix+childSub, isDir, skipped) {
				continue
			}
			if isDir {
				if err := walk(childSub); err != nil {
					return err
				}
				continue
			}
			if err := d.addFile(files, dir, prefix, sub, name); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(""); err != nil {
		return nil, err
	}
	return files, nil
}

// addFile is scanDirectory()'s loop body for one .info.yml file.
func (d *ExtensionDiscovery) addFile(files map[string][]*Extension, dir, prefix, sub, file string) error {
	name := strings.TrimSuffix(file, ".info.yml")
	if !action.IsPHPFunctionName(name) {
		return nil
	}
	pathname := prefix + file
	if sub != "" {
		pathname = prefix + sub + "/" + file
	}
	var kind string
	if d.parser == nil {
		raw, err := fs.ReadFile(d.root, pathname)
		if err != nil {
			return nil
		}
		kind = typeFromLines(raw)
	} else {
		info, err := d.parser.Parse(pathname)
		if err != nil {
			return err
		}
		if v := info.Value("type"); v != nil {
			kind = phpString(v)
		}
	}
	if kind == "" || kind == "0" { // empty($type)
		return nil
	}
	filename := name + "." + kind
	if kind == "theme_engine" {
		filename = name + ".engine"
	}
	if _, err := fs.Stat(d.root, path.Dir(pathname)+"/"+filename); err != nil {
		filename = ""
	}
	e := NewExtension(d.root, kind, pathname, filename)
	e.Set("subpath", sub)
	e.Set("origin", dir)
	files[kind] = append(files[kind], e)
	return nil
}

// isPCRESpace is PCRE's \s.
func isPCRESpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// typeFromLines is the scan without an info parser: the first line, read as fgets() does,
// that matches @^type:\s*('|")?(\w+)\1?\s*(?:\#.*)?$@ gives the type.
func typeFromLines(raw []byte) string {
	r := bufio.NewReader(bytes.NewReader(raw))
	for {
		line, err := r.ReadString('\n')
		if t := typeFromLine(line); t != "" {
			return t
		}
		if err != nil {
			return ""
		}
	}
}

func typeFromLine(line string) string {
	rest, ok := strings.CutPrefix(line, "type:")
	if !ok {
		return ""
	}
	i := 0
	for i < len(rest) && isPCRESpace(rest[i]) {
		i++
	}
	var quote byte
	if i < len(rest) && (rest[i] == '\'' || rest[i] == '"') {
		quote = rest[i]
		i++
	}
	start := i
	for i < len(rest) && isWordByte(rest[i]) {
		i++
	}
	if i == start {
		return ""
	}
	word := rest[start:i]
	if quote != 0 && i < len(rest) && rest[i] == quote {
		i++
	}
	for i < len(rest) && isPCRESpace(rest[i]) {
		i++
	}
	if i == len(rest) {
		return word
	}
	// A comment runs to the end of the line ("." stops only at the final newline, which a
	// line read up to "\n" can only have at its end).
	if rest[i] != '#' {
		return ""
	}
	return word
}

// Lister adapts ExtensionDiscovery to config.ExtensionLister: each extension with its
// directory as an fs.FS.
type Lister struct{ Discovery *ExtensionDiscovery }

var _ config.ExtensionLister = Lister{}

// Scan is ExtensionDiscovery::scan($kind) for the install storages.
func (l Lister) Scan(_ context.Context, kind string) ([]config.ExtensionFiles, error) {
	list, err := l.Discovery.Scan(kind)
	if err != nil {
		return nil, err
	}
	out := make([]config.ExtensionFiles, 0, len(list))
	for _, e := range list {
		sub, err := fs.Sub(e.Root(), e.Path())
		if err != nil {
			return nil, err
		}
		out = append(out, config.ExtensionFiles{Name: e.Name(), Files: sub})
	}
	return out, nil
}
