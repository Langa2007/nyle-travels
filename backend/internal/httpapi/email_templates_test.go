package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPasswordResetEmailIncludesSafeLinkAndRequestContext(t *testing.T) {
	data := emailTemplateData{
		Title:     "Reset your password",
		Name:      `<img src=x onerror=alert(1)>`,
		ResetURL:  "https://example.test/reset?token=abc&source=email",
		IPAddress: "203.0.113.8",
		Timestamp: "Mon, 02 Jan 2006 15:04:05 UTC",
	}
	html, err := renderEmailHTML("password-reset", data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, data.Name) || !strings.Contains(html, "&lt;img") {
		t.Fatal("dynamic name was not HTML-escaped")
	}
	if !strings.Contains(html, "https://example.test/reset?token=abc&amp;source=email") ||
		!strings.Contains(html, data.IPAddress) || !strings.Contains(html, data.Timestamp) {
		t.Fatal("reset email omitted its link or request context")
	}
	text, err := emailPlainText("password-reset", data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, data.ResetURL) || !strings.Contains(text, data.IPAddress) {
		t.Fatal("plain-text reset email omitted its link or request context")
	}
}

func TestJourneyEmailIncludesParsedRequestDetails(t *testing.T) {
	brief := parseJourneyBrief("Destination: Maasai Mara: Conservancy\nPreferred travel date: August 2026")
	data := emailTemplateData{
		Name:        "Amina",
		Destination: brief["Destination"],
		TravelDate:  brief["Preferred travel date"],
		AdminNote:   "We will contact you shortly.",
	}
	html, err := renderEmailHTML("custom-journey-approved", data)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Amina", "Maasai Mara: Conservancy", "August 2026", data.AdminNote} {
		if !strings.Contains(html, expected) {
			t.Errorf("journey email does not contain %q", expected)
		}
	}
}

func TestUnknownEmailTemplateReturnsError(t *testing.T) {
	if _, err := renderEmailHTML("not-a-template", emailTemplateData{}); err == nil {
		t.Fatal("unknown HTML template should return an error")
	}
	if _, err := emailPlainText("not-a-template", emailTemplateData{}); err == nil {
		t.Fatal("unknown text template should return an error")
	}
}

func TestEveryHTMLTemplateHasPlainTextVariant(t *testing.T) {
	for name := range emailTemplateContent {
		if _, err := renderEmailHTML(name, emailTemplateData{}); err != nil {
			t.Errorf("renderEmailHTML(%q): %v", name, err)
		}
		if _, err := emailPlainText(name, emailTemplateData{}); err != nil {
			t.Errorf("emailPlainText(%q): %v", name, err)
		}
	}
}

func TestDecodeBodyAcceptsLegacyLargeJSONPayload(t *testing.T) {
	value := strings.Repeat("x", 2<<20)
	body := `{"value":"` + value + `"}`
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	response := httptest.NewRecorder()
	var decoded struct {
		Value string `json:"value"`
	}
	if !decodeBody(response, request, &decoded) {
		t.Fatalf("decodeBody rejected a 2 MiB JSON payload: %s", response.Body.String())
	}
	if decoded.Value != value {
		t.Fatal("decoded request body did not preserve the full payload")
	}
}
