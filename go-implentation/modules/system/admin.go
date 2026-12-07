package system

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

func t(s string) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
}

// adminManipulators are the manipulators of the admin blocks: checkAccess, then
// generateIndexAndSort.
var adminManipulators = []menu.ManipulatorSpec{
	{Callable: "menu.default_tree_manipulators:checkAccess"},
	{Callable: "menu.default_tree_manipulators:generateIndexAndSort"},
}

// SystemManager is Drupal\system\SystemManager: the administrative blocks.
type SystemManager struct {
	MenuTree menu.MenuLinkTreeInterface
	// ActiveTrail is menu.active_trail of the request.
	ActiveTrail func(ctx context.Context) menu.MenuActiveTrailInterface
	// Requirements is checkRequirements(): whether hook_requirements() reports an error.
	// hook_requirements() is not ported; nil reports none.
	Requirements func(ctx context.Context) (bool, error)
}

// CheckRequirements is checkRequirements().
func (m *SystemManager) CheckRequirements(ctx context.Context) (bool, error) {
	if m.Requirements == nil {
		return false, nil
	}
	return m.Requirements(ctx)
}

// GetBlockContents is getBlockContents(): the admin block of the current route's link in the
// admin menu.
func (m *SystemManager) GetBlockContents(ctx context.Context) (*phparray.Array, error) {
	// We hard-code the menu name here since otherwise a link in the tools menu or elsewhere
	// could give us a blank block.
	var link menu.MenuLink
	if m.ActiveTrail != nil {
		var err error
		if link, err = m.ActiveTrail(ctx).GetActiveLink(ctx, "admin"); err != nil {
			return nil, err
		}
	}
	if link != nil {
		content, err := m.GetAdminBlock(ctx, link)
		if err != nil {
			return nil, err
		}
		if content.Len() > 0 {
			return phparray.Of("#theme", "admin_block_content", "#content", content), nil
		}
	}
	return phparray.Of("#markup", t("You do not have any administrative items.")), nil
}

// GetAdminBlock is getAdminBlock(): the accessible links below instance, sorted.
func (m *SystemManager) GetAdminBlock(ctx context.Context, instance menu.MenuLink) (*phparray.Array, error) {
	content := phparray.New()
	// Only find the children of this link.
	parameters := menu.NewMenuTreeParameters()
	parameters.SetRoot(instance.PluginID()).ExcludeRoot().SetTopLevelOnly().OnlyEnabledLinks()
	tree, err := m.MenuTree.Load(ctx, "", parameters)
	if err != nil {
		return nil, err
	}
	if tree, err = m.MenuTree.Transform(ctx, tree, adminManipulators); err != nil {
		return nil, err
	}
	for key, v := range tree.All() {
		element, ok := v.(*menu.MenuLinkTreeElement)
		// Only render accessible links.
		if !ok || element.Access == nil || !element.Access.IsAllowed() {
			// @todo Bubble cacheability metadata of both accessible and inaccessible links.
			continue
		}
		link := element.Link
		u, err := link.URLObject(ctx, true)
		if err != nil {
			return nil, err
		}
		content.Set(key, phparray.Of(
			"title", link.Title(),
			"options", link.Options(),
			"description", link.Description(),
			"url", u,
		))
	}
	return phparray.Ksort(content), nil
}

// SystemController is the part of Drupal\system\Controller\SystemController that lists
// administrative links: overview() and systemAdminMenuBlockPage().
type SystemController struct {
	SystemManager *SystemManager
	MenuLinkTree  menu.MenuLinkTreeInterface
	// HasPermission is currentUser()->hasPermission().
	HasPermission func(ctx context.Context, permission string) bool
	// AddError is messenger()->addError(); StatusURL Url::fromRoute('system.status').
	AddError  func(ctx context.Context, message any)
	StatusURL func(ctx context.Context) (string, error)
}

// Overview is overview($link_id): a page of admin blocks, one per link below linkID.
func (c *SystemController) Overview(ctx context.Context, linkID string) (*phparray.Array, error) {
	// Check for status report errors.
	if c.HasPermission != nil && c.HasPermission(ctx, "administer site configuration") {
		failed, err := c.SystemManager.CheckRequirements(ctx)
		if err != nil {
			return nil, err
		}
		if failed && c.AddError != nil && c.StatusURL != nil {
			status, err := c.StatusURL(ctx)
			if err != nil {
				return nil, err
			}
			c.AddError(ctx, stringtranslation.NewTranslatableMarkup(`One or more problems were detected with your Drupal installation. Check the <a href=":status">status report</a> for more information.`, map[string]any{":status": status}, nil, nil))
		}
	}
	// Load all menu links below it.
	parameters := menu.NewMenuTreeParameters()
	parameters.SetRoot(linkID).ExcludeRoot().SetTopLevelOnly().OnlyEnabledLinks()
	tree, err := c.MenuLinkTree.Load(ctx, "", parameters)
	if err != nil {
		return nil, err
	}
	if tree, err = c.MenuLinkTree.Transform(ctx, tree, adminManipulators); err != nil {
		return nil, err
	}
	accessCacheability := cache.NewCacheableMetadata()
	blocks := phparray.New()
	for key, v := range tree.All() {
		element, ok := v.(*menu.MenuLinkTreeElement)
		if !ok || element.Access == nil {
			continue
		}
		accessCacheability = accessCacheability.Merge(cache.CreateFromObject(element.Access))
		// Only render accessible links.
		if !element.Access.IsAllowed() {
			continue
		}
		link := element.Link
		content, err := c.SystemManager.GetAdminBlock(ctx, link)
		if err != nil {
			return nil, err
		}
		if content.Len() > 0 {
			blocks.Set(key, phparray.Of(
				"title", link.Title(),
				"description", link.Description(),
				"content", phparray.Of("#theme", "admin_block_content", "#content", content),
			))
		}
	}
	var build *phparray.Array
	if blocks.Len() > 0 {
		build = phparray.Of("#theme", "admin_page", "#blocks", phparray.Ksort(blocks))
	} else {
		build = phparray.Of("#markup", t("You do not have any administrative items."))
	}
	menu.ApplyCacheability(accessCacheability, build)
	return build, nil
}

// SystemAdminMenuBlockPage is systemAdminMenuBlockPage().
func (c *SystemController) SystemAdminMenuBlockPage(ctx context.Context) (*phparray.Array, error) {
	return c.SystemManager.GetBlockContents(ctx)
}

// AdminPreprocess is the part of SystemAdminThemePreprocess the admin pages use.
type AdminPreprocess struct {
	// CompactMode is system_admin_compact_mode().
	CompactMode func(ctx context.Context) bool
	// Links is link_generator, for Link::toString().
	Links *routing.LinkGenerator
}

// Callables are the initial preprocess callbacks by their PHP names.
func (p *AdminPreprocess) Callables() map[string]theme.PreprocessFunc {
	return map[string]theme.PreprocessFunc{
		`Drupal\system\Theme\SystemAdminThemePreprocess:preprocessAdminBlockContent`: p.PreprocessAdminBlockContent,
		`Drupal\system\Theme\SystemAdminThemePreprocess:preprocessAdminPage`:         PreprocessAdminPage,
	}
}

// PreprocessAdminBlockContent is preprocessAdminBlockContent(): each item's link, and its
// description unless the compact mode is on.
func (p *AdminPreprocess) PreprocessAdminBlockContent(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	content, ok := variables.Value("content").(*phparray.Array)
	if !ok || content.Len() == 0 {
		return nil
	}
	compact := p.CompactMode != nil && p.CompactMode(ctx)
	variables.Set("compact", compact)
	content = content.Copy()
	for key, v := range content.All() {
		item, ok := v.(*phparray.Array)
		if !ok {
			return fmt.Errorf("system: admin_block_content item %v is not an array", key)
		}
		item = item.Copy()
		u, ok := item.Value("url").(*routing.URL)
		if !ok {
			return fmt.Errorf("system: admin_block_content item %v has no URL", key)
		}
		link, err := routing.LinkFromTextAndURL(item.Value("title"), u).ToString(ctx, p.Links)
		if err != nil {
			return err
		}
		item.Set("link", link)
		if description := item.Value("description"); !compact && phparray.ToBool(description) {
			item.Set("description", phparray.Of("#markup", description))
		} else {
			item.Set("description", false)
		}
		content.Set(key, item)
	}
	variables.Set("content", content)
	return nil
}

// PreprocessAdminPage is preprocessAdminPage(): the compact link and the blocks in left and
// right containers.
func PreprocessAdminPage(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	variables.Set("system_compact_link", phparray.Of("#type", "system_compact_link"))
	containers := phparray.New()
	stripe := 0
	blocks, _ := variables.Value("blocks").(*phparray.Array)
	if blocks == nil {
		blocks = phparray.New()
	}
	for _, v := range blocks.Values() {
		block, ok := v.(*phparray.Array)
		if !ok {
			continue
		}
		content, _ := block.Value("content").(*phparray.Array)
		if content == nil || !phparray.ToBool(nonEmpty(content.Value("#content"))) {
			continue
		}
		block = block.Copy()
		if !phparray.ToBool(block.Value("position")) {
			// Perform automatic striping.
			stripe++
			if stripe%2 == 1 {
				block.Set("position", "left")
			} else {
				block.Set("position", "right")
			}
		}
		position := block.Value("position")
		container, _ := containers.Value(position).(*phparray.Array)
		if container == nil {
			container = phparray.New()
			containers.Set(position, container)
		}
		list, _ := container.Value("blocks").(*phparray.Array)
		if list == nil {
			list = phparray.New()
			container.Set("blocks", list)
		}
		list.Append(phparray.Of("#theme", "admin_block", "#block", block))
	}
	variables.Set("containers", containers)
	return nil
}

// nonEmpty is the value for empty(): an empty array is falsy.
func nonEmpty(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Len() > 0
	}
	return v
}
