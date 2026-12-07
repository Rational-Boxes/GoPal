package user_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// mapSession is a session in memory.
type mapSession map[string][]byte

func (s mapSession) Get(key string, v any) bool {
	raw, ok := s[key]
	return ok && json.Unmarshal(raw, v) == nil
}

func (s mapSession) Set(key string, v any) error {
	raw, err := json.Marshal(v)
	s[key] = raw
	return err
}

func (s mapSession) Remove(key string) { delete(s, key) }

// TestPassResetToken: the token resetPassLogin() stores under pass_reset_<uid> is what
// AccountForm compares the pass-reset-token query argument with, and save() removes it.
func TestPassResetToken(t *testing.T) {
	session := mapSession{}
	if err := session.Set(user.PassResetSessionKey(5), "secret"); err != nil {
		t.Fatal(err)
	}
	if _, ok := session["pass_reset_5"]; !ok {
		t.Fatal("no pass_reset_5 key")
	}
	for _, c := range []struct {
		uid   int64
		token string
		want  bool
	}{{5, "secret", true}, {5, "other", false}, {5, "", false}, {6, "secret", false}} {
		if got := user.IsPassReset(session, c.uid, c.token); got != c.want {
			t.Errorf("IsPassReset(%d, %q) = %v", c.uid, c.token, got)
		}
	}
	user.ClearPassReset(session, 5)
	if user.IsPassReset(session, 5, "secret") {
		t.Error("token still valid after ClearPassReset")
	}
}

// TestVerifyHmac: OneTimeAuthentication::verifyHmac()'s conditions.
func TestVerifyHmac(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	o := &user.OneTimeAuthentication{HashSalt: "salt", RequestTime: func() time.Time { return now }}
	account := &user.Account{UID: 3, Mail: "a@example.com", Pass: "hash", Login: now.Unix() - 100}
	ts := now.Unix() - 10
	hmac := o.GenerateHmac(account, ts)
	for _, c := range []struct {
		name      string
		timestamp int64
		hmac      string
		timeout   int64
		want      bool
	}{
		{"valid", ts, hmac, 86400, true},
		{"no timeout", ts, hmac, 0, true},
		{"expired", ts, hmac, 10, false},
		{"wrong hmac", ts, hmac + "x", 0, false},
		{"before the last login", now.Unix() - 200, o.GenerateHmac(account, now.Unix()-200), 0, false},
		{"in the future", now.Unix() + 1, o.GenerateHmac(account, now.Unix()+1), 0, false},
	} {
		if got := o.VerifyHmac(account, c.timestamp, c.hmac, c.timeout); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
