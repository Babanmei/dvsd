package models

import "time"

// DataPoint 数据点
type DataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	ChannelID int       `json:"channel_id"`
}

// Waveform 波形数据
type Waveform struct {
	ChannelID  int       `json:"channel_id"`
	StartTime  time.Time `json:"start_time"`
	SampleRate int       `json:"sample_rate"`
	Data       []float64 `json:"data"`
	Length     int       `json:"length"`
}

// DataQueryRequest 数据查询请求
type DataQueryRequest struct {
	ChannelIDs []int     `json:"channel_ids" binding:"required"`
	StartTime  time.Time `json:"start_time" binding:"required"`
	EndTime    time.Time `json:"end_time" binding:"required"`
	MaxPoints  int       `json:"max_points,omitempty"` // 最大返回点数，0表示不限制
	Downsample bool      `json:"downsample,omitempty"` // 是否降采样
}

// DataQueryResponse 数据查询响应
type DataQueryResponse struct {
	Waveforms   []Waveform `json:"waveforms"`
	TotalPoints int        `json:"total_points"`
	Downsampled bool       `json:"downsampled"`
}

// RealtimeDataMessage WebSocket 实时数据消息
type RealtimeDataMessage struct {
	Type      string      `json:"type"` // "data", "status", "error"
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// ExportRequest 数据导出请求
type ExportRequest struct {
	ChannelIDs []int     `json:"channel_ids" binding:"required"`
	StartTime  time.Time `json:"start_time" binding:"required"`
	EndTime    time.Time `json:"end_time" binding:"required"`
	Format     string    `json:"format" binding:"required"` // "csv", "json", "binary"
}
