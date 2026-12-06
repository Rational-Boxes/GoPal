package config

import (
	"context"
	"io/fs"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Directories of default configuration inside an extension (InstallStorage constants).
const (
	InstallDirectory  = "config/install"
	OptionalDirectory = "config/optional"
	SchemaDirectory   = "config/schema"
)

// ExtensionFiles is an extension found by discovery: its machine name and its files (the
// module's embedded FS, rooted at the extension's directory; doc 03).
type ExtensionFiles struct {
	Name  string
	Files fs.FS
}

// ExtensionLister is the part of ExtensionDiscovery the install storages use. Scan is
// scan($type) for "module", "theme" or "profile": every extension of that type available
// to the site, in discovery order. core/extension provides it.
type ExtensionLister interface {
	Scan(ctx context.Context, kind string) ([]ExtensionFiles, error)
}

// folder is where one object's file is: an FS and the directory in it.
type folder struct {
	files fs.FS
	dir   string
}

// folderList is an ordered name => folder map with PHP's array semantics.
type folderList struct {
	names []string
	byKey map[string]folder
}

func newFolderList() *folderList { return &folderList{byKey: map[string]folder{}} }

// set is $folders[$name] = $folder: a new name goes last, an existing one keeps its place.
func (l *folderList) set(name string, f folder) {
	if _, ok := l.byKey[name]; !ok {
		l.names = append(l.names, name)
	}
	l.byKey[name] = f
}

// union is $this += $other: names already present win.
func (l *folderList) union(other *folderList) {
	for _, n := range other.names {
		if _, ok := l.byKey[n]; !ok {
			l.set(n, other.byKey[n])
		}
	}
}

// InstallStorage is Drupal\Core\Config\InstallStorage and, when made with
// NewExtensionInstallStorage, ExtensionInstallStorage: the read-only default configuration
// shipped by core and the extensions, from their config/install (or config/optional, or
// config/schema) directories. Writes fail with ErrStorage. Safe for concurrent use; the
// list of files is read once (Reset forgets it).
type InstallStorage struct {
	core       fs.FS // Drupal's core directory: core/config/install etc.
	lister     ExtensionLister
	directory  string
	collection string
	profile    string

	// ExtensionInstallStorage: the active storage whose core.extension says what is
	// installed; nil for InstallStorage, which reads every available extension.
	active         Storage
	includeProfile bool

	mu      sync.Mutex
	folders *folderList
}

var _ Storage = (*InstallStorage)(nil)

// NewInstallStorage is `new InstallStorage($directory, $collection)`; profile is
// \Drupal::installProfile() ("" for none).
func NewInstallStorage(core fs.FS, lister ExtensionLister, profile, directory, collection string) *InstallStorage {
	return &InstallStorage{core: core, lister: lister, profile: profile, directory: directory, collection: collection}
}

// NewExtensionInstallStorage is `new ExtensionInstallStorage($config_storage, $directory,
// $collection, $include_profile, $profile)`: only the installed extensions are read.
func NewExtensionInstallStorage(active Storage, core fs.FS, lister ExtensionLister, directory, collection string, includeProfile bool, profile string) *InstallStorage {
	s := NewInstallStorage(core, lister, profile, directory, collection)
	s.active, s.includeProfile = active, includeProfile
	return s
}

// collectionDir is getCollectionDirectory() inside an extension's files.
func (s *InstallStorage) collectionDir() string {
	return collectionDirectory(s.directory, s.collection)
}

// componentNames is getComponentNames(): the objects in each extension's directory.
func (s *InstallStorage) componentNames(list []ExtensionFiles) *folderList {
	out := newFolderList()
	for _, e := range list {
		s.addNames(out, e.Files, s.collectionDir())
	}
	return out
}

// coreNames is getCoreNames().
func (s *InstallStorage) coreNames() *folderList {
	out := newFolderList()
	s.addNames(out, s.core, s.collectionDir())
	return out
}

func (s *InstallStorage) addNames(out *folderList, files fs.FS, dir string) {
	if files == nil {
		return
	}
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return
	}
	for _, n := range yamlFileNames(entries, "") {
		out.set(n, folder{files: files, dir: dir})
	}
}

// allFolders is getAllFolders(). The caller holds the lock.
func (s *InstallStorage) allFolders(ctx context.Context) (*folderList, error) {
	if s.folders != nil {
		return s.folders, nil
	}
	var folders *folderList
	var err error
	if s.active == nil {
		folders, err = s.availableFolders(ctx)
	} else {
		folders, err = s.installedFolders(ctx)
	}
	if err != nil {
		return nil, err
	}
	s.folders = folders
	return folders, nil
}

// availableFolders is InstallStorage::getAllFolders(): core, the install profile, then
// every module and theme.
func (s *InstallStorage) availableFolders(ctx context.Context) (*folderList, error) {
	folders := s.coreNames()
	if s.profile != "" {
		profiles, err := s.lister.Scan(ctx, "profile")
		if err != nil {
			return nil, err
		}
		for _, p := range profiles {
			if p.Name == s.profile {
				folders.union(s.componentNames([]ExtensionFiles{p}))
				break
			}
		}
	}
	for _, kind := range []string{"module", "theme"} {
		list, err := s.lister.Scan(ctx, kind)
		if err != nil {
			return nil, err
		}
		folders.union(s.componentNames(list))
	}
	return folders, nil
}

// installedFolders is ExtensionInstallStorage::getAllFolders(): core, the installed modules
// (in core.extension order, the profile left out) and themes, then the profile first when
// it is included.
func (s *InstallStorage) installedFolders(ctx context.Context) (*folderList, error) {
	folders := s.coreNames()
	extensions, err := s.active.Read(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	installed := func(kind string) (*folderList, error) {
		names, _ := extensions.Value(kind).(*phparray.Array)
		if names.Len() == 0 {
			return newFolderList(), nil
		}
		scan, err := s.lister.Scan(ctx, kind)
		if err != nil {
			return nil, err
		}
		byName := map[string]ExtensionFiles{}
		for _, e := range scan {
			byName[e.Name] = e
		}
		var list []ExtensionFiles
		for _, k := range names.Keys() {
			name := phpKeyString(k)
			if kind == "module" && name == s.profile {
				continue
			}
			if e, ok := byName[name]; ok {
				list = append(list, e)
			}
		}
		return s.componentNames(list), nil
	}
	for _, kind := range []string{"module", "theme"} {
		names, err := installed(kind)
		if err != nil {
			return nil, err
		}
		folders.union(names)
	}
	if s.includeProfile && s.profile != "" {
		profiles, err := s.lister.Scan(ctx, "profile")
		if err != nil {
			return nil, err
		}
		for _, p := range profiles {
			if p.Name == s.profile {
				withProfile := s.componentNames([]ExtensionFiles{p})
				withProfile.union(folders)
				folders = withProfile
				break
			}
		}
	}
	return folders, nil
}

func (s *InstallStorage) lookup(ctx context.Context, name string) (folder, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	folders, err := s.allFolders(ctx)
	if err != nil {
		return folder{}, false, err
	}
	f, ok := folders.byKey[name]
	return f, ok, nil
}

// FilePath is getFilePath(): the object's file inside its extension's files; ErrStorage
// when no extension has it.
func (s *InstallStorage) FilePath(ctx context.Context, name string) (string, error) {
	f, ok, err := s.lookup(ctx, name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errorf(ErrStorage, "Missing configuration file: %s", name)
	}
	return joinFS(f.dir, name+"."+FileExtension), nil
}

// Exists is exists().
func (s *InstallStorage) Exists(ctx context.Context, name string) (bool, error) {
	_, ok, err := s.lookup(ctx, name)
	return ok, err
}

// Read is read(): nil when no extension has the object.
func (s *InstallStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	f, ok, err := s.lookup(ctx, name)
	if err != nil || !ok {
		return nil, err
	}
	file := joinFS(f.dir, name+"."+FileExtension)
	raw, err := fs.ReadFile(f.files, file)
	if err != nil {
		return nil, err
	}
	return decodeConfigFile(name, file, raw)
}

// ReadMultiple is readMultiple(): missing and empty objects are left out.
func (s *InstallStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	return readEach(ctx, s, names)
}

// ListAll is listAll(): in the order the folders were found.
func (s *InstallStorage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	folders, err := s.allFolders(ctx)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, n := range folders.names {
		if strings.HasPrefix(n, prefix) {
			out = append(out, n)
		}
	}
	return out, nil
}

// Write is write(): not allowed.
func (s *InstallStorage) Write(context.Context, string, *phparray.Array) (bool, error) {
	return false, errorf(ErrStorage, "Write operation is not allowed.")
}

// Delete is delete(): not allowed.
func (s *InstallStorage) Delete(context.Context, string) (bool, error) {
	return false, errorf(ErrStorage, "Delete operation is not allowed.")
}

// Rename is rename(): not allowed.
func (s *InstallStorage) Rename(context.Context, string, string) (bool, error) {
	return false, errorf(ErrStorage, "Rename operation is not allowed.")
}

// DeleteAll is deleteAll(): not allowed.
func (s *InstallStorage) DeleteAll(context.Context, string) (bool, error) {
	return false, errorf(ErrStorage, "Delete operation is not allowed.")
}

// CreateCollection is createCollection(): the same extensions, another collection's
// directory (config/install/language/fr for "language.fr").
func (s *InstallStorage) CreateCollection(collection string) Storage {
	c := NewInstallStorage(s.core, s.lister, s.profile, s.directory, collection)
	c.active, c.includeProfile = s.active, s.includeProfile
	return c
}

// CollectionName is getCollectionName().
func (s *InstallStorage) CollectionName() string { return s.collection }

// AllCollectionNames is the inherited FileStorage::getAllCollectionNames(). PHP looks for
// the relative directory (config/install) from Drupal's root, where it does not exist, so
// the result is always empty; the config installer finds collections another way.
func (s *InstallStorage) AllCollectionNames(context.Context) ([]string, error) {
	return []string{}, nil
}

// Reset is reset(): the file list is read again on next use.
func (s *InstallStorage) Reset() {
	s.mu.Lock()
	s.folders = nil
	s.mu.Unlock()
}
