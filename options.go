package niazpardaz

import (
	"net/http"
	"time"
)

const (
	defaultBaseURL        = "https://login.niazpardaz.ir/api/v2/RestWebApi"
	defaultConnectTimeout = 10 * time.Second
	defaultReadTimeout    = 30 * time.Second
)

// Option تنظیمات اختیاری کلاینت
type Option func(*Client)

// WithBaseURL تغییر آدرس پایه API
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithTimeout تایم‌اوت کلی درخواست HTTP
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithHTTPClient استفاده از HTTP Client سفارشی
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}
