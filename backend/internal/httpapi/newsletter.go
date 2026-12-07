package httpapi

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

func registerNewsletterRoutes(mux *http.ServeMux, a *API) {
	mux.HandleFunc("POST /api/newsletter/subscribe", a.subscribeNewsletter)
	mux.HandleFunc("GET /api/newsletter/unsubscribe", a.unsubscribeNewsletter)
	mux.Handle("GET /api/newsletter/admin/subscribers", a.requireRole(http.HandlerFunc(a.getSubscribers), "admin", "super_admin"))
	mux.Handle("DELETE /api/newsletter/admin/subscribers/{id}", a.requireRole(http.HandlerFunc(a.deleteSubscriber), "admin", "super_admin"))
}

func (a *API) subscribeNewsletter(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in subscribeInput
	if !decodeBody(w, r, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Email == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Email is required"})
		return
	}
	if !emailRE.MatchString(in.Email) || len(in.Email) > 255 {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Please provide a valid email address"})
		return
	}
	var currentStatus string
	err := a.db.QueryRow(r.Context(), `SELECT status FROM subscribers WHERE email=$1`, in.Email).Scan(&currentStatus)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		fail(w, err)
		return
	}
	if currentStatus == "active" {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "You are already subscribed to our newsletter"})
		return
	}
	subscriber, err := a.queryOneMap(r.Context(), `INSERT INTO subscribers(email,status) VALUES($1,'active')
		ON CONFLICT(email) DO UPDATE SET status='active',updated_at=CURRENT_TIMESTAMP RETURNING *`, in.Email)
	if err != nil {
		fail(w, err)
		return
	}
	frontendURL := strings.TrimRight(envValue("FRONTEND_URL", ""), "/")
	if err := a.deliverEmail(r.Context(), nil, in.Email, "Welcome to Nyle Travel", "newsletter-welcome",
		emailTemplateData{
			WebsiteURL:     frontendURL,
			UnsubscribeURL: frontendURL + "/unsubscribe?email=" + url.QueryEscape(in.Email),
		}); err != nil {
		log.Printf("newsletter welcome email delivery failed: %v", err)
	}
	write(w, http.StatusCreated, map[string]any{
		"status": "success", "message": "Successfully subscribed to Nyle Travel newsletter", "data": subscriber,
	})
}

type subscribeInput struct {
	Email string `json:"email"`
}

func (a *API) unsubscribeNewsletter(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	if email == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "error", "message": "Email is required"})
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE subscribers SET status='unsubscribed',updated_at=NOW() WHERE email=$1`, email); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Successfully unsubscribed from our newsletter"})
}

func (a *API) getSubscribers(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	limit, offset := pageParam(r, "limit", 100, 500), offsetParam(r, "offset", 100000)
	subscribers, err := a.queryMaps(r.Context(), `SELECT * FROM subscribers ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	var total int
	if err := a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM subscribers`).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"subscribers": subscribers, "total": total,
	}})
}

func (a *API) deleteSubscriber(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	_, err := a.db.Exec(r.Context(), `DELETE FROM subscribers WHERE id=$1`, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Subscriber removed successfully"})
}
