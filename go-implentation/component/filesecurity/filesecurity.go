package filesecurity

import (
	"os"
	"path/filepath"
)

// preventExecution is FileSecurity::htaccessPreventExecution().
const preventExecution = `# Turn off all options we don't need.
Options -Indexes -ExecCGI -Includes -MultiViews

# Set the catch-all handler to prevent scripts from being executed.
SetHandler Drupal_Security_Do_Not_Remove_See_SA_2006_006
<Files *>
  # Override the handler again if we're run later in the evaluation list.
  SetHandler Drupal_Security_Do_Not_Remove_See_SA_2013_003
</Files>

# If we know how to do it safely, disable the PHP engine entirely.
<IfModule mod_php.c>
  php_flag engine off
</IfModule>`

// denyPublicAccess is FileSecurity::denyPublicAccess().
const denyPublicAccess = `# Deny all requests from Apache 2.4+.
<IfModule mod_authz_core.c>
  Require all denied
</IfModule>

# Deny all requests from Apache 2.0-2.2.
<IfModule !mod_authz_core.c>
  Deny from all
</IfModule>`

// WriteHtaccess is FileSecurity::writeHtaccess(): writes a read-only (0444) .htaccess into
// directory that stops PHP execution and, when deny is true, denies all access. An existing
// file is kept unless force is true. It reports success; a missing directory is a failure.
// (Gopal serves no PHP, but Drupal sites may sit behind Apache sharing these directories.)
func WriteHtaccess(directory string, deny, force bool) bool {
	return writeFile(directory, ".htaccess", HtaccessLines(deny), force)
}

// HtaccessLines is FileSecurity::htaccessLines().
func HtaccessLines(deny bool) string {
	if deny {
		return denyPublicAccess + "\n\n" + preventExecution
	}
	return preventExecution
}

// writeFile is FileSecurity::writeFile(). PHP's file_put_contents() truncates a read-only
// file it may not open; like PHP, a forced rewrite of a 0444 file fails unless the process
// may write it anyway.
func writeFile(directory, filename, contents string, force bool) bool {
	path := filepath.Join(directory, filename)
	if _, err := os.Stat(path); err == nil && !force {
		return true
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		return false
	}
	return os.Chmod(path, 0o444) == nil
}
