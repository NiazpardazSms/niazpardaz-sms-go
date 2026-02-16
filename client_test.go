package niazpardaz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ─── Helper ──────────────────────────────────────────────

func fakeServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	srv := httptest.NewServer(handler)
	client := NewClient("test-api-key", WithBaseURL(srv.URL))
	return srv, client
}

func jsonResponse(w http.ResponseWriter, success bool, result interface{}, errMsg string) {
	raw, _ := json.Marshal(result)
	resp := map[string]interface{}{
		"success":      success,
		"errorMessage": errMsg,
		"result":       json.RawMessage(raw),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ─── NewClient Tests ─────────────────────────────────────

func TestNewClient(t *testing.T) {
	c := NewClient("my-api-key")
	if c.apiKey != "my-api-key" {
		t.Errorf("expected apiKey 'my-api-key', got '%s'", c.apiKey)
	}
	if c.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL '%s', got '%s'", defaultBaseURL, c.baseURL)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	c := NewClient("key",
		WithBaseURL("https://custom.api.com"),
		WithTimeout(60*time.Second),
	)
	if c.baseURL != "https://custom.api.com" {
		t.Errorf("expected custom baseURL, got '%s'", c.baseURL)
	}
	if c.httpClient.Timeout != 60*time.Second {
		t.Errorf("expected 60s timeout, got %v", c.httpClient.Timeout)
	}
}

func TestNewClientTrimAPIKey(t *testing.T) {
	c := NewClient("  my-key  ")
	if c.apiKey != "my-key" {
		t.Errorf("expected trimmed apiKey, got '%s'", c.apiKey)
	}
}

// ─── Send Tests ──────────────────────────────────────────

func TestSend(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "test-api-key" {
			t.Error("missing X-API-Key header")
		}
		if r.Header.Get("Content-Type") != "application/json; charset=UTF-8" {
			t.Error("wrong Content-Type")
		}

		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)

		if body["fromNumber"] != "10001234" {
			t.Errorf("expected fromNumber '10001234', got '%v'", body["fromNumber"])
		}

		jsonResponse(w, true, SendBatchSmsResult{BatchSmsID: 12345, ResultCode: SendSuccess}, "")
	})
	defer srv.Close()

	result, err := client.Send("10001234", "09123456789", "سلام!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.BatchSmsID != 12345 {
		t.Errorf("expected BatchSmsID 12345, got %d", result.BatchSmsID)
	}
	if !result.IsSuccessful() {
		t.Error("expected IsSuccessful() to be true")
	}
}

func TestSendBulk(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, SendBatchSmsResult{BatchSmsID: 67890, ResultCode: SendSuccess}, "")
	})
	defer srv.Close()

	result, err := client.SendBulk("10001234", []string{"09121111111", "09122222222"}, "پیام گروهی")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.BatchSmsID != 67890 {
		t.Errorf("expected BatchSmsID 67890, got %d", result.BatchSmsID)
	}
}

func TestSendSmsLikeToLike(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, SendLikeToLikeResult{SmsID: 111, ResultCode: SendSuccess}, "")
	})
	defer srv.Close()

	result, err := client.SendSmsLikeToLike("10001234",
		[]string{"09121111111", "09122222222"},
		[]string{"پیام ۱", "پیام ۲"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SmsID != 111 {
		t.Errorf("expected SmsID 111, got %d", result.SmsID)
	}
}

func TestSendVoiceOtp(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, SendBatchSmsResult{BatchSmsID: 555, ResultCode: SendSuccess}, "")
	})
	defer srv.Close()

	result, err := client.SendVoiceOtp("10001234", "09123456789", "1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.BatchSmsID != 555 {
		t.Errorf("expected BatchSmsID 555, got %d", result.BatchSmsID)
	}
}

// ─── Delivery Tests ──────────────────────────────────────

func TestGetBatchDelivery(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, BatchDeliveryResult{
			ResultCode:     DeliverySuccess,
			Numbers:        []string{"09121111111"},
			DeliveryStatus: []int{1},
		}, "")
	})
	defer srv.Close()

	result, err := client.GetBatchDelivery(12345, 0, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccessful() {
		t.Error("expected success")
	}
	if len(result.Numbers) != 1 {
		t.Errorf("expected 1 number, got %d", len(result.Numbers))
	}
}

func TestGetDeliveryLikeToLike(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, BatchDeliveryResult{ResultCode: DeliverySuccess}, "")
	})
	defer srv.Close()

	result, err := client.GetDeliveryLikeToLike(111)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccessful() {
		t.Error("expected success")
	}
}

// ─── Account Tests ───────────────────────────────────────

func TestGetCredit(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, CreditResult{Credit: 50000.5, ResultCode: CreditSuccess}, "")
	})
	defer srv.Close()

	result, err := client.GetCredit()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Credit != 50000.5 {
		t.Errorf("expected credit 50000.5, got %f", result.Credit)
	}
}

func TestGetSenderNumbers(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, SenderNumbersResult{Senders: []string{"10001234", "50001234"}, ResultCode: 0}, "")
	})
	defer srv.Close()

	result, err := client.GetSenderNumbers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Senders) != 2 {
		t.Errorf("expected 2 senders, got %d", len(result.Senders))
	}
}

func TestGetInboxCount(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, InboxCountResult{InboxCount: 42, ResultCode: 0}, "")
	})
	defer srv.Close()

	result, err := client.GetInboxCount(false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.InboxCount != 42 {
		t.Errorf("expected 42, got %d", result.InboxCount)
	}
}

// ─── Messages Tests ──────────────────────────────────────

func TestGetMessages(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, MessagesResult{
			Messages:   []MessageInfo{{MessageID: 1, Content: "سلام"}},
			ResultCode: 0,
		}, "")
	})
	defer srv.Close()

	result, err := client.GetMessages(1, "", 0, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Messages) != 1 {
		t.Errorf("expected 1 message, got %d", len(result.Messages))
	}
}

func TestGetMessagesByDateRange(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, MessagesResult{Messages: []MessageInfo{}, ResultCode: 0}, "")
	})
	defer srv.Close()

	result, err := client.GetMessagesByDateRange(1, "", "1403/01/01", "1403/12/29")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ResultCode != 0 {
		t.Errorf("expected resultCode 0, got %d", result.ResultCode)
	}
}

// ─── Blacklist Tests ─────────────────────────────────────

func TestExtractTelecomBlacklistNumbers(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, BlacklistNumbersResult{
			BlackListNumbers: []string{"09121111111"},
			ResultCode:       BlacklistSuccess,
		}, "")
	})
	defer srv.Close()

	result, err := client.ExtractTelecomBlacklistNumbers([]string{"09121111111", "09122222222"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccessful() {
		t.Error("expected success")
	}
}

func TestNumberIsInTelecomBlacklist(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, IsBlacklistResult{IsBlack: true, ResultCode: 0}, "")
	})
	defer srv.Close()

	result, err := client.NumberIsInTelecomBlacklist("09121111111")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsBlack {
		t.Error("expected IsBlack=true")
	}
}

func TestCheckSmsContent(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, true, CheckContentResult{IsValid: true, ResultCode: 0}, "")
	})
	defer srv.Close()

	result, err := client.CheckSmsContent("سلام تست")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsValid {
		t.Error("expected IsValid=true")
	}
}

// ─── Error Tests ─────────────────────────────────────────

func TestAPIError(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, false, map[string]interface{}{"resultCode": -7}, "ApiKey نامعتبر")
	})
	defer srv.Close()

	_, err := client.GetCredit()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.ErrorCode != -7 {
		t.Errorf("expected error code -7, got %d", apiErr.ErrorCode)
	}
}

func TestNetworkError(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	})
	defer srv.Close()

	_, err := client.GetCredit()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	netErr, ok := err.(*NetworkError)
	if !ok {
		t.Fatalf("expected *NetworkError, got %T", err)
	}
	if netErr.StatusCode != 500 {
		t.Errorf("expected status 500, got %d", netErr.StatusCode)
	}
}

func TestContextCancellation(t *testing.T) {
	srv, client := fakeServer(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		jsonResponse(w, true, CreditResult{}, "")
	})
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.GetCreditWithContext(ctx)
	if err == nil {
		t.Fatal("expected context timeout error, got nil")
	}
}

// ─── Model Tests ─────────────────────────────────────────

func TestSendResultCodeString(t *testing.T) {
	if SendSuccess.String() != "ارسال موفق" {
		t.Errorf("unexpected description: %s", SendSuccess.String())
	}
	if SendInvalidAPIKey.String() != "ApiKey نامعتبر" {
		t.Errorf("unexpected description: %s", SendInvalidAPIKey.String())
	}
}

func TestDeliveryResultCodeString(t *testing.T) {
	if DeliverySuccess.String() != "موفق" {
		t.Errorf("unexpected description: %s", DeliverySuccess.String())
	}
}

func TestIsSuccessful(t *testing.T) {
	tests := []struct {
		name     string
		result   bool
		expected bool
	}{
		{"SendBatch success", (&SendBatchSmsResult{ResultCode: SendSuccess}).IsSuccessful(), true},
		{"SendBatch fail", (&SendBatchSmsResult{ResultCode: SendNoCredit}).IsSuccessful(), false},
		{"LikeToLike success", (&SendLikeToLikeResult{ResultCode: SendSuccess}).IsSuccessful(), true},
		{"Delivery success", (&BatchDeliveryResult{ResultCode: DeliverySuccess}).IsSuccessful(), true},
		{"Credit success", (&CreditResult{ResultCode: CreditSuccess}).IsSuccessful(), true},
		{"Blacklist success", (&BlacklistNumbersResult{ResultCode: BlacklistSuccess}).IsSuccessful(), true},
	}

	for _, tt := range tests {
		if tt.result != tt.expected {
			t.Errorf("%s: expected %v, got %v", tt.name, tt.expected, tt.result)
		}
	}
}
