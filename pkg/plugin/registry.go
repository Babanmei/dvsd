package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/sirupsen/logrus"
)

// Registry 插件注册表
type Registry struct {
	plugins map[string]Plugin
	mu      sync.RWMutex
}

// NewRegistry 创建新的插件注册表
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[string]Plugin),
	}
}

// Register 注册插件
func (r *Registry) Register(plugin Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metadata := plugin.GetMetadata()
	if _, exists := r.plugins[metadata.Name]; exists {
		return fmt.Errorf("插件 %s 已存在", metadata.Name)
	}

	r.plugins[metadata.Name] = plugin
	logrus.Infof("插件已注册: %s", metadata.Name)
	return nil
}

// Unregister 注销插件
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("插件 %s 不存在", name)
	}

	if err := plugin.Unload(); err != nil {
		return fmt.Errorf("卸载插件失败: %w", err)
	}

	delete(r.plugins, name)
	logrus.Infof("插件已注销: %s", name)
	return nil
}

// Get 获取插件
func (r *Registry) Get(name string) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("插件 %s 不存在", name)
	}

	return plugin, nil
}

// List 列出所有插件
func (r *Registry) List() []*Metadata {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metadataList := make([]*Metadata, 0, len(r.plugins))
	for _, plugin := range r.plugins {
		metadataList = append(metadataList, plugin.GetMetadata())
	}

	return metadataList
}

// Count 获取插件数量
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.plugins)
}

// LoadFromDirectory 从目录加载所有插件
func (r *Registry) LoadFromDirectory(directory string) error {
	logrus.Infof("从目录加载插件: %s", directory)

	// 检查目录是否存在
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		logrus.Warnf("插件目录不存在: %s", directory)
		return nil
	}

	// 遍历目录
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("读取插件目录失败: %w", err)
	}

	loadedCount := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// 只加载 .so 文件
		if !strings.HasSuffix(entry.Name(), ".so") {
			continue
		}

		pluginPath := filepath.Join(directory, entry.Name())
		if err := r.LoadFromFile(pluginPath); err != nil {
			logrus.Errorf("加载插件 %s 失败: %v", pluginPath, err)
			continue
		}

		loadedCount++
	}

	logrus.Infof("从目录 %s 加载了 %d 个插件", directory, loadedCount)
	return nil
}

// LoadFromFile 从文件加载插件
func (r *Registry) LoadFromFile(path string) error {
	plugin, err := LoadPlugin(path)
	if err != nil {
		return err
	}

	return r.Register(plugin)
}

// Reload 重新加载插件
func (r *Registry) Reload(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("插件 %s 不存在", name)
	}

	path := plugin.GetPath()

	// 卸载旧插件
	if err := plugin.Unload(); err != nil {
		return fmt.Errorf("卸载旧插件失败: %w", err)
	}

	// 加载新插件
	newPlugin, err := LoadPlugin(path)
	if err != nil {
		return fmt.Errorf("重新加载插件失败: %w", err)
	}

	r.plugins[name] = newPlugin
	logrus.Infof("插件已重新加载: %s", name)
	return nil
}

// UnloadAll 卸载所有插件
func (r *Registry) UnloadAll() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var errors []error
	for name, plugin := range r.plugins {
		if err := plugin.Unload(); err != nil {
			errors = append(errors, fmt.Errorf("卸载插件 %s 失败: %w", name, err))
		}
	}

	r.plugins = make(map[string]Plugin)

	if len(errors) > 0 {
		return fmt.Errorf("卸载部分插件失败: %v", errors)
	}

	logrus.Info("所有插件已卸载")
	return nil
}
