package handler

import (
	"dvsd/pkg/utils"
	"runtime"

	"github.com/gin-gonic/gin"
)

// SystemHandler 系统处理器
type SystemHandler struct{}

// NewSystemHandler 创建系统处理器
func NewSystemHandler() *SystemHandler {
	return &SystemHandler{}
}

// Health 健康检查
// @Summary 健康检查
// @Tags System
// @Produce json
// @Success 200 {object} utils.Response
// @Router /api/v1/system/health [get]
func (h *SystemHandler) Health(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"status": "healthy",
	})
}

// GetInfo 获取系统信息
// @Summary 获取系统信息
// @Tags System
// @Produce json
// @Success 200 {object} utils.Response
// @Router /api/v1/system/info [get]
func (h *SystemHandler) GetInfo(c *gin.Context) {
	info := gin.H{
		"version":       "1.0.0",
		"go_version":    runtime.Version(),
		"os":            runtime.GOOS,
		"arch":          runtime.GOARCH,
		"num_cpu":       runtime.NumCPU(),
		"num_goroutine": runtime.NumGoroutine(),
	}

	utils.SuccessResponse(c, info)
}

// GetMetrics 获取系统指标
// @Summary 获取系统指标
// @Tags System
// @Produce json
// @Success 200 {object} utils.Response
// @Router /api/v1/system/metrics [get]
func (h *SystemHandler) GetMetrics(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	metrics := gin.H{
		"memory": gin.H{
			"alloc":       m.Alloc,
			"total_alloc": m.TotalAlloc,
			"sys":         m.Sys,
			"num_gc":      m.NumGC,
		},
		"goroutines": runtime.NumGoroutine(),
		"cpu_count":  runtime.NumCPU(),
	}

	utils.SuccessResponse(c, metrics)
}
