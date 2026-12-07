package kernel_test

import (
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// TestMain stops the throwaway PostgreSQL cluster of the kernel tests.
func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }
