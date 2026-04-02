package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"shortpress-pay/config"
	"shortpress-pay/payment"
)

// ==================== API 服务器 ====================

// Server API 服务器
type Server struct {
	http        *gin.Engine
	service     payment.Service
	mainCoinAPI *payment.MainCoinClient
}

// NewServer 创建服务器
func NewServer(service payment.Service, mainCoinAPI *payment.MainCoinClient) *Server {
	gin.SetMode(gin.ReleaseMode)
	server := &Server{
		service:     service,
		mainCoinAPI: mainCoinAPI,
		http:        gin.New(),
	}

	server.http.Use(gin.Recovery())
	server.setupRoutes()

	return server
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	s.http.POST("/create-payment", s.createPayment) // 创建支付
	s.http.GET("/check-status", s.checkStatus)      // 查询订单状态
	s.http.POST("/webhook/telegram", s.telegramWebhook)
}

// ==================== API 处理器 ====================
// createPayment 创建支付
func (s *Server) createPayment(c *gin.Context) {
	var req payment.CreatePaymentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误: " + err.Error(),
		})
		return
	}

	// 从 Header 获取 Authorization token
	authToken := c.GetHeader("Authorization")
	if authToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 Authorization header",
		})
		return
	}

	req.AuthToken = authToken
	req.SiteID = c.GetHeader("X-Site-Id")

	// 调用支付服务创建订单（会自动从主站获取套餐信息）
	resp, err := s.service.CreatePayment(&req)
	if err != nil || resp.Error != "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": resp.Error,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":     resp.OrderID,
		"invoice_link": resp.InvoiceLink,
		"status":       resp.Status,
		"created_at":   resp.CreatedAt,
	})
}

// checkStatus 查询订单状态
func (s *Server) checkStatus(c *gin.Context) {
	orderID := c.Query("order_id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少order_id参数",
		})
		return
	}

	order, err := s.service.GetOrder(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "订单不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":   order.OrderID,
		"status":     order.Status,
		"amount":     order.Amount,
		"created_at": order.CreatedAt,
		"updated_at": order.UpdatedAt,
	})
}

// telegramWebhook Telegram Webhook
func (s *Server) telegramWebhook(c *gin.Context) {
	var update payment.Update
	if err := c.ShouldBindJSON(&update); err != nil {
		log.Printf("解析Webhook失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}

	// 调用支付服务处理 Webhook，获取事件类型
	event, err := s.service.HandleWebhook(&update)
	if err != nil {
		log.Printf("处理Webhook失败: %v", err)
	}

	// 根据事件类型处理后续逻辑
	switch event.Type {
	case payment.WebhookEventPreCheckoutQuery:
		// Pre-Checkout Query 事件
		log.Printf("[Webhook] Pre-Checkout Query: OrderID=%s, QueryID=%s",
			event.OrderID, event.QueryID)

	case payment.WebhookEventSuccessfulPayment:
		// Successful Payment 事件
		log.Printf("[Webhook] Successful Payment: OrderID=%s, MessageID=%d",
			event.OrderID, event.MessageID)

	case payment.WebhookEventUnknown:
		log.Printf("[Webhook] Unknown Event")
	}

	c.JSON(http.StatusOK, gin.H{})
}

// ==================== 启动服务器 ====================

// Run 启动服务器
func (s *Server) Run() error {
	log.Printf("支付服务器启动，监听端口: %s", config.Port)
	return s.http.Run(config.Port)
}

// main 主函数
func main() {
	// 创建主站金币API客户端
	mainCoinAPI := payment.NewMainCoinClient(config.MainSiteAPI)

	// 创建 Facebook 客户端（如果配置了）
	var fbClient *payment.FacebookClient
	if config.FacebookPixelID != "" && config.FacebookAccessToken != "" {
		fbClient = payment.NewFacebookClient(config.FacebookAccessToken, config.FacebookPixelID, "v18.0")
		log.Printf("Facebook Conversions API 已启用: DatasetID=%s", config.FacebookPixelID)
	} else {
		log.Printf("Facebook Conversions API 未配置")
	}

	// 创建数数客户端（如果配置了）
	var ssClient *payment.ShenshuClient
	if config.ShenshuAppID != "" {
		ssClient = payment.NewShenshuClient(config.ShenshuAppID)
		log.Printf("数数打点已启用: AppID=%s", config.ShenshuAppID)
	} else {
		log.Printf("数数打点未配置")
	}

	// 创建支付服务
	store := payment.NewMemoryOrderStore()
	service := payment.NewService(config.BotToken, store, mainCoinAPI, fbClient, ssClient)

	// 创建并启动服务器
	server := NewServer(service, mainCoinAPI)
	if err := server.Run(); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
