package plugin

import (
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// Executor 插件执行器
type Executor struct {
	registry      *Registry
	maxConcurrent int
	semaphore     chan struct{}
	mu            sync.Mutex
}

// NewExecutor 创建新的插件执行器
func NewExecutor(registry *Registry, maxConcurrent int) *Executor {
	if maxConcurrent <= 0 {
		maxConcurrent = 10
	}

	return &Executor{
		registry:      registry,
		maxConcurrent: maxConcurrent,
		semaphore:     make(chan struct{}, maxConcurrent),
	}
}

// Execute 执行插件
func (e *Executor) Execute(pluginName string, inputData []byte) ([]byte, error) {
	// 获取插件
	plugin, err := e.registry.Get(pluginName)
	if err != nil {
		return nil, err
	}

	// 获取信号量（限制并发）
	e.semaphore <- struct{}{}
	defer func() { <-e.semaphore }()

	startTime := time.Now()
	logrus.Debugf("开始执行插件: %s, 输入大小: %d bytes", pluginName, len(inputData))

	// 执行插件
	outputData, err := plugin.Process(inputData)
	if err != nil {
		logrus.Errorf("插件执行失败: %s, 错误: %v", pluginName, err)
		return nil, fmt.Errorf("插件执行失败: %w", err)
	}

	duration := time.Since(startTime)
	logrus.Infof("插件执行成功: %s, 耗时: %v, 输出大小: %d bytes", pluginName, duration, len(outputData))

	return outputData, nil
}

// ExecuteAsync 异步执行插件
func (e *Executor) ExecuteAsync(pluginName string, inputData []byte, callback func([]byte, error)) {
	go func() {
		outputData, err := e.Execute(pluginName, inputData)
		if callback != nil {
			callback(outputData, err)
		}
	}()
}

// ExecuteBatch 批量执行插件
func (e *Executor) ExecuteBatch(requests []ExecuteRequest) []ExecuteResponse {
	responses := make([]ExecuteResponse, len(requests))
	var wg sync.WaitGroup

	for i, req := range requests {
		wg.Add(1)
		go func(index int, request ExecuteRequest) {
			defer wg.Done()

			outputData, err := e.Execute(request.PluginName, request.InputData)
			if err != nil {
				responses[index] = ExecuteResponse{
					Success: false,
					Error:   err.Error(),
				}
			} else {
				responses[index] = ExecuteResponse{
					Success:    true,
					OutputData: outputData,
				}
			}
		}(i, req)
	}

	wg.Wait()
	return responses
}

// GetConcurrency 获取当前并发数
func (e *Executor) GetConcurrency() int {
	return len(e.semaphore)
}

// GetMaxConcurrency 获取最大并发数
func (e *Executor) GetMaxConcurrency() int {
	return e.maxConcurrent
}
