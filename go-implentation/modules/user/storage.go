package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// AdminRole is the role with is_admin in the standard install profile.
const AdminRole = "administrator"

// AccountStorage is the user entity storage as the login, password and account pages use
// it: the loaded user entities seen as Account values. Loading and saving go through
// UserStorage (SqlContentEntityStorage on the users, users_field_data and user__roles
// tables).
type AccountStorage struct {
	Users *UserStorage
	// Roles is the user_role storage; nil leaves Account.Admin false.
	Roles *RoleStorage
}

var _ Storage = (*AccountStorage)(nil)

// AccountOf is the Account view of a user entity.
func (s *AccountStorage) AccountOf(ctx context.Context, u *User) (*Account, error) {
	created := phparray.ToInt(u.CreatedTime())
	account := &Account{
		UID:     u.UID(),
		Name:    u.AccountName(),
		Pass:    u.Password(),
		Mail:    u.Email(),
		Status:  u.IsActive(),
		Created: created,
		Login:   phparray.ToInt(u.LastLoginTime()),
		Entity:  u,
	}
	account.RoleIDs = u.RolesExcluding(true)
	if s.Roles != nil && len(account.RoleIDs) > 0 {
		roles, err := s.Roles.LoadRoles(ctx, account.RoleIDs)
		if err != nil {
			return nil, err
		}
		for _, r := range roles {
			if r.IsAdmin() {
				account.Admin = true
			}
		}
	}
	return account, nil
}

func (s *AccountStorage) first(ctx context.Context, entities []entity.EntityInterface) (*Account, error) {
	for _, e := range entities {
		if u, ok := e.(*User); ok {
			return s.AccountOf(ctx, u)
		}
	}
	return nil, nil
}

// Load is load(): nil when there is none.
func (s *AccountStorage) Load(ctx context.Context, uid int64) (*Account, error) {
	u, err := s.Users.LoadUser(ctx, uid)
	if err != nil || u == nil {
		return nil, err
	}
	return s.AccountOf(ctx, u)
}

// LoadByName is loadByProperties(['name' => $name]): the name field is not case
// sensitive, so the entity query compares with LIKE (ILIKE on PostgreSQL).
func (s *AccountStorage) LoadByName(ctx context.Context, name string) (*Account, error) {
	if name == "" {
		return nil, nil
	}
	entities, err := s.Users.LoadByProperties(ctx, phparray.Of("name", name))
	if err != nil {
		return nil, err
	}
	return s.first(ctx, entities)
}

// LoadByMail is loadByProperties(['mail' => $mail]): the first account with the email
// address. The email field's value has no case_sensitive setting, so the entity query
// compares with "=" (case-sensitive on PostgreSQL, as on the reference site).
func (s *AccountStorage) LoadByMail(ctx context.Context, mail string) (*Account, error) {
	if mail == "" {
		return nil, nil
	}
	entities, err := s.Users.LoadByProperties(ctx, phparray.Of("mail", mail))
	if err != nil {
		return nil, err
	}
	return s.first(ctx, entities)
}

// SetPassword is $account->setPassword($password)->save() with a password hashed already
// (the pass item's pre_hashed flag keeps PasswordItem::preSave() from hashing it again).
func (s *AccountStorage) SetPassword(ctx context.Context, uid int64, hash string) error {
	u, err := s.Users.LoadUser(ctx, uid)
	if err != nil || u == nil {
		return err
	}
	items, err := u.Get("pass")
	if err != nil {
		return err
	}
	if err := items.SetProperty("value", hash); err != nil {
		return err
	}
	if err := items.SetProperty("pre_hashed", true); err != nil {
		return err
	}
	_, err = s.Users.Save(ctx, u)
	return err
}

// UpdateLastLoginTimestamp is $account->setLastLoginTime($login) and
// UserStorage::updateLastLoginTimestamp().
func (s *AccountStorage) UpdateLastLoginTimestamp(ctx context.Context, uid, login int64) error {
	u, err := s.Users.LoadUser(ctx, uid)
	if err != nil || u == nil {
		return err
	}
	if err := u.SetLastLoginTime(login); err != nil {
		return err
	}
	return s.Users.UpdateLastLoginTimestamp(ctx, u)
}

// UpdateLastAccessTimestamp is UserStorage::updateLastAccessTimestamp().
func (s *AccountStorage) UpdateLastAccessTimestamp(ctx context.Context, uid, access int64) error {
	return s.Users.UpdateLastAccessTimestamp(ctx, uid, access)
}

// Create creates and saves an active account; account.Pass is a hash already (pre-hashed).
// created is the creation time (0: the request time). It returns the new user ID.
func (s *AccountStorage) Create(ctx context.Context, account *Account, created int64) (int64, error) {
	values := phparray.Of(
		"name", account.Name,
		"mail", account.Mail,
		"init", account.Mail,
		"pass", phparray.Of("value", account.Pass, "pre_hashed", true),
		"status", account.Status,
	)
	if account.UID != 0 {
		values.Set("uid", account.UID)
	}
	if created != 0 {
		values.Set("created", created)
	}
	roles := phparray.New()
	for _, r := range account.RoleIDs {
		roles.Append(r)
	}
	values.Set("roles", roles)
	e, err := s.Users.Create(ctx, values)
	if err != nil {
		return 0, err
	}
	if _, err := s.Users.Save(ctx, e); err != nil {
		return 0, err
	}
	account.UID = phparray.ToInt(e.ID())
	return account.UID, nil
}

// Install is user_install(): the anonymous user (uid 0) and a placeholder for uid 1, which
// the installer's site form (`gopal install`) then updates (name and mail are unique,
// hence the placeholders).
func Install(ctx context.Context, storage entity.StorageInterface) error {
	anonymous, err := storage.Create(ctx, phparray.Of("uid", int64(0), "status", int64(0), "name", ""))
	if err != nil {
		return err
	}
	if _, err := storage.Save(ctx, anonymous); err != nil {
		return err
	}
	admin, err := storage.Create(ctx, phparray.Of(
		"uid", int64(1),
		"name", "placeholder-for-uid-1",
		"mail", "placeholder-for-uid-1",
		"status", true,
	))
	if err != nil {
		return err
	}
	_, err = storage.Save(ctx, admin)
	return err
}

// SetUpAdmin is the installer's site maintenance account form for uid 1
// (SiteConfigureForm::submitForm()): uid 1 gets the name, email address and password
// (a hash: pre-hashed) and the given roles, and is activated. A site without uid 1 gets a
// new account.
func (s *AccountStorage) SetUpAdmin(ctx context.Context, name, mail, hash string, roles []string) (int64, error) {
	u, err := s.Users.LoadUser(ctx, int64(1))
	if err != nil {
		return 0, err
	}
	if u == nil {
		return s.Create(ctx, &Account{UID: 1, Name: name, Mail: mail, Pass: hash, Status: true, RoleIDs: roles}, 0)
	}
	for _, set := range []struct {
		field string
		value any
	}{
		{"name", name},
		{"mail", mail},
		{"init", mail},
		{"pass", phparray.Of("value", hash, "pre_hashed", true)},
		{"status", true},
	} {
		if _, err := u.Set(set.field, set.value, true); err != nil {
			return 0, err
		}
	}
	for _, r := range roles {
		if err := u.AddRole(r); err != nil {
			return 0, err
		}
	}
	if _, err := s.Users.Save(ctx, u); err != nil {
		return 0, err
	}
	return 1, nil
}
