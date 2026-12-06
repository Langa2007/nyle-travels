package dbtool

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func (a App) maintenance(ctx context.Context, action string, args []string) error {
	if action == "fix-images" {
		return a.fixImages()
	}
	if action == "replace-settings-images" {
		return a.replaceSettingsImages(ctx)
	}
	if action == "security-test" {
		fs := flag.NewFlagSet("security-test", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		allow := fs.Bool("allow-destructive", false, "allow delete and table-drop probes")
		if err := fs.Parse(args); err != nil {
			return err
		}
		if !*allow {
			return errors.New("security-test may delete app_settings data or drop the app_settings table if protection triggers are absent; pass --allow-destructive only on a disposable database")
		}
		return a.testSecurityTriggers(ctx)
	}
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	switch action {
	case "alter-tour-type":
		_, err = pool.Exec(ctx, `ALTER TABLE tour_packages ADD COLUMN IF NOT EXISTS type VARCHAR(50) DEFAULT 'tour'`)
		if err == nil {
			a.printf("tour_packages.type column is present.\n")
		}
	case "settings-table":
		_, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS app_settings (
			key VARCHAR(255) PRIMARY KEY, value JSONB NOT NULL, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
		if err == nil {
			a.printf("app_settings table created or already present.\n")
		}
	case "subscribers-table":
		_, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS subscribers (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(), email VARCHAR(255) UNIQUE NOT NULL,
			status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active','unsubscribed','bounced')),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
		if err == nil {
			_, err = pool.Exec(ctx, `DROP TRIGGER IF EXISTS update_subscribers_updated_at ON subscribers;
				CREATE TRIGGER update_subscribers_updated_at BEFORE UPDATE ON subscribers
				FOR EACH ROW EXECUTE FUNCTION update_updated_at_column()`)
		}
		if err == nil {
			a.printf("subscribers table created and updated_at trigger installed.\n")
		}
	case "tour-packages-table":
		_, err = pool.Exec(ctx, createTourPackagesSQL)
		if err == nil {
			a.printf("tour_packages table created or already present.\n")
		}
	case "secure":
		return a.secureDatabase(ctx, pool)
	default:
		return fmt.Errorf("unknown maintenance action %q", action)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

const createTourPackagesSQL = `CREATE TABLE IF NOT EXISTS tour_packages (
	id uuid PRIMARY KEY DEFAULT uuid_generate_v4(), destination_id uuid REFERENCES destinations(id),
	name varchar(255) NOT NULL, slug varchar(255) UNIQUE NOT NULL, package_code varchar(50) UNIQUE NOT NULL,
	duration_days integer NOT NULL, duration_nights integer NOT NULL, difficulty_level varchar(50),
	group_size_min integer DEFAULT 1, group_size_max integer DEFAULT 20,
	private_tour_available boolean DEFAULT false, private_tour_price decimal(10,2),
	description text, short_description varchar(500), highlights text[], included_items text[],
	excluded_items text[], what_to_bring text[], physical_rating integer, cultural_rating integer,
	wildlife_rating integer, adventure_rating integer, luxury_rating integer, base_price decimal(10,2) NOT NULL,
	price_currency varchar(3) DEFAULT 'KES', discount_percentage decimal(5,2) DEFAULT 0,
	featured_image varchar(500), gallery_images text[], video_url varchar(500), cancellation_policy text,
	terms_conditions text, min_age integer DEFAULT 0, max_age integer, health_requirements text,
	meta_title varchar(255), meta_description text, meta_keywords text[], is_featured boolean DEFAULT false,
	is_active boolean DEFAULT true, views_count integer DEFAULT 0, booking_count integer DEFAULT 0,
	created_at timestamptz DEFAULT now(), updated_at timestamptz DEFAULT now()
)`

func (a App) secureDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `CREATE OR REPLACE FUNCTION prevent_app_settings_delete()
		RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'DELETE operation on app_settings is prohibited. Only UPDATE operations are allowed.';
			RETURN NULL;
		END;
		$$ LANGUAGE plpgsql`)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `DROP TRIGGER IF EXISTS prevent_delete_trigger ON app_settings;
		CREATE TRIGGER prevent_delete_trigger BEFORE DELETE ON app_settings
		FOR EACH ROW EXECUTE FUNCTION prevent_app_settings_delete()`)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `CREATE OR REPLACE FUNCTION protect_critical_tables()
		RETURNS event_trigger AS $$
		DECLARE obj record;
		BEGIN
			FOR obj IN SELECT * FROM pg_event_trigger_dropped_objects() LOOP
				IF obj.object_identity IN ('public.app_settings','public.subscribers','public.destinations') THEN
					RAISE EXCEPTION 'CRITICAL DROP BLOCKED: Table % is protected by an event trigger.', obj.object_identity;
				END IF;
			END LOOP;
		END;
		$$ LANGUAGE plpgsql`)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `DROP EVENT TRIGGER IF EXISTS protect_critical_tables_trigger;
		CREATE EVENT TRIGGER protect_critical_tables_trigger ON sql_drop
		EXECUTE FUNCTION protect_critical_tables()`)
	if err != nil {
		a.errorf("Could not install DROP protection event trigger (the DB role may require superuser privileges). Row-level app_settings DELETE protection is installed. Error: %v\n", err)
		return nil
	}
	a.printf("Database row and DDL security triggers applied.\n")
	return nil
}

func (a App) testSecurityTriggers(ctx context.Context) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	a.printf("--- TEST 1: Attempting to DELETE from app_settings ---\n")
	_, err = pool.Exec(ctx, "DELETE FROM app_settings WHERE key = 'hero_sections'")
	if err == nil {
		a.errorf("FAILURE: Delete succeeded; hero_sections may have been deleted.\n")
	} else if strings.Contains(err.Error(), "prohibited") {
		a.printf("SUCCESS: Delete was blocked by the database trigger.\n")
	} else {
		a.errorf("DELETE probe error: %v\n", err)
	}
	a.printf("--- TEST 2: Attempting to DROP app_settings ---\n")
	_, err = pool.Exec(ctx, "DROP TABLE IF EXISTS app_settings CASCADE")
	if err == nil {
		a.errorf("FAILURE: DROP succeeded; app_settings has been dropped.\n")
	} else if strings.Contains(err.Error(), "prohibited") || strings.Contains(err.Error(), "BLOCKED") {
		a.printf("SUCCESS: DROP was blocked by the database event trigger.\n")
	} else {
		a.errorf("DROP probe error: %v\n", err)
	}
	return nil
}

var unsplashPattern = regexp.MustCompile(`https://images\.unsplash\.com/photo-[a-zA-Z0-9-]+(\?[^'"\s\\]*)?`)
var clearbitPattern = regexp.MustCompile(`https://logo\.clearbit\.com/[a-zA-Z0-9.-]+`)

func randomToken() string {
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "fallback"
	}
	return strings.ToLower(strings.TrimRight(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(bytes[:]), "="))
}

func (a App) fixImages() error {
	base := filepath.Join(a.Root, "frontend", "src", "components")
	updated := 0
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !(strings.HasSuffix(path, ".js") || strings.HasSuffix(path, ".jsx")) {
			return nil
		}
		original, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := unsplashPattern.ReplaceAllStringFunc(string(original), func(string) string {
			return "https://picsum.photos/seed/" + randomToken() + "/800/600"
		})
		content = clearbitPattern.ReplaceAllStringFunc(content, func(string) string {
			return "https://picsum.photos/seed/logo_" + randomToken() + "/200/200"
		})
		if content == string(original) {
			return nil
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
		updated++
		a.printf("Updated: %s\n", path)
		return nil
	})
	if err != nil {
		return err
	}
	a.printf("Replaced matching Unsplash and Clearbit image URLs in %d files.\n", updated)
	return nil
}

var cloudinaryImages = []string{
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774787263/nyle-travel/settings/dmrc2yxgfnqmyji6bgjn.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774787209/nyle-travel/settings/uajtbsbgz3651pt3dvob.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774787116/nyle-travel/settings/trgheimybdckjldiun3u.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774787097/nyle-travel/settings/dvetzwpvnvcch60ikrnq.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786980/nyle-travel/settings/ovfm9vttxuxw6fiftovl.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786925/nyle-travel/settings/bssukwxgaryhm5bcdqbd.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786895/nyle-travel/settings/d7gnf5c49nndz3mjrjxm.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786868/nyle-travel/settings/nfwzslzoxwg5o0sltoky.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786842/nyle-travel/settings/xellsfr325w7uezyp0no.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774786814/nyle-travel/settings/rxhems39kn5vmtywbnkc.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774694857/nyle-travel/settings/dctibcevvd6s1kehimq4.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774694531/nyle-travel/settings/snyerhj4qbyflunbf6lt.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774694500/nyle-travel/settings/r92scuzkyufsbj2uekd6.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774694400/nyle-travel/settings/m4rqbhvs4muel1vyxbjg.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693971/nyle-travel/settings/barfcvko6w21j1cwodxu.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693914/nyle-travel/settings/hh21grqeiseykhwzygl5.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693839/nyle-travel/settings/wbs0pl0zjyefyrzwqhei.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693822/nyle-travel/settings/jxfic0pueiotrugv7zwk.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693791/nyle-travel/settings/dfqgujvymlsau7xsmuxj.jpg",
	"https://res.cloudinary.com/dfj4qmznz/image/upload/v1774693717/nyle-travel/settings/mlcqnttm5alwsdtqrltf.jpg",
}

func (a App) replaceSettingsImages(ctx context.Context) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, "SELECT key,value FROM app_settings ORDER BY key")
	if err != nil {
		return err
	}
	type setting struct {
		key   string
		value []byte
	}
	var settings []setting
	for rows.Next() {
		var item setting
		if err := rows.Scan(&item.key, &item.value); err != nil {
			rows.Close()
			return err
		}
		settings = append(settings, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	index, changedRows := 0, 0
	for _, item := range settings {
		var value any
		if err := json.Unmarshal(item.value, &value); err != nil {
			return fmt.Errorf("decode settings %s: %w", item.key, err)
		}
		changed := replaceImageValues(value, &index)
		if !changed {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, "UPDATE app_settings SET value=$1::jsonb WHERE key=$2", string(encoded), item.key); err != nil {
			return fmt.Errorf("update settings %s: %w", item.key, err)
		}
		changedRows++
		a.printf("Updated images in section: %s\n", item.key)
	}
	a.printf("Finished restoring Cloudinary images to settings; updated %d settings rows.\n", changedRows)
	return nil
}

func replaceImageValues(value any, index *int) bool {
	changed := false
	switch node := value.(type) {
	case []any:
		for _, child := range node {
			changed = replaceImageValues(child, index) || changed
		}
	case map[string]any:
		keys := make([]string, 0, len(node))
		for key := range node {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if key == "image" || key == "thumbnail" {
				if text, ok := node[key].(string); ok && strings.Contains(text, "images.unsplash.com") && *index < len(cloudinaryImages) {
					node[key] = cloudinaryImages[*index]
					*index++
					changed = true
				}
			}
			changed = replaceImageValues(node[key], index) || changed
		}
	}
	return changed
}
