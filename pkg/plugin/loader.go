package plugin

/*
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"
import (
	"fmt"
	"unsafe"

	"github.com/sirupsen/logrus"
)

// soPlugin 动态库插件实现
type soPlugin struct {
	path         string
	handle       unsafe.Pointer
	processFunc  unsafe.Pointer
	metadataFunc unsafe.Pointer
	metadata     *Metadata
}

// LoadPlugin 从 .so 文件加载插件
func LoadPlugin(path string) (Plugin, error) {
	logrus.Infof("加载插件: %s", path)

	// 打开动态库
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	handle := C.dlopen(cPath, C.RTLD_LAZY)
	if handle == nil {
		errMsg := C.GoString(C.dlerror())
		return nil, fmt.Errorf("无法打开插件文件 %s: %s", path, errMsg)
	}

	// 查找 GetMetadata 函数
	metadataFuncName := C.CString("GetMetadata")
	defer C.free(unsafe.Pointer(metadataFuncName))

	metadataFunc := C.dlsym(handle, metadataFuncName)
	if metadataFunc == nil {
		C.dlclose(handle)
		return nil, fmt.Errorf("插件 %s 中未找到 GetMetadata 函数", path)
	}

	// 调用 GetMetadata 获取元数据
	type getMetadataFunc func() *C.char
	getMetadata := *(*getMetadataFunc)(unsafe.Pointer(&metadataFunc))
	metadataJSON := C.GoString(getMetadata())

	metadata, err := ParseMetadata(metadataJSON)
	if err != nil {
		C.dlclose(handle)
		return nil, fmt.Errorf("解析插件元数据失败: %w", err)
	}

	// 验证元数据
	if err := metadata.Validate(); err != nil {
		C.dlclose(handle)
		return nil, fmt.Errorf("插件元数据验证失败: %w", err)
	}

	// 查找 Process 函数
	processFuncName := C.CString("Process")
	defer C.free(unsafe.Pointer(processFuncName))

	processFunc := C.dlsym(handle, processFuncName)
	if processFunc == nil {
		C.dlclose(handle)
		return nil, fmt.Errorf("插件 %s 中未找到 Process 函数", path)
	}

	logrus.Infof("插件加载成功: %s (版本: %s)", metadata.Name, metadata.Version)

	return &soPlugin{
		path:         path,
		handle:       handle,
		processFunc:  processFunc,
		metadataFunc: metadataFunc,
		metadata:     metadata,
	}, nil
}

// GetMetadata 获取插件元数据
func (p *soPlugin) GetMetadata() *Metadata {
	return p.metadata
}

// Process 执行插件处理
func (p *soPlugin) Process(inputData []byte) ([]byte, error) {
	if p.processFunc == nil {
		return nil, fmt.Errorf("插件未正确加载")
	}

	inputSize := C.int32_t(len(inputData))
	var inputPtr unsafe.Pointer
	if len(inputData) > 0 {
		inputPtr = unsafe.Pointer(&inputData[0])
	}

	// 分配输出缓冲区（假设最大 10MB）
	maxOutputSize := C.int32_t(10 * 1024 * 1024)
	outputData := make([]byte, maxOutputSize)
	outputPtr := unsafe.Pointer(&outputData[0])
	outputSize := maxOutputSize

	// 分配错误消息缓冲区
	errorMsgSize := C.int32_t(1024)
	errorMsg := make([]byte, errorMsgSize)
	errorMsgPtr := (*C.char)(unsafe.Pointer(&errorMsg[0]))

	// 调用插件的 Process 函数
	type processFunc func(unsafe.Pointer, C.int32_t, unsafe.Pointer, *C.int32_t, *C.char, C.int32_t) C.int32_t
	process := *(*processFunc)(unsafe.Pointer(&p.processFunc))

	result := process(inputPtr, inputSize, outputPtr, &outputSize, errorMsgPtr, errorMsgSize)

	if result != ErrSuccess {
		errStr := C.GoString(errorMsgPtr)
		if errStr == "" {
			errStr = fmt.Sprintf("插件处理失败，错误码: %d", result)
		}
		return nil, fmt.Errorf("插件执行错误: %s", errStr)
	}

	// 返回实际输出数据
	return outputData[:outputSize], nil
}

// Unload 卸载插件
func (p *soPlugin) Unload() error {
	if p.handle != nil {
		logrus.Infof("卸载插件: %s", p.metadata.Name)
		C.dlclose(p.handle)
		p.handle = nil
		p.processFunc = nil
		p.metadataFunc = nil
	}
	return nil
}

// GetPath 获取插件文件路径
func (p *soPlugin) GetPath() string {
	return p.path
}
