package payment

// ==================== 常量定义 ====================

const (
	OrderStatusPending = "pending"
	OrderStatusPaid    = "paid"
	OrderStatusFailed  = "failed"
	OrderStatusExpired = "expired"

	CurrencyXTR = "XTR" // Telegram Stars
)

// ==================== 数据结构 ====================

// Order 订单结构
type Order struct {
	OrderID        string            `json:"order_id"`
	Amount         int64             `json:"amount"`      // Telegram Stars数量
	CoinAmount     int               `json:"coin_amount"` // 充值的金币数量
	Price          int               `json:"price"`       // 套餐价格（美元，分为单位）
	Description    string            `json:"description"`
	InvoiceLink    string            `json:"invoice_link"`
	Status         string            `json:"status"`
	CreatedAt      int64             `json:"created_at"`
	UpdatedAt      int64             `json:"updated_at"`
	PaymentPayload map[string]string `json:"payment_payload"`
	SiteID         string            `json:"site_id"`        // 站点ID
	AuthToken      string            `json:"auth_token"`     // 主站认证Token
	TransactionID  string            `json:"transaction_id"` // 交易ID
}

// CreatePaymentRequest 创建支付请求
type CreatePaymentRequest struct {
	SiteID    string `json:"-"`                             // 站点ID
	PackageID string `json:"package_id" binding:"required"` // 套餐ID
	Amount    int64  `json:"amount" binding:"required,min=1"` // 支付金额（Telegram Stars）
	AuthToken string `json:"-"`                             // 主站认证Token（从Header获取，不参与JSON绑定）
}

// CreatePaymentResponse 创建支付响应
type CreatePaymentResponse struct {
	OrderID     string `json:"order_id"`
	InvoiceLink string `json:"invoice_link"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"created_at"`
	Error       string `json:"error,omitempty"`
}

// ==================== Telegram API 数据结构 ====================

// CreateInvoiceLinkRequest 创建发票链接请求
type CreateInvoiceLinkRequest struct {
	Title                     string  `json:"title"`
	Description               string  `json:"description"`
	Payload                   string  `json:"payload"`
	ProviderToken             string  `json:"provider_token"`
	Currency                  string  `json:"currency"`
	Prices                    []Price `json:"prices"`
	PhotoURL                  string  `json:"photo_url,omitempty"`
	PhotoSize                 int     `json:"photo_size,omitempty"`
	PhotoWidth                int     `json:"photo_width,omitempty"`
	PhotoHeight               int     `json:"photo_height,omitempty"`
	NeedName                  bool    `json:"need_name,omitempty"`
	NeedPhoneNumber           bool    `json:"need_phone_number,omitempty"`
	NeedEmail                 bool    `json:"need_email,omitempty"`
	NeedShippingAddress       bool    `json:"need_shipping_address,omitempty"`
	SendPhoneNumberToProvider bool    `json:"send_phone_number_to_provider,omitempty"`
	SendEmailToProvider       bool    `json:"send_email_to_provider,omitempty"`
	IsFlexible                bool    `json:"is_flexible,omitempty"`
}

// Price 价格结构
type Price struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

// CreateInvoiceLinkResponse 创建发票链接响应
type CreateInvoiceLinkResponse struct {
	OK     bool   `json:"ok"`
	Result string `json:"result"`
}

// Update 更新请求结构
type Update struct {
	UpdateID         int               `json:"update_id"`
	Message          *Message          `json:"message,omitempty"`
	PreCheckoutQuery *PreCheckoutQuery `json:"pre_checkout_query,omitempty"`
}

// Message 消息结构
type Message struct {
	MessageID         int                `json:"message_id"`
	From              *User              `json:"from,omitempty"`
	Chat              *Chat              `json:"chat"`
	Date              int                `json:"date"`
	Text              string             `json:"text,omitempty"`
	SuccessfulPayment *SuccessfulPayment `json:"successful_payment,omitempty"`
}

// User 用户结构
type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

// Chat 聊天结构
type Chat struct {
	ID int64 `json:"id"`
}

// PreCheckoutQuery 预结算查询
type PreCheckoutQuery struct {
	ID               string     `json:"id"`
	From             *User      `json:"from"`
	Currency         string     `json:"currency"`
	TotalAmount      int64      `json:"total_amount"`
	InvoicePayload   string     `json:"invoice_payload"`
	ShippingOptionID string     `json:"shipping_option_id,omitempty"`
	OrderInfo        *OrderInfo `json:"order_info,omitempty"`
}

// OrderInfo 订单信息
type OrderInfo struct {
	Name            string           `json:"name,omitempty"`
	PhoneNumber     string           `json:"phone_number,omitempty"`
	Email           string           `json:"email,omitempty"`
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

// ShippingAddress 收货地址
type ShippingAddress struct {
	CountryCode string `json:"country_code"`
	State       string `json:"state,omitempty"`
	City        string `json:"city"`
	StreetLine1 string `json:"street_line1"`
	StreetLine2 string `json:"street_line2,omitempty"`
	PostCode    string `json:"post_code"`
}

// SuccessfulPayment 成功支付信息
type SuccessfulPayment struct {
	Currency                string     `json:"currency"`
	TotalAmount             int64      `json:"total_amount"`
	InvoicePayload          string     `json:"invoice_payload"`
	ShippingOptionID        string     `json:"shipping_option_id,omitempty"`
	OrderInfo               *OrderInfo `json:"order_info,omitempty"`
	TelegramPaymentChargeID string     `json:"telegram_payment_charge_id"`
	ProviderPaymentChargeID string     `json:"provider_payment_charge_id,omitempty"`
}

// AnswerPreCheckoutQueryRequest 回答预结算查询请求
type AnswerPreCheckoutQueryRequest struct {
	PreCheckoutQueryID string `json:"pre_checkout_query_id"`
	OK                 bool   `json:"ok"`
	ErrorMessage       string `json:"error_message,omitempty"`
}

// APIResponse Telegram API通用响应
type APIResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
}

// ==================== Webhook 事件类型 ====================

// WebhookEventType webhook 事件类型
type WebhookEventType string

const (
	WebhookEventPreCheckoutQuery  WebhookEventType = "pre_checkout_query"
	WebhookEventSuccessfulPayment WebhookEventType = "successful_payment"
	WebhookEventUnknown           WebhookEventType = "unknown"
)

// WebhookEvent webhook 事件
type WebhookEvent struct {
	Type      WebhookEventType
	Update    *Update
	OrderID   string
	QueryID   string
	MessageID int
}
