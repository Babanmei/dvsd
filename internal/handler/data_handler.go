package handler

import (
	"dvsd/internal/models"
	"dvsd/internal/service"
	"dvsd/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DataHandler 数据处理器
type DataHandler struct {
	service service.DataService
}

// NewDataHandler 创建数据处理器
func NewDataHandler(service service.DataService) *DataHandler {
	return &DataHandler{
		service: service,
	}
}

// GetRealtimeData WebSocket 实时数据流
// @Summary WebSocket 实时数据流
// @Tags Data
// @Produce json
// @Param channel_ids query string false "通道ID列表，逗号分隔"
// @Success 200 {object} utils.Response
// @Router /api/v1/data/realtime [get]
func (h *DataHandler) GetRealtimeData(c *gin.Context) {
	// TODO: 实现 WebSocket 升级和实时数据推送
	// 这需要使用 gorilla/websocket 或 Gin 的 WebSocket 支持
	utils.InternalError(c, utils.ErrNotFound)
}

// GetChannelData 获取指定通道的数据
// @Summary 获取指定通道的数据
// @Tags Data
// @Produce json
// @Param id path int true "通道ID"
// @Param max_points query int false "最大点数"
// @Success 200 {object} utils.Response{data=models.Waveform}
// @Router /api/v1/data/channels/:id [get]
func (h *DataHandler) GetChannelData(c *gin.Context) {
	channelID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, err)
		return
	}

	maxPoints := 1000
	if mp := c.Query("max_points"); mp != "" {
		if parsed, err := strconv.Atoi(mp); err == nil {
			maxPoints = parsed
		}
	}

	waveform, err := h.service.GetChannelData(channelID, maxPoints)
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, waveform)
}

// QueryData 查询历史数据
// @Summary 查询历史数据
// @Tags Data
// @Accept json
// @Produce json
// @Param request body models.DataQueryRequest true "查询请求"
// @Success 200 {object} utils.Response{data=models.DataQueryResponse}
// @Router /api/v1/data/query [post]
func (h *DataHandler) QueryData(c *gin.Context) {
	var req models.DataQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	response, err := h.service.QueryData(&req)
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, response)
}

// ExportData 导出数据
// @Summary 导出数据
// @Tags Data
// @Accept json
// @Produce application/octet-stream
// @Param request body models.ExportRequest true "导出请求"
// @Success 200 {file} binary
// @Router /api/v1/data/export [post]
func (h *DataHandler) ExportData(c *gin.Context) {
	var req models.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	data, err := h.service.ExportData(&req)
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	// 设置响应头
	c.Header("Content-Disposition", "attachment; filename=export."+req.Format)
	c.Header("Content-Type", "application/octet-stream")
	c.Data(200, "application/octet-stream", data)
}
