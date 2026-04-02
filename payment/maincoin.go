package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ==================== 主站API数据结构 ====================

// CoinPackage 金币套餐
type CoinPackage struct {
	PackageID          string  `json:"packageId"`
	Name               string  `json:"name"`
	Description        string  `json:"description"`
	CoinAmount         int     `json:"coinAmount"`
	Price              float64 `json:"price"`
	OriginalPrice      float64 `json:"originalPrice"`
	Currency           string  `json:"currency"`
	DiscountPercentage int     `json:"discountPercentage"`
	Status             int     `json:"status"` // 1=active, 2=inactive?
}

// CoinPackageListResponse 套餐列表响应
type CoinPackageListResponse struct {
	Code    int           `json:"code"`    // 0=success
	Info    string        `json:"info"`    // "ok"
	Data    []CoinPackage `json:"data"`
}

// AddCoinsRequest 加金币请求
type AddCoinsRequest struct {
	CoinAmount    int    `json:"coinAmount"`              // 金币数量
	Amount        int    `json:"amount"`                  // 金额（分为单位）
	Currency      string `json:"currency"`                // 货币类型
	Description   string `json:"description"`             // 描述
	TransactionID string `json:"transactionId"`           // 交易ID
	Provider      string `json:"provider"`                // 支付提供商
}

// AddCoinsResponse 加金币响应
type AddCoinsResponse struct {
	Code    int    `json:"code"`    // 0=success
	Info    string `json:"info"`    // "ok"
	Data    int    `json:"data"`    // 用户当前金币余额
}

// MainCoinClient 主站金币API客户端
type MainCoinClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewMainCoinClient 创建主站金币API客户端
func NewMainCoinClient(baseURL string) *MainCoinClient {
	return &MainCoinClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ==================== 套餐相关 API ====================

// GetCoinPackages 获取金币套餐列表
func (c *MainCoinClient) GetCoinPackages(siteID string) (*CoinPackageListResponse, error) {
	url := fmt.Sprintf("%s/api/payment/coins/package/list?siteId=%s", c.baseURL, siteID)

	log.Printf("获取套餐列表: URL=%s", url)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求主站失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("主站返回错误状态码: %d", resp.StatusCode)
	}

	var result CoinPackageListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("主站返回错误: code=%d, info=%s", result.Code, result.Info)
	}

	log.Printf("成功获取 %d 个套餐", len(result.Data))
	return &result, nil
}

// GetActivePackages 获取激活状态的套餐
func (c *MainCoinClient) GetActivePackages(siteID string) ([]CoinPackage, error) {
	resp, err := c.GetCoinPackages(siteID)
	if err != nil {
		return nil, err
	}

	// 过滤出激活状态的套餐
	var activePackages []CoinPackage
	for _, pkg := range resp.Data {
		// 根据数据推测：status=1 表示激活状态
		if pkg.Status == 1 {
			activePackages = append(activePackages, pkg)
		}
	}

	return activePackages, nil
}

// GetPackageByID 根据ID获取指定套餐
func (c *MainCoinClient) GetPackageByID(siteID, packageID string) (*CoinPackage, error) {
	resp, err := c.GetCoinPackages(siteID)
	if err != nil {
		return nil, err
	}

	for _, pkg := range resp.Data {
		if pkg.PackageID == packageID {
			return &pkg, nil
		}
	}

	return nil, fmt.Errorf("套餐不存在: packageId=%s", packageID)
}

// ==================== 加金币相关 API ====================

// AddCoins 为用户添加金币
func (c *MainCoinClient) AddCoins(siteID, authToken string, req *AddCoinsRequest) (*AddCoinsResponse, error) {
	url := fmt.Sprintf("%s/api/internal/coins/add", c.baseURL)

	log.Printf("调用主站加金币API: URL=%s, CoinAmount=%d, Amount=%d", url, req.CoinAmount, req.Amount)

	// 将请求转换为JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("编码请求失败: %w", err)
	}

	// 创建HTTP请求
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置必要的Header
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Site-Id", siteID)
	httpReq.Header.Set("Authorization", authToken)

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求主站失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("主站返回错误状态码: %d", resp.StatusCode)
	}

	// 解析响应
	var result AddCoinsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("主站返回错误: code=%d, info=%s", result.Code, result.Info)
	}

	log.Printf("成功加金币: CoinAmount=%d, 当前余额=%d", req.CoinAmount, result.Data)
	return &result, nil
}
