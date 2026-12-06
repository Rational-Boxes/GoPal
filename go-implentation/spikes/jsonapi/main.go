// Command jsonapi is Spike C (doc 10 Stage 0): a hand-port of one JSON:API route,
// GET /jsonapi/node/article/{uuid}, for an anonymous user, on a minimal kernel.
// It reads the reference site's database and must answer byte-for-byte like Drupal 11.4.14.
//
// Deliberate shortcuts (each is real Stage 3/4 work, listed in RESULTS.md):
//   - reads Drupal's own tables instead of a Gopal schema filled by the importer (doc 08)
//   - the field list, order and access rules for node--article are hand-written, not derived
//     from entity field definitions
//   - body.processed runs no text-format filters; it is the stored value
//   - no page cache or dynamic page cache
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/jsonapi/phpjson"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type O = phpjson.Object
type M = phpjson.Member

func main() {
	dsn := flag.String("dsn", "postgres://drupal:drupal@127.0.0.1:55432/drupal", "reference site database")
	addr := flag.String("addr", "127.0.0.1:8089", "listen address")
	flag.Parse()
	pool, err := pgxpool.New(context.Background(), *dsn)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jsonapi/node/article/{entity}", func(w http.ResponseWriter, r *http.Request) {
		individual(pool, w, r)
	})
	log.Printf("Spike C listening on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func individual(db *pgxpool.Pool, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := "http://" + r.Host // Drupal builds absolute links from the request's scheme and host
	// Symfony's Request::getUri(): the query string is re-parsed, key-sorted and re-encoded.
	uri := base + r.URL.EscapedPath()
	if q := normalizedQuery(r.URL.RawQuery); q != "" {
		uri += "?" + q
	}
	id := r.PathValue("entity")
	var doc O
	var err error
	status := http.StatusOK
	if bad := invalidQueryParams(r.URL.RawQuery); len(bad) > 0 {
		status = http.StatusBadRequest
		if slices.Contains(bad, "_format") {
			// JsonApiRequestValidator special-cases _format with a friendlier message.
			noQuery := base + r.URL.EscapedPath()
			doc = errorDoc("Bad Request", "400",
				"JSON:API does not need that ugly '_format' query string! 🤘 Use the URL provided in 'links' 🙏", uri, noQuery)
			w.Header().Set("Link", noQuery)
		} else {
			doc = errorDoc("Bad Request", "400",
				"The following query parameters violate the JSON:API spec: '"+strings.Join(bad, "', '")+"'.",
				uri, "https://jsonapi.org/format/#query-parameters")
			w.Header().Set("Link", "https://jsonapi.org/format/#query-parameters")
		}
	} else if uuidRe.MatchString(id) {
		doc, err = loadArticle(ctx, db, base, id)
	} else {
		err = pgx.ErrNoRows
	}
	if status != http.StatusOK {
		// already an error document
	} else if errors.Is(err, pgx.ErrNoRows) {
		status = http.StatusNotFound
		doc = notFound(uri)
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else {
		doc = append(doc, M{"links", O{{"self", O{{"href", uri}}}}})
	}
	body, err := phpjson.Marshal(append(O{{"jsonapi", jsonapiMember}}, doc...))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h := w.Header()
	// Headers Drupal sends on this response (FinishResponseSubscriber, jsonapi, page cache).
	h.Set("Cache-Control", "must-revalidate, no-cache, private")
	h.Set("Content-language", "en")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Expires", "Sun, 19 Nov 1978 05:00:00 GMT")
	h.Set("X-Generator", "GoPal (Drupal 11 compatible)")
	h.Set("Content-Type", "application/vnd.api+json")
	w.WriteHeader(status)
	w.Write(body)
}

var jsonapiMember = O{
	{"version", "1.1"},
	{"meta", O{{"links", O{{"self", O{{"href", "https://jsonapi.org/format/1.1/"}}}}}}},
}

func notFound(via string) O {
	return errorDoc("Not Found", "404",
		`The "entity" parameter was not converted for the path "/jsonapi/node/article/{entity}" (route name: "jsonapi.node--article.individual")`,
		via, "https://www.w3.org/Protocols/rfc2616/rfc2616-sec10.html#sec10.4.5")
}

func errorDoc(title, status, detail, via, info string) O {
	return O{{"errors", []any{O{
		{"title", title},
		{"status", status},
		{"detail", detail},
		{"links", O{{"via", O{{"href", via}}}, {"info", O{{"href", info}}}}},
	}}}}
}

// rfc3339 formats a Drupal timestamp the way the JSON:API timestamp normalizer does.
func rfc3339(ts int64) string { return time.Unix(ts, 0).UTC().Format("2006-01-02T15:04:05-07:00") }

var configUUID = regexp.MustCompile(`s:4:"uuid";s:36:"([0-9a-f-]{36})"`)

func loadArticle(ctx context.Context, db *pgxpool.Pool, base, id string) (O, error) {
	var (
		nid, vid, uid, revUID                 int64
		langcode, title                       string
		status, promote, sticky, defLang, rta int16
		created, changed, revTS               int64
	)
	err := db.QueryRow(ctx, `
		SELECT n.nid, n.vid, d.langcode, d.status, d.uid, d.title, d.created, d.changed, d.promote, d.sticky,
		       d.default_langcode, d.revision_translation_affected, r.revision_timestamp, r.revision_uid
		  FROM node n
		  JOIN node_field_data d ON d.nid = n.nid AND d.default_langcode = 1
		  JOIN node_revision r ON r.vid = n.vid
		 WHERE n.uuid = $1 AND n.type = 'article'`, id).
		Scan(&nid, &vid, &langcode, &status, &uid, &title, &created, &changed, &promote, &sticky,
			&defLang, &rta, &revTS, &revUID)
	if err != nil {
		return nil, err
	}
	if status != 1 {
		return nil, fmt.Errorf("unpublished nodes are out of scope for Spike C")
	}

	// path: {alias, pid, langcode}; alias and pid are null when there is no alias.
	path := O{{"alias", nil}, {"pid", nil}, {"langcode", langcode}}
	var pid int64
	var alias, aliasLang string
	err = db.QueryRow(ctx, `SELECT id, alias, langcode FROM path_alias WHERE path = $1 AND status = 1
		AND langcode IN ($2, 'und') ORDER BY id DESC LIMIT 1`, fmt.Sprintf("/node/%d", nid), langcode).
		Scan(&pid, &alias, &aliasLang)
	if err == nil {
		path = O{{"alias", alias}, {"pid", pid}, {"langcode", aliasLang}}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var body any // null when the field is empty
	var bv, bs, bf *string
	err = db.QueryRow(ctx, `SELECT body_value, body_summary, body_format FROM node__body
		WHERE entity_id = $1 AND deleted = 0 AND langcode = $2 AND delta = 0`, nid, langcode).Scan(&bv, &bs, &bf)
	if err == nil {
		body = O{{"value", deref(bv)}, {"format", deref(bf)}, {"processed", deref(bv)}, {"summary", deref(bs)}}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var comment any
	var cStatus int32
	err = db.QueryRow(ctx, `SELECT comment_status FROM node__comment WHERE entity_id = $1 AND deleted = 0 AND delta = 0`, nid).Scan(&cStatus)
	if err == nil {
		var cid int32
		var lastTS, lastUID, count int64
		var lastName *string
		if err := db.QueryRow(ctx, `SELECT cid, last_comment_timestamp, last_comment_name, last_comment_uid, comment_count
			FROM comment_entity_statistics WHERE entity_type = 'node' AND entity_id = $1 AND field_name = 'comment'`, nid).
			Scan(&cid, &lastTS, &lastName, &lastUID, &count); err != nil {
			return nil, err
		}
		var name any
		if lastName != nil {
			name = *lastName
		}
		comment = O{{"status", int64(cStatus)}, {"cid", int64(cid)}, {"last_comment_timestamp", lastTS},
			{"last_comment_name", name}, {"last_comment_uid", lastUID}, {"comment_count", count}}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	attributes := O{
		{"drupal_internal__nid", nid},
		{"drupal_internal__vid", vid},
		{"langcode", langcode},
		{"revision_timestamp", rfc3339(revTS)},
		// revision_log is omitted: field access hides it from users without "view all revisions".
		{"status", status == 1},
		{"title", title},
		{"created", rfc3339(created)},
		{"changed", rfc3339(changed)},
		{"promote", promote == 1},
		{"sticky", sticky == 1},
		{"default_langcode", defLang == 1},
		{"revision_translation_affected", rta == 1},
		{"path", path},
		{"body", body},
		{"comment", comment},
	}

	self := fmt.Sprintf("%s/jsonapi/node/article/%s", base, id)
	version := "?resourceVersion=" + url.QueryEscape(fmt.Sprintf("id:%d", vid))
	rel := func(name string, data any) M {
		return M{name, O{
			{"data", data},
			{"links", O{
				{"related", O{{"href", self + "/" + name + version}}},
				{"self", O{{"href", self + "/relationships/" + name + version}}},
			}},
		}}
	}
	ident := func(typ, uuid string, internal any) O {
		return O{{"type", typ}, {"id", uuid}, {"meta", O{{"drupal_internal__target_id", internal}}}}
	}

	var cfg []byte
	if err := db.QueryRow(ctx, `SELECT data FROM config WHERE collection = '' AND name = 'node.type.article'`).Scan(&cfg); err != nil {
		return nil, err
	}
	typeUUID := configUUID.FindSubmatch(cfg)
	if typeUUID == nil {
		return nil, errors.New("node.type.article has no uuid")
	}
	userUUID := func(uid int64) (string, error) {
		var u string
		return u, db.QueryRow(ctx, `SELECT uuid FROM users WHERE uid = $1`, uid).Scan(&u)
	}
	revUserUUID, err := userUUID(revUID)
	if err != nil {
		return nil, err
	}
	ownerUUID, err := userUUID(uid)
	if err != nil {
		return nil, err
	}

	var image any // field_image is single-valued: null or one identifier
	var fid int64
	var alt, ititle *string
	var iw, ih *int64
	err = db.QueryRow(ctx, `SELECT field_image_target_id, field_image_alt, field_image_title, field_image_width, field_image_height
		FROM node__field_image WHERE entity_id = $1 AND deleted = 0 AND langcode = $2 AND delta = 0`, nid, langcode).
		Scan(&fid, &alt, &ititle, &iw, &ih)
	if err == nil {
		return nil, errors.New("image items are out of scope for Spike C")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	tags := []any{}
	rows, err := db.Query(ctx, `SELECT t.tid, t.uuid FROM node__field_tags f JOIN taxonomy_term_data t ON t.tid = f.field_tags_target_id
		WHERE f.entity_id = $1 AND f.deleted = 0 AND f.langcode = $2 ORDER BY f.delta`, nid, langcode)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var tid int64
		var tuuid string
		if err := rows.Scan(&tid, &tuuid); err != nil {
			return nil, err
		}
		tags = append(tags, ident("taxonomy_term--tags", tuuid, tid))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	data := O{
		{"type", "node--article"},
		{"id", id},
		{"links", O{
			{"self", O{{"href", self + version}}},
			{"working-copy", O{{"href", self + "?resourceVersion=" + url.QueryEscape("rel:working-copy")}}},
		}},
		{"attributes", attributes},
		{"relationships", O{
			rel("node_type", ident("node_type--node_type", string(typeUUID[1]), "article")),
			rel("revision_uid", ident("user--user", revUserUUID, revUID)),
			rel("uid", ident("user--user", ownerUUID, uid)),
			rel("field_image", image),
			rel("field_tags", tags),
		}},
	}
	return O{{"data", data}}, nil
}

func deref(s *string) any {
	if s == nil {
		return nil
	}
	return strings.Clone(*s)
}
