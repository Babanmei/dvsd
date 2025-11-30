package handler

import (
	"dvsd/internal/models"
	"dvsd/internal/service"
	"dvsd/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// HardwareHandler 硬件控制处理器
type HardwareHandler struct {
	service service.HardwareService
}

// NewHardwareHandler 创建硬件处理器
func NewHardwareHandler(service service.HardwareService) *HardwareHandler {
	return &HardwareHandler{
		service: service,
	}
}

// Start 启动数据采集
// @Summary 启动数据采集
// @Tags Hardware
// @Accept json
// @Produce json
// @Param request body models.StartRequest true "启动请求"
// @Success 200 {object} utils.Response
// @Router /api/v1/hardware/start [post]
func (h *HardwareHandler) Start(c *gin.Context) {
	var req models.StartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	if err := h.service.Start(&req); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "数据采集已启动", nil)
}

// Stop 停止数据采集
// @Summary 停止数据采集
// @Tags Hardware
// @Accept json
// @Produce json
// @Param request body models.StopRequest true "停止请求"
// @Success 200 {object} utils.Response
// @Router /api/v1/hardware/stop [post]
func (h *HardwareHandler) Stop(c *gin.Context) {
	var req models.StopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	if err := h.service.Stop(&req); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "数据采集已停止", nil)
}

// GetStatus 获取硬件状态
// @Summary 获取硬件状态
// @Tags Hardware
// @Produce json
// @Success 200 {object} utils.Response{data=models.HardwareStatus}
// @Router /api/v1/hardware/status [get]
func (h *HardwareHandler) GetStatus(c *gin.Context) {
	status, err := h.service.GetStatus()
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, status)
}

// GetConfig 获取硬件配置
// @Summary 获取硬件配置
// @Tags Hardware
// @Produce json
// @Success 200 {object} utils.Response{data=models.HardwareConfig}
// @Router /api/v1/hardware/config [get]
func (h *HardwareHandler) GetConfig(c *gin.Context) {
	config, err := h.service.GetConfig()
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, config)
}

// UpdateConfig 更新硬件配置
// @Summary 更新硬件配置
// @Tags Hardware
// @Accept json
// @Produce json
// @Param config body models.HardwareConfig true "硬件配置"
// @Success 200 {object} utils.Response
// @Router /api/v1/hardware/config [put]
func (h *HardwareHandler) UpdateConfig(c *gin.Context) {
	var config models.HardwareConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		utils.BadRequest(c, err)
		return
	}

	if err := h.service.UpdateConfig(&config); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "硬件配置已更新", nil)
}

// GetChannels 获取所有通道配置
// @Summary 获取所有通道配置
// @Tags Hardware
// @Produce json
// @Success 200 {object} utils.Response{data=[]models.ChannelConfig}
// @Router /api/v1/hardware/channels [get]
func (h *HardwareHandler) GetChannels(c *gin.Context) {
	channels, err := h.service.GetChannels()
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, channels)
}

// GetChannel 获取指定通道配置
// @Summary 获取指定通道配置
// @Tags Hardware
// @Produce json
// @Param id path int true "通道ID"
// @Success 200 {object} utils.Response{data=models.ChannelConfig}
// @Router /api/v1/hardware/channels/:id [get]
func (h *HardwareHandler) GetChannel(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, err)
		return
	}

	channel, err := h.service.GetChannel(channelID)
	if err != nil {
		utils.NotFound(c, err)
		return
	}

	utils.SuccessResponse(c, channel)
}

// UpdateChannel 更新通道配置
// @Summary 更新通道配置
// @Tags Hardware
// @Accept json
// @Produce json
// @Param id path int true "通道ID"
// @Param config body models.ChannelConfig true "通道配置"
// @Success 200 {object} utils.Response
// @Router /api/v1/hardware/channels/:id [put]
func (h *HardwareHandler) UpdateChannel(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, err)
		return
	}

	var config models.ChannelConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		utils.BadRequest(c, err)
		return
	}

	if err := h.service.UpdateChannel(channelID, &config); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "通道配置已更新", nil)
}
