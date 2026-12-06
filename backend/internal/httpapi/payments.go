package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	stripeAPIBase   = "https://api.stripe.com/v1"
	maxProviderBody = 1 << 20
)

var paymentHTTPClient = &http.Client{Timeout: 15 * time.Second}

func registerPaymentRoutes(mux *http.ServeMux, a *API) {
	mux.Handle("POST /api/payments/webhook", http.HandlerFunc(a.paymentWebhook))
	mux.Handle("GET /api/travel-funds/custody-config", http.HandlerFunc(a.custodyConfig))
	mux.Handle("POST /api/travel-funds/{fundId}/contributions", http.HandlerFunc(a.initiateContribution))

	mux.Handle("GET /api/payments/methods", a.withAuth(http.HandlerFunc(a.getPaymentMethods)))
	mux.Handle("POST /api/payments/methods", a.withAuth(http.HandlerFunc(a.addPaymentMethod)))
	mux.Handle("PUT /api/payments/methods/{methodId}/default", a.withAuth(http.HandlerFunc(a.setDefaultPaymentMethod)))
	mux.Handle("DELETE /api/payments/methods/{methodId}", a.withAuth(http.HandlerFunc(a.removePaymentMethod)))
	mux.Handle("POST /api/payments/create-intent", a.withAuth(http.HandlerFunc(a.createPaymentIntent)))
	mux.Handle("POST /api/payments/confirm", a.withAuth(http.HandlerFunc(a.confirmPayment)))
	mux.Handle("GET /api/payments/history", a.withAuth(http.HandlerFunc(a.getPaymentHistory)))
	mux.Handle("GET /api/payments/stats", a.withAuth(http.HandlerFunc(a.getPaymentStats)))
	mux.Handle("GET /api/payments/booking/{bookingId}", a.withAuth(http.HandlerFunc(a.getPaymentsByBooking)))
	mux.Handle("POST /api/payments/{paymentId}/retry", a.withAuth(http.HandlerFunc(a.retryPayment)))
	mux.Handle("POST /api/payments/{paymentId}/refund", a.requireRole(http.HandlerFunc(a.refundPayment), "admin"))
	mux.Handle("GET /api/payments/{id}", a.withAuth(http.HandlerFunc(a.getPayment)))
	mux.Handle("GET /api/travel-funds", a.withAuth(http.HandlerFunc(a.getMyTravelFunds)))
	mux.Handle("POST /api/travel-funds", a.withAuth(http.HandlerFunc(a.createTravelFund)))

	admin := func(handler http.HandlerFunc) http.Handler {
		return a.requireRole(handler, "admin", "super_admin")
	}
	mux.Handle("GET /api/admin/payments", admin(a.getAdminPayments))
	mux.Handle("POST /api/admin/payments/{paymentId}/refund", admin(a.refundPayment))
	mux.Handle("GET /api/admin/travel-funds", admin(a.getAdminTravelFunds))
	mux.Handle("PATCH /api/admin/travel-funds/{fundId}/reconcile", admin(a.reconcileTravelFund))
}

func paymentUser(r *http.Request) (authUser, bool) { return currentUser(r) }

func paymentError(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"status": "fail", "message": message})
}

func paymentProviderError(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]any{"status": "error", "message": message})
}

func decodePaymentBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if !decodeBody(w, r, dst) {
		return false
	}
	return true
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func stripeRequest(ctx context.Context, method, path string, form url.Values, idempotencyKey string) (map[string]any, error) {
	key := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	if key == "" {
		return nil, errors.New("STRIPE_SECRET_KEY is not configured")
	}
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, stripeAPIBase+path, body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(key, "")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	resp, err := paymentHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Stripe request failed: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProviderBody))
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("Stripe returned an invalid response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := "Stripe rejected the request"
		if stripeErr, ok := result["error"].(map[string]any); ok {
			if text, ok := stripeErr["message"].(string); ok && text != "" {
				message = text
			}
		}
		return nil, providerStatusError{status: resp.StatusCode, message: message}
	}
	return result, nil
}

type providerStatusError struct {
	status  int
	message string
}

func (e providerStatusError) Error() string { return e.message }

func writeProviderError(w http.ResponseWriter, err error) {
	var providerErr providerStatusError
	if errors.As(err, &providerErr) {
		paymentProviderError(w, http.StatusBadGateway, providerErr.Error())
		return
	}
	if strings.Contains(err.Error(), "not configured") {
		paymentProviderError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	paymentProviderError(w, http.StatusBadGateway, "Payment provider request failed")
}

func (a *API) createPaymentIntent(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	var in struct {
		BookingID string  `json:"booking_id"`
		Amount    float64 `json:"amount"`
		Currency  string  `json:"currency"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	if in.BookingID == "" {
		paymentError(w, 400, "booking_id is required")
		return
	}
	var booking struct {
		ID, Number, Owner, Currency, PaymentStatus string
		Total                                      float64
	}
	err := a.db.QueryRow(r.Context(), `SELECT id,booking_number,user_id,total_amount,currency,payment_status
		FROM bookings WHERE id=$1`, in.BookingID).Scan(&booking.ID, &booking.Number, &booking.Owner, &booking.Total, &booking.Currency, &booking.PaymentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		paymentError(w, 404, "Booking not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if booking.Owner != user.ID && user.Role != "admin" {
		paymentError(w, 403, "You do not have permission to pay for this booking")
		return
	}
	if booking.PaymentStatus == "paid" {
		paymentError(w, 400, "This booking has already been paid for")
		return
	}
	amount := in.Amount
	if amount == 0 {
		amount = booking.Total
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = strings.ToUpper(booking.Currency)
	}
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || len(currency) != 3 {
		paymentError(w, 400, "A valid amount and three-letter currency are required")
		return
	}
	if amount*100 > float64(math.MaxInt64) {
		paymentError(w, 400, "Payment amount is too large")
		return
	}
	form := url.Values{
		"amount":                             {strconv.FormatInt(int64(math.Round(amount*100)), 10)},
		"currency":                           {strings.ToLower(currency)},
		"automatic_payment_methods[enabled]": {"true"},
		"metadata[booking_id]":               {booking.ID},
		"metadata[booking_number]":           {booking.Number},
		"metadata[user_id]":                  {user.ID},
		"metadata[user_email]":               {user.Email},
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		idempotencyKey = fmt.Sprintf("booking-payment:%s:%s:%s:%g", user.ID, booking.ID, currency, amount)
	}
	intent, err := stripeRequest(r.Context(), http.MethodPost, "/payment_intents", form, idempotencyKey)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	intentID, _ := intent["id"].(string)
	clientSecret, _ := intent["client_secret"].(string)
	if intentID == "" || clientSecret == "" {
		paymentProviderError(w, 502, "Stripe did not return a usable payment intent")
		return
	}
	payment, err := a.insertPaymentIdempotent(r.Context(), booking.ID, user.ID, amount, currency, "card", "stripe", intentID,
		map[string]any{"clientSecret": clientSecret})
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{
		"clientSecret": clientSecret, "paymentIntentId": intentID, "payment": payment,
	}})
}

func (a *API) insertPaymentIdempotent(ctx context.Context, bookingID, userID string, amount float64, currency, method, provider, transactionID string, metadata any) (map[string]any, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, transactionID); err != nil {
		return nil, err
	}
	var existing []byte
	err = tx.QueryRow(ctx, `SELECT to_jsonb(p) FROM payments p WHERE transaction_id=$1
		ORDER BY created_at DESC LIMIT 1`, transactionID).Scan(&existing)
	if err == nil {
		var payment map[string]any
		if err := json.Unmarshal(existing, &payment); err != nil {
			return nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return payment, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	number, err := randomHex(6)
	if err != nil {
		return nil, err
	}
	paymentNumber := "PAY" + strings.ToUpper(strconv.FormatInt(time.Now().UnixMilli(), 36)) + strings.ToUpper(number)
	meta, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	var raw []byte
	err = tx.QueryRow(ctx, `INSERT INTO payments(booking_id,user_id,payment_number,amount,currency,payment_method,payment_provider,transaction_id,metadata,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'pending') RETURNING to_jsonb(payments)`,
		nullIfEmpty(bookingID), userID, paymentNumber, amount, currency, method, provider, transactionID, meta).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var payment map[string]any
	if err := json.Unmarshal(raw, &payment); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return payment, nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (a *API) confirmPayment(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in struct {
		IntentID string `json:"payment_intent_id"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.IntentID) == "" {
		paymentError(w, 400, "payment_intent_id is required")
		return
	}
	payment, err := a.ownedPaymentByTransaction(r.Context(), in.IntentID)
	if err == nil && payment == nil {
		paymentError(w, 404, "Payment not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	user, _ := paymentUser(r)
	if payment["user_id"] != user.ID && user.Role != "admin" {
		paymentError(w, 403, "You do not have permission to confirm this payment")
		return
	}
	intent, err := stripeRequest(r.Context(), http.MethodGet, "/payment_intents/"+url.PathEscape(in.IntentID), nil, "")
	if err != nil {
		writeProviderError(w, err)
		return
	}
	status, _ := intent["status"].(string)
	switch status {
	case "succeeded":
		_, err = a.applyPaymentStatus(r.Context(), in.IntentID, "success", intent, "")
	case "requires_payment_method", "requires_action", "processing", "requires_confirmation", "requires_capture":
		// Retrieval is authoritative, but these provider states are not payment success.
	case "canceled":
		_, err = a.applyPaymentStatus(r.Context(), in.IntentID, "failed", intent, "Payment intent canceled")
	}
	if err != nil {
		fail(w, err)
		return
	}
	payment, err = a.ownedPaymentByTransaction(r.Context(), in.IntentID)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"status": status, "payment": payment}})
}

func (a *API) ownedPaymentByTransaction(ctx context.Context, transactionID string) (map[string]any, error) {
	return a.queryOneMap(ctx, `SELECT p.* FROM payments p WHERE transaction_id=$1 ORDER BY created_at DESC LIMIT 1`, transactionID)
}

func (a *API) paymentWebhook(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	secret := strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET"))
	if secret == "" {
		paymentProviderError(w, 503, "STRIPE_WEBHOOK_SECRET is not configured")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err != nil {
		paymentError(w, 400, "Invalid webhook body")
		return
	}
	if !verifyStripeSignature(body, r.Header.Get("Stripe-Signature"), secret, time.Now()) {
		paymentError(w, 400, "Webhook signature verification failed")
		return
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			Object map[string]any `json:"object"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &event) != nil {
		paymentError(w, 400, "Invalid webhook event")
		return
	}
	obj := event.Data.Object
	intentID, _ := obj["id"].(string)
	failureReason := ""
	switch event.Type {
	case "payment_intent.succeeded":
		err = a.applyStripeEvent(r.Context(), intentID, "success", obj, "")
	case "payment_intent.payment_failed":
		if paymentErrorObj, ok := obj["last_payment_error"].(map[string]any); ok {
			failureReason, _ = paymentErrorObj["message"].(string)
		}
		err = a.applyStripeEvent(r.Context(), intentID, "failed", obj, failureReason)
	case "payment_intent.canceled":
		err = a.applyStripeEvent(r.Context(), intentID, "failed", obj, "Payment intent canceled")
	case "charge.refunded":
		intentID, _ = obj["payment_intent"].(string)
		err = a.applyStripeEvent(r.Context(), intentID, "refunded", map[string]any{"charge": obj}, "")
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"received": true})
}

func verifyStripeSignature(body []byte, header, secret string, now time.Time) bool {
	var timestamp int64
	var signatures []string
	for _, field := range strings.Split(header, ",") {
		parts := strings.SplitN(strings.TrimSpace(field), "=", 2)
		if len(parts) != 2 {
			continue
		}
		switch parts[0] {
		case "t":
			timestamp, _ = strconv.ParseInt(parts[1], 10, 64)
		case "v1":
			signatures = append(signatures, parts[1])
		}
	}
	if timestamp == 0 || len(signatures) == 0 || math.Abs(float64(now.Unix()-timestamp)) > 300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%d.", timestamp)
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)
	for _, signature := range signatures {
		provided, err := hex.DecodeString(signature)
		if err == nil && hmac.Equal(expected, provided) {
			return true
		}
	}
	return false
}

func (a *API) applyStripeEvent(ctx context.Context, transactionID, status string, metadata any, reason string) error {
	if transactionID == "" {
		return nil
	}
	_, err := a.applyPaymentStatus(ctx, transactionID, status, metadata, reason)
	return err
}

func (a *API) applyPaymentStatus(ctx context.Context, transactionID, status string, metadata any, reason string) (map[string]any, error) {
	meta, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var paymentID, bookingID string
	var oldStatus string
	err = tx.QueryRow(ctx, `SELECT id,COALESCE(booking_id::text,''),status FROM payments WHERE transaction_id=$1 FOR UPDATE`, transactionID).Scan(&paymentID, &bookingID, &oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, err
	}
	// Provider retries and stale events must not move terminal states backwards.
	allowed := oldStatus == "pending" || (oldStatus == "failed" && status == "success")
	if oldStatus == "success" && status == "refunded" {
		allowed = true
	}
	if allowed {
		_, err = tx.Exec(ctx, `UPDATE payments SET status=$1,metadata=metadata||$2::jsonb,
			failure_reason=NULLIF($3,''),updated_at=NOW() WHERE id=$4`, status, meta, reason, paymentID)
		if err != nil {
			return nil, err
		}
		if bookingID != "" && status == "success" {
			_, err = tx.Exec(ctx, `UPDATE bookings SET payment_status='paid',payment_intent_id=$1,updated_at=NOW() WHERE id=$2`, transactionID, bookingID)
			if err != nil {
				return nil, err
			}
		}
	}
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT to_jsonb(p) FROM payments p WHERE id=$1`, paymentID).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (a *API) getPaymentMethods(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	customer, err := findStripeCustomer(r.Context(), user.Email)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	methods := []any{}
	if customer != "" {
		result, err := stripeRequest(r.Context(), http.MethodGet, "/payment_methods?customer="+url.QueryEscape(customer)+"&type=card", nil, "")
		if err != nil {
			writeProviderError(w, err)
			return
		}
		defaultMethod := ""
		if customerResult, customerErr := stripeRequest(r.Context(), http.MethodGet, "/customers/"+url.PathEscape(customer), nil, ""); customerErr == nil {
			if settings, ok := customerResult["invoice_settings"].(map[string]any); ok {
				defaultMethod, _ = settings["default_payment_method"].(string)
			}
		} else {
			writeProviderError(w, customerErr)
			return
		}
		if data, ok := result["data"].([]any); ok {
			for _, entry := range data {
				method, ok := entry.(map[string]any)
				if !ok {
					continue
				}
				card, _ := method["card"].(map[string]any)
				methods = append(methods, map[string]any{
					"id": method["id"], "brand": card["brand"], "last4": card["last4"],
					"expMonth": card["exp_month"], "expYear": card["exp_year"],
					"isDefault": method["id"] == defaultMethod,
				})
			}
		}
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"paymentMethods": methods}})
}

func findStripeCustomer(ctx context.Context, email string) (string, error) {
	result, err := stripeRequest(ctx, http.MethodGet, "/customers?email="+url.QueryEscape(email)+"&limit=1", nil, "")
	if err != nil {
		return "", err
	}
	items, _ := result["data"].([]any)
	if len(items) == 0 {
		return "", nil
	}
	customer, _ := items[0].(map[string]any)
	id, _ := customer["id"].(string)
	return id, nil
}

func (a *API) addPaymentMethod(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in struct {
		MethodID   string `json:"payment_method_id"`
		SetDefault bool   `json:"set_as_default"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	if in.MethodID == "" {
		paymentError(w, 400, "payment_method_id is required")
		return
	}
	user, _ := paymentUser(r)
	customerID, err := findStripeCustomer(r.Context(), user.Email)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	if customerID == "" {
		created, err := stripeRequest(r.Context(), http.MethodPost, "/customers", url.Values{
			"email": {user.Email}, "metadata[user_id]": {user.ID},
		}, "customer:"+user.ID)
		if err != nil {
			writeProviderError(w, err)
			return
		}
		customerID, _ = created["id"].(string)
		if customerID == "" {
			paymentProviderError(w, 502, "Stripe did not return a customer")
			return
		}
	}
	attached, err := stripeRequest(r.Context(), http.MethodPost, "/payment_methods/"+url.PathEscape(in.MethodID)+"/attach",
		url.Values{"customer": {customerID}}, "")
	if err != nil {
		writeProviderError(w, err)
		return
	}
	if in.SetDefault {
		if _, err := stripeRequest(r.Context(), http.MethodPost, "/customers/"+url.PathEscape(customerID),
			url.Values{"invoice_settings[default_payment_method]": {in.MethodID}}, ""); err != nil {
			writeProviderError(w, err)
			return
		}
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"customerId": customerID, "paymentMethodId": attached["id"]}})
}

func (a *API) removePaymentMethod(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	customer, err := findStripeCustomer(r.Context(), user.Email)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	if customer == "" {
		paymentError(w, 404, "Payment method not found")
		return
	}
	method, err := stripeRequest(r.Context(), http.MethodGet, "/payment_methods/"+url.PathEscape(r.PathValue("methodId")), nil, "")
	if err != nil {
		writeProviderError(w, err)
		return
	}
	owner, _ := method["customer"].(string)
	if owner != customer {
		paymentError(w, 404, "Payment method not found")
		return
	}
	if _, err := stripeRequest(r.Context(), http.MethodPost, "/payment_methods/"+url.PathEscape(r.PathValue("methodId"))+"/detach", url.Values{}, ""); err != nil {
		writeProviderError(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "message": "Payment method removed successfully"})
}

func (a *API) setDefaultPaymentMethod(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	customer, err := findStripeCustomer(r.Context(), user.Email)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	if customer == "" {
		paymentError(w, 404, "Customer not found")
		return
	}
	if _, err := stripeRequest(r.Context(), http.MethodPost, "/customers/"+url.PathEscape(customer),
		url.Values{"invoice_settings[default_payment_method]": {r.PathValue("methodId")}}, ""); err != nil {
		writeProviderError(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "message": "Default payment method updated"})
}

func (a *API) getPaymentHistory(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	limit := parseBoundedInt(r.URL.Query().Get("limit"), 20, 1, 100)
	offset := parseBoundedInt(r.URL.Query().Get("offset"), 0, 0, 1_000_000)
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	payments, err := a.queryMaps(r.Context(), `SELECT p.*,b.booking_number,b.tour_package_id,tp.name AS tour_name
		FROM payments p LEFT JOIN bookings b ON b.id=p.booking_id
		LEFT JOIN tour_packages tp ON tp.id=b.tour_package_id
		WHERE p.user_id=$1 ORDER BY p.created_at DESC LIMIT $2 OFFSET $3`, user.ID, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	var total int
	if err := a.db.QueryRow(ctx, `SELECT COUNT(*) FROM payments WHERE user_id=$1`, user.ID).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	pages := 0
	if total > 0 {
		pages = (total + limit - 1) / limit
	}
	write(w, 200, map[string]any{"status": "success", "results": len(payments), "data": map[string]any{
		"payments": payments, "total": total, "page": offset/limit + 1, "totalPages": pages,
	}})
}

func parseBoundedInt(raw string, fallback, min, max int) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func (a *API) getAdminPayments(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	query := r.URL.Query()
	where := []string{"1=1"}
	args := make([]any, 0, 4)
	for _, filter := range []struct {
		key, clause string
	}{
		{"status", "p.status=$%d"},
		{"dateFrom", "p.created_at >= $%d"},
		{"dateTo", "p.created_at <= $%d"},
	} {
		if value := query.Get(filter.key); value != "" {
			args = append(args, value)
			where = append(where, fmt.Sprintf(filter.clause, len(args)))
		}
	}
	if search := strings.TrimSpace(query.Get("search")); search != "" {
		args = append(args, "%"+search+"%")
		where = append(where, fmt.Sprintf(
			"(p.reference_number ILIKE $%d OR u.email ILIKE $%d OR b.booking_number ILIKE $%d)",
			len(args), len(args), len(args)))
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM payments p
		LEFT JOIN users u ON u.id=p.user_id LEFT JOIN bookings b ON b.id=p.booking_id
		WHERE `+whereSQL, args...).Scan(&total); err != nil {
		fail(w, err)
		return
	}
	page, limit := pageParam(r, "page", 1, 100000), pageParam(r, "limit", 20, 100)
	args = append(args, limit, (page-1)*limit)
	payments, err := a.queryMaps(r.Context(), `SELECT p.*,u.email AS user_email,u.first_name,u.last_name,
		b.booking_number,b.total_amount AS booking_total
		FROM payments p LEFT JOIN users u ON u.id=p.user_id LEFT JOIN bookings b ON b.id=p.booking_id
		WHERE `+whereSQL+fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		fail(w, err)
		return
	}
	pages := int(math.Ceil(float64(total) / float64(limit)))
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"payments":   payments,
		"pagination": map[string]any{"page": page, "limit": limit, "total": total, "pages": pages},
	}})
}

func (a *API) getPayment(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	payment, err := a.queryOneMap(r.Context(), `SELECT p.*,b.booking_number,b.total_amount AS booking_total,
		u.first_name,u.last_name,u.email FROM payments p LEFT JOIN bookings b ON b.id=p.booking_id
		LEFT JOIN users u ON u.id=p.user_id WHERE p.id=$1`, r.PathValue("id"))
	if err == nil && payment == nil {
		paymentError(w, 404, "Payment not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	user, _ := paymentUser(r)
	if payment["user_id"] != user.ID && user.Role != "admin" {
		paymentError(w, 403, "You do not have permission to view this payment")
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"payment": payment}})
}

func (a *API) getPaymentsByBooking(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	var owner string
	err := a.db.QueryRow(r.Context(), `SELECT user_id::text FROM bookings WHERE id=$1`, r.PathValue("bookingId")).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		paymentError(w, 404, "Booking not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if owner != user.ID && user.Role != "admin" {
		paymentError(w, 403, "You do not have permission to view these payments")
		return
	}
	payments, err := a.queryMaps(r.Context(), `SELECT * FROM payments WHERE booking_id=$1 ORDER BY created_at DESC`, r.PathValue("bookingId"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "results": len(payments), "data": map[string]any{"payments": payments}})
}

func (a *API) retryPayment(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	payment, err := a.queryOneMap(r.Context(), `SELECT p.* FROM payments p WHERE id=$1`, r.PathValue("paymentId"))
	if err == nil && payment == nil {
		paymentError(w, 404, "Payment not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	user, _ := paymentUser(r)
	if payment["user_id"] != user.ID {
		paymentError(w, 403, "You do not have permission to retry this payment")
		return
	}
	if payment["status"] != "failed" {
		paymentError(w, 400, "Only failed payments can be retried")
		return
	}
	amount, _ := strconv.ParseFloat(fmt.Sprint(payment["amount"]), 64)
	currency := fmt.Sprint(payment["currency"])
	bookingID, _ := payment["booking_id"].(string)
	form := url.Values{
		"amount":                             {strconv.FormatInt(int64(math.Round(amount*100)), 10)},
		"currency":                           {strings.ToLower(currency)},
		"automatic_payment_methods[enabled]": {"true"},
		"metadata[booking_id]":               {bookingID},
		"metadata[original_payment_id]":      {fmt.Sprint(payment["id"])},
		"metadata[user_id]":                  {user.ID},
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		idempotencyKey = fmt.Sprintf("payment-retry:%s", payment["id"])
	}
	intent, err := stripeRequest(r.Context(), http.MethodPost, "/payment_intents", form, idempotencyKey)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	intentID, _ := intent["id"].(string)
	secret, _ := intent["client_secret"].(string)
	if intentID == "" || secret == "" {
		paymentProviderError(w, 502, "Stripe did not return a usable payment intent")
		return
	}
	newPayment, err := a.insertPaymentIdempotent(r.Context(), bookingID, user.ID, amount, currency, fmt.Sprint(payment["payment_method"]), "stripe", intentID,
		map[string]any{"retry_of": payment["id"], "clientSecret": secret})
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"clientSecret": secret, "payment": newPayment}})
}

func (a *API) refundPayment(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in struct {
		Amount *float64 `json:"amount"`
		Reason string   `json:"reason"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	payment, err := a.queryOneMap(r.Context(), `SELECT p.* FROM payments p WHERE id=$1`, r.PathValue("paymentId"))
	if err == nil && payment == nil {
		paymentError(w, 404, "Payment not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if payment["status"] != "success" {
		paymentError(w, 400, "Only successful payments can be refunded")
		return
	}
	transactionID, _ := payment["transaction_id"].(string)
	if transactionID == "" {
		paymentError(w, 400, "Payment has no refundable provider transaction")
		return
	}
	form := url.Values{"payment_intent": {transactionID}}
	if in.Amount != nil {
		if *in.Amount <= 0 || math.IsNaN(*in.Amount) || math.IsInf(*in.Amount, 0) {
			paymentError(w, 400, "Refund amount must be positive")
			return
		}
		form.Set("amount", strconv.FormatInt(int64(math.Round(*in.Amount*100)), 10))
	}
	if in.Reason != "" {
		form.Set("reason", "requested_by_customer")
		form.Set("metadata[reason]", in.Reason)
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		refundAmount := "full"
		if in.Amount != nil {
			refundAmount = strconv.FormatInt(int64(math.Round(*in.Amount*100)), 10)
		}
		idempotencyKey = fmt.Sprintf("refund:%s:%s:%s", r.PathValue("paymentId"), refundAmount, in.Reason)
	}
	refund, err := stripeRequest(r.Context(), http.MethodPost, "/refunds", form, idempotencyKey)
	if err != nil {
		writeProviderError(w, err)
		return
	}
	meta, _ := json.Marshal(map[string]any{"refund": refund, "reason": in.Reason})
	refundStatus, _ := refund["status"].(string)
	updated := payment
	if refundStatus == "succeeded" {
		updated, err = a.queryOneMap(r.Context(), `UPDATE payments SET status='refunded',refund_reason=NULLIF($1,''),
			refunded_at=NOW(),metadata=metadata||$2::jsonb,updated_at=NOW()
			WHERE id=$3 AND status='success' RETURNING *`, in.Reason, meta, r.PathValue("paymentId"))
	} else {
		updated, err = a.queryOneMap(r.Context(), `UPDATE payments SET metadata=metadata||$1::jsonb,updated_at=NOW()
			WHERE id=$2 AND status='success' RETURNING *`, meta, r.PathValue("paymentId"))
	}
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"payment": updated}})
}

func (a *API) getPaymentStats(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	args := []any{}
	where := []string{}
	if user.Role != "admin" {
		args = append(args, user.ID)
		where = append(where, "user_id=$1")
	}
	for _, param := range []struct {
		name string
		op   string
	}{{"startDate", ">="}, {"endDate", "<="}} {
		if value := r.URL.Query().Get(param.name); value != "" {
			if _, err := time.Parse(time.RFC3339, value); err != nil {
				if _, err = time.Parse("2006-01-02", value); err != nil {
					paymentError(w, 400, "Invalid "+param.name)
					return
				}
			}
			args = append(args, value)
			where = append(where, fmt.Sprintf("created_at%s$%d", param.op, len(args)))
		}
	}
	query := `SELECT COUNT(*) AS total_transactions,
		COALESCE(SUM(amount) FILTER(WHERE status='success'),0) AS total_successful_amount,
		COALESCE(SUM(amount) FILTER(WHERE status='pending'),0) AS total_pending_amount,
		COALESCE(SUM(amount) FILTER(WHERE status='failed'),0) AS total_failed_amount,
		COALESCE(SUM(amount) FILTER(WHERE status='refunded'),0) AS total_refunded_amount,
		COUNT(*) FILTER(WHERE status='success') AS successful_count,
		COUNT(*) FILTER(WHERE status='pending') AS pending_count,
		COUNT(*) FILTER(WHERE status='failed') AS failed_count,
		COUNT(*) FILTER(WHERE status='refunded') AS refunded_count,
		COALESCE(AVG(amount) FILTER(WHERE status='success'),0) AS average_transaction_amount FROM payments`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	stats, err := a.queryOneMap(r.Context(), "SELECT * FROM ("+query+") stats", args...)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{"stats": stats}})
}

func (a *API) custodyConfig(w http.ResponseWriter, r *http.Request) {
	provider := firstEnv("PAYMENT_CUSTODY_PROVIDER")
	if provider == "" {
		provider = "licensed_provider_placeholder"
	}
	shortCode := firstEnv("MPESA_SHORTCODE", "M_PESA_SHORTCODE")
	configured := false
	frontend := strings.TrimRight(envValue("FRONTEND_URL", "http://localhost:3001"), "/")
	write(w, 200, map[string]any{"status": "success", "data": map[string]any{
		"provider": map[string]any{
			"custodyProvider": provider, "custodyAccountName": envValue("PAYMENT_CUSTODY_ACCOUNT_NAME", "Nyle Travel Customer Funds"),
			"custodyAccountReference": envValue("PAYMENT_CUSTODY_ACCOUNT_REFERENCE", "NYLE-CUSTOMER-FUNDS"),
			"mpesaShortCode":          shortCode, "mpesaCallbackUrl": os.Getenv("MPESA_CALLBACK_URL"),
			"escrowApiBaseUrl": os.Getenv("ESCROW_PROVIDER_API_BASE_URL"), "configured": configured,
			"mpesa_configured": mpesaConfigured(),
		},
		"policy": map[string]any{
			"holder":               "licensed_payment_or_escrow_provider",
			"accounting_treatment": "customer_liability_until_booking_confirmation",
			"revenue_recognition":  "nyle_commission_after_confirmation_or_fulfilment_milestone",
			"refund_paths":         []string{"mpesa_refund", "customer_wallet_credit", "deadline_extension"},
		},
		"share_base_url": frontend,
	}})
}

func mpesaConfigured() bool {
	return firstEnv("MPESA_CONSUMER_KEY", "M_PESA_CONSUMER_KEY") != "" &&
		firstEnv("MPESA_CONSUMER_SECRET", "M_PESA_CONSUMER_SECRET") != "" &&
		firstEnv("MPESA_PASSKEY", "M_PESA_PASSKEY") != "" &&
		firstEnv("MPESA_SHORTCODE", "M_PESA_SHORTCODE") != "" &&
		strings.TrimSpace(os.Getenv("MPESA_CALLBACK_URL")) != ""
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func (a *API) createTravelFund(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	var in struct {
		Title                   string   `json:"title"`
		TripTitle               string   `json:"trip_title"`
		Mode                    string   `json:"mode"`
		TotalAmount             float64  `json:"total_amount"`
		TargetAmount            float64  `json:"target_amount"`
		InitialAmount           float64  `json:"initial_amount"`
		DepositAmount           float64  `json:"deposit_amount"`
		Participants            int      `json:"participants"`
		ParticipantCount        int      `json:"participant_count"`
		DueDate                 string   `json:"due_date"`
		BookingID               string   `json:"booking_id"`
		SharePolicy             string   `json:"share_policy"`
		EqualContributionAmount *float64 `json:"equal_contribution_amount"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	target := in.TotalAmount
	if target == 0 {
		target = in.TargetAmount
	}
	if target < 100 || math.IsNaN(target) || math.IsInf(target, 0) {
		paymentError(w, 400, "A valid target amount is required to create a travel fund")
		return
	}
	mode := in.Mode
	if mode == "" {
		mode = "installment_plan"
	}
	if mode != "full_payment" && mode != "installment_plan" && mode != "group_pool" {
		paymentError(w, 400, "Invalid travel fund mode")
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = strings.TrimSpace(in.TripTitle)
	}
	if title == "" {
		title = "Nyle Travel fund"
	}
	if len(title) > 255 {
		paymentError(w, 400, "Travel fund title is too long")
		return
	}
	initial := in.InitialAmount
	if initial == 0 {
		initial = in.DepositAmount
	}
	if initial < 0 || initial > target {
		paymentError(w, 400, "Initial contribution must be between zero and the target amount")
		return
	}
	participants := in.Participants
	if participants == 0 {
		participants = in.ParticipantCount
	}
	if participants == 0 {
		participants = 1
	}
	if participants < 1 || participants > 10000 {
		paymentError(w, 400, "Participant count must be positive")
		return
	}
	var dueDate any
	if in.DueDate != "" {
		if _, err := time.Parse("2006-01-02", in.DueDate); err != nil {
			paymentError(w, 400, "due_date must use YYYY-MM-DD format")
			return
		}
		dueDate = in.DueDate
	}
	bookingID := any(nil)
	if in.BookingID != "" {
		var owner string
		err := a.db.QueryRow(r.Context(), `SELECT user_id::text FROM bookings WHERE id=$1`, in.BookingID).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) {
			paymentError(w, 404, "Booking not found")
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		if owner != user.ID && user.Role != "admin" {
			paymentError(w, 403, "You do not have permission to create a fund for this booking")
			return
		}
		bookingID = in.BookingID
	}
	fundNumber, err := randomHex(5)
	if err != nil {
		fail(w, err)
		return
	}
	shareToken, err := randomHex(16)
	if err != nil {
		fail(w, err)
		return
	}
	number := fmt.Sprintf("NYF-%s-%s", time.Now().Format("2006"), strings.ToUpper(fundNumber))
	commission := math.Round(target * 0.05)
	custodyProvider := envValue("PAYMENT_CUSTODY_PROVIDER", "licensed_provider_placeholder")
	custodyStatus := "provider_placeholder"
	providerName := firstEnv("MPESA_SHORTCODE", "M_PESA_SHORTCODE")
	if providerName == "" {
		providerName = "not_configured"
	}
	sharePolicy := in.SharePolicy
	if sharePolicy == "" {
		if mode == "group_pool" {
			sharePolicy = "equal_split_locked"
		} else {
			sharePolicy = "solo_or_installment"
		}
	}
	metadata, _ := json.Marshal(map[string]any{
		"organizer_name": strings.TrimSpace(user.FirstName + " " + user.LastName),
		"share_policy":   sharePolicy, "equal_contribution_amount": in.EqualContributionAmount,
		"requested_initial_amount": initial,
		"revenue_policy":           "Customer contributions remain a liability until the trip is confirmed and supplier obligations are accepted.",
	})
	fund, err := a.queryOneMap(r.Context(), `INSERT INTO travel_funds
		(fund_number,user_id,booking_id,title,mode,status,target_amount,collected_amount,refundable_amount,nyle_commission_pending,
		 supplier_payable_pending,participant_count,paid_participant_count,due_date,custody_provider,custody_account_reference,
		 custody_status,share_token,metadata)
		VALUES($1,$2,$3,$4,$5,'draft',$6,0,0,$7,$8,$9,0,$10,$11,$12,$13,$14,$15)
		RETURNING *`, number, user.ID, bookingID, title, mode, target, commission,
		math.Max(target-commission, 0), participants, dueDate, custodyProvider,
		envValue("PAYMENT_CUSTODY_ACCOUNT_REFERENCE", "NYLE-CUSTOMER-FUNDS"), custodyStatus, shareToken, metadata)
	if err != nil {
		fail(w, err)
		return
	}
	fund["organizer_name"] = strings.TrimSpace(user.FirstName + " " + user.LastName)
	fund["paid_participant_count"] = 0
	fund["custody_account_name"] = envValue("PAYMENT_CUSTODY_ACCOUNT_NAME", "Nyle Travel Customer Funds")
	fund["share_url"] = fmt.Sprintf("%s/travel-fund/%s?token=%s", strings.TrimRight(envValue("FRONTEND_URL", "http://localhost:3001"), "/"), number, shareToken)
	fund["provider"] = map[string]any{
		"configured": false, "mpesa_configured": mpesaConfigured(), "mpesa_short_code": providerName,
		"callback_url_present": strings.TrimSpace(os.Getenv("MPESA_CALLBACK_URL")) != "",
		"escrow_api_present":   strings.TrimSpace(os.Getenv("ESCROW_PROVIDER_API_BASE_URL")) != "",
	}
	message := "Travel fund preview created. Configure and integrate a custody provider before collecting funds."
	write(w, 202, map[string]any{"status": "success", "message": message, "data": map[string]any{"fund": fund}})
}

func (a *API) getMyTravelFunds(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	user, _ := paymentUser(r)
	funds, err := a.queryMaps(r.Context(), `SELECT f.*,COALESCE(u.first_name||' '||u.last_name,'') AS organizer_name
		FROM travel_funds f LEFT JOIN users u ON u.id=f.user_id WHERE f.user_id=$1 ORDER BY f.created_at DESC`, user.ID)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, 200, travelFundResponse(funds, false))
}

func travelFundResponse(funds []map[string]any, configured bool) map[string]any {
	var totalHeld, totalTargets, commission, payables float64
	for _, fund := range funds {
		totalHeld += numberValue(fund["collected_amount"])
		totalTargets += numberValue(fund["target_amount"])
		commission += numberValue(fund["nyle_commission_pending"])
		payables += numberValue(fund["supplier_payable_pending"])
	}
	provider := envValue("PAYMENT_CUSTODY_PROVIDER", "licensed_provider_placeholder")
	return map[string]any{"status": "success", "results": len(funds), "data": map[string]any{
		"summary": map[string]any{
			"total_customer_liability": totalHeld, "total_target_value": totalTargets,
			"pending_nyle_commission": commission, "pending_supplier_payables": payables,
			"active_funds": len(funds), "provider_configured": configured, "custody_provider": provider,
		},
		"funds": funds,
	}}
}

func (a *API) getAdminTravelFunds(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	funds, err := a.queryMaps(r.Context(), `SELECT f.*,COALESCE(u.first_name||' '||u.last_name,'') AS organizer_name
		FROM travel_funds f LEFT JOIN users u ON u.id=f.user_id ORDER BY f.created_at DESC`)
	if err != nil {
		fail(w, err)
		return
	}
	response := travelFundResponse(funds, mpesaConfigured())
	data := response["data"].(map[string]any)
	data["reconciliation_notes"] = []string{
		"Customer contributions are tracked as liabilities while funds are being collected.",
		"Supplier payables and Nyle commission stay pending until booking confirmation.",
		"Provider settlement IDs should be reconciled against M-Pesa/escrow callbacks before manual status changes.",
	}
	write(w, http.StatusOK, response)
}

func (a *API) reconcileTravelFund(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Action            string `json:"action"`
		ProviderReference string `json:"provider_reference"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	if in.Action == "" {
		in.Action = "mark_reviewed"
	}
	user, _ := currentUser(r)
	write(w, http.StatusAccepted, map[string]any{
		"status":  "success",
		"message": "Reconciliation action recorded as a placeholder.",
		"data": map[string]any{
			"fund_id":            r.PathValue("fundId"),
			"action":             in.Action,
			"provider_reference": nullableString(in.ProviderReference),
			"reviewed_by":        user.ID,
			"reviewed_at":        time.Now().UTC(),
			"live_provider_call": mpesaConfigured(),
		},
	})
}

func numberValue(value any) float64 {
	switch n := value.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	case []byte:
		value, _ := strconv.ParseFloat(string(n), 64)
		return value
	case string:
		value, _ := strconv.ParseFloat(n, 64)
		return value
	default:
		return 0
	}
}

func (a *API) initiateContribution(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in struct {
		Amount float64 `json:"amount"`
		Phone  string  `json:"phone"`
	}
	if !decodePaymentBody(w, r, &in) {
		return
	}
	if in.Amount < 10 || math.IsNaN(in.Amount) || math.IsInf(in.Amount, 0) {
		paymentError(w, 400, "Contribution amount must be at least KES 10")
		return
	}
	phone := normalizeKenyanPhone(in.Phone)
	if phone == "" {
		paymentError(w, 400, "A valid M-Pesa phone number is required")
		return
	}
	if !mpesaConfigured() {
		paymentProviderError(w, 503, "M-Pesa is not configured; no STK request was sent")
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(idempotencyKey) > 200 {
		paymentError(w, 400, "Idempotency-Key must not exceed 200 characters")
		return
	}
	if idempotencyKey == "" {
		idempotencyKey, _ = randomHex(24)
	}
	if math.Round(in.Amount) != in.Amount || in.Amount > 250000 {
		paymentError(w, 400, "M-Pesa contributions must be whole KES amounts not exceeding 250,000")
		return
	}
	var fund struct {
		ID, Number, Status, Currency string
		Target, Collected            float64
	}
	err := a.db.QueryRow(r.Context(), `SELECT id,fund_number,status,currency,target_amount,collected_amount
		FROM travel_funds WHERE id::text=$1 OR fund_number=$1`, r.PathValue("fundId")).Scan(
		&fund.ID, &fund.Number, &fund.Status, &fund.Currency, &fund.Target, &fund.Collected)
	if errors.Is(err, pgx.ErrNoRows) {
		paymentError(w, 404, "Travel fund not found")
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if fund.Status != "collecting" && fund.Status != "draft" {
		paymentError(w, 400, "This travel fund is not accepting contributions")
		return
	}
	if !strings.EqualFold(fund.Currency, "KES") {
		paymentError(w, 400, "M-Pesa contributions are supported only for KES funds")
		return
	}
	if fund.Collected+in.Amount > fund.Target {
		paymentError(w, 400, "Contribution exceeds the remaining target amount")
		return
	}
	userID := any(nil)
	if user, ok := currentUser(r); ok {
		userID = user.ID
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtext($1))`, idempotencyKey); err != nil {
		fail(w, err)
		return
	}
	var existingRaw []byte
	err = tx.QueryRow(r.Context(), `SELECT to_jsonb(c) FROM travel_fund_contributions c
		WHERE metadata->>'idempotency_key'=$1 ORDER BY created_at DESC LIMIT 1`, idempotencyKey).Scan(&existingRaw)
	if err == nil {
		var existing map[string]any
		if json.Unmarshal(existingRaw, &existing) != nil {
			fail(w, errors.New("invalid stored contribution"))
			return
		}
		if numberValue(existing["amount"]) != in.Amount || fmt.Sprint(existing["contributor_phone"]) != phone ||
			fmt.Sprint(existing["travel_fund_id"]) != fund.ID {
			paymentError(w, 409, "Idempotency-Key was already used for a different contribution")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			fail(w, err)
			return
		}
		if existing["status"] == "failed" {
			paymentError(w, 409, "This contribution request failed; use a new Idempotency-Key to retry")
			return
		}
		existing["fund_id"] = fund.ID
		existing["method"] = "mpesa_stk"
		write(w, 202, map[string]any{"status": "success", "message": "Contribution request already exists.",
			"data": map[string]any{"contribution": existing}})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		fail(w, err)
		return
	}
	if err := tx.QueryRow(r.Context(), `SELECT id,fund_number,status,currency,target_amount,collected_amount
		FROM travel_funds WHERE id=$1 FOR UPDATE`, fund.ID).Scan(
		&fund.ID, &fund.Number, &fund.Status, &fund.Currency, &fund.Target, &fund.Collected); err != nil {
		fail(w, err)
		return
	}
	var outstanding float64
	if err := tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(amount),0) FROM travel_fund_contributions
		WHERE travel_fund_id=$1 AND status IN ('pending','initiated')`, fund.ID).Scan(&outstanding); err != nil {
		fail(w, err)
		return
	}
	if fund.Status != "collecting" && fund.Status != "draft" {
		paymentError(w, 400, "This travel fund is not accepting contributions")
		return
	}
	if fund.Collected+outstanding+in.Amount > fund.Target {
		paymentError(w, 400, "Contribution exceeds the remaining target amount")
		return
	}
	var contributionID string
	if err := tx.QueryRow(r.Context(), `INSERT INTO travel_fund_contributions
		(travel_fund_id,user_id,contributor_phone,amount,currency,payment_method,payment_provider,status,
		 customer_liability_amount,nyle_revenue_recognized,metadata)
		VALUES($1,$2,$3,$4,'KES','mpesa_stk','safaricom_mpesa','pending',$4,0,$5)
		RETURNING id`, fund.ID, userID, phone, in.Amount, mustJSON(map[string]any{"idempotency_key": idempotencyKey})).Scan(&contributionID); err != nil {
		fail(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		fail(w, err)
		return
	}
	result, err := initiateMPesaSTK(r.Context(), phone, int64(in.Amount), fund.Number, contributionID)
	if err != nil {
		_, _ = a.db.Exec(r.Context(), `UPDATE travel_fund_contributions SET status='failed',
			metadata=metadata||$1::jsonb,updated_at=NOW() WHERE id=$2`,
			mustJSON(map[string]any{"provider_error": err.Error()}), contributionID)
		writeProviderError(w, err)
		return
	}
	checkoutID, _ := result["CheckoutRequestID"].(string)
	if checkoutID == "" {
		_, _ = a.db.Exec(r.Context(), `UPDATE travel_fund_contributions SET status='failed',updated_at=NOW() WHERE id=$1`, contributionID)
		paymentProviderError(w, 502, "M-Pesa did not return a checkout request ID")
		return
	}
	metadata := mustJSON(map[string]any{"mpesa_response": result})
	contribution, err := a.queryOneMap(r.Context(), `UPDATE travel_fund_contributions SET status='initiated',
		provider_transaction_id=$1,metadata=metadata||$2::jsonb,updated_at=NOW()
		WHERE id=$3 RETURNING *`, checkoutID, metadata, contributionID)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE travel_funds SET status='collecting',updated_at=NOW()
		WHERE id=$1 AND status='draft'`, fund.ID); err != nil {
		fail(w, err)
		return
	}
	contribution["fund_id"] = fund.ID
	contribution["method"] = "mpesa_stk"
	write(w, 202, map[string]any{"status": "success", "message": "M-Pesa STK request queued by provider.",
		"data": map[string]any{"contribution": contribution}})
}

func normalizeKenyanPhone(raw string) string {
	digits := strings.TrimLeft(strings.TrimSpace(raw), "+")
	digits = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(digits)
	if strings.HasPrefix(digits, "0") && len(digits) == 10 {
		digits = "254" + digits[1:]
	}
	if strings.HasPrefix(digits, "7") && len(digits) == 9 {
		digits = "254" + digits
	}
	if strings.HasPrefix(digits, "254") && len(digits) == 12 {
		return digits
	}
	return ""
}

func initiateMPesaSTK(ctx context.Context, phone string, amount int64, accountReference, description string) (map[string]any, error) {
	key := firstEnv("MPESA_CONSUMER_KEY", "M_PESA_CONSUMER_KEY")
	secret := firstEnv("MPESA_CONSUMER_SECRET", "M_PESA_CONSUMER_SECRET")
	shortCode := firstEnv("MPESA_SHORTCODE", "M_PESA_SHORTCODE")
	passkey := firstEnv("MPESA_PASSKEY", "M_PESA_PASSKEY")
	callback := strings.TrimSpace(os.Getenv("MPESA_CALLBACK_URL"))
	host := "https://api.safaricom.co.ke"
	if strings.EqualFold(os.Getenv("MPESA_ENV"), "sandbox") {
		host = "https://sandbox.safaricom.co.ke"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, host+"/oauth/v1/generate?grant_type=client_credentials", nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(key, secret)
	resp, err := paymentHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("M-Pesa OAuth request failed: %w", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxProviderBody))
	resp.Body.Close()
	if readErr != nil {
		return nil, readErr
	}
	var tokenResponse struct {
		AccessToken string `json:"access_token"`
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || json.Unmarshal(data, &tokenResponse) != nil || tokenResponse.AccessToken == "" {
		return nil, errors.New("M-Pesa OAuth provider rejected credentials")
	}
	timestamp := time.Now().Format("20060102150405")
	password := base64.StdEncoding.EncodeToString([]byte(shortCode + passkey + timestamp))
	payload := map[string]any{
		"BusinessShortCode": shortCode, "Password": password, "Timestamp": timestamp,
		"TransactionType": "CustomerPayBillOnline", "Amount": amount,
		"PartyA": phone, "PartyB": shortCode, "PhoneNumber": phone,
		"CallBackURL": callback, "AccountReference": accountReference,
		"TransactionDesc": description,
	}
	body, _ := json.Marshal(payload)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, host+"/mpesa/stkpush/v1/processrequest", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+tokenResponse.AccessToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := paymentHTTPClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("M-Pesa STK request failed: %w", err)
	}
	defer response.Body.Close()
	resultBody, err := io.ReadAll(io.LimitReader(response.Body, maxProviderBody))
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if json.Unmarshal(resultBody, &result) != nil || response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, errors.New("M-Pesa rejected the STK request")
	}
	if responseCode, ok := result["ResponseCode"].(string); ok && responseCode != "0" {
		message, _ := result["ResponseDescription"].(string)
		if message == "" {
			message = "M-Pesa rejected the STK request"
		}
		return nil, providerStatusError{status: response.StatusCode, message: message}
	}
	return result, nil
}

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return []byte("{}")
	}
	return data
}
