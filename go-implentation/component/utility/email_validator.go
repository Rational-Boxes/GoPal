package utility

// IsValidEmail is Drupal\Component\Utility\EmailValidator::isValid(): it
// reports whether email is a valid address according to
// egulias/email-validator's NoRFCWarningsValidation, that is, RFC 5322
// parsing (RFCValidation) that succeeds without raising any RFC warning.
//
// In practice this accepts dot-atom local parts and domains of at least two
// labels; quoted strings, comments, folding white space, domain literals and
// over-long parts all raise warnings or errors and are rejected.
//
// The port lives in email_lexer.go (EmailLexer and doctrine/lexer),
// email_parser.go (EmailParser and the part parsers) and email_idna.go
// (the idn_to_ascii() label length check).
func IsValidEmail(email string) bool {
	// Egulias\EmailValidator\EmailValidator::isValid() with
	// NoRFCWarningsValidation.
	//
	// Drupal keeps one EmailLexer per validator; the state it carries between
	// calls (the recording accumulator) is cleared before it is read, so a
	// fresh lexer per call gives the same results.
	parser := &emailParser{lexer: newEmailLexer()}

	// RFCValidation::isValid(). Nothing in the port throws, so the
	// ExceptionFound path does not exist here.
	if parser.parse(email).isInvalid() {
		return false
	}

	// NoRFCWarningsValidation::isValid(): RFCWarnings when any were raised.
	return len(parser.warnings) == 0
}
