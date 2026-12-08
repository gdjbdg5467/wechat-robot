package main

import (
	"log"
	"net/http"
	"os"
	"wechat-robot-admin-backend/router"
	"wechat-robot-admin-backend/startup"
	"wechat-robot-admin-backend/vars"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// @title WeChat Robot Backend API
// @version 1.0
// @description wechat-robot-admin-backend 服务接口文档
// @BasePath /api/v1
// @query.collection.format multi
// @securityDefinitions.apikey ApiTokenAuth
// @in header
// @name X-API-Token

func main() {
	// 加载配置
	if err := startup.LoadConfig(); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if err := startup.SetupVars(); err != nil {
		log.Fatalf("初始化环境失败: %v", err)
	}
	if err := startup.AutoMigrate(); err != nil {
		log.Fatalf("自动迁移失败: %v", err)
	}
	// 启动HTTP服务
	gin.SetMode(os.Getenv("GIN_MODE"))
	app := gin.Default()
	store := cookie.NewStore([]byte(vars.SessionSecret))
	// gorilla/sessions v1.4.0 的 NewCookieStore 默认 Secure=true + SameSite=None，
	// 在纯 HTTP（如反向代理到 http）下浏览器会直接丢弃该 Cookie，导致登录后立刻掉回登录页。
	// 这里显式改为非 Secure + SameSite=Lax，https 与 http 均可正常保持登录态。
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 30,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	app.Use(sessions.Sessions("session", store))
	// 注册路由
	if err := router.RegisterRouter(app); err != nil {
		log.Fatalf("注册路由失败: %v", err)
	}
	// 启动服务
	if err := app.Run(":9000"); err != nil {
		log.Panicf("服务启动失败：%v", err)
	}
}
