package ban

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Ban is a row of the ban_ip table. IID is the string PDO fetches, as Drupal's code gets it.
type Ban struct {
	IID string
	IP  string
}

// IPManager is BanIpManagerInterface, the ban.ip_manager service.
type IPManager interface {
	// IsBanned is isBanned($ip).
	IsBanned(ctx context.Context, ip string) (bool, error)
	// FindAll is findAll(): every ban, in the order the database returns them.
	FindAll(ctx context.Context) ([]Ban, error)
	// BanIP is banIp($ip).
	BanIP(ctx context.Context, ip string) error
	// UnbanIP is unbanIp($id). Despite the PHP parameter's name, it takes the IP address:
	// BanDelete passes the banned address, and the delete query matches the ip column.
	UnbanIP(ctx context.Context, ip string) error
	// FindByID is findById($ban_id): the banned address, and false when there is none
	// (PHP returns FALSE). The ID is the route parameter's string, as in PHP.
	FindByID(ctx context.Context, banID string) (string, bool, error)
}

// DBIPManager is BanIpManager: the ban_ip table on a database connection.
type DBIPManager struct {
	DB *db.Connection
}

var _ IPManager = (*DBIPManager)(nil)

// NewIPManager is new BanIpManager($connection).
func NewIPManager(conn *db.Connection) *DBIPManager { return &DBIPManager{DB: conn} }

// IsBanned is isBanned(): (bool) of the first column of the first matching row.
func (m *DBIPManager) IsBanned(ctx context.Context, ip string) (bool, error) {
	st, err := m.DB.Query(ctx, "SELECT * FROM {ban_ip} WHERE [ip] = :ip", phparray.Of(":ip", ip), nil)
	if err != nil {
		return false, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return false, err
	}
	return phparray.ToBool(v), nil
}

// FindAll is findAll(): SELECT * FROM {ban_ip}.
func (m *DBIPManager) FindAll(ctx context.Context) ([]Ban, error) {
	st, err := m.DB.Query(ctx, "SELECT * FROM {ban_ip}", nil, nil)
	if err != nil {
		return nil, err
	}
	var bans []Ban
	for {
		row, ok, err := st.FetchAssoc()
		if err != nil {
			return nil, err
		}
		if !ok {
			return bans, nil
		}
		bans = append(bans, Ban{IID: phparray.ScalarString(row.Value("iid")), IP: phparray.ScalarString(row.Value("ip"))})
	}
}

// BanIP is banIp(): a merge keyed on the address, so an address is stored once.
func (m *DBIPManager) BanIP(ctx context.Context, ip string) error {
	q, err := m.DB.Merge("ban_ip", nil).Key("ip", ip)
	if err != nil {
		return err
	}
	_, err = q.Fields(phparray.Of("ip", ip), nil).Execute(ctx)
	return err
}

// UnbanIP is unbanIp(): deletes the rows of the address.
func (m *DBIPManager) UnbanIP(ctx context.Context, ip string) error {
	q, err := m.DB.Delete("ban_ip", nil).AddCondition("ip", ip, "=")
	if err != nil {
		return err
	}
	_, err = q.Execute(ctx)
	return err
}

// FindByID is findById(). Like PHP on PostgreSQL, an ID that is not an integer is a
// database error ("invalid input syntax for type integer").
func (m *DBIPManager) FindByID(ctx context.Context, banID string) (string, bool, error) {
	st, err := m.DB.Query(ctx, "SELECT [ip] FROM {ban_ip} WHERE [iid] = :iid", phparray.Of(":iid", banID), nil)
	if err != nil {
		return "", false, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return "", false, err
	}
	ip := phparray.ScalarString(v)
	// if (!$this->banIp = ...findById()): a stored '' (or '0') is falsy too.
	return ip, phparray.ToBool(v), nil
}
