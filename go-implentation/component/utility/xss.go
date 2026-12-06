package utility

// Xss is Drupal\Component\Utility\Xss.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// XssDefaultTags are Xss::filter()'s default allowed tags.
var XssDefaultTags = []string{"a", "em", "strong", "cite", "blockquote", "code", "ul", "ol", "li", "dl", "dt", "dd"}

// XssFilter is Xss::filter(): removes disallowed tags and attributes and dangerous protocols.
// allowedTags nil means XssDefaultTags; allowedProtocols is UrlHelper's allowed list.
func XssFilter(html string, allowedTags, allowedProtocols []string) string { return "" }

// XssFilterAdmin is Xss::filterAdmin(): a very permissive filter for trusted content.
func XssFilterAdmin(html string, allowedProtocols []string) string { return "" }
