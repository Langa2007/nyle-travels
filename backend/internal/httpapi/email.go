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

func (a *API) deliverEmail(ctx context.Context, userID *string, to, subject, templateName string, data emailTemplateData) error {
	data.Title = subject
	messageID, err := sendEmail(ctx, to, subject, templateName, data)
	status := "sent"
	var message any
	if err != nil {
		status = "failed"
		message = err.Error()
	}
	if a.db != nil {
		if _, logErr := a.db.Exec(ctx, `INSERT INTO email_logs
			(user_id,email_to,subject,template,status,resend_message_id,error_message)
			VALUES($1,$2,$3,$4,$5,NULLIF($6,''),$7)`, userID, to, subject, templateName, status, messageID, message); logErr != nil {
			log.Printf("failed to record email delivery status: %v", logErr)
		}
	}
	return err
}

func sendEmail(ctx context.Context, to, subject, templateName string, data emailTemplateData) (string, error) {
	apiKey := os.Getenv("RESEND_API_KEY")
	from := strings.TrimSpace(os.Getenv("EMAIL_FROM"))
	if apiKey == "" || from == "" {
		return "", fmt.Errorf("RESEND_API_KEY and EMAIL_FROM must be configured")
	}
	htmlBody, err := renderEmailHTML(templateName, data)
	if err != nil {
		return "", err
	}
	textBody, err := emailPlainText(templateName, data)
	if err != nil {
		return "", err
	}
	fromName := strings.TrimSpace(os.Getenv("EMAIL_FROM_NAME"))
	if fromName == "" {
		fromName = "Nyle Travel"
	}
	payload, err := json.Marshal(map[string]any{
		"from":    fromName + " <" + from + ">",
		"to":      []string{to},
		"subject": subject,
		"html":    htmlBody,
		"text":    textBody,
	})
	if err != nil {
		return "", fmt.Errorf("encode email request: %w", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create email request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send email: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("email provider returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode email provider response: %w", err)
	}
	return result.ID, nil
}
