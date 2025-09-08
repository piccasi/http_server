# HTTP Server

一个用 Go 语言从零开始构建的轻量级 HTTP(1.1) 服务器，支持路由、中间件、静态文件服务等功能。

## 功能特性

- ✅ **基础 HTTP 服务器**：基于 TCP 连接的原生 HTTP 协议解析
- ✅ **路由系统**：支持精确匹配、参数路由和通配符路由
- ✅ **HTTP 方法支持**：GET、POST、PUT、DELETE
- ✅ **请求体解析**：支持 JSON 和表单数据处理
- ✅ **文件上传下载**：支持文件上传、下载和列表功能
- ✅ **流式 HTTP 响应**：支持服务器发送事件(SSE)、分块传输、长轮询
- ✅ **中间件支持**：可插拔的中间件架构
- ✅ **静态文件服务**：支持 HTML、CSS、JS 等静态资源
- ✅ **错误恢复**：内置 panic 恢复中间件
- ✅ **请求日志**：自动记录请求信息和响应时间
- ✅ **单元测试**：完整的测试覆盖

## 项目结构

```
http_server/
├── main.go              # 主程序入口
├── engine/              # 核心引擎包
│   ├── engine.go        # 服务器核心实现
│   └── engine_test.go   # 单元测试
├── static/              # 静态文件目录
│   ├── index.html       # 示例 HTML 文件
│   └── css/
│       └── style.css    # 示例 CSS 文件
├── go.mod               # Go 模块文件
└── README.md            # 项目说明文档
```

## 快速开始

### 安装和运行

1. 克隆项目：
```bash
git clone <repository-url>
cd http_server
```

2. 编译项目：
```bash
go build
```

3. 运行服务器：
```bash
./http_server
```

服务器将在 `http://localhost:8080` 启动。

### 测试路由

- **首页**：`GET http://localhost:8080/`
- **问候页面**：`GET http://localhost:8080/hello`
- **用户信息**：`GET http://localhost:8080/users/123`
- **静态文件**：`GET http://localhost:8080/static/index.html`
- **交互式测试页面**：`GET http://localhost:8080/static/index.html`（包含所有API端点的测试界面）
- **测试 Panic 恢复**：`GET http://localhost:8080/panic`

## 使用示例

### 基本服务器设置

```go
package main

import (
    "http_server/engine"
)

func main() {
    // 创建服务器实例
    server := engine.NewServer(":8080")
    
    // 注册中间件
    server.Use(engine.RecoveryMiddleware)
    server.Use(engine.LoggingMiddleware)
    
    // 注册路由
    server.GET("/", func(req *engine.Request, resp *engine.Response) {
        resp.Body = []byte("Welcome!")
    })
    
    // 启动服务器
    server.ListenAndServe()
}
```

### HTTP 方法处理

#### POST 请求

```go
// JSON 数据处理
server.POST("/users", func(req *engine.Request, resp *engine.Response) {
    if strings.Contains(req.Headers["Content-Type"], "application/json") {
        // 处理 JSON 数据
        resp.SetHeader("Content-Type", "application/json")
        resp.Body = []byte(`{"message": "User created", "data": ` + string(req.Body) + `}`)
    } else {
        // 处理表单数据
        resp.SetHeader("Content-Type", "text/plain")
        resp.Body = []byte("Form data received: " + string(req.Body))
    }
})

// 登录示例
server.POST("/login", func(req *engine.Request, resp *engine.Response) {
    if strings.Contains(string(req.Body), "admin") {
        resp.SetHeader("Content-Type", "application/json")
        resp.Body = []byte(`{"status": "success", "token": "abc123"}`)
    } else {
        resp.StatusCode = 401
        resp.Body = []byte(`{"status": "error", "message": "Invalid credentials"}`)
    }
})
```

#### PUT 请求

```go
// 更新用户信息
server.PUT("/users/:id", func(req *engine.Request, resp *engine.Response) {
    userID := req.Params["id"]
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = []byte(`{"message": "User ` + userID + ` updated", "data": ` + string(req.Body) + `}`)
})

// 更新设置
server.PUT("/settings", func(req *engine.Request, resp *engine.Response) {
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = []byte(`{"message": "Settings updated", "data": ` + string(req.Body) + `}`)
})
```

#### DELETE 请求

```go
// 删除用户
server.DELETE("/users/:id", func(req *engine.Request, resp *engine.Response) {
    userID := req.Params["id"]
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = []byte(`{"message": "User ` + userID + ` deleted"}`)
})

// 删除文件
server.DELETE("/files/:filename", func(req *engine.Request, resp *engine.Response) {
    filename := req.Params["filename"]
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = []byte(`{"message": "File ` + filename + ` deleted"}`)
})

// 清除缓存
server.DELETE("/cache", func(req *engine.Request, resp *engine.Response) {
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = []byte(`{"message": "Cache cleared"}`)
})
```

### 文件上传下载

```go
// 文件上传
server.POST("/upload", func(req *engine.Request, resp *engine.Response) {
    filename := req.Headers["X-Filename"]
    if filename == "" {
        filename = "uploaded_file"
    }
    
    filepath := filepath.Join("uploads", filename)
    err := os.WriteFile(filepath, req.Body, 0644)
    if err != nil {
        resp.StatusCode = 500
        resp.Body = []byte("Upload failed")
        return
    }
    
    resp.Body = []byte("File uploaded successfully: " + filename)
})

// 文件下载
server.GET("/download/:filename", func(req *engine.Request, resp *engine.Response) {
    filename := req.Params["filename"]
    filepath := filepath.Join("uploads", filename)
    
    data, err := os.ReadFile(filepath)
    if err != nil {
        resp.StatusCode = 404
        resp.Body = []byte("File not found")
        return
    }
    
    resp.SetHeader("Content-Disposition", "attachment; filename=\""+filename+"\"")
    resp.Body = data
})

// 文件列表
server.GET("/files", func(req *engine.Request, resp *engine.Response) {
    files, err := os.ReadDir("uploads")
    if err != nil {
        resp.StatusCode = 500
        resp.Body = []byte("Error reading uploads directory")
        return
    }
    
    var fileList []string
    for _, file := range files {
        if !file.IsDir() {
            fileList = append(fileList, file.Name())
        }
    }
    
    fileListJSON, _ := json.Marshal(map[string]interface{}{
        "files": fileList,
    })
    resp.SetHeader("Content-Type", "application/json")
    resp.Body = fileListJSON
})
```

### 流式 HTTP 响应

```go
// 服务器发送事件 (SSE)
server.GET("/events", func(req *engine.Request, resp *engine.Response) {
    resp.SetHeader("Content-Type", "text/event-stream")
    resp.SetHeader("Cache-Control", "no-cache")
    resp.SetHeader("Connection", "keep-alive")
    
    // 开始流式传输
    err := resp.StartStream()
    if err != nil {
        return
    }
    
    // 发送事件
    for i := 1; i <= 10; i++ {
        eventData := fmt.Sprintf("data: Event %d at %s\n\n", i, time.Now().Format("15:04:05"))
        resp.WriteStream([]byte(eventData))
        time.Sleep(2 * time.Second)
    }
})

// 分块传输
server.GET("/chunked", func(req *engine.Request, resp *engine.Response) {
    resp.SetHeader("Content-Type", "text/plain")
    resp.SetHeader("Transfer-Encoding", "chunked")
    
    resp.StartStream()
    
    for i := 1; i <= 5; i++ {
        chunkData := fmt.Sprintf("Chunk %d: This is chunk number %d\n", i, i)
        chunkSize := fmt.Sprintf("%x\r\n", len(chunkData))
        
        resp.WriteStream([]byte(chunkSize))
        resp.WriteStream([]byte(chunkData))
        resp.WriteStream([]byte("\r\n"))
        
        time.Sleep(1 * time.Second)
    }
    
    resp.WriteStream([]byte("0\r\n\r\n")) // 结束块
})

// 长轮询
server.GET("/poll", func(req *engine.Request, resp *engine.Response) {
    resp.SetHeader("Content-Type", "application/json")
    resp.StartStream()
    
    // 模拟等待数据
    time.Sleep(5 * time.Second)
    
    responseData := fmt.Sprintf(`{"message": "Data received", "timestamp": "%s"}`, 
        time.Now().Format(time.RFC3339))
    resp.WriteStream([]byte(responseData))
})
```

### 路由类型

#### 1. 精确匹配
```go
server.GET("/hello", handler)
```

#### 2. 参数路由
```go
server.GET("/users/:id", func(req *engine.Request, resp *engine.Response) {
    userID := req.Params["id"]
    // 处理逻辑
})
```

#### 3. 静态文件服务
```go
server.Static("/static", "static") // 将 /static/* 映射到 static/ 目录
```

### 中间件

#### 内置中间件

- **LoggingMiddleware**：记录请求方法、路径和响应时间
- **RecoveryMiddleware**：捕获 panic 并返回 500 错误

#### 自定义中间件

```go
func CustomMiddleware(next engine.HandlerFunc) engine.HandlerFunc {
    return func(req *engine.Request, resp *engine.Response) {
        // 前置处理
        resp.SetHeader("X-Custom-Header", "value")
        
        // 调用下一个处理器
        next(req, resp)
        
        // 后置处理
    }
}

server.Use(CustomMiddleware)
```

## 运行测试

```bash
# 运行所有测试
go test ./...

# 运行 engine 包测试（详细输出）
go test ./engine -v

# 测试覆盖率
go test ./engine -cover
```

## API 端点测试

启动服务器后，可以测试以下端点：

### 基本路由
- `GET /hello` - 返回 "Hello, World!"
- `GET /users/123` - 返回用户 ID
- `GET /panic` - 测试 panic 恢复

### POST 请求
- `POST /users` - 创建用户（支持 JSON 和表单数据）
- `POST /login` - 用户登录

### PUT 请求
- `PUT /users/:id` - 更新用户信息
- `PUT /settings` - 更新设置

### DELETE 请求
- `DELETE /users/:id` - 删除用户
- `DELETE /files/:filename` - 删除文件
- `DELETE /cache` - 清除缓存

### 文件操作
- `POST /upload` - 上传文件（使用 X-Filename 头指定文件名）
- `GET /download/:filename` - 下载文件
- `GET /files` - 获取文件列表

### 流式响应
- `GET /events` - 服务器发送事件 (SSE)
- `GET /chunked` - 分块传输编码
- `GET /poll` - 长轮询

### 静态文件
- `GET /static/*` - 静态文件服务

### 测试示例

```bash
# 测试 POST 请求
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John", "email": "john@example.com"}'

# 测试 PUT 请求
curl -X PUT http://localhost:8080/users/123 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Updated", "email": "john.updated@example.com"}'

# 测试 DELETE 请求
curl -X DELETE http://localhost:8080/users/123

# 测试文件上传
curl -X POST http://localhost:8080/upload \
  -H "X-Filename: test.txt" \
  -d "Hello, World!"

# 测试 SSE
curl http://localhost:8080/events

# 测试分块传输
curl http://localhost:8080/chunked
```

### 交互式测试

访问 `http://localhost:8080/static/index.html` 可以使用交互式测试页面，该页面提供了：

- **GET 请求测试**：测试基本路由和参数路由
- **POST 请求测试**：测试用户创建、登录、文件上传
- **PUT 请求测试**：测试用户更新、设置更新
- **DELETE 请求测试**：测试用户删除、文件删除、缓存清除
- **特殊功能测试**：SSE、分块传输、文件下载等
- **Panic 测试**：测试错误恢复机制

所有测试都提供实时响应显示和错误处理。

## 架构设计

### 核心组件

1. **Server**：HTTP 服务器主体，负责监听连接和处理请求
2. **Router**：路由器，负责路由注册和匹配
3. **Request**：HTTP 请求对象，包含方法、URI、头部等信息
4. **Response**：HTTP 响应对象，包含状态码、头部、响应体
5. **Middleware**：中间件系统，支持请求/响应处理链

### 请求处理流程

```
客户端请求 → TCP 连接 → HTTP 解析 → 路由匹配 → 中间件链 → 处理器 → 响应
```

### 路由匹配优先级

1. **通配符路由**：`/static/*filepath`
2. **参数路由**：`/users/:id`
3. **精确匹配**：`/hello`
4. **404 处理**：未匹配时返回 404

## 性能特性

- **并发处理**：每个连接使用独立的 goroutine
- **零依赖**：仅使用 Go 标准库
- **内存高效**：复用连接和缓冲区
- **快速路由**：基于 map 的高效路由查找

## 开发历程

这个项目经历了以下开发阶段：

1. **Phase 1-2**：基础 TCP 服务器和 HTTP 请求解析
2. **Phase 3-4**：请求/响应结构化和路由系统
3. **Phase 5-6**：中间件架构和日志/恢复功能
4. **Phase 7-8**：动态路由和项目重构
5. **Phase 9**：静态文件服务和单元测试

## 未来增强

- [ ] Context 对象支持
- [ ] JSON 绑定和序列化
- [x] 更多 HTTP 方法支持（PUT、DELETE 等）
- [x] 请求体解析（POST 数据）
- [x] 文件上传下载功能
- [x] 流式 HTTP 响应（SSE、分块传输、长轮询）
- [x] 交互式 API 测试页面
- [x] 完整的单元测试覆盖
- [ ] 配置文件支持
- [ ] 性能监控和指标
- [ ] HTTPS 支持
- [ ] 模板引擎集成

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！