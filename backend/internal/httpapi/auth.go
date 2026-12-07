package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type authUser struct {
	ID             string
	Email          string
	Phone          *string
	PasswordHash   *string
	FirstName      string
	LastName       string
	DateOfBirth    *time.Time
	Nationality    *string
	PassportNumber *string
	PassportExpiry *time.Time
	ProfileImage   *string
	Role           string
	EmailVerified  bool
	PhoneVerified  bool
	TwoFactor      bool
	LastLogin      *time.Time
	Preferences    json.RawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
	RefreshToken   *string
}

type authClaims struct {
	ID string `json:"id"`
	jwt.RegisteredClaims
}

type authContextKey struct{}

func (u authUser) public() map[string]any {
	return map[string]any{
		"id":                 u.ID,
		"email":              u.Email,
		"phone":              u.Phone,
		"first_name":         u.FirstName,
		"last_name":          u.LastName,
		"date_of_birth":      u.DateOfBirth,
		"nationality":        u.Nationality,
		"passport_number":    u.PassportNumber,
		"passport_expiry":    u.PassportExpiry,
		"profile_image":      u.ProfileImage,
		"role":               u.Role,
		"email_verified":     u.EmailVerified,
		"phone_verified":     u.PhoneVerified,
		"two_factor_enabled": u.TwoFactor,
		"last_login":         u.LastLogin,
		"preferences":        json.RawMessage(u.Preferences),
		"created_at":         u.CreatedAt,
		"updated_at":         u.UpdatedAt,
	}
}

const userFields = `id,email,phone,password_hash,first_name,last_name,date_of_birth,
	nationality,passport_number,passport_expiry,profile_image,COALESCE(role,'user'),
	COALESCE(email_verified,false),COALESCE(phone_verified,false),
	COALESCE(two_factor_enabled,false),last_login,COALESCE(preferences,'{}'::jsonb),
	created_at,updated_at,refresh_token`

func scanUser(row pgx.Row) (authUser, error) {
	var u authUser
	err := row.Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.DateOfBirth, &u.Nationality, &u.PassportNumber, &u.PassportExpiry,
		&u.ProfileImage, &u.Role, &u.EmailVerified, &u.PhoneVerified,
		&u.TwoFactor, &u.LastLogin, &u.Preferences, &u.CreatedAt, &u.UpdatedAt,
		&u.RefreshToken,
	)
	return u, err
}

func (a *API) findUserByID(ctx context.Context, id string) (authUser, error) {
	return scanUser(a.db.QueryRow(ctx, `SELECT `+userFields+` FROM users
		WHERE id=$1 AND deleted_at IS NULL`, id))
}

func (a *API) findUserByEmail(ctx context.Context, email string) (authUser, error) {
	return scanUser(a.db.QueryRow(ctx, `SELECT `+userFields+` FROM users
		WHERE lower(email)=lower($1) AND deleted_at IS NULL`, email))
}

func (a *API) withAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.requireDB(w) {
			return
		}
		header := strings.Fields(r.Header.Get("Authorization"))
		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "You are not logged in. Please log in to access this resource."})
			return
		}
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			write(w, http.StatusInternalServerError, map[string]any{"success": false, "message": "JWT_SECRET is not configured"})
			return
		}
		claims := &authClaims{}
		token, err := jwt.ParseWithClaims(header[1], claims, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid || claims.ID == "" {
			msg := "Invalid token. Please log in again."
			if errors.Is(err, jwt.ErrTokenExpired) {
				msg = "Your token has expired. Please log in again."
			}
			write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": msg})
			return
		}
		user, err := a.findUserByID(r.Context(), claims.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "The user belonging to this token no longer exists."})
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		ctx := context.WithValue(r.Context(), authContextKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUser(r *http.Request) (authUser, bool) {
	user, ok := r.Context().Value(authContextKey{}).(authUser)
	return user, ok
}

func (a *API) requireRole(next http.Handler, roles ...string) http.Handler {
	return a.withAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r)
		if !ok {
			write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Authentication required"})
			return
		}
		for _, role := range roles {
			if user.Role == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		write(w, http.StatusForbidden, map[string]any{"status": "fail", "message": "You do not have permission to perform this action"})
	}))
}

func (a *API) signAuthToken(userID, secretEnv, durationEnv, fallback string) (string, error) {
	secret := os.Getenv(secretEnv)
	if secret == "" {
		return "", fmt.Errorf("%s is not configured", secretEnv)
	}
	duration, err := parseTokenDuration(envValue(durationEnv, fallback))
	if err != nil {
		return "", fmt.Errorf("%s: %w", durationEnv, err)
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, authClaims{
		ID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	})
	return token.SignedString([]byte(secret))
}

func parseTokenDuration(value string) (time.Duration, error) {
	if n, err := strconv.Atoi(value); err == nil {
		return time.Duration(n) * time.Second, nil
	}
	if strings.HasSuffix(value, "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
		if err != nil || days < 1 {
			return 0, fmt.Errorf("invalid duration %q", value)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("invalid duration %q", value)
	}
	return duration, nil
}

func envValue(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func newOpaqueToken() (string, error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	return hex.EncodeToString(token), nil
}

type registerInput struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Phone           string `json:"phone"`
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in registerInput
	if !decodeBody(w, r, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	if _, err := mail.ParseAddress(in.Email); err != nil || len(in.Email) > 255 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide a valid email address"})
		return
	}
	if len(in.Password) < 8 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Password must be at least 8 characters"})
		return
	}
	if in.Password != in.ConfirmPassword {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Passwords do not match"})
		return
	}
	if in.FirstName == "" || in.LastName == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "First name and last name are required"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	verificationToken, err := newOpaqueToken()
	if err != nil {
		fail(w, err)
		return
	}
	var user authUser
	err = a.db.QueryRow(r.Context(), `INSERT INTO users
		(email,phone,password_hash,first_name,last_name,email_verification_token)
		VALUES($1,NULLIF($2,''),$3,$4,$5,$6)
		RETURNING `+userFields, in.Email, strings.TrimSpace(in.Phone), string(hash),
		in.FirstName, in.LastName, verificationToken).Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.DateOfBirth, &user.Nationality, &user.PassportNumber, &user.PassportExpiry,
		&user.ProfileImage, &user.Role, &user.EmailVerified, &user.PhoneVerified,
		&user.TwoFactor, &user.LastLogin, &user.Preferences, &user.CreatedAt, &user.UpdatedAt,
		&user.RefreshToken,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "User already exists with this email"})
			return
		}
		fail(w, err)
		return
	}
	verifyURL := strings.TrimRight(envValue("FRONTEND_URL", ""), "/") + "/verify-email?token=" + verificationToken
	if err := a.deliverEmail(r.Context(), &user.ID, in.Email, "Verify your Nyle Travel account", "email-verification",
		emailTemplateData{Name: strings.TrimSpace(user.FirstName + " " + user.LastName), VerifyURL: verifyURL}); err != nil {
		log.Printf("verification email delivery failed for user %s: %v", user.ID, err)
	}
	write(w, http.StatusCreated, map[string]any{
		"status":  "success",
		"message": "Registration successful! Please check your email to verify your account.",
		"data":    map[string]any{"user": user.public()},
	})
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in loginInput
	if !decodeBody(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Email) == "" || in.Password == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide email and password"})
		return
	}
	user, err := a.findUserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (user.PasswordHash == nil || bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(in.Password)) != nil)) {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Incorrect email or password"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if !user.EmailVerified {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Please verify your email address before logging in."})
		return
	}
	access, err := a.signAuthToken(user.ID, "JWT_SECRET", "JWT_EXPIRES_IN", "15m")
	if err != nil {
		fail(w, err)
		return
	}
	refresh, err := a.signAuthToken(user.ID, "JWT_REFRESH_SECRET", "JWT_REFRESH_EXPIRES_IN", "30d")
	if err != nil {
		fail(w, err)
		return
	}
	if _, err = a.db.Exec(r.Context(), `UPDATE users SET refresh_token=$1,last_login=NOW() WHERE id=$2`, refresh, user.ID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "token": access, "refreshToken": refresh, "data": map[string]any{"user": user.public()}})
}

type tokenInput struct {
	RefreshToken string `json:"refreshToken"`
}

func (a *API) refreshAuthToken(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in tokenInput
	if !decodeBody(w, r, &in) {
		return
	}
	if in.RefreshToken == "" {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide refresh token"})
		return
	}
	secret := os.Getenv("JWT_REFRESH_SECRET")
	if secret == "" {
		fail(w, fmt.Errorf("JWT_REFRESH_SECRET is not configured"))
		return
	}
	claims := &authClaims{}
	token, err := jwt.ParseWithClaims(in.RefreshToken, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid || claims.ID == "" {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Invalid refresh token"})
		return
	}
	user, err := a.findUserByID(r.Context(), claims.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "User no longer exists"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	if user.RefreshToken == nil || *user.RefreshToken != in.RefreshToken {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Invalid refresh token"})
		return
	}
	access, err := a.signAuthToken(user.ID, "JWT_SECRET", "JWT_EXPIRES_IN", "15m")
	if err != nil {
		fail(w, err)
		return
	}
	refresh, err := a.signAuthToken(user.ID, "JWT_REFRESH_SECRET", "JWT_REFRESH_EXPIRES_IN", "30d")
	if err != nil {
		fail(w, err)
		return
	}
	if _, err = a.db.Exec(r.Context(), `UPDATE users SET refresh_token=$1 WHERE id=$2`, refresh, user.ID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "token": access, "refreshToken": refresh})
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if _, err := a.db.Exec(r.Context(), `UPDATE users SET refresh_token=NULL WHERE id=$1`, user.ID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Logged out successfully"})
}

func (a *API) getMe(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"user": user.public()}})
}

func (a *API) verifyEmail(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	result, err := a.db.Exec(r.Context(), `UPDATE users SET email_verified=true,email_verification_token=NULL
		WHERE email_verification_token=$1 AND deleted_at IS NULL`, r.PathValue("token"))
	if err != nil {
		fail(w, err)
		return
	}
	if result.RowsAffected() == 0 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Token is invalid or has expired"})
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Email verified successfully"})
}

func (a *API) forgotPassword(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in loginInput
	if !decodeBody(w, r, &in) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Please provide a valid email address"})
		return
	}
	user, err := a.findUserByEmail(r.Context(), email)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusNotFound, map[string]any{"status": "fail", "message": "There is no user with this email address"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	resetToken, err := newOpaqueToken()
	if err != nil {
		fail(w, err)
		return
	}
	if _, err = a.db.Exec(r.Context(), `UPDATE users SET password_reset_token=$1,password_reset_expires=$2 WHERE id=$3`,
		resetToken, time.Now().Add(time.Hour), user.ID); err != nil {
		fail(w, err)
		return
	}
	resetURL := strings.TrimRight(envValue("FRONTEND_URL", ""), "/") + "/reset-password?token=" + resetToken
	if err = a.deliverEmail(r.Context(), &user.ID, user.Email, "Reset your Nyle Travel password", "password-reset",
		emailTemplateData{
			Name:      strings.TrimSpace(user.FirstName + " " + user.LastName),
			ResetURL:  resetURL,
			IPAddress: clientIP(r),
			Timestamp: time.Now().Format(time.RFC1123),
		}); err != nil {
		if _, clearErr := a.db.Exec(r.Context(), `UPDATE users SET password_reset_token=NULL,password_reset_expires=NULL WHERE id=$1`, user.ID); clearErr != nil {
			fail(w, fmt.Errorf("send password reset email: %v; clear reset token: %w", err, clearErr))
			return
		}
		fail(w, fmt.Errorf("send password reset email: %w", err))
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Password reset email sent"})
}

type resetPasswordInput struct {
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

func (a *API) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in resetPasswordInput
	if !decodeBody(w, r, &in) {
		return
	}
	if len(in.Password) < 8 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Password must be at least 8 characters"})
		return
	}
	if in.Password != in.ConfirmPassword {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Passwords do not match"})
		return
	}
	var userID string
	err := a.db.QueryRow(r.Context(), `SELECT id FROM users
		WHERE password_reset_token=$1 AND password_reset_expires>NOW() AND deleted_at IS NULL`,
		r.PathValue("token")).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Token is invalid or has expired"})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err = a.db.Exec(r.Context(), `UPDATE users SET password_hash=$1,
		password_reset_token=NULL,password_reset_expires=NULL,refresh_token=NULL,updated_at=NOW()
		WHERE id=$2`, string(hash), userID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Password reset successful"})
}

func (a *API) updateMe(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	var updates map[string]json.RawMessage
	if !decodeBody(w, r, &updates) {
		return
	}
	if _, ok := updates["password"]; ok {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "This route is not for password updates. Use /update-password"})
		return
	}
	if _, ok := updates["confirmPassword"]; ok {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "This route is not for password updates. Use /update-password"})
		return
	}
	allowed := map[string]string{
		"first_name": "first_name", "last_name": "last_name", "phone": "phone",
		"nationality": "nationality", "passport_number": "passport_number",
		"passport_expiry": "passport_expiry", "profile_image": "profile_image",
		"preferences": "preferences",
	}
	sets := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	for key, raw := range updates {
		column, ok := allowed[key]
		if !ok {
			continue
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid profile data"})
			return
		}
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s=$%d", column, len(args)))
	}
	if len(sets) == 0 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "No valid profile fields provided"})
		return
	}
	args = append(args, user.ID)
	query := `UPDATE users SET ` + strings.Join(sets, ",") + `,updated_at=NOW() WHERE id=$` + strconv.Itoa(len(args)) + ` AND deleted_at IS NULL RETURNING ` + userFields
	updated, err := scanUser(a.db.QueryRow(r.Context(), query, args...))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"user": updated.public()}})
}

type passwordUpdateInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
	ConfirmPassword string `json:"confirmPassword"`
}

func (a *API) updatePassword(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	var in passwordUpdateInput
	if !decodeBody(w, r, &in) {
		return
	}
	if len(in.NewPassword) < 8 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "New password must be at least 8 characters"})
		return
	}
	if in.NewPassword != in.ConfirmPassword {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "New passwords do not match"})
		return
	}
	if user.PasswordHash == nil || bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(in.CurrentPassword)) != nil {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Your current password is incorrect"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		fail(w, err)
		return
	}
	if _, err = a.db.Exec(r.Context(), `UPDATE users SET password_hash=$1,refresh_token=NULL,updated_at=NOW() WHERE id=$2`, string(hash), user.ID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Password updated successfully"})
}

func (a *API) deleteMe(w http.ResponseWriter, r *http.Request) {
	user, _ := currentUser(r)
	if _, err := a.db.Exec(r.Context(), `UPDATE users SET deleted_at=NOW(),updated_at=NOW() WHERE id=$1`, user.ID); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusNoContent, nil)
}
