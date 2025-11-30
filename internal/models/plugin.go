package models

import "dvsd/pkg/plugin"

// PluginInfo 插件信息（用于列表展示）
type PluginInfo struct {
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Author      string                 `json:"author"`
	Description string                 `json:"description"`
	Language    string                 `json:"language"`
	Path        string                 `json:"path"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

// PluginDetail 插件详细信息
type PluginDetail struct {
	PluginInfo
	Input      plugin.IOSpec               `json:"input"`
	Output     plugin.IOSpec               `json:"output"`
	Parameters map[string]plugin.ParamSpec `json:"parameters,omitempty"`
}

// LoadPluginRequest 加载插件请求
type LoadPluginRequest struct {
	Path string `json:"path" binding:"required"`
}

// UnloadPluginRequest 卸载插件请求
type UnloadPluginRequest struct {
	Name string `json:"name" binding:"required"`
}

// PluginExecuteRequest 插件执行请求（API 层）
type PluginExecuteRequest struct {
	InputData  []byte                 `json:"input_data" binding:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// PluginExecuteResponse 插件执行响应（API 层）
type PluginExecuteResponse struct {
	Success    bool                   `json:"success"`
	OutputData []byte                 `json:"output_data,omitempty"`
	Error      string                 `json:"error,omitempty"`
	Duration   string                 `json:"duration,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}
