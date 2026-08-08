package mailer

import (
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
)

type Mailer struct {
	host  string
	port  int
	user  string
	pass  string
	from  string
	owner string
	log   *slog.Logger
}

func New(host string, port int, user, pass, from, owner string, log *slog.Logger) *Mailer {
	return &Mailer{host: host, port: port, user: user, pass: pass, from: from, owner: owner, log: log}
}

func (m *Mailer) enabled() bool {
	return m.host != "" && m.user != "" && m.pass != ""
}

func (m *Mailer) send(to, subject, html, replyTo string) error {
	if !m.enabled() {
		m.log.Warn("mail skipped: smtp not configured", slog.String("to", to), slog.String("subject", subject))
		return nil
	}

	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s\r\n", m.from)
	fmt.Fprintf(&msg, "To: %s\r\n", to)
	fmt.Fprintf(&msg, "Subject: %s\r\n", subject)
	if replyTo != "" {
		fmt.Fprintf(&msg, "Reply-To: %s\r\n", replyTo)
	}
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n")
	msg.WriteString(html)

	addr := fmt.Sprintf("%s:%d", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)

	if err := smtp.SendMail(addr, auth, m.user, []string{to}, []byte(msg.String())); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}

func (m *Mailer) SendVerification(email, username, code string) error {
	html := fmt.Sprintf(
		`<p>Hello <strong>%s</strong>,</p><p>Your verification code is: <strong>%s</strong></p><p>This code will expire in 10 minutes.</p>`,
		username, code,
	)
	return m.send(email, "StudySprout Verification Code", html, "")
}

func (m *Mailer) SendPasswordReset(username, email, link string) error {
	html := fmt.Sprintf(
		`<p>Hello <strong>%s</strong>,</p><p>Click <a href="%s">here</a> to reset your password. This link is valid for 15 minutes.</p>`,
		username, link,
	)
	return m.send(email, "Reset your password", html, "")
}

type FeedbackEntry struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (m *Mailer) SendFeedback(fromEmail string, entries []FeedbackEntry) error {
	if m.owner == "" {
		m.log.Warn("feedback mail skipped: owner email not configured")
		return nil
	}

	var body strings.Builder
	fmt.Fprintf(&body, "<p><strong>From user:</strong> %s</p>", fromEmail)
	for _, e := range entries {
		fmt.Fprintf(&body, "<p><strong>%s:</strong></p><p>%s</p><hr/>", e.Type, e.Message)
	}
	return m.send(m.owner, "User Feedback", body.String(), fromEmail)
}
