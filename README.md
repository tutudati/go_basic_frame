# TCloud Server

一个基于Go语言开发的后端服务框架，集成了MongoDB、Redis等数据库支持，提供完整的Web服务能力，包括HTTP客户端封装。

## 项目结构

```
/Users/kq/Desktop/ai_service/
├── ai_service          # 旧版可执行文件
├── cmd/                # 命令行入口
│   ├── root/           # 根命令
│   │   └── root.go     # 根命令定义
│   └── server/         # 服务器命令
│       └── server.go   # 服务器启动逻辑
├── config/             # 配置相关
│   ├── config.go       # 配置结构体定义
│   └── config.yml      # 配置文件
├── go.mod              # Go模块定义
├── go.sum              # 依赖版本锁定
├── internal/           # 内部包
│   ├── api/            # API路由
│   │   ├── product_routes.go  # 产品相关路由
│   │   ├── routes.go         # 路由注册
│   │   └── user_routes.go    # 用户相关路由
│   ├── middleware/     # 中间件
│   │   └── middleware.go     # 中间件定义
│   └── service/        # 业务服务层
├── logs/               # 日志目录
│   └── app.2025-10-20.log  # 日志文件
├── main.go             # 程序主入口
├── pkg/                # 公共包
│   ├── httpclient/     # HTTP客户端封装
│   │   ├── manager.go  # 客户端管理器
│   │   └── httpclient.go  # HTTP客户端封装
│   ├── logger/         # 日志工具
│   │   ├── gin_middleware.go  # Gin日志中间件
│   │   └── logger.go          # 日志初始化
│   ├── mongodb/        # MongoDB客户端
│   │   ├── manager.go  # 连接管理器
│   │   └── mongodb.go  # MongoDB操作封装
│   ├── redis/          # Redis客户端
│   │   └── redis.go    # Redis操作封装
│   └── utils/          # 工具函数
│       └── response.go # 响应处理工具
└── tcloud_server       # 可执行文件
```

## 文件说明

### cmd/root/root.go
根命令定义，提供命令行参数解析和帮助信息。包含配置文件路径参数的设置。

### cmd/server/server.go
服务器启动逻辑，包含配置加载、日志初始化、数据库连接和HTTP服务器启动。

### config/config.go
定义配置结构体，支持从配置文件中解析各种服务配置。

### config/config.yml
YAML格式的配置文件，包含服务器、数据库、日志等配置项。

### main.go
程序主入口，根据命令行参数决定执行服务器启动或其他命令。

### internal/api/
API路由定义目录，包含产品和用户相关的路由处理。

### internal/middleware/middleware.go
定义HTTP中间件，如认证、日志、错误处理等。

### internal/service/
业务逻辑层，包含核心业务处理代码。

### pkg/logger/
日志工具包，提供结构化日志记录功能。

### pkg/mongodb/
MongoDB客户端封装，提供数据库连接管理和CRUD操作。

### pkg/redis/
Redis客户端封装，提供缓存操作功能。

### pkg/utils/response.go
HTTP响应处理工具，统一API响应格式。

## 安装和启动

### 前置要求
- Go 1.16+
- MongoDB 4.0+
- Redis 6.0+

### 安装依赖

```bash
cd /Users/kq/Desktop/ai_service
go mod tidy
```

### 配置修改

根据实际环境修改 `config/config.yml` 文件：

```yaml
server:
  port: 8080        # 服务器端口
  host: "0.0.0.0"  # 服务器地址
  timeout: 30       # 超时时间（秒）

mongodb:
  uri: ""           # MongoDB连接URI（优先）
  host: "localhost" # MongoDB主机
  port: 27017       # MongoDB端口
  username: ""      # MongoDB用户名
  password: ""      # MongoDB密码
  database: "tcloud_db"  # 数据库名称
  timeout: 10       # 连接超时（秒）
  pool_size: 20     # 连接池大小

redis:
  addr: "localhost:6379"  # Redis地址
  password: ""            # Redis密码
  db: 0                   # Redis数据库索引
  max_idle: 10            # 最大空闲连接数
  max_active: 100         # 最大活跃连接数
  idle_timeout: 300       # 空闲超时（秒）

logger:
  level: "info"          # 日志级别
  file_path: "./logs/app.log"  # 日志文件路径
  max_size: 100          # 单个日志文件最大大小（MB）
  max_age: 30            # 日志保留天数
  max_backups: 10        # 最大备份文件数
  compress: false        # 是否压缩
```

### 编译项目

```bash
go build -o tcloud_server main.go
```

### 启动服务

```bash
# 默认配置启动
./tcloud_server server

# 指定配置文件路径启动
./tcloud_server server --config /path/to/config
# 或使用简写
./tcloud_server server -c /path/to/config
```

## 使用MongoDB服务

### 初始化连接
服务启动时会自动根据配置初始化MongoDB连接。

### 示例代码

```go
import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"tcloud_server/pkg/mongodb"
)

// 插入文档
result, err := mongodb.InsertOne("users", bson.M{
	"name":  "张三",
	"email": "zhangsan@example.com",
	"age":   30,
})

// 查询文档
var user bson.M
err := mongodb.FindByID("users", result.InsertedID, &user)

// 条件查询
var users []bson.M
filter := bson.M{"age": bson.M{"$gt": 25}}
err := mongodb.Find("users", filter, &users)

// 更新文档
update := bson.M{"$set": bson.M{"age": 31}}
result, err := mongodb.UpdateOne("users", bson.M{"_id": result.InsertedID}, update)

// 删除文档
result, err := mongodb.DeleteOne("users", bson.M{"_id": result.InsertedID})

// 统计数量
count, err := mongodb.Count("users", filter)

// 创建索引
indexOpts := options.Index().SetUnique(true)
indexName, err := mongodb.CreateIndex("users", bson.M{"email": 1}, indexOpts)
```

## 使用Redis服务

服务自动初始化Redis连接，可以通过`redis.GetClient()`获取Redis客户端实例。

## 日志配置

日志默认输出到控制台和文件，可通过配置文件调整日志级别和输出路径。

## 错误处理

所有服务初始化错误会导致程序退出，运行时错误会记录到日志中并返回适当的HTTP状态码。

## 扩展开发

### 添加新API路由
1. 在`internal/api/`目录下创建新的路由文件
2. 在`routes.go`中注册新路由

### 添加新服务
1. 在`internal/service/`目录下创建新的服务文件
2. 实现业务逻辑
3. 在API路由中调用服务方法

## 注意事项

1. 确保MongoDB和Redis服务已启动
2. 首次运行前请创建相应的数据库和用户（如果需要认证）
3. 生产环境中建议修改默认配置，特别是密码等敏感信息
4. 定期清理日志文件以避免磁盘空间耗尽

## 使用WebSocket

项目集成了基于gorilla/websocket的WebSocket服务，提供实时通信能力。

### WebSocket连接

客户端可以通过以下端点建立WebSocket连接：

```
wss://your-server.com/ws  (HTTPS环境)
ws://your-server.com/ws   (HTTP环境)
```

### WebSocket状态查询

可以通过HTTP接口查询当前WebSocket连接状态：

```
GET /api/v1/ws/status
```

响应示例：
```json
{
  "status": "ok",
  "client_count": 5,
  "message": "WebSocket服务运行正常"
}
```

### 消息格式

WebSocket支持发送和接收JSON格式的消息。服务端会回显客户端发送的任何消息，格式如下：

客户端发送：
```json
"Hello WebSocket!"
```

服务端回复：
```json
{
  "type": "echo",
  "message": "Hello WebSocket!",
  "time": "2023-10-20T15:04:05Z07:00"
}
```

### JavaScript客户端示例

```javascript
// 创建WebSocket连接
const socket = new WebSocket('ws://localhost:8000/ws');

// 连接打开时的回调
 socket.addEventListener('open', (event) => {
  console.log('WebSocket连接已建立');
  // 发送消息
  socket.send('Hello from client!');
});

// 接收消息时的回调
 socket.addEventListener('message', (event) => {
  console.log('收到服务端消息:', event.data);
  // 解析JSON消息
  try {
    const data = JSON.parse(event.data);
    console.log('解析后的消息:', data);
  } catch (e) {
    console.log('非JSON消息:', event.data);
  }
});

// 连接关闭时的回调
 socket.addEventListener('close', (event) => {
  console.log('WebSocket连接已关闭');
});

// 连接错误时的回调
 socket.addEventListener('error', (event) => {
  console.error('WebSocket连接错误:', event);
});

// 定时发送消息（示例）
 setInterval(() => {
  if (socket.readyState === WebSocket.OPEN) {
    socket.send(`消息时间: ${new Date().toISOString()}`);
  }
}, 5000);
```

### 服务端功能

WebSocket服务提供以下功能：
- 自动处理连接建立和断开
- 支持心跳检测，保持连接活跃
- 消息广播功能，可向所有客户端发送消息
- 自定义消息处理器，可根据业务需求进行扩展
- 连接状态管理和统计

### 自定义消息处理器

可以在服务端自定义消息处理逻辑，例如：

```go
// 在server.go中已配置默认的消息处理器
websocket.SetMessageHandler(func(client *websocket.Client, message []byte) {
    // 自定义消息处理逻辑
    // ...
})

// 可以根据需要发送广播消息
websocket.BroadcastJSON(map[string]interface{}{
    "type":    "notification",
    "title":   "系统通知",
    "content": "这是一条广播消息",
    "time":    time.Now().Format(time.RFC3339),
})
```

## 使用HTTP客户端

项目集成了基于go-resty的HTTP客户端，提供统一配置和单例管理。

### HTTP客户端配置

在`config/config.yml`文件中可以配置HTTP客户端参数：

```yaml
http_client:
  timeout: 30                     # 请求超时时间（秒）
  retry_count: 3                  # 重试次数
  retry_wait_time: 1              # 重试等待时间（秒）
  retry_max_wait_time: 5          # 最大重试等待时间（秒）
  max_idle_conns: 100             # 最大空闲连接数
  idle_conn_timeout: 90           # 空闲连接超时时间（秒）
  tls_insecure_skip_verify: false # 是否跳过TLS验证
```

### 获取HTTP客户端实例

服务启动时会自动根据配置初始化HTTP客户端。可以通过`httpclient.GetClient()`获取配置好的resty客户端实例：

```go
import (
	"tcloud_server/pkg/httpclient"
)

// 获取HTTP客户端实例
client := httpclient.GetClient()
```

### 发送GET请求示例

```go
import (
	"context"
	"time"
	"tcloud_server/pkg/httpclient"
)

// 创建上下文
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// 获取客户端实例
client := httpclient.GetClient()

// 准备请求
req := client.R().SetContext(ctx)

// 设置头部
req.SetHeaders(map[string]string{
	"X-Custom-Header": "tcloud-server",
})

// 设置查询参数
req.SetQueryParams(map[string]string{
	"page": "1",
	"limit": "10",
})

// 发送请求
resp, err := req.Get("https://route.example.com/data")
if err != nil {
	// 处理错误
}

// 处理响应
statusCode := resp.StatusCode()
body := resp.String()
```

### 发送POST请求示例

```go
import (
	"context"
	"time"
	"tcloud_server/pkg/httpclient"
)

// 创建上下文
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// 获取客户端实例
client := httpclient.GetClient()

// 准备请求
req := client.R().SetContext(ctx)

// 设置请求体
requestBody := map[string]interface{}{
	"name": "测试数据",
	"value": 123,
}
req.SetBody(requestBody)

// 发送请求
resp, err := req.Post("https://route.example.com/create")
```

### 表单提交示例

```go
// 设置Content-Type为表单类型
req.SetHeader("Content-Type", "application/x-www-form-urlencoded")

// 设置表单数据
req.SetFormData(map[string]string{
	"username": "testuser",
	"password": "password123",
})

// 发送POST请求
resp, err := req.Post("https://route.example.com/login")
```

### 文件下载示例

```go
// 设置输出文件路径
req.SetOutput("/path/to/save/file.jpg")

// 发送GET请求下载文件
resp, err := req.Get("https://route.example.com/download")
```

### 注意事项

1. 所有请求都应该使用上下文（context）来支持超时控制
2. 客户端配置已预设了合理的默认值，可根据实际需求调整
3. 重试机制已默认配置为对错误和5xx状态码进行重试
4. 详细的API用法请参考[go-resty官方文档](https://github.com/go-resty/resty)