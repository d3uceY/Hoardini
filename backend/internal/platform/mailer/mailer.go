// Package mailer delivers account emails. The log driver is deliberately
// development-only; production configuration requires SMTP.
package mailer

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/d3uceY/Hoardini/backend/internal/config"
)

type Mailer interface {
	SendEmailVerification(ctx context.Context, to, name, token string) error
	SendPasswordReset(ctx context.Context, to, name, token string) error
}

type LogMailer struct {
	logger      *slog.Logger
	frontendURL string
}

func NewLogMailer(logger *slog.Logger, frontendURL string) *LogMailer {
	return &LogMailer{logger: logger, frontendURL: frontendURL}
}

func (m *LogMailer) SendEmailVerification(_ context.Context, to, name, token string) error {
	link := m.frontendURL + "/verify-email?token=" + url.QueryEscape(token)
	m.logger.Warn("development mail: verify email",
		"to", to, "name", name, "link", link)
	return nil
}

func (m *LogMailer) SendPasswordReset(_ context.Context, to, name, token string) error {
	link := m.frontendURL + "/reset-password?token=" + url.QueryEscape(token)
	m.logger.Warn("development mail: reset password",
		"to", to, "name", name, "link", link)
	return nil
}

type SMTPMailer struct {
	cfg         config.MailConfig
	appName     string
	frontendURL string
	from        *mail.Address
}

func NewSMTPMailer(cfg config.MailConfig, appName, frontendURL string) (*SMTPMailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("parse MAIL_FROM: %w", err)
	}
	return &SMTPMailer{cfg: cfg, appName: appName, frontendURL: frontendURL, from: from}, nil
}

func (m *SMTPMailer) SendEmailVerification(ctx context.Context, to, name, token string) error {
	link := m.frontendURL + "/verify-email?token=" + url.QueryEscape(token)
	subject := "Verify your " + m.appName + " email"
	body := "Hi " + name + ",\r\n\r\n" +
		"Confirm your email address by opening this link:\r\n\r\n" +
		link + "\r\n\r\n" +
		"If you did not create an account, you can ignore this email.\r\n"
	return m.send(ctx, to, subject, body)
}

func (m *SMTPMailer) SendPasswordReset(ctx context.Context, to, name, token string) error {
	link := m.frontendURL + "/reset-password?token=" + url.QueryEscape(token)
	subject := "Reset your " + m.appName + " password"
	body := "Hi " + name + ",\r\n\r\n" +
		"Reset your password by opening this link:\r\n\r\n" +
		link + "\r\n\r\n" +
		"This link expires soon. If you did not request a reset, you can ignore this email.\r\n"
	return m.send(ctx, to, subject, body)
}

func (m *SMTPMailer) send(ctx context.Context, to, subject, body string) error {
	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("parse recipient: %w", err)
	}
	if strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid email subject")
	}

	address := net.JoinHostPort(m.cfg.SMTPHost, fmt.Sprint(m.cfg.SMTPPort))
	dialer := net.Dialer{Timeout: m.cfg.Timeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("dial smtp: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(m.cfg.Timeout))

	client, err := smtp.NewClient(conn, m.cfg.SMTPHost)
	if err != nil {
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: m.cfg.SMTPHost, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("start smtp tls: %w", err)
		}
	} else if m.cfg.SMTPTLS {
		return errors.New("smtp server does not support STARTTLS")
	}

	if m.cfg.SMTPUsername != "" {
		auth := smtp.PlainAuth("", m.cfg.SMTPUsername, m.cfg.SMTPPassword, m.cfg.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp authenticate: %w", err)
		}
	}
	if err := client.Mail(m.from.Address); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(recipient.Address); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := writer.Write(m.message(recipient, subject, body)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write smtp message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("close smtp message: %w", err)
	}
	return client.Quit()
}

func (m *SMTPMailer) message(to *mail.Address, subject, body string) []byte {
	idBytes := make([]byte, 16)
	_, _ = rand.Read(idBytes)
	messageID := "<" + hex.EncodeToString(idBytes) + "@" + m.cfg.SMTPHost + ">"
	headers := []string{
		"From: " + m.from.String(),
		"To: " + to.String(),
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"Message-ID: " + messageID,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: 8bit",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + body)
}
