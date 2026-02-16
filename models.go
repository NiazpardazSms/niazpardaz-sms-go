package niazpardaz

// ─── Send Result Codes ─────────────────────────────────

// SendResultCode کدهای نتیجه ارسال پیامک
type SendResultCode int

const (
	SendSuccess                    SendResultCode = 0
	SendInvalidUsernameOrPassword  SendResultCode = 1
	SendUserBlocked                SendResultCode = 2
	SendInvalidSenderNumber        SendResultCode = 3
	SendLimitationInDailySend      SendResultCode = 4
	SendLimitationInReceiverCount  SendResultCode = 5
	SendSenderLineIsInactive       SendResultCode = 6
	SendSmsContentFiltered         SendResultCode = 7
	SendNoCredit                   SendResultCode = 8
	SendSystemBeingUpdated         SendResultCode = 9
	SendWebServiceNotActive        SendResultCode = 10
	SendNotImplemented             SendResultCode = 11
	SendLikeToLikeCountMismatch    SendResultCode = 12
	SendLimitationInMessageCount   SendResultCode = 13
	SendUserTariffNotDetermined    SendResultCode = 14
	SendDuplicateSendSms           SendResultCode = 15
	SendInvalidNumberOrBlacklist   SendResultCode = 16
	SendTextNotFound               SendResultCode = 17
	SendNotValidTemplateFound      SendResultCode = 18
	SendUserExpired                SendResultCode = 19
	SendUserIsNotActive            SendResultCode = 20
	SendInvalidParameters          SendResultCode = 21
	SendIPBlocked                  SendResultCode = 22
	SendEnqueueFailed              SendResultCode = 23
	SendDuplicateRequestThreshold  SendResultCode = 24
	SendInvalidAPIKey              SendResultCode = 25
	SendErrorCreateVoiceFile       SendResultCode = 26
)

// String توضیحات فارسی کد نتیجه ارسال
func (c SendResultCode) String() string {
	switch c {
	case SendSuccess:
		return "ارسال موفق"
	case SendInvalidUsernameOrPassword:
		return "نام کاربر یا رمز نامعتبر"
	case SendUserBlocked:
		return "کاربر مسدود"
	case SendInvalidSenderNumber:
		return "شماره فرستنده نامعتبر"
	case SendLimitationInDailySend:
		return "محدودیت روزانه"
	case SendLimitationInReceiverCount:
		return "حداکثر 1000 گیرنده"
	case SendSenderLineIsInactive:
		return "خط غیرفعال"
	case SendSmsContentFiltered:
		return "کلمات فیلتر شده"
	case SendNoCredit:
		return "اعتبار ناکافی"
	case SendSystemBeingUpdated:
		return "در حال بروزرسانی"
	case SendWebServiceNotActive:
		return "وب سرویس غیرفعال"
	case SendNotImplemented:
		return "پیاده سازی نشده"
	case SendLikeToLikeCountMismatch:
		return "تعداد پیام و شماره نابرابر"
	case SendLimitationInMessageCount:
		return "حداکثر 100 پیام"
	case SendUserTariffNotDetermined:
		return "تعرفه تعریف نشده"
	case SendDuplicateSendSms:
		return "ارسال تکراری"
	case SendInvalidNumberOrBlacklist:
		return "شماره نامعتبر یا بلاک لیست"
	case SendTextNotFound:
		return "متن خالی"
	case SendNotValidTemplateFound:
		return "مغایرت با قالب"
	case SendUserExpired:
		return "کاربر منقضی"
	case SendUserIsNotActive:
		return "کاربر غیرفعال"
	case SendInvalidParameters:
		return "پارامتر نامعتبر"
	case SendIPBlocked:
		return "آی پی بلاک شده"
	case SendEnqueueFailed:
		return "خطا در صف ارسال"
	case SendDuplicateRequestThreshold:
		return "درخواست تکراری"
	case SendInvalidAPIKey:
		return "ApiKey نامعتبر"
	case SendErrorCreateVoiceFile:
		return "خطا در ساخت فایل صوتی"
	default:
		return "نامشخص"
	}
}

// ─── Delivery Result Codes ─────────────────────────────

// DeliveryResultCode کدهای نتیجه گزارش تحویل
type DeliveryResultCode int

const (
	DeliverySuccess              DeliveryResultCode = 0
	DeliveryServiceError         DeliveryResultCode = -1
	DeliveryInvalidBatchSmsID    DeliveryResultCode = -2
	DeliveryReportExpired        DeliveryResultCode = -3
	DeliveryMessageInQueue       DeliveryResultCode = -4
	DeliveryTooEarly             DeliveryResultCode = -5
	DeliveryIPBlocked            DeliveryResultCode = -6
	DeliveryInvalidAPIKey        DeliveryResultCode = -7
)

// String توضیحات فارسی کد نتیجه تحویل
func (c DeliveryResultCode) String() string {
	switch c {
	case DeliverySuccess:
		return "موفق"
	case DeliveryServiceError:
		return "خطا در ارتباط با سرویس دهنده"
	case DeliveryInvalidBatchSmsID:
		return "پیام با این کد وجود ندارد"
	case DeliveryReportExpired:
		return "مهلت یک هفته ای گزارش پایان یافته"
	case DeliveryMessageInQueue:
		return "پیام در صف ارسال مخابرات است"
	case DeliveryTooEarly:
		return "حداقل یک دقیقه بعد از ارسال اقدام نمایید"
	case DeliveryIPBlocked:
		return "آی پی بلاک شده"
	case DeliveryInvalidAPIKey:
		return "ApiKey نامعتبر"
	default:
		return "نامشخص"
	}
}

// ─── Credit Result Codes ───────────────────────────────

// CreditResultCode کدهای نتیجه اعتبار
type CreditResultCode int

const (
	CreditSuccess            CreditResultCode = 0
	CreditInvalidCredentials CreditResultCode = -1
	CreditUserDisabled       CreditResultCode = -2
	CreditIPBlocked          CreditResultCode = -6
	CreditInvalidAPIKey      CreditResultCode = -7
)

// ─── Blacklist Result Codes ────────────────────────────

// BlacklistResultCode کدهای نتیجه لیست سیاه
type BlacklistResultCode int

const (
	BlacklistSuccess            BlacklistResultCode = 0
	BlacklistInvalidCredentials BlacklistResultCode = -1
	BlacklistUserDisabled       BlacklistResultCode = -2
	BlacklistEmptyNumbers       BlacklistResultCode = -3
	BlacklistMaxExceeded        BlacklistResultCode = -4
	BlacklistIPBlocked          BlacklistResultCode = -6
	BlacklistInvalidAPIKey      BlacklistResultCode = -7
)

// ─── SMS Delivery Status ───────────────────────────────

// SmsDeliveryStatus وضعیت تحویل پیامک
type SmsDeliveryStatus int

const (
	StatusSentToTelecom        SmsDeliveryStatus = 0
	StatusDelivered            SmsDeliveryStatus = 1
	StatusNotDelivered         SmsDeliveryStatus = 2
	StatusSmsFailed            SmsDeliveryStatus = 3
	StatusUnknownError         SmsDeliveryStatus = 4
	StatusReceivedByTelecom    SmsDeliveryStatus = 5
	StatusNotReceivedByTelecom SmsDeliveryStatus = 6
	StatusBlacklisted          SmsDeliveryStatus = 7
	StatusUnknown              SmsDeliveryStatus = 8
	StatusRejectedByTelecom    SmsDeliveryStatus = 9
	StatusCanceled             SmsDeliveryStatus = 10
	StatusNotSent              SmsDeliveryStatus = 11
	StatusNoTelegram           SmsDeliveryStatus = 12
	StatusInQueue              SmsDeliveryStatus = 13
)

// ─── Result DTOs ───────────────────────────────────────

// SendBatchSmsResult نتیجه ارسال پیامک
type SendBatchSmsResult struct {
	BatchSmsID int64          `json:"batchSmsId"`
	ResultCode SendResultCode `json:"resultCode"`
}

// IsSuccessful آیا ارسال موفق بود
func (r *SendBatchSmsResult) IsSuccessful() bool {
	return r.ResultCode == SendSuccess
}

// SendLikeToLikeResult نتیجه ارسال نظیر به نظیر
type SendLikeToLikeResult struct {
	SmsID      int64          `json:"smsId"`
	ResultCode SendResultCode `json:"resultCode"`
}

// IsSuccessful آیا ارسال موفق بود
func (r *SendLikeToLikeResult) IsSuccessful() bool {
	return r.ResultCode == SendSuccess
}

// BatchDeliveryResult نتیجه گزارش تحویل
type BatchDeliveryResult struct {
	ResultCode     DeliveryResultCode `json:"resultCode"`
	Numbers        []string           `json:"numbers"`
	DeliveryStatus []int              `json:"deliveryStatus"`
}

// IsSuccessful آیا درخواست موفق بود
func (r *BatchDeliveryResult) IsSuccessful() bool {
	return r.ResultCode == DeliverySuccess
}

// CreditResult نتیجه اعتبار
type CreditResult struct {
	Credit     float64          `json:"credit"`
	ResultCode CreditResultCode `json:"resultCode"`
}

// IsSuccessful آیا درخواست موفق بود
func (r *CreditResult) IsSuccessful() bool {
	return r.ResultCode == CreditSuccess
}

// SenderNumbersResult نتیجه شماره‌های فرستنده
type SenderNumbersResult struct {
	Senders    []string `json:"senders"`
	ResultCode int      `json:"resultCode"`
}

// InboxCountResult نتیجه تعداد پیام‌های دریافتی
type InboxCountResult struct {
	InboxCount int `json:"inboxCount"`
	ResultCode int `json:"resultCode"`
}

// MessageInfo اطلاعات پیامک
type MessageInfo struct {
	MessageID      int64   `json:"messageId"`
	UserID         int     `json:"userId"`
	Tariff         float64 `json:"tariff"`
	Content        string  `json:"content"`
	ActionDateTime string  `json:"actionDateTime"`
	MessageType    int     `json:"messageType"`
	Sender         string  `json:"sender"`
	Receiver       string  `json:"receiver"`
	Flash          bool    `json:"flash"`
	Pages          int     `json:"pages"`
	Lang           int     `json:"lang"`
	Status         int     `json:"status"`
	SendStatus     int     `json:"sendStatus"`
	SendMethod     int     `json:"sendMethod"`
	Cost           float64 `json:"cost"`
	Title          string  `json:"title"`
	Count          int     `json:"count"`
	Sent           int     `json:"sent"`
	Desc           string  `json:"desc"`
	NotSent        int     `json:"notSent"`
	MoneyRefunded  bool    `json:"moneyIsRefunded"`
	IsRead         bool    `json:"isRead"`
}

// MessagesResult نتیجه لیست پیامک‌ها
type MessagesResult struct {
	Messages   []MessageInfo `json:"messages"`
	ResultCode int           `json:"resultCode"`
}

// BlacklistNumbersResult نتیجه استخراج شماره‌های لیست سیاه
type BlacklistNumbersResult struct {
	BlackListNumbers []string            `json:"blackListNumbers"`
	ResultCode       BlacklistResultCode `json:"resultCode"`
}

// IsSuccessful آیا درخواست موفق بود
func (r *BlacklistNumbersResult) IsSuccessful() bool {
	return r.ResultCode == BlacklistSuccess
}

// IsBlacklistResult نتیجه بررسی شماره در لیست سیاه
type IsBlacklistResult struct {
	IsBlack    bool `json:"isBlack"`
	ResultCode int  `json:"resultCode"`
}

// CheckContentResult نتیجه بررسی محتوا
type CheckContentResult struct {
	IsValid    bool `json:"isValid"`
	ResultCode int  `json:"resultCode"`
}
