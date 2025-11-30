package main

import (
	"context"
	"dvsd/config"
	"dvsd/internal/handler"
	"dvsd/internal/router"
	"dvsd/internal/service"
	"dvsd/pkg/plugin"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
)

func main() {
	// 加载配置
	cfg, err := config.Load("config.yaml")
	if err != nil {
		logrus.Fatalf("加载配置文件失败: %v", err)
	}

	// 初始化日志
	initLogger(cfg.Logging)

	logrus.Info("DVS 系统启动中...")

	// 创建插件注册表
	registry := plugin.NewRegistry()

	// 自动加载插件目录中的插件
	if cfg.Plugin.AutoLoad {
		if err := registry.LoadFromDirectory(cfg.Plugin.Directory); err != nil {
			logrus.Warnf("自动加载插件失败: %v", err)
		}
	}

	// 创建插件执行器
	executor := plugin.NewExecutor(registry, cfg.Plugin.MaxConcurrent)

	// 创建服务
	hardwareService := service.NewHardwareService()
	dataService := service.NewDataService()
	pluginService := service.NewPluginService(registry, executor)

	// 创建处理器
	hardwareHandler := handler.NewHardwareHandler(hardwareService)
	dataHandler := handler.NewDataHandler(dataService)
	pluginHandler := handler.NewPluginHandler(pluginService)
	systemHandler := handler.NewSystemHandler()

	// 创建路由
	r := router.NewRouter(hardwareHandler, dataHandler, pluginHandler, systemHandler)
	engine := r.Setup(cfg.Server.Mode)

	// 创建 HTTP 服务器
	addr := cfg.Server.GetAddr()
	srv := &http.Server{
		Addr:    addr,
		Handler: engine,
	}

	// 启动服务器
	go func() {
		logrus.Infof("服务器启动在 %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("正在关闭服务器...")

	// 卸载所有插件
	if err := registry.UnloadAll(); err != nil {
		logrus.Errorf("卸载插件失败: %v", err)
	}

	// 关闭 HTTP 服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Errorf("服务器关闭失败: %v", err)
	}

	logrus.Info("服务器已关闭")
}

// initLogger 初始化日志
func initLogger(cfg config.LoggingConfig) {
	// 设置日志级别
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	// 设置日志格式
	if cfg.Format == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	// 设置输出
	if cfg.Output == "file" {
		file, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			logrus.Warnf("无法打开日志文件: %v，使用标准输出", err)
		} else {
			logrus.SetOutput(file)
		}
	}
}
