package utility

// UserAgent is Drupal\Component\Utility\UserAgent.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// GetBestMatchingLangcode is UserAgent::getBestMatchingLangcode(): the langcode from
// langcodes that best matches an Accept-Language header, using mappings (browser langcode →
// Drupal langcode). ok is false where PHP returns FALSE.
func GetBestMatchingLangcode(acceptLanguage string, langcodes []string, mappings map[string]string) (langcode string, ok bool) {
	return "", false
}
