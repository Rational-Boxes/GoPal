// Ported from Drupal 11.4.14 core/modules/ban/tests/src/Kernel/BanIpTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package ban_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// banIpConnection is the kernel test's database connection ($this->container->get(Connection::class)).
var banIpConnection *db.Connection

// installSchema is KernelTestBase::installSchema($module, $tables), with the module's
// hook_schema() dumped from the reference site to testdata/<module>_schema.json.
func installSchema(t *testing.T, conn *db.Connection, module string, tables ...string) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + module + "_schema.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := phparray.DecodeJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	spec := v.(*phparray.Array)
	for _, table := range tables {
		s, _ := spec.Value(table).(*phparray.Array)
		if s == nil || s.Len() == 0 {
			t.Fatalf("%s module does not define a schema for table '%s'.", module, table)
		}
		if err := conn.Schema().CreateTable(context.Background(), table, s); err != nil {
			t.Fatal(err)
		}
	}
}

// getIpBans ports:
//
//	protected function getIpBans(string $ip): array {
//	  $connection = $this->container->get(Connection::class);
//	  $query = $connection->select('ban_ip', 'bip');
//	  $query->fields('bip', ['iid']);
//	  $query->condition('bip.ip', $ip);
//	  return $query->execute()->fetchAll();
//	}
func getIpBans(t *testing.T, ip string) []any {
	t.Helper()
	query := banIpConnection.Select("ban_ip", "bip", nil)
	query.AddFields("bip", "iid")
	if _, err := query.Condition("bip.ip", ip, "="); err != nil {
		t.Fatal(err)
	}
	st, err := query.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := st.FetchAll(nil, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// BanIpTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installSchema('ban', ['ban_ip']);
//	}
func BanIpTest_setUp(t *testing.T) {
	// parent::setUp(): a fresh database, with the ban module ($modules = ['ban']).
	banIpConnection = pgtest.Open(t)
	installSchema(t, banIpConnection, "ban", "ban_ip")
}

// BanIpTest_testBanIp ports:
//
//	public function testBanIp(): void {
//	  $banIp = $this->container->get(BanIpManagerInterface::class);
//
//	  // Test valid IP addresses.
//	  $ip = '1.2.3.3';
//	  $this->assertCount(0, $this->getIpBans($ip));
//	  $banIp->banIp($ip);
//	  $this->assertCount(1, $this->getIpBans($ip));
//
//	  // Test duplicate ip address are not present in the 'blocked_ips' table
//	  // when they are entered programmatically.
//	  $ip = '1.0.0.0';
//	  $banIp->banIp($ip);
//	  $banIp->banIp($ip);
//	  $banIp->banIp($ip);
//	  $this->assertCount(1, $this->getIpBans($ip));
//
//	  $ip = '';
//	  $banIp->banIp($ip);
//	  $banIp->banIp($ip);
//	  $this->assertCount(1, $this->getIpBans($ip));
//	}
func BanIpTest_testBanIp(t *testing.T) {
	ctx := context.Background()
	// adapt: the container's BanIpManagerInterface service is the SQL manager on the
	// test's connection.
	var banIp ban.IPManager = ban.NewIPManager(banIpConnection)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Test valid IP addresses.
	ip := "1.2.3.3"
	assert.Len(t, 0, getIpBans(t, ip))
	must(banIp.BanIP(ctx, ip))
	assert.Len(t, 1, getIpBans(t, ip))

	// Test duplicate ip address are not present in the 'blocked_ips' table
	// when they are entered programmatically.
	ip = "1.0.0.0"
	must(banIp.BanIP(ctx, ip))
	must(banIp.BanIP(ctx, ip))
	must(banIp.BanIP(ctx, ip))
	assert.Len(t, 1, getIpBans(t, ip))

	ip = ""
	must(banIp.BanIP(ctx, ip))
	must(banIp.BanIP(ctx, ip))
	assert.Len(t, 1, getIpBans(t, ip))
}
