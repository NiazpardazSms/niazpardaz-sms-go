package main

import (
	"fmt"
	"log"

	niazpardaz "github.com/NiazpardazSms/niazpardaz-sms-go"
)

func main() {
	// ساخت کلاینت
	client := niazpardaz.NewClient("YOUR_API_KEY")

	// ─── ارسال پیامک تکی ────────────────────────────
	result, err := client.Send("10001234", "09123456789", "سلام از نیازپرداز!")
	if err != nil {
		log.Fatal(err)
	}
	if result.IsSuccessful() {
		fmt.Println("ارسال موفق! BatchSmsId:", result.BatchSmsID)
	} else {
		fmt.Println("خطا:", result.ResultCode.String())
	}

	// ─── ارسال گروهی ────────────────────────────────
	bulkResult, err := client.SendBulk("10001234",
		[]string{"09121111111", "09122222222", "09123333333"},
		"پیام گروهی تستی",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("ارسال گروهی:", bulkResult.BatchSmsID)

	// ─── ارسال نظیر به نظیر ─────────────────────────
	l2lResult, err := client.SendSmsLikeToLike("10001234",
		[]string{"09121111111", "09122222222"},
		[]string{"پیام اول", "پیام دوم"},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("نظیر به نظیر:", l2lResult.SmsID)

	// ─── ارسال OTP صوتی ─────────────────────────────
	otpResult, err := client.SendVoiceOtp("10001234", "09123456789", "5678")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("OTP صوتی:", otpResult.BatchSmsID)

	// ─── گزارش تحویل ────────────────────────────────
	delivery, err := client.GetBatchDelivery(result.BatchSmsID, 0, 10)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("گزارش تحویل:", delivery.ResultCode.String())

	// ─── اعتبار باقیمانده ────────────────────────────
	credit, err := client.GetCredit()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("اعتبار: %.0f ریال\n", credit.Credit)

	// ─── شماره‌های فرستنده ────────────────────────────
	senders, err := client.GetSenderNumbers()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("شماره‌های فرستنده:", senders.Senders)

	// ─── بررسی لیست سیاه ────────────────────────────
	blacklist, err := client.NumberIsInTelecomBlacklist("09123456789")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("در لیست سیاه:", blacklist.IsBlack)

	// ─── بررسی محتوا ────────────────────────────────
	content, err := client.CheckSmsContent("سلام تست")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("محتوا معتبر:", content.IsValid)
}
