package config

import "errors"

// Config exceptions thrown by configuration entity code.
var (
	ErrConfigPrefixLength  = errors.New("config prefix length")  // ConfigPrefixLengthException
	ErrConfigDuplicateUUID = errors.New("config duplicate uuid") // ConfigDuplicateUUIDException
	ErrConfigImporter      = errors.New("config importer")       // ConfigImporterException
)

// Errorf returns an error of one of the config exception kinds with Drupal's message.
func Errorf(kind error, format string, args ...any) error { return errorf(kind, format, args...) }
