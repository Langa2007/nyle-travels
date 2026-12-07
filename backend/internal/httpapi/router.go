package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type API struct {
	db      *pgxpool.Pool
	origins map[string]bool
	limits  *rateLimiter
}

func New(db *pgxpool.Pool, allowed []string) http.Handler {
	a := &API{db: db, origins: map[string]bool{}, limits: newRateLimiter()}
	for _, o := range allowed {
		a.origins[strings.TrimRight(strings.TrimSpace(o), "/")] = true
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDirectory()))))
	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/google", a.googleAuth)
	mux.HandleFunc("POST /api/auth/refresh-token", a.refreshAuthToken)
	mux.HandleFunc("POST /api/auth/forgot-password", a.forgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password/{token}", a.resetPassword)
	mux.HandleFunc("GET /api/auth/verify-email/{token}", a.verifyEmail)
	mux.Handle("POST /api/auth/logout", a.withAuth(http.HandlerFunc(a.logout)))
	mux.Handle("GET /api/auth/me", a.withAuth(http.HandlerFunc(a.getMe)))
	mux.Handle("PATCH /api/auth/update-me", a.withAuth(http.HandlerFunc(a.updateMe)))
	mux.Handle("PATCH /api/auth/update-password", a.withAuth(http.HandlerFunc(a.updatePassword)))
	mux.Handle("DELETE /api/auth/delete-me", a.withAuth(http.HandlerFunc(a.deleteMe)))
	registerCatalogRoutes(mux, a)
	registerCatalogAdminRoutes(mux, a)
	registerBookingRoutes(mux, a)
	registerPaymentRoutes(mux, a)
	registerNewsletterRoutes(mux, a)
	registerReviewAdminRoutes(mux, a)
	mux.HandleFunc("GET /api/settings", a.settings)
	mux.HandleFunc("GET /api/settings/{section}", a.settingSection)
	mux.HandleFunc("POST /api/contact", a.contact)
	mux.HandleFunc("POST /api/contact/{$}", a.contact)
	mux.HandleFunc("POST /api/contacts", a.contact)
	mux.HandleFunc("POST /api/contacts/{$}", a.contact)
	mux.HandleFunc("/", a.notFound)
	return a.logRequests(a.recoverPanics(a.securityHeaders(a.cors(a.rateLimit(mux)))))
}

func uploadDirectory() string {
	if configured := strings.TrimSpace(os.Getenv("UPLOADS_DIR")); configured != "" {
		return configured
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "uploads"
	}
	candidates := []string{
		filepath.Join(workingDirectory, "uploads"),
		filepath.Join(workingDirectory, "..", "uploads"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return candidates[0]
}
func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimRight(r.Header.Get("Origin"), "/")
		allowed := a.origins[origin] || strings.HasSuffix(origin, ".vercel.app")
		if !allowed && origin != "" {
			for configured := range a.origins {
				if strings.HasPrefix(origin, configured+"/") {
					allowed = true
					break
				}
			}
		}
		if origin != "" && allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	status := map[string]any{"status": "OK", "message": "Nyle Travel API is running", "timestamp": time.Now().UTC(), "environment": envValue("NODE_ENV", "development")}
	if a.db == nil {
		status["database"] = "not_configured"
	} else if err := a.db.Ping(r.Context()); err != nil {
		status["database"] = "unavailable"
		write(w, 503, map[string]any{"success": false, "data": status})
		return
	} else {
		status["database"] = "connected"
	}
	write(w, 200, status)
}
func (a *API) requireDB(w http.ResponseWriter) bool {
	if a.db == nil {
		write(w, 503, map[string]any{"success": false, "message": "DATABASE_URL is not configured"})
		return false
	}
	return true
}
func (a *API) list(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	if !a.requireDB(w) {
		return
	}
	out, err := a.queryMaps(r.Context(), query, args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"success": true, "count": len(out), "data": out})
}
func (a *API) one(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	if !a.requireDB(w) {
		return
	}
	out, err := a.queryMaps(r.Context(), query, args...)
	if err != nil {
		fail(w, err)
		return
	}
	if len(out) == 0 {
		write(w, 404, map[string]any{"success": false, "message": "Resource not found"})
		return
	}
	write(w, 200, map[string]any{"success": true, "data": out[0]})
}
func (a *API) tours(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT id,destination_id,name,slug,package_code,duration_days,duration_nights,description,short_description,highlights,included_items,excluded_items,base_price,price_currency,discount_percentage,featured_image,gallery_images,is_featured FROM tour_packages WHERE is_active=true ORDER BY is_featured DESC,created_at DESC`)
}
func (a *API) featuredTours(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT id,destination_id,name,slug,package_code,duration_days,duration_nights,short_description,base_price,price_currency,featured_image,is_featured FROM tour_packages WHERE is_active=true AND is_featured=true ORDER BY created_at DESC`)
}
func (a *API) tour(w http.ResponseWriter, r *http.Request) {
	a.one(w, r, `SELECT t.*,d.name AS destination_name,d.slug AS destination_slug FROM tour_packages t LEFT JOIN destinations d ON d.id=t.destination_id WHERE t.slug=$1 AND t.is_active=true`, r.PathValue("slug"))
}
func (a *API) destinations(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT id,name,slug,country,region,short_description,featured_image,is_featured FROM destinations WHERE is_active=true ORDER BY is_featured DESC,name`)
}
func (a *API) featuredDestinations(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT id,name,slug,country,short_description,featured_image FROM destinations WHERE is_active=true AND is_featured=true ORDER BY name`)
}
func (a *API) destination(w http.ResponseWriter, r *http.Request) {
	a.one(w, r, `SELECT * FROM destinations WHERE slug=$1 AND is_active=true`, r.PathValue("slug"))
}
func (a *API) hotels(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT h.id,h.destination_id,h.name,h.slug,h.hotel_type,h.star_rating,h.short_description,h.address,h.amenities,h.featured_image,h.price_per_night,h.price_currency,d.name AS destination_name FROM hotels h LEFT JOIN destinations d ON d.id=h.destination_id WHERE h.is_active=true ORDER BY h.star_rating DESC NULLS LAST,h.name`)
}
func (a *API) featuredHotels(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, `SELECT id,name,slug,hotel_type,star_rating,short_description,featured_image,price_per_night,price_currency FROM hotels WHERE is_active=true AND star_rating>=4 ORDER BY star_rating DESC LIMIT 12`)
}
func (a *API) hotel(w http.ResponseWriter, r *http.Request) {
	a.one(w, r, `SELECT h.*,d.name AS destination_name FROM hotels h LEFT JOIN destinations d ON d.id=h.destination_id WHERE h.slug=$1 AND h.is_active=true`, r.PathValue("slug"))
}
func (a *API) settings(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	rows, err := a.queryMaps(r.Context(), `SELECT key,value FROM app_settings ORDER BY key`)
	if err != nil {
		fail(w, err)
		return
	}
	settings := make(map[string]any, len(rows))
	for _, row := range rows {
		settings[row["key"].(string)] = row["value"]
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": settings})
}
func (a *API) settingSection(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	section := r.PathValue("section")
	key := map[string]string{
		"safaris": "featured_safaris", "video": "showcase_video_section",
		"blog": "blog_posts_sections", "offers": "exclusive_offers_sections",
		"stays": "luxury_stays_sections", "destinations": "destinations_sections",
		"partners": "partners_section", "testimonials": "testimonials_section",
		"benefits": "why_choose_us_section", "hero": "hero_sections",
	}[section]
	if key == "" {
		if strings.HasSuffix(section, "_sections") {
			key = section
		} else {
			key = section + "_sections"
		}
	}
	var value any
	err := a.db.QueryRow(r.Context(), `SELECT value FROM app_settings WHERE key=$1`, key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusOK, map[string]any{"status": "success", "data": nil})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": value})
}

type contactInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Interest string `json:"interest"`
	Message  string `json:"message"`
	Website  string `json:"website"`
}

var emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
var phoneRE = regexp.MustCompile(`^[+()\-\s0-9.]*$`)

func (a *API) contact(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in contactInput
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Website != "" {
		write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"contact": nil}})
		return
	}
	in.Name = cleanContactText(in.Name)
	in.Email = strings.ToLower(cleanContactText(in.Email))
	in.Phone = cleanContactText(in.Phone)
	in.Interest = cleanContactText(in.Interest)
	in.Message = cleanContactText(in.Message)
	if len([]rune(in.Name)) < 2 || len([]rune(in.Name)) > 120 || !emailRE.MatchString(in.Email) ||
		len(in.Email) > 255 || len([]rune(in.Phone)) > 50 ||
		(in.Phone != "" && !phoneRE.MatchString(in.Phone)) || len([]rune(in.Interest)) < 2 ||
		len([]rune(in.Interest)) > 255 || len([]rune(in.Message)) < 10 || len([]rune(in.Message)) > 5000 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide valid contact details and a message of at least 10 characters"})
		return
	}
	contact, err := a.queryOneMap(r.Context(), `INSERT INTO contacts(name,email,phone,interest,message)
		VALUES($1,$2,NULLIF($3,''),$4,$5) RETURNING *`, in.Name, in.Email, in.Phone, in.Interest, in.Message)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"contact": contact}})
}

func cleanContactText(value string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r <= 0x08 || r == 0x0b || r == 0x0c || (r >= 0x0e && r <= 0x1f) || r == 0x7f {
			return -1
		}
		return r
	}, value)
	return strings.TrimSpace(cleaned)
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status == http.StatusNoContent || v == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}
func decodeBody(w http.ResponseWriter, r *http.Request, destination any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 50<<20)).Decode(destination); err != nil {
		write(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Invalid JSON body"})
		return false
	}
	return true
}
func fail(w http.ResponseWriter, err error) {
	log.Printf("API error: %v", err)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, 404, map[string]any{"success": false, "message": "Not found"})
		return
	}
	write(w, 500, map[string]any{"success": false, "message": "An internal server error occurred"})
}
