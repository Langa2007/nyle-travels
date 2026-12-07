package dbtool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(ctx context.Context, args []string, stdout, stderr interface {
	Write([]byte) (int, error)
}) error {
	root, err := rootDir()
	if err != nil {
		return err
	}
	loadDotEnv(root)
	app := App{Root: root, Out: output{stdout: stdout, stderr: stderr}}
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		app.help()
		return nil
	}

	switch args[0] {
	case "setup":
		return app.setup(ctx)
	case "migrate", "db-migrate":
		command := "status"
		if len(args) > 1 {
			command = args[1]
		}
		return app.migrate(ctx, command)
	case "seed":
		if len(args) < 2 {
			return errors.New("usage: dbtool seed destinations|tours|safaris|settings")
		}
		if args[1] == "settings" {
			return app.seedSettings(ctx, args[2:])
		}
		return app.seed(ctx, args[1])
	case "check":
		if len(args) < 2 {
			return errors.New("usage: dbtool check destinations|settings|tables|video|prisma")
		}
		return app.check(ctx, args[1])
	case "restore":
		if len(args) < 2 {
			return errors.New("usage: dbtool restore destinations|tables|hotels-schema|hotels-data")
		}
		return app.restore(ctx, args[1])
	case "maintenance":
		if len(args) < 2 {
			return errors.New("usage: dbtool maintenance alter-tour-type|settings-table|subscribers-table|tour-packages-table|secure|security-test|fix-images|replace-settings-images")
		}
		return app.maintenance(ctx, args[1], args[2:])
	case "admin":
		if len(args) < 2 || args[1] != "create" {
			return errors.New("usage: dbtool admin create [email] [password]")
		}
		return app.createAdmin(ctx, args[2:])
	case "sync":
		return app.sync(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q (run dbtool help)", args[0])
	}
}

func (a App) help() {
	a.printf(`Go database tooling

Usage:
  go run ./cmd/dbtool <command>

Commands:
  setup                               Apply scripts/schema.sql, Go runtime parity schema, and indexes
  migrate [status|init|seed|reset]    Migration helper; default is status
  seed [destinations|tours|safaris|settings [--file JSON]]
  check [destinations|settings|tables|video|prisma]
  restore [destinations|tables|hotels-schema|hotels-data]
  maintenance [alter-tour-type|settings-table|subscribers-table|tour-packages-table|secure|security-test|fix-images|replace-settings-images]
  admin create [email] [password]
  sync --confirm-sync                 Copy DATABASE_URL_LOCAL into DATABASE_URL_NEON

Database URL priority: DATABASE_URL_NEON, DATABASE_URL_LOCAL, DATABASE_URL.
The tool loads .env from the repository root without overriding exported variables.
`)
}

func (a App) migrate(ctx context.Context, command string) error {
	switch strings.ToLower(command) {
	case "init":
		a.printf("Database schema initialization is managed by Prisma migrations. Run `npx prisma migrate dev` to create migrations.\n")
		return nil
	case "seed":
		pool, err := a.connect(ctx)
		if err != nil {
			return err
		}
		defer pool.Close()
		var count int64
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM destinations").Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			a.printf("Database already contains data. Skipping seed.\n")
			return nil
		}
		a.printf("No destination records exist. No default seed logic is defined by db-migrate.js; run `dbtool seed destinations` or `dbtool seed tours`.\n")
		return nil
	case "reset":
		a.printf("Reset is intentionally not performed. Use `npx prisma migrate reset` to reset the database.\n")
		return nil
	case "status":
		return a.status(ctx)
	default:
		return fmt.Errorf("unknown migration command %q (available: init, seed, reset, status)", command)
	}
}

func (a App) status(ctx context.Context) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	for _, entry := range []struct {
		table string
		label string
	}{
		{"users", "Users"},
		{"destinations", "Destinations"},
		{"tour_packages", "Tours"},
		{"hotels", "Hotels"},
		{"bookings", "Bookings"},
	} {
		exists, err := tableExists(ctx, pool, entry.table)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("status cannot count %s: table %s does not exist", entry.label, entry.table)
		}
		var count int64
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+quoteIdentifier(entry.table)).Scan(&count); err != nil {
			return err
		}
		a.printf("%s: %d\n", entry.label, count)
	}
	a.printf("Database connection successful.\n")
	return nil
}

func (a App) setup(ctx context.Context) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	schema, err := readRepoFile(a.Root, "scripts/schema.sql")
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		return fmt.Errorf("apply scripts/schema.sql: %w", err)
	}
	parity, err := readRepoFile(a.Root, "backend/migrations/001_node_runtime_parity.sql")
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, string(parity)); err != nil {
		return fmt.Errorf("apply Go runtime parity migration: %w", err)
	}
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_bookings_user_status ON bookings(user_id, booking_status)`,
		`CREATE INDEX IF NOT EXISTS idx_bookings_dates_status ON bookings(start_date, end_date, booking_status)`,
		`CREATE INDEX IF NOT EXISTS idx_tour_packages_price ON tour_packages(base_price)`,
		`CREATE INDEX IF NOT EXISTS idx_tour_packages_duration ON tour_packages(duration_days)`,
		`CREATE INDEX IF NOT EXISTS idx_reviews_rating ON reviews(rating)`,
		`CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status)`,
	}
	for _, statement := range indexes {
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("create setup index: %w", err)
		}
	}
	a.printf("Database schema and indexes applied.\n")
	return nil
}

func (a App) check(ctx context.Context, target string) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	switch target {
	case "destinations":
		rows, err := pool.Query(ctx, "SELECT * FROM destinations")
		if err != nil {
			return err
		}
		values, err := rowsToMaps(rows)
		rows.Close()
		if err != nil {
			return err
		}
		return writeJSON(a.Out.stdout, values)
	case "settings":
		rows, err := pool.Query(ctx, `SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'app_settings' ORDER BY ordinal_position`)
		if err != nil {
			return err
		}
		a.printf("Columns in app_settings:\n")
		for rows.Next() {
			var column, dataType string
			if err := rows.Scan(&column, &dataType); err != nil {
				rows.Close()
				return err
			}
			a.printf("- %s: %s\n", column, dataType)
		}
		rows.Close()
		var count int64
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM app_settings").Scan(&count); err != nil {
			return err
		}
		a.printf("Total rows: %d\nSample data:\n", count)
		rows, err = pool.Query(ctx, "SELECT * FROM app_settings LIMIT 5")
		if err != nil {
			return err
		}
		values, err := rowsToMaps(rows)
		rows.Close()
		if err != nil {
			return err
		}
		return writeJSON(a.Out.stdout, values)
	case "tables":
		rows, err := pool.Query(ctx, `SELECT table_schema, table_name FROM information_schema.tables WHERE table_schema NOT IN ('information_schema', 'pg_catalog') ORDER BY table_schema, table_name`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var schema, table string
			if err := rows.Scan(&schema, &table); err != nil {
				return err
			}
			a.printf("%s.%s\n", schema, table)
		}
		return rows.Err()
	case "video":
		rows, err := pool.Query(ctx, "SELECT * FROM app_settings WHERE key = 'showcase_video_section'")
		if err != nil {
			return err
		}
		values, err := rowsToMaps(rows)
		rows.Close()
		if err != nil {
			return err
		}
		if len(values) == 0 {
			a.printf("null\n")
			return nil
		}
		return writeJSON(a.Out.stdout, values[0])
	case "prisma":
		return a.prismaCheck(ctx, pool)
	default:
		return fmt.Errorf("unknown check target %q", target)
	}
}

func (a App) prismaCheck(ctx context.Context, pool *pgxpool.Pool) error {
	a.printf("Checking database tables:\n")
	for _, entry := range []struct {
		table string
		label string
	}{
		{"hotels", "Hotels"},
		{"destinations", "Destinations"},
		{"app_settings", "Settings"},
	} {
		var count int64
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+quoteIdentifier(entry.table)).Scan(&count); err != nil {
			return fmt.Errorf("count %s: %w", entry.table, err)
		}
		a.printf("%s count: %d\n", entry.label, count)
	}
	var value any
	err := pool.QueryRow(ctx, "SELECT value FROM app_settings WHERE key = 'hero_sections'").Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		a.printf("Hero Settings found: false\n")
		return nil
	}
	if err != nil {
		return err
	}
	a.printf("Hero Settings found: true\n")
	if raw, ok := value.([]byte); ok {
		var parsed any
		if err := json.Unmarshal(raw, &parsed); err == nil {
			switch items := parsed.(type) {
			case []any:
				if len(items) > 0 {
					return writeJSON(a.Out.stdout, items[0])
				}
			}
		}
	}
	return writeJSON(a.Out.stdout, value)
}
