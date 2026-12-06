package asset

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// ErrInvalidAssetType is the \Exception the renderers throw for an unknown asset type.
var ErrInvalidAssetType = errors.New("Exception")

// AssetQueryStringStateKey is AssetQueryString::STATE_KEY.
const AssetQueryStringStateKey = "asset.css_js_query_string"

// StateGetter is what AssetQueryString::get() needs of the state service.
type StateGetter interface {
	Get(ctx context.Context, key string, def any) (any, error)
}

// AssetQueryString is AssetQueryString::get(): the state value asset.css_js_query_string,
// '0' when unset.
func AssetQueryString(ctx context.Context, state StateGetter) (string, error) {
	v, err := state.Get(ctx, AssetQueryStringStateKey, "0")
	if err != nil {
		return "", err
	}
	return phparray.ScalarString(v), nil
}

// FileURLFunc is FileUrlGenerator::generateString().
type FileURLFunc func(uri string) string

// DefaultFileURL is FileUrlGenerator::generateString() for a path relative to the Drupal
// root (what libraries give): base path + path. Stream wrapper URIs and URLs are returned
// unchanged; a page that uses them needs a real file URL generator.
func DefaultFileURL(basePath string) FileURLFunc {
	return func(uri string) string {
		if strings.Contains(uri, "://") || strings.HasPrefix(uri, "//") {
			return uri
		}
		return basePath + strings.TrimPrefix(uri, "/")
	}
}

// CSSCollectionRenderer is Drupal\Core\Asset\CssCollectionRenderer.
type CSSCollectionRenderer struct {
	// QueryString is assetQueryString->get().
	QueryString string
	FileURL     FileURLFunc
}

// Render is render(): a list of html_tag render arrays (<link rel="stylesheet">).
func (r *CSSCollectionRenderer) Render(css *phparray.Array) (*phparray.Array, error) {
	elements := phparray.New()
	for _, asset := range css.All() {
		attributes := phparray.Of("rel", "stylesheet", "media", at(asset, "media"))
		data := phparray.ScalarString(at(asset, "data"))
		switch at(asset, "type") {
		case "file":
			href := r.FileURL(data)
			if !isset(asset.(*phparray.Array), "preprocessed") {
				sep := "?"
				if strings.Contains(data, "?") {
					sep = "&"
				}
				href += sep + r.QueryString
			}
			attributes.Set("href", href)
		case "external":
			attributes.Set("href", data)
		default:
			return nil, &assetError{ErrInvalidAssetType, "Invalid CSS asset type."}
		}
		if extra, ok := at(asset, "attributes").(*phparray.Array); ok && extra.Len() > 0 {
			attributes = plusArrays(attributes, extra)
		}
		elements.Append(phparray.Of("#type", "html_tag", "#tag", "link", "#attributes", attributes))
	}
	return elements, nil
}

// JSCollectionRenderer is Drupal\Core\Asset\JsCollectionRenderer.
type JSCollectionRenderer struct {
	// QueryString is assetQueryString->get().
	QueryString string
	FileURL     FileURLFunc
	// RequestTime is time->getRequestTime(), for assets with cache FALSE.
	RequestTime int64
}

// Render is render(): a list of html_tag render arrays (<script>). The settings asset becomes
// <script type="application/json" data-drupal-selector="drupal-settings-json"> holding
// Json::encode() of the settings.
func (r *JSCollectionRenderer) Render(js *phparray.Array) (*phparray.Array, error) {
	elements := phparray.New()
	for _, a := range js.All() {
		asset, _ := a.(*phparray.Array)
		element := phparray.Of("#type", "html_tag", "#tag", "script", "#value", "")
		data := phparray.ScalarString(asset.Value("data"))
		var attributes *phparray.Array
		switch asset.Value("type") {
		case "setting":
			attributes = phparray.Of("type", "application/json", "data-drupal-selector", "drupal-settings-json")
			encoded, err := serialization.JSONEncode(asset.Value("data"))
			if err != nil {
				return nil, err
			}
			element.Set("#value", encoded)
		case "file":
			src := r.FileURL(data)
			if !isset(asset, "preprocessed") {
				queryString := r.QueryString
				if !phparray.LooseEqual(asset.Value("version"), int64(-1)) {
					queryString = "v=" + phparray.ScalarString(asset.Value("version"))
				}
				sep := "?"
				if strings.Contains(data, "?") {
					sep = "&"
				}
				if phparray.ToBool(asset.Value("cache")) {
					src += sep + queryString
				} else {
					src += sep + strconv.FormatInt(r.RequestTime, 10)
				}
			}
			attributes = phparray.Of("src", src)
		case "external":
			attributes = phparray.Of("src", data)
		default:
			return nil, &assetError{ErrInvalidAssetType, "Invalid JS asset type."}
		}
		if phparray.ToBool(attributes.Value("src")) {
			if extra, ok := asset.Value("attributes").(*phparray.Array); ok && extra.Len() > 0 {
				attributes = plusArrays(attributes, extra)
			}
		}
		element.Set("#attributes", attributes)
		elements.Append(element)
	}
	return elements, nil
}

// compressQueryParameter is UrlHelper::compressQueryParameter() (the component/utility port
// is still a stub): base64url of gzcompress(). Deviation: Go's zlib writer does not produce
// zlib's exact bytes, so the string differs from PHP's, though it decompresses to the same
// data (UrlHelper::uncompressQueryParameter() accepts it).
func compressQueryParameter(data string) string {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, _ = w.Write([]byte(data))
	_ = w.Close()
	s := base64.StdEncoding.EncodeToString(b.Bytes())
	return strings.NewReplacer("+", "-", "/", "_", "=", "").Replace(s)
}
