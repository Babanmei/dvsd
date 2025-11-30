# DVS 插件化系统架构

## 概述

本实现计划为 dvsd 系统设计 RESTful API 服务器框架 - 一个支持 DVS 硬件控制和数据采集的系统，具有插件化信号处理能力。服务器使用 Gin 框架，支持动态加载由多种语言（Python、C++ 等）编译的数据处理算法（.so 文件）。

**实现范围：**
- ✅ 完整的插件系统框架（加载器、注册表、执行器）
- ✅ RESTful API 路由和处理器框架
- ✅ 接口定义和数据模型
- ⚠️ 硬件控制和数据采集：提供接口定义和占位实现，由您自行实现
- ⚠️ 具体算法插件：提供示例框架，由您自行实现

## 用户审核要求

> [!IMPORTANT]
> **插件接口设计**
> 
> 插件系统使用统一的函数签名和元数据：
> - **函数签名**: `int32 Process(void* inputData, int32 inputSize, void* outputData, int32* outputSize, char* errorMsg, int32 errorMsgSize)`
> - **元数据格式**: JSON 格式，包含插件名称、版本、作者、描述、输入/输出规格
> - **返回码**: 0 = 成功，负数 = 错误码
> 
> 这个设计是否符合您的需求？

---

## Proposed Changes

### Core Server Structure

#### [NEW] [go.mod](file:///Users/bernie/Codes/dvsd/go.mod)
Update module dependencies to include Gin, logrus, and other required packages.

#### [MODIFY] [main.go](file:///Users/bernie/Codes/dvsd/main.go)
Replace placeholder code with server initialization, plugin loading, and graceful shutdown.

---

### Configuration Management

#### [NEW] [config/config.go](file:///Users/bernie/Codes/dvsd/config/config.go)
Configuration structure and loader for server settings, hardware parameters, and plugin directories.

#### [NEW] [config.yaml](file:///Users/bernie/Codes/dvsd/config.yaml)
YAML configuration file with server port, plugin paths, hardware settings, and logging configuration.

---

### Plugin System

#### [NEW] [pkg/plugin/interface.go](file:///Users/bernie/Codes/dvsd/pkg/plugin/interface.go)
Defines the plugin interface, metadata structure, and common types for plugin communication.

#### [NEW] [pkg/plugin/loader.go](file:///Users/bernie/Codes/dvsd/pkg/plugin/loader.go)
CGO-based plugin loader that dynamically loads .so files, extracts metadata, and validates plugin compatibility.

#### [NEW] [pkg/plugin/registry.go](file:///Users/bernie/Codes/dvsd/pkg/plugin/registry.go)
Plugin registry for managing loaded plugins, providing thread-safe access, and handling plugin lifecycle.

#### [NEW] [pkg/plugin/executor.go](file:///Users/bernie/Codes/dvsd/pkg/plugin/executor.go)
Plugin execution engine that handles data marshaling, plugin invocation, and error handling.

---

### Models and DTOs

#### [NEW] [internal/models/hardware.go](file:///Users/bernie/Codes/dvsd/internal/models/hardware.go)
Data models for hardware configuration, channel settings, and acquisition parameters.

#### [NEW] [internal/models/data.go](file:///Users/bernie/Codes/dvsd/internal/models/data.go)
Data models for acquired data, waveforms, and processed results.

#### [NEW] [internal/models/plugin.go](file:///Users/bernie/Codes/dvsd/internal/models/plugin.go)
Data models for plugin metadata, execution requests, and responses.

---

### API Handlers

#### [NEW] [internal/handler/hardware_handler.go](file:///Users/bernie/Codes/dvsd/internal/handler/hardware_handler.go)
RESTful handlers for hardware control operations:
- `POST /api/v1/hardware/start` - Start data acquisition
- `POST /api/v1/hardware/stop` - Stop data acquisition
- `GET /api/v1/hardware/status` - Get hardware status
- `PUT /api/v1/hardware/config` - Update hardware configuration
- `GET /api/v1/hardware/channels` - List available channels
- `PUT /api/v1/hardware/channels/:id` - Configure specific channel

#### [NEW] [internal/handler/data_handler.go](file:///Users/bernie/Codes/dvsd/internal/handler/data_handler.go)
RESTful handlers for data acquisition and retrieval:
- `GET /api/v1/data/realtime` - Get real-time data stream (WebSocket)
- `GET /api/v1/data/channels/:id` - Get data from specific channel
- `POST /api/v1/data/query` - Query historical data with filters
- `GET /api/v1/data/export` - Export data in various formats

#### [NEW] [internal/handler/plugin_handler.go](file:///Users/bernie/Codes/dvsd/internal/handler/plugin_handler.go)
RESTful handlers for plugin management:
- `GET /api/v1/plugins` - List all loaded plugins
- `GET /api/v1/plugins/:name` - Get plugin details and metadata
- `POST /api/v1/plugins/load` - Load a plugin from file path
- `POST /api/v1/plugins/unload/:name` - Unload a plugin
- `POST /api/v1/plugins/:name/execute` - Execute plugin with input data
- `POST /api/v1/plugins/reload/:name` - Reload a plugin

#### [NEW] [internal/handler/system_handler.go](file:///Users/bernie/Codes/dvsd/internal/handler/system_handler.go)
RESTful handlers for system operations:
- `GET /api/v1/system/health` - Health check endpoint
- `GET /api/v1/system/info` - System information
- `GET /api/v1/system/metrics` - System metrics and statistics

---

### 服务层（Service Layer）

#### [NEW] [internal/service/hardware_service.go](file:///Users/bernie/Codes/dvsd/internal/service/hardware_service.go)
硬件控制的业务逻辑接口定义，包括采集卡通信和通道管理。**提供接口和占位实现，具体实现由您完成**。

#### [NEW] [internal/service/data_service.go](file:///Users/bernie/Codes/dvsd/internal/service/data_service.go)
数据采集、缓冲和存储的业务逻辑接口定义。**提供接口和占位实现，具体实现由您完成**。

#### [NEW] [internal/service/plugin_service.go](file:///Users/bernie/Codes/dvsd/internal/service/plugin_service.go)
插件生命周期管理和执行编排的业务逻辑。**完整实现**。

---

### Router Configuration

#### [NEW] [internal/router/router.go](file:///Users/bernie/Codes/dvsd/internal/router/router.go)
Gin router setup with middleware (CORS, logging, recovery), route registration, and API versioning.

---

### Utilities

#### [NEW] [pkg/utils/response.go](file:///Users/bernie/Codes/dvsd/pkg/utils/response.go)
Standardized JSON response helpers for success and error responses.

#### [NEW] [pkg/utils/errors.go](file:///Users/bernie/Codes/dvsd/pkg/utils/errors.go)
Custom error types and error handling utilities.

---

### 示例插件（Example Plugins）

#### [NEW] [examples/plugins/cpp/echo_plugin.cpp](file:///Users/bernie/Codes/dvsd/examples/plugins/cpp/echo_plugin.cpp)
C++ 插件示例模板，实现简单的回显功能，展示插件接口和元数据格式。**作为模板参考，实际算法由您实现**。

#### [NEW] [examples/plugins/cpp/Makefile](file:///Users/bernie/Codes/dvsd/examples/plugins/cpp/Makefile)
编译 C++ 插件为 .so 文件的 Makefile。

#### [NEW] [examples/plugins/python/echo_plugin.py](file:///Users/bernie/Codes/dvsd/examples/plugins/python/echo_plugin.py)
Python 插件示例模板，使用 ctypes 包装器。**作为模板参考，实际算法由您实现**。

#### [NEW] [examples/plugins/python/build.sh](file:///Users/bernie/Codes/dvsd/examples/plugins/python/build.sh)
使用 Cython 或 ctypes 将 Python 插件编译为 .so 的构建脚本。

---

### Documentation

#### [NEW] [docs/API.md](file:///Users/bernie/Codes/dvsd/docs/API.md)
Complete API documentation with endpoint descriptions, request/response examples, and error codes.

#### [NEW] [docs/PLUGIN_DEVELOPMENT.md](file:///Users/bernie/Codes/dvsd/docs/PLUGIN_DEVELOPMENT.md)
Plugin development guide with interface specifications, metadata format, examples in C++ and Python, and best practices.

#### [NEW] [README.md](file:///Users/bernie/Codes/dvsd/README.md)
Project overview, quick start guide, architecture diagram, and links to detailed documentation.

---

## Architecture Diagram

```mermaid
graph TB
    subgraph "Client Layer"
        A[REST Client]
        B[WebSocket Client]
    end
    
    subgraph "API Layer - Gin Framework"
        C[Router & Middleware]
        D[Hardware Handler]
        E[Data Handler]
        F[Plugin Handler]
        G[System Handler]
    end
    
    subgraph "Service Layer"
        H[Hardware Service]
        I[Data Service]
        J[Plugin Service]
    end
    
    subgraph "Plugin System"
        K[Plugin Registry]
        L[Plugin Loader]
        M[Plugin Executor]
        N[Plugin 1 - FFT]
        O[Plugin 2 - Filter]
        P[Plugin N - Custom]
    end
    
    subgraph "Hardware Layer"
        Q[Acquisition Card Driver]
        R[DVS Hardware]
    end
    
    A --> C
    B --> C
    C --> D
    C --> E
    C --> F
    C --> G
    
    D --> H
    E --> I
    F --> J
    G --> H
    
    H --> Q
    Q --> R
    
    I --> H
    I --> J
    
    J --> K
    J --> L
    J --> M
    
    K --> N
    K --> O
    K --> P
    
    M --> N
    M --> O
    M --> P
```

## Plugin Interface Specification

### Function Signature (C ABI)

```c
// Unified plugin entry point
// Returns: 0 on success, negative error code on failure
int32_t Process(
    void* inputData,      // Pointer to input data buffer
    int32_t inputSize,    // Size of input data in bytes
    void* outputData,     // Pointer to output data buffer
    int32_t* outputSize,  // In: max output size, Out: actual output size
    char* errorMsg,       // Buffer for error message
    int32_t errorMsgSize  // Size of error message buffer
);

// Metadata retrieval function
const char* GetMetadata();
```

### Metadata Format (JSON)

```json
{
  "name": "fft_processor",
  "version": "1.0.0",
  "author": "DVS Team",
  "description": "Fast Fourier Transform signal processor",
  "language": "C++",
  "input": {
    "type": "float32_array",
    "description": "Time-domain signal data",
    "min_size": 64,
    "max_size": 65536
  },
  "output": {
    "type": "complex64_array",
    "description": "Frequency-domain FFT result"
  },
  "parameters": {
    "window_type": {
      "type": "string",
      "default": "hanning",
      "options": ["hanning", "hamming", "blackman"]
    },
    "normalize": {
      "type": "boolean",
      "default": true
    }
  }
}
```

## API Endpoint Summary

### Hardware Control
- `POST /api/v1/hardware/start` - Start acquisition
- `POST /api/v1/hardware/stop` - Stop acquisition
- `GET /api/v1/hardware/status` - Get status
- `PUT /api/v1/hardware/config` - Update config
- `GET /api/v1/hardware/channels` - List channels
- `PUT /api/v1/hardware/channels/:id` - Configure channel

### Data Acquisition
- `GET /api/v1/data/realtime` - WebSocket stream
- `GET /api/v1/data/channels/:id` - Channel data
- `POST /api/v1/data/query` - Query historical data
- `GET /api/v1/data/export` - Export data

### Plugin Management
- `GET /api/v1/plugins` - List plugins
- `GET /api/v1/plugins/:name` - Plugin details
- `POST /api/v1/plugins/load` - Load plugin
- `POST /api/v1/plugins/unload/:name` - Unload plugin
- `POST /api/v1/plugins/:name/execute` - Execute plugin
- `POST /api/v1/plugins/reload/:name` - Reload plugin

### System
- `GET /api/v1/system/health` - Health check
- `GET /api/v1/system/info` - System info
- `GET /api/v1/system/metrics` - Metrics

## Verification Plan

### Automated Tests
1. **Unit Tests**: Test plugin loader, registry, and executor with mock plugins
2. **Integration Tests**: Test API endpoints with test server
3. **Plugin Tests**: Compile and test example C++ and Python plugins

### Manual Verification
1. **Plugin Loading**: Verify plugins load correctly and metadata is parsed
2. **API Testing**: Use Postman/curl to test all endpoints
3. **Data Flow**: Test end-to-end data acquisition → plugin processing → response
4. **Error Handling**: Test invalid plugins, malformed requests, hardware errors
5. **Performance**: Test plugin execution performance and concurrent requests

### Commands to Run
```bash
# Build the server
go build -o dvsd main.go

# Run the server
./dvsd

# Build example C++ plugin
cd examples/plugins/cpp && make

# Build example Python plugin
cd examples/plugins/python && bash build.sh

# Run tests
go test ./...
```
