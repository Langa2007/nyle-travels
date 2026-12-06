package dbtool

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var targetTables = []string{
	"hotels", "bookings", "payments", "reviews", "tour_availability", "tour_itineraries",
	"booking_participants", "guide_assignments", "guides", "notifications", "wishlists", "email_logs",
}

func (a App) restore(ctx context.Context, target string) error {
	switch target {
	case "hotels-data":
		return a.restoreHotelsData(ctx)
	}
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	switch target {
	case "destinations":
		return a.restoreDestinations(ctx, pool)
	case "tables":
		return a.restoreTables(ctx, pool)
	case "hotels-schema":
		return a.restoreTableSchema(ctx, pool, "hotels")
	default:
		return fmt.Errorf("unknown restore target %q", target)
	}
}

func (a App) restoreDestinations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS destinations (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), name VARCHAR(255) NOT NULL, slug VARCHAR(255) UNIQUE NOT NULL,
		country VARCHAR(100) NOT NULL, region VARCHAR(100), description TEXT, short_description VARCHAR(500),
		latitude DECIMAL(10,8), longitude DECIMAL(11,8), best_time_to_visit TEXT, how_to_get_there TEXT,
		visa_requirements TEXT, health_safety TEXT, currency VARCHAR(50), languages TEXT[], timezone VARCHAR(100),
		featured_image VARCHAR(500), gallery_images TEXT[], meta_title VARCHAR(255), meta_description VARCHAR(255),
		meta_keywords TEXT[], is_featured BOOLEAN DEFAULT FALSE, is_active BOOLEAN DEFAULT TRUE,
		views_count INTEGER DEFAULT 0, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("create destinations table: %w", err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO destinations
		(name,slug,country,region,description,best_time_to_visit,currency,languages,is_featured,latitude,longitude)
		VALUES
		('Maasai Mara National Reserve','maasai-mara','Kenya','Rift Valley','World-famous for the Great Migration and exceptional wildlife viewing.','July to October','KES',ARRAY['English','Swahili','Maa'],true,-1.4946,35.1439),
		('Diani Beach','diani-beach','Kenya','Coast','Pristine white sand beaches along the Indian Ocean with luxury resorts.','December to March','KES',ARRAY['English','Swahili'],true,-4.2770,39.5946),
		('Amboseli National Park','amboseli','Kenya','Rift Valley','Home to large elephant herds with stunning views of Mount Kilimanjaro.','June to October','KES',ARRAY['English','Swahili','Maa'],true,-2.6424,37.2625),
		('Lake Nakuru','lake-nakuru','Kenya','Rift Valley','Famous for flamingos and rhino sanctuary.','January to March','KES',ARRAY['English','Swahili'],true,-0.3031,36.0800)
		ON CONFLICT (slug) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("insert destination data: %w", err)
	}
	a.printf("Destinations table and seed rows restored.\n")
	return nil
}

var createTablePattern = regexp.MustCompile(`(?is)CREATE TABLE public\.([a-z_]+)\s*\(.*?\n\);`)
var alterTablePattern = regexp.MustCompile(`(?is)ALTER TABLE ONLY public\.([a-z_]+)\s+.*?;`)

func (a App) restoreTables(ctx context.Context, pool *pgxpool.Pool) error {
	dump, err := readRepoFile(a.Root, "database/schema/nyle_dump.sql")
	if err != nil {
		return err
	}
	statements := make(map[string]string)
	for _, match := range createTablePattern.FindAllStringSubmatch(string(dump), -1) {
		statements[strings.ToLower(match[1])] = match[0]
	}
	missing := make([]string, 0)
	for _, table := range targetTables {
		statement, ok := statements[table]
		if !ok {
			a.errorf("No CREATE TABLE definition found for %s.\n", table)
			continue
		}
		a.printf("Creating table %s...\n", table)
		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("create %s: %w", table, err)
		}
		missing = append(missing, table)
	}
	for _, match := range alterTablePattern.FindAllStringSubmatch(string(dump), -1) {
		table := strings.ToLower(match[1])
		if !contains(targetTables, table) {
			continue
		}
		if _, err := pool.Exec(ctx, match[0]); err != nil {
			a.errorf("Ignoring constraint/owner restore failure for %s: %v\n", table, err)
		}
	}
	a.printf("Schema restoration attempted for %d tables. This operation restores schema/constraints only, not table data.\n", len(missing))
	return nil
}

func (a App) restoreTableSchema(ctx context.Context, pool *pgxpool.Pool, table string) error {
	dump, err := readRepoFile(a.Root, "database/schema/nyle_dump.sql")
	if err != nil {
		return err
	}
	for _, match := range createTablePattern.FindAllStringSubmatch(string(dump), -1) {
		if strings.EqualFold(match[1], table) {
			if _, err := pool.Exec(ctx, match[0]); err != nil {
				return err
			}
			a.printf("Restored %s table definition from database/schema/nyle_dump.sql.\n", table)
			return nil
		}
	}
	return fmt.Errorf("no table definition for %q in database/schema/nyle_dump.sql", table)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

var hotelsCopyPattern = regexp.MustCompile(`(?is)COPY public\.hotels \([^)]+\) FROM stdin;\r?\n(.*?)\\\.\r?\n`)

func (a App) restoreHotelsData(ctx context.Context) error {
	dump, err := readRepoFile(a.Root, "database/schema/nyle_dump.sql")
	if err != nil {
		return err
	}
	match := hotelsCopyPattern.FindSubmatch(dump)
	if match == nil {
		return errors.New("no hotels COPY payload found in database/schema/nyle_dump.sql")
	}
	conn, err := connectionURL()
	if err != nil {
		return err
	}
	// psql's COPY text format preserves PostgreSQL arrays, JSON and escaped values from the dump.
	command := exec.CommandContext(ctx, "psql", "--set", "ON_ERROR_STOP=1", conn)
	command.Stdin = strings.NewReader(string(match[0]))
	command.Stdout = a.Out.stdout
	command.Stderr = a.Out.stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("restore hotels COPY data with psql: %w", err)
	}
	a.printf("Hotels data restored from database/schema/nyle_dump.sql.\n")
	return nil
}
