package actions

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
)

// EmailAction sends an alert email via SMTP.
//
// Required params:
//   - smtp_host string  — SMTP host:port
//   - from      string  — sender address
//   - to        string  — comma-separated recipient(s)
//   - subject   string
//   - body      string
//
// Optional params:
//   - username  string  — SMTP auth username
//   - password  string  — SMTP auth password (from Secret Manager in prod)
func EmailAction(ctx context.Context, params map[string]interface{}) (string, error) {
	smtpHost, _ := params["smtp_host"].(string)
	from, _      := params["from"].(string)
	to, _         := params["to"].(string)
	subject, _   := params["subject"].(string)
	body, _       := params["body"].(string)

	if smtpHost == "" || from == "" || to == "" {
		return "", fmt.Errorf("notify:email — smtp_host, from, and to are required")
	}

	recipients := strings.Split(to, ",")
	for i := range recipients {
		recipients[i] = strings.TrimSpace(recipients[i])
	}

	hostPort := strings.SplitN(smtpHost, ":", 2)
	host := hostPort[0]

	msg := buildEmailMessage(from, to, subject, body)

	username, _ := params["username"].(string)
	password, _ := params["password"].(string)

	var auth smtp.Auth
	if username != "" && password != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}

	// Use TLS connection
	tlsCfg := &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
	}
	conn, err := tls.Dial("tcp", smtpHost, tlsCfg)
	if err != nil {
		return "", fmt.Errorf("connecting to SMTP: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return "", fmt.Errorf("creating SMTP client: %w", err)
	}
	defer client.Close()

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return "", fmt.Errorf("SMTP auth: %w", err)
		}
	}

	if err := client.Mail(from); err != nil {
		return "", fmt.Errorf("setting sender: %w", err)
	}
	for _, r := range recipients {
		if err := client.Rcpt(r); err != nil {
			return "", fmt.Errorf("adding recipient %s: %w", r, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return "", fmt.Errorf("opening data writer: %w", err)
	}
	if _, err := fmt.Fprint(w, msg); err != nil {
		return "", fmt.Errorf("writing message: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("closing data writer: %w", err)
	}

	return fmt.Sprintf("email sent to %s", to), nil
}

// CreateTicketAction creates an incident ticket in an ITSM system via webhook.
//
// Required params:
//   - url       string — ITSM webhook or REST endpoint
//   - title     string
//   - priority  string — e.g. "P1", "high"
//
// Optional params:
//   - description string
//   - assignee    string
func CreateTicketAction(ctx context.Context, params map[string]interface{}) (string, error) {
	url, _ := params["url"].(string)
	if url == "" {
		return "", fmt.Errorf("ticket:create — 'url' param is required")
	}

	// Delegate to the generic webhook action with the ticket payload
	ticketPayload := map[string]interface{}{
		"title":       params["title"],
		"priority":    params["priority"],
		"description": params["description"],
		"assignee":    params["assignee"],
		"source":      "gosiem",
	}
	return WebhookAction(ctx, map[string]interface{}{
		"url":     url,
		"payload": ticketPayload,
	})
}

func buildEmailMessage(from, to, subject, body string) string {
	var sb strings.Builder
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))
	sb.WriteString(fmt.Sprintf("To: %s\r\n", to))
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	sb.WriteString("\r\n")
	sb.WriteString(body)
	return sb.String()
}
