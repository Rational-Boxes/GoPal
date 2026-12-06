package block

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// Block is a block config entity (block.block.*): a plugin placed in a theme's region.
type Block struct {
	ID       string
	Theme    string
	Region   string
	Weight   int64
	Plugin   string
	Status   bool
	Settings *phparray.Array
	// Visibility conditions are not ported; a block with any is skipped.
	Visibility *phparray.Array
}

// Label is label(): the settings label.
func (b *Block) Label() string { return phparray.ScalarString(b.Settings.Value("label")) }

// Page is what the page variant gives the blocks: the main content and the page title.
type Page struct {
	MainContent *phparray.Array
	Title       any
}

// Plugin is a block plugin (BlockPluginInterface).
type Plugin struct {
	// Provider is the plugin's provider, for the configuration's provider key.
	Provider string
	// DefaultConfiguration is defaultConfiguration().
	DefaultConfiguration func() *phparray.Array
	// Build is build(): the block's content. page is nil for blocks rendered lazily.
	Build func(ctx context.Context, block *Block, page *Page) (*phparray.Array, error)
	// MainContent and Title mark MainContentBlockPluginInterface and TitleBlockPluginInterface
	// plugins, which get the page's main content or title and are not rendered lazily.
	MainContent, Title bool
	// Messages marks MessagesBlockPluginInterface.
	Messages bool
	// CreatePlaceholder is createPlaceholder().
	CreatePlaceholder bool
	// Access is blockAccess(); nil allows.
	Access func(ctx context.Context, block *Block) (bool, error)
}

// Configuration is getConfiguration(): the block's settings over the plugin's defaults
// (BlockPluginTrait::baseConfigurationDefaults() and defaultConfiguration()).
func (p *Plugin) Configuration(b *Block) *phparray.Array {
	conf := phparray.Of("id", b.Plugin, "label", "", "label_display", "visible", "provider", p.Provider)
	if p.DefaultConfiguration != nil {
		for k, v := range p.DefaultConfiguration().All() {
			conf.Set(k, v)
		}
	}
	for k, v := range b.Settings.All() {
		conf.Set(k, v)
	}
	return conf
}

// Repository is BlockRepository over the block config of one theme, with the plugins Gopal
// has. Blocks whose plugin is not ported are skipped.
type Repository struct {
	Theme   string
	Regions []string
	Plugins map[string]*Plugin
	blocks  []*Block
	byID    map[string]*Block
}

// LoadThemeBlocks reads the theme's block.block.*.yml files from its config/install and
// config/optional directories under root.
func (r *Repository) LoadThemeBlocks(root fs.FS, themePath string) error {
	if r.byID == nil {
		r.byID = map[string]*Block{}
	}
	for _, dir := range []string{"config/install", "config/optional"} {
		matches, err := fs.Glob(root, path.Join(themePath, dir, "block.block.*.yml"))
		if err != nil {
			return err
		}
		for _, m := range matches {
			data, err := fs.ReadFile(root, m)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			v, err := serialization.YAMLDecode(string(data))
			if err != nil {
				return fmt.Errorf("block: %s: %w", m, err)
			}
			def, _ := v.(*phparray.Array)
			if def == nil || phparray.ScalarString(def.Value("theme")) != r.Theme {
				continue
			}
			b := &Block{
				ID:     phparray.ScalarString(def.Value("id")),
				Theme:  r.Theme,
				Region: phparray.ScalarString(def.Value("region")),
				Weight: phparray.ToInt(def.Value("weight")),
				Plugin: phparray.ScalarString(def.Value("plugin")),
				Status: phparray.ToBool(def.Value("status")),
			}
			b.Settings, _ = def.Value("settings").(*phparray.Array)
			if b.Settings == nil {
				b.Settings = phparray.New()
			}
			b.Visibility, _ = def.Value("visibility").(*phparray.Array)
			r.blocks = append(r.blocks, b)
			r.byID[b.ID] = b
		}
	}
	return nil
}

// Load is Block::load().
func (r *Repository) Load(id string) *Block { return r.byID[id] }

// VisibleBlocksPerRegion is getVisibleBlocksPerRegion(): the enabled, accessible blocks of
// each region, sorted by Block::sort() (weight, then label).
func (r *Repository) VisibleBlocksPerRegion(ctx context.Context) (map[string][]*Block, error) {
	out := map[string][]*Block{}
	for _, region := range r.Regions {
		out[region] = nil
	}
	for _, b := range r.blocks {
		p, ok := r.Plugins[b.Plugin]
		if !ok || !b.Status || (b.Visibility != nil && b.Visibility.Len() > 0) {
			continue
		}
		if p.Access != nil {
			allowed, err := p.Access(ctx, b)
			if err != nil {
				return nil, err
			}
			if !allowed {
				continue
			}
		}
		out[b.Region] = append(out[b.Region], b)
	}
	for _, blocks := range out {
		sort.SliceStable(blocks, func(i, j int) bool {
			if blocks[i].Weight != blocks[j].Weight {
				return blocks[i].Weight < blocks[j].Weight
			}
			return strings.ToLower(blocks[i].Label()) < strings.ToLower(blocks[j].Label())
		})
	}
	return out, nil
}

// instance is a block with its plugin and the page it is shown on: the #block of a render
// array.
type instance struct {
	block  *Block
	plugin *Plugin
	page   *Page
}

const viewBuilder = `Drupal\block\BlockViewBuilder`

// ViewBuilder is BlockViewBuilder.
type ViewBuilder struct {
	Repository *Repository
}

// Callbacks are BlockViewBuilder's lazyBuilder and preRender.
func (v *ViewBuilder) Callbacks() map[string]any {
	return map[string]any{
		viewBuilder + "::lazyBuilder": render.LazyBuilderFunc(v.lazyBuilder),
		viewBuilder + "::preRender":   render.PreRenderFunc(preRender),
	}
}

// View is view(): the block's render array.
func (v *ViewBuilder) View(b *Block, page *Page) *phparray.Array {
	p := v.Repository.Plugins[b.Plugin]
	build := phparray.Of(
		"#cache", phparray.Of(
			"contexts", phparray.New(),
			"tags", phparray.List("config:block_list"),
			"max-age", int64(-1),
			"keys", phparray.List("entity_view", "block", b.ID),
		),
		"#weight", b.Weight,
	)
	if p.MainContent || p.Title {
		for k, x := range buildPreRenderable(&instance{block: b, plugin: p, page: page}).All() {
			if !build.Has(k) {
				build.Set(k, x)
			}
		}
		return build
	}
	build.Set("#lazy_builder", phparray.List(viewBuilder+"::lazyBuilder", phparray.List(b.ID, "full", nil)))
	if p.CreatePlaceholder {
		build.Set("#create_placeholder", true)
	}
	return build
}

// buildPreRenderableBlock is buildPreRenderableBlock() (hook_block_view_alter is not
// invoked).
func buildPreRenderable(i *instance) *phparray.Array {
	return phparray.Of(
		"#theme", "block",
		"#attributes", phparray.New(),
		"#contextual_links", phparray.Of("block", phparray.Of("route_parameters", phparray.Of("block", i.block.ID))),
		"#weight", i.block.Weight,
		"#configuration", i.plugin.Configuration(i.block),
		"#plugin_id", i.block.Plugin,
		"#base_plugin_id", i.block.Plugin,
		"#derivative_plugin_id", nil,
		"#id", i.block.ID,
		"#pre_render", phparray.List(viewBuilder+"::preRender"),
		"#block", i,
	)
}

// lazyBuilder is lazyBuilder().
func (v *ViewBuilder) lazyBuilder(ctx context.Context, args []any) (*phparray.Array, error) {
	id := ""
	if len(args) > 0 {
		id = phparray.ScalarString(args[0])
	}
	b := v.Repository.Load(id)
	if b == nil {
		return nil, fmt.Errorf("block: no block %q", id)
	}
	return buildPreRenderable(&instance{block: b, plugin: v.Repository.Plugins[b.Plugin]}), nil
}

// preRender is preRender().
func preRender(ctx context.Context, build *phparray.Array) (*phparray.Array, error) {
	i, _ := build.Value("#block").(*instance)
	if i == nil {
		return build, nil
	}
	content, err := i.plugin.Build(ctx, i.block, i.page)
	if err != nil {
		return nil, err
	}
	build.Delete("#block")
	if content != nil && !render.IsEmpty(content) {
		if cl, ok := content.Value("#contextual_links").(*phparray.Array); ok {
			links := build.Value("#contextual_links").(*phparray.Array)
			for k, x := range cl.All() {
				if !links.Has(k) {
					links.Set(k, x)
				}
			}
			content.Delete("#contextual_links")
		}
		attrs := build.Value("#attributes").(*phparray.Array)
		if wa, ok := content.Value("#wrapper_attributes").(*phparray.Array); ok {
			for k, x := range wa.All() {
				if !attrs.Has(k) {
					attrs.Set(k, x)
				}
			}
			content.Delete("#wrapper_attributes")
		} else if !content.Has("#type") && !content.Has("#theme") {
			if ca, ok := content.Value("#attributes").(*phparray.Array); ok {
				for k, x := range ca.All() {
					if !attrs.Has(k) {
						attrs.Set(k, x)
					}
				}
				content.Delete("#attributes")
			}
		}
		build.Set("content", content)
		return build, nil
	}
	out := phparray.Of("#markup", "")
	if c, ok := build.Get("#cache"); ok {
		out.Set("#cache", c)
	}
	if content != nil && content.Len() > 0 {
		out = render.MergeBubbleableMetadata(out, content)
	}
	return out, nil
}

// PageVariant is BlockPageVariant.
type PageVariant struct {
	Repository *Repository
	View       *ViewBuilder
}

// Build is build(): the page's regions with their blocks.
func (v *PageVariant) Build(ctx context.Context, mainContent *phparray.Array, title any) (*phparray.Array, error) {
	page := &Page{MainContent: mainContent, Title: title}
	build := phparray.Of("#cache", phparray.Of("tags", phparray.List("config:block_list")))
	regions, err := v.Repository.VisibleBlocksPerRegion(ctx)
	if err != nil {
		return nil, err
	}
	mainShown, messagesShown := false, false
	order := append([]string{}, v.Repository.Regions...)
	for region := range regions {
		found := false
		for _, r := range order {
			if r == region {
				found = true
			}
		}
		if !found {
			order = append(order, region)
		}
	}
	for _, region := range order {
		blocks := regions[region]
		if len(blocks) == 0 {
			continue
		}
		regionBuild := phparray.New()
		for _, b := range blocks {
			p := v.Repository.Plugins[b.Plugin]
			mainShown = mainShown || p.MainContent
			messagesShown = messagesShown || p.Messages
			view := v.View.View(b, page)
			if p.MainContent || p.Title {
				view.Value("#cache").(*phparray.Array).Delete("keys")
			}
			regionBuild.Set(b.ID, view)
		}
		regionBuild.Set("#sorted", true)
		build.Set(region, regionBuild)
	}
	content, _ := build.Value("content").(*phparray.Array)
	if !mainShown || !messagesShown {
		if content == nil {
			content = phparray.New()
			build.Set("content", content)
		}
		if !mainShown {
			content.Set("system_main", mainContent)
		}
		if !messagesShown {
			content.Set("messages", phparray.Of("#weight", int64(-1000), "#type", "status_messages", "#include_fallback", true))
		}
		content.Delete("#sorted")
	}
	return build, nil
}
