package dbtool

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Langa2007/nyle-travels/backend/internal/settingsdefaults"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type destinationSeed struct {
	Name, Slug, Region, Description, BestTime string
	Lat, Lon                                  any
	Languages                                 []string
}

var destinationSeedData = []destinationSeed{
	{"Maasai Mara", "maasai-mara", "Rift Valley", "The Maasai Mara is famous for its exceptional wildlife populations and the annual Great Migration.", "June to October", -1.5061, 35.0081, []string{"Maasai", "Swahili", "English"}},
	{"Diani Beach", "diani-beach", "Coast", "Pristine white sand beaches along the Indian Ocean with luxury resorts.", "December to March", -4.2770, 39.5946, []string{"English", "Swahili"}},
	{"Mount Kenya", "mount-kenya", "Central Highlands", "Explore Africa's second-highest mountain and its varied alpine ecosystems.", "January to March", nil, nil, nil},
	{"Amboseli National Park", "amboseli-national-park", "Southern Rift Valley", "See large elephant herds beneath the views of Mount Kilimanjaro.", "June to October", -2.6424, 37.2625, []string{"English", "Swahili", "Maa"}},
	{"Tsavo National Park", "tsavo-national-park", "Coast", "Discover expansive wilderness, wildlife and the famous red elephants of Tsavo.", "June to October", nil, nil, nil},
	{"Nairobi", "nairobi", "Central", "Experience Kenya's capital and its nearby wildlife and cultural attractions.", "June to October", nil, nil, nil},
	{"Lake Nakuru", "lake-nakuru", "Rift Valley", "Famous for flamingos and rhino sanctuary.", "January to March", -0.3031, 36.0800, []string{"English", "Swahili"}},
	{"Laikipia", "laikipia", "Northern Kenya", "Visit community conservancies and diverse wildlife habitats in Laikipia.", "June to October", nil, nil, nil},
	{"Samburu", "samburu", "Northern Kenya", "Discover Samburu's distinctive wildlife and rich local culture.", "June to October", nil, nil, nil},
	{"Watamu", "watamu", "Coast", "Enjoy coastal beaches, marine life and the Watamu Marine National Park.", "December to March", nil, nil, nil},
	{"Lamu Island", "lamu-island", "Coast", "Explore Lamu's historic Swahili architecture and island culture.", "December to March", nil, nil, nil},
	{"Hell's Gate National Park", "hells-gate-national-park", "Rift Valley", "Explore dramatic gorges, geothermal features and open landscapes.", "June to October", nil, nil, nil},
	{"Aberdare National Park", "aberdare-national-park", "Central Highlands", "Discover montane forests, waterfalls and high-altitude wildlife.", "January to March", nil, nil, nil},
	{"Meru National Park", "meru-national-park", "Eastern Kenya", "Experience remote wilderness and varied habitats in eastern Kenya.", "June to October", nil, nil, nil},
	{"Ruma National Park", "ruma-national-park", "Nyanza", "Visit a scenic western Kenya reserve known for its wildlife.", "June to October", nil, nil, nil},
}

var baseTours = []tourSeed{
	{"3-Day Maasai Mara Essential Safari", "NYL-MARA-001", 3, 2, 1250, "easy", "Experience the magic of the Mara with premium game drives and luxury tented accommodation.", "The Maasai Mara is one of the world's most famous wildlife conservation areas. This 3-day safari takes you deep into the heart of the reserve during the best game-viewing times. Expect to see the Big Five and witness the spectacular savannah landscape.", []string{"Big 5 Game Drives", "Sunset Bush Dinner", "Maasai Village Visit"}, []string{"All Game Drives", "Park Entry Fees", "Full Board Accommodation", "Professional Guide"}, []string{"International Flights", "Personal Insurance", "Tips and Gratuities"}, "Maasai Mara", true},
	{"5-Day Diani Beach Luxury Escape", "NYL-DIANI-002", 5, 4, 1850, "easy", "Relax on the pristine white sands of Diani Beach in a 5-star ocean-front resort.", "Voted Africa's best beach destination multiple times, Diani offers turquoise waters and white sands.", []string{"Private Dhow Cruise", "Spa Treatment Package", "Snorkeling at Kisite-Mpunguti"}, []string{"Return Flights from Nairobi", "Airport Transfers", "Half Board Accommodation", "Dhow Cruise"}, []string{"Water Sports Equipment", "Lunches", "Extra Drinks"}, "Diani Beach", true},
	{"Mount Kenya Summit Challenge (Sirimon-Chogoria)", "NYL-KENYA-003", 6, 5, 1450, "challenging", "Conquer Point Lenana on Africa's second highest peak via the most scenic routes.", "A trek up Mount Kenya is a journey through diverse ecosystems, from bamboo forests to alpine moorlands.", []string{"Sunrise at Point Lenana", "Views of Gorges Valley", "Alpine Flora and Fauna"}, []string{"Certified Mountain Guides", "Porters and Cook", "Camping Equipment", "All Meals", "Park Fees"}, []string{"Climbing Gear", "Personal Insurance", "Gratuities"}, "Mount Kenya", false},
	{"Amboseli 'Land of Giants' 4-Day Safari", "NYL-AMBO-004", 4, 3, 1100, "easy", "Get up close with Africa's largest elephants against the backdrop of Mt. Kilimanjaro.", "Amboseli is famous for its large herds of elephants and stunning views of Mount Kilimanjaro.", []string{"Kilimanjaro Views", "Elephant Herd Encounters", "Observation Hill Lookout"}, []string{"All Game Drives", "Park Fees", "Luxury Lodge Stay", "Qualified Ranger"}, []string{"Drinks", "Laundry", "Tips"}, "Amboseli", true},
	{"Lamu Island Cultural Retreat", "NYL-LAMU-005", 4, 3, 950, "easy", "Step back in time on the tranquil, car-free streets of Lamu Old Town.", "Lamu is a UNESCO World Heritage site and the oldest Swahili settlement in East Africa.", []string{"Old Town Walking Tour", "Traditional Dhow Sailing", "Swahili Cooking Class"}, []string{"Boutique Hotel Stay", "Guided Cultural Tours", "Boat Transfers", "Breakfast"}, []string{"International Travel", "Dinners", "Museum Entrance Fees"}, "Lamu", false},
}

type tourSeed struct {
	name, code                     string
	days, nights                   int
	price                          float64
	difficulty, shortDescription   string
	description                    string
	highlights, included, excluded []string
	destination                    string
	featured                       bool
}

var safariSeeds = []struct {
	name, destination string
	days              int
}{
	{"Great Migration Spectacle", "Maasai Mara National Reserve", 7},
	{"Amboseli Elephant Trek", "Amboseli National Park", 5},
	{"Tsavo Red Elephant Safari", "Tsavo National Park", 4},
	{"Samburu Special 5 Safari", "Samburu", 6},
	{"Mara River Crossing Expedition", "Maasai Mara National Reserve", 8},
	{"Kilimanjaro View Safari", "Amboseli National Park", 3},
	{"Tsavo East & West Explorer", "Tsavo National Park", 6},
	{"Northern Frontier Safari", "Samburu", 7},
	{"Big Five Discovery Safari", "Maasai Mara National Reserve", 5},
	{"Amboseli Photography Tour", "Amboseli National Park", 4},
	{"Tsavo Wilderness Adventure", "Tsavo National Park", 5},
	{"Samburu Cultural Safari", "Samburu", 4},
	{"Mara Conservancies Luxury Safari", "Maasai Mara National Reserve", 6},
	{"Amboseli Family Safari", "Amboseli National Park", 5},
	{"Tsavo Bird Watching Safari", "Tsavo National Park", 4},
	{"Samburu Leopard Tracking", "Samburu", 5},
	{"Maasai Mara Balloon Safari", "Maasai Mara National Reserve", 4},
	{"Amboseli Walking Safari", "Amboseli National Park", 3},
	{"Tsavo Night Game Drive Safari", "Tsavo National Park", 4},
	{"Samburu Riverside Safari", "Samburu", 5},
	{"Ultimate Mara Experience", "Maasai Mara National Reserve", 9},
	{"Amboseli Conservation Tour", "Amboseli National Park", 6},
	{"Tsavo Historical Safari", "Tsavo National Park", 5},
	{"Samburu Reticulated Giraffe Tour", "Samburu", 4},
	{"Maasai Mara Cheetah Tracking", "Maasai Mara National Reserve", 5},
	{"Amboseli Eco-Safari", "Amboseli National Park", 4},
	{"Tsavo Man-Eaters Trail Safari", "Tsavo National Park", 5},
	{"Samburu Rugged Terrain Safari", "Samburu", 6},
	{"Mara Triangle Explorer", "Maasai Mara National Reserve", 4},
	{"Amboseli Sunrise Safari", "Amboseli National Park", 3},
}

func (a App) seed(ctx context.Context, kind string) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	switch kind {
	case "destinations":
		return a.seedDestinations(ctx, pool)
	case "tours":
		return a.seedTours(ctx, pool)
	case "safaris":
		return a.seedSafaris(ctx, pool)
	default:
		return fmt.Errorf("unknown seed target %q", kind)
	}
}

func (a App) seedDestinations(ctx context.Context, pool interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}) error {
	created, skipped := 0, 0
	for _, d := range destinationSeedData {
		tag, err := pool.Exec(ctx, `INSERT INTO destinations
			(name, slug, country, region, description, short_description, best_time_to_visit, languages, is_featured, latitude, longitude)
			VALUES ($1,$2,'Kenya',$3,$4,$4,$5,$6,true,$7,$8) ON CONFLICT (slug) DO NOTHING`,
			d.Name, d.Slug, d.Region, d.Description, d.BestTime, d.Languages, d.Lat, d.Lon)
		if err != nil {
			return fmt.Errorf("insert destination %s: %w", d.Name, err)
		}
		if tag.RowsAffected() == 0 {
			skipped++
		} else {
			created++
		}
	}
	var total int64
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM destinations").Scan(&total); err != nil {
		return err
	}
	a.printf("Destination seeding complete: created %d, skipped %d, total %d.\n", created, skipped, total)
	return nil
}

var slugCleaner = regexp.MustCompile(`[^a-z0-9-]+`)
var spaces = regexp.MustCompile(`\s+`)
var repeatedDashes = regexp.MustCompile(`-+`)

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = spaces.ReplaceAllString(value, "-")
	value = slugCleaner.ReplaceAllString(value, "")
	value = repeatedDashes.ReplaceAllString(value, "-")
	return strings.Trim(value, "-")
}

func (a App) ensureDestination(ctx context.Context, tx pgx.Tx, name string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, "SELECT id::text FROM destinations WHERE name=$1 ORDER BY created_at LIMIT 1", name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	err = tx.QueryRow(ctx, `INSERT INTO destinations (name, slug, country, region, short_description, is_active)
		VALUES ($1,$2,'Kenya','East Africa',$3,true)
		ON CONFLICT (slug) DO UPDATE SET slug=EXCLUDED.slug
		RETURNING id::text`, name, destinationSlug(name), "Welcome to "+name+", a beautiful part of Kenya.").Scan(&id)
	return id, err
}

func destinationSlug(value string) string {
	return spaces.ReplaceAllString(strings.ToLower(value), "-")
}

func (a App) seedTours(ctx context.Context, pool *pgxpool.Pool) error {
	tours := append([]tourSeed(nil), baseTours...)
	locations := []string{"Lake Nakuru", "Samburu", "Tsavo East", "Tsavo West", "Hell's Gate", "Lake Naivasha", "Watamu", "Malindi", "Ol Pejeta", "Aberdares", "Meru National Park", "Shimba Hills", "Chyulu Hills", "Taita Hills", "Kakamega Forest", "Lake Baringo", "Lake Bogoria", "Lake Magadi"}
	types := []string{"Safari", "Adventure", "Beach", "Cultural", "Hiking", "Photography"}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 6; i <= 50; i++ {
		location, kind := locations[i%len(locations)], types[i%len(types)]
		days := 2 + i%7
		difficulty := "easy"
		if i%3 == 0 {
			difficulty = "moderate"
		} else if i%5 == 0 {
			difficulty = "challenging"
		}
		code := fmt.Sprintf("NYL-%s-%d", strings.ToUpper(location[:min(4, len(location))]), 100+i)
		tours = append(tours, tourSeed{
			name: fmt.Sprintf("%d-Day %s %s Journey", days, location, kind), code: code, days: days, nights: days - 1,
			price: float64(500 + rng.Intn(20)*100), difficulty: difficulty,
			shortDescription: fmt.Sprintf("An immersive %s experience in the beautiful land of %s. Discover the hidden gems of Kenya.", strings.ToLower(kind), location),
			description:      fmt.Sprintf("Join us for a unique exploration of %s. This %s trip is designed to give you an authentic taste of Kenyan hospitality and nature. We've curated the best spots and activities to ensure an unforgettable journey.", location, strings.ToLower(kind)),
			highlights:       []string{location + " Sightseeing", kind + " Activities", "Local Interaction"},
			included:         []string{"All Transfers", "Guide Services", "Basic Equipment"}, excluded: []string{"Personal Spending", "Tips"},
			destination: location, featured: i%10 == 0,
		})
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	baseImages := []string{
		"https://images.unsplash.com/photo-1516426122078-c23e76319801?auto=format&fit=crop&w=1200",
		"https://images.unsplash.com/photo-1590523278191-995cbcda646b?auto=format&fit=crop&w=1200",
		"https://images.unsplash.com/photo-1547395422-50d4ad545af7?auto=format&fit=crop&w=1200",
		"https://images.unsplash.com/photo-1516426122078-c23e76319801?auto=format&fit=crop&w=1200",
		"https://images.unsplash.com/photo-1590523278191-995cbcda646b?auto=format&fit=crop&w=1200",
	}
	for i, tour := range tours {
		destinationID, err := a.ensureDestination(ctx, tx, tour.destination)
		if err != nil {
			return err
		}
		slug := slugify(tour.name) + "-" + strings.ToLower(tour.code)
		image := baseImages[i]
		if i >= len(baseTours) {
			image = fmt.Sprintf("https://images.unsplash.com/photo-%d?auto=format&fit=crop&w=1200", 1500000000000+i+1)
		}
		_, err = tx.Exec(ctx, `INSERT INTO tour_packages
			(destination_id,name,slug,package_code,duration_days,duration_nights,difficulty_level,description,short_description,
			highlights,included_items,excluded_items,base_price,featured_image,is_featured)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
			ON CONFLICT (package_code) DO UPDATE SET destination_id=EXCLUDED.destination_id,name=EXCLUDED.name,slug=EXCLUDED.slug,
			duration_days=EXCLUDED.duration_days,duration_nights=EXCLUDED.duration_nights,difficulty_level=EXCLUDED.difficulty_level,
			description=EXCLUDED.description,short_description=EXCLUDED.short_description,highlights=EXCLUDED.highlights,
			included_items=EXCLUDED.included_items,excluded_items=EXCLUDED.excluded_items,base_price=EXCLUDED.base_price,
			featured_image=EXCLUDED.featured_image,is_featured=EXCLUDED.is_featured`,
			destinationID, tour.name, slug, tour.code, tour.days, tour.nights, tour.difficulty, tour.description,
			tour.shortDescription, tour.highlights, tour.included, tour.excluded, tour.price, image, tour.featured)
		if err != nil {
			return fmt.Errorf("upsert tour %s: %w", tour.code, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	a.printf("Successfully seeded %d tours.\n", len(tours))
	return nil
}

func (a App) seedSafaris(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	inserted, skipped := 0, 0
	for i, safari := range safariSeeds {
		var id string
		err := tx.QueryRow(ctx, "SELECT id::text FROM destinations WHERE name=$1", safari.destination).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			skipped++
			continue
		}
		if err != nil {
			return err
		}
		code := fmt.Sprintf("SAF-%04d", i+1)
		slug := fmt.Sprintf("%s-%s", slugify(safari.name), strings.ToLower(code))
		price := 1500 + (i*137)%3000
		_, err = tx.Exec(ctx, `INSERT INTO tour_packages
			(destination_id,name,slug,package_code,duration_days,duration_nights,difficulty_level,group_size_min,group_size_max,
			private_tour_available,private_tour_price,description,short_description,highlights,base_price,price_currency,is_active,type)
			VALUES ($1,$2,$3,$4,$5,$6,'moderate',2,12,true,$7,$8,$9,$10,$11,'USD',true,'safari')
			ON CONFLICT (package_code) DO NOTHING`,
			id, safari.name, slug, code, safari.days, safari.days-1, price+1000,
			"Enjoy the ultimate "+safari.name+" with Nyle Travels.", "Experience the "+safari.name+".",
			[]string{"Game drives", "Luxury lodges"}, price)
		if err != nil {
			return fmt.Errorf("insert safari %s: %w", safari.name, err)
		}
		inserted++
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	a.printf("Safari seeding complete: %d inserted (including existing codes), %d skipped because the destination was absent.\n", inserted, skipped)
	return nil
}

func (a App) seedSettings(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("seed settings", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	source := fs.String("file", "", "JSON array of {key,value} settings")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var entries []settingsdefaults.Entry
	var err error
	if *source == "" {
		entries, err = settingsdefaults.CLIDefaults()
		if err != nil {
			return fmt.Errorf("load embedded settings defaults: %w", err)
		}
	} else {
		path := *source
		if !filepath.IsAbs(path) {
			path = filepath.Join(a.Root, path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("decode settings JSON: %w", err)
		}
	}
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, entry := range entries {
		if strings.TrimSpace(entry.Key) == "" || !json.Valid(entry.Value) {
			return errors.New("settings JSON entries require a non-empty key and valid JSON value")
		}
		_, err := tx.Exec(ctx, `INSERT INTO app_settings(key,value,updated_at) VALUES($1,$2::jsonb,NOW())
			ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, entry.Key, string(entry.Value))
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	a.printf("Seeded %d settings entries.\n", len(entries))
	return nil
}
