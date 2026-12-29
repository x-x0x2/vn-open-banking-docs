package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"

	"tinobidv"
)

type WebhookPayload struct {
	TransactionID  string `json:"transaction_id"`
	Gateway        string `json:"gateway"`
	TransactionDt  string `json:"transactionDate"`
	AccountNumber  string `json:"accountNumber"`
	Code           string `json:"code"`
	Content        string `json:"content"`
	TransferType   string `json:"transferType"`
	TransferAmount int64  `json:"transferAmount"`
	ReferenceCode  string `json:"referenceCode"`
	VirtualAccount string `json:"virtualAccount"`
}

func main() {
	expectedToken := os.Getenv("TINOPAY_WEBHOOK_TOKEN")
	if expectedToken == "" {
		expectedToken = "YOUR_TINOPAY_WEBHOOK_TOKEN"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	var mu sync.Mutex
	seen := map[string]bool{}

	http.HandleFunc("/webhooks/tino-bidv", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_, _ = w.Write([]byte(`{"error":"method_not_allowed"}`))
			return
		}

		if !tinobidv.VerifyWebhookToken(expectedToken, r.Header.Get("Authorization"), r.Header.Get("ALLPAY-TOKEN")) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
			return
		}

		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"read_failed"}`))
			return
		}

		var p WebhookPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_json"}`))
			return
		}

		txID := strings.TrimSpace(p.TransactionID)
		if txID == "" {
			txID = strings.TrimSpace(p.ReferenceCode)
		}
		if txID == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"missing_transaction_id"}`))
			return
		}

		if !strings.EqualFold(p.TransferType, "in") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success":true,"ignored":true}`))
			return
		}

		mu.Lock()
		dup := seen[txID]
		if !dup {
			seen[txID] = true
		}
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
		if dup {
			_, _ = w.Write([]byte(`{"success":true,"duplicate":true}`))
		} else {
			_, _ = w.Write([]byte(`{"success":true,"duplicate":false}`))
		}
	})

	_ = http.ListenAndServe(":"+port, nil)
}
