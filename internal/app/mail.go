package app

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/mail"
)

// SMTPConfig holds 12-factor SMTP settings loaded from environment variables.
type SMTPConfig struct {
	Mailer      string // "smtp" or "log"
	Host        string
	Port        int
	Username    string
	Password    string
	Encryption  string // "none", "starttls", "tls"
	FromAddress string
	FromName    string
	Timeout     time.Duration
}

// LoadSMTPConfigFromEnv reads standard 12-factor mail settings from getenv.
// When MAIL_HOST is set and MAIL_MAILER is empty, it defaults to "smtp";
// otherwise it defaults to "log" (suitable for local development).
func LoadSMTPConfigFromEnv(getenv func(string) string) SMTPConfig {
	get := func(k, def string) string {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			return v
		}
		return def
	}
	host := get("MAIL_HOST", get("SMTP_HOST", ""))
	defaultMailer := "log"
	if host != "" {
		defaultMailer = "smtp"
	}
	mailer := strings.ToLower(get("MAIL_MAILER", defaultMailer))
	port := 587
	if raw := get("MAIL_PORT", get("SMTP_PORT", "")); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil && p > 0 {
			port = p
		}
	}
	enc := strings.ToLower(get("MAIL_ENCRYPTION", get("SMTP_ENCRYPTION", "")))
	if enc == "" {
		switch port {
		case 465:
			enc = "tls"
		case 25, 1025:
			enc = "none"
		default:
			enc = "starttls"
		}
	}
	return SMTPConfig{
		Mailer:      mailer,
		Host:        host,
		Port:        port,
		Username:    get("MAIL_USERNAME", get("SMTP_USERNAME", "")),
		Password:    getenv("MAIL_PASSWORD"),
		Encryption:  enc,
		FromAddress: get("MAIL_FROM_ADDRESS", "noreply@localhost"),
		FromName:    get("MAIL_FROM_NAME", "Adminity"),
		Timeout:     15 * time.Second,
	}
}

// SMTPTransport delivers rendered Laravel Go emails over SMTP.
type SMTPTransport struct {
	cfg SMTPConfig
}

// NewSMTPTransport creates an SMTP mail.Transport for cfg.
func NewSMTPTransport(cfg SMTPConfig) *SMTPTransport {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	return &SMTPTransport{cfg: cfg}
}

// Send delivers email using the configured SMTP server.
func (t *SMTPTransport) Send(ctx context.Context, email *mail.Email) error {
	if email == nil {
		return nil
	}
	if strings.TrimSpace(t.cfg.Host) == "" {
		return fmt.Errorf("smtp: MAIL_HOST is required")
	}
	from := strings.TrimSpace(email.From.Email)
	if from == "" {
		from = t.cfg.FromAddress
	}
	if from == "" {
		from = "noreply@localhost"
	}
	recipients := make([]string, 0, len(email.To)+len(email.CC)+len(email.BCC))
	for _, a := range email.To {
		if e := strings.TrimSpace(a.Email); e != "" {
			recipients = append(recipients, e)
		}
	}
	for _, a := range email.CC {
		if e := strings.TrimSpace(a.Email); e != "" {
			recipients = append(recipients, e)
		}
	}
	for _, a := range email.BCC {
		if e := strings.TrimSpace(a.Email); e != "" {
			recipients = append(recipients, e)
		}
	}
	if len(recipients) == 0 {
		return fmt.Errorf("smtp: at least one recipient is required")
	}

	addr := net.JoinHostPort(t.cfg.Host, strconv.Itoa(t.cfg.Port))
	dialer := &net.Dialer{Timeout: t.cfg.Timeout}
	var (
		conn net.Conn
		err  error
	)
	if t.cfg.Encryption == "tls" || t.cfg.Encryption == "smtps" {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config:    &tls.Config{ServerName: t.cfg.Host, MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("smtp dial %s: %w", addr, err)
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(t.cfg.Timeout))
	}

	client, err := smtp.NewClient(conn, t.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	if t.cfg.Encryption == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: t.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("smtp starttls: %w", err)
			}
		}
	}
	if t.cfg.Username != "" {
		auth := smtp.PlainAuth("", t.cfg.Username, t.cfg.Password, t.cfg.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	for _, rcpt := range recipients {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp RCPT TO %s: %w", rcpt, err)
		}
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	msg := buildRFC5322Message(from, t.cfg.FromName, email)
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return fmt.Errorf("smtp write body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp close data: %w", err)
	}
	return client.Quit()
}

func formatAddr(name, addr string) string {
	if strings.TrimSpace(name) == "" {
		return "<" + addr + ">"
	}
	return fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", name), addr)
}

func buildRFC5322Message(fromAddr, defaultFromName string, email *mail.Email) []byte {
	var b bytes.Buffer
	fromName := email.From.Name
	if fromName == "" {
		fromName = defaultFromName
	}
	fmt.Fprintf(&b, "From: %s\r\n", formatAddr(fromName, fromAddr))
	if len(email.To) > 0 {
		tos := make([]string, 0, len(email.To))
		for _, a := range email.To {
			tos = append(tos, formatAddr(a.Name, a.Email))
		}
		fmt.Fprintf(&b, "To: %s\r\n", strings.Join(tos, ", "))
	}
	if len(email.CC) > 0 {
		ccs := make([]string, 0, len(email.CC))
		for _, a := range email.CC {
			ccs = append(ccs, formatAddr(a.Name, a.Email))
		}
		fmt.Fprintf(&b, "Cc: %s\r\n", strings.Join(ccs, ", "))
	}
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", email.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "MIME-Version: 1.0\r\n")
	for k, v := range email.Headers {
		fmt.Fprintf(&b, "%s: %s\r\n", k, v)
	}
	if email.HTML != "" && email.Text != "" {
		boundary := "adminity-alt-boundary"
		fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)
		fmt.Fprintf(&b, "--%s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", boundary, email.Text)
		fmt.Fprintf(&b, "--%s\r\nContent-Type: text/html; charset=utf-8\r\n\r\n%s\r\n", boundary, email.HTML)
		fmt.Fprintf(&b, "--%s--\r\n", boundary)
	} else if email.HTML != "" {
		fmt.Fprintf(&b, "Content-Type: text/html; charset=utf-8\r\n\r\n%s\r\n", email.HTML)
	} else {
		fmt.Fprintf(&b, "Content-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", email.Text)
	}
	return b.Bytes()
}

// configureMail registers both the dev log transport and the 12-factor SMTP transport
// on opts, selecting SMTP when MAIL_MAILER=smtp or MAIL_HOST is set.
func configureMail(opts *laravel.Options, dataDir string) {
	if opts.Mailers == nil {
		opts.Mailers = map[string]mail.Transport{}
	}
	if _, ok := opts.Mailers["log"]; !ok {
		opts.Mailers["log"] = &fileMailTransport{path: env("ADMINITY_MAIL_LOG", filepath.Join(dataDir, "mail.log"))}
	}
	smtpCfg := LoadSMTPConfigFromEnv(os.Getenv)
	opts.Mailers["smtp"] = NewSMTPTransport(smtpCfg)

	prevCfg := opts.Configure
	opts.Configure = func(cfg *config.Config, e *config.Env) {
		if prevCfg != nil {
			prevCfg(cfg, e)
		}
		cfg.Mail.Mailer = smtpCfg.Mailer
		if smtpCfg.FromAddress != "" {
			cfg.Mail.FromAddress = smtpCfg.FromAddress
		}
		if smtpCfg.FromName != "" {
			cfg.Mail.FromName = smtpCfg.FromName
		}
	}
}
