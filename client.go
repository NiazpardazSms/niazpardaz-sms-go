// Package niazpardaz کتابخانه رسمی Go برای API پیامکی نیازپرداز
//
// نمونه استفاده:
//
//	client := niazpardaz.NewClient("YOUR_API_KEY")
//	result, err := client.Send("10001234", "09123456789", "سلام!")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println("BatchSmsId:", result.BatchSmsID)
package niazpardaz

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client کلاینت پیامکی نیازپرداز
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewClient ساخت کلاینت جدید با API Key
//
// نمونه استفاده:
//
//	client := niazpardaz.NewClient("YOUR_API_KEY")
//	client := niazpardaz.NewClient("YOUR_API_KEY", niazpardaz.WithTimeout(60*time.Second))
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: defaultReadTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ─── Send Methods ────────────────────────────────────────

// Send ارسال پیامک تکی
func (c *Client) Send(fromNumber, toNumber, message string) (*SendBatchSmsResult, error) {
	return c.SendWithContext(context.Background(), fromNumber, toNumber, message)
}

// SendWithContext ارسال پیامک تکی با Context
func (c *Client) SendWithContext(ctx context.Context, fromNumber, toNumber, message string) (*SendBatchSmsResult, error) {
	return c.SendBulkWithContext(ctx, fromNumber, []string{toNumber}, message, false, nil)
}

// SendBulk ارسال پیامک گروهی
func (c *Client) SendBulk(fromNumber string, toNumbers []string, message string) (*SendBatchSmsResult, error) {
	return c.SendBulkWithContext(context.Background(), fromNumber, toNumbers, message, false, nil)
}

// SendBulkWithContext ارسال پیامک گروهی با Context و تنظیمات اضافه
func (c *Client) SendBulkWithContext(ctx context.Context, fromNumber string, toNumbers []string, message string, isFlash bool, sendDelay *int) (*SendBatchSmsResult, error) {
	payload := map[string]interface{}{
		"fromNumber":     fromNumber,
		"messageContent": message,
		"toNumbers":      strings.Join(toNumbers, ","),
		"isFlash":        isFlash,
	}
	if sendDelay != nil {
		payload["sendDelay"] = *sendDelay
	}

	var result SendBatchSmsResult
	if err := c.post(ctx, "/SendBatchSms", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendSmsLikeToLike ارسال پیامک نظیر به نظیر
func (c *Client) SendSmsLikeToLike(fromNumber string, toNumbers, messages []string) (*SendLikeToLikeResult, error) {
	return c.SendSmsLikeToLikeWithContext(context.Background(), fromNumber, toNumbers, messages, false)
}

// SendSmsLikeToLikeWithContext ارسال نظیر به نظیر با Context
func (c *Client) SendSmsLikeToLikeWithContext(ctx context.Context, fromNumber string, toNumbers, messages []string, isFlash bool) (*SendLikeToLikeResult, error) {
	payload := map[string]interface{}{
		"fromNumber":      fromNumber,
		"messageContents": strings.Join(messages, ","),
		"toNumbers":       strings.Join(toNumbers, ","),
		"isFlash":         isFlash,
	}

	var result SendLikeToLikeResult
	if err := c.post(ctx, "/SendSmsLikeToLike", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendVoiceOtp ارسال OTP صوتی
func (c *Client) SendVoiceOtp(fromNumber, toNumber, otp string) (*SendBatchSmsResult, error) {
	return c.SendVoiceOtpWithContext(context.Background(), fromNumber, toNumber, otp)
}

// SendVoiceOtpWithContext ارسال OTP صوتی با Context
func (c *Client) SendVoiceOtpWithContext(ctx context.Context, fromNumber, toNumber, otp string) (*SendBatchSmsResult, error) {
	payload := map[string]interface{}{
		"fromNumber":     fromNumber,
		"messageContent": otp,
		"toNumbers":      toNumber,
		"isFlash":        false,
	}

	var result SendBatchSmsResult
	if err := c.post(ctx, "/SendVoiceOtp", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── Delivery Reports ────────────────────────────────────

// GetBatchDelivery گزارش تحویل گروهی
func (c *Client) GetBatchDelivery(batchSmsID int64, pageIndex, pageSize int) (*BatchDeliveryResult, error) {
	return c.GetBatchDeliveryWithContext(context.Background(), batchSmsID, pageIndex, pageSize)
}

// GetBatchDeliveryWithContext گزارش تحویل گروهی با Context
func (c *Client) GetBatchDeliveryWithContext(ctx context.Context, batchSmsID int64, pageIndex, pageSize int) (*BatchDeliveryResult, error) {
	payload := map[string]interface{}{
		"batchSmsId": batchSmsID,
		"index":      pageIndex,
		"count":      pageSize,
	}

	var result BatchDeliveryResult
	if err := c.post(ctx, "/GetBatchDelivery", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetDeliveryLikeToLike گزارش تحویل نظیر به نظیر
func (c *Client) GetDeliveryLikeToLike(smsID int64) (*BatchDeliveryResult, error) {
	return c.GetDeliveryLikeToLikeWithContext(context.Background(), smsID)
}

// GetDeliveryLikeToLikeWithContext گزارش تحویل نظیر به نظیر با Context
func (c *Client) GetDeliveryLikeToLikeWithContext(ctx context.Context, smsID int64) (*BatchDeliveryResult, error) {
	payload := map[string]interface{}{
		"smsId": smsID,
	}

	var result BatchDeliveryResult
	if err := c.post(ctx, "/GetDeliveryLikeToLike", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── Account Info ────────────────────────────────────────

// GetCredit دریافت اعتبار باقیمانده
func (c *Client) GetCredit() (*CreditResult, error) {
	return c.GetCreditWithContext(context.Background())
}

// GetCreditWithContext دریافت اعتبار با Context
func (c *Client) GetCreditWithContext(ctx context.Context) (*CreditResult, error) {
	var result CreditResult
	if err := c.post(ctx, "/GetCredit", map[string]interface{}{}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSenderNumbers دریافت شماره‌های فرستنده
func (c *Client) GetSenderNumbers() (*SenderNumbersResult, error) {
	return c.GetSenderNumbersWithContext(context.Background())
}

// GetSenderNumbersWithContext دریافت شماره‌های فرستنده با Context
func (c *Client) GetSenderNumbersWithContext(ctx context.Context) (*SenderNumbersResult, error) {
	var result SenderNumbersResult
	if err := c.post(ctx, "/GetSenderNumbers", map[string]interface{}{}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetInboxCount تعداد پیام‌های دریافتی
func (c *Client) GetInboxCount(isRead bool) (*InboxCountResult, error) {
	return c.GetInboxCountWithContext(context.Background(), isRead)
}

// GetInboxCountWithContext تعداد پیام‌های دریافتی با Context
func (c *Client) GetInboxCountWithContext(ctx context.Context, isRead bool) (*InboxCountResult, error) {
	payload := map[string]interface{}{
		"isRead": isRead,
	}

	var result InboxCountResult
	if err := c.post(ctx, "/GetInboxCount", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── Messages ────────────────────────────────────────────

// GetMessages دریافت لیست پیامک‌ها
func (c *Client) GetMessages(messageType int, fromNumbers string, pageIndex, pageSize int) (*MessagesResult, error) {
	return c.GetMessagesWithContext(context.Background(), messageType, fromNumbers, pageIndex, pageSize)
}

// GetMessagesWithContext دریافت لیست پیامک‌ها با Context
func (c *Client) GetMessagesWithContext(ctx context.Context, messageType int, fromNumbers string, pageIndex, pageSize int) (*MessagesResult, error) {
	payload := map[string]interface{}{
		"messageType": messageType,
		"fromNumbers": fromNumbers,
		"index":       pageIndex,
		"count":       pageSize,
	}

	var result MessagesResult
	if err := c.post(ctx, "/GetMessages", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMessagesByDateRange پیامک‌ها بر اساس بازه زمانی
func (c *Client) GetMessagesByDateRange(messageType int, fromNumbers, fromDate, toDate string) (*MessagesResult, error) {
	return c.GetMessagesByDateRangeWithContext(context.Background(), messageType, fromNumbers, fromDate, toDate)
}

// GetMessagesByDateRangeWithContext پیامک‌ها بر اساس بازه زمانی با Context
func (c *Client) GetMessagesByDateRangeWithContext(ctx context.Context, messageType int, fromNumbers, fromDate, toDate string) (*MessagesResult, error) {
	payload := map[string]interface{}{
		"messageType": messageType,
		"fromNumbers": fromNumbers,
		"fromDate":    fromDate,
		"toDate":      toDate,
	}

	var result MessagesResult
	if err := c.post(ctx, "/GetMessagesByDateRange", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── Blacklist & Content Check ───────────────────────────

// ExtractTelecomBlacklistNumbers استخراج شماره‌های لیست سیاه مخابرات
func (c *Client) ExtractTelecomBlacklistNumbers(numbers []string) (*BlacklistNumbersResult, error) {
	return c.ExtractTelecomBlacklistNumbersWithContext(context.Background(), numbers)
}

// ExtractTelecomBlacklistNumbersWithContext استخراج لیست سیاه با Context
func (c *Client) ExtractTelecomBlacklistNumbersWithContext(ctx context.Context, numbers []string) (*BlacklistNumbersResult, error) {
	payload := map[string]interface{}{
		"numbers": strings.Join(numbers, ","),
	}

	var result BlacklistNumbersResult
	if err := c.post(ctx, "/ExtractTelecomBlacklistNumbers", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// NumberIsInTelecomBlacklist بررسی شماره در لیست سیاه
func (c *Client) NumberIsInTelecomBlacklist(number string) (*IsBlacklistResult, error) {
	return c.NumberIsInTelecomBlacklistWithContext(context.Background(), number)
}

// NumberIsInTelecomBlacklistWithContext بررسی لیست سیاه با Context
func (c *Client) NumberIsInTelecomBlacklistWithContext(ctx context.Context, number string) (*IsBlacklistResult, error) {
	payload := map[string]interface{}{
		"number": number,
	}

	var result IsBlacklistResult
	if err := c.post(ctx, "/NumberIsInTelecomBlacklist", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckSmsContent بررسی محتوای پیامک
func (c *Client) CheckSmsContent(message string) (*CheckContentResult, error) {
	return c.CheckSmsContentWithContext(context.Background(), message)
}

// CheckSmsContentWithContext بررسی محتوا با Context
func (c *Client) CheckSmsContentWithContext(ctx context.Context, message string) (*CheckContentResult, error) {
	payload := map[string]interface{}{
		"message": message,
	}

	var result CheckContentResult
	if err := c.post(ctx, "/CheckSmsContent", payload, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── HTTP Layer ──────────────────────────────────────────

// apiResponse ساختار پاسخ API
type apiResponse struct {
	Success      bool            `json:"success"`
	ErrorMessage string          `json:"errorMessage"`
	Result       json.RawMessage `json:"result"`
}

func (c *Client) post(ctx context.Context, endpoint string, payload map[string]interface{}, result interface{}) error {
	url := c.baseURL + endpoint

	body, err := json.Marshal(payload)
	if err != nil {
		return &NiazpardazError{Message: "خطا در ساخت درخواست", Cause: err}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return &NiazpardazError{Message: "خطا در ساخت درخواست HTTP", Cause: err}
	}

	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return newNetworkError("خطا در درخواست HTTP", 0, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return newNetworkError("خطا در خواندن پاسخ", resp.StatusCode, err)
	}

	if resp.StatusCode != http.StatusOK {
		return newNetworkError(
			fmt.Sprintf("خطا در ارتباط با سرور: HTTP %d", resp.StatusCode),
			resp.StatusCode, nil,
		)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return &NiazpardazError{Message: "خطا در پردازش پاسخ JSON", Cause: err}
	}

	if !apiResp.Success {
		errorCode := 0
		// Try to extract error code from result
		var resultMap map[string]interface{}
		if err := json.Unmarshal(apiResp.Result, &resultMap); err == nil {
			if code, ok := resultMap["resultCode"]; ok {
				if codeFloat, ok := code.(float64); ok {
					errorCode = int(codeFloat)
				}
			}
		}
		msg := apiResp.ErrorMessage
		if msg == "" {
			msg = "خطای نامشخص"
		}
		return newAPIError(msg, errorCode)
	}

	if err := json.Unmarshal(apiResp.Result, result); err != nil {
		return &NiazpardazError{Message: "خطا در پردازش نتیجه", Cause: err}
	}

	return nil
}

// SetTimeout تنظیم تایم‌اوت (Deprecated: از WithTimeout در NewClient استفاده کنید)
func (c *Client) SetTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}
