# Niazpardaz SMS SDK for Go

Official Go SDK for Niazpardaz SMS API | کتابخانه رسمی Go برای API پیامکی نیازپرداز

[![Go Reference](https://pkg.go.dev/badge/github.com/NiazpardazSms/niazpardaz-sms-go.svg)](https://pkg.go.dev/github.com/NiazpardazSms/niazpardaz-sms-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/NiazpardazSms/niazpardaz-sms-go)](https://goreportcard.com/report/github.com/NiazpardazSms/niazpardaz-sms-go)
[![Tests](https://github.com/NiazpardazSms/niazpardaz-sms-go/actions/workflows/tests.yml/badge.svg)](https://github.com/NiazpardazSms/niazpardaz-sms-go/actions)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Features | امکانات

- **Zero dependency** — فقط کتابخانه استاندارد Go (بدون وابستگی خارجی)
- **Go 1.21+** — پشتیبانی از Go 1.21, 1.22, 1.23
- **Context support** — پشتیبانی کامل از `context.Context` برای کنسل و تایم‌اوت
- **Idiomatic Go** — طراحی مطابق با اصول Go (functional options, error handling, ...)
- **Fully typed** — تمام کدهای نتیجه با type و description فارسی
- **Thread-safe** — قابل استفاده همزمان در چند goroutine

---

## نصب | Installation

```bash
go get github.com/NiazpardazSms/niazpardaz-sms-go
```

---

## شروع سریع | Quick Start

```go
package main

import (
    "fmt"
    "log"

    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

func main() {
    client := niazpardaz.NewClient("YOUR_API_KEY")

    // ارسال پیامک
    result, err := client.Send("10001234", "09123456789", "سلام از نیازپرداز!")
    if err != nil {
        log.Fatal(err)
    }

    if result.IsSuccessful() {
        fmt.Println("BatchSmsId:", result.BatchSmsID)
    } else {
        fmt.Println("Error:", result.ResultCode.String())
    }
}
```

---

## تنظیمات | Configuration

```go
import "time"

// تایم‌اوت سفارشی
client := niazpardaz.NewClient("YOUR_API_KEY",
    niazpardaz.WithTimeout(60 * time.Second),
)

// آدرس سفارشی API
client := niazpardaz.NewClient("YOUR_API_KEY",
    niazpardaz.WithBaseURL("https://custom.api.com"),
)

// HTTP Client سفارشی (مثلاً با پروکسی)
httpClient := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        Proxy: http.ProxyURL(proxyURL),
    },
}
client := niazpardaz.NewClient("YOUR_API_KEY",
    niazpardaz.WithHTTPClient(httpClient),
)
```

---

## استفاده در فریم‌ورک‌ها | Framework Integration

### Gin

```go
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

func main() {
    r := gin.Default()

    r.POST("/send", func(c *gin.Context) {
        to := c.PostForm("to")
        message := c.PostForm("message")

        result, err := smsClient.SendWithContext(c.Request.Context(), "10001234", to, message)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusOK, gin.H{"batchSmsId": result.BatchSmsID, "success": result.IsSuccessful()})
    })

    r.Run(":8080")
}
```

### Echo

```go
package main

import (
    "net/http"

    "github.com/labstack/echo/v4"
    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

func main() {
    e := echo.New()

    e.POST("/send", func(c echo.Context) error {
        result, err := smsClient.SendWithContext(c.Request().Context(),
            "10001234", c.FormValue("to"), c.FormValue("message"))
        if err != nil {
            return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
        }
        return c.JSON(http.StatusOK, result)
    })

    e.Start(":8080")
}
```

### Fiber

```go
package main

import (
    "github.com/gofiber/fiber/v2"
    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

func main() {
    app := fiber.New()

    app.Post("/send", func(c *fiber.Ctx) error {
        result, err := smsClient.Send("10001234", c.FormValue("to"), c.FormValue("message"))
        if err != nil {
            return c.Status(500).JSON(fiber.Map{"error": err.Error()})
        }
        return c.JSON(fiber.Map{"batchSmsId": result.BatchSmsID})
    })

    app.Listen(":8080")
}
```

### Chi

```go
package main

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"
    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

func main() {
    r := chi.NewRouter()

    r.Post("/send", func(w http.ResponseWriter, r *http.Request) {
        result, err := smsClient.SendWithContext(r.Context(),
            "10001234", r.FormValue("to"), r.FormValue("message"))
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        json.NewEncoder(w).Encode(result)
    })

    http.ListenAndServe(":8080", r)
}
```

### Beego

```go
package controllers

import (
    beego "github.com/beego/beego/v2/server/web"
    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

type SmsController struct {
    beego.Controller
}

func (c *SmsController) Send() {
    result, err := smsClient.Send("10001234", c.GetString("to"), c.GetString("message"))
    if err != nil {
        c.Data["json"] = map[string]string{"error": err.Error()}
    } else {
        c.Data["json"] = result
    }
    c.ServeJSON()
}
```

### gRPC Service

```go
package sms

import (
    "context"

    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
    pb "your/proto/package"
)

type SmsService struct {
    pb.UnimplementedSmsServiceServer
    client *niazpardaz.Client
}

func NewSmsService(apiKey string) *SmsService {
    return &SmsService{
        client: niazpardaz.NewClient(apiKey),
    }
}

func (s *SmsService) SendSms(ctx context.Context, req *pb.SendRequest) (*pb.SendResponse, error) {
    result, err := s.client.SendWithContext(ctx, req.FromNumber, req.ToNumber, req.Message)
    if err != nil {
        return nil, err
    }
    return &pb.SendResponse{
        BatchSmsId: result.BatchSmsID,
        Success:    result.IsSuccessful(),
    }, nil
}
```

### net/http (بدون فریم‌ورک)

```go
package main

import (
    "encoding/json"
    "net/http"

    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

var smsClient = niazpardaz.NewClient("YOUR_API_KEY")

func sendHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", 405)
        return
    }

    result, err := smsClient.SendWithContext(r.Context(),
        "10001234", r.FormValue("to"), r.FormValue("message"))
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

func main() {
    http.HandleFunc("/send", sendHandler)
    http.ListenAndServe(":8080", nil)
}
```

---

## تمام متدها | API Reference

| متد | توضیحات |
|-----|---------|
| `Send(from, to, message)` | ارسال پیامک تکی |
| `SendBulk(from, toList, message)` | ارسال گروهی |
| `SendBulkWithContext(ctx, from, toList, message, isFlash, sendDelay)` | ارسال گروهی با تنظیمات کامل |
| `SendSmsLikeToLike(from, toList, messageList)` | ارسال نظیر به نظیر |
| `SendVoiceOtp(from, to, otp)` | ارسال OTP صوتی |
| `GetBatchDelivery(batchSmsId, page, size)` | گزارش تحویل گروهی |
| `GetDeliveryLikeToLike(smsId)` | گزارش تحویل نظیر به نظیر |
| `GetCredit()` | اعتبار باقیمانده |
| `GetSenderNumbers()` | شماره‌های فرستنده |
| `GetInboxCount(isRead)` | تعداد پیام‌های دریافتی |
| `GetMessages(type, from, page, size)` | لیست پیامک‌ها |
| `GetMessagesByDateRange(type, from, fromDate, toDate)` | پیامک‌ها بر اساس بازه |
| `ExtractTelecomBlacklistNumbers(numbers)` | استخراج شماره‌های لیست سیاه |
| `NumberIsInTelecomBlacklist(number)` | بررسی لیست سیاه |
| `CheckSmsContent(message)` | بررسی محتوای پیامک |

> تمام متدها یک نسخه `WithContext` هم دارند (مثلاً `SendWithContext`, `GetCreditWithContext`).

---

## مدیریت خطا | Error Handling

```go
import (
    "errors"
    "fmt"

    niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

result, err := client.Send("10001234", "09123456789", "تست")
if err != nil {
    var apiErr *niazpardaz.APIError
    var netErr *niazpardaz.NetworkError

    switch {
    case errors.As(err, &apiErr):
        // خطای منطقی API (اعتبار ناکافی، شماره نامعتبر و...)
        fmt.Printf("خطای API (کد %d): %s\n", apiErr.ErrorCode, apiErr.Message)

    case errors.As(err, &netErr):
        // خطای شبکه (timeout, DNS, ...)
        fmt.Printf("خطای شبکه (HTTP %d): %s\n", netErr.StatusCode, netErr.Message)

    default:
        // خطای عمومی
        fmt.Println("خطا:", err)
    }
    return
}
```

---

## Context و Cancellation

```go
import (
    "context"
    "time"
)

// تایم‌اوت
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := client.SendWithContext(ctx, "10001234", "09123456789", "سلام!")

// کنسل دستی
ctx, cancel := context.WithCancel(context.Background())
go func() {
    time.Sleep(2 * time.Second)
    cancel()
}()

result, err := client.GetCreditWithContext(ctx)
```

---

## نیازمندی‌ها | Requirements

- Go 1.21 یا بالاتر
- **بدون وابستگی خارجی** (فقط کتابخانه استاندارد)

## مجوز | License

MIT License — [LICENSE](LICENSE)

## پشتیبانی | Support

- مستندات: https://niazpardaz-sms.com/webservice
- گزارش باگ: [GitHub Issues](https://github.com/NiazpardazSms/niazpardaz-sms-go/issues)
