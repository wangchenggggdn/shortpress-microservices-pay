package config

import (
	"os"
)

// getEnv 从环境变量获取配置，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

var (
	// Port 服务监听端口 (可通过环境变量 PORT 覆盖，默认 8081)
	Port = func() string {
		port := getEnv("PORT", "8081")
		return ":" + port
	}()

	// BotToken Telegram Bot Token (必须通过环境变量 TELEGRAM_BOT_TOKEN 提供)
	BotToken = getEnv("TELEGRAM_BOT_TOKEN", "8543195332:AAHYZuet4WD8dKdbzQBeMY7aHZGnUZwKSME")

	// MainSiteAPI 主站API地址 (可通过环境变量 MAIN_SITE_API 覆盖)
	MainSiteAPI = getEnv("MAIN_SITE_API", "http://localhost:8000")

	// FacebookPixelID Facebook Pixel ID (可选，用于 Facebook Purchase 事件打点)
	FacebookPixelID = getEnv("FACEBOOK_PIXEL_ID", "905540855186929")

	// FacebookAccessToken Facebook Access Token (可选，用于 Conversions API)
	FacebookAccessToken = getEnv("FACEBOOK_ACCESS_TOKEN", "EAAH8migLdZAABQ6nm1dY43i0TNj2GQR3igsMU8F45MjWqrtXqwfa0VLYoSDYAMZAnpkBrvZA46D62UyiEgZAQYpzj4Q4XGs8pYdfqVwsUzIWEWSkK44lp8smxgvhOhBSwNkYzOvz9cpmTagokkHzNPwgdrIh0TayJ4ZC0qdiltdUT0k0y8ntZAnqgeNhX9vkdrhwZDZD")

	// ShenshuAppID 数数（ThinkingData）应用ID，用于购买事件打点
	ShenshuAppID = getEnv("SHENSHU_APP_ID", "f1b5c41b749442e889414f227eb17a75")
)
