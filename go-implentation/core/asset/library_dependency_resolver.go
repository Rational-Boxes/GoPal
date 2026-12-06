package asset

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// LibraryDependencyResolver is Drupal\Core\Asset\LibraryDependencyResolver.
type LibraryDependencyResolver struct {
	Discovery LibraryFinder

	mu sync.Mutex
	// librariesDependencies memoizes doGetDependencies([$library]).
	librariesDependencies map[string][]string
}

// NewLibraryDependencyResolver is new LibraryDependencyResolver($library_discovery).
func NewLibraryDependencyResolver(discovery LibraryFinder) *LibraryDependencyResolver {
	return &LibraryDependencyResolver{Discovery: discovery}
}

// LibrariesWithDependencies is getLibrariesWithDependencies(): the libraries and their
// dependencies, each dependency before the libraries that need it.
func (r *LibraryDependencyResolver) LibrariesWithDependencies(ctx context.Context, libraries []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, library := range libraries {
		r.mu.Lock()
		deps, ok := r.librariesDependencies[library]
		r.mu.Unlock()
		if !ok {
			var err error
			if deps, err = r.doGetDependencies(ctx, []string{library}, nil, map[string]bool{}); err != nil {
				return nil, err
			}
			r.mu.Lock()
			if r.librariesDependencies == nil {
				r.librariesDependencies = map[string][]string{}
			}
			r.librariesDependencies[library] = deps
			r.mu.Unlock()
		}
		// $return += ...: keys (the library names) already present keep their place.
		for _, d := range deps {
			if !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out, nil
}

// doGetDependencies is doGetDependencies(). final is the ordered result, in its set.
// Deviation: PHP recurses forever on a dependency cycle; Gopal stops at a library already
// being resolved.
func (r *LibraryDependencyResolver) doGetDependencies(ctx context.Context, unresolved []string, final []string, in map[string]bool) ([]string, error) {
	for _, library := range unresolved {
		if in[library] {
			continue
		}
		in[library] = true
		extension, name, _ := strings.Cut(library, "/")
		definition, err := r.Discovery.LibraryByName(ctx, extension, name)
		if err != nil {
			return nil, err
		}
		if deps, ok := definition.Value("dependencies").(*phparray.Array); ok && deps.Len() > 0 {
			var list []string
			for _, d := range deps.All() {
				list = append(list, fmt.Sprint(d))
			}
			if final, err = r.doGetDependencies(ctx, list, final, in); err != nil {
				return nil, err
			}
		}
		final = append(final, library)
	}
	return final, nil
}

// MinimalRepresentativeSubset is getMinimalRepresentativeSubset(): the libraries that are not
// a dependency of another of them.
func (r *LibraryDependencyResolver) MinimalRepresentativeSubset(ctx context.Context, libraries []string) ([]string, error) {
	seen := map[string]bool{}
	for _, l := range libraries {
		if seen[l] {
			return nil, newError(ErrAssertion, "$libraries can't contain duplicate items.")
		}
		seen[l] = true
	}
	all := map[string]bool{}
	for _, library := range libraries {
		withDeps, err := r.LibrariesWithDependencies(ctx, []string{library})
		if err != nil {
			return nil, err
		}
		for _, d := range withDeps {
			if d != library {
				all[d] = true
			}
		}
	}
	out := []string{}
	for _, l := range libraries {
		if !all[l] {
			out = append(out, l)
		}
	}
	return out, nil
}

// diffStrings is array_values(array_diff($a, $b)).
func diffStrings(a, b []string) []string {
	out := []string{}
	for _, s := range a {
		if !slices.Contains(b, s) {
			out = append(out, s)
		}
	}
	return out
}
