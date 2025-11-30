package handler

import (
	"dvsd/internal/models"
	"dvsd/internal/service"
	"dvsd/pkg/utils"

	"github.com/gin-gonic/gin"
)

// PluginHandler 插件处理器
type PluginHandler struct {
	service service.PluginService
}

// NewPluginHandler 创建插件处理器
func NewPluginHandler(service service.PluginService) *PluginHandler {
	return &PluginHandler{
		service: service,
	}
}

// ListPlugins 列出所有插件
// @Summary 列出所有插件
// @Tags Plugin
// @Produce json
// @Success 200 {object} utils.Response{data=[]models.PluginInfo}
// @Router /api/v1/plugins [get]
func (h *PluginHandler) ListPlugins(c *gin.Context) {
	plugins := h.service.ListPlugins()
	utils.SuccessResponse(c, plugins)
}

// GetPlugin 获取插件详情
// @Summary 获取插件详情
// @Tags Plugin
// @Produce json
// @Param name path string true "插件名称"
// @Success 200 {object} utils.Response{data=models.PluginDetail}
// @Router /api/v1/plugins/:name [get]
func (h *PluginHandler) GetPlugin(c *gin.Context) {
	name := c.Param("name")
	plugin, err := h.service.GetPlugin(name)
	if err != nil {
		utils.NotFound(c, err)
		return
	}

	utils.SuccessResponse(c, plugin)
}

// LoadPlugin 加载插件
// @Summary 加载插件
// @Tags Plugin
// @Accept json
// @Produce json
// @Param request body models.LoadPluginRequest true "加载请求"
// @Success 200 {object} utils.Response
// @Router /api/v1/plugins/load [post]
func (h *PluginHandler) LoadPlugin(c *gin.Context) {
	var req models.LoadPluginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	if err := h.service.LoadPlugin(req.Path); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "插件加载成功", nil)
}

// UnloadPlugin 卸载插件
// @Summary 卸载插件
// @Tags Plugin
// @Produce json
// @Param name path string true "插件名称"
// @Success 200 {object} utils.Response
// @Router /api/v1/plugins/unload/:name [post]
func (h *PluginHandler) UnloadPlugin(c *gin.Context) {
	name := c.Param("name")
	if err := h.service.UnloadPlugin(name); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "插件卸载成功", nil)
}

// ExecutePlugin 执行插件
// @Summary 执行插件
// @Tags Plugin
// @Accept json
// @Produce json
// @Param name path string true "插件名称"
// @Param request body models.PluginExecuteRequest true "执行请求"
// @Success 200 {object} utils.Response{data=models.PluginExecuteResponse}
// @Router /api/v1/plugins/:name/execute [post]
func (h *PluginHandler) ExecutePlugin(c *gin.Context) {
	name := c.Param("name")

	var req models.PluginExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err)
		return
	}

	response, err := h.service.ExecutePlugin(name, &req)
	if err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessResponse(c, response)
}

// ReloadPlugin 重新加载插件
// @Summary 重新加载插件
// @Tags Plugin
// @Produce json
// @Param name path string true "插件名称"
// @Success 200 {object} utils.Response
// @Router /api/v1/plugins/reload/:name [post]
func (h *PluginHandler) ReloadPlugin(c *gin.Context) {
	name := c.Param("name")
	if err := h.service.ReloadPlugin(name); err != nil {
		utils.InternalError(c, err)
		return
	}

	utils.SuccessWithMessage(c, "插件重新加载成功", nil)
}
