// Package pathalias is Drupal's path_alias module (core/modules/path_alias). Ported so far:
// the alias path processor.
package pathalias

import (
	"context"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// AliasManager is the part of AliasManagerInterface the path processor uses.
type AliasManager interface {
	// AliasByPath is getAliasByPath(): the path's alias, or the path; langcode "" is NULL
	// (the current language).
	AliasByPath(ctx context.Context, path, langcode string) string
}

// InboundAliasManager is the part of AliasManagerInterface the inbound path processor uses.
type InboundAliasManager interface {
	// PathByAlias is getPathByAlias(): the system path of an alias, or the alias; langcode ""
	// is NULL (the current language).
	PathByAlias(ctx context.Context, alias, langcode string) string
}

// AliasPathProcessor is Drupal\path_alias\PathProcessor\AliasPathProcessor.
type AliasPathProcessor struct {
	AliasManager AliasManager
}

var _ routing.OutboundPathProcessor = (*AliasPathProcessor)(nil)

// NewAliasPathProcessor is new AliasPathProcessor().
func NewAliasPathProcessor(aliasManager AliasManager) *AliasPathProcessor {
	return &AliasPathProcessor{AliasManager: aliasManager}
}

// ProcessOutbound is processOutbound(): the path's alias, unless options["alias"] is set.
func (p *AliasPathProcessor) ProcessOutbound(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
	if !phparray.ToBool(options.Value("alias")) {
		langcode := ""
		if l, ok := options.Value("language").(interface{ ID() string }); ok {
			langcode = l.ID()
		}
		path = p.AliasManager.AliasByPath(ctx, path, langcode)
		// Ensure the resulting path has at most one leading slash, to prevent it becoming an
		// external URL without a protocol like //example.com.
		if strings.HasPrefix(path, "//") {
			path = "/" + strings.TrimLeft(path, "/")
		}
	}
	return path
}

// ProcessInbound is processInbound(): the system path of the alias. An alias manager that is
// not an InboundAliasManager leaves the path as it is.
func (p *AliasPathProcessor) ProcessInbound(ctx context.Context, path string, _ *routing.Request) (string, error) {
	// adapt: AliasManager only has getAliasByPath() (the outbound half Gopal ported first);
	// getPathByAlias() is the optional InboundAliasManager.
	if m, ok := p.AliasManager.(InboundAliasManager); ok {
		path = m.PathByAlias(ctx, path, "")
	}
	return path, nil
}
