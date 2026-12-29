package tinobidv

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const BidvBin = "970418"

type Client struct {
	ServiceID   string
	APIToken    string
	ServiceRoot string
	HTTPClient  *http.Client
}

type APIResponse struct {
	HTTPStatus int
	OK         bool
	ErrorCode  string
	Body       map[string]any
}

func NewClient(serviceID, apiToken, baseURL string, useV1Gateway bool, timeout time.Duration) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.tino.vn"
	}
	if timeout <= 0 {
		timeout = 105 * time.Second
	}
	prefix := "/service/"
	if useV1Gateway {
		prefix = "/v1/service/"
	}
	sid := strings.TrimSpace(serviceID)
	root := strings.TrimRight(baseURL, "/") + prefix + sid + "/tinopay"
	return &Client{
		ServiceID:   sid,
		APIToken:    strings.TrimSpace(apiToken),
		ServiceRoot: root,
		HTTPClient:  &http.Client{Timeout: timeout},
	}
}

func (c *Client) Request(ctx context.Context, method, path string, payload any, query map[string]string) (APIResponse, error) {
	fullURL := c.ServiceRoot + path
	if len(query) > 0 {
		qv := url.Values{}
		for k, v := range query {
			if strings.TrimSpace(v) != "" {
				qv.Set(k, v)
			}
		}
		if enc := qv.Encode(); enc != "" {
			fullURL += "?" + enc
		}
	}

	var bodyReader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return APIResponse{}, err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), fullURL, bodyReader)
	if err != nil {
		return APIResponse{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIToken)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return APIResponse{}, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return APIResponse{}, err
	}

	parsed := map[string]any{}
	if len(raw) > 0 {
		if jsonErr := json.Unmarshal(raw, &parsed); jsonErr != nil {
			parsed["raw"] = string(raw)
		}
	}

	errCode := ""
	if arr, ok := parsed["error"].([]any); ok && len(arr) > 0 {
		if s, ok := arr[0].(string); ok {
			errCode = s
		}
	}

	return APIResponse{
		HTTPStatus: resp.StatusCode,
		OK:         resp.StatusCode >= 200 && resp.StatusCode < 300,
		ErrorCode:  errCode,
		Body:       parsed,
	}, nil
}

func (c *Client) LinkBidvPersonal(ctx context.Context, accountNo, holderName, identity, phone, vaNumber, hintName string) (APIResponse, error) {
	body := map[string]any{
		"account_no":          accountNo,
		"account_holder_name": holderName,
		"identity":            identity,
		"phone":               phone,
		"va_number":           vaNumber,
	}
	if hintName != "" {
		body["hint_name"] = hintName
	}
	return c.Request(ctx, http.MethodPost, "/bank-links/bidv-personal", body, nil)
}

func (c *Client) ConfirmBidvPersonal(ctx context.Context, confirmID, bankAccountID, vaNumber, otp string) (APIResponse, error) {
	body := map[string]any{
		"confirm_id":      confirmID,
		"bank_account_id": bankAccountID,
		"va_number":       vaNumber,
		"otp":             strings.TrimSpace(otp),
	}
	return c.Request(ctx, http.MethodPost, "/bank-links/bidv-personal/confirm", body, nil)
}

func (c *Client) CreateVirtualAccount(ctx context.Context, bankAccountID, vaNumber, hintName, accountName string) (APIResponse, error) {
	body := map[string]any{"va_number": vaNumber}
	if hintName != "" {
		body["hint_name"] = hintName
	}
	if accountName != "" {
		body["account_name"] = accountName
	}
	return c.Request(ctx, http.MethodPost, fmt.Sprintf("/bank-accounts/%s/virtual-accounts", bankAccountID), body, nil)
}

func (c *Client) ConfirmVirtualAccount(ctx context.Context, bankAccountID, confirmID, vaNumber, otp, hintName string) (APIResponse, error) {
	body := map[string]any{
		"confirm_id": confirmID,
		"va_number":  vaNumber,
		"otp":        strings.TrimSpace(otp),
	}
	if hintName != "" {
		body["hint_name"] = hintName
	}
	return c.Request(ctx, http.MethodPost, fmt.Sprintf("/bank-accounts/%s/virtual-accounts/confirm", bankAccountID), body, nil)
}

func (c *Client) ListTransactions(ctx context.Context, txType, webhookStatus, virtualAccount string, page, perPage int) (APIResponse, error) {
	if perPage <= 0 || perPage > 100 {
		perPage = 50
	}
	if page <= 0 {
		page = 1
	}
	return c.Request(ctx, http.MethodGet, "/transactions", nil, map[string]string{
		"type":            txType,
		"webhook_status":  webhookStatus,
		"virtual_account": virtualAccount,
		"page":            fmt.Sprintf("%d", page),
		"per_page":        fmt.Sprintf("%d", perPage),
	})
}

func VerifyWebhookToken(expectedToken, authHeader, allpayHeader string) bool {
	exp := strings.TrimSpace(expectedToken)
	if exp == "" {
		return false
	}
	auth := strings.TrimSpace(authHeader)
	got := ""
	if len(auth) >= 7 && strings.EqualFold(auth[:7], "Apikey ") {
		got = strings.TrimSpace(auth[7:])
	} else {
		got = strings.TrimSpace(allpayHeader)
	}
	if len(exp) != len(got) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(exp), []byte(got)) == 1
}

func BuildVietQRImageURL(vaAccountNumber string, amount int64, orderCode, accountName, template string) string {
	if template == "" {
		template = "compact2"
	}
	parts := []string{
		"amount=" + url.QueryEscape(fmt.Sprintf("%d", amount)),
		"addInfo=" + url.QueryEscape(orderCode),
	}
	if accountName != "" {
		parts = append(parts, "accountName="+url.QueryEscape(accountName))
	}
	return fmt.Sprintf("https://img.vietqr.io/image/%s-%s-%s.png?%s", BidvBin, url.PathEscape(vaAccountNumber), url.PathEscape(template), strings.Join(parts, "&"))
}
