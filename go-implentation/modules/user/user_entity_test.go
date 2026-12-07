package user_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
)

// TestUserPasswordHashedOnSave: PasswordItem::preSave() hashes a plain password, the
// stored hash checks, and the unique name and mail constraints refuse duplicates (also in
// another case, as UniqueFieldValueValidator compares with LIKE).
func TestUserPasswordHashedOnSave(t *testing.T) {
	installUserEntitySchema(t)
	ctx := context.Background()
	u := createUserEntity(t, phparray.Of("name", "alice", "mail", "alice@example.com", "pass", "secret", "status", true))
	save(t, u)
	loaded, err := userStorage(t).LoadUser(ctx, u.ID())
	if err != nil || loaded == nil {
		t.Fatalf("load: %v %v", loaded, err)
	}
	if !strings.HasPrefix(loaded.Password(), "$2y$") || !(password.PHPPassword{}).Check("secret", loaded.Password()) {
		t.Fatalf("stored password %q", loaded.Password())
	}

	dupe := createUserEntity(t, phparray.Of("name", "ALICE", "mail", "Alice@Example.com", "pass", "x"))
	violations, err := dupe.Validate()
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, v := range violations.All().Values() {
		messages = append(messages, phparray.ScalarString(v.(interface{ Message() any }).Message()))
	}
	got := strings.Join(messages, "\n")
	for _, want := range []string{"The username <em class=\"placeholder\">ALICE</em> is already taken.", "The email address <em class=\"placeholder\">Alice@Example.com</em> is already taken."} {
		if !strings.Contains(got, want) {
			t.Errorf("violations:\n%s\nwant %q", got, want)
		}
	}
}
