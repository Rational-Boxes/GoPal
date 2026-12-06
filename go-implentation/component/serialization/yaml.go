package serialization

import "errors"

// YAML is Drupal\Component\Serialization\Yaml (backed by Symfony YAML in PHP). Its output
// must match Symfony's byte for byte, because configuration exports are diffed and
// committed (doc 14).
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// ErrInvalidDataType is InvalidDataTypeException: the input cannot be parsed or dumped.
var ErrInvalidDataType = errors.New("serialization: invalid data type")

// YAMLFileExtension is Yaml::getFileExtension().
const YAMLFileExtension = "yml"

// YAMLEncode is Yaml::encode(): Symfony Yaml::dump($data, PHP_INT_MAX, 2,
// DUMP_EXCEPTION_ON_INVALID_TYPE | DUMP_MULTI_LINE_LITERAL_BLOCK). Objects are not supported.
func YAMLEncode(v any) (string, error) { return "", nil }

// YAMLDecode is Yaml::decode(): mappings and sequences become *phparray.Array; an empty
// document is nil. Errors wrap ErrInvalidDataType and keep Symfony's message, which reports
// the line.
func YAMLDecode(s string) (any, error) { return nil, nil }
