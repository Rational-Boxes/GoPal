package asset

import (
	"io/fs"
	"path"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// AssetGroupHasher is Drupal\Core\Asset\AssetGroupSetHashTrait: the hash in an aggregate's
// file name, shared by the collection optimizers (which name the file) and the asset
// controllers (which check the name).
type AssetGroupHasher struct {
	// Root is the Drupal root: PHP's file_exists() and hash_file() of the assets' data
	// are relative to it (the working directory).
	Root fs.FS
	// HashSalt is Settings::getHashSalt().
	HashSalt string
}

// GenerateHash is generateHash(): Crypt::hmacBase64() of serialize() of the group's type,
// group, media and browsers and of its items without those keys and weight, each item's
// version replaced by the xxh64 hash of its file when the file exists.
func (h *AssetGroupHasher) GenerateHash(group *phparray.Array) (string, error) {
	groupKeys := []string{"type", "group", "media", "browsers"}
	isGroupKey := func(k any) bool {
		for _, g := range groupKeys {
			if k == g {
				return true
			}
		}
		return false
	}
	assetGroup := phparray.New()
	// array_intersect_key($group, $group_keys) keeps $group's order.
	for k, v := range group.All() {
		if isGroupKey(k) {
			assetGroup.Set(k, v)
		}
	}
	items := phparray.New()
	assetGroup.Set("items", items)
	groupItems, _ := group.Value("items").(*phparray.Array)
	if groupItems != nil {
		for key, a := range groupItems.All() {
			asset, _ := a.(*phparray.Array)
			normalized := phparray.New()
			if asset != nil {
				for k, v := range asset.All() {
					if !isGroupKey(k) && k != "weight" {
						normalized.Set(k, v)
					}
				}
			}
			if version, ok := h.hashFile(phparray.ScalarString(at(asset, "data"))); ok {
				normalized.Set("version", version)
			} else {
				normalized.Set("version", at(asset, "version"))
			}
			items.Set(key, normalized)
		}
	}
	serialized, err := serialization.PHPSerialize(phparray.Of("asset_group", assetGroup))
	if err != nil {
		return "", err
	}
	return utility.HmacBase64(serialized, h.HashSalt), nil
}

// hashFile is file_exists($data) ? hash_file('xxh64', $data) : ...: ok is false when the
// file does not exist. hash_file() of something that exists but cannot be read (a
// directory) is FALSE.
func (h *AssetGroupHasher) hashFile(name string) (any, bool) {
	if h.Root == nil || name == "" {
		return nil, false
	}
	name = path.Clean(name)
	if !fs.ValidPath(name) {
		return nil, false
	}
	info, err := fs.Stat(h.Root, name)
	if err != nil {
		return nil, false
	}
	if info.IsDir() {
		return false, true
	}
	b, err := fs.ReadFile(h.Root, name)
	if err != nil {
		return false, true
	}
	return utility.HashXXH64(b), true
}
