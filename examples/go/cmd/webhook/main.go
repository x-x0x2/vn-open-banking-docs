package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	tingee "tingee-openapi-examples"
)

func main() {
	merchantID, _ := strconv.ParseInt(os.Getenv("TINGEE_MERCHANT_ID"), 10, 64)
	client := tingee.NewClient(
		os.Getenv("TINGEE_CLIENT_ID"),
		os.Getenv("TINGEE_SECRET_TOKEN"),
		os.Getenv("TINGEE_ENV"),
		merchantID,
		os.Getenv("TINGEE_WEBHOOK_SECRET"),
	)

	http.HandleFunc("/webhooks/tingee", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "405", "message": "Method Not Allowed"})
			return
		}

		rawBytes, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "400", "message": "Unable to read body"})
			return
		}
		rawBody := string(rawBytes)

		var payload map[string]any
		if err := json.Unmarshal(rawBytes, &payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "400", "message": "Invalid JSON"})
			return
		}

		webhookType := strings.ToLower(strings.TrimSpace(r.Header.Get("webhook-type")))
		eventField, _ := payload["event"].(string)
		if webhookType == "url-validation" || eventField == "url-validation" {
			plainToken, _ := payload["plainToken"].(string)
			if plainToken == "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "400", "message": "Missing plainToken"})
				return
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(client.BuildURLValidationResponse(plainToken))
			return
		}

		ts := r.Header.Get("x-request-timestamp")
		sig := r.Header.Get("x-signature")
		if !client.VerifyWebhookSignature(ts, rawBody, sig) {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "97", "message": "Invalid signature"})
			return
		}

		txCode, _ := payload["transactionCode"].(string)
		amount, _ := payload["amount"].(float64)
		content, _ := payload["content"].(string)
		if txCode != "" && amount > 0 {
			log.Printf("tingee_transaction_received code=%s amount=%.0f content=%s", txCode, amount, content)
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": "00", "message": "Success"})
	})

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "3000"
	}
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
