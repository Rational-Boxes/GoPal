package ban

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Schema is ban_schema(), hook_schema() in ban.install, as the Schema API array Drupal
// gives the database layer (pgsql turns the descriptions into comments).
func Schema() map[string]*phparray.Array {
	return map[string]*phparray.Array{
		"ban_ip": phparray.Of(
			"description", "Stores banned IP addresses.",
			"fields", phparray.Of(
				"iid", phparray.Of(
					"description", "Primary Key: unique ID for IP addresses.",
					"type", "serial",
					"unsigned", true,
					"not null", true,
				),
				"ip", phparray.Of(
					"description", "IP address",
					"type", "varchar_ascii",
					"length", int64(40),
					"not null", true,
					"default", "",
				),
			),
			"indexes", phparray.Of(
				"ip", phparray.List("ip"),
			),
			"primary key", phparray.List("iid"),
		),
	}
}

// Install creates the module's tables that are missing (what installing the module does
// with hook_schema()).
func Install(ctx context.Context, conn *db.Connection) error {
	for name, spec := range Schema() {
		exists, err := conn.Schema().TableExists(ctx, name, true)
		if err != nil {
			return err
		}
		if !exists {
			if err := conn.Schema().CreateTable(ctx, name, spec); err != nil {
				return fmt.Errorf("ban: creating %s: %w", name, err)
			}
		}
	}
	return nil
}
