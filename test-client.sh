#!/bin/bash
# Ray Server 测试脚本 - 使用 curl 模拟各种 payload 类型
# 用法: ./test-client.sh [server_url]

SERVER="${1:-http://localhost:23517}"

echo "📡 测试 Ray Server: $SERVER"
echo "---"

# 发送函数
send_ray() {
  local desc="$1"
  local payload="$2"
  echo "📤 发送: $desc"
  curl -s -X POST "$SERVER/" \
    -H "Content-Type: application/json" \
    -d "$payload" | jq .
  echo ""
  sleep 0.3
}

# 1. 普通 log
send_ray "普通日志 (log)" '{
  "uuid": "test-log-001",
  "payloads": [{
    "type": "log",
    "content": { "values": ["hello world", 123, true, null] },
    "origin": { "function_name": "ray", "file": "/app/src/Controller.php", "line_number": 18, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 2. JSON 数据
send_ray "JSON 数据 (json)" '{
  "uuid": "test-json-001",
  "payloads": [{
    "type": "json",
    "content": {
      "value": { "id": 1, "name": "张三", "roles": ["admin", "editor"], "profile": { "age": 28, "city": "北京" } },
      "label": "用户信息"
    },
    "origin": { "function_name": "ray", "file": "/app/src/Models/User.php", "line_number": 42, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 3. 表格
send_ray "表格数据 (table)" '{
  "uuid": "test-table-001",
  "payloads": [{
    "type": "table",
    "content": {
      "values": [
        { "id": 1, "name": "张三", "email": "zhangsan@example.com", "role": "admin" },
        { "id": 2, "name": "李四", "email": "lisi@example.com", "role": "editor" },
        { "id": 3, "name": "王五", "email": "wangwu@example.com", "role": "viewer" }
      ],
      "label": "用户列表"
    },
    "origin": { "function_name": "ray", "file": "/app/src/Controllers/UserController.php", "line_number": 56, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 4. SQL 查询
send_ray "SQL 查询 (sql)" '{
  "uuid": "test-sql-001",
  "payloads": [{
    "type": "sql",
    "content": {
      "sql": "SELECT * FROM users WHERE id = ? AND status = ?",
      "bindings": [1, "active"],
      "time_ms": 12.5,
      "connection": "mysql"
    },
    "origin": { "function_name": "ray", "file": "/app/src/Models/User.php", "line_number": 88, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 5. HTTP 请求
send_ray "HTTP 请求 (request)" '{
  "uuid": "test-request-001",
  "payloads": [{
    "type": "request",
    "content": {
      "method": "POST",
      "url": "/api/users",
      "headers": { "content-type": "application/json", "authorization": "Bearer xxx" },
      "query": { "page": 1 },
      "body": { "name": "张三", "email": "zhangsan@example.com" }
    },
    "origin": { "function_name": "ray", "file": "/app/src/Middleware/LogRequest.php", "line_number": 15, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 6. HTTP 响应
send_ray "HTTP 响应 (response)" '{
  "uuid": "test-response-001",
  "payloads": [{
    "type": "response",
    "content": {
      "status": 200,
      "headers": { "content-type": "application/json" },
      "body": { "ok": true, "data": { "id": 1, "name": "张三" } },
      "duration_ms": 35.8
    },
    "origin": { "function_name": "ray", "file": "/app/src/Middleware/LogResponse.php", "line_number": 28, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 7. 异常
send_ray "异常信息 (exception)" '{
  "uuid": "test-exception-001",
  "payloads": [{
    "type": "exception",
    "content": {
      "class": "RuntimeException",
      "message": "Something went wrong!",
      "file": "/app/src/Services/PaymentService.php",
      "line": 42,
      "trace": [
        { "file": "/app/src/Services/PaymentService.php", "line": 42, "function": "process", "class": "PaymentService", "type": "->" },
        { "file": "/app/src/Controllers/OrderController.php", "line": 18, "function": "create", "class": "OrderController", "type": "->" },
        { "file": "/app/vendor/framework/router.php", "line": 120, "function": "dispatch", "class": "Router", "type": "::" }
      ]
    },
    "origin": { "function_name": "ray", "file": "/app/src/Services/PaymentService.php", "line_number": 42, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 8. Screen 分组
send_ray "Screen 分组 (screen)" '{
  "uuid": "test-screen-001",
  "payloads": [{
    "type": "screen",
    "content": { "name": "用户模块" },
    "origin": { "function_name": "ray", "file": "/app/src/Controllers/UserController.php", "line_number": 10, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 在新 screen 下发送一条 log
send_ray "用户模块下的日志" '{
  "uuid": "test-screen-log-001",
  "payloads": [{
    "type": "log",
    "content": { "values": ["这条消息在「用户模块」分组下"] },
    "origin": { "function_name": "ray", "file": "/app/src/Controllers/UserController.php", "line_number": 25, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

# 切换到另一个 screen
send_ray "切换到订单模块" '{
  "uuid": "test-screen-002",
  "payloads": [{
    "type": "screen",
    "content": { "name": "订单模块" },
    "origin": { "function_name": "ray", "file": "/app/src/Controllers/OrderController.php", "line_number": 10, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

send_ray "订单模块下的日志" '{
  "uuid": "test-screen-log-002",
  "payloads": [{
    "type": "log",
    "content": { "values": ["这条消息在「订单模块」分组下"] },
    "origin": { "function_name": "ray", "file": "/app/src/Controllers/OrderController.php", "line_number": 30, "hostname": "dev-machine" }
  }],
  "meta": { "php_version": "8.3.0", "client_name": "test-curl", "client_version": "0.1.0" }
}'

echo "✅ 所有测试 payload 已发送完毕！"
echo "🌐 请访问 $SERVER 查看结果"
