package menu

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// MaxDepth is MenuTreeStorage::MAX_DEPTH: the deepest a menu tree can be.
const MaxDepth = 9

// ErrInvalidArgument is PHP's \InvalidArgumentException.
var ErrInvalidArgument = errors.New("invalid argument")

// MenuTreeStorageInterface is Drupal\Core\Menu\MenuTreeStorageInterface. Links are definition
// arrays; a nil array is PHP's FALSE (not found).
type MenuTreeStorageInterface interface {
	MaxDepth() int
	ResetDefinitions()
	Rebuild(ctx context.Context, definitions *phparray.Array) error
	Load(ctx context.Context, id string) (*phparray.Array, error)
	LoadMultiple(ctx context.Context, ids []string) (*phparray.Array, error)
	LoadByProperties(ctx context.Context, properties *phparray.Array) (*phparray.Array, error)
	LoadByRoute(ctx context.Context, routeName string, routeParameters *phparray.Array, menuName string) (*phparray.Array, error)
	// Save is save(): the names of the menus affected.
	Save(ctx context.Context, link *phparray.Array) (*phparray.Array, error)
	Delete(ctx context.Context, id string) error
	// LoadTreeData is loadTreeData(): ['tree' => ..., 'route_names' => [...]]. As in PHP, it
	// may change parameters (the depths of a custom root).
	LoadTreeData(ctx context.Context, menuName string, parameters *MenuTreeParameters) (*phparray.Array, error)
	LoadAllChildren(ctx context.Context, id string, maxRelativeDepth any) (*phparray.Array, error)
	GetAllChildIds(ctx context.Context, id string) (*phparray.Array, error)
	LoadSubtreeData(ctx context.Context, id string, maxRelativeDepth any) (*phparray.Array, error)
	GetRootPathIds(ctx context.Context, id string) (*phparray.Array, error)
	GetExpanded(ctx context.Context, menuName string, parents *phparray.Array) (*phparray.Array, error)
	GetSubtreeHeight(ctx context.Context, id string) (int64, error)
	MenuNameInUse(ctx context.Context, menuName string) (bool, error)
	GetMenuNames(ctx context.Context) (*phparray.Array, error)
	CountMenuLinks(ctx context.Context, menuName string) (int64, error)
}

// MenuTreeStorage is Drupal\Core\Menu\MenuTreeStorage: the menu link tree in a database table
// (menu_tree), as a materialized path (p1 ... p9).
//
// PHP's service lives for one request; Gopal's lives as long as the site, so its in-memory
// definitions are guarded by a mutex.
type MenuTreeStorage struct {
	Connection *db.Connection
	// MenuCache is the cache.menu bin; Invalidator cache_tags.invalidator. Either may be nil.
	MenuCache   cache.Backend
	Invalidator cache.TagsInvalidator
	Table       string
	Options     *phparray.Array

	mu                 sync.Mutex
	definitions        *phparray.Array
	preloadedOriginals *phparray.Array
}

var _ MenuTreeStorageInterface = (*MenuTreeStorage)(nil)

// NewMenuTreeStorage is `new MenuTreeStorage($connection, $menu_cache_backend,
// $cache_tags_invalidator, $table, $options)`.
func NewMenuTreeStorage(connection *db.Connection, menuCache cache.Backend, invalidator cache.TagsInvalidator, table string, options *phparray.Array) *MenuTreeStorage {
	return &MenuTreeStorage{Connection: connection, MenuCache: menuCache, Invalidator: invalidator, Table: table, Options: options, definitions: phparray.New()}
}

// MaxDepth is maxDepth().
func (s *MenuTreeStorage) MaxDepth() int { return MaxDepth }

// ResetDefinitions is resetDefinitions().
func (s *MenuTreeStorage) ResetDefinitions() {
	s.mu.Lock()
	s.definitions = phparray.New()
	s.mu.Unlock()
}

func (s *MenuTreeStorage) cachedDefinition(id string) *phparray.Array {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.definitions == nil {
		s.definitions = phparray.New()
	}
	if d, ok := s.definitions.Value(id).(*phparray.Array); ok {
		return d.Copy()
	}
	return nil
}

func (s *MenuTreeStorage) cacheDefinition(id any, definition *phparray.Array) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.definitions == nil {
		s.definitions = phparray.New()
	}
	s.definitions.Set(id, definition.Copy())
}

func (s *MenuTreeStorage) invalidateTags(ctx context.Context, tags []string) error {
	if s.Invalidator == nil || len(tags) == 0 {
		return nil
	}
	return s.Invalidator.InvalidateTags(ctx, tags)
}

// menuTags is Cache::buildTags('config:system.menu', $menus, '.').
func menuTags(menus *phparray.Array) []string {
	var tags []string
	for _, m := range menus.Values() {
		tags = append(tags, "config:system.menu."+phparray.ScalarString(m))
	}
	return tags
}

// Rebuild is rebuild(): the tree holds exactly the given discovered definitions afterwards
// (plus the links that were not discovered); links are saved from the top down.
func (s *MenuTreeStorage) Rebuild(ctx context.Context, definitions *phparray.Array) error {
	links := phparray.New()
	children := phparray.New() // parent => [id => id]
	var topLinks []string

	// Pre-load all existing links that match the incoming definitions. This eliminates
	// per-link SELECT queries in doSave().
	if definitions.Len() > 0 {
		originals, err := s.loadAllOriginals(ctx, keysOf(definitions))
		if err != nil {
			return err
		}
		s.preloadedOriginals = originals
	} else {
		s.preloadedOriginals = phparray.New()
	}
	defer func() { s.preloadedOriginals = nil }()

	// Fetch the list of existing menus, in case some are not longer populated after the
	// rebuild.
	beforeMenus, err := s.GetMenuNames(ctx)
	if err != nil {
		return err
	}
	for k, v := range definitions.All() {
		id := phparray.ScalarString(k)
		link := arrayValue(v).Copy()
		// Flag this link as discovered, i.e. saved via rebuild().
		link.Set("discovered", int64(1))
		if phparray.ToBool(link.Value("parent")) {
			parent := phparray.ScalarString(link.Value("parent"))
			c, _ := children.Value(parent).(*phparray.Array)
			if c == nil {
				c = phparray.New()
				children.Set(parent, c)
			}
			c.Set(id, id)
		} else {
			// A top level link - we need them to root our tree.
			topLinks = append(topLinks, id)
			link.Set("parent", "")
		}
		links.Set(id, link)
	}
	for _, id := range topLinks {
		if err := s.saveRecursive(ctx, id, children, links); err != nil {
			return err
		}
	}
	// Handle any children we didn't find starting from top-level links. PHP's foreach
	// iterates over a copy, so groups saved meanwhile by saveRecursive() are visited again
	// (and saved without changes).
	for _, group := range children.Copy().Values() {
		for _, v := range arrayValue(group).Values() {
			id := phparray.ScalarString(v)
			link := arrayValue(links.Value(id))
			// Check for a parent that is not loaded above since only internal links are
			// loaded above.
			parentID := phparray.ScalarString(link.Value("parent"))
			parent, err := s.loadFull(ctx, parentID)
			if err != nil {
				return err
			}
			if parent.Len() > 0 {
				// If there is a parent add it to the links to be used in saveRecursive().
				links.Set(parentID, parent)
			} else {
				// Force it to the top level.
				link.Set("parent", "")
			}
			if err := s.saveRecursive(ctx, id, children, links); err != nil {
				return err
			}
		}
	}
	result, err := s.findNoLongerExistingLinks(ctx, definitions)
	if err != nil {
		return err
	}
	// Remove all such items.
	if len(result) > 0 {
		if err := s.purgeMultiple(ctx, result); err != nil {
			return err
		}
	}
	s.ResetDefinitions()
	afterMenus, err := s.GetMenuNames(ctx)
	if err != nil {
		return err
	}
	affected := union(afterMenus, beforeMenus)
	// Invalidate any cache tagged with any menu name.
	if err := s.invalidateTags(ctx, menuTags(affected)); err != nil {
		return err
	}
	s.ResetDefinitions()
	// Every item in the cache bin should have one of the menu cache tags but it is not
	// guaranteed, so delete everything in the bin.
	if s.MenuCache != nil {
		return s.MenuCache.DeleteAll(ctx)
	}
	return nil
}

// purgeMultiple is purgeMultiple(): the links are deleted, their children moved up.
func (s *MenuTreeStorage) purgeMultiple(ctx context.Context, ids []string) error {
	loaded, err := s.loadFullMultiple(ctx, ids)
	if err != nil {
		return err
	}
	for k, v := range loaded.All() {
		link := arrayValue(v)
		if phparray.ToBool(link.Value("has_children")) {
			children, err := s.LoadByProperties(ctx, phparray.Of("parent", k))
			if err != nil {
				return err
			}
			for _, c := range children.Values() {
				child := arrayValue(c).Copy()
				child.Set("parent", link.Value("parent"))
				if _, err := s.Save(ctx, child); err != nil {
					return err
				}
			}
		}
	}
	return s.doDeleteMultiple(ctx, ids)
}

// safeExecuteSelect is safeExecuteSelect(): a failing query creates the table and runs again.
func (s *MenuTreeStorage) safeExecuteSelect(ctx context.Context, query *db.Select) (*db.Statement, error) {
	st, err := query.Execute(ctx)
	if err == nil {
		return st, nil
	}
	// If there was an exception, try to create the table.
	if s.ensureTableExists(ctx) {
		return query.Execute(ctx)
	}
	// Some other failure that we can not recover from.
	return nil, fmt.Errorf("%w: %s", ErrPlugin, err.Error())
}

func (s *MenuTreeStorage) selectQuery() *db.Select {
	return s.Connection.Select(s.Table, "", s.Options)
}

func mustCondition[T any](q T, err error) error { return err }

// Save is save(): the affected menu names.
func (s *MenuTreeStorage) Save(ctx context.Context, link *phparray.Array) (*phparray.Array, error) {
	affected, err := s.doSave(ctx, link)
	if err != nil {
		return nil, err
	}
	s.ResetDefinitions()
	if err := s.invalidateTags(ctx, menuTags(affected)); err != nil {
		return nil, err
	}
	return affected, nil
}

// doSave is doSave().
func (s *MenuTreeStorage) doSave(ctx context.Context, link *phparray.Array) (out *phparray.Array, err error) {
	link = link.Copy()
	affected := phparray.New()
	id := phparray.ScalarString(link.Value("id"))

	// Use pre-loaded data if available (during rebuild), otherwise query.
	var original *phparray.Array
	if s.preloadedOriginals != nil && s.preloadedOriginals.Has(id) {
		original, _ = s.preloadedOriginals.Value(id).(*phparray.Array)
	} else {
		// Get the existing definition if it exists. This does not use loadFull() to avoid
		// the fields unserialization.
		query := s.selectQuery()
		query.AddFields(s.Table)
		if err := mustCondition(query.Condition("id", id, "=")); err != nil {
			return nil, err
		}
		st, err := s.safeExecuteSelect(ctx, query)
		if err != nil {
			return nil, err
		}
		row, ok, err := st.FetchAssoc()
		if err != nil {
			return nil, err
		}
		if ok {
			original = row
		}
	}

	var fields *phparray.Array
	if original != nil {
		link.Set("mlid", original.Value("mlid"))
		link.Set("has_children", original.Value("has_children"))
		affected.Set(original.Value("menu_name"), original.Value("menu_name"))
		var err error
		if fields, err = s.preSave(ctx, link, original); err != nil {
			return nil, err
		}
		// If link matches the original data then exit early as there are no changes to
		// make (array_diff_assoc() both ways, as PHP compares the string values).
		if len(diffAssoc(fields, original)) == 0 {
			rest := diffAssoc(original, fields)
			if len(rest) == 1 && rest[0] == "mlid" {
				return affected, nil
			}
		}
	}

	txCtx, tx, err := s.Connection.StartTransaction(ctx, "")
	if err != nil {
		return nil, err
	}
	// PHP's transaction ends in its destructor.
	defer func() {
		if cerr := tx.Close(); cerr != nil && err == nil {
			out, err = nil, cerr
		}
	}()
	fail := func(e error) (*phparray.Array, error) {
		if rbErr := tx.Rollback(); rbErr != nil {
			return nil, errors.Join(e, rbErr)
		}
		return nil, e
	}
	if original == nil {
		// Generate a new mlid.
		mlid, err := s.Connection.Insert(s.Table, s.Options).
			Fields(phparray.Of("id", id, "menu_name", link.Value("menu_name")), nil).
			Execute(txCtx)
		if err != nil {
			return fail(err)
		}
		link.Set("mlid", mlid)
		if fields, err = s.preSave(txCtx, link, nil); err != nil {
			return fail(err)
		}
		// Update pre-loaded cache so duplicate processing of this link within the same
		// rebuild cycle will find it and skip re-insert.
		if s.preloadedOriginals != nil {
			pre := fields.Copy()
			if !pre.Has("mlid") {
				pre.Set("mlid", mlid)
			}
			s.preloadedOriginals.Set(id, pre)
		}
	}
	// We may be moving the link to a new menu.
	affected.Set(fields.Value("menu_name"), fields.Value("menu_name"))
	update := s.Connection.Update(s.Table, s.Options)
	if err := mustCondition(update.AddCondition("mlid", link.Value("mlid"), "=")); err != nil {
		return fail(err)
	}
	if _, err := update.Fields(fields).Execute(txCtx); err != nil {
		return fail(err)
	}
	if original != nil {
		if err := s.updateParentalStatus(txCtx, original); err != nil {
			return fail(err)
		}
	}
	if err := s.updateParentalStatus(txCtx, link); err != nil {
		return fail(err)
	}
	if err := tx.CommitOrRelease(); err != nil {
		return fail(err)
	}
	return affected, nil
}

// diffAssoc is array_diff_assoc($a, $b): the keys of a whose value is missing from b or
// differs as a string.
func diffAssoc(a, b *phparray.Array) []string {
	var out []string
	for k, v := range a.All() {
		w, ok := b.Get(k)
		if !ok || phparray.ScalarString(v) != phparray.ScalarString(w) {
			out = append(out, phparray.ScalarString(k))
		}
	}
	return out
}

// schemaDefaults are the schema fields that have a default, with it.
func schemaDefaults() *phparray.Array {
	out := phparray.New()
	fields := arrayValue(SchemaDefinition().Value("fields"))
	for name, spec := range fields.All() {
		if v, ok := arrayValue(spec).Get("default"); ok && v != nil {
			out.Set(name, v)
		}
	}
	return out
}

// preSave is preSave(): the fields to write for link (which it changes: parent, menu name
// and defaults).
func (s *MenuTreeStorage) preSave(ctx context.Context, link, original *phparray.Array) (*phparray.Array, error) {
	schemaFields := arrayValue(SchemaDefinition().Value("fields"))
	// Try to find a parent link. If found, assign it and derive its menu.
	parent, err := s.findParent(ctx, link, original)
	if err != nil {
		return nil, err
	}
	if parent != nil {
		link.Set("parent", parent.Value("id"))
		link.Set("menu_name", parent.Value("menu_name"))
	} else {
		link.Set("parent", "")
	}
	// If no corresponding parent link was found, move the link to the top-level.
	for name, def := range schemaDefaults().All() {
		if v, ok := link.Get(name); !ok || v == nil {
			link.Set(name, def)
		}
	}
	fields := phparray.New()
	for k, v := range link.All() {
		if schemaFields.Has(k) {
			fields.Set(k, v)
		}
	}
	// Sort the route parameters so that the query string will be the same.
	routeParameters := asort(arrayValue(fields.Value("route_parameters")))
	if fields.Has("route_parameters") {
		fields.Set("route_parameters", routeParameters)
	}
	// Since this will be urlencoded, it's safe to store and match against a text field.
	if routeParameters.Len() > 0 {
		fields.Set("route_param_key", utility.BuildQuery(routeParameters, ""))
	} else {
		fields.Set("route_param_key", "")
	}
	for _, name := range serializedFields() {
		if v, ok := fields.Get(name); ok && v != nil {
			ser, err := serialize(v)
			if err != nil {
				return nil, err
			}
			fields.Set(name, ser)
		}
	}
	if err := s.setParents(ctx, fields, parent, original); err != nil {
		return nil, err
	}
	// Need to check both parent and menu_name, since parent can be empty in any menu.
	if original != nil && (phparray.ScalarString(link.Value("parent")) != phparray.ScalarString(original.Value("parent")) ||
		phparray.ScalarString(link.Value("menu_name")) != phparray.ScalarString(original.Value("menu_name"))) {
		if err := s.moveChildren(ctx, fields, original); err != nil {
			return nil, err
		}
	}
	// We needed the mlid above, but not in the update query.
	fields.Delete("mlid")
	// Cast Booleans to int, if needed.
	fields.Set("enabled", phparray.ToInt(fields.Value("enabled")))
	fields.Set("expanded", phparray.ToInt(fields.Value("expanded")))
	return fields, nil
}

// Delete is delete(): children get re-attached to the menu link's parent.
func (s *MenuTreeStorage) Delete(ctx context.Context, id string) error {
	item, err := s.loadFull(ctx, id)
	if err != nil {
		return err
	}
	// It's possible the link is already deleted.
	if item.Len() == 0 {
		return nil
	}
	parent := item.Value("parent")
	children, err := s.LoadByProperties(ctx, phparray.Of("parent", id))
	if err != nil {
		return err
	}
	for _, c := range children.Values() {
		child := arrayValue(c).Copy()
		child.Set("parent", parent)
		if _, err := s.Save(ctx, child); err != nil {
			return err
		}
	}
	if err := s.doDeleteMultiple(ctx, []string{id}); err != nil {
		return err
	}
	if err := s.updateParentalStatus(ctx, item); err != nil {
		return err
	}
	// Many children may have moved.
	s.ResetDefinitions()
	return s.invalidateTags(ctx, []string{"config:system.menu." + phparray.ScalarString(item.Value("menu_name"))})
}

// GetSubtreeHeight is getSubtreeHeight().
func (s *MenuTreeStorage) GetSubtreeHeight(ctx context.Context, id string) (int64, error) {
	original, err := s.loadFull(ctx, id)
	if err != nil || original.Len() == 0 {
		return 0, err
	}
	depth, err := s.doFindChildrenRelativeDepth(ctx, original)
	if err != nil {
		return 0, err
	}
	return depth + 1, nil
}

// doFindChildrenRelativeDepth is doFindChildrenRelativeDepth().
func (s *MenuTreeStorage) doFindChildrenRelativeDepth(ctx context.Context, original *phparray.Array) (int64, error) {
	query := s.selectQuery()
	query.AddField(s.Table, "depth", "")
	if err := mustCondition(query.Condition("menu_name", original.Value("menu_name"), "=")); err != nil {
		return 0, err
	}
	query.OrderBy("depth", "DESC")
	query.SetRange(0, 1)
	for i := 1; i <= MaxDepth && phparray.ToBool(original.Value(p(i))); i++ {
		if err := mustCondition(query.Condition(p(i), original.Value(p(i)), "=")); err != nil {
			return 0, err
		}
	}
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return 0, err
	}
	v, _, err := st.FetchField(0)
	if err != nil {
		return 0, err
	}
	maxDepth, depth := phparray.ToInt(v), phparray.ToInt(original.Value("depth"))
	if maxDepth > depth {
		return maxDepth - depth, nil
	}
	return 0, nil
}

func p(i int) string { return "p" + strconv.Itoa(i) }

// setParents is setParents(): depth and p1 ... p9 from the parent.
func (s *MenuTreeStorage) setParents(ctx context.Context, fields, parent, original *phparray.Array) error {
	// Directly fill parents for top-level links.
	if !phparray.ToBool(fields.Value("parent")) {
		fields.Set("p1", fields.Value("mlid"))
		for i := 2; i <= MaxDepth; i++ {
			fields.Set(p(i), int64(0))
		}
		fields.Set("depth", int64(1))
		return nil
	}
	// Otherwise, ensure that this link's depth is not beyond the maximum depth and fill
	// parents based on the parent link.
	limit := int64(MaxDepth - 1)
	if original != nil {
		relative, err := s.doFindChildrenRelativeDepth(ctx, original)
		if err != nil {
			return err
		}
		limit = int64(MaxDepth) - relative - 1
	}
	parentDepth := phparray.ToInt(parent.Value("depth"))
	if parentDepth > limit {
		return fmt.Errorf("%w: The link with ID %s or its children exceeded the maximum depth of %d", ErrPlugin, phparray.ScalarString(fields.Value("id")), MaxDepth)
	}
	depth := parentDepth + 1
	fields.Set("depth", depth)
	i := 1
	for ; int64(i) < depth; i++ {
		fields.Set(p(i), parent.Value(p(i)))
	}
	// The parent (p1 - p9) corresponding to the depth always equals the mlid.
	fields.Set(p(i), fields.Value("mlid"))
	for i++; i <= MaxDepth; i++ {
		fields.Set(p(i), int64(0))
	}
	return nil
}

// moveChildren is moveChildren(): the link's descendants follow it.
func (s *MenuTreeStorage) moveChildren(ctx context.Context, fields, original *phparray.Array) error {
	query := s.Connection.Update(s.Table, s.Options)
	query.Fields(phparray.Of("menu_name", fields.Value("menu_name")))
	type expression struct {
		field, expr string
		args        *phparray.Array
	}
	var expressions []expression
	depth := int(phparray.ToInt(fields.Value("depth")))
	i := 1
	for ; i <= depth; i++ {
		ph := ":p_" + strconv.Itoa(i)
		expressions = append(expressions, expression{p(i), ph, phparray.Of(ph, fields.Value(p(i)))})
	}
	j := int(phparray.ToInt(original.Value("depth"))) + 1
	for i <= MaxDepth && j <= MaxDepth {
		expressions = append(expressions, expression{p(i), p(j), phparray.New()})
		i++
		j++
	}
	for i <= MaxDepth {
		expressions = append(expressions, expression{p(i), "0", phparray.New()})
		i++
	}
	shift := int64(depth) - phparray.ToInt(original.Value("depth"))
	if shift > 0 {
		// The order of expressions must be reversed so the new values don't overwrite the
		// old ones before they can be used because "Single-table UPDATE assignments are
		// generally evaluated from left to right".
		for l, r := 0, len(expressions)-1; l < r; l, r = l+1, r-1 {
			expressions[l], expressions[r] = expressions[r], expressions[l]
		}
	}
	for _, e := range expressions {
		query.Expression(e.field, e.expr, e.args)
	}
	query.Expression("depth", "[depth] + :depth", phparray.Of(":depth", shift))
	if err := mustCondition(query.AddCondition("menu_name", original.Value("menu_name"), "=")); err != nil {
		return err
	}
	for i := 1; i <= MaxDepth && phparray.ToBool(original.Value(p(i))); i++ {
		if err := mustCondition(query.AddCondition(p(i), original.Value(p(i)), "=")); err != nil {
			return err
		}
	}
	_, err := query.Execute(ctx)
	return err
}

// findParent is findParent(): the parent's full link, or nil.
func (s *MenuTreeStorage) findParent(ctx context.Context, link, original *phparray.Array) (*phparray.Array, error) {
	// This item is explicitly top-level, skip the rest of the parenting.
	parentValue, hasParent := link.Get("parent")
	if hasParent && parentValue != nil && !phparray.ToBool(parentValue) {
		return nil, nil
	}
	// If we have a parent link ID, try to use that.
	var candidates []string
	if hasParent && parentValue != nil {
		candidates = append(candidates, phparray.ScalarString(parentValue))
	} else if original != nil && phparray.ToBool(original.Value("parent")) &&
		phparray.ScalarString(link.Value("menu_name")) == phparray.ScalarString(original.Value("menu_name")) {
		// Otherwise, fall back to the original parent.
		candidates = append(candidates, phparray.ScalarString(original.Value("parent")))
	}
	for _, id := range candidates {
		parent, err := s.loadFull(ctx, id)
		if err != nil {
			return nil, err
		}
		if parent.Len() > 0 {
			return parent, nil
		}
	}
	return nil, nil
}

// updateParentalStatus is updateParentalStatus(): has_children of the link's parent.
func (s *MenuTreeStorage) updateParentalStatus(ctx context.Context, link *phparray.Array) error {
	// If parent is empty, there is nothing to update.
	if !phparray.ToBool(link.Value("parent")) {
		return nil
	}
	// Check if at least one visible child exists in the table.
	query := s.selectQuery()
	query.AddExpression("1", "", nil)
	query.SetRange(0, 1)
	for _, c := range [][2]any{{"menu_name", link.Value("menu_name")}, {"parent", link.Value("parent")}, {"enabled", int64(1)}} {
		if err := mustCondition(query.Condition(c[0], c[1], "=")); err != nil {
			return err
		}
	}
	st, err := query.Execute(ctx)
	if err != nil {
		return err
	}
	v, _, err := st.FetchField(0)
	if err != nil {
		return err
	}
	hasChildren := int64(0)
	if phparray.ToBool(v) {
		hasChildren = 1
	}
	update := s.Connection.Update(s.Table, s.Options).Fields(phparray.Of("has_children", hasChildren))
	if err := mustCondition(update.AddCondition("id", link.Value("parent"), "=")); err != nil {
		return err
	}
	_, err = update.Execute(ctx)
	return err
}

// prepareLink is prepareLink(): the serialized fields unserialized, the definition fields
// only when intersect is set; the link is kept in memory.
func (s *MenuTreeStorage) prepareLink(link *phparray.Array, intersect bool) (*phparray.Array, error) {
	link = link.Copy()
	if err := unserializeFields(link); err != nil {
		return nil, err
	}
	if intersect {
		out := phparray.New()
		allowed := map[string]bool{}
		for _, f := range DefinitionFields() {
			allowed[f] = true
		}
		for k, v := range link.All() {
			if allowed[phparray.ScalarString(k)] {
				out.Set(k, v)
			}
		}
		link = out
	}
	s.cacheDefinition(link.Value("id"), link)
	return link, nil
}

func unserializeFields(link *phparray.Array) error {
	for _, name := range serializedFields() {
		if v, ok := link.Get(name); ok && v != nil {
			u, err := unserialize(phparray.ScalarString(v))
			if err != nil {
				return err
			}
			link.Set(name, u)
		}
	}
	return nil
}

func (s *MenuTreeStorage) definitionQuery() *db.Select {
	query := s.selectQuery()
	query.AddFields(s.Table, DefinitionFields()...)
	return query
}

func (s *MenuTreeStorage) fetchPrepared(ctx context.Context, query *db.Select) (*phparray.Array, error) {
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	assoc := db.FetchAssociative
	loaded, err := st.FetchAllAssoc("id", &assoc)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range loaded.All() {
		link, err := s.prepareLink(arrayValue(v), false)
		if err != nil {
			return nil, err
		}
		out.Set(k, link)
	}
	return out, nil
}

// LoadByProperties is loadByProperties().
func (s *MenuTreeStorage) LoadByProperties(ctx context.Context, properties *phparray.Array) (*phparray.Array, error) {
	query := s.definitionQuery()
	allowed := map[string]bool{}
	for _, f := range DefinitionFields() {
		allowed[f] = true
	}
	for k, v := range properties.All() {
		name, isString := k.(string)
		if !isString || !allowed[name] {
			return nil, fmt.Errorf("%w: An invalid property name, %s was specified. Allowed property names are: %s.", ErrInvalidArgument, phparray.ScalarString(k), strings.Join(DefinitionFields(), ", "))
		}
		if err := mustCondition(query.Condition(name, v, "=")); err != nil {
			return nil, err
		}
	}
	return s.fetchPrepared(ctx, query)
}

// LoadByRoute is loadByRoute(): the links of a route, by depth, weight and ID.
func (s *MenuTreeStorage) LoadByRoute(ctx context.Context, routeName string, routeParameters *phparray.Array, menuName string) (*phparray.Array, error) {
	// Sort the route parameters so that the query string will be the same.
	params := asort(arrayValue(routeParameters))
	paramKey := ""
	if params.Len() > 0 {
		paramKey = utility.BuildQuery(params, "")
	}
	query := s.definitionQuery()
	if err := mustCondition(query.Condition("route_name", routeName, "=")); err != nil {
		return nil, err
	}
	if err := mustCondition(query.Condition("route_param_key", paramKey, "=")); err != nil {
		return nil, err
	}
	if menuName != "" {
		if err := mustCondition(query.Condition("menu_name", menuName, "=")); err != nil {
			return nil, err
		}
	}
	// Make the ordering deterministic.
	query.OrderBy("depth", "")
	query.OrderBy("weight", "")
	query.OrderBy("id", "")
	return s.fetchPrepared(ctx, query)
}

// LoadMultiple is loadMultiple().
func (s *MenuTreeStorage) LoadMultiple(ctx context.Context, ids []string) (*phparray.Array, error) {
	var missing []string
	for _, id := range ids {
		if s.cachedDefinition(id) == nil {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		query := s.definitionQuery()
		if err := mustCondition(query.Condition("id", anyList(missing), "IN")); err != nil {
			return nil, err
		}
		if _, err := s.fetchPrepared(ctx, query); err != nil {
			return nil, err
		}
	}
	// array_intersect_key($this->definitions, array_flip($ids)): in the order of the
	// definitions in memory.
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := phparray.New()
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.definitions.All() {
		if want[phparray.ScalarString(k)] {
			out.Set(k, arrayValue(v).Copy())
		}
	}
	return out, nil
}

// Load is load(): nil when the link does not exist.
func (s *MenuTreeStorage) Load(ctx context.Context, id string) (*phparray.Array, error) {
	if d := s.cachedDefinition(id); d != nil {
		return d, nil
	}
	loaded, err := s.LoadMultiple(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	d, _ := loaded.Value(id).(*phparray.Array)
	return d, nil
}

// loadFull is loadFull(): all fields of the link, unserialized; empty when not found.
func (s *MenuTreeStorage) loadFull(ctx context.Context, id string) (*phparray.Array, error) {
	loaded, err := s.loadFullMultiple(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	if l, ok := loaded.Value(id).(*phparray.Array); ok {
		return l, nil
	}
	return phparray.New(), nil
}

// loadFullMultiple is loadFullMultiple().
func (s *MenuTreeStorage) loadFullMultiple(ctx context.Context, ids []string) (*phparray.Array, error) {
	query := s.selectQuery()
	query.AddFields(s.Table)
	if err := mustCondition(query.Condition("id", anyList(ids), "IN")); err != nil {
		return nil, err
	}
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	assoc := db.FetchAssociative
	loaded, err := st.FetchAllAssoc("id", &assoc)
	if err != nil {
		return nil, err
	}
	for _, v := range loaded.Values() {
		if err := unserializeFields(arrayValue(v)); err != nil {
			return nil, err
		}
	}
	return loaded, nil
}

// GetRootPathIds is getRootPathIds(): the IDs of the link and its parents, deepest first.
func (s *MenuTreeStorage) GetRootPathIds(ctx context.Context, id string) (*phparray.Array, error) {
	subquery := s.selectQuery()
	subquery.AddFields(s.Table, "p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9")
	if err := mustCondition(subquery.Condition("id", id, "=")); err != nil {
		return nil, err
	}
	st, err := subquery.Execute(ctx)
	if err != nil {
		return nil, err
	}
	row, ok, err := st.FetchAssoc()
	if err != nil {
		return nil, err
	}
	var ids []any
	if ok {
		for _, v := range row.Values() {
			if phparray.ToBool(v) {
				ids = append(ids, v)
			}
		}
	}
	if len(ids) == 0 {
		return phparray.New(), nil
	}
	query := s.selectQuery()
	query.AddFields(s.Table, "id")
	query.OrderBy("depth", "DESC")
	if err := mustCondition(query.Condition("mlid", ids, "IN")); err != nil {
		return nil, err
	}
	st, err = s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	return st.FetchAllKeyed(0, 0)
}

// GetExpanded is getExpanded(): parents with their expanded descendants added.
func (s *MenuTreeStorage) GetExpanded(ctx context.Context, menuName string, parents *phparray.Array) (*phparray.Array, error) {
	parents = parents.Copy()
	for {
		query := s.selectQuery()
		query.AddFields(s.Table, "id")
		values := parents.Values()
		for _, c := range []struct {
			field string
			value any
			op    string
		}{
			{"menu_name", menuName, "="}, {"expanded", int64(1), "="}, {"has_children", int64(1), "="},
			{"enabled", int64(1), "="}, {"parent", values, "IN"}, {"id", values, "NOT IN"},
		} {
			if err := mustCondition(query.Condition(c.field, c.value, c.op)); err != nil {
				return nil, err
			}
		}
		st, err := s.safeExecuteSelect(ctx, query)
		if err != nil {
			return nil, err
		}
		result, err := st.FetchAllKeyed(0, 0)
		if err != nil {
			return nil, err
		}
		parents = union(parents, result)
		if result.Len() == 0 {
			return parents, nil
		}
	}
}

// saveRecursive is saveRecursive().
func (s *MenuTreeStorage) saveRecursive(ctx context.Context, id string, children, links *phparray.Array) error {
	link := arrayValue(links.Value(id))
	if parent := link.Value("parent"); phparray.ToBool(parent) && !phparray.ToBool(nonEmpty(links.Value(phparray.ScalarString(parent)))) {
		// Invalid parent ID, so remove it.
		link.Set("parent", "")
	}
	if _, err := s.doSave(ctx, link); err != nil {
		return err
	}
	if c, ok := children.Value(id).(*phparray.Array); ok && c.Len() > 0 {
		for _, next := range c.Values() {
			if err := s.saveRecursive(ctx, phparray.ScalarString(next), children, links); err != nil {
				return err
			}
		}
	}
	// Remove processed link names so we can find stragglers.
	children.Delete(id)
	return nil
}

// nonEmpty is the value for empty(): an empty array is falsy.
func nonEmpty(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Len() > 0
	}
	return v
}

// loadAllOriginals is loadAllOriginals(): the raw rows of the links, by ID.
func (s *MenuTreeStorage) loadAllOriginals(ctx context.Context, ids []string) (*phparray.Array, error) {
	query := s.selectQuery()
	query.AddFields(s.Table)
	if err := mustCondition(query.Condition("id", anyList(ids), "IN")); err != nil {
		return nil, err
	}
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	assoc := db.FetchAssociative
	return st.FetchAllAssoc("id", &assoc)
}

// LoadTreeData is loadTreeData(): the tree from the cache, or built from the links.
func (s *MenuTreeStorage) LoadTreeData(ctx context.Context, menuName string, parameters *MenuTreeParameters) (*phparray.Array, error) {
	serialized, err := parameters.Serialize()
	if err != nil {
		return nil, err
	}
	treeCID := "tree-data:" + menuName + ":" + serialized
	if s.MenuCache != nil {
		item, err := s.MenuCache.Get(ctx, treeCID, false)
		if err != nil {
			return nil, err
		}
		if item != nil {
			if cached, ok := item.Data.(*phparray.Array); ok {
				data := cached.Copy()
				// Cache the definitions in memory so they don't need to be loaded again.
				for k, v := range arrayValue(data.Value("definitions")).All() {
					if s.cachedDefinition(phparray.ScalarString(k)) == nil {
						s.cacheDefinition(k, arrayValue(v))
					}
				}
				data.Delete("definitions")
				return data, nil
			}
		}
	}
	links, err := s.loadLinks(ctx, menuName, parameters)
	if err != nil {
		return nil, err
	}
	var minDepth int64 = 1
	if parameters.MinDepth != nil {
		minDepth = *parameters.MinDepth
	}
	tree, err := s.doBuildTreeData(links, parameters.ActiveTrail, minDepth)
	if err != nil {
		return nil, err
	}
	definitions := phparray.New()
	routeNames := s.collectRoutesAndDefinitions(tree, definitions)
	data := phparray.Of("tree", tree, "definitions", definitions, "route_names", routeNames)
	if s.MenuCache != nil {
		if err := s.MenuCache.Set(ctx, treeCID, data.Copy(), cache.Permanent, []string{"config:system.menu." + menuName}); err != nil {
			return nil, err
		}
	}
	// The definitions were already added to $this->definitions in doBuildTreeData().
	data.Delete("definitions")
	return data, nil
}

// loadLinks is loadLinks(): the raw links of the menu (or of the custom root's menu) that
// the parameters select, ordered by their materialized path.
func (s *MenuTreeStorage) loadLinks(ctx context.Context, menuName string, parameters *MenuTreeParameters) (*phparray.Array, error) {
	query := s.selectQuery()
	query.AddFields(s.Table)
	var root *phparray.Array
	// Allow a custom root to be specified for loading a menu link tree. If omitted, the
	// default root (i.e. the actual root, '') is used.
	if parameters.Root != "" {
		var err error
		if root, err = s.loadFull(ctx, parameters.Root); err != nil {
			return nil, err
		}
		// If the custom root does not exist, we cannot load the links below it.
		if root.Len() == 0 {
			return phparray.New(), nil
		}
		// When specifying a custom root, we only want to find links whose parent IDs match
		// that of the root; that's how we ignore the rest of the tree.
		rootDepth := phparray.ToInt(root.Value("depth"))
		for i := 1; int64(i) <= rootDepth; i++ {
			if err := mustCondition(query.Condition(p(i), root.Value(p(i)), "=")); err != nil {
				return nil, err
			}
		}
		// When specifying a custom root, the menu is determined by that root.
		menuName = phparray.ScalarString(root.Value("menu_name"))
		// Parameters are relative to the root, but the queries require absolute numbers.
		if parameters.MinDepth != nil {
			d := *parameters.MinDepth + rootDepth
			parameters.MinDepth = &d
		} else {
			d := rootDepth
			parameters.MinDepth = &d
		}
		if parameters.MaxDepth != nil {
			d := *parameters.MaxDepth + rootDepth
			parameters.MaxDepth = &d
		}
	}
	// If no minimum depth is specified, then set the actual minimum depth, depending on the
	// root.
	if parameters.MinDepth == nil {
		d := int64(1)
		if parameters.Root != "" && root.Len() > 0 {
			d = phparray.ToInt(root.Value("depth"))
		}
		parameters.MinDepth = &d
	}
	for i := 1; i <= MaxDepth; i++ {
		query.OrderBy(p(i), "ASC")
	}
	if err := mustCondition(query.Condition("menu_name", menuName, "=")); err != nil {
		return nil, err
	}
	if len(parameters.ExpandedParents) > 0 {
		if err := mustCondition(query.Condition("parent", anyList(parameters.ExpandedParents), "IN")); err != nil {
			return nil, err
		}
	}
	if *parameters.MinDepth > 1 {
		if err := mustCondition(query.Condition("depth", *parameters.MinDepth, ">=")); err != nil {
			return nil, err
		}
	}
	if parameters.MaxDepth != nil {
		if err := mustCondition(query.Condition("depth", *parameters.MaxDepth, "<=")); err != nil {
			return nil, err
		}
	}
	// Add custom query conditions, if any were passed.
	if parameters.Conditions != nil && parameters.Conditions.Len() > 0 {
		// Only allow conditions that are testing definition fields.
		allowed := map[string]bool{}
		for _, f := range DefinitionFields() {
			allowed[f] = true
		}
		kept := phparray.New()
		for k, v := range parameters.Conditions.All() {
			if allowed[phparray.ScalarString(k)] {
				kept.Set(k, v)
			}
		}
		parameters.Conditions = kept
		serialized := map[string]bool{}
		for _, f := range serializedFields() {
			serialized[f] = true
		}
		for k, v := range kept.All() {
			column := phparray.ScalarString(k)
			operator := "="
			value := v
			if a, ok := v.(*phparray.Array); ok {
				operator = phparray.ScalarString(a.Value(int64(1)))
				value = a.Value(int64(0))
			}
			if serialized[column] {
				ser, err := serialize(value)
				if err != nil {
					return nil, err
				}
				value = ser
			}
			if err := mustCondition(query.Condition(column, value, operator)); err != nil {
				return nil, err
			}
		}
	}
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	assoc := db.FetchAssociative
	return st.FetchAllAssoc("id", &assoc)
}

// collectRoutesAndDefinitions is collectRoutesAndDefinitions(): the route names of the tree,
// with the definitions collected.
func (s *MenuTreeStorage) collectRoutesAndDefinitions(tree, definitions *phparray.Array) *phparray.Array {
	out := phparray.New()
	for _, v := range s.doCollectRoutesAndDefinitions(tree, definitions).Values() {
		out.Append(v)
	}
	return out
}

func (s *MenuTreeStorage) doCollectRoutesAndDefinitions(tree, definitions *phparray.Array) *phparray.Array {
	routeNames := phparray.New()
	for k, v := range tree.All() {
		id := phparray.ScalarString(k)
		definition := s.cachedDefinition(id)
		if definition == nil {
			definition = phparray.New()
		}
		definitions.Set(k, definition)
		if rn := definition.Value("route_name"); phparray.ToBool(rn) {
			routeNames.Set(rn, rn)
		}
		if sub := arrayValue(arrayValue(v).Value("subtree")); sub.Len() > 0 {
			routeNames = union(routeNames, s.doCollectRoutesAndDefinitions(sub, definitions))
		}
	}
	return routeNames
}

// LoadSubtreeData is loadSubtreeData().
func (s *MenuTreeStorage) LoadSubtreeData(ctx context.Context, id string, maxRelativeDepth any) (*phparray.Array, error) {
	root, err := s.loadFull(ctx, id)
	if err != nil {
		return nil, err
	}
	if root.Len() == 0 {
		return phparray.New(), nil
	}
	parameters := NewMenuTreeParameters()
	parameters.SetRoot(id).OnlyEnabledLinks()
	return s.LoadTreeData(ctx, phparray.ScalarString(root.Value("menu_name")), parameters)
}

// MenuNameInUse is menuNameInUse(). Drupal returns (bool) of the statement object, which is
// always TRUE once the query ran; that is reproduced.
func (s *MenuTreeStorage) MenuNameInUse(ctx context.Context, menuName string) (bool, error) {
	query := s.selectQuery()
	query.AddField(s.Table, "mlid", "")
	if err := mustCondition(query.Condition("menu_name", menuName, "=")); err != nil {
		return false, err
	}
	query.SetRange(0, 1)
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return false, err
	}
	return st != nil, nil
}

// GetMenuNames is getMenuNames(): the menu names in use, keyed by themselves.
func (s *MenuTreeStorage) GetMenuNames(ctx context.Context) (*phparray.Array, error) {
	query := s.selectQuery()
	query.AddField(s.Table, "menu_name", "")
	query.Distinct(true)
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	return st.FetchAllKeyed(0, 0)
}

// CountMenuLinks is countMenuLinks(): of a menu, or of all menus when menuName is "".
func (s *MenuTreeStorage) CountMenuLinks(ctx context.Context, menuName string) (int64, error) {
	query := s.selectQuery()
	if menuName != "" {
		if err := mustCondition(query.Condition("menu_name", menuName, "=")); err != nil {
			return 0, err
		}
	}
	st, err := s.safeExecuteSelect(ctx, query.CountQuery())
	if err != nil {
		return 0, err
	}
	v, _, err := st.FetchField(0)
	return phparray.ToInt(v), err
}

// GetAllChildIds is getAllChildIds().
func (s *MenuTreeStorage) GetAllChildIds(ctx context.Context, id string) (*phparray.Array, error) {
	root, err := s.loadFull(ctx, id)
	if err != nil || root.Len() == 0 {
		return phparray.New(), err
	}
	query := s.selectQuery()
	query.AddFields(s.Table, "id")
	if err := mustCondition(query.Condition("menu_name", root.Value("menu_name"), "=")); err != nil {
		return nil, err
	}
	depth := int(phparray.ToInt(root.Value("depth")))
	i := 1
	for ; i <= depth; i++ {
		if err := mustCondition(query.Condition(p(i), root.Value(p(i)), "=")); err != nil {
			return nil, err
		}
	}
	// The next p column should not be empty. This excludes the root link.
	if err := mustCondition(query.Condition(p(i), int64(0), ">")); err != nil {
		return nil, err
	}
	st, err := s.safeExecuteSelect(ctx, query)
	if err != nil {
		return nil, err
	}
	return st.FetchAllKeyed(0, 0)
}

// LoadAllChildren is loadAllChildren(): the enabled links below id, by ID.
func (s *MenuTreeStorage) LoadAllChildren(ctx context.Context, id string, maxRelativeDepth any) (*phparray.Array, error) {
	parameters := NewMenuTreeParameters()
	parameters.SetRoot(id).ExcludeRoot().SetMaxDepth(maxRelativeDepth).OnlyEnabledLinks()
	links, err := s.loadLinks(ctx, "", parameters)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for k, v := range links.All() {
		link, err := s.prepareLink(arrayValue(v), false)
		if err != nil {
			return nil, err
		}
		out.Set(k, link)
	}
	return out, nil
}

// doBuildTreeData is doBuildTreeData().
func (s *MenuTreeStorage) doBuildTreeData(links *phparray.Array, parents []string, depth int64) (*phparray.Array, error) {
	// PHP reverses the array to use array_pop(); a cursor over the links does the same.
	rows := make([]*phparray.Array, 0, links.Len())
	for _, v := range links.Values() {
		rows = append(rows, arrayValue(v))
	}
	pos := 0
	return s.treeDataRecursive(rows, &pos, parents, depth)
}

// treeDataRecursive is treeDataRecursive().
func (s *MenuTreeStorage) treeDataRecursive(links []*phparray.Array, pos *int, parents []string, depth int64) (*phparray.Array, error) {
	tree := phparray.New()
	for *pos < len(links) {
		row := links[*pos]
		*pos++
		definition, err := s.prepareLink(row, true)
		if err != nil {
			return nil, err
		}
		id := row.Value("id")
		inTrail := false
		for _, p := range parents {
			if phparray.LooseEqual(id, p) {
				inTrail = true
				break
			}
		}
		element := phparray.Of(
			"definition", definition,
			"has_children", row.Value("has_children"),
			// We need to determine if we're on the path to root so we can later build the
			// correct active trail.
			"in_active_trail", inTrail,
			"subtree", phparray.New(),
			"depth", row.Value("depth"),
		)
		tree.Set(id, element)
		// Look ahead to the next link, but leave it on the array so it's available to
		// other recursive function calls if we return or build a sub-tree.
		var next *phparray.Array
		if *pos < len(links) {
			next = links[*pos]
		}
		// Check whether the next link is the first in a new sub-tree.
		if next != nil && phparray.ToInt(next.Value("depth")) > depth {
			sub, err := s.treeDataRecursive(links, pos, parents, phparray.ToInt(next.Value("depth")))
			if err != nil {
				return nil, err
			}
			element.Set("subtree", sub)
			// Fetch next link after filling the sub-tree.
			next = nil
			if *pos < len(links) {
				next = links[*pos]
			}
		}
		// Determine if we should exit the loop and return.
		if next == nil || phparray.ToInt(next.Value("depth")) < depth {
			break
		}
	}
	return tree, nil
}

// ensureTableExists is ensureTableExists(): whether the table exists now.
func (s *MenuTreeStorage) ensureTableExists(ctx context.Context) bool {
	err := s.Connection.Schema().CreateTable(ctx, s.Table, SchemaDefinition())
	if err == nil {
		return true
	}
	// If another process has already created the table, attempting to recreate it fails;
	// that is fine.
	if errors.Is(err, db.ErrSchemaObjectExists) {
		return true
	}
	return false
}

// EnsureTableExists creates the table when it is missing (what Drupal's installer gets from
// the first query that fails).
func (s *MenuTreeStorage) EnsureTableExists(ctx context.Context) error {
	exists, err := s.Connection.Schema().TableExists(ctx, s.Table, true)
	if err != nil || exists {
		return err
	}
	return s.Connection.Schema().CreateTable(ctx, s.Table, SchemaDefinition())
}

// serializedFields is serializedFields(): the schema fields marked serialize.
func serializedFields() []string {
	return []string{"route_parameters", "title", "description", "options", "metadata"}
}

// DefinitionFields is definitionFields(): the keys of MenuLinkFieldDefinitions::$defaults.
func DefinitionFields() []string {
	var out []string
	for _, k := range DefinitionDefaults().Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

// DefinitionDefaults is MenuLinkFieldDefinitions::$defaults.
func DefinitionDefaults() *phparray.Array {
	return phparray.Of(
		// (required) The name of the menu for this link.
		"menu_name", "tools",
		// (required) The name of the route this links to, unless it's external.
		"route_name", "",
		// Parameters for route variables when generating a link.
		"route_parameters", phparray.New(),
		// The external URL if this link has one (required if route_name is empty).
		"url", "",
		// The static title for the menu link.
		"title", "",
		// The description.
		"description", "",
		// The plugin ID of the parent link (or NULL for a top-level link).
		"parent", "",
		// The weight of the link.
		"weight", int64(0),
		// The default link options.
		"options", phparray.New(),
		"expanded", int64(0),
		"enabled", int64(1),
		// The name of the module providing this link.
		"provider", "",
		"metadata", phparray.New(),
		// Default class for local task implementations.
		"class", `Drupal\Core\Menu\MenuLinkDefault`,
		"form_class", `Drupal\Core\Menu\Form\MenuLinkDefaultForm`,
		// The plugin ID. Set by the plugin system based on the top-level YAML key.
		"id", "",
	)
}

// findNoLongerExistingLinks is findNoLongerExistingLinks(): discovered links that are not in
// definitions, deepest first.
func (s *MenuTreeStorage) findNoLongerExistingLinks(ctx context.Context, definitions *phparray.Array) ([]string, error) {
	if definitions.Len() == 0 {
		return nil, nil
	}
	query := s.selectQuery()
	query.AddField(s.Table, "id", "")
	if err := mustCondition(query.Condition("discovered", int64(1), "=")); err != nil {
		return nil, err
	}
	if err := mustCondition(query.Condition("id", anyList(keysOf(definitions)), "NOT IN")); err != nil {
		return nil, err
	}
	// Starting from links with the greatest depth will minimize the amount of re-parenting
	// done by the menu storage.
	query.OrderBy("depth", "DESC")
	st, err := query.Execute(ctx)
	if err != nil {
		return nil, err
	}
	col, err := st.FetchCol(0)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range col {
		out = append(out, phparray.ScalarString(v))
	}
	return out, nil
}

// doDeleteMultiple is doDeleteMultiple().
func (s *MenuTreeStorage) doDeleteMultiple(ctx context.Context, ids []string) error {
	q := s.Connection.Delete(s.Table, s.Options)
	if err := mustCondition(q.AddCondition("id", anyList(ids), "IN")); err != nil {
		return err
	}
	_, err := q.Execute(ctx)
	return err
}

func keysOf(a *phparray.Array) []string {
	out := make([]string, 0, a.Len())
	for _, k := range a.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

func anyList(ids []string) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// SchemaDefinition is schemaDefinition(): the menu_tree table, as Drupal defines it.
func SchemaDefinition() *phparray.Array {
	field := func(pairs ...any) *phparray.Array { return phparray.Of(pairs...) }
	parent := func(nth, see string) *phparray.Array {
		return field("description", nth+see, "type", "int", "unsigned", true, "not null", true, "default", int64(0))
	}
	fields := phparray.Of(
		"menu_name", field("description", "The menu name. All links with the same menu name (such as 'tools') are part of the same menu.", "type", "varchar_ascii", "length", int64(32), "not null", true, "default", ""),
		"mlid", field("description", "The menu link ID (mlid) is the integer primary key.", "type", "serial", "unsigned", true, "not null", true),
		"id", field("description", "Unique machine name: the plugin ID.", "type", "varchar_ascii", "length", int64(255), "not null", true),
		"parent", field("description", "The plugin ID for the parent of this link.", "type", "varchar_ascii", "length", int64(255), "not null", true, "default", ""),
		"route_name", field("description", "The machine name of a defined Symfony Route this menu link represents.", "type", "varchar_ascii", "length", int64(255)),
		"route_param_key", field("description", "An encoded string of route parameters for loading by route.", "type", "varchar", "length", int64(2048)),
		"route_parameters", field("description", "Serialized array of route parameters of this menu link.", "type", "blob", "size", "big", "not null", false, "serialize", true),
		"url", field("description", "The external path this link points to (when not using a route).", "type", "varchar", "length", int64(2048), "not null", true, "default", ""),
		"title", field("description", "The serialized title for the link. May be a TranslatableMarkup.", "type", "blob", "size", "big", "not null", false, "serialize", true),
		"description", field("description", "The serialized description of this link - used for admin pages and title attribute. May be a TranslatableMarkup.", "type", "blob", "size", "big", "not null", false, "serialize", true),
		"class", field("description", "The class for this link plugin.", "type", "text", "not null", false),
		"options", field("description", "A serialized array of URL options, such as a query string or HTML attributes.", "type", "blob", "size", "big", "not null", false, "serialize", true),
		// DRUPAL_EXTENSION_NAME_MAX_LENGTH is 50.
		"provider", field("description", "The name of the module that generated this link.", "type", "varchar_ascii", "length", int64(50), "not null", true, "default", "system"),
		"enabled", field("description", "A flag for whether the link should be rendered in menus. (0 = a disabled menu link that may be shown on admin screens, 1 = a normal, visible link)", "type", "int", "not null", true, "default", int64(1), "size", "small"),
		"discovered", field("description", "A flag for whether the link was discovered, so can be purged on rebuild", "type", "int", "not null", true, "default", int64(0), "size", "small"),
		"expanded", field("description", "Flag for whether this link should be rendered as expanded in menus - expanded links always have their child links displayed, instead of only when the link is in the active trail (1 = expanded, 0 = not expanded)", "type", "int", "not null", true, "default", int64(0), "size", "small"),
		"weight", field("description", "Link weight among links in the same menu at the same depth.", "type", "int", "not null", true, "default", int64(0)),
		"metadata", field("description", "A serialized array of data that may be used by the plugin instance.", "type", "blob", "size", "big", "not null", false, "serialize", true),
		"has_children", field("description", "Flag indicating whether any enabled links have this link as a parent (1 = enabled children exist, 0 = no enabled children).", "type", "int", "not null", true, "default", int64(0), "size", "small"),
		"depth", field("description", "The depth relative to the top level. A link with empty parent will have depth == 1.", "type", "int", "not null", true, "default", int64(0), "size", "small"),
		"p1", parent("The first mlid in the materialized path. If N = depth, then pN must equal the mlid. If depth > 1 then p(N-1) must equal the parent link mlid. All pX where X > depth must equal zero. The columns p1 .. p9 are also called the parents.", ""),
		"p2", parent("The second mlid in the materialized path.", " See p1."),
		"p3", parent("The third mlid in the materialized path.", " See p1."),
		"p4", parent("The fourth mlid in the materialized path.", " See p1."),
		"p5", parent("The fifth mlid in the materialized path.", " See p1."),
		"p6", parent("The sixth mlid in the materialized path.", " See p1."),
		"p7", parent("The seventh mlid in the materialized path.", " See p1."),
		"p8", parent("The eighth mlid in the materialized path.", " See p1."),
		"p9", parent("The ninth mlid in the materialized path.", " See p1."),
		"form_class", field("description", "meh", "type", "varchar", "length", int64(255)),
	)
	return phparray.Of(
		"description", "Contains the menu tree hierarchy.",
		"fields", fields,
		"indexes", phparray.Of(
			"menu_parents", phparray.List("menu_name", "p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9"),
			"menu_parent_expand_child", phparray.List("menu_name", "expanded", "has_children", phparray.List("parent", int64(16))),
			"route_values", phparray.List(phparray.List("route_name", int64(32)), phparray.List("route_param_key", int64(16))),
		),
		"primary key", phparray.List("mlid"),
		"unique keys", phparray.Of("id", phparray.List("id")),
	)
}
