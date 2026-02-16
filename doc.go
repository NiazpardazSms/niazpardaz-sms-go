// Package niazpardaz کتابخانه رسمی Go برای API پیامکی نیازپرداز
//
// # نصب
//
//	go get github.com/NiazpardazSms/niazpardaz-sms-go
//
// # شروع سریع
//
//	client := niazpardaz.NewClient("YOUR_API_KEY")
//	result, err := client.Send("10001234", "09123456789", "سلام!")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println("BatchSmsId:", result.BatchSmsID)
//
// # تنظیمات اختیاری
//
//	client := niazpardaz.NewClient("YOUR_API_KEY",
//	    niazpardaz.WithTimeout(60 * time.Second),
//	    niazpardaz.WithBaseURL("https://custom.api.com"),
//	    niazpardaz.WithHTTPClient(myCustomHTTPClient),
//	)
//
// # پشتیبانی از Context
//
// تمام متدها یک نسخه WithContext دارند:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
//	defer cancel()
//	result, err := client.SendWithContext(ctx, "10001234", "09123456789", "سلام!")
//
// # مستندات
//
// مستندات کامل: https://niazpardaz-sms.com/webservice
//
// گزارش باگ: https://github.com/NiazpardazSms/niazpardaz-sms-go/issues
package niazpardaz
