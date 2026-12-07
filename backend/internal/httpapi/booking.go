package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	bookingUUIDRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	bookingIntRE  = regexp.MustCompile(`^[\t\n\r ]*[+-]?[0-9]+`)
)

type bookingInput struct {
	TourPackageID            string          `json:"tour_package_id"`
	StartDate                string          `json:"start_date"`
	Guests                   int             `json:"guests"`
	NumberOfChildren         *int            `json:"number_of_children"`
	ChildrenAges             []int           `json:"children_ages"`
	DiscountAmount           *float64        `json:"discount_amount"`
	SpecialRequests          *string         `json:"special_requests"`
	DietaryRequirements      *string         `json:"dietary_requirements"`
	MedicalConditions        *string         `json:"medical_conditions"`
	EmergencyContactName     string          `json:"emergency_contact_name"`
	EmergencyContactPhone    string          `json:"emergency_contact_phone"`
	EmergencyContactRelation *string         `json:"emergency_contact_relation"`
	PaymentMethod            *string         `json:"payment_method"`
	Participants             []bookingPerson `json:"participants"`
}

type bookingPerson struct {
	FullName            string  `json:"full_name"`
	PassportNumber      *string `json:"passport_number"`
	Nationality         *string `json:"nationality"`
	DateOfBirth         *string `json:"date_of_birth"`
	SpecialRequirements *string `json:"special_requirements"`
}

type paymentInput struct {
	Amount          *float64        `json:"amount"`
	Currency        *string         `json:"currency"`
	PaymentMethod   *string         `json:"payment_method"`
	PaymentProvider *string         `json:"payment_provider"`
	TransactionID   *string         `json:"transaction_id"`
	Metadata        json.RawMessage `json:"metadata"`
}

// registerBookingRoutes adds the authenticated booking API endpoints.
func registerBookingRoutes(mux *http.ServeMux, a *API) {
	mux.Handle("POST /api/bookings", a.withAuth(http.HandlerFunc(a.createBooking)))
	mux.Handle("GET /api/bookings", a.withAuth(http.HandlerFunc(a.getMyBookings)))
	mux.Handle("GET /api/bookings/upcoming", a.withAuth(http.HandlerFunc(a.getUpcomingBookings)))
	mux.Handle("GET /api/bookings/stats", a.withAuth(http.HandlerFunc(a.getBookingStats)))
	mux.Handle("GET /api/bookings/number/{number}", a.withAuth(http.HandlerFunc(a.getBookingByNumber)))
	mux.Handle("GET /api/bookings/{id}", a.withAuth(http.HandlerFunc(a.getBooking)))
	mux.Handle("PATCH /api/bookings/{id}/cancel", a.withAuth(http.HandlerFunc(a.cancelBooking)))
	mux.Handle("POST /api/bookings/{id}/payments", a.withAuth(http.HandlerFunc(a.addPayment)))
}

func (a *API) createBooking(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var in bookingInput
	if !decodeBody(w, r, &in) {
		return
	}
	startDate, validDate := parseBookingDate(in.StartDate)
	if !bookingUUIDRE.MatchString(in.TourPackageID) || !validDate || in.Guests < 1 ||
		in.EmergencyContactName == "" || in.EmergencyContactPhone == "" {
		bookingError(w, http.StatusBadRequest, "Please provide valid booking details")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback(ctx)

	var currency *string
	var duration int
	var basePrice float64
	var tourName string
	err = tx.QueryRow(ctx, `SELECT name,duration_days,base_price,price_currency
		FROM tour_packages WHERE id=$1 AND is_active=TRUE`, in.TourPackageID).
		Scan(&tourName, &duration, &basePrice, &currency)
	if errors.Is(err, pgx.ErrNoRows) {
		bookingError(w, http.StatusNotFound, "Tour package not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}

	var availabilityID string
	err = tx.QueryRow(ctx, `SELECT id FROM tour_availability
		WHERE tour_package_id=$1 AND $2::date BETWEEN start_date AND end_date
		  AND is_available=TRUE AND available_slots >= $3
		ORDER BY start_date LIMIT 1 FOR UPDATE`, in.TourPackageID, startDate, in.Guests).
		Scan(&availabilityID)
	if errors.Is(err, pgx.ErrNoRows) {
		bookingError(w, http.StatusBadRequest, "No availability for selected date")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}

	endDate := startDate.AddDate(0, 0, duration-1)
	subtotal := basePrice * float64(in.Guests)
	tax := subtotal * 0.16
	total := subtotal + tax
	bookingNumber, err := makeBookingNumber("NYL")
	if err != nil {
		fail(w, err)
		return
	}
	var bookingJSON []byte
	err = tx.QueryRow(ctx, `INSERT INTO bookings (
			booking_number, user_id, tour_package_id, start_date, end_date,
			number_of_adults, number_of_children, children_ages,
			special_requests, dietary_requirements, medical_conditions,
			emergency_contact_name, emergency_contact_phone, emergency_contact_relation,
			subtotal_amount, tax_amount, discount_amount, total_amount,
			currency, payment_method, booking_status
		) VALUES ($1,$2,$3,$4::date,$5::date,$6,$7,$8,$9,$10,$11,$12,$13,$14,
		          $15,$16,$17,$18,$19,$20,'pending')
		RETURNING to_jsonb(bookings)`,
		bookingNumber, user.ID, in.TourPackageID, startDate, endDate, in.Guests, in.NumberOfChildren,
		in.ChildrenAges, optionalText(in.SpecialRequests), optionalText(in.DietaryRequirements),
		optionalText(in.MedicalConditions), in.EmergencyContactName, in.EmergencyContactPhone,
		optionalText(in.EmergencyContactRelation), subtotal, tax, optionalFloat(in.DiscountAmount),
		total, optionalText(currency), optionalText(in.PaymentMethod)).
		Scan(&bookingJSON)
	if err != nil {
		fail(w, err)
		return
	}

	for _, participant := range in.Participants {
		_, err = tx.Exec(ctx, `INSERT INTO booking_participants (
				booking_id, full_name, passport_number, nationality, date_of_birth, special_requirements
			) SELECT id,$2,$3,$4,$5::date,$6 FROM bookings WHERE booking_number=$1`,
			bookingNumber, participant.FullName, participant.PassportNumber, participant.Nationality,
			participant.DateOfBirth, participant.SpecialRequirements)
		if err != nil {
			fail(w, err)
			return
		}
	}
	_, err = tx.Exec(ctx, `UPDATE tour_availability
		SET available_slots=available_slots-$1, updated_at=CURRENT_TIMESTAMP
		WHERE id=$2`, in.Guests, availabilityID)
	if err != nil {
		fail(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		fail(w, err)
		return
	}

	var booking map[string]any
	if err := json.Unmarshal(bookingJSON, &booking); err != nil {
		fail(w, err)
		return
	}
	currencyCode := "KES"
	if currency != nil && *currency != "" {
		currencyCode = *currency
	}
	if err := a.deliverEmail(r.Context(), &user.ID, user.Email, "Booking Confirmation - Nyle Travel",
		"booking-confirmation", emailTemplateData{
			Name:          strings.TrimSpace(user.FirstName + " " + user.LastName),
			TourName:      tourName,
			BookingNumber: bookingNumber,
			StartDate:     startDate.Format("Jan 2, 2006"),
			Duration:      duration,
			Guests:        in.Guests,
			TotalAmount:   fmt.Sprintf("%.2f", total),
			Currency:      currencyCode,
			DashboardURL:  strings.TrimRight(envValue("FRONTEND_URL", ""), "/") + "/dashboard/bookings/" + fmt.Sprint(booking["id"]),
		}); err != nil {
		log.Printf("booking confirmation email delivery failed for booking %s: %v", bookingNumber, err)
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"booking": booking}})
}

func (a *API) getMyBookings(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	limit := parseBookingQueryInt(r.URL.Query().Get("limit"), 20)
	offset := parseBookingQueryInt(r.URL.Query().Get("offset"), 0)
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || offset < 0 {
		bookingError(w, http.StatusBadRequest, "Invalid pagination values")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	rows, err := a.queryMaps(r.Context(), `SELECT to_jsonb(b) || jsonb_build_object(
			'tour_name',tp.name,'tour_slug',tp.slug,'tour_image',tp.featured_image,
			'destination_name',d.name)
		FROM bookings b JOIN tour_packages tp ON b.tour_package_id=tp.id
		LEFT JOIN destinations d ON tp.destination_id=d.id
		WHERE b.user_id=$1 ORDER BY b.created_at DESC LIMIT $2 OFFSET $3`, user.ID, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	bookings, err := decodeBookingMaps(rows)
	if err != nil {
		fail(w, err)
		return
	}
	var total int
	if err := a.db.QueryRow(ctx, `SELECT COUNT(*) FROM bookings WHERE user_id=$1`, user.ID).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	result := map[string]any{
		"bookings":   bookings,
		"total":      total,
		"page":       offset/limit + 1,
		"totalPages": int(math.Ceil(float64(total) / float64(limit))),
	}
	write(w, http.StatusOK, map[string]any{
		"status": "success", "results": len(bookings), "data": result,
	})
}

func (a *API) getBooking(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	booking, err := a.findBooking(r.Context(), `WHERE b.id=$1`, r.PathValue("id"))
	if errors.Is(err, errBookingNotFound) {
		bookingError(w, http.StatusNotFound, "No booking found with that ID")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if booking["user_id"] != user.ID && user.Role != "admin" {
		bookingError(w, http.StatusForbidden, "You do not have permission to view this booking")
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"booking": booking}})
}

func (a *API) getBookingByNumber(w http.ResponseWriter, r *http.Request) {
	booking, err := a.findBooking(r.Context(), `WHERE b.booking_number=$1`, r.PathValue("number"))
	if errors.Is(err, errBookingNotFound) {
		bookingError(w, http.StatusNotFound, "No booking found with that number")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"booking": booking}})
}

func (a *API) cancelBooking(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	booking, err := a.findBooking(r.Context(), `WHERE b.id=$1`, r.PathValue("id"))
	if errors.Is(err, errBookingNotFound) {
		bookingError(w, http.StatusNotFound, "No booking found with that ID")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if booking["user_id"] != user.ID && user.Role != "admin" {
		bookingError(w, http.StatusForbidden, "You do not have permission to cancel this booking")
		return
	}
	if booking["booking_status"] == "cancelled" {
		bookingError(w, http.StatusBadRequest, "Booking is already cancelled")
		return
	}
	startDate, err := bookingDateFromValue(booking["start_date"])
	if err != nil {
		fail(w, err)
		return
	}
	if !startDate.After(time.Now()) {
		bookingError(w, http.StatusBadRequest, "Cannot cancel a booking that has already started")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var updateQuery string
	var updateArgs []any
	if in.Reason != "" {
		updateQuery = `UPDATE bookings SET booking_status='cancelled', cancellation_reason=$1,
			cancelled_at=CURRENT_TIMESTAMP, updated_at=CURRENT_TIMESTAMP
			WHERE id=$2 RETURNING to_jsonb(bookings)`
		updateArgs = []any{in.Reason, r.PathValue("id")}
	} else {
		updateQuery = `UPDATE bookings SET booking_status='cancelled', updated_at=CURRENT_TIMESTAMP
			WHERE id=$1 RETURNING to_jsonb(bookings)`
		updateArgs = []any{r.PathValue("id")}
	}
	booking, err = a.updateBooking(ctx, updateQuery, updateArgs...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"booking": booking}})
}

func (a *API) getUpcomingBookings(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	days := parseBookingQueryInt(r.URL.Query().Get("days"), 30)
	if days == 0 {
		days = 30
	}
	rows, err := a.queryMaps(r.Context(), `SELECT to_jsonb(b) || jsonb_build_object('tour_name',tp.name,'tour_slug',tp.slug) AS booking
		FROM bookings b JOIN tour_packages tp ON b.tour_package_id=tp.id
		WHERE b.user_id=$1 AND b.start_date BETWEEN CURRENT_DATE AND CURRENT_DATE+$2::integer
		  AND b.booking_status NOT IN ('cancelled','completed')
		ORDER BY b.start_date ASC`, user.ID, days)
	if err != nil {
		fail(w, err)
		return
	}
	bookings, err := decodeBookingMaps(rows)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{
		"status": "success", "results": len(bookings), "data": map[string]any{"bookings": bookings},
	})
}

func (a *API) getBookingStats(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	stats, err := a.queryOneMap(r.Context(), `SELECT COUNT(*) AS total_bookings,
		  COUNT(CASE WHEN booking_status='confirmed' THEN 1 END) AS confirmed,
		  COUNT(CASE WHEN booking_status='completed' THEN 1 END) AS completed,
		  COUNT(CASE WHEN booking_status='cancelled' THEN 1 END) AS cancelled,
		  COALESCE(SUM(total_amount),0) AS total_spent,
		  COALESCE(AVG(total_amount),0) AS average_booking_value,
		  MIN(start_date) AS next_booking,
		  COUNT(DISTINCT tour_package_id) AS unique_tours
		FROM bookings WHERE user_id=$1`, user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	if stats == nil {
		stats = map[string]any{}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"stats": stats}})
}

func (a *API) addPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		bookingError(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	booking, err := a.findBooking(r.Context(), `WHERE b.id=$1`, r.PathValue("id"))
	if errors.Is(err, errBookingNotFound) {
		bookingError(w, http.StatusNotFound, "No booking found with that ID")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if booking["user_id"] != user.ID {
		bookingError(w, http.StatusForbidden, "You do not have permission to add payment to this booking")
		return
	}
	var in paymentInput
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Metadata == nil {
		in.Metadata = json.RawMessage(`{}`)
	}
	if !json.Valid(in.Metadata) {
		bookingError(w, http.StatusBadRequest, "Invalid payment metadata")
		return
	}
	paymentNumber, err := makeBookingNumber("PAY")
	if err != nil {
		fail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var raw []byte
	err = a.db.QueryRow(ctx, `INSERT INTO payments (
			booking_id,user_id,payment_number,amount,currency,payment_method,payment_provider,transaction_id,metadata
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb)
		RETURNING to_jsonb(payments)`,
		booking["id"], user.ID, paymentNumber, in.Amount, optionalText(in.Currency),
		optionalText(in.PaymentMethod), optionalText(in.PaymentProvider), optionalText(in.TransactionID), []byte(in.Metadata)).Scan(&raw)
	if err != nil {
		fail(w, err)
		return
	}
	var payment map[string]any
	if err := json.Unmarshal(raw, &payment); err != nil {
		fail(w, err)
		return
	}
	if in.TransactionID != nil && *in.TransactionID != "" {
		_, err = a.updateBooking(ctx, `UPDATE bookings SET payment_status='paid',
			payment_intent_id=$1, updated_at=CURRENT_TIMESTAMP
			WHERE id=$2 RETURNING to_jsonb(bookings)`, *in.TransactionID, booking["id"])
	} else {
		_, err = a.updateBooking(ctx, `UPDATE bookings SET payment_status='paid',
			updated_at=CURRENT_TIMESTAMP WHERE id=$1 RETURNING to_jsonb(bookings)`, booking["id"])
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"payment": payment}})
}

func (a *API) findBooking(ctx context.Context, where string, arg any) (map[string]any, error) {
	row, err := a.queryOneMap(ctx, `SELECT to_jsonb(b) || jsonb_build_object(
			'email',u.email,'first_name',u.first_name,'last_name',u.last_name,'phone',u.phone,
			'tour_name',tp.name,'tour_slug',tp.slug,'tour_image',tp.featured_image,
			'destination_name',d.name,
			'participants',COALESCE((SELECT jsonb_agg(to_jsonb(p)) FROM booking_participants p
				WHERE p.booking_id=b.id),'[]'::jsonb)) AS booking
		FROM bookings b JOIN users u ON b.user_id=u.id
		JOIN tour_packages tp ON b.tour_package_id=tp.id
		LEFT JOIN destinations d ON tp.destination_id=d.id `+where, arg)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errBookingNotFound
	}
	return decodeBookingMap(row)
}

func (a *API) updateBooking(ctx context.Context, query string, args ...any) (map[string]any, error) {
	query = strings.Replace(query, "RETURNING to_jsonb(bookings)", "RETURNING to_jsonb(bookings) AS booking", 1)
	row, err := a.queryOneMap(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, errBookingNotFound
	}
	return decodeBookingMap(row)
}

var errBookingNotFound = errors.New("booking not found")

func decodeBookingMaps(rows []map[string]any) ([]map[string]any, error) {
	bookings := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		booking, err := decodeBookingMap(row)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	return bookings, nil
}

func decodeBookingMap(row map[string]any) (map[string]any, error) {
	value, ok := row["booking"]
	if !ok {
		return nil, fmt.Errorf("booking query did not return a booking column")
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return nil, fmt.Errorf("unexpected booking JSON type %T", value)
	}
	var booking map[string]any
	if err := json.Unmarshal(raw, &booking); err != nil {
		return nil, err
	}
	return booking, nil
}

func parseBookingDate(value string) (time.Time, bool) {
	layouts := []string{
		"2006-01-02", time.RFC3339Nano, "2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05", "2006-01-02T15:04",
		"2006-01-02 15:04:05Z07:00",
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.UTC().Truncate(24 * time.Hour), true
		}
	}
	return time.Time{}, false
}

func bookingDateFromValue(value any) (time.Time, error) {
	switch date := value.(type) {
	case string:
		parsed, ok := parseBookingDate(date)
		if !ok {
			return time.Time{}, fmt.Errorf("invalid booking start date %q", date)
		}
		return parsed, nil
	case time.Time:
		return date.UTC().Truncate(24 * time.Hour), nil
	default:
		return time.Time{}, fmt.Errorf("unexpected booking start date type %T", value)
	}
}

func parseBookingQueryInt(value string, fallback int) int {
	match := bookingIntRE.FindString(strings.TrimSpace(value))
	if match == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(match))
	if err != nil {
		return fallback
	}
	return parsed
}

func optionalText(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func optionalFloat(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func makeBookingNumber(prefix string) (string, error) {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	suffix := make([]byte, 8)
	for i, b := range random {
		suffix[i] = alphabet[int(b)%len(alphabet)]
	}
	return prefix + strings.ToUpper(strconv.FormatInt(time.Now().UnixMilli(), 36)) + string(suffix), nil
}

func bookingError(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"status": "fail", "message": message})
}
