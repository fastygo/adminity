package app

import (
	"bufio"
	"context"
	"encoding/base64"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/mail"
)

type caughtSMTPMessage struct {
	From     string
	To       []string
	AuthUser string
	AuthPass string
	Data     string
}

func startLocalSMTPCatcher(t *testing.T) (host string, port int, caught func() []caughtSMTPMessage, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen smtp catcher: %v", err)
	}
	var (
		mu   sync.Mutex
		msgs []caughtSMTPMessage
	)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				w := bufio.NewWriter(c)
				send := func(line string) {
					_, _ = w.WriteString(line + "\r\n")
					_ = w.Flush()
				}
				send("220 localhost ESMTP catcher")
				var cur caughtSMTPMessage
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					cmd := strings.TrimRight(line, "\r\n")
					upper := strings.ToUpper(cmd)
					switch {
					case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
						send("250-localhost")
						send("250 AUTH PLAIN")
					case strings.HasPrefix(upper, "AUTH PLAIN "):
						raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(cmd[len("AUTH PLAIN "):]))
						parts := strings.Split(string(raw), "\x00")
						if len(parts) >= 3 {
							cur.AuthUser = parts[1]
							cur.AuthPass = parts[2]
						}
						send("235 Authentication succeeded")
					case strings.HasPrefix(upper, "MAIL FROM:"):
						cur.From = strings.Trim(strings.TrimSpace(cmd[len("MAIL FROM:"):]), "<>")
						send("250 OK")
					case strings.HasPrefix(upper, "RCPT TO:"):
						cur.To = append(cur.To, strings.Trim(strings.TrimSpace(cmd[len("RCPT TO:"):]), "<>"))
						send("250 OK")
					case upper == "DATA":
						send("354 End data with <CR><LF>.<CR><LF>")
						var body strings.Builder
						for {
							dl, err := r.ReadString('\n')
							if err != nil {
								return
							}
							trimmed := strings.TrimRight(dl, "\r\n")
							if trimmed == "." {
								break
							}
							body.WriteString(trimmed)
							body.WriteString("\n")
						}
						cur.Data = body.String()
						mu.Lock()
						msgs = append(msgs, cur)
						mu.Unlock()
						cur = caughtSMTPMessage{}
						send("250 OK queued")
					case upper == "QUIT":
						send("221 Bye")
						return
					default:
						send("250 OK")
					}
				}
			}(conn)
		}
	}()
	tcpAddr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", tcpAddr.Port, func() []caughtSMTPMessage {
			mu.Lock()
			defer mu.Unlock()
			return append([]caughtSMTPMessage(nil), msgs...)
		}, func() {
			_ = ln.Close()
		}
}

func TestSMTPTransportDeliversToLocalCatcher(t *testing.T) {
	host, port, caught, closeCatcher := startLocalSMTPCatcher(t)
	defer closeCatcher()

	envMap := map[string]string{
		"MAIL_MAILER":       "smtp",
		"MAIL_HOST":         host,
		"MAIL_PORT":         strings.TrimSpace(net.JoinHostPort("", "")),
		"MAIL_USERNAME":     "mailer",
		"MAIL_PASSWORD":     "s3cret",
		"MAIL_ENCRYPTION":   "none",
		"MAIL_FROM_ADDRESS": "ops@adminity.test",
		"MAIL_FROM_NAME":    "Adminity Ops",
	}
	cfg := LoadSMTPConfigFromEnv(func(k string) string { return envMap[k] })
	cfg.Port = port
	if cfg.Mailer != "smtp" {
		t.Fatalf("expected mailer=smtp, got %q", cfg.Mailer)
	}
	tr := NewSMTPTransport(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := tr.Send(ctx, &mail.Email{
		To:      []mail.Address{{Name: "Alex", Email: "alex@example.test"}},
		Subject: "Password reset",
		Text:    "Reset code: 482910",
		HTML:    "<p>Reset code: <b>482910</b></p>",
	})
	if err != nil {
		t.Fatalf("SMTP Send failed: %v", err)
	}

	got := caught()
	if len(got) != 1 {
		t.Fatalf("expected 1 caught email, got %d", len(got))
	}
	m := got[0]
	if m.From != "ops@adminity.test" {
		t.Fatalf("expected From ops@adminity.test, got %q", m.From)
	}
	if len(m.To) != 1 || m.To[0] != "alex@example.test" {
		t.Fatalf("unexpected recipients: %v", m.To)
	}
	if m.AuthUser != "mailer" || m.AuthPass != "s3cret" {
		t.Fatalf("unexpected SMTP auth credentials: user=%q", m.AuthUser)
	}
	if !strings.Contains(m.Data, "Subject: Password reset") || !strings.Contains(m.Data, "482910") {
		t.Fatalf("unexpected SMTP DATA payload: %s", m.Data)
	}
}

func TestLoadSMTPConfigDefaultsToLogInDev(t *testing.T) {
	cfg := LoadSMTPConfigFromEnv(func(string) string { return "" })
	if cfg.Mailer != "log" {
		t.Fatalf("expected default mailer=log when MAIL_HOST is unset, got %q", cfg.Mailer)
	}
}
