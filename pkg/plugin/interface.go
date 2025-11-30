package plugin

/*
#include <stdlib.h>
#include <stdint.h>

// 插件处理函数签名
typedef int32_t (*ProcessFunc)(void* inputData, int32_t inputSize, void* outputData, int32_t* outputSize, char* errorMsg, int32_t errorMsgSize);

// 插件元数据获取函数签名
typedef const char* (*GetMetadataFunc)();
*/
import "C"
import (
	"encoding/json"
	"fmt"
)

// ProcessFunc 插件处理函数类型
type ProcessFunc C.ProcessFunc

// GetMetadataFunc 插件元数据获取函数类型
type GetMetadataFunc C.GetMetadataFunc

// Metadata 插件元数据
type Metadata struct {
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Author      string                 `json:"author"`
	Description string                 `json:"description"`
	Language    string                 `json:"language"`
	Input       IOSpec                 `json:"input"`
	Output      IOSpec                 `json:"output"`
	Parameters  map[string]ParamSpec   `json:"parameters,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

// IOSpec 输入/输出规格
type IOSpec struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	MinSize     int    `json:"min_size,omitempty"`
	MaxSize     int    `json:"max_size,omitempty"`
}

// ParamSpec 参数规格
type ParamSpec struct {
	Type        string        `json:"type"`
	Default     interface{}   `json:"default,omitempty"`
	Description string        `json:"description,omitempty"`
	Options     []interface{} `json:"options,omitempty"`
}

// Plugin 插件接口
type Plugin interface {
	// GetMetadata 获取插件元数据
	GetMetadata() *Metadata

	// Process 执行插件处理
	Process(inputData []byte) ([]byte, error)

	// Unload 卸载插件
	Unload() error

	// GetPath 获取插件文件路径
	GetPath() string
}

// ExecuteRequest 插件执行请求
type ExecuteRequest struct {
	PluginName string                 `json:"plugin_name" binding:"required"`
	InputData  []byte                 `json:"input_data" binding:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// ExecuteResponse 插件执行响应
type ExecuteResponse struct {
	Success    bool                   `json:"success"`
	OutputData []byte                 `json:"output_data,omitempty"`
	Error      string                 `json:"error,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// ErrorCode 错误码
const (
	ErrSuccess            = 0
	ErrInvalidInput       = -1
	ErrInvalidOutput      = -2
	ErrProcessingFailed   = -3
	ErrInsufficientMemory = -4
	ErrNotImplemented     = -5
	ErrUnknown            = -99
)

// ParseMetadata 解析元数据 JSON
func ParseMetadata(metadataJSON string) (*Metadata, error) {
	var metadata Metadata
	if err := json.Unmarshal([]byte(metadataJSON), &metadata); err != nil {
		return nil, fmt.Errorf("解析元数据失败: %w", err)
	}
	return &metadata, nil
}

// Validate 验证元数据
func (m *Metadata) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("插件名称不能为空")
	}
	if m.Version == "" {
		return fmt.Errorf("插件版本不能为空")
	}
	if m.Input.Type == "" {
		return fmt.Errorf("输入类型不能为空")
	}
	if m.Output.Type == "" {
		return fmt.Errorf("输出类型不能为空")
	}
	return nil
}
