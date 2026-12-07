package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
)

const (
	defaultGoogleClientID = "766373716111-naoh8vma3on54nnhtlolhr2orae6q14v.apps.googleusercontent.com"
	maxGoogleIDTokenSize  = 16 << 10
)

type googleAuthInput struct {
	IDToken string `json:"id_token"`
}

type googleIdentity struct {
	Subject      string
	Email        string
	FirstName    string
	LastName     string
	ProfileImage string
}

func configuredGoogleAudiences(clientID, publicClientID string) []string {
	seen := make(map[string]bool)
	audiences := make([]string, 0, 3)
	for _, audience := range []string{clientID, publicClientID, defaultGoogleClientID} {
		audience = strings.TrimSpace(audience)
		if audience != "" && !seen[audience] {
			seen[audience] = true
			audiences = append(audiences, audience)
		}
	}
	return audiences
}

func googleAudienceAllowed(audience string, allowed []string) bool {
	for _, candidate := range allowed {
		if audience == candidate {
			return true
		}
	}
	return false
}

func googleIdentityFromPayload(payload *idtoken.Payload) (googleIdentity, error) {
	if payload == nil || (payload.Issuer != "accounts.google.com" && payload.Issuer != "https://accounts.google.com") {
		return googleIdentity{}, errors.New("invalid Google token issuer")
	}
	if strings.TrimSpace(payload.Subject) == "" || len(payload.Subject) > 255 {
		return googleIdentity{}, errors.New("missing Google subject")
	}

	email, ok := payload.Claims["email"].(string)
	if !ok {
		return googleIdentity{}, errors.New("missing Google email")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email || len(email) > 255 {
		return googleIdentity{}, errors.New("invalid Google email")
	}
	if verified, ok := payload.Claims["email_verified"].(bool); !ok || !verified {
		return googleIdentity{}, errors.New("Google email is not verified")
	}

	firstName, _ := payload.Claims["given_name"].(string)
	lastName, _ := payload.Claims["family_name"].(string)
	name, _ := payload.Claims["name"].(string)
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	if firstName == "" {
		parts := strings.Fields(strings.TrimSpace(name))
		if len(parts) > 0 {
			firstName = parts[0]
			if lastName == "" && len(parts) > 1 {
				lastName = strings.Join(parts[1:], " ")
			}
		}
	}
	if firstName == "" {
		firstName = strings.SplitN(email, "@", 2)[0]
	}
	if firstName == "" {
		firstName = "Traveler"
	}
	if len([]rune(firstName)) > 100 || len([]rune(lastName)) > 100 {
		return googleIdentity{}, errors.New("Google name exceeds the allowed length")
	}

	profileImage, _ := payload.Claims["picture"].(string)
	if len(profileImage) > 500 {
		profileImage = ""
	}
	return googleIdentity{
		Subject:      payload.Subject,
		Email:        email,
		FirstName:    firstName,
		LastName:     lastName,
		ProfileImage: profileImage,
	}, nil
}

func (a *API) googleAuth(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	var in googleAuthInput
	if !decodeBody(w, r, &in) {
		return
	}
	if len(in.IDToken) == 0 || len(in.IDToken) > maxGoogleIDTokenSize {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "A valid Google credential is required"})
		return
	}

	unverified, err := idtoken.ParsePayload(in.IDToken)
	if err != nil || !googleAudienceAllowed(unverified.Audience, configuredGoogleAudiences(
		os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("NEXT_PUBLIC_GOOGLE_CLIENT_ID"),
	)) {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Google sign-in failed. Please try again."})
		return
	}
	payload, err := idtoken.Validate(r.Context(), in.IDToken, unverified.Audience)
	if err != nil {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Google sign-in failed. Please try again."})
		return
	}
	identity, err := googleIdentityFromPayload(payload)
	if err != nil {
		write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Google sign-in failed. Please try again."})
		return
	}

	user, err := a.findOrCreateGoogleUser(r.Context(), identity)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			write(w, http.StatusUnauthorized, map[string]any{"status": "fail", "message": "Google sign-in failed. Please try again."})
			return
		}
		fail(w, err)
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
	user, err = scanUser(a.db.QueryRow(r.Context(), `UPDATE users SET refresh_token=$1,last_login=NOW(),updated_at=NOW()
		WHERE id=$2 AND deleted_at IS NULL RETURNING `+userFields, refresh, user.ID))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{
		"status":       "success",
		"token":        access,
		"refreshToken": refresh,
		"data":         map[string]any{"user": user.public()},
	})
}

func (a *API) findOrCreateGoogleUser(ctx context.Context, identity googleIdentity) (authUser, error) {
	user, err := a.findUserByEmail(ctx, identity.Email)
	if err == nil {
		return a.updateGoogleUser(ctx, user.ID, identity)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return authUser{}, err
	}

	randomPassword, err := newOpaqueToken()
	if err != nil {
		return authUser{}, fmt.Errorf("generate Google account password: %w", err)
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return authUser{}, fmt.Errorf("hash Google account password: %w", err)
	}
	user, err = scanUser(a.db.QueryRow(ctx, `INSERT INTO users
		(email,password_hash,first_name,last_name,profile_image,email_verified)
		VALUES($1,$2,$3,$4,NULLIF($5,''),true)
		ON CONFLICT(email) DO NOTHING
		RETURNING `+userFields, identity.Email, string(passwordHash), identity.FirstName,
		identity.LastName, identity.ProfileImage))
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return authUser{}, err
	}

	user, err = a.findUserByEmail(ctx, identity.Email)
	if err != nil {
		return authUser{}, err
	}
	return a.updateGoogleUser(ctx, user.ID, identity)
}

func (a *API) updateGoogleUser(ctx context.Context, userID string, identity googleIdentity) (authUser, error) {
	return scanUser(a.db.QueryRow(ctx, `UPDATE users SET
		email_verified=true,
		first_name=COALESCE(NULLIF(first_name,''),$1),
		last_name=COALESCE(NULLIF(last_name,''),$2),
		profile_image=COALESCE(NULLIF(profile_image,''),NULLIF($3,'')),
		updated_at=NOW()
		WHERE id=$4 AND deleted_at IS NULL
		RETURNING `+userFields, identity.FirstName, identity.LastName, identity.ProfileImage, userID))
}
