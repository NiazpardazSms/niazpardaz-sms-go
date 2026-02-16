package niazpardaz

import "fmt"

// NiazpardazError خطای پایه SDK نیازپرداز
type NiazpardazError struct {
	Message string
	Cause   error
}

func (e *NiazpardazError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *NiazpardazError) Unwrap() error {
	return e.Cause
}

// APIError خطای منطقی API (اعتبار ناکافی، شماره نامعتبر و...)
type APIError struct {
	NiazpardazError
	ErrorCode int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("خطای API (کد %d): %s", e.ErrorCode, e.Message)
}

// NetworkError خطای شبکه و HTTP (timeout، DNS و...)
type NetworkError struct {
	NiazpardazError
	StatusCode int
}

func (e *NetworkError) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("خطای شبکه (HTTP %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("خطای شبکه: %s", e.Message)
}

// newAPIError ساخت خطای API
func newAPIError(message string, code int) *APIError {
	return &APIError{
		NiazpardazError: NiazpardazError{Message: message},
		ErrorCode:       code,
	}
}

// newNetworkError ساخت خطای شبکه
func newNetworkError(message string, statusCode int, cause error) *NetworkError {
	return &NetworkError{
		NiazpardazError: NiazpardazError{Message: message, Cause: cause},
		StatusCode:      statusCode,
	}
}
