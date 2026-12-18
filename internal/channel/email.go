// Package channel implements the native delivery transports behind TextAI's
// non-web chat channels: outbound SMTP and inbound IMAP for email, and the
// HTTP APIs of the SMS providers. Nothing here talks to the database or the
// hub; the service layer owns configuration and orchestration.
package channel

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// InboundEmail is one received message reduced to what a chat conversation
// needs.
type InboundEmail struct {
	From      string
	Name      string
	Subject   string
	Body      string
	MessageID string
}

// SendEmail delivers one plain-text message through the operator's SMTP
// account. The transport security follows cfg.SMTPMode (plain / starttls /
// tls). It is a blocking call; callers run it off the request path.
func SendEmail(cfg model.EmailChannelConfig, password, to, subject, body string) error {
	from := strings.TrimSpace(cfg.FromAddress)
	if from == "" {
		from = strings.TrimSpace(cfg.SMTPUser)
	}
	to = strings.TrimSpace(to)
	if strings.TrimSpace(cfg.SMTPHost) == "" || from == "" || to == "" {
		return fmt.Errorf("email channel is not fully configured")
	}

	host := strings.TrimSpace(cfg.SMTPHost)
	addr := net.JoinHostPort(host, strconv.Itoa(smtpPort(cfg)))
	tlsCfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}

	var c *smtp.Client
	var err error
	if cfg.SMTPMode == model.MailModeTLS {
		conn, derr := tls.Dial("tcp", addr, tlsCfg)
		if derr != nil {
			return derr
		}
		c, err = smtp.NewClient(conn, host)
	} else {
		c, err = smtp.Dial(addr)
		if err == nil && cfg.SMTPMode == model.MailModeStartTLS {
			if ok, _ := c.Extension("STARTTLS"); !ok {
				_ = c.Close()
				return fmt.Errorf("smtp server does not offer STARTTLS")
			}
			err = c.StartTLS(tlsCfg)
		}
	}
	if err != nil {
		return err
	}
	defer c.Close()

	if strings.TrimSpace(cfg.SMTPUser) != "" {
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(plainAuth{user: cfg.SMTPUser, pass: password}); err != nil {
				return err
			}
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(buildEmail(cfg, from, to, subject, body))); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// plainAuth is a minimal SASL PLAIN implementation. Unlike smtp.PlainAuth it
// does not refuse to send credentials over an unencrypted link: the operator
// chooses the transport explicitly, and some internal relays only accept auth
// on port 25.
type plainAuth struct{ user, pass string }

func (a plainAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.user + "\x00" + a.pass), nil
}

func (a plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, fmt.Errorf("unexpected smtp auth challenge")
	}
	return nil, nil
}

func smtpPort(cfg model.EmailChannelConfig) int {
	if cfg.SMTPPort > 0 {
		return cfg.SMTPPort
	}
	switch cfg.SMTPMode {
	case model.MailModeTLS:
		return 465
	case model.MailModePlain:
		return 25
	default:
		return 587
	}
}

// buildEmail renders a UTF-8 plain-text message with the headers a mail client
// needs to thread and display it.
func buildEmail(cfg model.EmailChannelConfig, from, to, subject, body string) string {
	name := strings.TrimSpace(cfg.FromName)
	if name == "" {
		name = from
	}
	domain := "textai.local"
	if i := strings.LastIndex(from, "@"); i >= 0 && i+1 < len(from) {
		domain = from[i+1:]
	}
	var b strings.Builder
	b.WriteString("From: " + encodeAddress(name, from) + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("Message-ID: <" + id.New("mail") + "@" + domain + ">\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(base64Wrap(body))
	return b.String()
}

// encodeAddress renders `Name <addr>` with an RFC 2047 encoded display name so
// non-ASCII names survive the wire.
func encodeAddress(name, addr string) string {
	if strings.TrimSpace(name) == "" || strings.EqualFold(name, addr) {
		return addr
	}
	return mime.QEncoding.Encode("utf-8", name) + " <" + addr + ">"
}

// base64Wrap encodes body as base64 folded into 76-column lines, which is what
// RFC 2045 asks of a Content-Transfer-Encoding: base64 body.
func base64Wrap(body string) string {
	enc := base64.StdEncoding.EncodeToString([]byte(body))
	var b strings.Builder
	for len(enc) > 76 {
		b.WriteString(enc[:76])
		b.WriteString("\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc)
	b.WriteString("\r\n")
	return b.String()
}

// parseEmail reduces a raw RFC 822 message to an InboundEmail, decoding RFC
// 2047 headers and walking a multipart body for its text part.
func parseEmail(raw []byte) (InboundEmail, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return InboundEmail{}, err
	}
	out := InboundEmail{MessageID: strings.Trim(strings.TrimSpace(msg.Header.Get("Message-Id")), "<>")}
	if addrs, err := msg.Header.AddressList("From"); err == nil && len(addrs) > 0 {
		out.From = strings.ToLower(strings.TrimSpace(addrs[0].Address))
		out.Name = decodeHeader(addrs[0].Name)
	}
	if out.From == "" {
		out.From = strings.ToLower(strings.TrimSpace(msg.Header.Get("From")))
	}
	out.Subject = decodeHeader(msg.Header.Get("Subject"))
	out.Body = extractText(textproto.MIMEHeader(msg.Header), msg.Body)
	return out, nil
}

func decodeHeader(value string) string {
	if value == "" {
		return ""
	}
	if decoded, err := new(mime.WordDecoder).DecodeHeader(value); err == nil {
		return strings.TrimSpace(decoded)
	}
	return strings.TrimSpace(value)
}

// extractText walks a MIME entity and returns its readable text, preferring
// text/plain over text/html across the parts of a multipart body.
func extractText(h textproto.MIMEHeader, r io.Reader) string {
	mediatype, params, err := mime.ParseMediaType(h.Get("Content-Type"))
	if err != nil {
		mediatype = "text/plain"
	}
	if strings.HasPrefix(mediatype, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			return ""
		}
		mr := multipart.NewReader(r, boundary)
		var plainText, htmlText string
		for {
			part, err := mr.NextPart()
			if err != nil {
				break
			}
			partType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
			switch {
			case strings.HasPrefix(partType, "text/plain") && plainText == "":
				plainText = extractText(part.Header, part)
			case strings.HasPrefix(partType, "text/html") && htmlText == "":
				htmlText = extractText(part.Header, part)
			default:
				_ = extractText(part.Header, part) // drain nested multiparts
			}
		}
		if plainText != "" {
			return plainText
		}
		return stripHTML(htmlText)
	}

	raw, _ := io.ReadAll(io.LimitReader(r, 1<<20))
	decoded := decodeTransfer(h.Get("Content-Transfer-Encoding"), raw)
	if strings.HasPrefix(mediatype, "text/html") {
		return stripHTML(string(decoded))
	}
	return strings.TrimSpace(string(decoded))
}

func decodeTransfer(encoding string, raw []byte) []byte {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "base64":
		cleaned := strings.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, string(raw))
		if decoded, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
			return decoded
		}
	case "quoted-printable":
		if decoded, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(raw))); err == nil {
			return decoded
		}
	}
	return raw
}

var htmlTag = regexp.MustCompile(`(?s)<[^>]*>`)

// stripHTML turns a crude HTML body into readable text: tags are dropped,
// entities unescaped and runs of blank lines collapsed.
func stripHTML(s string) string {
	if s == "" {
		return ""
	}
	text := htmlTag.ReplaceAllString(s, " ")
	text = html.UnescapeString(text)
	text = regexp.MustCompile(`[ \t]+`).ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}
