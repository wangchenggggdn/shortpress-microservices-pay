package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Service 支付服务接口
type Service interface {
	// CreatePayment 创建支付订单
	CreatePayment(req *CreatePaymentRequest) (*CreatePaymentResponse, error)

	// GetOrder 获取订单信息
	GetOrder(orderID string) (*Order, error)

	// HandleWebhook 处理 Telegram Webhook，返回事件类型供上层处理
	HandleWebhook(update *Update) (*WebhookEvent, error)
}

// PaymentService 支付服务实现
type PaymentService struct {
	botToken    string
	store       OrderStore
	client      *http.Client
	mainCoinAPI *MainCoinClient
	fbClient    *FacebookClient
	ssClient    *ShenshuClient
}

// NewService 创建支付服务
func NewService(botToken string, store OrderStore, mainCoinAPI *MainCoinClient, fbClient *FacebookClient, ssClient *ShenshuClient) Service {
	return &PaymentService{
		botToken:    botToken,
		store:       store,
		mainCoinAPI: mainCoinAPI,
		fbClient:    fbClient,
		ssClient:    ssClient,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreatePayment 创建支付订单
func (s *PaymentService) CreatePayment(req *CreatePaymentRequest) (*CreatePaymentResponse, error) {
	// 1. 从主站获取套餐信息
	pkg, err := s.mainCoinAPI.GetPackageByID(req.SiteID, req.PackageID)
	if err != nil {
		log.Printf("获取套餐信息失败: %v", err)
		return &CreatePaymentResponse{
			Error: "套餐不存在",
		}, err
	}

	// 2. 生成订单ID
	orderID := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), generateRandomString(8))

	// 3. 创建订单
	// 注意：使用前端传入的 Amount 作为支付金额（Telegram Stars）
	order := &Order{
		OrderID:     orderID,
		Amount:      req.Amount,           // 使用前端传入的支付金额（Stars）
		CoinAmount:  pkg.CoinAmount,       // 从套餐获取金币数量
		Price:       int(pkg.Price * 100), // 套餐价格（美元转分）
		Description: fmt.Sprintf("购买 %s - %d金币", pkg.Name, pkg.CoinAmount),
		Status:      OrderStatusPending,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
		PaymentPayload: map[string]string{
			"site_id":    req.SiteID,
			"package_id": req.PackageID,
		},
		SiteID:        req.SiteID,
		AuthToken:     req.AuthToken,
		TransactionID: orderID,
	}

	// 4. 调用 Telegram API 创建发票链接
	invoiceLink, err := s.createInvoiceLink(orderID, pkg.Name, order.Description, order.Amount)
	if err != nil {
		log.Printf("创建发票链接失败: %v", err)
		return &CreatePaymentResponse{
			Error: "创建支付失败",
		}, err
	}

	order.InvoiceLink = invoiceLink

	// 5. 保存订单
	if err := s.store.Create(order); err != nil {
		log.Printf("保存订单失败: %v", err)
		return &CreatePaymentResponse{
			Error: "保存订单失败",
		}, err
	}

	log.Printf("创建支付订单成功: OrderID=%s, PackageID=%s, CoinAmount=%d", orderID, req.PackageID, pkg.CoinAmount)

	return &CreatePaymentResponse{
		OrderID:     order.OrderID,
		InvoiceLink: invoiceLink,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt,
	}, nil
}

// GetOrder 获取订单信息
func (s *PaymentService) GetOrder(orderID string) (*Order, error) {
	return s.store.Get(orderID)
}

// HandleWebhook 处理 Telegram Webhook
func (s *PaymentService) HandleWebhook(update *Update) (*WebhookEvent, error) {
	// 处理预结算查询
	if update.PreCheckoutQuery != nil {
		query := update.PreCheckoutQuery
		err := s.handlePreCheckoutQuery(query)

		return &WebhookEvent{
			Type:    WebhookEventPreCheckoutQuery,
			Update:  update,
			OrderID: query.InvoicePayload,
			QueryID: query.ID,
		}, err
	}

	// 处理成功支付
	if update.Message != nil && update.Message.SuccessfulPayment != nil {
		msg := update.Message
		payment := msg.SuccessfulPayment
		err := s.handleSuccessfulPayment(msg)

		return &WebhookEvent{
			Type:      WebhookEventSuccessfulPayment,
			Update:    update,
			OrderID:   payment.InvoicePayload,
			MessageID: msg.MessageID,
		}, err
	}

	// 未知事件类型
	return &WebhookEvent{
		Type:   WebhookEventUnknown,
		Update: update,
	}, nil
}

// handlePreCheckoutQuery 处理预结算查询
func (s *PaymentService) handlePreCheckoutQuery(query *PreCheckoutQuery) error {
	log.Printf("收到预结算查询: QueryID=%s, Payload=%s", query.ID, query.InvoicePayload)

	orderID := query.InvoicePayload

	// 验证订单是否存在
	order, err := s.store.Get(orderID)
	if err != nil {
		log.Printf("订单不存在: %s", orderID)
		return s.answerPreCheckoutQuery(query.ID, false, "订单不存在或已过期")
	}

	// 验证订单状态
	switch order.Status {
	case OrderStatusPending:
		// 正常状态，继续验证
	case OrderStatusPaid:
		log.Printf("订单已支付，拒绝重复支付: OrderID=%s", orderID)
		return s.answerPreCheckoutQuery(query.ID, false, "该订单已完成支付，请勿重复支付")
	case OrderStatusFailed:
		log.Printf("订单已失败: OrderID=%s", orderID)
		return s.answerPreCheckoutQuery(query.ID, false, "订单已失败，请重新创建订单")
	case OrderStatusExpired:
		log.Printf("订单已过期: OrderID=%s", orderID)
		return s.answerPreCheckoutQuery(query.ID, false, "订单已过期，请重新创建订单")
	default:
		log.Printf("未知订单状态: OrderID=%s, Status=%s", orderID, order.Status)
		return s.answerPreCheckoutQuery(query.ID, false, "订单状态异常，请联系客服")
	}

	// 验证金额是否匹配
	if query.TotalAmount != order.Amount {
		log.Printf("金额不匹配: Expected=%d, Got=%d", order.Amount, query.TotalAmount)
		return s.answerPreCheckoutQuery(query.ID, false, "支付金额与订单金额不匹配")
	}

	// 验证货币类型
	if query.Currency != CurrencyXTR {
		log.Printf("货币类型错误: Expected=XTR, Got=%s", query.Currency)
		return s.answerPreCheckoutQuery(query.ID, false, "货币类型错误")
	}

	// 通过验证，接受支付
	log.Printf("预结算查询通过: OrderID=%s", orderID)
	return s.answerPreCheckoutQuery(query.ID, true, "")
}

// answerPreCheckoutQuery 回答预结算查询
func (s *PaymentService) answerPreCheckoutQuery(queryID string, ok bool, errorMsg string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/answerPreCheckoutQuery", s.botToken)

	req := AnswerPreCheckoutQueryRequest{
		PreCheckoutQueryID: queryID,
		OK:                 ok,
		ErrorMessage:       errorMsg,
	}

	resp, err := s.client.Post(url, "application/json", toJson(req))
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
	}

	return nil
}

// handleSuccessfulPayment 处理成功支付
func (s *PaymentService) handleSuccessfulPayment(msg *Message) error {
	payment := msg.SuccessfulPayment
	orderID := payment.InvoicePayload

	log.Printf("收到成功支付: OrderID=%s, Amount=%d", orderID, payment.TotalAmount)

	// 1. 获取订单信息
	order, err := s.store.Get(orderID)
	if err != nil {
		log.Printf("获取订单失败: %v", err)
		return err
	}

	// 2. 更新订单状态
	if err := s.store.UpdateStatus(orderID, OrderStatusPaid); err != nil {
		log.Printf("更新订单状态失败: %v", err)
		return err
	}

	// 3. 调用主站API加金币
	addCoinsReq := &AddCoinsRequest{
		CoinAmount:    order.CoinAmount,
		Amount:        order.Price, // 套餐价格（美元，分为单位）
		Currency:      "USD",       // 美元
		Description:   order.Description,
		TransactionID: order.TransactionID,
		Provider:      "telegram",
	}

	addResp, err := s.mainCoinAPI.AddCoins(order.SiteID, order.AuthToken, addCoinsReq)
	if err != nil {
		log.Printf("调用主站加金币失败: %v", err)
		// 注意：这里即使加金币失败，也不应该回滚订单状态
		// 因为支付已经成功，应该记录错误，后续人工处理或重试
		return fmt.Errorf("加金币失败: %w", err)
	}

	log.Printf("订单支付成功并已加金币: OrderID=%s, CoinAmount=%d, Price=%d, 余额=%d",
		orderID, order.CoinAmount, order.Price, addResp.Data)

	// 4. 发送 Facebook Purchase 事件打点
	// if s.fbClient != nil {
	// 	if err := s.fbClient.TrackPurchase(order, msg.From); err != nil {
	// 		// 打点失败不影响支付流程，仅记录错误
	// 		log.Printf("Facebook Purchase 事件打点失败: %v", err)
	// 	}
	// }

	// 5. 发送数数 Purchase 事件打点
	if s.ssClient != nil {
		if err := s.ssClient.TrackPurchase(order, msg.From); err != nil {
			// 打点失败不影响支付流程，仅记录错误
			log.Printf("数数 Purchase 事件打点失败: %v", err)
		}
	}

	return nil
}

// createInvoiceLink 创建发票链接
func (s *PaymentService) createInvoiceLink(orderID, title, description string, amount int64) (string, error) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/createInvoiceLink", s.botToken)

	req := CreateInvoiceLinkRequest{
		Title:       title,
		Description: description,
		Payload:     orderID,
		Currency:    CurrencyXTR,
		Prices: []Price{
			{
				Label:  title,
				Amount: amount,
			},
		},
	}

	resp, err := s.client.Post(url, "application/json", toJson(req))
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result CreateInvoiceLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if !result.OK {
		fmt.Printf("%+v", req)
		return "", fmt.Errorf(result.Result)
	}

	return result.Result, nil
}

// ==================== 辅助函数 ====================

// toJson 转换为JSON Reader
func toJson(v interface{}) *bytes.Buffer {
	buf := &bytes.Buffer{}
	json.NewEncoder(buf).Encode(v)
	return buf
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
