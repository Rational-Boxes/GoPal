# Project structure

A guide to the Go source of GoPal: where things live, and which files to read first. The
design behind it is in `../design-documents/` (start with `02-architecture.md`). This page
describes the tree as of 2026-12-07.

## Naming rule

Almost every package mirrors a Drupal 11.4.14 namespace, and says so in its doc comment:

| Drupal (PHP) | Go |
|---|---|
| `Drupal\Component\X` (`core/lib/Drupal/Component/X`) | `component/x` |
| `Drupal\Core\X` (`core/lib/Drupal/Core/X`) | `core/x` |
| core module `core/modules/x` | `modules/x` |
| core theme `core/themes/claro` | `themes/claro` |

Like Drupal's, components never import `core` (a test in `component/` enforces it). Where a
PHP class has a Go counterpart, the Go type keeps the class name (`FormBuilder`,
`RenderCache`, `UrlGenerator`, …), so a PHP file can be found from its Go port and back.

## Where to start reading

How a request is served, in order:

1. **`cmd/gopal/main.go`**: the binary. `gopal install` creates the tables and the
   administrator account; `gopal module list|install|uninstall NAME` and
   `gopal theme list|install|uninstall NAME` change the installed extensions (core.extension); `gopal serve` reads the site's state, calls `site.New`, puts the
   server tier in front of it (`internal/server`, configured by `-config gopal.server.yaml`; a missing file means the defaults) and listens
   on HTTP; `gopal mw:list` prints the server-tier chain. `-css-preprocess`/`-js-preprocess` (default on) control aggregation and
   `-public-files` where aggregates are written.
2. **`internal/server`**: the server tier (doc 13 §7), the process-wide chain in front of the
   sites: `server.go` (the `Server`, its atomic chain, reload and drain), `chain.go`
   (collecting, ordering and composing the middleware), `config.go` (`gopal.server.yaml`),
   the built-ins (`builtins.go`: recover, request_id, health, access_log, metrics, max_body,
   timeout; `realip.go`, `compression.go`, `singlesite.go`, the default site resolver). The
   dispatcher at its end calls the resolved site's `ServeHTTP`.
3. **`internal/site/site.go`**: `site.New` wires the services that Drupal's container would
   hold: database, theme and Twig, renderer, Form API, routing, blocks, assets, sessions and
   users.
4. **`internal/site/handler.go`**: `ServeHTTP`, the request pipeline. It serves static files
   under `/core`, loads the session, authenticates the current user, matches the route,
   checks access (CSRF included), runs the controller (a form, a page, a redirect), renders the HTML page, builds the
   Response (`buildResponse`), runs the kernel.response listeners (FinishResponseSubscriber,
   ResponseGeneratorSubscriber, the user module's addCheckToUrl), saves the session (unless the account switcher has turned saving off), sends the response, then runs the kernel.terminate stage (the modules' terminate listeners, such as automated_cron, after a flush and with a context the client cannot cancel). `internal/site/cron.go` wires cron: the state service (per call, null bootstrap bin), the queue service and plugin.manager.queue_worker over the sdk modules' queue workers, the cron service (a database lock backend and account switcher per run), hook_cron() in module order with the system module's, the /cron/{key}, run-cron and cron settings routes, the `_access_system_cron` check, the sdk form-alter hooks and `RunCron` for `gopal cron`. `internal/site/assets.go` wires CSS/JS aggregation, `internal/site/middleware.go` the site-tier middleware list (doc 13), `entity.go` the Entity API services (entity_type.manager over base_field_override, user and user_role, entity_field.manager, typed data, field types, SQL and config entity storage and queries, the definition update manager given to module_installer, the user module's entity hooks; `entity_kernel.go` the same services for the user module's kernel tests), `users.go` the user storage of a database (the one-off upgrade of the tables the pre-Entity-API DBStorage made, the administrator role, `gopal install`'s administrator), `param_conversion.go` route parameter conversion (paramconverter.entity over entity_type.manager and entity.repository), `exceptions.go` the kernel.exception subscribers (403/404 pages and redirects), `access.go`,
   `current_user.go`, `logger.go` and `request_sanitizer.go` Drupal's access, authentication
   and current user, logger and request sanitizer services, `mail.go` plugin.manager.mail (with the logging backend) and the user module's mail, `user_controller.go` date.formatter and the user module's UserController (one-time login links), `menu.go` the menu link system (menu_tree storage, plugin.manager.menu.link, menu.link_tree, the per-request menu.active_trail, the system admin pages and /admin/compact), and `internal/site/modules.go` the module set (the host's own modules plus the installed sdk modules such as ban, compiled in or loaded as Go plugins; their `Register` calls; `gopal install`, module and theme install and uninstall, and the migration of the legacy `gopal.module_list` state key). `internal/site/extensions.go` wires the extension lists, theme_handler, module_installer and theme_installer over `core.extension`, the source of truth for installed modules and themes, with the installers' kernel (Register, schema, sdk install hooks, router/menu rebuild, cache flush). `internal/site/config.go` wires configuration synchronisation: the `config` table as config.storage, the config factory, typed config, ConfigManager, ConfigInstaller (with the DefaultConfigMode modes and checkConfigurationToInstall), the export storage manager, the import transformer and the ConfigImporter with its validators, installing and uninstalling modules during an import.
5. **`core/routing/router.go`** matches the route; **`core/render/renderer.go`** turns
   render arrays into HTML; **`core/theme/twig_environment.go`** renders Claro's Twig
   templates.

Templates, CSS, JavaScript and YAML (routes, libraries, theme info) are not copied into this
tree: GoPal reads them at run time from a Drupal 11 checkout (`-drupal-root`, by default
`../drupal-latest`).

## Top level

| Path | What it is |
|---|---|
| `cmd/gopal` | The host binary (`install`, `serve`, `module`, `version`, `mw:list`, and `config:export`, `config:import`, `config:get`, `config:set` in `config.go`, drush's counterparts on the `config` table). `-tags gopal_dynamic` leaves the sdk modules out (plugin mode). |
| `cmd/gopal-build` | The module build pipeline (doc 03 §5): `host`, `module DIR` (a Go plugin + manifest), `middleware DIR` (a server-tier middleware plugin, doc 13 §4), `abi`. |
| `cmd/gopal-testport` | Turns a Drupal PHPUnit class into a Go test skeleton (doc 12). |
| `cmd/gopal-testgate` | The CI gate over ported tests; `-record` writes `testkit/expect.yaml`. |
| `internal/site` | Site assembly and the HTTP handler. `sitetest` holds site checks shared by test binaries; `plugintest` runs ban as a plugin end to end. |
| `internal/server` | The server tier (doc 13): middleware before a site is known, the `singlesite` resolver, server-tier plugin loading. `servertest/testmw` is a test-only middleware plugin; `plugintest` loads it as a `.so`. |
| `internal/metrics` | The exporter-neutral metrics collector (`Registry`) the server tier and sites record into. |
| `internal/staticmodules` | The sdk modules compiled into the binary (static mode, doc 03 §8). |
| `internal/gopalbuild` | The ABI fingerprint and the host and plugin builds behind `gopal-build`. |
| `internal/buildinfo` | Version values stamped at build time. |
| `component/` | `Drupal\Component` ports. |
| `core/` | `Drupal\Core` ports. |
| `modules/` | Core modules ported so far. |
| `themes/claro` | The PHP part of Claro (its hooks); its templates come from the checkout. |
| `sdk/` | The contract between the host and modules (doc 03): `Module`, `Registrar`, services, hooks, middleware, forms, schema, event subscribers (`events.go`: `DefineEvent`, `Subscribe`), hook_cron() (`cron.go`: `HookCron`) and queue worker plugins (`Registrar.QueueWorker`). `sdk/mw` is the middleware contract (doc 13 §2): `Definition`, lifecycle, matchers, the request scope (`RequestID`, `ClientIP`, `Scheme`, `Site`, `Route`), `Intercept`, `Fail`, the metrics interfaces. |
| `testkit/` | Harness for ported Drupal tests. |
| `spikes/` | Stage 0 experiments (plugin ABI, Twig engine, JSON:API), with results. |
| `go.mod`, `go.work` | The module; the workspace adds the spikes. |

## component/ (Drupal\Component)

| Package | Contents |
|---|---|
| **`phparray`** | PHP's ordered array (`*phparray.Array`): int/string keys with PHP's normalisation. The data type of render arrays, form state and config; used everywhere. |
| **`utility`** | `Html` (load/serialize on `x/net/html`), `Xss`, `Unicode`, `UrlHelper`, `Crypt`, `NestedArray`, `SortArray`, `Bytes`, `Color`, `Number`, the email validator and an iconv port. |
| `serialization` | YAML and JSON as Drupal reads and writes them. |
| `render` | `MarkupInterface`, `FormattableMarkup`, `HtmlEscapedText`. |
| `httpfoundation` | Symfony's `Response`, `ResponseHeaderBag` (the computed Cache-Control header) and `RedirectResponse` (its meta-refresh page): the response objects of the kernel.response listeners. Drupal\Component\HttpFoundation belongs here too. |
| `datetime` | `DateTimePlus` on a port of PHP's timelib (`timelib_*.go`). |
| `plugin`, `plugin/…` | Plugin managers, discovery, context, exceptions. `DefaultPluginManager` and attribute discovery over registered namespaces (`default_plugin_manager.go`; `RegisterDefinition` stands in for scanning `#[Attribute]` classes). |
| `discovery`, `filesystem`, `filesecurity`, `frontmatter` | YAML discovery, directory scanning, `.htaccess` protection, front matter. |
| `gettext`, `transliteration`, `diff` | `.po` files, transliteration tables, sebastian/diff. |
| `graph`, `semver`, `version`, `uuid` | Dependency ordering, Composer constraints, module versions, UUIDs. |

## core/ (Drupal\Core)

**Request and response**

| Package | Contents |
|---|---|
| **`routing`** | Routes from `*.routing.yml` (`route_builder.go`), Symfony's `Route` and route compiler, matching (`router.go`, and Drupal's `CoreRouter` in `core_router.go`), route matches, `UrlGenerator`, `Url` (`url_object.go`), `Link` (`link.go`), request filters, redirects. |
| **`session`** | Sessions in the `sessions` table with Drupal's cookie (`session_configuration.go`), user and anonymous accounts, access policies and the permission checker, the account switcher (`account_switcher.go`, with `WritableFlag` as the session handler's write switch). |
| `access` | `AccessResult`, the access manager and checks, the CSRF token generator, access check and route processor. `internal/site/access.go` wires them (with the user module's `PermissionAccessCheck` and `LoginStatusCheck`). |
| `authentication`, `corehttp`, `security`, `tempstore`, `logger` | Authentication providers, cacheable HTTP errors and the HTTP client, the request sanitizer and trusted callbacks, shared and private temp stores, logger channels. |
| `paramconverter`, `enhancer`, `routeprocessor`, `pathprocessor` | Route parameter conversion (entities, revisions), route enhancers, outbound route processors, inbound/outbound path processors (front page). |
| `eventsubscriber` | The kernel.exception event (`ExceptionEvent`, dispatch by priority), `HttpExceptionSubscriberBase`, `CsrfExceptionSubscriber`, `ExceptionLoggingSubscriber` (client errors). `internal/site/exceptions.go` wires them with the user module's `AccessDeniedSubscriber` and the system.4xx subrequest pages. The kernel.response event (`ResponseEvent`), `FinishResponseSubscriber` (Content-language, X-Content-Type-Options, X-Frame-Options, Cache-Control, Expires) and `ResponseGeneratorSubscriber` (X-Generator), wired in `internal/site/handler.go`. The kernel.terminate event (`TerminateEvent`, `KernelTerminate` for `sdk.Subscribe`, `terminate_event.go`). `ConfigImportSubscriber`, the config.importer.validate checks of names, extensions and dependencies. |
| `pagecache` | The page cache request and response policies (`ChainRequestPolicy`, `DefaultRequestPolicy`, `KillSwitch`, `DenyNoCacheRoutes`, `NoServerError`) FinishResponseSubscriber consults. |
| `mail` | `MailManager::mail()` (hook_mail, hook_mail_alter, format, send, the "Unable to send email" error) behind the `MailInterface` backend; `LogMail`, the only backend so far, logs messages instead of sending them. |
| `password`, `flood` | Drupal's password hashes (`PhpPassword`), flood control. |

**Rendering**

| Package | Contents |
|---|---|
| **`render`** | Render arrays and the `Renderer` (`renderer.go`), bubbleable metadata (`bubbleable_metadata.go`, `attachments.go`), placeholders (`placeholder_generator.go`), the render cache (`render_cache.go`), element info. |
| `render/element` | Render and form elements (`elements.go`, `form_elements.go`, `page_elements.go`, `table.go`, `system_compact_link.go`, `choice_elements.go`: checkbox, select, details). |
| `render/maincontent` | The HTML page: a controller's render array into `html.html.twig` with attachments. |
| `render/placeholder`, `render/plugin/…` | Placeholder strategies, the simple page display variant. |
| **`theme`** | The theme registry (`registry.go`), theme manager, preprocess functions, the Twig engine and environment. |
| **`twig`** | A fork of a Go Twig engine (lexer, parser, compiler, executor, sandbox). Every change is logged in `FORK.md`. `twig/php` reproduces PHP's value semantics as Twig sees them. |
| `coretemplate` | Drupal's Twig extension: `Attribute`, filters and functions, the sandbox policy. |
| `template/loader` | Template loaders (theme registry, file system). |
| `asset` | Library discovery and dependency resolution, CSS/JS grouping, the CSS optimizer (byte-identical to Drupal's), JS minification (`js_minify.go`, tdewolff/minify), aggregation and file dumping, the collection renderers. |
| `ajax` | Ajax responses and commands. |
| `messenger`, `breadcrumb` | Status messages, breadcrumbs. |
| **`menu`** | Menu links and local tasks. The menu link system: `menu_link_manager.go` (plugin.manager.menu.link: *.links.menu.yml discovery, rebuild with the static overrides), `menu_tree_storage.go` (MenuTreeStorage and the menu_tree schema), `menu_link_tree.go` (MenuLinkTree: load, transform, build), `menu_tree_parameters.go`, `menu_link_tree_element.go`, `menu_active_trail.go`, `menu_link.go` (MenuLinkBase, MenuLinkDefault), `static_menu_link_overrides.go`, `default_menu_link_tree_manipulators.go`. `menu/menutest` holds MenuLinkMock for tests. |
| `stringtranslation` | `t()`, `TranslatableMarkup`, plural formatting. |
| `datetime` | `DateFormatter` (date.formatter: `format()` with the date format patterns, `formatInterval()`, `formatDiff()` "3 hours 2 minutes", `getSampleDateFormats()`; `date_formatter.go`, `format_diff.go`) and `DrupalDateTime::format()`, in English. |

**Forms**

| Package | Contents |
|---|---|
| **`form`** | The Form API: `FormBuilder` (`builder.go`), form state (`state.go`, `state_interface.go`), validation and submission (`validate_submit.go`), the form cache, the error handler, Ajax, `ConfigFormBase` (`config_form_base.go`: `ConfigForm` with buildForm, the `#config_target` defaults, validateForm and submitForm), `ConfigTarget`, the form preprocess (`preprocess.go`, with select/`form_select_options()` and details) and `AlterHook`, the sdk hook_form_FORM_ID_alter() (`alter_hook.go`). |
| `form/eventsubscriber` | Form Ajax exception handling. |

**Data and storage**

| Package | Contents |
|---|---|
| **`db`** | The Database API: `Connection` (`connection.go`), select/insert/update/delete/merge builders, conditions, schema, transactions, events, the query log (`database.go`). |
| `db/dialect/pgsql` | The PostgreSQL driver (PostgreSQL is the first and, until R1, only database). |
| `db/kernel` | The database kernel tests, run against a throwaway PostgreSQL. |
| `cache`, `cache/cachecontext`, `cache/kernel` | Cache backends (memory; PostgreSQL `cache_*` bins in `database.go`), cache tags and their checksum (`checksum.go`, the `cachetags` table), cacheable metadata, `VariationCache`, cache contexts. Cached values use Gopal's own JSON encoding (`component/serialization/value.go`), not PHP serialization (decision 3). |
| `config`, `config/…` | Configuration storage, schema and typed casting, config actions, checkpoints, config entities (entities *in progress*). Synchronisation: `DatabaseStorage` (the `config` table, Drupal's schema), `FileStorage`, `CachedStorage`, `ManagedStorage`, `StorageComparer`, `ConfigImporter` (`config_importer.go`: validate, the sync steps, extension (un)installs, importCreate/Update/Delete/Rename), `ConfigManager` (diff, entity type by name, dependencies), `ConfigInstaller`, `ExportStorageManager` and `ImportStorageTransformer` (`storage_transformers.go`), the config events and a priority dispatcher (`events.go`); `config/entity` also holds `EntityConfigManager` (`dependency_removal.go`: getConfigEntitiesToChangeOnDependencyRemoval() on the entity type manager) and the storage subclassing hooks of `ConfigEntityStorage` (`InitConfigStorage`, `StorageRecordMapper`); config entity types without a Go class are imported raw (`raw_entity_storage.go`, prefixes from schema in `schema/entity_types.go`). `config/schema` is typed configuration: `TypedConfigManager` (`typed_config_manager.go`: schema discovery, `[%parent]`/`[%key]` type resolution, fallbacks, `castValue`), the element classes `Mapping`, `Sequence`, `Undefined`, `Ignore` (`element.go`), `TypeResolver`, and `SchemaCheckTrait` plus `ConfigSchemaChecker` (`schema_check.go`). `config/constraint` holds LangcodeRequiredIfTranslatableValues. `config/configtest` is the kernel-test harness (memory storage, schema discovery from the checkout's modules, service stubs, config_test/config_schema_test/block module emulation). `config/kernel` holds the ported Config kernel tests (TypedConfigTest, SchemaCheckTraitTest, ConfigSchemaTest, MappingTest, FileStorageFactoryTest, ConfigExportStorageTest, ExportStorageManagerTest, ImportStorageTransformerTest) and `config/kernel/storage` the Storage/ ones (Memory, File, Cached, Database, Managed, StorageReplaceDataWrapper). |
| `entity`, `entity/…` | The Entity API: entity types and their manager, `EntityBase` and `ContentEntityBase`, storage bases, the field manager, access handlers; the entity side of typed data (`typed_data.go`: `EntityAdapter`, `EntityDataDefinition`, `getTypedData()`, `validate()`) and `EntityConstraintViolationList`. `content_entity_fields.go` holds the field side of `ContentEntityBase` (`onChange()`, `__get`/`__set` as `FieldValue`/`SetFieldValue`, `hasTranslationChanges()`, field method invocation); `entity_reference_item.go` holds the entity_reference field type, its list class and the `entity_reference` data type. `entity/typeddata` holds only EntityAdapterUnitTest (the classes sit in `entity` to avoid an import cycle). `content_entity_type.go` is `ContentEntityType`; `content_entity_translation.go` holds translations (the `contentShared` state that a translation shares with its default translation), revisions (`isLatestRevision()`), cloning and `createDuplicate()`, and `ContentEntityBase::baseFieldDefinitions()`; `content_entity_storage_base.go` is `ContentEntityStorageBase` (create, revisions, the persistent entity cache of values, field method invocation, the doc 04 §4 save hooks). `entity/sql` is SQL content entity storage on the decision 10 uniform layout: `mapping.go` (`TableMapping`, a pure function of the entity type and its field storage definitions), `schema.go` (the schema builder and `StorageSchema`: entity type and field storage create/update/delete with two-phase field deletion), `storage.go` (`SqlContentEntityStorage`), `definitions.go` (the last installed schema repository and deleted fields repository, as JSON in key_value), `update_manager.go` (a minimal `EntityDefinitionUpdateManager`, and the module install/uninstall step `ModuleInstaller.EntityTypes` calls), `schema_hooks.go` (the per-entity-type storage schema hook: `RegisterStorageSchema(class, StorageSchemaHooks)` for a `storage_schema` handler class such as NodeStorageSchema), and `PurgeFieldData` (readFieldItemsToPurge/purgeFieldItems). `field_definition_listener.go` in `entity` is FieldDefinitionListener (the bundle field map in key_value `entity.definitions.bundle_field_map`). `entity/sql/kernel` holds the storage smoke test, the query smoke test, the node DDL comparison with the reference site (`testdata/`), the storage schema hook test (`node_storage_schema_test.go`) and field_tags created as field config (`node_field_storage_config_test.go`). `entity/query` is the SQL entity query (`Query`, `QueryAggregate`, `Condition`, `ConditionAggregate`, `Tables`, `Factory`). `entity/entitytest` is test-only: a minimal entity_test module (EntityTest, EntityTestRev, EntityTestMul, EntityTestMulRev, a user stand-in, the entity_test hooks tests rely on) and `Kernel`, the entity kernel-test harness on `pgtest`. `entity/kernel` holds the ported Core/Entity kernel tests. `entity_constraints.go` holds the EntityType, Bundle and EntityUntranslatableFields constraints. |
| `field` | The Field API runtime (no storage): field definitions (`BaseFieldDefinition`, field item data definitions); `FieldItemBase` (a typed data `Map`) and `FieldItemList` (a typed data `ItemList`) with the item/list behaviour (values, `isEmpty`/`filterEmptyItems`, `preSave`/`postSave`/`delete` hooks, `equals`, sample items, the default value form without widgets); `FieldTypePluginManager` (`field.Class` holds each type's static methods); `AttachFieldItemDeriver`, which makes a typed data manager derive `field_item:TYPE`; `MapFieldItemList`, `ChangedFieldItemList`, `PluginSettingsBase`, `FieldFilteredMarkup`. Field type static methods reach services through `ServiceOf` (the definition's field type manager's `Container`). `field/kernel` holds the ported Core/Field kernel tests. |
| `field/entity` | `FieldConfigBase` and `BaseFieldOverride` (`Drupal\Core\Field\FieldConfigBase`, `Entity\BaseFieldOverride`), their storages, and `FieldConfigDefinition`, the field definition view of a field config entity (a config entity's `ToArray()` and a definition's differ in Go). |
| `field/fieldtype` | The core field types: string, string_long, integer, decimal, float, boolean, email, uri, timestamp, created, changed, language, uuid, map, password. Importing the package registers them. `entity_reference` is in `entity` (`entity_reference_item.go`) because it loads and saves entities. |
| `typeddata`, `typeddata/kernel` | The Typed Data API: `TypedDataManager` (data type plugins, `getPropertyInstance()` prototypes, default constraints, canonical representation), `TypedData` and the primitive data types, `Map`, `ItemList`, the list, map and reference definitions, and the `RecursiveValidator` (`recursive_validator.go`). `language_reference.go` holds the valid langcode list (LanguageReference::getAllValidLangcodes). `typeddata/kernel` holds the ported TypedData kernel tests, including ValidKeysConstraintValidatorTest. |
| `validation`, `validation/constraint` | Symfony's validator as Drupal uses it: constraints and their option handling (`constraint.go`), violations, the execution context and violation builder, `DrupalTranslator`, the `ConstraintManager` (validation.constraint) and the Symfony constraints core uses. `validation/constraint` is Drupal's constraint plugins (NotNull, Null, PrimitiveType, ComplexData, AllowedValues, Serialized, CountryCode, Range, Length, Count, Regex, Email), the config ones (`config_constraints.go`: ValidKeys, AtLeastOneOf, Sequentially, MappingCollection, Required/Optional, Uuid, UriHost, FullyValidatable, StringEqualsConcatenatedValues, ClassResolver), PluginExists (`plugin_exists.go`) and ExtensionExists/ExtensionName (`extension_constraints.go`); import it for its registrations. `validation/composite.go` holds Symfony's Composite, AtLeastOneOf, Sequentially, Collection and Uuid; `file_constraints.go` GreaterThanOrEqual/PositiveOrZero and Image; `pcre.go` translates PCRE patterns to RE2. `validation/constraint/unique_field.go` is UniqueField (UniqueFieldValueValidator). `validation/kernel` holds the ported Validation kernel tests. |
| `kv`, `state`, `lock`, `queue` | Key/value stores (`kv/database.go` is `DatabaseStorage`, the `key_value` table), state, locks (`lock/database.go`: DatabaseLockBackend, the `semaphore` table), queues (`queue.go`: the queue interfaces and items; `memory.go`, `database.go`: Memory and DatabaseQueue, the `queue` table; `factory.go`: QueueFactory and QueueDatabaseFactory; `worker.go`: queue workers and QueueWorkerManager with derivers; `errors.go`: SuspendQueueException, DelayedRequeueException, RequeueException). `queue/kernel` holds QueueTest. |
| `cron` | `Drupal\Core\Cron` (`cron.go`): the cron lock, the anonymous account switch, hook_cron() per module with Drupal's run-time log lines, queue processing with lease and suspend/delay/requeue handling, `system.cron_last`, and the cron metrics (doc 13 §7). |
| `extension` | Module and theme discovery, `.info.yml` parsing, the module handler. The extension lists (`module_list.go`: extension.list.module and extension.list.profile, `ModuleConfigSort`; the theme and theme engine lists), `DatabaseDriverList`, `ModuleInstaller` and `ThemeInstaller` (`module_installer.go`, `theme_installer.go`: dependency resolution, `ModuleDependencyMessageTrait`, schema, config, hooks and the router rebuild), and the uninstall validators. `extension/kernel` holds the ported Extension kernel tests (Module/Theme/ThemeEngine ExtensionListTest). |
| `ext` | The module system's host side (doc 03; not a Drupal namespace): the static module registry and the Go plugin loader with its manifest and ABI checks, for modules and for server-tier middleware plugins (doc 13 §4). |
| `hook` | Hook implementation lists and ordering. |
| `site` | `Settings`. |

## modules/

| Package | Contents |
|---|---|
| **`user`** | The user entity type on the SQL entity storage (`user_entity.go`: `User`, its attribute and base fields, preSave/postSave; `user_storage.go`: UserStorage and the UserStorageSchema hook; `user_items.go`: UserNameItem, StatusItem, TimeZoneItem; `timezones_gen.go`), the `user_role` config entity with RoleStorage (`role.go`), UserAccessControlHandler (`user_access_control_handler.go`), the UserName, UserNameUnique, UserMailUnique, UserMailRequired and ProtectedUserField constraints (`user_constraints.go`; UniqueField is core/validation/constraint's), user.data and users_data (`user_data.go`), user_install() and `AccountStorage`, the entity storage seen as `Account` values by the login and account pages (`storage.go`). Also the login, logout and password reset forms (`password_form.go`), the one-time login routes (`user_controller.go`: UserController's resetPass, getResetPassForm, resetPassLogin and userEditPage; `password_reset_form.go`, the confirm form; `one_time_authentication.go`, the links' HMAC), the account page, `AccessDeniedSubscriber`, the cookie provider with addCheckToUrl (`cookie.go`), `UserNameValidator`, the user mail (`mail.go`: _user_mail_notify, hook_mail, one-time login URLs and the tokens the user.mail templates use). |
| `system` | The system module: its hooks, the cron parts (`cron.go`: SystemHooks::cron() as `CronHook`, `CronAccessCheck`, `CronController`, `CronForm`), the CSS/JS aggregate controllers (`asset_controller.go`), and SystemManager, SystemController's overview() and systemAdminMenuBlockPage(), and the admin_block_content/admin_page preprocess (`admin.go`), and `SystemConfigSubscriber` (`config_subscriber.go`: an import must not be empty and must have this site's UUID). |
| `field` | The field module (`Drupal\field`): `FieldStorageConfig`, `FieldConfig` and their storages (`storage.go`), the field hooks (`hooks.go`: entity_field_storage_info, entity_bundle_field_info, entity_bundle_delete, the typed hooks field_storage_config_update_forbid and field_purge_*), `FieldPurger`, `CronHook` (`cron.go`: the purge pass of SystemHooks::cron(), purgeBatch(field.settings:purge_batch_size, else the field_purge_batch_size setting, else 50), registered as the field module's hook_cron()), `UninstallValidator`. `field/fieldtest` is the field_test module (test_field, hidden_test_field, entity_test's shape and field_test items, the query alter and field hooks) and FieldKernelTestBase's `Kernel`; `field/kernel` holds the ported field kernel tests. |
| `filter` | The filter module (`Drupal\filter`), an sdk module (`module.go`, `plugin/main.go`; not in the site's default modules): the `filter_format` config entity with its access control handler and permissions (`filter_format.go`), `FilterPluginManager` and `FilterPluginCollection` (`filter.go`, `filter_plugin_collection.go`), the core filters (`filters.go`: autop, url, htmlcorrector, html_escape, html_image_secure, align, image_lazy_load, null; `filter_html.go`), a PCRE-style backtracking matcher for the patterns Go's regexp cannot run (`pcre.go`), check_markup() and the processed_text element (`processed_text.go`), the format repository, permissions and uninstall validator (`services.go`) and the filter_format data type (`data_type.go`). Not ported: the admin UI (format add/edit/disable forms, the overview list builder, filter tips page and routes), filter_caption (needs the template) and hook_help. `filter/filtertest` is the filter_test module and a kernel for the filter and text tests. |
| `text` | The text module (`Drupal\text`), an sdk module: the text, text_long and text_with_summary field types and the TextProcessed computed property (`text.go`), TextSummary::generate() and text_summary() (`summary.go`, `module.go`). Formatters and widgets are not ported (no test that runs needs them). `text/texttest` is the kernel for its tests. |
| `config` | The config module's `StorageReplaceDataWrapper` (single and partial imports). |
| `block` | Block placement and rendering in theme regions. |
| `help`, `path_alias` | Help blocks; path aliases. |
| `automated_cron` | Runs cron after a response once the interval has passed: the kernel.terminate subscriber (`sdk.Subscribe`), the "Run cron every" select (`form.AlterHook("form_system_cron_settings")`) and its help. An sdk module, compiled in or a Go plugin. |
| `ban` | The pilot module for the porting procedure (doc 09): the `ban_ip` table, the middleware (priority 250) and the admin and delete forms, declared in `Register` (`module.go`). Runs compiled in or as a Go plugin (`plugin/main.go`). |

Modules that declare theme hooks (system, user, block) have `theme_hooks_gen.go`, generated from the PHP `hook_theme()`
(`../scripts/reference-fixtures/gen_hook_theme.py`).

## Tests

Tests are Drupal's own, ported first (doc 12):

- `*_drupal_gen_test.go`: generated from a PHPUnit class (data providers, test names). **Do
  not edit**; regenerate with `../scripts/port-tests.sh`.
- `*_drupal_test.go`: the hand translation of each test body, under its PHP source in
  comments. Deviations are marked `// adapt:`; tests without a Go counterpart use
  `testkit.Skip` with a reason. Every translation needs a person's review.
- `*_compat_test.go`: Gopal's output compared with output recorded from the reference PHP site
  (`testdata/*_php.json`, recorded by `../scripts/reference-fixtures/`).
- `testkit/`: assertions (`testkit/assert`), PHP-like helpers, `pgtest` (a throwaway
  PostgreSQL per test binary) and `expect.yaml`, the list of ported classes that are still
  red. The gate fails if a passing class turns red or a red one turns green unrecorded.

```sh
go test ./...                                                # everything
.bin/gopal-testgate check -db ../project-memory.db ./...     # the gate
go test ./internal/site                                      # the login demo, end to end
go test ./internal/server/...                                # the server tier, with a real site behind it
```

## Related records

- `../project-memory.db`: requirements, decisions, module status and every Drupal test
  class with its port status (SQLite).
- `core/twig/FORK.md`: changes to the Twig engine fork.
- `../design-documents/drupal-bug-log.md`: Drupal defects found while porting.
