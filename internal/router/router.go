package router

import (
	"dvsd/internal/handler"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Router 路由器
type Router struct {
	engine          *gin.Engine
	hardwareHandler *handler.HardwareHandler
	dataHandler     *handler.DataHandler
	pluginHandler   *handler.PluginHandler
	systemHandler   *handler.SystemHandler
}

// NewRouter 创建路由器
func NewRouter(
	hardwareHandler *handler.HardwareHandler,
	dataHandler *handler.DataHandler,
	pluginHandler *handler.PluginHandler,
	systemHandler *handler.SystemHandler,
) *Router {
	return &Router{
		hardwareHandler: hardwareHandler,
		dataHandler:     dataHandler,
		pluginHandler:   pluginHandler,
		systemHandler:   systemHandler,
	}
}

// Setup 设置路由
func (r *Router) Setup(mode string) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(mode)

	r.engine = gin.New()

	// 中间件
	r.engine.Use(gin.Recovery())
	r.engine.Use(LoggerMiddleware())
	r.engine.Use(CORSMiddleware())

	// API v1 路由组
	v1 := r.engine.Group("/api/v1")
	{
		// 硬件控制路由
		hardware := v1.Group("/hardware")
		{
			hardware.POST("/start", r.hardwareHandler.Start)
			hardware.POST("/stop", r.hardwareHandler.Stop)
			hardware.GET("/status", r.hardwareHandler.GetStatus)
			hardware.GET("/config", r.hardwareHandler.GetConfig)
			hardware.PUT("/config", r.hardwareHandler.UpdateConfig)
			hardware.GET("/channels", r.hardwareHandler.GetChannels)
			hardware.GET("/channels/:id", r.hardwareHandler.GetChannel)
			hardware.PUT("/channels/:id", r.hardwareHandler.UpdateChannel)
		}

		// 数据采集路由
		data := v1.Group("/data")
		{
			data.GET("/realtime", r.dataHandler.GetRealtimeData)
			data.GET("/channels/:id", r.dataHandler.GetChannelData)
			data.POST("/query", r.dataHandler.QueryData)
			data.POST("/export", r.dataHandler.ExportData)
		}

		// 插件管理路由
		plugins := v1.Group("/plugins")
		{
			plugins.GET("", r.pluginHandler.ListPlugins)
			plugins.GET("/:name", r.pluginHandler.GetPlugin)
			plugins.POST("/load", r.pluginHandler.LoadPlugin)
			plugins.POST("/unload/:name", r.pluginHandler.UnloadPlugin)
			plugins.POST("/:name/execute", r.pluginHandler.ExecutePlugin)
			plugins.POST("/reload/:name", r.pluginHandler.ReloadPlugin)
		}

		// 系统路由
		system := v1.Group("/system")
		{
			system.GET("/health", r.systemHandler.Health)
			system.GET("/info", r.systemHandler.GetInfo)
			system.GET("/metrics", r.systemHandler.GetMetrics)
		}
	}

	return r.engine
}

// GetEngine 获取 Gin 引擎
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}

// LoggerMiddleware 日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		duration := time.Since(startTime)
		logrus.WithFields(logrus.Fields{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"duration":   duration,
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}).Info("HTTP Request")
	}
}

// CORSMiddleware CORS 中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
