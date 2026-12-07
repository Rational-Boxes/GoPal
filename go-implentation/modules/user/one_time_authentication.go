package user

import (
	"crypto/subtle"
	"strconv"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// OneTimeAuthentication is Drupal\user\OneTimeAuthentication's HMAC part: the codes of
// one-time login and account cancellation links. The URLs are Mailer's (mail.go).
type OneTimeAuthentication struct {
	// HashSalt is Settings::getHashSalt().
	HashSalt string
	// RequestTime is the time service's getRequestTime(); nil is now.
	RequestTime func() time.Time
}

// GenerateHmac is generateHmac(): a code for the account and timestamp, safe for URLs.
func (o *OneTimeAuthentication) GenerateHmac(account *Account, timestamp int64) string {
	data := strconv.FormatInt(timestamp, 10)
	data += ":" + strconv.FormatInt(account.Login, 10)
	data += ":" + strconv.FormatInt(account.UID, 10)
	data += ":" + account.Mail
	return utility.HmacBase64(data, o.HashSalt+account.Pass)
}

// VerifyHmac is verifyHmac(): whether the code is the account's for the timestamp, the
// timestamp is not before the account's last login nor in the future, and, with a timeout,
// the code has not expired.
func (o *OneTimeAuthentication) VerifyHmac(account *Account, timestamp int64, hmac string, timeout int64) bool {
	current := o.requestTime()
	timeoutValid := (timeout != 0 && current-timestamp < timeout) || timeout == 0
	return timestamp >= account.Login && timestamp <= current && timeoutValid && hashEquals(hmac, o.GenerateHmac(account, timestamp))
}

func (o *OneTimeAuthentication) requestTime() int64 {
	if o.RequestTime != nil {
		return o.RequestTime().Unix()
	}
	return time.Now().Unix()
}

// hashEquals is hash_equals($known_string, $user_string): a timing-safe comparison.
func hashEquals(known, user string) bool {
	return subtle.ConstantTimeCompare([]byte(known), []byte(user)) == 1
}
