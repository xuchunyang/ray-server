package model

import "time"

// RayRequest 表示 Ray 客户端发送的完整请求
type RayRequest struct {
	UUID     string    `json:"uuid"`
	Payloads []Payload `json:"payloads"`
	Meta     Meta      `json:"meta"`
}

// Payload 表示单条调试消息
// Meta 字段用于存储链式调用的属性（label、color 等）
type Payload struct {
	Type    string         `json:"type"`
	Content any            `json:"content"`
	Origin  Origin         `json:"origin"`
	Meta    map[string]any `json:"meta,omitempty"`
}

// Origin 表示调用来源信息
type Origin struct {
	FunctionName string `json:"function_name"`
	File         string `json:"file"`
	LineNumber   int    `json:"line_number"`
	Hostname     string `json:"hostname"`
}

// Meta 表示客户端环境信息
type Meta struct {
	PHPVersion       string `json:"php_version"`
	RayPackageVersion string `json:"ray_package_version"`
	ClientName       string `json:"client_name"`
	ClientVersion    string `json:"client_version"`
}

// StoredEntry 表示存储在服务器端的一条记录（附加服务器端信息）
type StoredEntry struct {
	ID        string    `json:"id"`
	UUID      string    `json:"uuid"`
	Payload   Payload   `json:"payload"`
	Meta      Meta      `json:"meta"`
	Timestamp time.Time `json:"timestamp"`
	Screen    string    `json:"screen"` // 所属 screen 分组
}
