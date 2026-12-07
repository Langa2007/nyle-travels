package httpapi

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

type emailTemplateData struct {
	Title          string
	Name           string
	DashboardURL   string
	ResetURL       string
	VerifyURL      string
	IPAddress      string
	Timestamp      string
	TourName       string
	BookingNumber  string
	StartDate      string
	Duration       int
	Guests         int
	TotalAmount    string
	Currency       string
	WebsiteURL     string
	UnsubscribeURL string
	Destination    string
	TravelDate     string
	AdminNote      string
	Reason         string
	Status         string
}

const emailShell = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{{.Title}}</title></head>
<body style="margin:0;background:#f7f7f7;color:#2d2d2d;font-family:Arial,Helvetica,sans-serif;line-height:1.6">
  <main style="box-sizing:border-box;max-width:640px;margin:24px auto;padding:32px;background:#fff;border:1px solid #eee;border-radius:10px">
    <header style="margin:-32px -32px 28px;padding:28px 24px;background:#111827;color:#d6b46a;text-align:center;border-radius:10px 10px 0 0">
      <strong style="font-family:Georgia,serif;letter-spacing:2px">NYLE TRAVEL</strong>
    </header>
    {{template "content" .}}
    <footer style="margin-top:32px;padding-top:16px;border-top:1px solid #eee;color:#777;font-size:12px;text-align:center">Nyle Travel &amp; Tours · Nairobi, Kenya</footer>
  </main>
</body>
</html>`

var emailTemplateContent = map[string]string{
	"welcome": `<h1>Welcome to Nyle Travel &amp; Tours</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>Thank you for joining our community of luxury travelers. Explore exclusive stays and experiences across Kenya and beyond.</p>
<p><a href="{{.DashboardURL}}">Explore destinations</a></p>
<p>For help planning your journey, contact concierge@nyletravel.com.</p>`,
	"email-verification": `<h1>Verify your email address</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>Thank you for registering with Nyle Travel &amp; Tours. Verify your email address to complete your profile.</p>
<p><a href="{{.VerifyURL}}" style="display:inline-block;padding:14px 28px;background:#111827;color:#d6b46a;text-decoration:none">Verify email address</a></p>
<p>This link expires in 24 hours. If you did not create an account, you can ignore this message.</p>
<p>Need assistance? Contact concierge@nyletravel.com.</p>`,
	"password-reset": `<h1>Reset your password</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>We received a request to reset your Nyle Travel password.</p>
<p><a href="{{.ResetURL}}" style="display:inline-block;padding:14px 28px;background:#b44252;color:#fff;text-decoration:none">Reset password</a></p>
<p>This link expires in one hour. If you did not request a reset, you can ignore this message.</p>
<p style="color:#777;font-size:12px">Request IP: {{.IPAddress}} · Time: {{.Timestamp}}</p>`,
	"booking-confirmation": `<h1>Booking confirmed</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>Your trip <strong>{{.TourName}}</strong> has been received. Our concierge team will contact you to finalize your arrangements.</p>
<ul>
  <li><strong>Booking #:</strong> {{.BookingNumber}}</li>
  <li><strong>Departure:</strong> {{.StartDate}}</li>
  <li><strong>Duration:</strong> {{.Duration}} days</li>
  <li><strong>Guests:</strong> {{.Guests}}</li>
  <li><strong>Total:</strong> {{.TotalAmount}} {{.Currency}}</li>
</ul>
<p><a href="{{.DashboardURL}}">View my booking</a></p>`,
	"newsletter-welcome": `<h1>Welcome to the Nyle Travel Inner Circle</h1>
<p>Thank you for subscribing. You are now part of our community of travelers who appreciate African exploration.</p>
<p>Enjoy an exclusive <strong>10% discount</strong> on your first luxury booking with code <strong>NYLEWELCOME10</strong>.</p>
<p><a href="{{.WebsiteURL}}">Explore destinations</a></p>
<p style="font-size:12px;color:#777">You received this message because you subscribed on our website. <a href="{{.UnsubscribeURL}}">Unsubscribe</a></p>`,
	"custom-journey-approved": `<h1>Your journey has been approved</h1>
<p>Dear <strong>{{.Name}}</strong>,</p>
<p>Thank you for trusting Nyle Travel &amp; Tours with your custom journey idea. We have reviewed your request and are pleased to move it forward for planning.</p>
<p><strong>Destination:</strong> {{.Destination}}<br><strong>Preferred timing:</strong> {{.TravelDate}}</p>
{{if .AdminNote}}<p>{{.AdminNote}}</p>{{end}}
<p>Our team will shape the route, stays, experiences, and next steps for your approval. A travel consultant will contact you shortly.</p>
<p>Warm regards,<br><strong>Nyle Travel &amp; Tours</strong></p>`,
	"custom-journey-rejected": `<h1>About your journey request</h1>
<p>Dear <strong>{{.Name}}</strong>,</p>
<p>Thank you for sharing your custom journey request. We are sorry that we cannot approve it as submitted.</p>
<p><strong>Reason:</strong><br>{{.Reason}}</p>
{{if .AdminNote}}<p>{{.AdminNote}}</p>{{end}}
<p>We would still be glad to help reshape the idea into a practical or available alternative.</p>
<p>With care,<br><strong>Nyle Travel &amp; Tours</strong></p>`,
	"booking-status": `<h1>Booking update</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>Your booking {{if .BookingNumber}}<strong>#{{.BookingNumber}}</strong>{{end}} status is now <strong>{{.Status}}</strong>.</p>
<p><a href="{{.DashboardURL}}">View my booking</a></p>`,
	"account-suspended": `<h1>Account suspended</h1>
<p>Hello <strong>{{.Name}}</strong>,</p>
<p>Your Nyle Travel account has been suspended. Please contact support if you believe this is an error.</p>`,
}

func renderEmailHTML(templateName string, data emailTemplateData) (string, error) {
	content, ok := emailTemplateContent[templateName]
	if !ok {
		return "", fmt.Errorf("unknown email template %q", templateName)
	}
	parsed, err := template.New("email").Parse(emailShell)
	if err != nil {
		return "", fmt.Errorf("parse email shell: %w", err)
	}
	if _, err := parsed.New("content").Parse(content); err != nil {
		return "", fmt.Errorf("parse email template %q: %w", templateName, err)
	}
	var output bytes.Buffer
	if err := parsed.ExecuteTemplate(&output, "email", data); err != nil {
		return "", fmt.Errorf("render email template %q: %w", templateName, err)
	}
	return output.String(), nil
}

func emailPlainText(templateName string, data emailTemplateData) (string, error) {
	switch templateName {
	case "welcome":
		return fmt.Sprintf("Hello %s,\n\nThank you for joining Nyle Travel & Tours. Explore exclusive stays and experiences: %s", data.Name, data.DashboardURL), nil
	case "email-verification":
		return fmt.Sprintf("Hello %s,\n\nVerify your email address within 24 hours: %s", data.Name, data.VerifyURL), nil
	case "password-reset":
		return fmt.Sprintf("Hello %s,\n\nReset your password within one hour: %s\nRequest IP: %s\nTime: %s", data.Name, data.ResetURL, data.IPAddress, data.Timestamp), nil
	case "booking-confirmation":
		return fmt.Sprintf("Hello %s,\n\nYour booking %s for %s has been received.\nDeparture: %s\nDuration: %d days\nGuests: %d\nTotal: %s %s\nView booking: %s",
			data.Name, data.BookingNumber, data.TourName, data.StartDate, data.Duration, data.Guests, data.TotalAmount, data.Currency, data.DashboardURL), nil
	case "newsletter-welcome":
		return fmt.Sprintf("Thank you for subscribing to Nyle Travel.\nEnjoy 10%% off your first booking with code NYLEWELCOME10.\nExplore: %s\nUnsubscribe: %s", data.WebsiteURL, data.UnsubscribeURL), nil
	case "custom-journey-approved":
		return fmt.Sprintf("Dear %s,\n\nYour custom journey has been approved for planning.\nDestination: %s\nPreferred timing: %s\n\n%s",
			data.Name, data.Destination, data.TravelDate, strings.TrimSpace(data.AdminNote)), nil
	case "custom-journey-rejected":
		return fmt.Sprintf("Dear %s,\n\nWe cannot approve your custom journey as submitted.\nReason: %s\n\n%s",
			data.Name, data.Reason, strings.TrimSpace(data.AdminNote)), nil
	case "booking-status":
		return fmt.Sprintf("Hello %s,\n\nYour booking %s status is now %s.\nView booking: %s",
			data.Name, data.BookingNumber, data.Status, data.DashboardURL), nil
	case "account-suspended":
		return fmt.Sprintf("Hello %s,\n\nYour Nyle Travel account has been suspended. Please contact support if you believe this is an error.", data.Name), nil
	default:
		return "", fmt.Errorf("unknown email template %q", templateName)
	}
}
