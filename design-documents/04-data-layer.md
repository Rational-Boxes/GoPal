# 04: Data layer (database, entities, fields, config, cache)

Owner decision: Gopal uses **its own schema**. Data from existing sites comes in through the importer (doc 08). We still keep Drupal's *conceptual* model, because config (views, field storage), JSON:API semantics and the importer all depend on it. We drop the PHP-specific encodings and simplify the parts that had grown irregular.

## 1. Database API: `core/db`

- **Connection pool and drivers:**
  - **PostgreSQL** (`jackc/pgx/v5`, using its native pool) is the **only database until Release R1**. This covers production and the test harness (owner decision 2026-12-05). PostgreSQL features may be used where they simplify the design: `jsonb` for JSON columns, `LISTEN/NOTIFY` for cache-tag and kernel-generation fan-out, advisory locks, transactional DDL.
  - The `Dialect` interface stays, so that **SQLite** (`modernc.org/sqlite`, development and small sites) and **MySQL/MariaDB** (`go-sql-driver/mysql`) can be added after R1. Each one gets its own conformance run.
  - Anything PostgreSQL-specific goes behind the dialect or an optional capability (`dialect.Supports(Notify)`), so the later dialects stay feasible.
- **Query builder:** our own small builder, modelled on Drupal's (`Select`, `Insert`, `Update`, `Upsert`, `Merge`, `Delete`, `Condition` trees).
  - The builder's internals are **exported**: tables, joins, fields and condition tree. Alter hooks (`db.HookQueryAlter.For("node_access")`) can then rewrite queries, as `hook_query_TAG_alter` does. This is how node grants, workspaces and entity-query access checks work.
  - It produces SQL with positional placeholders for each dialect. It handles identifier quoting and an optional table prefix.
  - It supports tags (`AddTag`) and metadata (`AddMeta`).
- **Dialect interface:**
  - `Quote`
  - `MapType(spec)`
  - `UpsertSQL`
  - operator mapping (pgsql `ILIKE` for case-insensitive `LIKE`)
  - `LimitOffset`
  - `SupportsTransactionalDDL`
  - `IntrospectTable`
- **Transactions:** `db.Tx(ctx, func(ctx) error)`. Nesting becomes `SAVEPOINT`s. The current transaction travels in `ctx`. Post-commit callbacks (`OnCommit`) carry deferred cache-tag invalidations.
- **Schema:** `db.TableSpec{Fields []FieldSpec (ordered); PrimaryKey; UniqueKeys; Indexes (with prefix lengths)}`.
  - It uses the same type and size vocabulary as `hook_schema`: `serial`, `int`, `float`, `numeric`, `varchar`, `varchar_ascii`, `char`, `text`, `blob`, `json`, with sizes `tiny` to `big`.
  - `SchemaManager` applies specs with diffs (create, add, drop, change) and records the applied spec in the `gopal_schema` table, so later diffs are exact.

## 2. Key-value, state, lock, queue, flood

These keep the same semantics and table names as Drupal. Values are **JSON** instead of PHP `serialize`.

| Table | Columns | Notes |
|---|---|---|
| `key_value` | collection, name, value JSON | `state` collection = State API (cached in memory per snapshot + invalidated by tag) |
| `key_value_expire` | + expire | Form cache, tempstore |
| `semaphore` | name, value, expire | DB locks; Postgres may use advisory locks |
| `queue` | item_id, name, data JSON, expire, created | DatabaseQueue claim semantics |
| `flood` | fid, event, identifier, timestamp, expiration | |
| `sessions` | sid (sha256 b64url), uid, hostname, timestamp, data JSON | Doc 05 |
| `watchdog` | Drupal's columns, `variables` JSON | dblog |

## 3. Entity storage: a uniform layout

Drupal uses four table layouts, depending on whether an entity type is revisionable and translatable. On top of that it adds shared versus dedicated field tables, a 48-character hashing rule for table names, and `field__prop` versus `field_prop` column naming.

**Decision 10 (accepted by the owner, 2026-12-07):** Gopal uses one layout for every content entity type. A non-revisionable type simply has no revision tables.

```
{t}               id (serial|varchar), uuid UNIQUE, bundle, revision_id (current default), langcode (original)
{t}_field_data    id, langcode, default_langcode, revision_id, <single-value base fields as columns>   PK(id, langcode)
{t}_revision      revision_id (serial), id, langcode, revision metadata (uid, created, log, default)       [revisionable only]
{t}_field_revision revision_id, id, langcode, <revisionable single-value base fields>                       PK(revision_id, langcode) [revisionable only]
{t}__{field}      entity_id, revision_id, langcode, delta, bundle, deleted, <prop columns {field}_{prop}>   PK(entity_id, deleted, langcode, delta)
{t}_revision__{field}  same, PK(entity_id, revision_id, deleted, langcode, delta)                         [revisionable only]
```

| Aspect | Rule |
|---|---|
| Data table | Always present. Non-translatable types have one row per entity with `langcode` = the entity's language. This removes Drupal's layouts 1 and 2. |
| Multi-property base fields | Columns `{field}__{prop}`, as in Drupal shared tables, e.g. `description__value`. |
| Configurable and multi-value fields | Always go in dedicated `{t}__{field}` tables. |
| Long table names | Over the dialect's limit (Postgres 63, MySQL 64), use a deterministic `{t}__{field[:n]}_{sha1[:8]}`. The mapping is recorded in `gopal_schema`. |
| Logical table names | Kept for Views and the importer: `node_field_data`, `node__body`, `taxonomy_term__parent`. Existing views YAML (`table: node_field_data`) needs no rewrite. |

**Table mapping** (`core/entity/sql/mapping.go`) is a pure function of `(EntityTypeDef, []FieldStorageDef)`. It returns DDL specs plus read and write plans. Port it from `DefaultTableMapping` and `SqlContentEntityStorageSchema`, minus the BC layouts.

Runtime schema changes follow Drupal:

- Creating a field storage config creates its tables.
- Deleting one is two-phase: the tables are renamed to `field_deleted_*`, then purged in batches on cron.
- Changing an entity type definition between releases is handled by `entity.DefinitionUpdate`. It diffs against the last installed definitions, which are kept in `key_value` collection `entity.definitions.installed` as JSON.

**What is built (Stage 3).**

- **Packages.** `core/entity/sql` has the mapping, the schema, the storage, the definition repositories and a minimal `DefinitionUpdateManager`. `core/entity/query` is the SQL entity query, with aggregates. `core/kv/database.go` is the `key_value` table. `ModuleInstaller.EntityTypes` installs a module's entity types after its `hook_schema()` tables, and uninstalls them before those tables are dropped. The `internal/site` wiring is still to do.
- **Table names.** They are the entity type's own: `base_table`, else `{id}`; `data_table`, else `{id}_field_data`; `revision_table`; and `revision_data_table`, else `{id}_field_revision`. The base table holds only the entity keys. The revision table holds `id`, `revision`, `langcode` and the revision metadata.
- **Types without langcode or translation.** If the type has no `langcode` key, the extra columns `langcode` (varchar_ascii 12, default `und`) and `default_langcode` are added. If it is not translatable, only `default_langcode` is added.
- **Dedicated tables.** They keep Drupal's columns, keys and indexes. The table holding dedicated tables' long names is the `gopal_schema` key/value collection. Field schema identifiers (index names) keep Drupal's 48-character hash rule.
- **Comparison with the reference site.** For a node-shaped type, the generated tables match the reference site's node tables exactly, apart from gaps that are not the layout's. The bundle is a string field, because node_type is not ported, so the two `type__target_id` indexes are missing. `node__status_type` comes from node's update functions. `node__field_tags` and `node_revision__field_tags`, with their indexes, are identical, both as a base field and when created as Drupal creates them, as a FieldStorageConfig and a FieldConfig. `node__body` cannot be compared yet: text_with_summary belongs to the text module.
- **Per-entity-type storage schema.** A `storage_schema` handler class (NodeStorageSchema, UserStorageSchema, TermStorageSchema …) registers its overrides with `entitysql.RegisterStorageSchema(class, StorageSchemaHooks{EntitySchema, SharedTableFieldSchema, DedicatedTableSchema})`. Each hook receives what the parent method returned and changes it in place, as the PHP override does after `parent::`. `AddSharedTableFieldIndex`, `AddSharedTableFieldUniqueKey` and `AddSharedTableFieldForeignKey` are the PHP helpers. A test registers NodeStorageSchema's overrides; with them, the frontpage, title_type, created, changed and node_revision langcode indexes match the reference.
- **Configurable fields.** `modules/field` ports FieldStorageConfig and FieldConfig, and `core/field/entity` ports FieldConfigBase and BaseFieldOverride, with their storages, hooks and dependencies. FieldStorageDefinitionListener reacts on the SQL schema: create, update, and two-phase delete to `field_deleted_data_*`. FieldDefinitionListener keeps the bundle field map in `key_value` (`entity.definitions.bundle_field_map`). The DeletedFieldsRepository is in `key_value` too. `FieldPurger.PurgeBatch` is field_purge_batch(); the field module's hook_cron() should call it with `field.settings:purge_batch_size`, but it is not wired. FieldUninstallValidator refuses to uninstall a module that provides a field type still in use. A field config entity is not itself a field definition in Go, since `EntityInterface.ToArray()` and `DataDefinitionInterface.ToArray()` differ. `FieldDefinition()` returns a `FieldConfigDefinition` view, and `fieldentity.FieldConfigOf()` unwraps it.
- **Typed, context-aware hooks.** Hooks are declared with `sdk.DefineHook[F]` and a bridge (`sdk/hook_bridge.go`), and their implementations take `ctx` as their first argument. The module handler binds a registered `sdk.HookImplementation` to the invoking context with `sdk.Listener(ctx, impl)`. `entitytest.ModuleHandler.Implement` does this. `core/hook`'s `Listener` should take `ctx` too, or `extension.ModuleHandler` should store `sdk.HookImplementation` values and bind them per invocation. Either way, a hook that saves inside a transaction joins it.
- **Values and IDs.** Values come back as strings, as PDO returns them, and new IDs are cast to strings as Drupal casts them. Serialized columns are JSON.
- **Persistent entity cache.** It keeps values, not objects (decision 3).
- **Transactions.** Save, delete and deleteRevision run in `Connection.Tx`. Tag invalidations wait for the commit.
- **Hooks and transactions.** The untyped `core/hook` listeners get no context, so the test kernel passes it through `ModuleHandler.Ctx()`. The typed hooks above take `ctx`.

## 4. Entity API: `core/entity`

**Definitions.** `entity.TypeDef{ID, Label, Class: Content|Config, Keys{ID, Revision, Bundle, Label, Langcode, UUID, Published, Owner}, BundleEntityType, Revisionable, Translatable, PersistentCache, Handlers{Storage, Access, ViewBuilder, ListBuilder, Forms map[op]FormFactory, RouteProviders, Translation, ViewsData, StorageSchema}, LinkTemplates, BaseFields func() []field.Def, BundleFields func(bundle) []field.Def, Hooks{PreCreate, PreSave, PostSave, PreDelete, PostDelete, PostLoad}}`.

**In-memory entity.** Fields are added by site builders at runtime, so the core is **dynamic**:

```go
type Entity struct {
    def *TypeDef; bundle string; activeLang string
    values map[string]map[string]*field.ItemList // field → langcode → items (lazy)
    isNew, newRevision, isDefaultRevision, syncing bool
    loadedRevisionID int64; original *Entity
}
func (e *Entity) Get(field string) *field.ItemList          // e.Get("body").First().Str("value")
func (e *Entity) Translation(lang string) *Entity
```

- `go generate` produces typed accessors for base fields only, for example `node.Title(e)` and `node.IsPublished(e)`.
- Twig reaches fields through the `twig.Getter` interface, as `node.field_tags`, `node.label`, `node.bundle` (doc 06).

**Save lifecycle.** The hook order is Drupal's:

1. Begin the transaction.
2. Load `original`.
3. `TypeDef.Hooks.PreSave`, then field `PreSave`, then the hooks `entity_presave` and `{type}_presave`.
4. Write the base, data, revision and field tables.
5. Write the dedicated field tables: delete, then insert the deltas.
6. Reset the static and persistent entity cache.
7. `PostSave`, then field `PostSave`, then `entity_insert|update` and `{type}_insert|update`.
8. Invalidate the tags `{type}:{id}`, `{type}_list` and `{type}_list:{bundle}`. The invalidation runs on commit.
9. Commit.

Create, load (`entity_preload`, `storage_load`, `load`), delete and revision-delete follow Drupal's order in the same way.

**Entity query** (`core/entity/query`). It has the same API surface as Drupal:

- `Condition(path, value, op, lang)`, `Exists`, `Sort`, `Range`, `Pager`, `Count`, `AccessCheck(bool)` (required)
- revisions: `CurrentRevision`, `LatestRevision`, `AllRevisions`
- aggregation

Dotted paths (`uid.entity.name`, `field_tags.entity:taxonomy_term.name`) resolve through the table mapping with automatic joins. Queries are tagged `entity_query`, `entity_query_{type}` and `{type}_access`. JSON:API filtering, Views and the admin listings are all built on it.

**Caches.** These are the static per-request cache, the persistent `cache_entity` bin (`values:{type}:{id}`) and render caching through view builders.

## 5. Field API: `core/field`

- `field.Type` interface:
  - `Schema(storageSettings) []db.FieldSpec`
  - `Properties() []typeddata.PropertyDef` (main property first)
  - `IsEmpty(item)`
  - `PreSave` and `PostSave`
  - `DefaultStorageSettings`, `DefaultFieldSettings`
  - `Constraints`
  - `SampleValue`
  - computed properties as funcs, for example text `processed`
- An item is a small ordered property bag. `ItemList` has deltas and cardinality (-1 means unlimited).
- **Core field types** (host): `boolean`, `changed`, `created`, `decimal`, `email`, `entity_reference`, `float`, `integer`, `language`, `map`, `password`, `string`, `string_long`, `timestamp`, `uri`, `uuid`.
- **Module field types:** `text*`, `datetime`, `daterange`, `file`, `image`, `link`, `list_*`, `telephone`, `comment`, `path`, `layout_section`.
- **Configurable fields** are the config entities `field.storage.{type}.{name}` and `field.field.{type}.{bundle}.{name}`. Their YAML matches Drupal's, so recipes and imported config work unchanged.
- Widgets and formatters are plugin registries. Their settings live in `core.entity_form_display.*` and `core.entity_view_display.*`.

## 6. TypedData and Validation: `core/typeddata`, `core/validation`

- A small tree interface: `Data{Definition(), Value(), Parent(), Path()}`, with definitions for primitives, maps, lists and references. It has the same DataType IDs as Drupal (`string`, `integer`, `entity:node:article`, `field_item:text`), because config schema and normalisers refer to them.
- **Validator:** our own recursive walker plus a constraint registry, using Drupal's constraint names and options so config schema `constraints:` work:
  - `NotNull`, `Length`, `Range`, `Regex`, `AllowedValues`, `Choice`, `Count`, `UniqueField`
  - `ValidReference`, `ReferenceAccess`, `EntityChanged`, `ValidKeys`, `FullyValidatable`
- **Violation messages** copy Drupal's texts, because JSON:API and REST return them (doc 11).

## 7. Configuration: `core/config`

| Part | Design |
|---|---|
| Active store | Table `config(collection, name, data JSON)`. A per-snapshot in-memory cache is invalidated by tag `config:{name}`. |
| Object model | `factory.Get(ctx, name)` returns an immutable `*config.Config` with module overrides, then settings overrides (`Factory.GlobalOverrides`), applied. `factory.GetEditable(ctx, name)` returns the raw object, and `.Save(ctx)` dispatches `config.save`. Values are a `*phparray.Array`, so YAML export keeps key order. |
| Overrides | A priority chain of override providers: language collections (`language.fr`), module providers, then the settings file `config:` section. Cacheability is propagated. |
| Schema | `*.schema.yml` loaded from host and module FS. Wildcards and the `[%parent…]`, `[%key]`, `[field_type]` resolvers are ported from `TypeResolver`. It drives typecasting on save, validation and the translatable/label metadata used by config_translation. |
| Config entities | `config.EntityBase` (id, uuid, langcode, status, dependencies, `third_party_settings`, `_core`). Storage is per `config_prefix`. Queries are filtered in memory. Dependency calculation and cascading removal (`onDependencyRemoval`) are ported. |
| Install | `config/install` (all) and `config/optional` (when dependencies are met) from module FS, run in the module install flow (doc 03 §7). `config.NewExtensionInstallStorage` reads them from the installed extensions' embedded `fs.FS`, in `core.extension` order, the install profile first. |
| Storage | `config.Storage` (null, memory, read-only and cached storages; database and file storages to come). `ReadMultiple` keeps storage order, because the dependency sort breaks ties by it. |
| Sync | YAML directory export and import with `StorageComparer` and a dependency-ordered `ConfigImporter` (with extension install/uninstall steps). **The YAML emitter matches Drupal's output format**: key order, quoting, `''` versus `~`, indentation. A Drupal `config/sync` directory and Gopal's should diff cleanly. |
| Actions | Config action registry (`simpleConfigUpdate`, `entity_create`, `entity_method` actions such as `grantPermissions`, `setComponent`, `createForEach`, `cloneAs`) for recipes. |

## 8. Cache: `core/cache`

- **Backend interface:** `GetMulti(ctx, cids, allowInvalid)`, `Set(cid, data, expire, tags)`, `Delete*`, `Invalidate*`, `GC`.
- **Backends:**
  - memory (LRU)
  - database (`cache_{bin}`: cid, data bytes, expire, created, tags, checksum)
  - chained-fast (memory in front of the DB, with a last-write timestamp per bin)
  - Redis (phase 2)
- **Cache tags:** Drupal's checksum scheme. The `cachetags(tag, invalidations)` counters are summed per item. Invalidations are deferred to commit. In multi-node setups a Postgres `LISTEN/NOTIFY` or Redis pub/sub channel invalidates memory tiers.
- **Cache contexts:** a registry of resolvers. Each returns a context value for a request: `user`, `user.roles`, `user.permissions`, `url.path`, `url.query_args[:key]`, `route`, `languages:{type}`, `theme`, `session`, `user.node_grants:{op}`, `url.query_args.pagers:{n}`. Parent/child optimisation is included (`user` implies `user.permissions`).
- **VariationCache:** redirect entries for contexts discovered at render time. It is ported carefully from Drupal. Both the render cache and the dynamic page cache depend on it.
- **Encoding:** cache payloads use `encoding/gob` or msgpack internally. They are never shared with PHP.
