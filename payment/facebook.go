package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// FacebookClient Facebook Conversions API 客户端
type FacebookClient struct {
	accessToken string
	datasetID   string
	apiVersion  string
	client      *http.Client
}

// NewFacebookClient 创建 Facebook 客户端
func NewFacebookClient(accessToken, datasetID, apiVersion string) *FacebookClient {
	if apiVersion == "" {
		apiVersion = "v18.0"
	}
	return &FacebookClient{
		accessToken: accessToken,
		datasetID:   datasetID,
		apiVersion:  apiVersion,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// TrackPurchase 发送 Purchase 事件到 Facebook
func (fb *FacebookClient) TrackPurchase(order *Order, telegramUser *User) error {
	// 如果没有配置 Facebook，直接返回
	if fb.accessToken == "" || fb.datasetID == "" {
		log.Printf("Facebook Pixel 未配置，跳过打点")
		return nil
	}

	// 构建 custom_data
	customData := map[string]interface{}{
		"currency": "USD",
		"value":    float64(order.Price) / 100, // 数值类型
		"order_id": order.TransactionID,
	}

	// 添加商品名称
	if order.Description != "" {
		customData["content_name"] = order.Description
	}

	// 添加商品ID -> content_ids/content_type
	if packageID, ok := order.PaymentPayload["package_id"]; ok {
		customData["content_ids"] = []string{packageID}
		customData["content_type"] = "product"
	}

	// 添加金币数量
	if order.CoinAmount > 0 {
		customData["coin_amount"] = order.CoinAmount
	}

	// user_data 使用 Telegram 用户 ID 作为 external_id
	userData := map[string]interface{}{
		"external_id": fmt.Sprintf("%d", telegramUser.ID),
	}

	// 构建事件数据
	event := map[string]interface{}{
		"event_name":    "Purchase",
		"event_time":    time.Now().Unix(),
		"action_source": "app",
		"user_data":     userData,
		"custom_data":   customData,
	}

	// 构建请求数据
	requestBody := map[string]interface{}{
		"data": []interface{}{event},
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("JSON序列化失败: %w", err)
	}

	// 构建请求 URL
	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/events", fb.apiVersion, fb.datasetID)

	// 发送 HTTP POST 请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	// 添加 access token 到 URL
	q := req.URL.Query()
	q.Add("access_token", fb.accessToken)
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Content-Type", "application/json")

	resp, err := fb.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Facebook API 返回错误状态码: %d", resp.StatusCode)
	}

	log.Printf("Facebook Purchase 事件发送成功: TransactionID=%s", order.TransactionID)
	return nil
}
