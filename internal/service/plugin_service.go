package service

import (
	"dvsd/internal/models"
	"dvsd/pkg/plugin"
	"time"

	"github.com/sirupsen/logrus"
)

// PluginService 插件服务接口
type PluginService interface {
	// ListPlugins 列出所有插件
	ListPlugins() []models.PluginInfo

	// GetPlugin 获取插件详情
	GetPlugin(name string) (*models.PluginDetail, error)

	// LoadPlugin 加载插件
	LoadPlugin(path string) error

	// UnloadPlugin 卸载插件
	UnloadPlugin(name string) error

	// ReloadPlugin 重新加载插件
	ReloadPlugin(name string) error

	// ExecutePlugin 执行插件
	ExecutePlugin(name string, req *models.PluginExecuteRequest) (*models.PluginExecuteResponse, error)
}

// pluginServiceImpl 插件服务实现
type pluginServiceImpl struct {
	registry *plugin.Registry
	executor *plugin.Executor
}

// NewPluginService 创建插件服务实例
func NewPluginService(registry *plugin.Registry, executor *plugin.Executor) PluginService {
	return &pluginServiceImpl{
		registry: registry,
		executor: executor,
	}
}

// ListPlugins 列出所有插件
func (s *pluginServiceImpl) ListPlugins() []models.PluginInfo {
	metadataList := s.registry.List()
	pluginInfos := make([]models.PluginInfo, 0, len(metadataList))

	for _, metadata := range metadataList {
		pluginInfos = append(pluginInfos, models.PluginInfo{
			Name:        metadata.Name,
			Version:     metadata.Version,
			Author:      metadata.Author,
			Description: metadata.Description,
			Language:    metadata.Language,
			Extra:       metadata.Extra,
		})
	}

	return pluginInfos
}

// GetPlugin 获取插件详情
func (s *pluginServiceImpl) GetPlugin(name string) (*models.PluginDetail, error) {
	p, err := s.registry.Get(name)
	if err != nil {
		return nil, err
	}

	metadata := p.GetMetadata()
	return &models.PluginDetail{
		PluginInfo: models.PluginInfo{
			Name:        metadata.Name,
			Version:     metadata.Version,
			Author:      metadata.Author,
			Description: metadata.Description,
			Language:    metadata.Language,
			Path:        p.GetPath(),
			Extra:       metadata.Extra,
		},
		Input:      metadata.Input,
		Output:     metadata.Output,
		Parameters: metadata.Parameters,
	}, nil
}

// LoadPlugin 加载插件
func (s *pluginServiceImpl) LoadPlugin(path string) error {
	logrus.Infof("加载插件: %s", path)
	return s.registry.LoadFromFile(path)
}

// UnloadPlugin 卸载插件
func (s *pluginServiceImpl) UnloadPlugin(name string) error {
	logrus.Infof("卸载插件: %s", name)
	return s.registry.Unregister(name)
}

// ReloadPlugin 重新加载插件
func (s *pluginServiceImpl) ReloadPlugin(name string) error {
	logrus.Infof("重新加载插件: %s", name)
	return s.registry.Reload(name)
}

// ExecutePlugin 执行插件
func (s *pluginServiceImpl) ExecutePlugin(name string, req *models.PluginExecuteRequest) (*models.PluginExecuteResponse, error) {
	startTime := time.Now()

	outputData, err := s.executor.Execute(name, req.InputData)
	duration := time.Since(startTime)

	if err != nil {
		return &models.PluginExecuteResponse{
			Success:  false,
			Error:    err.Error(),
			Duration: duration.String(),
		}, nil
	}

	return &models.PluginExecuteResponse{
		Success:    true,
		OutputData: outputData,
		Duration:   duration.String(),
		Metadata: map[string]interface{}{
			"input_size":  len(req.InputData),
			"output_size": len(outputData),
		},
	}, nil
}
