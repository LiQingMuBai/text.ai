package channel

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/masion/textai/internal/model"
)

const (
	imapDialTimeout = 15 * time.Second
	imapMaxMessages = 50
)

// imapLiteral matches the `{n}` size marker that precedes a literal block in
// an IMAP response line.
var imapLiteral = regexp.MustCompile(`\{(\d+)\}$`)

// FetchUnseen connects to the operator's mailbox over IMAP and returns up to
// limit messages that are still flagged unread, marking each one \Seen so a
// later poll never sees it again. The mailbox itself is therefore the source
// of truth for de-duplication.
func FetchUnseen(cfg model.EmailChannelConfig, password string, limit int) ([]InboundEmail, error) {
	host := strings.TrimSpace(cfg.IMAPHost)
	if host == "" {
		return nil, fmt.Errorf("imap host is not configured")
	}
	if limit <= 0 || limit > imapMaxMessages {
		limit = imapMaxMessages
	}

	ic, err := dialIMAP(cfg, password)
	if err != nil {
		return nil, err
	}
	defer ic.close()

	if _, err := ic.command("SELECT " + quote("INBOX")); err != nil {
		return nil, fmt.Errorf("imap select: %w", err)
	}

	lines, err := ic.command("UID SEARCH UNSEEN")
	if err != nil {
		return nil, fmt.Errorf("imap search: %w", err)
	}
	uids := parseSearchUIDs(lines)
	if len(uids) == 0 {
		return nil, nil
	}
	if len(uids) > limit {
		uids = uids[:limit]
	}

	out := make([]InboundEmail, 0, len(uids))
	for _, uid := range uids {
		lines, err := ic.command(fmt.Sprintf("UID FETCH %d (BODY.PEEK[])", uid))
		if err != nil {
			return out, fmt.Errorf("imap fetch %d: %w", uid, err)
		}
		raw := literalOf(lines)
		if raw == nil {
			continue
		}
		email, err := parseEmail(raw)
		if err != nil {
			continue
		}
		// Mark seen regardless of parse result so a permanently malformed
		// message does not wedge the poller.
		if _, err := ic.command(fmt.Sprintf("UID STORE %d +FLAGS.SILENT (\\Seen)", uid)); err != nil {
			return out, fmt.Errorf("imap store %d: %w", uid, err)
		}
		out = append(out, email)
	}
	return out, nil
}

// imapLine is one response line, carrying its literal block when the line
// introduced one.
type imapLine struct {
	text    string
	literal []byte
}

type imapClient struct {
	conn net.Conn
	r    *bufio.Reader
	tag  int
}

func dialIMAP(cfg model.EmailChannelConfig, password string) (*imapClient, error) {
	host := strings.TrimSpace(cfg.IMAPHost)
	addr := net.JoinHostPort(host, strconv.Itoa(imapPort(cfg)))
	tlsCfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	var err error
	if imapImplicitTLS(cfg) {
		conn, err = tls.DialWithDialer(&net.Dialer{Timeout: imapDialTimeout}, "tcp", addr, tlsCfg)
	} else {
		conn, err = net.DialTimeout("tcp", addr, imapDialTimeout)
	}
	if err != nil {
		return nil, err
	}
	ic := &imapClient{conn: conn, r: bufio.NewReader(conn)}

	// The server speaks first; a missing greeting means the connection is not
	// usable.
	if _, err := ic.readLine(); err != nil {
		ic.close()
		return nil, fmt.Errorf("imap greeting: %w", err)
	}

	if !imapImplicitTLS(cfg) {
		// Opportunistically upgrade: the operator almost always wants STARTTLS
		// on 143, and a server that does not offer it is left as-is.
		if _, err := ic.command("STARTTLS"); err == nil {
			tlsConn := tls.Client(conn, tlsCfg)
			if err := tlsConn.Handshake(); err != nil {
				ic.close()
				return nil, fmt.Errorf("imap starttls: %w", err)
			}
			ic.conn = tlsConn
			ic.r = bufio.NewReader(tlsConn)
		}
	}

	if _, err := ic.command("LOGIN " + quote(cfg.IMAPUser) + " " + quote(password)); err != nil {
		ic.close()
		return nil, fmt.Errorf("imap login: %w", err)
	}
	return ic, nil
}

func (ic *imapClient) close() {
	if ic.conn == nil {
		return
	}
	_, _ = fmt.Fprintf(ic.conn, "%s LOGOUT\r\n", ic.nextTag())
	_ = ic.conn.Close()
}

func (ic *imapClient) nextTag() string {
	ic.tag++
	return "a" + strconv.Itoa(ic.tag)
}

func (ic *imapClient) readLine() (string, error) {
	line, err := ic.r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// command sends a tagged command and reads until its tagged completion line.
// Untagged lines and any literal blocks seen along the way are returned; a
// non-OK completion becomes an error.
func (ic *imapClient) command(cmd string) ([]imapLine, error) {
	tag := ic.nextTag()
	if _, err := fmt.Fprintf(ic.conn, "%s %s\r\n", tag, cmd); err != nil {
		return nil, err
	}
	var out []imapLine
	for {
		line, err := ic.readLine()
		if err != nil {
			return out, err
		}
		if m := imapLiteral.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			buf := make([]byte, n)
			if _, err := io.ReadFull(ic.r, buf); err != nil {
				return out, err
			}
			_, _ = ic.readLine() // trailing CRLF after the literal
			out = append(out, imapLine{text: line, literal: buf})
			continue
		}
		out = append(out, imapLine{text: line})
		if strings.HasPrefix(line, tag+" ") {
			if !strings.Contains(line, " OK") {
				return out, fmt.Errorf("%s", strings.TrimSpace(line))
			}
			return out, nil
		}
	}
}

func imapPort(cfg model.EmailChannelConfig) int {
	if cfg.IMAPPort > 0 {
		return cfg.IMAPPort
	}
	if imapImplicitTLS(cfg) {
		return 993
	}
	return 143
}

// imapImplicitTLS reports whether the mailbox expects a TLS handshake from the
// first byte. Port 143 speaks STARTTLS instead.
func imapImplicitTLS(cfg model.EmailChannelConfig) bool {
	if cfg.IMAPPort == 143 {
		return false
	}
	return cfg.IMAPPort == 0 || cfg.IMAPPort == 993
}

// parseSearchUIDs pulls the message ids out of a `* SEARCH n n n` response.
func parseSearchUIDs(lines []imapLine) []int {
	for _, line := range lines {
		if !strings.HasPrefix(line.text, "* SEARCH") {
			continue
		}
		fields := strings.Fields(line.text)
		uids := make([]int, 0, len(fields))
		for _, f := range fields[2:] {
			if n, err := strconv.Atoi(f); err == nil {
				uids = append(uids, n)
			}
		}
		return uids
	}
	return nil
}

func literalOf(lines []imapLine) []byte {
	for _, line := range lines {
		if line.literal != nil {
			return line.literal
		}
	}
	return nil
}

// quote renders an IMAP quoted string, escaping backslash and double quote.
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(s) + `"`
}
