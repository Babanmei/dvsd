package models

import "time"

// HardwareStatus 硬件状态
type HardwareStatus struct {
	DeviceType    string    `json:"device_type"`
	IsRunning     bool      `json:"is_running"`
	Channels      int       `json:"channels"`
	SampleRate    int       `json:"sample_rate"`
	StartTime     time.Time `json:"start_time,omitempty"`
	SamplesCount  int64     `json:"samples_count"`
	LastErrorTime time.Time `json:"last_error_time,omitempty"`
	LastError     string    `json:"last_error,omitempty"`
}

// ChannelConfig 通道配置
type ChannelConfig struct {
	ID          int     `json:"id" binding:"required"`
	Enabled     bool    `json:"enabled"`
	Name        string  `json:"name"`
	Gain        float64 `json:"gain"`
	Offset      float64 `json:"offset"`
	SampleRate  int     `json:"sample_rate"`
	Description string  `json:"description"`
}

// HardwareConfig 硬件配置
type HardwareConfig struct {
	DeviceType string          `json:"device_type"`
	SampleRate int             `json:"sample_rate"`
	Channels   []ChannelConfig `json:"channels"`
}

// StartRequest 启动采集请求
type StartRequest struct {
	Channels   []int `json:"channels,omitempty"`    // 要启动的通道，空表示全部
	SampleRate int   `json:"sample_rate,omitempty"` // 采样率，0表示使用默认值
}

// StopRequest 停止采集请求
type StopRequest struct {
	Channels []int `json:"channels,omitempty"` // 要停止的通道，空表示全部
}
