package extension_test

import (
	"os"
	"path/filepath"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// coreModuleListDataProvider is FileSystemModuleDiscoveryDataProviderTrait::
// coreModuleListDataProvider(): a case per entry of the checkout's core/modules, keyed by
// its name. Without a checkout it is one case, which skips (testkit.DrupalRoot).
func coreModuleListDataProvider() []testkit.Case {
	root, ok := testkit.FindDrupalRoot()
	if !ok {
		return []testkit.Case{{Name: "no_checkout", Args: testkit.Args{""}}}
	}
	entries, err := os.ReadDir(filepath.Join(root, "core", "modules"))
	if err != nil {
		return []testkit.Case{{Name: "no_checkout", Args: testkit.Args{""}}}
	}
	var cases []testkit.Case
	for _, e := range entries {
		cases = append(cases, testkit.Case{Name: e.Name(), Args: testkit.Args{e.Name()}})
	}
	return cases
}
