package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func (a *API) deliverEmail(ctx context.Context, userID *string, to, subject, template, text string) error {
	err := sendEmail(ctx, to, subject, text)
	status := "sent"
	var message any
	if err != nil {
		status = "failed"
		message = err.Error()
	}
	if a.db != nil {
		if _, logErr := a.db.Exec(ctx, `INSERT INTO email_logs
			(user_id,email_to,subject,template,status,error_message)
			VALUES($1,$2,$3,$4,$5,$6)`, userID, to, subject, template, status, message); logErr != nil {
			log.Printf("failed to record email delivery status: %v", logErr)
		}
	}
	return err
}

func sendEmail(ctx context.Context, to, subject, text string) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	from := strings.TrimSpace(os.Getenv("EMAIL_FROM"))
	if apiKey == "" || from == "" {
		return fmt.Errorf("RESEND_API_KEY and EMAIL_FROM must be configured")
	}
	fromName := strings.TrimSpace(os.Getenv("EMAIL_FROM_NAME"))
	if fromName == "" {
		fromName = "Nyle Travel"
	}
	payload, err := json.Marshal(map[string]any{
		"from":    fromName + " <" + from + ">",
		"to":      []string{to},
		"subject": subject,
		"text":    text,
	})
	if err != nil {
		return fmt.Errorf("encode email request: %w", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create email request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email provider returned HTTP %d", resp.StatusCode)
	}
	return nil
}
