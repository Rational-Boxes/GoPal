package filesecurity

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// WriteHtaccess is FileSecurity::writeHtaccess(): writes a read-only (0444) .htaccess into
// directory that stops PHP execution and, when deny is true, denies all access. An existing
// file is kept unless force is true. It reports success; a missing directory is a failure.
// (Gopal serves no PHP, but Drupal sites may sit behind Apache sharing these directories.)
func WriteHtaccess(directory string, deny, force bool) bool { return false }

// HtaccessLines is FileSecurity::htaccessLines().
func HtaccessLines(deny bool) string { return "" }
