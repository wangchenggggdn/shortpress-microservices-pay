package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ShenshuClient 数数（Shenshu/ThinkingData）客户端
type ShenshuClient struct {
	appID  string
	url    string
	client *http.Client
}

// NewShenshuClient 创建数数客户端
func NewShenshuClient(appID string) *ShenshuClient {
	return &ShenshuClient{
		appID: appID,
		url:   "https://ta-receiver.mojoly.net/sync_json",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// TrackPurchase 发送 Purchase 事件到数数
func (ss *ShenshuClient) TrackPurchase(order *Order, telegramUser *User) error {
	// 如果没有配置数数 appID，直接返回
	if ss.appID == "" {
		log.Printf("数数打点未配置，跳过打点")
		return nil
	}

	// 构建用户唯一标识
	accountID := fmt.Sprintf("telegram_%d", telegramUser.ID)
	if telegramUser == nil {
		accountID = order.TransactionID
	}

	// 优先使用订单的创建时间；如果缺失则回退到当前服务器时间
	eventTime := time.Unix(order.CreatedAt, 0)
	if order.CreatedAt == 0 {
		eventTime = time.Now()
	}
	// 正常情况下按 America/Los_Angeles 时区展示；如果时区加载失败，则回退为手动减 16 小时
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err == nil {
		eventTime = eventTime.In(loc)
	} else {
		eventTime = eventTime.Add(-16 * time.Hour)
	}

	// 数数要求 #time 为 "yyyy-MM-dd HH:mm:ss.SSS" 或 "yyyy-MM-dd HH:mm:ss" 格式的字符串
	const shenshuTimeLayout = "2006-01-02 15:04:05.000"

	// 构建事件数据（使用新的 API 格式）
	eventData := map[string]interface{}{
		"#type":       "track",
		"#event_name": "purchase",
		"#time":       eventTime.Format(shenshuTimeLayout),
		"#account_id": accountID,
		"properties": map[string]interface{}{
			"order_id":       order.TransactionID,
			"product_id":     order.PaymentPayload["package_id"],
			"product_name":   order.Description,
			"coin_amount":    order.CoinAmount,
			"revenue":        float64(order.Price) / 100,
			"revenue_actual": float64(order.Price) / 100,
			"payment_method": "telegram_stars",
			"currency":       "USD",
			"site_id":        order.SiteID,
		},
	}

	// 构建请求数据
	requestBody := map[string]interface{}{
		"appid": ss.appID,
		"data":  eventData,
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 发送 HTTP POST 请求
	req, err := http.NewRequest("POST", ss.url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := ss.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("数数API返回错误状态码: %d", resp.StatusCode)
	}

	log.Printf("数数 Purchase 事件发送成功: TransactionID=%s, Revenue=%.2f",
		order.TransactionID, float64(order.Price)/100)

	return nil
}
