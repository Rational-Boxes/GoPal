package theme

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/template/loader"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
)

// NewTwigEnvironment is the twig service: Drupal's loaders chained in their service priority
// order (the filesystem loader on root, the Drupal root, with a namespace per extension; then
// registryLoader, whose Registry is set once the theme registry is built), HTML autoescaping,
// Drupal's Twig extension and the sandbox with TwigSandboxPolicy, as TwigEnvironment's
// constructor adds it (its twig_sandbox_* settings overrides are not read yet). Drupal's
// string loader is not needed yet: no Gopal code renders inline templates.
func NewTwigEnvironment(root string, namespaces []loader.Namespace, registryLoader *loader.ThemeRegistryLoader, ext *coretemplate.TwigExtension) (*twig.Environment, error) {
	fsLoader, err := loader.NewFilesystemLoader(root, namespaces)
	if err != nil {
		return nil, err
	}
	env := twig.NewEnvironment(twig.NewChainLoader(fsLoader, registryLoader), twig.Options{Autoescape: "html"})
	ext.Register(env)
	env.SetSandbox(coretemplate.NewTwigSandboxPolicy(nil))
	return env, nil
}
