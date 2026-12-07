package user_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// kernel is the current test's Entity API (KernelTestBase's container), set by
// installUserEntitySchema(): the ported tests' setUp() and test methods share it as they
// share $this->container.
var kernel *site.EntityKernel

// installUserEntitySchema is $this->installEntitySchema('user') on a fresh database.
func installUserEntitySchema(t *testing.T) {
	t.Helper()
	k, err := site.NewEntityKernel(context.Background(), pgtest.Open(t), site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	kernel = k
}

// userStorage is \Drupal::entityTypeManager()->getStorage('user').
func userStorage(t *testing.T) *user.UserStorage {
	t.Helper()
	s, err := kernel.Users()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// roleStorage is \Drupal::entityTypeManager()->getStorage('user_role').
func roleStorage(t *testing.T) *user.RoleStorage {
	t.Helper()
	s, err := kernel.Roles()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// createUserEntity is User::create($values).
func createUserEntity(t *testing.T, values *phparray.Array) *user.User {
	t.Helper()
	e, err := userStorage(t).Create(context.Background(), values)
	if err != nil {
		t.Fatal(err)
	}
	return e.(*user.User)
}

// createRole is Role::create($values).
func createRole(t *testing.T, values *phparray.Array) *user.Role {
	t.Helper()
	e, err := roleStorage(t).Create(context.Background(), values)
	if err != nil {
		t.Fatal(err)
	}
	return e.(*user.Role)
}

// save is $entity->save().
func save(t *testing.T, e interface {
	Save(ctx context.Context) (int, error)
}) int {
	t.Helper()
	r, err := e.Save(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r
}
