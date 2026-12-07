package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func registerCatalogRoutes(mux *http.ServeMux, a *API) {
	mux.HandleFunc("GET /api/tours", a.listTours)
	mux.HandleFunc("GET /api/tours/featured", a.listFeaturedTours)
	mux.HandleFunc("GET /api/tours/{slug}", a.getTour)

	mux.HandleFunc("GET /api/destinations", a.listDestinations)
	mux.HandleFunc("GET /api/destinations/popular", a.popularDestinations)
	mux.HandleFunc("GET /api/destinations/featured", a.listFeaturedDestinations)
	mux.HandleFunc("GET /api/destinations/search", a.searchDestinations)
	mux.HandleFunc("GET /api/destinations/{slug}", a.getDestination)

	mux.HandleFunc("GET /api/hotels", a.listHotels)
	mux.HandleFunc("GET /api/hotels/featured", a.listFeaturedHotels)
	mux.HandleFunc("GET /api/hotels/luxury", a.listLuxuryHotels)
	mux.HandleFunc("GET /api/hotels/search", a.searchHotels)
	mux.HandleFunc("GET /api/hotels/nearby", a.nearbyHotels)
	mux.HandleFunc("GET /api/hotels/price-range", a.hotelsByPriceRange)
	mux.HandleFunc("GET /api/hotels/{first}/{second}", a.hotelNestedRoute)
	mux.HandleFunc("GET /api/hotels/{slug}", a.getHotel)
}

func (a *API) hotelNestedRoute(w http.ResponseWriter, r *http.Request) {
	first, second := r.PathValue("first"), r.PathValue("second")
	switch {
	case first == "destination":
		r.SetPathValue("destinationId", second)
		a.hotelsByDestination(w, r)
	case second == "availability":
		r.SetPathValue("hotelId", first)
		a.hotelAvailability(w, r)
	case second == "stats":
		r.SetPathValue("hotelId", first)
		a.hotelStats(w, r)
	default:
		a.notFound(w, r)
	}
}

func (a *API) queryMaps(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rows, err := a.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns := rows.FieldDescriptions()
	items := make([]map[string]any, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, err
		}
		item := make(map[string]any, len(columns))
		for i, column := range columns {
			value := values[i]
			if raw, ok := value.([]byte); ok && (column.DataTypeOID == 114 || column.DataTypeOID == 3802) {
				value = json.RawMessage(raw)
			}
			item[string(column.Name)] = value
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (a *API) queryOneMap(ctx context.Context, query string, args ...any) (map[string]any, error) {
	items, err := a.queryMaps(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	return items[0], nil
}

func pageParam(r *http.Request, key string, fallback, maximum int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || value < 1 {
		return fallback
	}
	if value > maximum {
		return maximum
	}
	return value
}

func offsetParam(r *http.Request, key string, maximum int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || value < 0 {
		return 0
	}
	if value > maximum {
		return maximum
	}
	return value
}

func (a *API) listTours(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	q := r.URL.Query()
	where := []string{"tp.is_active=TRUE"}
	args := make([]any, 0, 9)
	add := func(column, operator, value string) {
		if value == "" {
			return
		}
		args = append(args, value)
		where = append(where, fmt.Sprintf("%s %s $%d", column, operator, len(args)))
	}
	destination := q.Get("destination")
	if destination == "" {
		destination = q.Get("destination_id")
	}
	difficulty := q.Get("difficulty")
	if difficulty == "" {
		difficulty = q.Get("difficulty_level")
	}
	add("tp.type", "=", q.Get("type"))
	add("tp.destination_id", "=", destination)
	add("tp.difficulty_level", "=", difficulty)
	add("tp.base_price", ">=", q.Get("minPrice"))
	add("tp.base_price", "<=", q.Get("maxPrice"))
	add("tp.duration_days", ">=", q.Get("minDuration"))
	add("tp.duration_days", "<=", q.Get("maxDuration"))
	if q.Has("isFeatured") || q.Has("is_featured") {
		featuredValue := q.Get("isFeatured")
		if q.Has("is_featured") {
			featuredValue = q.Get("is_featured")
		}
		args = append(args, featuredValue == "true")
		where = append(where, fmt.Sprintf("tp.is_featured=$%d", len(args)))
	}
	if search := strings.TrimSpace(q.Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(tp.name ILIKE $%d OR tp.short_description ILIKE $%d OR tp.description ILIKE $%d)", len(args), len(args), len(args)))
	}
	whereSQL := strings.Join(where, " AND ")
	page, limit := pageParam(r, "page", 1, 100000), pageParam(r, "limit", 12, 100)
	sortColumns := map[string]string{
		"created_at": "tp.created_at", "name": "tp.name", "base_price": "tp.base_price",
		"duration_days": "tp.duration_days", "views_count": "tp.views_count",
	}
	sortValue := q.Get("sort")
	sortKey := strings.TrimPrefix(sortValue, "-")
	sortBy := sortColumns[sortKey]
	if sortBy == "" {
		sortBy = sortColumns["created_at"]
	}
	order := "DESC"
	if sortValue != "" && !strings.HasPrefix(sortValue, "-") {
		order = "ASC"
	}
	if explicitOrder := strings.ToUpper(q.Get("order")); explicitOrder == "ASC" || explicitOrder == "DESC" {
		order = explicitOrder
	}
	var total int
	if err := a.db.QueryRow(r.Context(), "SELECT COUNT(*) FROM tour_packages tp WHERE "+whereSQL, args...).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	offset := (page - 1) * limit
	listArgs := append(append([]any{}, args...), limit, offset)
	tours, err := a.queryMaps(r.Context(), `SELECT tp.*, d.name AS destination_name,
		d.country AS destination_country,d.latitude,d.longitude,
		COALESCE(AVG(rv.rating),0) AS average_rating,COUNT(DISTINCT rv.id)::int AS review_count
		FROM tour_packages tp
		LEFT JOIN destinations d ON d.id=tp.destination_id
		LEFT JOIN reviews rv ON rv.tour_package_id=tp.id AND rv.status='approved'
		WHERE `+whereSQL+` GROUP BY tp.id,d.id ORDER BY `+sortBy+` `+order+
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2), listArgs...)
	if err != nil {
		fail(w, err)
		return
	}
	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}
	write(w, http.StatusOK, map[string]any{
		"status": "success",
		"data":   map[string]any{"tours": tours, "total": total, "page": page, "totalPages": totalPages},
	})
}

func (a *API) listFeaturedTours(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	tours, err := a.queryMaps(r.Context(), `SELECT tp.*, d.name AS destination_name,
		COALESCE(AVG(rv.rating),0) AS average_rating,COUNT(DISTINCT rv.id)::int AS review_count
		FROM tour_packages tp
		LEFT JOIN destinations d ON d.id=tp.destination_id
		LEFT JOIN reviews rv ON rv.tour_package_id=tp.id AND rv.status='approved'
		WHERE tp.is_active=TRUE AND tp.is_featured=TRUE
		GROUP BY tp.id,d.id ORDER BY tp.created_at DESC LIMIT 6`)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": tours})
}

func (a *API) getTour(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	tour, err := a.queryOneMap(r.Context(), `SELECT tp.*,d.name AS destination_name,
		d.country AS destination_country,d.latitude,d.longitude,d.best_time_to_visit,
		d.how_to_get_there,d.visa_requirements,d.health_safety,d.currency AS destination_currency,d.languages,
		COALESCE(AVG(rv.rating),0) AS average_rating,COUNT(DISTINCT rv.id)::int AS review_count
		FROM tour_packages tp LEFT JOIN destinations d ON d.id=tp.destination_id
		LEFT JOIN reviews rv ON rv.tour_package_id=tp.id AND rv.status='approved'
		WHERE tp.slug=$1 AND tp.is_active=TRUE GROUP BY tp.id,d.id`, r.PathValue("slug"))
	if err != nil {
		fail(w, err)
		return
	}
	if tour == nil {
		write(w, http.StatusNotFound, map[string]any{"status": "error", "message": "Tour package not found"})
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE tour_packages SET views_count=views_count+1 WHERE id=$1`, tour["id"]); err != nil {
		fail(w, err)
		return
	}
	itinerary, err := a.queryMaps(r.Context(), `SELECT * FROM tour_itineraries WHERE tour_package_id=$1 ORDER BY day_number`, tour["id"])
	if err != nil {
		fail(w, err)
		return
	}
	availability, err := a.queryMaps(r.Context(), `SELECT * FROM tour_availability
		WHERE tour_package_id=$1 AND available_slots>0
		ORDER BY start_date`, tour["id"])
	if err != nil {
		fail(w, err)
		return
	}
	var destinationID any
	destinationID = tour["destination_id"]
	similar := make([]map[string]any, 0)
	if destinationID != nil {
		similar, err = a.queryMaps(r.Context(), `SELECT tp.*,d.name AS destination_name,
			COALESCE(AVG(rv.rating),0) AS average_rating,COUNT(DISTINCT rv.id)::int AS review_count
			FROM tour_packages tp LEFT JOIN destinations d ON d.id=tp.destination_id
			LEFT JOIN reviews rv ON rv.tour_package_id=tp.id AND rv.status='approved'
			WHERE tp.destination_id=$1 AND tp.id<>$2 AND tp.is_active=TRUE AND tp.type=$3
			GROUP BY tp.id,d.id ORDER BY tp.is_featured DESC,tp.views_count DESC LIMIT 3`,
			destinationID, tour["id"], tour["type"])
		if err != nil {
			fail(w, err)
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"tour": tour, "itinerary": itinerary, "availability": availability, "similarTours": similar,
	}})
}

func (a *API) listDestinations(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	q := r.URL.Query()
	where := []string{"d.is_active=TRUE"}
	args := make([]any, 0, 4)
	if country := q.Get("country"); country != "" {
		args = append(args, country)
		where = append(where, fmt.Sprintf("d.country=$%d", len(args)))
	}
	args = append(args, q.Get("featured") == "true")
	where = append(where, fmt.Sprintf("d.is_featured=$%d", len(args)))
	if search := strings.TrimSpace(q.Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(d.name ILIKE $%d OR d.description ILIKE $%d)", len(args), len(args)))
	}
	limit, offset := pageParam(r, "limit", 50, 100), offsetParam(r, "offset", 100000)
	args = append(args, limit, offset)
	destinations, err := a.queryMaps(r.Context(), `SELECT d.*,COUNT(DISTINCT tp.id)::int AS tour_count
		FROM destinations d LEFT JOIN tour_packages tp ON d.id=tp.destination_id AND tp.is_active=TRUE
		WHERE `+strings.Join(where, " AND ")+` GROUP BY d.id ORDER BY d.is_featured DESC,d.name ASC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(destinations), "data": map[string]any{"destinations": destinations}})
}

func (a *API) popularDestinations(w http.ResponseWriter, r *http.Request) {
	a.destinationCollection(w, r, `SELECT d.*,COUNT(DISTINCT b.id)::int AS booking_count,
		COUNT(DISTINCT tp.id)::int AS tour_count FROM destinations d
		LEFT JOIN tour_packages tp ON tp.destination_id=d.id
		LEFT JOIN bookings b ON b.tour_package_id=tp.id
		WHERE d.is_active=TRUE GROUP BY d.id
		ORDER BY booking_count DESC,d.views_count DESC LIMIT $1`, pageParam(r, "limit", 6, 100))
}

func (a *API) listFeaturedDestinations(w http.ResponseWriter, r *http.Request) {
	a.destinationCollection(w, r, `SELECT d.*,COUNT(DISTINCT tp.id)::int AS tour_count
		FROM destinations d LEFT JOIN tour_packages tp ON d.id=tp.destination_id AND tp.is_active=TRUE
		WHERE d.is_featured=TRUE AND d.is_active=TRUE GROUP BY d.id ORDER BY d.name LIMIT $1`,
		pageParam(r, "limit", 4, 100))
}

func (a *API) searchDestinations(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide a search query"})
		return
	}
	a.destinationCollection(w, r, `SELECT * FROM destinations
		WHERE is_active=TRUE AND (name ILIKE $1 OR COALESCE(description,'') ILIKE $1)
		ORDER BY is_featured DESC,name LIMIT $2`, "%"+query+"%", 10)
}

func (a *API) destinationCollection(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	if !a.requireDB(w) {
		return
	}
	items, err := a.queryMaps(r.Context(), query, args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(items), "data": map[string]any{"destinations": items}})
}

func (a *API) getDestination(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	destination, err := a.queryOneMap(r.Context(), `SELECT d.*,COUNT(DISTINCT tp.id)::int AS tour_count
		FROM destinations d LEFT JOIN tour_packages tp ON d.id=tp.destination_id AND tp.is_active=TRUE
		WHERE d.slug=$1 AND d.is_active=TRUE GROUP BY d.id`, r.PathValue("slug"))
	if err != nil {
		fail(w, err)
		return
	}
	if destination == nil {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No destination found with that slug"})
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE destinations SET views_count=views_count+1 WHERE id=$1`, destination["id"]); err != nil {
		fail(w, err)
		return
	}
	tours, err := a.queryMaps(r.Context(), `SELECT id,name,slug,duration_days,base_price,featured_image,difficulty_level
		FROM tour_packages WHERE destination_id=$1 AND is_active=TRUE ORDER BY is_featured DESC,views_count DESC`,
		destination["id"])
	if err != nil {
		fail(w, err)
		return
	}
	destination["tours"] = tours
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"destination": destination}})
}

func (a *API) listHotels(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	q := r.URL.Query()
	where := []string{"h.is_active=TRUE"}
	args := make([]any, 0, 8)
	add := func(column, operator, value string) {
		if value == "" {
			return
		}
		args = append(args, value)
		where = append(where, fmt.Sprintf("%s %s $%d", column, operator, len(args)))
	}
	add("h.destination_id", "=", q.Get("destination"))
	add("h.hotel_type", "=", q.Get("type"))
	add("h.price_per_night", ">=", q.Get("minPrice"))
	add("h.price_per_night", "<=", q.Get("maxPrice"))
	add("h.star_rating", ">=", q.Get("minRating"))
	if amenities := strings.TrimSpace(q.Get("amenities")); amenities != "" {
		for _, amenity := range strings.Split(amenities, ",") {
			if amenity = strings.TrimSpace(amenity); amenity != "" {
				args = append(args, amenity)
				where = append(where, fmt.Sprintf("$%d=ANY(h.amenities)", len(args)))
			}
		}
	}
	if search := strings.TrimSpace(q.Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(h.name ILIKE $%d OR COALESCE(h.description,'') ILIKE $%d OR COALESCE(h.short_description,'') ILIKE $%d)", len(args), len(args), len(args)))
	}
	whereSQL := strings.Join(where, " AND ")
	sortColumns := map[string]string{"created_at": "h.created_at", "name": "h.name", "price_per_night": "h.price_per_night", "star_rating": "h.star_rating"}
	sortBy := sortColumns[q.Get("sortBy")]
	if sortBy == "" {
		sortBy = sortColumns["created_at"]
	}
	order := "DESC"
	if strings.EqualFold(q.Get("sortOrder"), "ASC") {
		order = "ASC"
	}
	var total int
	if err := a.db.QueryRow(r.Context(), "SELECT COUNT(*) FROM hotels h WHERE "+whereSQL, args...).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	limit, offset := pageParam(r, "limit", 20, 100), offsetParam(r, "offset", 100000)
	listArgs := append(append([]any{}, args...), limit, offset)
	hotels, err := a.queryMaps(r.Context(), `SELECT h.*,d.name AS destination_name,d.country AS destination_country,
		d.slug AS destination_slug,COALESCE(AVG(rv.rating),0) AS average_rating,
		COUNT(DISTINCT rv.id)::int AS review_count
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
		LEFT JOIN reviews rv ON rv.hotel_id=h.id AND rv.status='approved'
		WHERE `+whereSQL+` GROUP BY h.id,d.id ORDER BY `+sortBy+` `+order+
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2), listArgs...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(hotels), "data": map[string]any{
		"hotels": hotels, "total": total, "page": offset/limit + 1,
		"totalPages": int(math.Ceil(float64(total) / float64(limit))),
	}})
}

func (a *API) hotelCollection(w http.ResponseWriter, r *http.Request, query string, args ...any) {
	if !a.requireDB(w) {
		return
	}
	hotels, err := a.queryMaps(r.Context(), query, args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(hotels), "data": map[string]any{"hotels": hotels}})
}

func (a *API) listFeaturedHotels(w http.ResponseWriter, r *http.Request) {
	a.hotelCollection(w, r, `SELECT h.*,d.name AS destination_name,
		COALESCE(AVG(rv.rating),0) AS average_rating,COUNT(DISTINCT rv.id)::int AS review_count
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
		LEFT JOIN reviews rv ON rv.hotel_id=h.id AND rv.status='approved'
		WHERE h.is_active=TRUE AND h.star_rating>=4
		GROUP BY h.id,d.id ORDER BY h.star_rating DESC,h.views_count DESC LIMIT $1`, pageParam(r, "limit", 6, 100))
}

func (a *API) listLuxuryHotels(w http.ResponseWriter, r *http.Request) {
	a.hotelCollection(w, r, `SELECT h.*,d.name AS destination_name FROM hotels h
		LEFT JOIN destinations d ON h.destination_id=d.id
		WHERE h.is_active=TRUE AND h.star_rating=5 ORDER BY h.price_per_night DESC LIMIT $1`,
		pageParam(r, "limit", 10, 100))
}

func (a *API) searchHotels(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide a search query"})
		return
	}
	a.hotelCollection(w, r, `SELECT h.*,d.name AS destination_name,
		ts_rank(to_tsvector('english',h.name||' '||COALESCE(h.description,'')),plainto_tsquery('english',$1)) AS rank
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
		WHERE h.is_active=TRUE AND to_tsvector('english',h.name||' '||COALESCE(h.description,'')) @@ plainto_tsquery('english',$1)
		ORDER BY rank DESC,h.star_rating DESC LIMIT $2`, query, 20)
}

func (a *API) nearbyHotels(w http.ResponseWriter, r *http.Request) {
	latitude, err := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
	if err != nil || latitude < -90 || latitude > 90 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide valid latitude and longitude"})
		return
	}
	longitude, err := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
	if err != nil || longitude < -180 || longitude > 180 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide valid latitude and longitude"})
		return
	}
	radius, _ := strconv.ParseFloat(r.URL.Query().Get("radius"), 64)
	if radius <= 0 {
		radius = 10
	}
	a.hotelCollection(w, r, `WITH nearby AS (
		SELECT h.*,d.name AS destination_name,
		6371*acos(LEAST(1,GREATEST(-1,cos(radians($1))*cos(radians(h.latitude))*
		cos(radians(h.longitude)-radians($2))+sin(radians($1))*sin(radians(h.latitude))))) AS distance
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
		WHERE h.is_active=TRUE AND h.latitude IS NOT NULL AND h.longitude IS NOT NULL)
		SELECT * FROM nearby WHERE distance<=$3 ORDER BY distance LIMIT $4`,
		latitude, longitude, radius, pageParam(r, "limit", 10, 100))
}

func (a *API) hotelsByPriceRange(w http.ResponseWriter, r *http.Request) {
	minPrice, minErr := strconv.ParseFloat(r.URL.Query().Get("minPrice"), 64)
	maxPrice, maxErr := strconv.ParseFloat(r.URL.Query().Get("maxPrice"), 64)
	if minErr != nil || maxErr != nil || minPrice < 0 || maxPrice < minPrice {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide valid minPrice and maxPrice"})
		return
	}
	a.hotelCollection(w, r, `SELECT h.*,d.name AS destination_name FROM hotels h
		LEFT JOIN destinations d ON h.destination_id=d.id WHERE h.is_active=TRUE
		AND h.price_per_night BETWEEN $1 AND $2 ORDER BY h.price_per_night ASC LIMIT $3`,
		minPrice, maxPrice, pageParam(r, "limit", 50, 100))
}

func (a *API) hotelsByDestination(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	destination, err := a.queryOneMap(r.Context(), `SELECT id FROM destinations WHERE id=$1 AND is_active=TRUE`,
		r.PathValue("destinationId"))
	if err != nil {
		fail(w, err)
		return
	}
	if destination == nil {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "Destination not found"})
		return
	}
	q := r.URL.Query()
	args := []any{r.PathValue("destinationId")}
	where := []string{"h.is_active=TRUE", "h.destination_id=$1"}
	for _, filter := range []struct{ key, column, operator string }{
		{"type", "h.hotel_type", "="}, {"minPrice", "h.price_per_night", ">="},
		{"maxPrice", "h.price_per_night", "<="}, {"minRating", "h.star_rating", ">="},
	} {
		if value := q.Get(filter.key); value != "" {
			args = append(args, value)
			where = append(where, fmt.Sprintf("%s %s $%d", filter.column, filter.operator, len(args)))
		}
	}
	limit, offset := pageParam(r, "limit", 20, 100), offsetParam(r, "offset", 100000)
	args = append(args, limit, offset)
	hotels, err := a.queryMaps(r.Context(), `SELECT h.*,d.name AS destination_name
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id WHERE `+
		strings.Join(where, " AND ")+fmt.Sprintf(" ORDER BY h.created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(hotels), "data": map[string]any{"hotels": hotels}})
}

func (a *API) getHotel(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	hotel, err := a.queryOneMap(r.Context(), `SELECT h.*,d.name AS destination_name,
		d.country AS destination_country,d.slug AS destination_slug,d.latitude AS dest_lat,
		d.longitude AS dest_lng,COALESCE(AVG(rv.rating),0) AS average_rating,
		COUNT(DISTINCT rv.id)::int AS review_count,
		COALESCE(jsonb_agg(DISTINCT jsonb_build_object('id',rv.id,'rating',rv.rating,
		'title',rv.title,'review_text',rv.review_text,'user_name',u.first_name||' '||u.last_name,
		'created_at',rv.created_at)) FILTER (WHERE rv.id IS NOT NULL),'[]'::jsonb) AS recent_reviews
		FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
		LEFT JOIN reviews rv ON rv.hotel_id=h.id AND rv.status='approved'
		LEFT JOIN users u ON rv.user_id=u.id
		WHERE h.slug=$1 AND h.is_active=TRUE GROUP BY h.id,d.id`, r.PathValue("slug"))
	if err != nil {
		fail(w, err)
		return
	}
	if hotel == nil {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No hotel found with that slug"})
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE hotels SET views_count=views_count+1 WHERE id=$1`, hotel["id"]); err != nil {
		fail(w, err)
		return
	}
	nearby := make([]map[string]any, 0)
	if hotel["latitude"] != nil && hotel["longitude"] != nil {
		nearby, err = a.queryMaps(r.Context(), `WITH nearby AS (
			SELECT h.*,d.name AS destination_name,6371*acos(LEAST(1,GREATEST(-1,
			cos(radians($1))*cos(radians(h.latitude))*cos(radians(h.longitude)-radians($2))+
			sin(radians($1))*sin(radians(h.latitude))))) AS distance
			FROM hotels h LEFT JOIN destinations d ON h.destination_id=d.id
			WHERE h.is_active=TRUE AND h.latitude IS NOT NULL AND h.longitude IS NOT NULL)
			SELECT * FROM nearby WHERE distance<=10 AND id<>$3 ORDER BY distance LIMIT 5`,
			hotel["latitude"], hotel["longitude"], hotel["id"])
		if err != nil {
			fail(w, err)
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"hotel": hotel, "nearby": nearby}})
}

func (a *API) hotelAvailability(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	hotelID := r.PathValue("hotelId")
	hotel, err := a.queryOneMap(r.Context(), `SELECT id FROM hotels WHERE id=$1`, hotelID)
	if err != nil {
		fail(w, err)
		return
	}
	if hotel == nil {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "Hotel not found"})
		return
	}
	var roomType any
	if value := r.URL.Query().Get("room_type"); value != "" {
		roomType = value
	}
	availability, err := a.queryOneMap(r.Context(), `SELECT h.*,
		COALESCE(jsonb_agg(DISTINCT jsonb_build_object('type',rt->>'type','name',rt->>'name',
		'price',rt->>'price','available',rt->>'available')) FILTER (WHERE rt IS NOT NULL),'[]'::jsonb) AS available_rooms
		FROM hotels h LEFT JOIN LATERAL jsonb_array_elements(COALESCE(h.room_types,'[]'::jsonb)) rt ON TRUE
		WHERE h.id=$1 AND (rt IS NULL OR (COALESCE((rt->>'available')::boolean,FALSE)
		AND ($2::text IS NULL OR rt->>'type'=$2))) GROUP BY h.id`, hotelID, roomType)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": availability})
}

func (a *API) hotelStats(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	stats, err := a.queryOneMap(r.Context(), `SELECT COUNT(*)::int AS total_hotels,
		COUNT(*) FILTER (WHERE star_rating=5)::int AS five_star_count,
		COUNT(*) FILTER (WHERE star_rating=4)::int AS four_star_count,
		COUNT(*) FILTER (WHERE star_rating=3)::int AS three_star_count,
		COUNT(*) FILTER (WHERE star_rating=2)::int AS two_star_count,
		COUNT(*) FILTER (WHERE star_rating=1)::int AS one_star_count,
		COALESCE(AVG(price_per_night),0) AS average_price,MIN(price_per_night) AS min_price,
		MAX(price_per_night) AS max_price,COALESCE(SUM(views_count),0)::bigint AS total_views
		FROM hotels WHERE id=$1`, r.PathValue("hotelId"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"stats": stats}})
}
