package ban_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// ipManagerMock is a recording fake of BanIpManagerInterface, standing in for the PHPUnit
// mocks: findAll() gives no bans, isBanned() gives the expected answer, and each
// expects($this->once()) is checked when the test ends.
type ipManagerMock struct {
	t *testing.T

	isBannedIP     *string
	isBannedResult bool
	isBannedCalls  []string

	banIP      *string
	banIPCalls []string
}

var _ ban.IPManager = (*ipManagerMock)(nil)

// expectIsBanned is expects($this->once())->method('isBanned')->with($ip)->willReturn($result).
func (m *ipManagerMock) expectIsBanned(t *testing.T, ip string, result bool) {
	m.isBannedIP, m.isBannedResult = &ip, result
	t.Cleanup(func() {
		if len(m.isBannedCalls) != 1 || m.isBannedCalls[0] != ip {
			t.Errorf("isBanned() was expected once with %q, got calls %q", ip, m.isBannedCalls)
		}
	})
}

// expectBanIP is expects($this->once())->method('banIp')->with($ip).
func (m *ipManagerMock) expectBanIP(t *testing.T, ip string) {
	m.banIP = &ip
	t.Cleanup(func() {
		if len(m.banIPCalls) != 1 || m.banIPCalls[0] != ip {
			t.Errorf("banIp() was expected once with %q, got calls %q", ip, m.banIPCalls)
		}
	})
}

func (m *ipManagerMock) IsBanned(ctx context.Context, ip string) (bool, error) {
	m.isBannedCalls = append(m.isBannedCalls, ip)
	if m.isBannedIP != nil && *m.isBannedIP == ip {
		return m.isBannedResult, nil
	}
	return false, nil
}

func (m *ipManagerMock) FindAll(ctx context.Context) ([]ban.Ban, error) { return nil, nil }

func (m *ipManagerMock) BanIP(ctx context.Context, ip string) error {
	m.banIPCalls = append(m.banIPCalls, ip)
	return nil
}

func (m *ipManagerMock) UnbanIP(ctx context.Context, ip string) error {
	m.t.Errorf("unexpected unbanIp(%q)", ip)
	return nil
}

func (m *ipManagerMock) FindByID(ctx context.Context, banID string) (string, bool, error) {
	m.t.Errorf("unexpected findById(%q)", banID)
	return "", false, nil
}
