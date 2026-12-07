package httpapi

import (
	"testing"

	"google.golang.org/api/idtoken"
)

func TestConfiguredGoogleAudiences(t *testing.T) {
	audiences := configuredGoogleAudiences(" client-one ", "client-two")
	if len(audiences) != 3 {
		t.Fatalf("configuredGoogleAudiences returned %d entries, want 3: %v", len(audiences), audiences)
	}
	if !googleAudienceAllowed("client-one", audiences) ||
		!googleAudienceAllowed("client-two", audiences) ||
		!googleAudienceAllowed(defaultGoogleClientID, audiences) {
		t.Fatalf("configured audiences do not include expected client IDs: %v", audiences)
	}
	if googleAudienceAllowed("untrusted-client", audiences) {
		t.Fatal("unconfigured client ID must not be accepted")
	}
}

func TestGoogleIdentityFromPayload(t *testing.T) {
	payload := &idtoken.Payload{
		Issuer:   "https://accounts.google.com",
		Subject:  "google-subject",
		Audience: defaultGoogleClientID,
		Claims: map[string]interface{}{
			"email":          "Traveler@Example.com",
			"email_verified": true,
			"name":           "Nyle Traveler",
			"picture":        "https://example.com/avatar.png",
		},
	}

	identity, err := googleIdentityFromPayload(payload)
	if err != nil {
		t.Fatalf("googleIdentityFromPayload returned error: %v", err)
	}
	if identity.Subject != "google-subject" ||
		identity.Email != "traveler@example.com" ||
		identity.FirstName != "Nyle" ||
		identity.LastName != "Traveler" ||
		identity.ProfileImage != "https://example.com/avatar.png" {
		t.Fatalf("unexpected Google identity: %+v", identity)
	}
}

func TestGoogleIdentityFromPayloadRejectsUnverifiedAndInvalidClaims(t *testing.T) {
	base := &idtoken.Payload{
		Issuer:  "accounts.google.com",
		Subject: "google-subject",
		Claims: map[string]interface{}{
			"email":          "traveler@example.com",
			"email_verified": true,
		},
	}
	tests := []struct {
		name   string
		change func(*idtoken.Payload)
	}{
		{
			name: "unverified email",
			change: func(payload *idtoken.Payload) {
				payload.Claims["email_verified"] = false
			},
		},
		{
			name: "missing subject",
			change: func(payload *idtoken.Payload) {
				payload.Subject = ""
			},
		},
		{
			name: "invalid email",
			change: func(payload *idtoken.Payload) {
				payload.Claims["email"] = "not-an-email"
			},
		},
		{
			name: "invalid issuer",
			change: func(payload *idtoken.Payload) {
				payload.Issuer = "https://attacker.example"
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := &idtoken.Payload{
				Issuer:   base.Issuer,
				Subject:  base.Subject,
				Audience: base.Audience,
				Claims:   map[string]interface{}{"email": "traveler@example.com", "email_verified": true},
			}
			test.change(payload)
			if _, err := googleIdentityFromPayload(payload); err == nil {
				t.Fatal("expected invalid Google claims to be rejected")
			}
		})
	}
}
