package channel

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/masion/textai/internal/id"
	"github.com/masion/textai/internal/model"
)

// smsHTTP is a dedicated client so a slow provider never stalls a caller.
var smsHTTP = &http.Client{Timeout: 15 * time.Second}

// SendSMS delivers one text message through the configured provider and
// returns the provider's message id. secret is the credential that matches the
// provider: the Twilio auth token or the Aliyun access key secret.
func SendSMS(ctx context.Context, cfg model.SMSChannelConfig, secret, to, body string) (string, error) {
	to = strings.TrimSpace(to)
	if to == "" {
		return "", fmt.Errorf("sms recipient is required")
	}
	switch cfg.Provider {
	case model.SMSProviderTwilio:
		return sendTwilio(ctx, cfg, secret, to, body)
	case model.SMSProviderAliyun:
		return sendAliyun(ctx, cfg, secret, to, body)
	default:
		return "", fmt.Errorf("unknown sms provider %q", cfg.Provider)
	}
}

// ------------------------------------------------------------------- twilio

func sendTwilio(ctx context.Context, cfg model.SMSChannelConfig, authToken, to, body string) (string, error) {
	if strings.TrimSpace(cfg.AccountSID) == "" || strings.TrimSpace(cfg.FromNumber) == "" {
		return "", fmt.Errorf("twilio account sid and from number are required")
	}
	endpoint := "https://api.twilio.com/2010-04-01/Accounts/" + url.PathEscape(cfg.AccountSID) + "/Messages.json"
	form := url.Values{}
	form.Set("From", cfg.FromNumber)
	form.Set("To", to)
	form.Set("Body", body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(cfg.AccountSID, authToken)

	resp, err := smsHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("twilio rejected the message (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		SID string `json:"sid"`
	}
	_ = json.Unmarshal(raw, &parsed)
	return parsed.SID, nil
}

// VerifyTwilioSignature checks the X-Twilio-Signature header: an HMAC-SHA1 of
// the request URL followed by every posted parameter (sorted by name),
// base64-encoded with the account auth token as the key.
func VerifyTwilioSignature(authToken, fullURL string, params url.Values, signature string) bool {
	if authToken == "" || signature == "" {
		return false
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(fullURL)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(params.Get(k))
	}
	mac := hmac.New(sha1.New, []byte(authToken))
	mac.Write([]byte(b.String()))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// ------------------------------------------------------------------- aliyun

// sendAliyun delivers through the Aliyun SMS API. Aliyun is template based, so
// the operator's template must declare a single `${content}` variable; the
// agent's text is passed as that variable.
func sendAliyun(ctx context.Context, cfg model.SMSChannelConfig, secret, to, body string) (string, error) {
	if strings.TrimSpace(cfg.AccessKeyID) == "" || strings.TrimSpace(cfg.SignName) == "" || strings.TrimSpace(cfg.TemplateCode) == "" {
		return "", fmt.Errorf("aliyun access key id, sign name and template code are required")
	}
	params := map[string]string{
		"Action":           "SendSms",
		"Version":          "2017-05-25",
		"RegionId":         "cn-hangzhou",
		"PhoneNumbers":     to,
		"SignName":         cfg.SignName,
		"TemplateCode":     cfg.TemplateCode,
		"TemplateParam":    `{"content":` + jsonString(body) + `}`,
		"AccessKeyId":      cfg.AccessKeyID,
		"Format":           "JSON",
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   id.New("nonce"),
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	params["Signature"] = aliyunSign(params, secret)

	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://dysmsapi.aliyuncs.com/", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := smsHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	var parsed struct {
		Code    string `json:"Code"`
		Message string `json:"Message"`
		BizID   string `json:"BizId"`
	}
	_ = json.Unmarshal(raw, &parsed)
	if parsed.Code != "OK" {
		return "", fmt.Errorf("aliyun rejected the message: %s %s", parsed.Code, parsed.Message)
	}
	return parsed.BizID, nil
}

// aliyunSign computes the RPC-style HMAC-SHA1 signature Aliyun expects.
func aliyunSign(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var q strings.Builder
	for i, k := range keys {
		if i > 0 {
			q.WriteString("&")
		}
		q.WriteString(percentEncode(k))
		q.WriteString("=")
		q.WriteString(percentEncode(params[k]))
	}
	stringToSign := "POST&" + percentEncode("/") + "&" + percentEncode(q.String())
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// percentEncode is Aliyun's RFC 3986 variant: it escapes `*` and uses `%20`
// rather than `+`, matching Java's URLEncoder tweaks.
func percentEncode(s string) string {
	e := url.QueryEscape(s)
	e = strings.ReplaceAll(e, "+", "%20")
	e = strings.ReplaceAll(e, "*", "%2A")
	e = strings.ReplaceAll(e, "%7E", "~")
	return e
}

func jsonString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimRight(buf.String(), "\n")
}

// ---------------------------------------------------------------- inbound

// TwilioInbound is the parsed body of a Twilio webhook callback.
type TwilioInbound struct {
	From       string
	Body       string
	MessageSID string
}

// ParseTwilioInbound reads the form fields Twilio posts for an incoming SMS.
func ParseTwilioInbound(form url.Values) TwilioInbound {
	return TwilioInbound{
		From:       strings.TrimSpace(form.Get("From")),
		Body:       strings.TrimSpace(form.Get("Body")),
		MessageSID: strings.TrimSpace(form.Get("MessageSid")),
	}
}

// AliyunInbound is the parsed body of an Aliyun inbound (upstream) SMS
// callback. Aliyun posts JSON, though some deployments use query parameters.
type AliyunInbound struct {
	From      string
	Body      string
	MessageID string
}

// ParseAliyunInbound reads an upstream SMS from either a JSON body or query
// parameters, tolerating the field-name variants Aliyun uses.
func ParseAliyunInbound(body []byte, query url.Values) AliyunInbound {
	out := AliyunInbound{}
	if len(body) > 0 {
		var m map[string]string
		if err := json.Unmarshal(body, &m); err == nil {
			out.From = firstNonEmpty(m["phone_number"], m["PhoneNumber"], m["from"], m["From"])
			out.Body = firstNonEmpty(m["content"], m["Content"], m["body"], m["Body"])
			out.MessageID = firstNonEmpty(m["message_id"], m["MessageId"], m["sms_message_id"])
		}
	}
	if out.From == "" {
		out.From = firstNonEmpty(query.Get("phone_number"), query.Get("PhoneNumber"), query.Get("from"))
	}
	if out.Body == "" {
		out.Body = firstNonEmpty(query.Get("content"), query.Get("Content"), query.Get("body"))
	}
	if out.MessageID == "" {
		out.MessageID = firstNonEmpty(query.Get("message_id"), query.Get("MessageId"))
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// NormalizePhone keeps the digits and a leading + so the same number always
// resolves to one visitor, whatever separator the provider uses.
func NormalizePhone(raw string) string {
	raw = strings.TrimSpace(raw)
	var b strings.Builder
	for i, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}
