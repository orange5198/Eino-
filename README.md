# Eino框架项目示例

这是一个使用Eino框架构建的Go语言LLM应用示例项目。

## 项目结构

```
.
├── cmd/
│   ├── main.go              # 程序入口点
│   ├── multi_role_main.go   # 多角色对话示例
│   └── text_adventure_main.go # 文字冒险游戏示例
├── configs/
│   └── config.yaml          # 配置文件
├── docs/
│   ├── eino_multi_role_guide.md     # 多角色对话开发指南
│   ├── eino_text_adventure_guide.md # 文字冒险游戏开发指南
│   ├── eino_context_management_guide.md # 上下文管理指南
│   ├── eino_memory_component_guide.md # Memory组件使用指南
│   └── eino_model_gateway_guide.md # AI模型网关详解
├── internal/
│   ├── handlers/            # HTTP请求处理器
│   │   ├── chat_handler.go
│   │   └── multi_role_handler.go
│   ├── services/            # 业务逻辑服务
│   │   ├── chat_service.go
│   │   └── multi_role_service.go
│   └── models/              # 数据模型
│       └── chat.go
├── go.mod                   # Go模块定义
└── README.md                # 项目说明文件
```

## 组件说明

### 1. Eino核心组件
- `components/model`: 模型接口定义
- `components/chain`: 链式调用组件
- `components/memory`: 内存管理组件

### 2. Eino扩展组件
- `eino-ext/components/model`: 各种模型实现(OpenAI, Qwen等)

## 快速开始

1. 安装依赖:
   ```
   go mod tidy
   ```

2. 修改配置文件 `configs/config.yaml` 中的API密钥

3. 运行程序:
   ```
   go run cmd/main.go
   ```

4. 发送POST请求测试:
   ```bash
   curl -X POST http://localhost:8080/chat \
     -H "Content-Type: application/json" \
     -d '{"system_prompt":"You are a helpful assistant.","user_message":"Hello!"}'
   ```

## 多角色对话示例

该项目还提供了多角色对话的示例实现：

1. 直接运行多角色示例:
   ```
   go run cmd/multi_role_main.go
   ```

2. 或通过HTTP API进行测试:
   ```bash
   curl -X POST http://localhost:8080/multi-role-chat \
     -H "Content-Type: application/json" \
     -d '{
       "messages": [
         {"role": "system", "content": "你是一个经验丰富的软件架构师，请以专业的角度回答问题。"},
         {"role": "user", "content": "我们正在设计一个微服务架构，在服务间通信时应该选择同步还是异步方式？"},
         {"role": "assistant", "content": "对于微服务架构，我建议在大多数情况下使用异步通信方式，因为它能提高系统的可扩展性和容错性。"},
         {"role": "user", "content": "那在哪些具体场景下应该使用同步通信呢？"}
       ]
     }'
   ```

## 文字冒险游戏示例

运行文字冒险游戏示例:
```
go run cmd/text_adventure_main.go
```

## AI模型网关

Eino框架通过统一的模型网关接口支持多种大语言模型。详细信息请参阅 [AI模型网关详解](docs/eino_model_gateway_guide.md)。

## 依赖

- Go 1.21+
- Eino框架
- Eino扩展组件