package tingee

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL       string
	ClientID      string
	SecretToken   string
	WebhookSecret string
	MerchantID    int64
	HTTPClient    *http.Client
}

type SignedPayload struct {
	Timestamp string
	Signature string
	BodyStr   string
}

type APIResponse struct {
	OK       bool            `json:"ok"`
	HTTPCode int             `json:"httpCode"`
	Code     string          `json:"code"`
	Message  string          `json:"message"`
	Data     json.RawMessage `json:"data"`
}

func NewClient(clientID, secretToken, env string, merchantID int64, webhookSecret string) *Client {
	base := "https://open-api.tingee.vn"
	if strings.EqualFold(strings.TrimSpace(env), "uat") {
		base = "https://uat-open-api.tingee.vn"
	}
	whSecret := strings.TrimSpace(webhookSecret)
	if whSecret == "" {
		whSecret = strings.TrimSpace(secretToken)
	}
	return &Client{
		BaseURL:       base,
		ClientID:      strings.TrimSpace(clientID),
		SecretToken:   strings.TrimSpace(secretToken),
		WebhookSecret: whSecret,
		MerchantID:    merchantID,
		HTTPClient:    &http.Client{Timeout: 25 * time.Second},
	}
}

func (c *Client) UTC7Timestamp(t time.Time) string {
	loc := time.FixedZone("UTC+7", 7*3600)
	if t.IsZero() {
		t = time.Now()
	}
	now := t.In(loc)
	return fmt.Sprintf("%s%03d", now.Format("20060102150405"), now.Nanosecond()/1e6)
}

func (c *Client) MinifyJSON(body any) (string, error) {
	if body == nil {
		return "{}", nil
	}
	if m, ok := body.(map[string]any); ok && len(m) == 0 {
		return "{}", nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		return "", err
	}
	trimmed := strings.TrimRight(buf.String(), "\r\n")
	if trimmed == "" || trimmed == "null" {
		return "{}", nil
	}
	return trimmed, nil
}

func (c *Client) SignRequest(body any, timestamp string) (SignedPayload, error) {
	ts := strings.TrimSpace(timestamp)
	if ts == "" {
		ts = c.UTC7Timestamp(time.Time{})
	}
	bodyStr, err := c.MinifyJSON(body)
	if err != nil {
		return SignedPayload{}, err
	}
	mac := hmac.New(sha512.New, []byte(c.SecretToken))
	mac.Write([]byte(ts + ":" + bodyStr))
	sig := strings.ToLower(hex.EncodeToString(mac.Sum(nil)))
	return SignedPayload{
		Timestamp: ts,
		Signature: sig,
		BodyStr:   bodyStr,
	}, nil
}

func (c *Client) BuildURLValidationResponse(plainToken string) map[string]string {
	mac := hmac.New(sha256.New, []byte(c.WebhookSecret))
	mac.Write([]byte(plainToken))
	return map[string]string{
		"plainToken":     plainToken,
		"encryptedToken": strings.ToLower(hex.EncodeToString(mac.Sum(nil))),
	}
}

func (c *Client) VerifyWebhookSignature(timestamp, rawBody, signature string) bool {
	ts := strings.TrimSpace(timestamp)
	sig := strings.ToLower(strings.TrimSpace(signature))
	if ts == "" || sig == "" {
		return false
	}
	base := []byte(ts + ":" + rawBody)
	seen := map[string]bool{}
	for _, sec := range []string{c.SecretToken, c.WebhookSecret} {
		if sec == "" || seen[sec] {
			continue
		}
		seen[sec] = true
		mac := hmac.New(sha512.New, []byte(sec))
		mac.Write(base)
		expected := strings.ToLower(hex.EncodeToString(mac.Sum(nil)))
		if hmac.Equal([]byte(expected), []byte(sig)) {
			return true
		}
	}
	return false
}

func generateUUIDv4() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (c *Client) Send(method, path string, body map[string]any, query map[string]string) (*APIResponse, error) {
	methodUpper := strings.ToUpper(strings.TrimSpace(method))
	var signBody any
	if methodUpper != http.MethodGet && methodUpper != http.MethodDelete && body != nil {
		copied := make(map[string]any, len(body)+1)
		for k, v := range body {
			copied[k] = v
		}
		if c.MerchantID > 0 {
			if _, exists := copied["merchantId"]; !exists {
				copied["merchantId"] = c.MerchantID
			}
		}
		signBody = copied
	}

	signed, err := c.SignRequest(signBody, "")
	if err != nil {
		return nil, err
	}

	fullURL := strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		q := url.Values{}
		for k, v := range query {
			q.Set(k, v)
		}
		fullURL += "?" + q.Encode()
	}

	var reqBody io.Reader
	if methodUpper != http.MethodGet && methodUpper != http.MethodDelete {
		reqBody = strings.NewReader(signed.BodyStr)
	}

	req, err := http.NewRequest(methodUpper, fullURL, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-client-id", c.ClientID)
	req.Header.Set("x-request-timestamp", signed.Timestamp)
	req.Header.Set("x-signature", signed.Signature)
	req.Header.Set("x-request-id", generateUUIDv4())

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return &APIResponse{
			OK:       false,
			HTTPCode: resp.StatusCode,
			Code:     strconv.Itoa(resp.StatusCode),
			Message:  "Invalid JSON response",
		}, nil
	}

	code := parsed.Code
	if code == "" {
		code = strconv.Itoa(resp.StatusCode)
	}
	return &APIResponse{
		OK:       code == "00",
		HTTPCode: resp.StatusCode,
		Code:     code,
		Message:  parsed.Message,
		Data:     parsed.Data,
	}, nil
}

func (c *Client) CreateVA(payload map[string]any) (*APIResponse, error) {
	body := make(map[string]any, len(payload)+1)
	for k, v := range payload {
		body[k] = v
	}
	body["appType"] = "baas"
	return c.Send(http.MethodPost, "/v1/create-va", body, nil)
}

func (c *Client) ConfirmVA(bankBin, confirmID, otpNumber string) (*APIResponse, error) {
	return c.Send(http.MethodPost, "/v1/confirm-va", map[string]any{
		"bankBin":   bankBin,
		"confirmId": confirmID,
		"otpNumber": otpNumber,
	}, nil)
}

func (c *Client) DeleteVA(bankBin, vaAccountNumber string) (*APIResponse, error) {
	query := map[string]string{
		"bankBin":         bankBin,
		"vaAccountNumber": vaAccountNumber,
	}
	if c.MerchantID > 0 {
		query["merchantId"] = strconv.FormatInt(c.MerchantID, 10)
	}
	return c.Send(http.MethodPost, "/v1/delete-va", nil, query)
}

func (c *Client) GetTransactionsPaging(startTime, endTime string, filters map[string]any) (*APIResponse, error) {
	body := map[string]any{
		"startTime":      startTime,
		"endTime":        endTime,
		"skipCount":      0,
		"maxResultCount": 100,
	}
	for k, v := range filters {
		body[k] = v
	}
	return c.Send(http.MethodPost, "/v1/transaction/get-paging", body, nil)
}
