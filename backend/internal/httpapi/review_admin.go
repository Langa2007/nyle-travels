package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Langa2007/nyle-travels/backend/internal/settingsdefaults"

	"github.com/jackc/pgx/v5"
)

// registerReviewAdminRoutes registers the review, report, and shared admin
// endpoints migrated from the Node API. Payment and travel-fund handlers are
// deliberately left to their owning modules.
func registerReviewAdminRoutes(mux *http.ServeMux, a *API) {
	mux.HandleFunc("GET /api/reviews/recent", a.getRecentReviews)
	mux.HandleFunc("GET /api/reviews/tour/{tourId}", a.getTourReviews)
	mux.HandleFunc("GET /api/reviews/hotel/{hotelId}", a.getHotelReviews)
	mux.HandleFunc("GET /api/reviews/{id}", a.getReview)
	mux.Handle("POST /api/reviews", a.requireRole(http.HandlerFunc(a.createReview), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("GET /api/reviews/user/me", a.requireRole(http.HandlerFunc(a.getMyReviews), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("PATCH /api/reviews/{id}", a.requireRole(http.HandlerFunc(a.updateReview), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("DELETE /api/reviews/{id}", a.requireRole(http.HandlerFunc(a.deleteReview), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("POST /api/reviews/{id}/helpful", a.requireRole(http.HandlerFunc(a.markReviewHelpful), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("POST /api/reviews/{id}/report", a.requireRole(http.HandlerFunc(a.reportReview), "user", "admin", "super_admin", "guide", "partner"))
	mux.Handle("PATCH /api/reviews/{id}/status", a.requireRole(http.HandlerFunc(a.updateReviewStatus), "admin"))

	mux.HandleFunc("POST /api/reports", a.submitReport)

	admin := func(h http.HandlerFunc) http.Handler {
		return a.requireRole(h, "admin", "super_admin")
	}
	mux.Handle("GET /api/admin/dashboard/stats", admin(a.adminDashboardStats))
	mux.Handle("GET /api/admin/analytics", admin(a.adminAnalytics))
	mux.Handle("GET /api/admin/users", admin(a.adminUsers))
	mux.Handle("GET /api/admin/users/{userId}", admin(a.adminUserDetails))
	mux.Handle("PATCH /api/admin/users/{userId}/role", a.requireRole(http.HandlerFunc(a.adminUpdateUserRole), "super_admin"))
	mux.Handle("PATCH /api/admin/users/{userId}/status", admin(a.adminToggleUserStatus))
	mux.Handle("GET /api/admin/bookings", admin(a.adminBookings))
	mux.Handle("PATCH /api/admin/bookings/{bookingId}/status", admin(a.adminUpdateBookingStatus))
	mux.Handle("GET /api/admin/reports/generate", admin(a.adminGenerateReport))
	mux.Handle("GET /api/admin/reports/user", admin(a.adminReports))
	mux.Handle("PATCH /api/admin/reports/user/{id}/status", admin(a.adminUpdateReportStatus))
	mux.Handle("GET /api/admin/contacts", admin(a.adminContacts))
	mux.Handle("GET /api/admin/contact", admin(a.adminContacts))
	mux.Handle("PATCH /api/admin/contacts/{id}/status", admin(a.adminUpdateContactStatus))
	mux.Handle("PATCH /api/admin/contact/{id}/status", admin(a.adminUpdateContactStatus))
	mux.Handle("POST /api/admin/contacts/{id}/journey-approval", admin(a.adminJourneyApproval))
	mux.Handle("POST /api/admin/contact/{id}/journey-approval", admin(a.adminJourneyApproval))
	mux.Handle("POST /api/admin/contacts/{id}/journey-rejection", admin(a.adminJourneyRejection))
	mux.Handle("POST /api/admin/contact/{id}/journey-rejection", admin(a.adminJourneyRejection))
	mux.Handle("PATCH /api/admin/settings", admin(a.adminUpdateSettings))
	mux.Handle("GET /api/admin/settings/{section}", admin(a.adminGetSectionSettings))
	mux.Handle("PATCH /api/admin/settings/{section}", admin(a.adminUpdateSectionSettings))
	mux.Handle("POST /api/admin/settings/media", admin(a.adminSettingsMedia))
	mux.Handle("POST /api/admin/settings/video", admin(a.adminSettingsMedia))
	mux.Handle("POST /api/admin/settings/seed-defaults", admin(a.adminSeedSettings))
}

func (a *API) getTourReviews(w http.ResponseWriter, r *http.Request) {
	a.getCatalogReviews(w, r, "tour_package_id", r.PathValue("tourId"), reviewSelect)
}

func (a *API) getHotelReviews(w http.ResponseWriter, r *http.Request) {
	a.getCatalogReviews(w, r, "hotel_id", r.PathValue("hotelId"), hotelReviewSelect)
}

func (a *API) getCatalogReviews(w http.ResponseWriter, r *http.Request, foreignKey, itemID, selectQuery string) {
	if !a.requireDB(w) {
		return
	}
	queryValues := r.URL.Query()
	rating := queryValues.Get("rating")
	if rating != "" {
		n, err := strconv.Atoi(rating)
		if err != nil || n < 1 || n > 5 {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Rating must be between 1 and 5"})
			return
		}
	}
	page, limit, offset := pageLimit(r, 20, 100)
	if queryValues.Has("offset") {
		offset = boundedInt(queryValues.Get("offset"), 0, 0, 1000000)
		page = offset/limit + 1
	}
	sortValue := strings.ToLower(queryValues.Get("sort"))
	sortBy := queryValues.Get("sortBy")
	sortOrder := strings.ToLower(queryValues.Get("sortOrder"))
	switch sortValue {
	case "recent":
		sortBy, sortOrder = "created_at", "desc"
	case "highest":
		sortBy, sortOrder = "rating", "desc"
	case "lowest":
		sortBy, sortOrder = "rating", "asc"
	case "helpful":
		sortBy, sortOrder = "helpful_count", "desc"
	}
	sortColumn := map[string]string{"created_at": "r.created_at", "rating": "r.rating", "helpful_count": "r.helpful_count"}[sortBy]
	if sortColumn == "" {
		sortColumn = "r.created_at"
	}
	order := "DESC"
	if sortOrder == "asc" {
		order = "ASC"
	}
	filter := fmt.Sprintf("r.%s=$1 AND r.status='approved'", foreignKey)
	query := selectQuery + ` WHERE ` + filter
	args := []any{itemID}
	if rating != "" {
		args = append(args, rating)
		query += fmt.Sprintf(" AND r.rating=$%d", len(args))
	}
	args = append(args, limit, offset)
	query += fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortColumn, order, len(args)-1, len(args))
	rows, err := a.queryMaps(r.Context(), query, args...)
	if err != nil {
		fail(w, err)
		return
	}
	countFilter := fmt.Sprintf("%s=$1 AND status='approved'", foreignKey)
	filterArgs := []any{itemID}
	if rating != "" {
		filterArgs = append(filterArgs, rating)
		countFilter += fmt.Sprintf(" AND rating=$%d", len(filterArgs))
	}
	total, err := a.countQuery(r, `SELECT COUNT(*) FROM reviews WHERE `+countFilter, filterArgs...)
	if err != nil {
		fail(w, err)
		return
	}
	statsFilter := fmt.Sprintf("%s=$1 AND status='approved'", foreignKey)
	stats, err := a.queryOneOrNoRows(r.Context(), `SELECT COUNT(*) AS total_reviews,COALESCE(AVG(rating),0) AS average_rating,
		COUNT(*) FILTER (WHERE rating=5) AS five_star,COUNT(*) FILTER (WHERE rating=4) AS four_star,
		COUNT(*) FILTER (WHERE rating=3) AS three_star,COUNT(*) FILTER (WHERE rating=2) AS two_star,
		COUNT(*) FILTER (WHERE rating=1) AS one_star FROM reviews WHERE `+statsFilter,
		itemID)
	if err != nil {
		fail(w, err)
		return
	}
	statsTotal := numeric(stats["total_reviews"])
	for _, stars := range []int{5, 4, 3, 2, 1} {
		count := stats[fmt.Sprintf("%s_star", []string{"zero", "one", "two", "three", "four", "five"}[stars])]
		percent := 0.0
		if statsTotal > 0 {
			percent = numeric(count) * 100 / statsTotal
		}
		stats[fmt.Sprintf("%s_star_percent", []string{"zero", "one", "two", "three", "four", "five"}[stars])] = percent
		stats[fmt.Sprintf("%sStar", []string{"zero", "one", "two", "three", "four", "five"}[stars])] = count
		stats[fmt.Sprintf("%sStarPercent", []string{"zero", "one", "two", "three", "four", "five"}[stars])] = percent
	}
	stats["total"] = stats["total_reviews"]
	stats["average"] = stats["average_rating"]
	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}
	write(w, http.StatusOK, map[string]any{
		"status":  "success",
		"results": len(rows),
		"data":    map[string]any{"reviews": rows, "stats": stats, "total": total, "page": page, "totalPages": totalPages},
	})
}

const reviewSelect = `SELECT r.*,u.first_name,u.last_name,u.profile_image,u.nationality,
	tp.name AS tour_name,tp.slug AS tour_slug,tp.featured_image AS tour_image
	FROM reviews r LEFT JOIN users u ON u.id=r.user_id LEFT JOIN tour_packages tp ON tp.id=r.tour_package_id`

const hotelReviewSelect = `SELECT r.*,u.first_name,u.last_name,u.profile_image,u.nationality,
	h.name AS hotel_name,h.slug AS hotel_slug,h.featured_image AS hotel_image
	FROM reviews r LEFT JOIN users u ON u.id=r.user_id LEFT JOIN hotels h ON h.id=r.hotel_id`

const reviewUploadLimit = 10 << 20

func (a *API) getReview(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	review, err := a.queryOneOrNoRows(r.Context(), reviewSelect+` WHERE r.id=$1`, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"review": review}})
}

func (a *API) getRecentReviews(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	limit := boundedInt(r.URL.Query().Get("limit"), 6, 1, 100)
	rows, err := a.queryMaps(r.Context(), reviewSelect+` WHERE r.status='approved' ORDER BY r.created_at DESC LIMIT $1`, limit)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(rows), "data": map[string]any{"reviews": rows}})
}

func (a *API) createReview(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	fields, files, ok := readReviewPayload(w, r)
	if !ok {
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	var in struct {
		TourPackageID string          `json:"tour_package_id"`
		BookingID     string          `json:"booking_id"`
		Rating        int             `json:"rating"`
		Title         string          `json:"title"`
		ReviewText    string          `json:"review_text"`
		Pros          json.RawMessage `json:"pros"`
		Cons          json.RawMessage `json:"cons"`
	}
	raw, err := json.Marshal(fields)
	if err != nil || json.Unmarshal(raw, &in) != nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid review body"})
		return
	}
	if in.Rating < 1 || in.Rating > 5 || strings.TrimSpace(in.ReviewText) == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "A review and rating between 1 and 5 are required"})
		return
	}
	if in.TourPackageID != "" {
		existing, err := a.queryOneOrNoRows(r.Context(), `SELECT id FROM reviews WHERE user_id=$1 AND tour_package_id=$2`,
			user.ID, in.TourPackageID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			fail(w, err)
			return
		}
		if existing != nil {
			write(w, http.StatusConflict, map[string]any{"status": "fail", "message": "You have already reviewed this tour"})
			return
		}
	}
	images, ok := uploadReviewImages(w, r, files)
	if !ok {
		return
	}
	if in.BookingID != "" {
		var bookingUser *string
		err := a.db.QueryRow(r.Context(), `SELECT user_id::text FROM bookings WHERE id=$1`, in.BookingID).Scan(&bookingUser)
		if errors.Is(err, pgx.ErrNoRows) {
			write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "Booking not found"})
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		if bookingUser == nil || *bookingUser != user.ID {
			write(w, http.StatusForbidden, map[string]any{"status": "fail", "message": "This booking does not belong to you"})
			return
		}
	}
	pros, okPros := parseReviewTags(in.Pros)
	cons, okCons := parseReviewTags(in.Cons)
	if !okPros || !okCons {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Pros and cons must be comma-separated text or arrays"})
		return
	}
	var reviewID string
	err = a.db.QueryRow(r.Context(), `INSERT INTO reviews
		(user_id,tour_package_id,booking_id,rating,title,review_text,pros,cons,images,verified_purchase)
		VALUES($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,$9,
			CASE WHEN $2 IS NOT NULL THEN EXISTS(SELECT 1 FROM bookings WHERE user_id=$1 AND tour_package_id=$2 AND booking_status='completed') ELSE FALSE END)
		RETURNING id::text`,
		user.ID, nullableString(in.TourPackageID), nullableString(in.BookingID), in.Rating,
		strings.TrimSpace(in.Title), strings.TrimSpace(in.ReviewText), pros, cons, images).Scan(&reviewID)
	if err != nil {
		fail(w, err)
		return
	}
	review, err := a.queryOneOrNoRows(r.Context(), reviewSelect+` WHERE r.id=$1`, reviewID)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"review": review}})
}

func (a *API) getMyReviews(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	rows, err := a.queryMaps(r.Context(), reviewSelect+` WHERE r.user_id=$1 ORDER BY r.created_at DESC`, user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(rows), "data": map[string]any{"reviews": rows}})
}

func (a *API) updateReview(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	in, files, ok := readReviewPayload(w, r)
	if !ok {
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	id := r.PathValue("id")
	owner, err := a.reviewOwner(r, id)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if owner != user.ID {
		write(w, http.StatusForbidden, map[string]any{"status": "fail", "message": "You do not have permission to update this review"})
		return
	}
	if len(files) > 0 {
		uploaded, ok := uploadReviewImages(w, r, files)
		if !ok {
			return
		}
		var existing []string
		if err := a.db.QueryRow(r.Context(), `SELECT images FROM reviews WHERE id=$1`, id).Scan(&existing); err != nil {
			fail(w, err)
			return
		}
		rawImages, err := json.Marshal(append(existing, uploaded...))
		if err != nil {
			fail(w, err)
			return
		}
		in["images"] = rawImages
	}
	allowed := map[string]string{"rating": "rating", "title": "title", "review_text": "review_text", "pros": "pros", "cons": "cons", "images": "images"}
	sets, args := []string{}, []any{}
	for field, column := range allowed {
		raw, exists := in[field]
		if !exists {
			continue
		}
		var value any
		switch field {
		case "rating":
			var rating int
			if json.Unmarshal(raw, &rating) != nil || rating < 1 || rating > 5 {
				write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Rating must be between 1 and 5"})
				return
			}
			value = rating
		case "pros", "cons":
			tags, ok := parseReviewTags(raw)
			if !ok {
				write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Pros and cons must be comma-separated text or arrays"})
				return
			}
			value = tags
		case "images":
			var images []string
			if json.Unmarshal(raw, &images) != nil {
				write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid images"})
				return
			}
			value = images
		default:
			var text string
			if json.Unmarshal(raw, &text) != nil {
				write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Review text fields must be strings"})
				return
			}
			value = strings.TrimSpace(text)
		}
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s=$%d", column, len(args)))
	}
	if len(sets) == 0 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "No editable review fields provided"})
		return
	}
	args = append(args, id, user.ID)
	_, err = a.db.Exec(r.Context(), `UPDATE reviews SET `+strings.Join(sets, ",")+`,updated_at=NOW() WHERE id=$`+strconv.Itoa(len(args)-1)+` AND user_id=$`+strconv.Itoa(len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	review, err := a.queryOneOrNoRows(r.Context(), reviewSelect+` WHERE r.id=$1`, id)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"review": review}})
}

func (a *API) deleteReview(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	owner, err := a.reviewOwner(r, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if owner != user.ID && user.Role != "admin" {
		write(w, http.StatusForbidden, map[string]any{"status": "fail", "message": "You do not have permission to delete this review"})
		return
	}
	if _, err = a.db.Exec(r.Context(), `DELETE FROM reviews WHERE id=$1`, r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusNoContent, nil)
}

func (a *API) markReviewHelpful(w http.ResponseWriter, r *http.Request) {
	var count int
	err := a.db.QueryRow(r.Context(), `UPDATE reviews SET helpful_count=helpful_count+1,updated_at=NOW()
		WHERE id=$1 RETURNING helpful_count`, r.PathValue("id")).Scan(&count)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"helpful_count": count}})
}

func (a *API) reportReview(w http.ResponseWriter, r *http.Request) {
	tag, err := a.db.Exec(r.Context(), `UPDATE reviews SET reported_count=reported_count+1,updated_at=NOW() WHERE id=$1`, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Review reported successfully"})
}

func (a *API) updateReviewStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status        string `json:"status"`
		AdminResponse string `json:"adminResponse"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !oneOf(in.Status, "pending", "approved", "rejected", "featured") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid review status"})
		return
	}
	review, err := a.queryOneOrNoRows(r.Context(), `UPDATE reviews SET status=$1,
		admin_response=CASE WHEN $2='' THEN admin_response ELSE $2 END,
		admin_responded_at=CASE WHEN $2='' THEN admin_responded_at ELSE NOW() END,updated_at=NOW()
		WHERE id=$3 RETURNING *`, in.Status, in.AdminResponse, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No review found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"review": review}})
}

func (a *API) reviewOwner(r *http.Request, id string) (string, error) {
	var owner *string
	err := a.db.QueryRow(r.Context(), `SELECT user_id::text FROM reviews WHERE id=$1`, id).Scan(&owner)
	if owner == nil {
		return "", err
	}
	return *owner, err
}

func (a *API) submitReport(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in struct {
		Type        string `json:"type"`
		Name        string `json:"name"`
		Email       string `json:"email"`
		Description string `json:"description"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	in.Type, in.Name = strings.TrimSpace(in.Type), strings.TrimSpace(in.Name)
	in.Email, in.Description = strings.ToLower(strings.TrimSpace(in.Email)), strings.TrimSpace(in.Description)
	if in.Type == "" || in.Name == "" || !emailRE.MatchString(in.Email) || in.Description == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Type, name, valid email, and description are required"})
		return
	}
	report, err := a.queryOneOrNoRows(r.Context(), `INSERT INTO reports(type,name,email,description) VALUES($1,$2,$3,$4) RETURNING *`,
		in.Type, in.Name, in.Email, in.Description)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": map[string]any{"report": report}})
}

func (a *API) adminDashboardStats(w http.ResponseWriter, r *http.Request) {
	var users, bookings int64
	var revenue float64
	err := a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&users)
	if err == nil {
		err = a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM bookings`).Scan(&bookings)
	}
	if err == nil {
		err = a.db.QueryRow(r.Context(), `SELECT COALESCE(SUM(amount),0) FROM payments WHERE status='success'`).Scan(&revenue)
	}
	if err != nil {
		fail(w, err)
		return
	}
	recent, err := a.queryMaps(r.Context(), `(SELECT 'booking'::text AS type,id::text,booking_number::text AS reference,created_at FROM bookings ORDER BY created_at DESC LIMIT 5)
		UNION ALL (SELECT 'user'::text AS type,id::text,email::text AS reference,created_at FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 5)
		UNION ALL (SELECT 'payment'::text AS type,id::text,payment_number::text AS reference,created_at FROM payments ORDER BY created_at DESC LIMIT 5)
		ORDER BY created_at DESC LIMIT 10`)
	if err != nil {
		fail(w, err)
		return
	}
	monthly, err := a.queryMaps(r.Context(), `SELECT DATE_TRUNC('month',created_at) AS month,COUNT(*) AS total_bookings,
		COALESCE(SUM(total_amount),0) AS revenue FROM bookings WHERE created_at>=NOW()-INTERVAL '12 months'
		GROUP BY DATE_TRUNC('month',created_at) ORDER BY month DESC`)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"overview":     map[string]any{"totalUsers": users, "totalBookings": bookings, "totalRevenue": revenue},
		"monthlyStats": monthly, "recentActivity": recent,
	}})
}

func (a *API) adminAnalytics(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "month"
	}
	if !oneOf(period, "day", "week", "month", "quarter", "year") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid analytics period"})
		return
	}
	userGrowth, err := a.queryMaps(r.Context(), `SELECT DATE_TRUNC($1,created_at) AS date,COUNT(*) AS new_users,
		COUNT(*) FILTER (WHERE email_verified) AS verified_users FROM users WHERE created_at>=NOW()-INTERVAL '12 months'
		GROUP BY DATE_TRUNC($1,created_at) ORDER BY date DESC`, period)
	if err != nil {
		fail(w, err)
		return
	}
	bookingTrends, err := a.queryMaps(r.Context(), `SELECT DATE_TRUNC($1,created_at) AS date,COUNT(*) AS bookings,
		COALESCE(SUM(total_amount),0) AS revenue,AVG(total_amount) AS avg_booking_value FROM bookings
		WHERE created_at>=NOW()-INTERVAL '12 months' GROUP BY DATE_TRUNC($1,created_at) ORDER BY date DESC`, period)
	if err != nil {
		fail(w, err)
		return
	}
	revenueBySource, err := a.queryMaps(r.Context(), `SELECT payment_method,COUNT(*) AS count,COALESCE(SUM(amount),0) AS total
		FROM payments WHERE status='success' AND created_at>=NOW()-INTERVAL '12 months' GROUP BY payment_method`)
	if err != nil {
		fail(w, err)
		return
	}
	topDestinations, err := a.queryMaps(r.Context(), `SELECT d.name AS destination,COUNT(*) AS bookings,COALESCE(SUM(b.total_amount),0) AS revenue
		FROM bookings b JOIN tour_packages tp ON b.tour_package_id=tp.id JOIN destinations d ON tp.destination_id=d.id
		WHERE b.created_at>=NOW()-INTERVAL '12 months' GROUP BY d.name ORDER BY bookings DESC LIMIT 10`)
	if err != nil {
		fail(w, err)
		return
	}
	peakTimes, err := a.queryMaps(r.Context(), `SELECT EXTRACT(DOW FROM start_date) AS day_of_week,COUNT(*) AS bookings
		FROM bookings WHERE created_at>=NOW()-INTERVAL '12 months' GROUP BY EXTRACT(DOW FROM start_date) ORDER BY day_of_week`)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"userGrowth": userGrowth, "bookingTrends": bookingTrends, "revenueBySource": revenueBySource,
		"topDestinations": topDestinations, "peakTimes": peakTimes,
	}})
}

func (a *API) adminUsers(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := pageLimit(r, 20, 100)
	where, args := []string{"u.deleted_at IS NULL"}, []any{}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(u.email ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", len(args), len(args), len(args)))
	}
	if role := strings.TrimSpace(r.URL.Query().Get("role")); role != "" {
		args = append(args, role)
		where = append(where, fmt.Sprintf("u.role=$%d", len(args)))
	}
	switch r.URL.Query().Get("status") {
	case "verified":
		where = append(where, "u.email_verified=true")
	case "unverified":
		where = append(where, "u.email_verified=false")
	}
	whereSQL := strings.Join(where, " AND ")
	sortColumn := map[string]string{"created_at": "u.created_at", "email": "u.email", "first_name": "u.first_name", "last_name": "u.last_name"}[strings.TrimPrefix(r.URL.Query().Get("sort"), "-")]
	if sortColumn == "" {
		sortColumn = "u.created_at"
	}
	order := "ASC"
	if strings.HasPrefix(r.URL.Query().Get("sort"), "-") || r.URL.Query().Get("sort") == "" {
		order = "DESC"
	}
	args = append(args, limit, offset)
	users, err := a.queryMaps(r.Context(), `SELECT u.id,u.email,u.phone,u.first_name,u.last_name,u.role,u.email_verified,u.phone_verified,
		u.profile_image,u.last_login,u.created_at,u.updated_at,COUNT(DISTINCT b.id) AS total_bookings,
		COALESCE(SUM(p.amount) FILTER (WHERE p.status='success'),0) AS total_spent,
		COUNT(DISTINCT b.id) FILTER (WHERE b.created_at>=NOW()-INTERVAL '30 days') AS recent_bookings
		FROM users u LEFT JOIN bookings b ON b.user_id=u.id LEFT JOIN payments p ON p.booking_id=b.id
		WHERE `+whereSQL+` GROUP BY u.id ORDER BY `+sortColumn+` `+order+
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	total, err := a.countQuery(r, `SELECT COUNT(*) FROM users u WHERE `+whereSQL, args[:len(args)-2]...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"users": users, "pagination": pagination(page, limit, total)}})
}

func (a *API) adminUserDetails(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	user, err := a.queryOneOrNoRows(r.Context(), `SELECT id,email,phone,first_name,last_name,date_of_birth,nationality,passport_number,
		passport_expiry,profile_image,role,email_verified,phone_verified,two_factor_enabled,last_login,preferences,created_at,updated_at
		FROM users WHERE id=$1 AND deleted_at IS NULL`, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "User not found"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	bookings, err := a.queryMaps(r.Context(), `SELECT * FROM bookings WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		fail(w, err)
		return
	}
	payments, err := a.queryMaps(r.Context(), `SELECT p.*,b.booking_number FROM payments p LEFT JOIN bookings b ON b.id=p.booking_id
		WHERE p.user_id=$1 ORDER BY p.created_at DESC`, userID)
	if err != nil {
		fail(w, err)
		return
	}
	reviews, err := a.queryMaps(r.Context(), `SELECT * FROM reviews WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		fail(w, err)
		return
	}
	activity, err := a.queryMaps(r.Context(), `SELECT * FROM user_activity WHERE user_id=$1 ORDER BY created_at DESC LIMIT 20`, userID)
	if err != nil {
		fail(w, err)
		return
	}
	totalSpent, completed, cancelled, rating := 0.0, 0, 0, 0.0
	for _, row := range payments {
		if row["status"] == "success" {
			totalSpent += numeric(row["amount"])
		}
	}
	for _, row := range bookings {
		switch row["booking_status"] {
		case "completed":
			completed++
		case "cancelled":
			cancelled++
		}
	}
	for _, row := range reviews {
		rating += numeric(row["rating"])
	}
	average := rating
	if len(reviews) > 0 {
		average /= float64(len(reviews))
	}
	lastActive := user["last_login"]
	if len(activity) > 0 {
		lastActive = activity[0]["created_at"]
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"user": user, "stats": map[string]any{"totalBookings": len(bookings), "totalSpent": totalSpent,
			"completedBookings": completed, "cancelledBookings": cancelled, "averageRating": average,
			"memberSince": user["created_at"], "lastActive": lastActive},
		"bookings": bookings, "payments": payments, "reviews": reviews, "activity": activity,
	}})
}

func (a *API) adminUpdateUserRole(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Role string `json:"role"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !oneOf(in.Role, "user", "admin", "super_admin", "guide", "partner") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid role"})
		return
	}
	user, err := a.queryOneOrNoRows(r.Context(), `UPDATE users SET role=$1,updated_at=NOW() WHERE id=$2 AND deleted_at IS NULL
		RETURNING id,email,phone,first_name,last_name,role,email_verified,phone_verified,profile_image,last_login,created_at,updated_at,deleted_at`,
		in.Role, r.PathValue("userId"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "User not found"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"user": user}})
}

func (a *API) adminToggleUserStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Action string `json:"action"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	var sql string
	var args []any
	switch in.Action {
	case "suspend":
		sql, args = `UPDATE users SET status='suspended',updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL
			RETURNING id,email,phone,first_name,last_name,role,email_verified,phone_verified,profile_image,last_login,created_at,updated_at,deleted_at`, []any{r.PathValue("userId")}
	case "activate":
		sql, args = `UPDATE users SET status='active',deleted_at=NULL,updated_at=NOW() WHERE id=$1
			RETURNING id,email,phone,first_name,last_name,role,email_verified,phone_verified,profile_image,last_login,created_at,updated_at,deleted_at`, []any{r.PathValue("userId")}
	case "delete":
		sql, args = `UPDATE users SET deleted_at=NOW(),updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL
			RETURNING id,email,phone,first_name,last_name,role,email_verified,phone_verified,profile_image,last_login,created_at,updated_at,deleted_at`, []any{r.PathValue("userId")}
	default:
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid action"})
		return
	}
	user, err := a.queryOneOrNoRows(r.Context(), sql, args...)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "User not found"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if in.Action == "suspend" {
		userID := r.PathValue("userId")
		if err = a.deliverEmail(r.Context(), &userID, userString(user, "email"), "Account Suspended - Nyle Travel",
			"account-suspended", emailTemplateData{Name: strings.TrimSpace(userString(user, "first_name") + " " + userString(user, "last_name"))}); err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"status": "fail", "message": "Account status was updated, but email notification is unavailable", "error": err.Error()})
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"user": user}})
}

func (a *API) adminBookings(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := pageLimit(r, 20, 100)
	where, args := []string{"1=1"}, []any{}
	add := func(column, value string, like bool) {
		if value == "" {
			return
		}
		if like {
			value = "%" + value + "%"
		}
		args = append(args, value)
		where = append(where, fmt.Sprintf("%s $%d", column, len(args)))
	}
	add("b.booking_status =", r.URL.Query().Get("status"), false)
	add("b.start_date >=", r.URL.Query().Get("dateFrom"), false)
	add("b.end_date <=", r.URL.Query().Get("dateTo"), false)
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf("(b.booking_number ILIKE $%d OR u.email ILIKE $%d)", len(args), len(args)))
	}
	filter := strings.Join(where, " AND ")
	sortColumn := map[string]string{"created_at": "b.created_at", "start_date": "b.start_date", "end_date": "b.end_date", "total_amount": "b.total_amount"}[strings.TrimPrefix(r.URL.Query().Get("sort"), "-")]
	if sortColumn == "" {
		sortColumn = "b.created_at"
	}
	order := "ASC"
	if strings.HasPrefix(r.URL.Query().Get("sort"), "-") || r.URL.Query().Get("sort") == "" {
		order = "DESC"
	}
	args = append(args, limit, offset)
	bookings, err := a.queryMaps(r.Context(), `SELECT b.*,u.email AS user_email,u.first_name,u.last_name,u.phone AS user_phone
		FROM bookings b LEFT JOIN users u ON u.id=b.user_id WHERE `+filter+
		fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortColumn, order, len(args)-1, len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	total, err := a.countQuery(r, `SELECT COUNT(*) FROM bookings b LEFT JOIN users u ON u.id=b.user_id WHERE `+filter, args[:len(args)-2]...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"bookings": bookings, "pagination": pagination(page, limit, total)}})
}

func (a *API) adminUpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status           string `json:"status"`
		Reason           string `json:"reason"`
		SendNotification *bool  `json:"sendNotification"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !oneOf(in.Status, "pending", "confirmed", "in_progress", "completed", "cancelled", "no_show") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid booking status"})
		return
	}
	notify := in.SendNotification == nil || *in.SendNotification
	if notify && (os.Getenv("RESEND_API_KEY") == "" || strings.TrimSpace(os.Getenv("EMAIL_FROM")) == "") {
		write(w, http.StatusServiceUnavailable, configError("Booking status email notification"))
		return
	}
	booking, err := a.queryOneOrNoRows(r.Context(), `UPDATE bookings SET booking_status=$1,cancellation_reason=CASE WHEN $2='' THEN cancellation_reason ELSE $2 END,
		cancelled_at=CASE WHEN $1='cancelled' THEN NOW() ELSE cancelled_at END,updated_at=NOW()
		WHERE id=$3 RETURNING *`, in.Status, in.Reason, r.PathValue("bookingId"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "Booking not found"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if notify {
		var email, firstName, lastName string
		if err = a.db.QueryRow(r.Context(), `SELECT email,first_name,last_name FROM users WHERE id=$1`, booking["user_id"]).Scan(&email, &firstName, &lastName); err != nil {
			fail(w, err)
			return
		}
		userID, _ := booking["user_id"].(string)
		if err = a.deliverEmail(r.Context(), &userID, email, "Booking "+in.Status+" - Nyle Travel", "booking-status",
			emailTemplateData{
				Name:          strings.TrimSpace(firstName + " " + lastName),
				BookingNumber: userString(booking, "booking_number"),
				Status:        in.Status,
				DashboardURL:  strings.TrimRight(envValue("FRONTEND_URL", ""), "/") + "/dashboard/bookings/" + r.PathValue("bookingId"),
			}); err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"status": "fail", "message": "Booking status was updated, but email notification is unavailable", "error": err.Error()})
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"booking": booking}})
}

func (a *API) adminGenerateReport(w http.ResponseWriter, r *http.Request) {
	from, to := r.URL.Query().Get("dateFrom"), r.URL.Query().Get("dateTo")
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}
	if !oneOf(format, "json", "excel", "pdf") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid report format"})
		return
	}
	var data any
	var err error
	switch r.URL.Query().Get("type") {
	case "revenue":
		daily, e := a.queryMaps(r.Context(), `SELECT DATE_TRUNC('day',created_at) AS date,COUNT(DISTINCT booking_id) AS bookings,COUNT(*) AS transactions,
			COALESCE(SUM(amount),0) AS revenue,COALESCE(SUM(amount) FILTER (WHERE status='refunded'),0) AS refunds,
			COALESCE(AVG(amount),0) AS avg_transaction FROM payments
			WHERE ($1='' OR created_at >= $1::timestamp) AND ($2='' OR created_at <= $2::timestamp)
			GROUP BY DATE_TRUNC('day',created_at) ORDER BY date DESC`, from, to)
		if e != nil {
			err = e
			break
		}
		totals, e := a.queryOneOrNoRows(r.Context(), `SELECT COALESCE(SUM(amount) FILTER (WHERE status='success'),0) AS total_revenue,
			COALESCE(SUM(amount) FILTER (WHERE status='refunded'),0) AS total_refunds,COUNT(*) AS total_transactions
			FROM payments WHERE ($1='' OR created_at >= $1::timestamp) AND ($2='' OR created_at <= $2::timestamp)`, from, to)
		err, data = e, map[string]any{"daily": daily, "totals": totals}
	case "bookings":
		rows, e := a.queryMaps(r.Context(), `SELECT DATE_TRUNC('day',created_at) AS date,COUNT(*) AS bookings,
			COALESCE(SUM(total_amount),0) AS revenue FROM bookings
			WHERE ($1='' OR created_at >= $1::timestamp) AND ($2='' OR created_at <= $2::timestamp)
			GROUP BY DATE_TRUNC('day',created_at) ORDER BY date DESC`, from, to)
		err, data = e, map[string]any{"daily": rows}
	case "users":
		rows, e := a.queryMaps(r.Context(), `SELECT DATE_TRUNC('day',created_at) AS date,COUNT(*) AS users,
			COUNT(*) FILTER (WHERE email_verified) AS verified_users FROM users
			WHERE ($1='' OR created_at >= $1::timestamp) AND ($2='' OR created_at <= $2::timestamp)
			GROUP BY DATE_TRUNC('day',created_at) ORDER BY date DESC`, from, to)
		err, data = e, map[string]any{"daily": rows}
	default:
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid report type"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if format != "json" {
		content, contentType, extension, err := renderAdminReport(r.URL.Query().Get("type"), format, data)
		if err != nil {
			fail(w, err)
			return
		}
		filename := fmt.Sprintf("%s-report-%d.%s", r.URL.Query().Get("type"), time.Now().UnixMilli(), extension)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(content); err != nil {
			log.Printf("write admin report export: %v", err)
		}
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": data})
}

func (a *API) adminReports(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := pageLimit(r, 10, 100)
	where, args := []string{}, []any{}
	for _, key := range []string{"status", "type"} {
		if value := r.URL.Query().Get(key); value != "" {
			args = append(args, value)
			where = append(where, fmt.Sprintf("%s=$%d", key, len(args)))
		}
	}
	filter := ""
	if len(where) > 0 {
		filter = " WHERE " + strings.Join(where, " AND ")
	}
	reports, err := a.queryMaps(r.Context(), `SELECT * FROM reports`+filter+fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2),
		append(args, limit, offset)...)
	if err != nil {
		fail(w, err)
		return
	}
	total, err := a.countQuery(r, `SELECT COUNT(*) FROM reports`+filter, args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(reports), "data": map[string]any{"reports": reports, "pagination": pagination(page, limit, total)}})
}

func (a *API) adminUpdateReportStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !oneOf(in.Status, "pending", "reviewing", "resolved") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid status"})
		return
	}
	report, err := a.queryOneOrNoRows(r.Context(), `UPDATE reports SET status=$1,updated_at=NOW() WHERE id=$2 RETURNING *`, in.Status, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No report found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"report": report}})
}

func (a *API) adminContacts(w http.ResponseWriter, r *http.Request) {
	page, limit, offset := pageLimit(r, 10, 100)
	where, args := []string{}, []any{}
	for _, key := range []string{"status", "interest"} {
		if value := r.URL.Query().Get(key); value != "" {
			args = append(args, value)
			where = append(where, fmt.Sprintf("%s=$%d", key, len(args)))
		}
	}
	filter := ""
	if len(where) > 0 {
		filter = " WHERE " + strings.Join(where, " AND ")
	}
	contacts, err := a.queryMaps(r.Context(), `SELECT * FROM contacts`+filter+
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2), append(args, limit, offset)...)
	if err != nil {
		fail(w, err)
		return
	}
	total, err := a.countQuery(r, `SELECT COUNT(*) FROM contacts`+filter, args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "results": len(contacts), "data": map[string]any{"contacts": contacts, "pagination": pagination(page, limit, total)}})
}

func (a *API) adminUpdateContactStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !oneOf(in.Status, "unread", "read", "replied", "approved", "not_approved") {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid status"})
		return
	}
	contact, err := a.queryOneOrNoRows(r.Context(), `UPDATE contacts SET status=$1,updated_at=NOW() WHERE id=$2 RETURNING *`, in.Status, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No contact found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"contact": contact}})
}

func (a *API) adminJourneyApproval(w http.ResponseWriter, r *http.Request) {
	a.adminJourneyEmail(w, r, true)
}

func (a *API) adminJourneyRejection(w http.ResponseWriter, r *http.Request) {
	a.adminJourneyEmail(w, r, false)
}

func (a *API) adminJourneyEmail(w http.ResponseWriter, r *http.Request, approve bool) {
	var in struct {
		AdminNote string `json:"adminNote"`
		Reason    string `json:"reason"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	in.AdminNote = truncateRunes(cleanContactText(in.AdminNote), 1000)
	in.Reason = truncateRunes(cleanContactText(in.Reason), 1200)
	if !approve && len([]rune(in.Reason)) < 10 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide a clear reason before sending this email"})
		return
	}
	if os.Getenv("RESEND_API_KEY") == "" || strings.TrimSpace(os.Getenv("EMAIL_FROM")) == "" {
		write(w, http.StatusServiceUnavailable, configError("Custom journey email"))
		return
	}
	contact, err := a.queryOneOrNoRows(r.Context(), `SELECT * FROM contacts WHERE id=$1`, r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "No contact found with that ID"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if contact["interest"] != "Custom Journey Request" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "This contact is not a custom journey request"})
		return
	}
	brief := parseJourneyBrief(userString(contact, "message"))
	templateName, subject, status := "custom-journey-approved", "Your Custom Journey Request Has Been Approved", "approved"
	if !approve {
		templateName, subject, status = "custom-journey-rejected", "An Update on Your Custom Journey Request", "not_approved"
	}
	data := emailTemplateData{
		Name:        userString(contact, "name"),
		Destination: brief["Destination"],
		TravelDate:  brief["Preferred travel date"],
		AdminNote:   in.AdminNote,
		Reason:      in.Reason,
	}
	if data.TravelDate == "" {
		data.TravelDate = brief["Date flexibility"]
	}
	if data.Destination == "" {
		data.Destination = "Custom journey"
	}
	if data.TravelDate == "" {
		data.TravelDate = "Flexible"
	}
	if err := a.deliverEmail(r.Context(), nil, userString(contact, "email"), subject, templateName, data); err != nil {
		write(w, http.StatusServiceUnavailable, map[string]any{"status": "fail", "message": "Email service is unavailable", "error": err.Error()})
		return
	}

	updated, err := a.queryOneOrNoRows(r.Context(), `UPDATE contacts SET status=$1,updated_at=NOW() WHERE id=$2 RETURNING *`, status, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"contact": updated, "email": map[string]any{"sent": true}}})
}

func parseJourneyBrief(message string) map[string]string {
	brief := make(map[string]string)
	for _, line := range strings.Split(message, "\n") {
		key, value, found := strings.Cut(line, ":")
		if found && strings.TrimSpace(key) != "" {
			brief[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return brief
}

func truncateRunes(value string, maxLength int) string {
	runes := []rune(value)
	if len(runes) > maxLength {
		return string(runes[:maxLength])
	}
	return value
}

func (a *API) adminUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var values map[string]json.RawMessage
	if !decodeBody(w, r, &values) {
		return
	}
	for key, raw := range values {
		if strings.TrimSpace(key) == "" || !json.Valid(raw) {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid setting"})
			return
		}
		if _, err := a.db.Exec(r.Context(), `INSERT INTO app_settings(key,value) VALUES($1,$2::jsonb)
			ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, key, string(raw)); err != nil {
			fail(w, err)
			return
		}
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Settings updated successfully"})
}

func (a *API) adminGetSectionSettings(w http.ResponseWriter, r *http.Request) {
	key := settingSectionKey(r.PathValue("section"))
	var raw json.RawMessage
	err := a.db.QueryRow(r.Context(), `SELECT value FROM app_settings WHERE key=$1`, key).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusOK, map[string]any{"status": "success", "data": nil})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": raw})
}

func (a *API) adminUpdateSectionSettings(w http.ResponseWriter, r *http.Request) {
	var value json.RawMessage
	if !decodeBody(w, r, &value) {
		return
	}
	if !json.Valid(value) {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid setting"})
		return
	}
	key := settingSectionKey(r.PathValue("section"))
	_, err := a.db.Exec(r.Context(), `INSERT INTO app_settings(key,value) VALUES($1,$2::jsonb)
		ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, key, string(value))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Settings updated successfully"})
}

func (a *API) adminSettingsMedia(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	resourceType := "image"
	maxFileSize := boundedInt(os.Getenv("MAX_FILE_SIZE"), 10<<20, 1, 50<<20)
	if strings.HasSuffix(r.URL.Path, "/video") {
		resourceType = "video"
		maxFileSize = 50 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxFileSize+(1<<20)))
	if err := r.ParseMultipartForm(int64(maxFileSize)); err != nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Invalid multipart upload"})
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	files := r.MultipartForm.File["media"]
	if len(files) != 1 {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Upload exactly one file"})
		return
	}
	file := files[0]
	if file.Size > int64(maxFileSize) {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Uploaded file is too large"})
		return
	}
	contentType := file.Header.Get("Content-Type")
	if resourceType == "video" {
		if !oneOf(contentType, "video/mp4", "video/webm", "video/quicktime") {
			write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Unsupported showcase video type"})
			return
		}
	} else {
		allowed := strings.Split(envValue("ALLOWED_FILE_TYPES", "image/jpeg,image/png,image/webp,image/svg+xml,image/gif"), ",")
		if !containsTrimmed(allowed, contentType) {
			write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Unsupported media type"})
			return
		}
	}
	secureURL, err := uploadCloudinaryResource(r.Context(), file, "nyle-travel/settings", resourceType)
	if err != nil {
		log.Printf("settings media upload failed: %v", err)
		status := http.StatusBadGateway
		if os.Getenv("CLOUDINARY_CLOUD_NAME") == "" || os.Getenv("CLOUDINARY_API_KEY") == "" || os.Getenv("CLOUDINARY_API_SECRET") == "" {
			status = http.StatusServiceUnavailable
		}
		write(w, status, map[string]any{"status": "error", "message": err.Error()})
		return
	}
	var thumbnail any
	if resourceType == "video" {
		thumbnailURL := secureURL
		if dot := strings.LastIndex(thumbnailURL, "."); dot > strings.LastIndex(thumbnailURL, "/") {
			thumbnailURL = thumbnailURL[:dot] + ".jpg"
		} else {
			thumbnailURL += ".jpg"
		}
		thumbnail = thumbnailURL
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"url": secureURL, "thumbnail": thumbnail,
	}})
}

func (a *API) adminSeedSettings(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	defaults, err := settingsdefaults.ControllerDefaults()
	if err != nil {
		fail(w, err)
		return
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	for _, setting := range defaults {
		if _, err := tx.Exec(r.Context(), `INSERT INTO app_settings(key,value,updated_at)
			VALUES($1,$2::jsonb,NOW()) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`,
			setting.Key, string(setting.Value)); err != nil {
			fail(w, err)
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Default settings restored successfully"})
}

func (a *API) queryOneOrNoRows(ctx context.Context, query string, args ...any) (map[string]any, error) {
	rows, err := a.queryMaps(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, pgx.ErrNoRows
	}
	return rows[0], nil
}

func (a *API) countQuery(r *http.Request, query string, args ...any) (int64, error) {
	var count int64
	err := a.db.QueryRow(r.Context(), query, args...).Scan(&count)
	return count, err
}

func parseReviewTags(raw json.RawMessage) ([]string, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return []string{}, true
	}
	var values []string
	if json.Unmarshal(raw, &values) == nil {
		out := make([]string, 0, len(values))
		for _, value := range values {
			if value = strings.TrimSpace(value); value != "" {
				out = append(out, value)
			}
		}
		return out, true
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return nil, false
	}
	out := []string{}
	for _, value := range strings.Split(text, ",") {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out, true
}

func readReviewPayload(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, []*multipart.FileHeader, bool) {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		var fields map[string]json.RawMessage
		if !decodeBody(w, r, &fields) {
			return nil, nil, false
		}
		return fields, nil, true
	}

	const maxUploadBody = 50 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBody)
	if err := r.ParseMultipartForm(reviewUploadLimit); err != nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid multipart review body"})
		return nil, nil, false
	}
	files := r.MultipartForm.File["images"]
	if len(files) > 5 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "A maximum of 5 review images is allowed"})
		return nil, nil, false
	}
	allowedTypes := strings.Split(envValue("ALLOWED_FILE_TYPES", "image/jpeg,image/png,image/webp,image/svg+xml,image/gif"), ",")
	allowed := make(map[string]bool, len(allowedTypes))
	for _, contentType := range allowedTypes {
		allowed[strings.TrimSpace(contentType)] = true
	}
	for _, file := range files {
		if file.Size > reviewUploadLimit {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Review images must not exceed 10 MB"})
			return nil, nil, false
		}
		if !allowed[file.Header.Get("Content-Type")] {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Unsupported review image type"})
			return nil, nil, false
		}
	}

	fields := make(map[string]json.RawMessage)
	for _, name := range []string{"tour_package_id", "booking_id", "rating", "title", "review_text", "pros", "cons", "images"} {
		values, exists := r.MultipartForm.Value[name]
		if !exists || len(values) == 0 {
			continue
		}
		value := strings.TrimSpace(values[len(values)-1])
		if name == "rating" {
			fields[name] = json.RawMessage(value)
		} else if (name == "pros" || name == "cons" || name == "images") && json.Valid([]byte(value)) {
			fields[name] = json.RawMessage(value)
		} else {
			encoded, err := json.Marshal(value)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid review field"})
				return nil, nil, false
			}
			fields[name] = encoded
		}
	}
	return fields, files, true
}

func uploadReviewImages(w http.ResponseWriter, r *http.Request, files []*multipart.FileHeader) ([]string, bool) {
	images := make([]string, 0, len(files))
	for _, file := range files {
		secureURL, err := uploadCloudinaryResource(r.Context(), file, "nyle-travel/reviews", "image")
		if err != nil {
			log.Printf("review image upload failed: %v", err)
			status := http.StatusBadGateway
			if os.Getenv("CLOUDINARY_CLOUD_NAME") == "" || os.Getenv("CLOUDINARY_API_KEY") == "" || os.Getenv("CLOUDINARY_API_SECRET") == "" {
				status = http.StatusServiceUnavailable
			}
			write(w, status, map[string]any{"status": "fail", "message": err.Error()})
			return nil, false
		}
		images = append(images, secureURL)
	}
	return images, true
}

func pageLimit(r *http.Request, defaultLimit, maxLimit int) (int, int, int) {
	page := boundedInt(r.URL.Query().Get("page"), 1, 1, 1000000)
	limit := boundedInt(r.URL.Query().Get("limit"), defaultLimit, 1, maxLimit)
	return page, limit, (page - 1) * limit
}

func boundedInt(raw string, fallback, min, max int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}

func pagination(page, limit int, total int64) map[string]any {
	pages := int64(0)
	if limit > 0 {
		pages = (total + int64(limit) - 1) / int64(limit)
	}
	return map[string]any{"page": page, "limit": limit, "total": total, "pages": pages}
}

func configError(service string) map[string]any {
	return map[string]any{"status": "fail", "message": service + " is not configured"}
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func oneOf(value string, choices ...string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}

func containsTrimmed(values []string, value string) bool {
	for _, candidate := range values {
		if strings.TrimSpace(candidate) == value {
			return true
		}
	}
	return false
}

func numeric(value any) float64 {
	switch n := value.(type) {
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	case float32:
		return float64(n)
	case float64:
		return n
	case []byte:
		v, _ := strconv.ParseFloat(string(n), 64)
		return v
	case string:
		v, _ := strconv.ParseFloat(n, 64)
		return v
	default:
		return 0
	}
}

func userString(row map[string]any, key string) string {
	value, _ := row[key].(string)
	return value
}

func settingSectionKey(section string) string {
	if strings.HasSuffix(section, "_sections") {
		return section
	}
	switch section {
	case "safaris":
		return "featured_safaris"
	case "video":
		return "showcase_video_section"
	case "blog":
		return "blog_posts_sections"
	case "offers":
		return "exclusive_offers_sections"
	case "stays":
		return "luxury_stays_sections"
	case "destinations":
		return "destinations_sections"
	case "partners":
		return "partners_section"
	case "testimonials":
		return "testimonials_section"
	case "benefits":
		return "why_choose_us_section"
	case "hero":
		return "hero_sections"
	default:
		return section + "_sections"
	}
}
