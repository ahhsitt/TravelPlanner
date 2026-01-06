// Package api 提供HTTP API层功能
package api

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/ahhsitt/travel-planner/internal/api/handlers"
	"github.com/ahhsitt/travel-planner/internal/config"
	"github.com/ahhsitt/travel-planner/internal/logger"
)

// SetupRouter 创建并配置Gin路由器
func SetupRouter(cfg *config.Config) *gin.Engine {
	// 设置Gin模式
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// 添加中间件
	router.Use(gin.Recovery())
	router.Use(requestLogger())
	router.Use(corsMiddleware(cfg))

	// 根端点
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"name":    "TravelPlanner API",
			"version": "1.0.0",
			"status":  "running",
			"docs":    "/docs",
		})
	})

	// 健康检查
	router.GET("/health", handlers.HealthCheck)

	// API路由
	api := router.Group("/api")
	{
		// 旅行规划路由
		trip := api.Group("/trip")
		{
			trip.POST("/plan", handlers.PlanTrip)
			trip.GET("/health", handlers.TripHealthCheck)
		}

		// POI路由
		poi := api.Group("/poi")
		{
			poi.GET("/search", handlers.SearchPOI)
		}

		// 地图路由
		mapRoutes := api.Group("/map")
		{
			mapRoutes.GET("/weather", handlers.GetWeather)
			mapRoutes.POST("/route", handlers.PlanRoute)
		}

		// 图片路由
		photos := api.Group("/photos")
		{
			photos.GET("/search", handlers.SearchPhotos)
		}
	}

	return router
}

// requestLogger 创建请求日志中间件
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		// 处理请求
		c.Next()

		// 请求处理后记录日志
		latency := time.Since(start)
		status := c.Writer.Status()

		logger.Info("HTTP请求",
			"method", method,
			"path", path,
			"status", status,
			"latency", latency,
		)
	}
}

// corsMiddleware 创建CORS跨域中间件
func corsMiddleware(cfg *config.Config) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
