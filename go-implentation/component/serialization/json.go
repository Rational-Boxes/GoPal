package serialization

// JSON is Drupal\Component\Serialization\Json.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// JSONEncode is Json::encode(): json_encode() with JSON_HEX_TAG | JSON_HEX_APOS |
// JSON_HEX_AMP | JSON_HEX_QUOT, so the result is safe to embed in HTML. PHP arrays are
// *phparray.Array (a list encodes as a JSON array, anything else as an object).
func JSONEncode(v any) (string, error) { return "", nil }

// JSONDecode is Json::decode(): json_decode($string, TRUE). Objects and arrays become
// *phparray.Array, integers int64, other numbers float64.
func JSONDecode(s string) (any, error) { return nil, nil }
