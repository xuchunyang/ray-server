# Ray Server

本地调试服务器，用 Go 实现，替代 Ray Desktop App。通过 Web UI 查看调试信息。

## 功能

- 接收 Ray 协议的 HTTP POST payload
- Web UI 实时展示（1秒轮询）
- 支持多种 payload 类型：log、json、table、sql、request、response、exception、image、screen、clear
- 按 screen 分组筛选
- 暗色主题，JSON/SQL 语法高亮
- 每条记录支持复制
- 链式调用属性展示（颜色、标签、大小）

## 安装

```bash
# 从源码编译
go build -o ray-server .

# 或直接运行
go run main.go
```

## 使用

```bash
# 默认端口 23517
./ray-server

# 自定义端口
./ray-server -port 8080

# 查看帮助
./ray-server -help
```

启动后访问 http://localhost:23517 查看 Web UI。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/` | 接收 Ray payload |
| `GET` | `/` | Web UI 页面 |
| `GET` | `/api/entries` | 获取记录列表（支持 `?screen=xxx` 筛选） |
| `GET` | `/api/screens` | 获取分组列表 |
| `POST` | `/api/clear` | 清空记录 |

## Ray 协议

```json
POST http://localhost:23517/
Content-Type: application/json

{
  "uuid": "uuid-v4",
  "payloads": [
    {
      "type": "log",
      "content": { "values": ["hello"] },
      "origin": {
        "function_name": "ray",
        "file": "/path/to/file.php",
        "line_number": 18,
        "hostname": "dev-machine"
      },
      "meta": {
        "color": "green",
        "label": "Success"
      }
    }
  ],
  "meta": {
    "php_version": "8.3.0",
    "client_name": "ray-think",
    "client_version": "1.0.0"
  }
}
```

## Payload 类型

| type | 说明 | content 示例 |
|------|------|-------------|
| `log` | 普通日志 | `{"values": ["hello", 123]}` |
| `json` | JSON 数据 | `{"value": {...}, "label": "User"}` |
| `table` | 表格 | `{"values": [{...}], "label": "Users"}` |
| `sql` | SQL 查询 | `{"sql": "...", "bindings": [], "time_ms": 12.5}` |
| `request` | HTTP 请求 | `{"method": "GET", "url": "/api/users"}` |
| `response` | HTTP 响应 | `{"status": 200, "body": {...}}` |
| `exception` | 异常 | `{"class": "...", "message": "...", "trace": []}` |
| `image` | 图片 | `{"values": ["https://..."]}` |
| `screen` | 切换分组 | `{"name": "订单模块"}` |
| `clear` | 清空界面 | `{}` |

## Payload Meta（链式属性）

| 字段 | 说明 | 示例 |
|------|------|------|
| `color` | 颜色标记 | `blue`, `green`, `orange`, `red`, `purple`, `gray`, `yellow` |
| `label` | 标签文本 | `"Success"` |
| `size` | 大小 | `small`, `large` |
| `hidden` | 隐藏 | `true` |

## 测试

```bash
# 使用 curl 测试脚本
./test-client.sh

# 手动发送
curl -X POST http://localhost:23517/ \
  -H 'Content-Type: application/json' \
  -d '{"uuid":"test","payloads":[{"type":"log","content":{"values":["hello"]},"origin":{},"meta":{"color":"green","label":"Test"}}],"meta":{}}'
```

## 配合客户端使用

- [ray-think](https://github.com/xuchunyang/ray-think) - ThinkPHP 8 客户端

## License

MIT
